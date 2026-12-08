package linksruntime

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

func newTestApp(t *testing.T) (*tests.TestApp, http.Handler) {
	t.Helper()
	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)

	r := router.NewRouter(func(w http.ResponseWriter, req *http.Request) (*core.RequestEvent, router.EventCleanupFunc) {
		ev := &core.RequestEvent{App: app}
		ev.Response = w
		ev.Request = req
		return ev, nil
	})
	se := &core.ServeEvent{App: app, Router: r}
	fakeFS := fstest.MapFS{
		"public.html": &fstest.MapFile{Data: []byte(`<!doctype html><html><head><title>PocketContext Links</title><script type="module" src="/assets/public-test.js"></script></head><body><div id="public-root"></div></body></html>`)},
	}
	bindCustomDomainGuard(se)
	registerAuthenticatedRoutes(se)
	registerAssetRoutes(se, t.TempDir())
	registerPublicRoutes(se, fakeFS)

	// Simulate studio root on primary domain.
	r.GET("/{$}", func(re *core.RequestEvent) error {
		return re.String(http.StatusOK, "STUDIO_UI")
	})

	mux, err := r.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	return app, mux
}

func TestShortLinkLifecycleRedirectsTargetingPasswordAndCustomDomainGuard(t *testing.T) {
	t.Setenv("DROP_DOMAIN", "links-demo.bigconfig.online")
	t.Setenv("DROP_CUSTOM_DOMAIN", "go.customer.example")

	app, mux := newTestApp(t)
	req := httptest.NewRequest(http.MethodGet, "https://links-demo.bigconfig.online/", nil)

	// Configure domain root redirect & 404 redirect.
	if _, err := handleWrite(app, req, "settings.domain.set", map[string]any{
		"root_redirect_url": "https://customer.example/home",
		"not_found_url":     "https://customer.example/404",
	}, "owner", "", ""); err != nil {
		t.Fatalf("settings.domain.set: %v", err)
	}

	// Custom domain "/" MUST redirect to root_redirect_url and NEVER serve Studio UI!
	rootReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/", nil)
	rootReq.Host = "go.customer.example"
	rootRec := httptest.NewRecorder()
	mux.ServeHTTP(rootRec, rootReq)
	if rootRec.Code != http.StatusFound || rootRec.Header().Get("Location") != "https://customer.example/home" {
		t.Fatalf("custom domain root: got %d loc=%q body=%q", rootRec.Code, rootRec.Header().Get("Location"), rootRec.Body.String())
	}

	// Custom domain MUST hide Studio / MCP / API endpoints with 404.
	for _, path := range []string{"/api/links/read", "/mcp", "/oauth/authorize"} {
		blkReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example"+path, nil)
		blkReq.Host = "go.customer.example"
		blkRec := httptest.NewRecorder()
		mux.ServeHTTP(blkRec, blkReq)
		if blkRec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 on custom domain %s, got %d", path, blkRec.Code)
		}
	}

	// Primary Drop domain "/" serves Studio UI.
	primaryReq := httptest.NewRequest(http.MethodGet, "https://links-demo.bigconfig.online/", nil)
	primaryReq.Host = "links-demo.bigconfig.online"
	primaryRec := httptest.NewRecorder()
	mux.ServeHTTP(primaryRec, primaryReq)
	if primaryRec.Code != http.StatusOK || primaryRec.Body.String() != "STUDIO_UI" {
		t.Fatalf("primary root: got %d %q", primaryRec.Code, primaryRec.Body.String())
	}

	// Create tag, folder, and short link with UTMs + geo + iOS + OG proxy.
	tagRes, err := handleWrite(app, req, "tag.create", map[string]any{"name": "Launch", "color": "purple"}, "owner", "", "")
	if err != nil {
		t.Fatalf("tag.create: %v", err)
	}
	tagID := tagRes.(map[string]any)["tag"].(LinkTag).ID

	createRes, err := handleWrite(app, req, "link.create", map[string]any{
		"key":          "launch",
		"url":          "https://customer.example/product",
		"title":        "Product Launch",
		"description":  "Check out our new release",
		"proxy":        true,
		"utm_source":   "twitter",
		"utm_medium":   "social",
		"utm_campaign": "q4",
		"ios_url":      "https://apps.apple.com/app/example",
		"geo":          map[string]string{"IT": "https://customer.example/it"},
		"tag_ids":      []string{tagID},
	}, "owner", "", "idem-1")
	if err != nil {
		t.Fatalf("link.create: %v", err)
	}
	link := createRes.(map[string]any)["link"].(ShortLink)
	if link.ShortURL != "https://go.customer.example/launch" {
		t.Fatalf("expected custom domain short_url, got %q", link.ShortURL)
	}

	// Redirect on custom domain with IT geo + QR scan + human UA.
	geoReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/launch?qr=1", nil)
	geoReq.Host = "go.customer.example"
	geoReq.Header.Set("CF-IPCountry", "IT")
	geoReq.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36")
	geoReq.Header.Set("Referer", "https://www.reddit.com/r/startups")
	geoRec := httptest.NewRecorder()
	mux.ServeHTTP(geoRec, geoReq)
	if geoRec.Code != http.StatusFound {
		t.Fatalf("redirect status: got %d", geoRec.Code)
	}
	loc := geoRec.Header().Get("Location")
	if !strings.HasPrefix(loc, "https://customer.example/it?") || !strings.Contains(loc, "utm_source=twitter") || !strings.Contains(loc, "utm_campaign=q4") {
		t.Fatalf("unexpected redirect location: %q", loc)
	}

	// iOS targeting override.
	iosReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/launch", nil)
	iosReq.Host = "go.customer.example"
	iosReq.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1")
	iosRec := httptest.NewRecorder()
	mux.ServeHTTP(iosRec, iosReq)
	if iosRec.Code != http.StatusFound || !strings.HasPrefix(iosRec.Header().Get("Location"), "https://apps.apple.com/app/example?") {
		t.Fatalf("iOS redirect: got %d %q", iosRec.Code, iosRec.Header().Get("Location"))
	}

	// Social crawler OG preview.
	botReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/launch", nil)
	botReq.Host = "go.customer.example"
	botReq.Header.Set("User-Agent", "Twitterbot/1.0")
	botRec := httptest.NewRecorder()
	mux.ServeHTTP(botRec, botReq)
	if botRec.Code != http.StatusOK || !strings.Contains(botRec.Body.String(), `og:title" content="Product Launch"`) {
		t.Fatalf("OG preview failed: %d %s", botRec.Code, botRec.Body.String())
	}

	// Analytics verify 2 human clicks (1 QR, 1 IT, 1 iOS, reddit.com referer).
	anRes, err := handleRead(app, req, "analytics.get", map[string]any{"link_id": link.ID, "period": "7d"})
	if err != nil {
		t.Fatalf("analytics.get: %v", err)
	}
	an := anRes.(map[string]any)
	if an["clicks"].(int64) != 2 || an["qr_scans"].(int64) != 1 {
		t.Fatalf("unexpected analytics: %#v", an)
	}

	// Password-protected link.
	pwRes, err := handleWrite(app, req, "link.create", map[string]any{
		"key":      "vip",
		"url":      "https://customer.example/secret-deck",
		"title":    "Investor Deck",
		"password": "open-sesame",
	}, "owner", "", "")
	if err != nil {
		t.Fatalf("pw link.create: %v", err)
	}
	pwLink := pwRes.(map[string]any)["link"].(ShortLink)
	if !pwLink.HasPassword {
		t.Fatalf("expected has_password=true")
	}

	gateReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/vip", nil)
	gateReq.Host = "go.customer.example"
	gateRec := httptest.NewRecorder()
	mux.ServeHTTP(gateRec, gateReq)
	if gateRec.Code != http.StatusOK || !strings.Contains(gateRec.Body.String(), `data-cfasync="false"`) || !strings.Contains(gateRec.Body.String(), `name="links-key" content="vip"`) {
		t.Fatalf("password gate HTML unexpected: %d %s", gateRec.Code, gateRec.Body.String())
	}

	// Wrong password -> 403.
	badBody, _ := json.Marshal(map[string]any{"key": "vip", "password": "wrong"})
	badReq := httptest.NewRequest(http.MethodPost, "https://go.customer.example/api/links/public/unlock", bytes.NewReader(badBody))
	badReq.Host = "go.customer.example"
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for wrong password, got %d", badRec.Code)
	}

	// Correct password -> 200 with destination URL.
	okBody, _ := json.Marshal(map[string]any{"key": "vip", "password": "open-sesame"})
	okReq := httptest.NewRequest(http.MethodPost, "https://go.customer.example/api/links/public/unlock", bytes.NewReader(okBody))
	okReq.Host = "go.customer.example"
	okRec := httptest.NewRecorder()
	mux.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK || !strings.Contains(okRec.Body.String(), "https://customer.example/secret-deck") {
		t.Fatalf("expected unlock success, got %d %s", okRec.Code, okRec.Body.String())
	}

	// Expired link -> redirects to expired_url.
	_, err = handleWrite(app, req, "link.create", map[string]any{
		"key":         "old",
		"url":         "https://customer.example/promo",
		"expires_at":  time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
		"expired_url": "https://customer.example/expired",
	}, "owner", "", "")
	if err != nil {
		t.Fatalf("expired link.create: %v", err)
	}
	expReq := httptest.NewRequest(http.MethodGet, "https://go.customer.example/old", nil)
	expReq.Host = "go.customer.example"
	expRec := httptest.NewRecorder()
	mux.ServeHTTP(expRec, expReq)
	if expRec.Code != http.StatusFound || expRec.Header().Get("Location") != "https://customer.example/expired" {
		t.Fatalf("expired redirect: got %d %q", expRec.Code, expRec.Header().Get("Location"))
	}
}

func TestCustomDomainReadOnlyStatus(t *testing.T) {
	app, _ := newTestApp(t)
	req := httptest.NewRequest(http.MethodPost, "https://links-abc.bigconfig.online/api/links/read", nil)

	t.Setenv("DROP_CUSTOM_DOMAIN", "go.example.com")
	t.Setenv("DROP_APP_MANAGE_URL", "https://drop.example.test/#/apps/app123")

	res, err := handleRead(app, req, "custom_domain.get", map[string]any{})
	if err != nil {
		t.Fatalf("custom_domain.get: %v", err)
	}
	m := res.(map[string]any)
	if m["hostname"] != "go.example.com" || m["manage_url"] != "https://drop.example.test/#/apps/app123" {
		t.Fatalf("unexpected custom_domain.get result: %#v", m)
	}
	if _, err := handleWrite(app, req, "custom_domain.set", map[string]any{"hostname": "go.example.com"}, "agent", "test", ""); err == nil {
		t.Fatalf("expected custom_domain.set to be rejected (custom domains are managed in Drop)")
	}
}
