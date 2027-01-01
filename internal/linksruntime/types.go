package linksruntime

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/pocketcontext-labs/pocketcontext-core/appserver"
)

const (
	MaxAssetBytes        = 10 << 20
	MaxTagsPerLink       = 20
	MaxPlacementsPerLink = 50
)

var (
	keyPattern     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)
	countryPattern = regexp.MustCompile(`^[A-Z]{2}$`)
)

var ReservedKeys = map[string]bool{
	"api": true, "assets": true, "oauth": true, "mcp": true, "bundle": true,
	"up": true, "robots.txt": true, "favicon.ico": true, "index.html": true,
	"public.html": true, "src": true, "node_modules": true,
}

var AllowedTagColors = map[string]bool{
	"blue": true, "green": true, "red": true, "yellow": true,
	"purple": true, "pink": true, "brown": true, "gray": true,
}

type apiError struct {
	Status  int
	Message string
}

func (e *apiError) Error() string { return e.Message }

func badRequest(msg string) error { return &apiError{Status: http.StatusBadRequest, Message: msg} }
func notFound(msg string) error   { return &apiError{Status: http.StatusNotFound, Message: msg} }
func conflict(msg string) error   { return &apiError{Status: http.StatusConflict, Message: msg} }

type ShortLink struct {
	ID            string            `json:"id"`
	Key           string            `json:"key"`
	URL           string            `json:"url"`
	ShortURL      string            `json:"short_url"`
	PlatformURL   string            `json:"platform_url,omitempty"`
	Title         string            `json:"title"`
	Description   string            `json:"description"`
	ImageAssetID  string            `json:"image_asset_id,omitempty"`
	ImageURL      string            `json:"image_url,omitempty"`
	Proxy         bool              `json:"proxy"`
	UTMSource     string            `json:"utm_source,omitempty"`
	UTMMedium     string            `json:"utm_medium,omitempty"`
	UTMCampaign   string            `json:"utm_campaign,omitempty"`
	UTMTerm       string            `json:"utm_term,omitempty"`
	UTMContent    string            `json:"utm_content,omitempty"`
	HasPassword   bool              `json:"has_password"`
	ExpiresAt     string            `json:"expires_at,omitempty"`
	ExpiredURL    string            `json:"expired_url,omitempty"`
	IOSURL        string            `json:"ios_url,omitempty"`
	AndroidURL    string            `json:"android_url,omitempty"`
	Geo           map[string]string `json:"geo,omitempty"`
	CampaignID    string            `json:"campaign_id,omitempty"`
	TagIDs        []string          `json:"tag_ids"`
	Placements    []LinkPlacement   `json:"placements"`
	Note          string            `json:"note,omitempty"`
	DoIndex       bool              `json:"do_index"`
	PublicStats   bool              `json:"public_stats"`
	ClicksCount   int64             `json:"clicks_count"`
	LastClickedAt string            `json:"last_clicked_at,omitempty"`
	DisabledAt    string            `json:"disabled_at,omitempty"`
	ArchivedAt    string            `json:"archived_at,omitempty"`
	Created       string            `json:"created,omitempty"`
	Updated       string            `json:"updated,omitempty"`
}

type LinkTag struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Color      string `json:"color"`
	LinksCount int    `json:"links_count,omitempty"`
	Created    string `json:"created,omitempty"`
	Updated    string `json:"updated,omitempty"`
}

type Campaign struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	LinksCount  int    `json:"links_count"`
	TotalClicks int64  `json:"total_clicks"`
	Created     string `json:"created,omitempty"`
	Updated     string `json:"updated,omitempty"`
}

type LinkPlacement struct {
	ID       string `json:"id"`
	LinkID   string `json:"link_id"`
	Channel  string `json:"channel"`
	URL      string `json:"url,omitempty"`
	Note     string `json:"note,omitempty"`
	PlacedAt string `json:"placed_at,omitempty"`
	Created  string `json:"created,omitempty"`
	Updated  string `json:"updated,omitempty"`
}

type UTMTemplate struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	UTMSource   string `json:"utm_source,omitempty"`
	UTMMedium   string `json:"utm_medium,omitempty"`
	UTMCampaign string `json:"utm_campaign,omitempty"`
	UTMTerm     string `json:"utm_term,omitempty"`
	UTMContent  string `json:"utm_content,omitempty"`
	Created     string `json:"created,omitempty"`
	Updated     string `json:"updated,omitempty"`
}

type DomainSettings struct {
	RootRedirectURL string `json:"root_redirect_url"`
	NotFoundURL     string `json:"not_found_url"`
	ExpiredURL      string `json:"expired_url"`
}

type WorkspaceInfo struct {
	PrimaryDomain    string         `json:"primary_domain,omitempty"`
	CustomDomain     string         `json:"custom_domain,omitempty"`
	CanonicalBaseURL string         `json:"canonical_base_url"`
	PlatformBaseURL  string         `json:"platform_base_url,omitempty"`
	LinksCount       int            `json:"links_count"`
	TotalClicks      int64          `json:"total_clicks"`
	DomainSettings   DomainSettings `json:"domain_settings"`
}

// CanonicalBaseURL resolves the canonical short-link base URL, prioritizing
// DROP_CUSTOM_DOMAIN (communicated by Drop), then DROP_DOMAIN, then request host.
func CanonicalBaseURL(r *http.Request) (canonical string, platform string, customDomain string, primaryDomain string) {
	primaryDomain = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(firstEnv("DROP_DOMAIN", "POCKETCONTEXT_DOMAIN")), "."))
	customDomain = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(os.Getenv("DROP_CUSTOM_DOMAIN")), "."))
	if primaryDomain != "" {
		platform = "https://" + primaryDomain
	}
	if customDomain != "" {
		return "https://" + customDomain, platform, customDomain, primaryDomain
	}
	if platform != "" {
		return platform, platform, "", primaryDomain
	}
	if r != nil {
		if origin, ok := appserver.PublicOrigin(r); ok && origin != "" {
			return origin, origin, "", strings.TrimPrefix(origin, "https://")
		}
		if r.Host != "" {
			scheme := "http"
			if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
				scheme = "https"
			}
			origin := scheme + "://" + r.Host
			return origin, origin, "", r.Host
		}
	}
	return "http://127.0.0.1:8104", "http://127.0.0.1:8104", "", "127.0.0.1:8104"
}

// IsCustomDomainRequest reports whether the incoming request arrived on the
// configured DROP_CUSTOM_DOMAIN (dedicated to public short-link redirects).
func IsCustomDomainRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	customDomain := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(os.Getenv("DROP_CUSTOM_DOMAIN")), "."))
	if customDomain == "" {
		return false
	}
	primaryDomain := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(firstEnv("DROP_DOMAIN", "POCKETCONTEXT_DOMAIN")), "."))
	if customDomain == primaryDomain {
		return false
	}
	host := requestHost(r)
	return host != "" && host == customDomain
}

func requestHost(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("X-Forwarded-Host"))
	if raw == "" {
		raw = strings.TrimSpace(r.Host)
	}
	if idx := strings.IndexByte(raw, ','); idx >= 0 {
		raw = strings.TrimSpace(raw[:idx])
	}
	if h, _, err := net.SplitHostPort(raw); err == nil {
		raw = h
	}
	return strings.ToLower(strings.TrimSuffix(raw, "."))
}

func firstEnv(names ...string) string {
	for _, n := range names {
		if v := os.Getenv(n); v != "" {
			return v
		}
	}
	return ""
}

func validKey(k string) bool {
	return keyPattern.MatchString(k) && !ReservedKeys[strings.ToLower(k)]
}

func validHTTPURL(raw string) bool {
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func validRequiredURL(raw string) bool {
	return raw != "" && validHTTPURL(raw)
}

func randomShortKey(length int) string {
	const alphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	buf := make([]byte, length)
	_, _ = rand.Read(buf)
	out := make([]byte, length)
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out)
}

func hashLinkPassword(plain string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	saltHex := hex.EncodeToString(salt)
	sum := sha256.Sum256([]byte(saltHex + ":" + plain))
	return saltHex + ":" + hex.EncodeToString(sum[:])
}

func verifyLinkPassword(stored, candidate string) bool {
	saltHex, hashHex, ok := strings.Cut(stored, ":")
	if !ok || saltHex == "" || hashHex == "" {
		return false
	}
	sum := sha256.Sum256([]byte(saltHex + ":" + candidate))
	got := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(got), []byte(hashHex)) == 1
}

// appendUTMParams merges non-empty UTM params onto targetURL without clobbering
// existing query parameters unless the UTM parameter is explicitly set on the link.
func appendUTMParams(targetURL string, link ShortLink) string {
	if link.UTMSource == "" && link.UTMMedium == "" && link.UTMCampaign == "" && link.UTMTerm == "" && link.UTMContent == "" {
		return targetURL
	}
	u, err := url.Parse(targetURL)
	if err != nil {
		return targetURL
	}
	q := u.Query()
	setIf := func(k, v string) {
		if v != "" {
			q.Set(k, v)
		}
	}
	setIf("utm_source", link.UTMSource)
	setIf("utm_medium", link.UTMMedium)
	setIf("utm_campaign", link.UTMCampaign)
	setIf("utm_term", link.UTMTerm)
	setIf("utm_content", link.UTMContent)
	u.RawQuery = q.Encode()
	return u.String()
}
