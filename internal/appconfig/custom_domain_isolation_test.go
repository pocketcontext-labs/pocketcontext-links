package appconfig

import (
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/pocketcontext-labs/pocketcontext-core/appserver"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/linksruntime"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/pocketcontext/server"
)

func TestHostedCustomDomainTwoOriginIsolation(t *testing.T) {
	const (
		primaryDomain = "links-demo.example.test"
		customDomain  = "go.customer.example"
		ownerEmail    = "owner@example.test"
	)
	t.Setenv("DROP_DOMAIN", primaryDomain)
	t.Setenv("DROP_CUSTOM_DOMAIN", customDomain)

	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)

	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatal(err)
	}
	owner := core.NewRecord(users)
	owner.SetEmail(ownerEmail)
	owner.SetPassword("a very strong synthetic password")
	owner.SetVerified(true)
	if err := app.Save(owner); err != nil {
		t.Fatal(err)
	}
	token, err := owner.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	projectDir := t.TempDir()
	cacheDir := t.TempDir()
	p := &appserver.Project{Dir: projectDir, DB: filepath.Join(projectDir, "links.db"), Cache: cacheDir}
	server.RegisterDatabase(app, filepath.Join(root, "server.json"), filepath.Join(app.DataDir(), "data.db"))
	bindPublicGuards(app)
	if err := linksruntime.Register(app, appserver.RegisterContext{Project: p, LivePath: filepath.Join(app.DataDir(), "data.db")}); err != nil {
		t.Fatal(err)
	}

	readerDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(readerDir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(readerDir, "index.html"), []byte("<!doctype html><title>Links Studio</title><body>STUDIO_UI</body>"), 0o644); err != nil {
		t.Fatal(err)
	}

	hostedCfg := &appserver.HostedConfig{
		OwnerEmail:        ownerEmail,
		SendSignInCode:    func(string) error { return nil },
		IdentityLoginPath: "/api/drop/sign-in",
		IdentityLogin: &appserver.HostedIdentityLogin{
			Binding: appserver.HostedIdentityBinding{
				Issuer: "https://issuer.example", Audience: "links-guest", Subject: "owner-1",
				Keys: map[string]*rsa.PublicKey{"active": {}},
			},
			AuthorizationURL: "https://issuer.example/oidc/authorize",
			TokenURL:         "https://issuer.example/oidc/token",
			RedirectURL:      "https://" + primaryDomain + "/",
		},
	}

	ts, err := Runtime.NewTestServer(app, appserver.TestServerOptions{
		Domain:            primaryDomain,
		PublicOnlyDomains: []string{customDomain},
		Cache:             cacheDir,
		Hosted:            true,
		MCP:               true,
		HostedConfig:      hostedCfg,
		ReaderDir:         readerDir,
		MCPHandler:        http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.OnTerminate().Trigger(&core.TerminateEvent{App: app}) })

	// Create a short link and root redirect via the authenticated primary origin API.
	for _, body := range []string{
		`{"op":"settings.domain.set","input":{"root_redirect_url":"https://customer.example/home"}}`,
		`{"op":"link.create","input":{"key":"launch","url":"https://customer.example/product"}}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "https://"+primaryDomain+"/api/links/write", strings.NewReader(body))
		req.Host = primaryDomain
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		ts.Public().ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("links write failed: %d %s", w.Code, w.Body.String())
		}
	}

	// 1. Custom domain redirects root and short links, never serving Studio UI.
	rootW := httptest.NewRecorder()
	rootReq := httptest.NewRequest(http.MethodGet, "https://"+customDomain+"/", nil)
	rootReq.Host = customDomain
	ts.Public().ServeHTTP(rootW, rootReq)
	if rootW.Code != http.StatusFound || rootW.Header().Get("Location") != "https://customer.example/home" {
		t.Fatalf("custom domain /: code=%d loc=%q", rootW.Code, rootW.Header().Get("Location"))
	}

	shortW := httptest.NewRecorder()
	shortReq := httptest.NewRequest(http.MethodGet, "https://"+customDomain+"/launch", nil)
	shortReq.Host = customDomain
	ts.Public().ServeHTTP(shortW, shortReq)
	if shortW.Code != http.StatusFound || shortW.Header().Get("Location") != "https://customer.example/product" {
		t.Fatalf("custom domain /launch: code=%d loc=%q", shortW.Code, shortW.Header().Get("Location"))
	}

	// 2. Custom domain returns neutral 404 with zero PocketContext brand strings for all MCP/OAuth/bundle/admin routes.
	blocked := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/mcp", ""},
		{http.MethodPost, "/mcp", "{}"},
		{http.MethodDelete, "/mcp", ""},
		{http.MethodGet, "/.well-known/oauth-protected-resource", ""},
		{http.MethodGet, "/.well-known/oauth-protected-resource/mcp", ""},
		{http.MethodGet, "/.well-known/oauth-authorization-server", ""},
		{http.MethodGet, "/oauth/authorize", ""},
		{http.MethodPost, "/oauth/register", `{"redirect_uris":["https://client.example/cb"]}`},
		{http.MethodPost, "/oauth/token", ""},
		{http.MethodGet, "/oauth/connections", ""},
		{http.MethodGet, "/oauth/app.js", ""},
		{http.MethodGet, "/bundle", ""},
		{http.MethodGet, "/bundle/", ""},
		{http.MethodGet, "/bundle/login", ""},
		{http.MethodGet, "/bundle/login.js", ""},
		{http.MethodGet, "/api/", ""},
		{http.MethodGet, "/api/bundle/auth-mode", ""},
		{http.MethodGet, "/api/bundle/instance", ""},
		{http.MethodGet, "/api/context/maintenance", ""},
		{http.MethodPost, "/api/links/read", `{"op":"workspace.info"}`},
		{http.MethodGet, "/api/drop/sign-in", ""},
		{http.MethodPost, "/api/drop/sign-in", `{"code":"a","state":"b"}`},
		{http.MethodPost, "/api/collections/users/request-otp", `{"email":"owner@example.test"}`},
		{http.MethodPost, "/api/collections/users/auth-with-otp-code", `{"otpId":"a","code":"123456"}`},
		{http.MethodGet, "/_/", ""},
		{http.MethodGet, "/_", ""},
	}
	for _, tc := range blocked {
		req := httptest.NewRequest(tc.method, "https://"+customDomain+tc.path, strings.NewReader(tc.body))
		req.Host = customDomain
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		ts.Public().ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("custom domain %s %s: status=%d, want 404 (body=%q)", tc.method, tc.path, w.Code, w.Body.String())
		}
		if strings.Contains(strings.ToLower(w.Body.String()), "pocketcontext") {
			t.Fatalf("custom domain %s %s leaked brand in body: %q", tc.method, tc.path, w.Body.String())
		}
		if w.Header().Get("WWW-Authenticate") != "" {
			t.Fatalf("custom domain %s %s leaked WWW-Authenticate: %q", tc.method, tc.path, w.Header().Get("WWW-Authenticate"))
		}
		for k, vals := range w.Header() {
			if strings.Contains(strings.ToLower(k), "pocketcontext") {
				t.Fatalf("custom domain %s %s leaked brand in header key %q", tc.method, tc.path, k)
			}
			for _, v := range vals {
				if strings.Contains(strings.ToLower(v), "pocketcontext") {
					t.Fatalf("custom domain %s %s leaked brand in header %s=%q", tc.method, tc.path, k, v)
				}
			}
		}
	}

	// 3. Primary Drop domain keeps Studio UI, OAuth discovery, MCP, and federated sign-in working normally.
	studioW := httptest.NewRecorder()
	studioReq := httptest.NewRequest(http.MethodGet, "https://"+primaryDomain+"/", nil)
	studioReq.Host = primaryDomain
	ts.Public().ServeHTTP(studioW, studioReq)
	if studioW.Code != http.StatusOK || !strings.Contains(studioW.Body.String(), "STUDIO_UI") {
		t.Fatalf("primary /: code=%d body=%q", studioW.Code, studioW.Body.String())
	}

	prW := httptest.NewRecorder()
	prReq := httptest.NewRequest(http.MethodGet, "https://"+primaryDomain+"/.well-known/oauth-protected-resource/mcp", nil)
	prReq.Host = primaryDomain
	ts.Public().ServeHTTP(prW, prReq)
	if prW.Code != http.StatusOK {
		t.Fatalf("primary protected-resource = %d %s", prW.Code, prW.Body.String())
	}
	var pr map[string]any
	if err := json.Unmarshal(prW.Body.Bytes(), &pr); err != nil {
		t.Fatal(err)
	}
	if pr["resource"] != "https://"+primaryDomain+"/mcp" || pr["resource_name"] != "PocketContext Links" {
		t.Fatalf("unexpected primary protected-resource: %+v", pr)
	}

	asW := httptest.NewRecorder()
	asReq := httptest.NewRequest(http.MethodGet, "https://"+primaryDomain+"/.well-known/oauth-authorization-server", nil)
	asReq.Host = primaryDomain
	ts.Public().ServeHTTP(asW, asReq)
	if asW.Code != http.StatusOK || !strings.Contains(asW.Body.String(), `"issuer":"https://`+primaryDomain+`"`) {
		t.Fatalf("primary auth-server = %d %s", asW.Code, asW.Body.String())
	}

	authzW := httptest.NewRecorder()
	authzReq := httptest.NewRequest(http.MethodGet, "https://"+primaryDomain+"/oauth/authorize", nil)
	authzReq.Host = primaryDomain
	ts.Public().ServeHTTP(authzW, authzReq)
	if authzW.Code != http.StatusBadRequest {
		t.Fatalf("primary /oauth/authorize = %d, want 400", authzW.Code)
	}

	mcpW := httptest.NewRecorder()
	mcpReq := httptest.NewRequest(http.MethodPost, "https://"+primaryDomain+"/mcp", strings.NewReader("{}"))
	mcpReq.Host = primaryDomain
	ts.Public().ServeHTTP(mcpW, mcpReq)
	if mcpW.Code != http.StatusUnauthorized || !strings.Contains(mcpW.Header().Get("WWW-Authenticate"), "https://"+primaryDomain+"/.well-known/oauth-protected-resource/mcp") {
		t.Fatalf("primary /mcp = %d hdr=%q", mcpW.Code, mcpW.Header().Get("WWW-Authenticate"))
	}

	idW := httptest.NewRecorder()
	idReq := httptest.NewRequest(http.MethodGet, "https://"+primaryDomain+"/api/drop/sign-in", nil)
	idReq.Host = primaryDomain
	ts.Public().ServeHTTP(idW, idReq)
	if idW.Code != http.StatusSeeOther {
		t.Fatalf("primary /api/drop/sign-in = %d, want 303", idW.Code)
	}
}
