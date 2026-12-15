package linksruntime

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"golang.org/x/time/rate"
)

var (
	uiDevMu  sync.RWMutex
	uiDevURL string
)

func SetUIDevURL(raw string) {
	uiDevMu.Lock()
	uiDevURL = strings.TrimRight(strings.TrimSpace(raw), "/")
	uiDevMu.Unlock()
}

func getUIDevURL() string {
	uiDevMu.RLock()
	defer uiDevMu.RUnlock()
	return uiDevURL
}

type ipLimiter struct {
	mu      sync.Mutex
	entries map[string]*rate.Limiter
	every   rate.Limit
	burst   int
}

func newIPLimiter(every time.Duration, burst int) *ipLimiter {
	return &ipLimiter{entries: map[string]*rate.Limiter{}, every: rate.Every(every), burst: burst}
}

func (l *ipLimiter) allow(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) > 4096 {
		l.entries = map[string]*rate.Limiter{}
	}
	lim, ok := l.entries[host]
	if !ok {
		lim = rate.NewLimiter(l.every, l.burst)
		l.entries[host] = lim
	}
	return lim.Allow()
}

// bindCustomDomainGuard enforces that DROP_CUSTOM_DOMAIN is dedicated to
// short-link redirects and public password/OG pages:
//   - GET / redirects to domain_settings.root_redirect_url (or clean 404 page)
//   - Studio UI, login, admin APIs, PocketBase APIs, MCP, and OAuth return 404
func bindCustomDomainGuard(e *core.ServeEvent) {
	e.Router.Bind(&hook.Handler[*core.RequestEvent]{
		Id:       "linksCustomDomainGuard",
		Priority: -1100,
		Func: func(re *core.RequestEvent) error {
			if !IsCustomDomainRequest(re.Request) {
				return re.Next()
			}
			path := re.Request.URL.Path
			if path == "/" {
				if re.Request.Method != http.MethodGet && re.Request.Method != http.MethodHead {
					return writeNeutralNotFound(re)
				}
				ds := getDomainSettings(re.App)
				if ds.RootRedirectURL != "" && validHTTPURL(ds.RootRedirectURL) {
					re.Response.Header().Set("Cache-Control", "no-store")
					return re.Redirect(http.StatusFound, ds.RootRedirectURL)
				}
				return writeStatusPage(re, http.StatusNotFound, "Short links", "No root redirect is configured for this domain.")
			}
			if path == "/up" ||
				strings.HasPrefix(path, "/assets/") ||
				strings.HasPrefix(path, "/api/links/public/") {
				return re.Next()
			}
			// Block all studio / auth / MCP / internal paths on the custom domain.
			if path == "/api" || strings.HasPrefix(path, "/api/") ||
				path == "/oauth" || strings.HasPrefix(path, "/oauth/") ||
				path == "/bundle" || strings.HasPrefix(path, "/bundle/") ||
				path == "/_" || strings.HasPrefix(path, "/_/") ||
				path == "/.well-known" || strings.HasPrefix(path, "/.well-known/") ||
				path == "/mcp" || strings.HasPrefix(path, "/mcp/") ||
				path == "/index.html" || path == "/public.html" {
				return writeNeutralNotFound(re)
			}
			return re.Next()
		},
	})
}

func writeNeutralNotFound(re *core.RequestEvent) error {
	re.Response.Header().Set("Cache-Control", "no-store")
	re.Response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	re.Response.WriteHeader(http.StatusNotFound)
	_, err := re.Response.Write([]byte("404 page not found\n"))
	return err
}

func registerPublicRoutes(e *core.ServeEvent, uiFS fs.FS) {
	unlockLim := newIPLimiter(2*time.Second, 8)

	// Minimal non-sensitive metadata for password-gated short link page.
	e.Router.GET("/api/links/public/meta/{key}", func(re *core.RequestEvent) error {
		key := strings.TrimSpace(re.Request.PathValue("key"))
		if !validKey(key) {
			return re.NotFoundError("Link not found.", nil)
		}
		rec, err := re.App.FindFirstRecordByFilter("short_links", "key = {:k} && archived_at = ''", dbx.Params{"k": key})
		if err != nil {
			return re.NotFoundError("Link not found.", nil)
		}
		re.Response.Header().Set("Cache-Control", "no-store")
		return re.JSON(http.StatusOK, map[string]any{
			"key":          rec.GetString("key"),
			"title":        rec.GetString("title"),
			"has_password": rec.GetBool("has_password"),
			"disabled":     rec.GetString("disabled_at") != "",
		})
	})

	// Unlock password-protected short link and record click.
	e.Router.POST("/api/links/public/unlock", func(re *core.RequestEvent) error {
		if !unlockLim.allow(re.Request.RemoteAddr) {
			return re.Error(http.StatusTooManyRequests, "Too many attempts. Please wait a moment.", nil)
		}
		var in struct {
			Key      string `json:"key"`
			Password string `json:"password"`
			QR       bool   `json:"qr"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(re.Response, re.Request.Body, 4<<10)).Decode(&in); err != nil {
			return re.BadRequestError("Invalid request.", nil)
		}
		key := strings.TrimSpace(in.Key)
		if !validKey(key) {
			return re.NotFoundError("Link not found.", nil)
		}
		rec, err := re.App.FindFirstRecordByFilter("short_links", "key = {:k} && archived_at = ''", dbx.Params{"k": key})
		if err != nil || rec.GetString("disabled_at") != "" {
			return re.NotFoundError("Link not found.", nil)
		}
		if isExpired(rec.GetString("expires_at")) {
			return re.Error(http.StatusGone, "This link has expired.", nil)
		}
		if rec.GetBool("has_password") && !verifyLinkPassword(rec.GetString("password_hash"), strings.TrimSpace(in.Password)) {
			return re.Error(http.StatusForbidden, "Incorrect password.", nil)
		}
		canonicalBase, platformBase, _, _ := CanonicalBaseURL(re.Request)
		link := recordToShortLink(rec, canonicalBase, platformBase)
		targetURL := resolveTargetURL(link, re.Request)
		recordClick(re.App, rec, link, re.Request, in.QR)
		re.Response.Header().Set("Cache-Control", "no-store")
		return re.JSON(http.StatusOK, map[string]any{"url": targetURL})
	})

	// Short link redirector via single catch-all pattern (avoids Go 1.22 ServeMux
	// conflict with PocketBase's GET /_/{path...}).
	e.Router.GET("/{path...}", func(re *core.RequestEvent) error {
		rawPath := strings.Trim(re.Request.PathValue("path"), "/")
		if rawPath == "" || strings.Contains(rawPath, "/") {
			return handleNotFoundRedirect(re)
		}
		key := strings.TrimSpace(rawPath)
		if !validKey(key) {
			return re.NotFoundError("Not found.", nil)
		}

		rec, err := re.App.FindFirstRecordByFilter("short_links", "key = {:k} && archived_at = ''", dbx.Params{"k": key})
		if err != nil {
			return handleNotFoundRedirect(re)
		}

		canonicalBase, platformBase, _, _ := CanonicalBaseURL(re.Request)
		link := recordToShortLink(rec, canonicalBase, platformBase)

		if link.DisabledAt != "" {
			return writeStatusPage(re, http.StatusGone, "Link paused", "This short link is currently paused by its owner.")
		}

		if isExpired(link.ExpiresAt) {
			expTarget := link.ExpiredURL
			if expTarget == "" {
				expTarget = getDomainSettings(re.App).ExpiredURL
			}
			if expTarget != "" && validHTTPURL(expTarget) {
				re.Response.Header().Set("Cache-Control", "no-store")
				return re.Redirect(http.StatusFound, expTarget)
			}
			return writeStatusPage(re, http.StatusGone, "Link expired", "This short link has expired.")
		}

		// Custom OG social preview for bots when proxy is enabled.
		if link.Proxy && isSocialCrawler(re.Request.UserAgent()) {
			return serveOGPreviewHTML(re, link, canonicalBase)
		}

		// Password-protected link serves isolated public unlock UI.
		if link.HasPassword {
			return servePasswordGateHTML(re, uiFS, link)
		}

		targetURL := resolveTargetURL(link, re.Request)
		isQR := re.Request.URL.Query().Get("qr") == "1"
		recordClick(re.App, rec, link, re.Request, isQR)

		re.Response.Header().Set("Cache-Control", "private, no-store")
		if !link.DoIndex {
			re.Response.Header().Set("X-Robots-Tag", "noindex, nofollow")
		}
		return re.Redirect(http.StatusFound, targetURL)
	})
}

func handleNotFoundRedirect(re *core.RequestEvent) error {
	ds := getDomainSettings(re.App)
	if ds.NotFoundURL != "" && validHTTPURL(ds.NotFoundURL) {
		re.Response.Header().Set("Cache-Control", "no-store")
		return re.Redirect(http.StatusFound, ds.NotFoundURL)
	}
	return writeStatusPage(re, http.StatusNotFound, "Link not found", "This short link does not exist or has been removed.")
}

func isExpired(raw string) bool {
	if raw == "" {
		return false
	}
	t, err := time.Parse(time.RFC3339, raw)
	return err == nil && time.Now().UTC().After(t)
}

func resolveTargetURL(link ShortLink, r *http.Request) string {
	target := link.URL
	if len(link.Geo) > 0 {
		country := strings.ToUpper(strings.TrimSpace(r.Header.Get("CF-IPCountry")))
		if geoTarget, ok := link.Geo[country]; ok && validRequiredURL(geoTarget) {
			target = geoTarget
		}
	}
	osName := detectOS(r.UserAgent())
	if osName == "iOS" && link.IOSURL != "" && validRequiredURL(link.IOSURL) {
		target = link.IOSURL
	} else if osName == "Android" && link.AndroidURL != "" && validRequiredURL(link.AndroidURL) {
		target = link.AndroidURL
	}
	return appendUTMParams(target, link)
}

func recordClick(app core.App, rec *core.Record, link ShortLink, r *http.Request, isQR bool) {
	ua := r.UserAgent()
	bot := isBotUA(ua)
	country := strings.ToUpper(strings.TrimSpace(r.Header.Get("CF-IPCountry")))
	if len(country) != 2 || country == "XX" || country == "T1" {
		country = ""
	}
	referer := normalizeReferer(r.Referer())
	device := detectDevice(ua)
	osName := detectOS(ua)
	browser := detectBrowser(ua)

	if col, err := app.FindCachedCollectionByNameOrId("link_clicks"); err == nil {
		c := core.NewRecord(col)
		c.Set("link_id", rec.Id)
		c.Set("key", link.Key)
		c.Set("country", country)
		c.Set("device", device)
		c.Set("os", osName)
		c.Set("browser", browser)
		c.Set("referer", referer)
		c.Set("utm_source", link.UTMSource)
		c.Set("utm_medium", link.UTMMedium)
		c.Set("utm_campaign", link.UTMCampaign)
		c.Set("utm_term", link.UTMTerm)
		c.Set("utm_content", link.UTMContent)
		c.Set("qr", isQR)
		c.Set("bot", bot)
		_ = app.Save(c)
	}
	if !bot {
		_, _ = app.DB().NewQuery(`UPDATE short_links SET clicks_count = clicks_count + 1, last_clicked_at = {:now} WHERE id = {:id}`).
			Bind(dbx.Params{"now": time.Now().UTC().Format(time.RFC3339), "id": rec.Id}).Execute()
	}
}

func serveOGPreviewHTML(re *core.RequestEvent, link ShortLink, canonicalBase string) error {
	title := link.Title
	if title == "" {
		title = link.Key
	}
	img := link.ImageURL
	if link.ImageAssetID != "" && canonicalBase != "" {
		img = strings.TrimRight(canonicalBase, "/") + "/api/links/public/asset/" + link.ImageAssetID
	}
	var sb strings.Builder
	sb.WriteString("<!doctype html><html><head><meta charset=\"utf-8\">")
	sb.WriteString("<title>" + html.EscapeString(title) + "</title>")
	sb.WriteString(`<meta property="og:type" content="website">`)
	sb.WriteString(`<meta property="og:title" content="` + html.EscapeString(title) + `">`)
	if link.Description != "" {
		sb.WriteString(`<meta name="description" content="` + html.EscapeString(link.Description) + `">`)
		sb.WriteString(`<meta property="og:description" content="` + html.EscapeString(link.Description) + `">`)
	}
	if img != "" {
		sb.WriteString(`<meta property="og:image" content="` + html.EscapeString(img) + `">`)
		sb.WriteString(`<meta name="twitter:card" content="summary_large_image">`)
		sb.WriteString(`<meta name="twitter:image" content="` + html.EscapeString(img) + `">`)
	} else {
		sb.WriteString(`<meta name="twitter:card" content="summary">`)
	}
	sb.WriteString(`<meta name="twitter:title" content="` + html.EscapeString(title) + `">`)
	sb.WriteString("</head><body></body></html>")
	re.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
	re.Response.Header().Set("Cache-Control", "public, max-age=300")
	re.Response.WriteHeader(http.StatusOK)
	_, err := io.WriteString(re.Response, sb.String())
	return err
}

func servePasswordGateHTML(re *core.RequestEvent, uiFS fs.FS, link ShortLink) error {
	rawHTML, err := loadPublicHTML(uiFS)
	if err != nil {
		return re.InternalServerError("Unlock page unavailable.", err)
	}
	meta := fmt.Sprintf(`<meta name="links-key" content="%s"><title>%s</title>`,
		html.EscapeString(link.Key), html.EscapeString(firstNonEmpty(link.Title, "Protected link")))
	rendered := strings.Replace(string(rawHTML), "<title>PocketContext Links</title>", "", 1)
	rendered = strings.Replace(rendered, "</head>", meta+"\n</head>", 1)
	rendered = strings.ReplaceAll(rendered, `<script type="module"`, `<script data-cfasync="false" type="module"`)

	re.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
	re.Response.Header().Set("Cache-Control", "no-store")
	re.Response.Header().Set("X-Content-Type-Options", "nosniff")
	re.Response.Header().Set("X-Robots-Tag", "noindex, nofollow")
	if getUIDevURL() == "" {
		re.Response.Header().Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
	}
	re.Response.WriteHeader(http.StatusOK)
	_, err = io.WriteString(re.Response, rendered)
	return err
}

func writeStatusPage(re *core.RequestEvent, status int, title, body string) error {
	re.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
	re.Response.Header().Set("Cache-Control", "no-store")
	re.Response.Header().Set("X-Content-Type-Options", "nosniff")
	re.Response.Header().Set("X-Robots-Tag", "noindex, nofollow")
	re.Response.WriteHeader(status)
	_, err := fmt.Fprintf(re.Response,
		`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s</title><style>body{margin:0;min-height:100vh;display:grid;place-items:center;font-family:Inter,system-ui,sans-serif;background:#f8f9fa;color:#182026;padding:24px}.card{max-width:420px;background:#fff;border:1px solid #e2e6ea;border-radius:14px;padding:28px;text-align:center}h1{margin:0 0 8px;font-size:1.15rem}p{margin:0;color:#5c6b77;font-size:.92rem}</style></head><body><main class="card"><h1>%s</h1><p>%s</p></main></body></html>`,
		html.EscapeString(title), html.EscapeString(title), html.EscapeString(body))
	return err
}

func loadPublicHTML(uiFS fs.FS) ([]byte, error) {
	if dev := getUIDevURL(); dev != "" {
		resp, err := (&http.Client{Timeout: 3 * time.Second}).Get(dev + "/public.html")
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return io.ReadAll(io.LimitReader(resp.Body, 256<<10))
			}
		}
	}
	return fs.ReadFile(uiFS, "public.html")
}

func normalizeReferer(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "Direct"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "Direct"
	}
	return strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
}

func detectDevice(ua string) string {
	l := strings.ToLower(ua)
	switch {
	case strings.Contains(l, "ipad") || strings.Contains(l, "tablet"):
		return "tablet"
	case strings.Contains(l, "mobile") || strings.Contains(l, "iphone") || strings.Contains(l, "android"):
		return "mobile"
	default:
		return "desktop"
	}
}

func detectOS(ua string) string {
	l := strings.ToLower(ua)
	switch {
	case strings.Contains(l, "iphone") || strings.Contains(l, "ipad") || strings.Contains(l, "ipod"):
		return "iOS"
	case strings.Contains(l, "android"):
		return "Android"
	case strings.Contains(l, "mac os x") || strings.Contains(l, "macintosh"):
		return "macOS"
	case strings.Contains(l, "windows"):
		return "Windows"
	case strings.Contains(l, "linux"):
		return "Linux"
	default:
		return "Other"
	}
}

func detectBrowser(ua string) string {
	l := strings.ToLower(ua)
	switch {
	case strings.Contains(l, "edg/"):
		return "Edge"
	case strings.Contains(l, "firefox/"):
		return "Firefox"
	case strings.Contains(l, "chrome/") && !strings.Contains(l, "edg/"):
		return "Chrome"
	case strings.Contains(l, "safari/") && !strings.Contains(l, "chrome/"):
		return "Safari"
	default:
		return "Other"
	}
}

func isSocialCrawler(ua string) bool {
	l := strings.ToLower(ua)
	for _, token := range []string{
		"twitterbot", "slackbot", "discordbot", "facebookexternalhit",
		"linkedinbot", "whatsapp", "telegrambot", "applebot", "pinterest",
		"skypeuripreview", "embedly", "meta-externalagent",
	} {
		if strings.Contains(l, token) {
			return true
		}
	}
	return false
}

func isBotUA(ua string) bool {
	if isSocialCrawler(ua) {
		return true
	}
	l := strings.ToLower(ua)
	for _, token := range []string{"bot", "crawler", "spider", "headless", "curl/", "wget/", "python-requests", "go-http-client"} {
		if strings.Contains(l, token) {
			return true
		}
	}
	return false
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
