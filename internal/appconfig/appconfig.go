// Package appconfig holds everything that makes this server PocketContext Links
// rather than another application of pocketcontext-core: identity, public route
// allowlist, maintenance reads, copy and hooks.
package appconfig

import (
	"fmt"
	"html"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/pocketcontext-labs/pocketcontext-core/appidentity"
	"github.com/pocketcontext-labs/pocketcontext-core/appserver"
	"github.com/pocketcontext-labs/pocketcontext-core/maintenance"
	"github.com/pocketcontext-labs/pocketcontext-core/mcpobserve"
	"github.com/pocketcontext-labs/pocketcontext-core/profiles"

	assets "github.com/pocketcontext-labs/pocketcontext-links"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/buildinfo"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/linksruntime"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/pocketcontext/server"
)

// Identity names PocketContext Links everywhere.
var Identity = appidentity.Identity{
	AppID:             "pocketcontext-links",
	DisplayName:       "Links",
	Command:           "pocketcontext-links",
	SkillName:         "pocketcontext-links",
	Marker:            ".pocketcontext-links",
	RouterMarker:      ".pocketcontext-links-router",
	RegistryNamespace: "pocketcontext-links",
	CacheRoot:         "pocketcontext-links",
	SocketHost:        "pocketcontext-links.internal",
	SocketDirPrefix:   "pocketcontext-links",
	DefaultPort:       8104,
	DatabaseFile:      "links.db",
	ConfigFile:        "pocketcontext-links.json",
	EnvPrefix:         "POCKETCONTEXT_LINKS",
	LocalKeyHeader:    "X-PocketContext-Links-Local-Key",
	LocalAccountEmail: "account@local.invalid",
	ReaderStorageKey:  "pocketcontext.links.reader.auth",
}

func signInCodeEmail(m appserver.OTPCodeEmail) (subject, body, plain string) {
	code := html.EscapeString(m.Code)
	domain := html.EscapeString(m.Domain)
	link := html.EscapeString(m.Link)
	subject = m.Code + " is your PocketContext Links sign-in code"
	body = `<!doctype html><html><body style="margin:0;padding:0;background:#ffffff">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#ffffff"><tr><td align="center" style="padding:48px 24px">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:440px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;color:#111827">` +
		`<tr><td align="center" style="font-size:44px;line-height:52px;font-weight:700;letter-spacing:4px;color:#111827">` + code + `</td></tr>` +
		`<tr><td align="center" style="padding-top:8px;font-size:18px;line-height:26px;color:#111827">is your PocketContext Links sign-in code.</td></tr>` +
		`<tr><td align="center" style="padding-top:16px;font-size:15px;line-height:22px;color:#374151">The code expires in 15 minutes.</td></tr>` +
		`<tr><td align="center" style="padding-top:24px;font-size:13px;line-height:20px;color:#6b7280">Never share this code or enter it anywhere other than <a href="https://` + domain + `">` + domain + `</a>.</td></tr>` +
		`<tr><td align="center" style="padding-top:16px;font-size:13px;line-height:20px;color:#6b7280">Or open this link: <a href="` + link + `">Log in to PocketContext Links</a></td></tr>` +
		`</table></td></tr></table></body></html>`
	plain = m.Code + "\n\nEnter this code on https://" + m.Domain + " to sign in to PocketContext Links. It expires in 15 minutes.\n\nOr open: " + m.Link + "\n"
	return subject, body, plain
}

// Text is the copy shown to people.
var Text = appserver.Text{
	AccountName:        "PocketContext Links",
	LegacyRecreateHint: "Use the release that created it, or start a new project with `pocketcontext-links init --db NEW_PATH`",
	OAuthResourceName:  "PocketContext Links",
	OAuthConsent: appserver.OAuthConsentText{
		ConnectionsHTML: `<p>These apps can read, search, query, create, edit, layout, publish, and archive your link pages and inspect analytics and visitor entries through MCP tools. Revoke access to disconnect an app.</p>`,
		RequestHTML:     `<p><strong>{{.Name}}</strong> is asking to read, search, query, create, edit, publish, unpublish, and archive link pages and inspect insights and entries in this workspace.</p><p>This does not grant server administration, shell, or arbitrary file access.</p>`,
		SignInHTML:      `If you are not signed in, open your fresh {{.Product}} sign-in link in another tab of this browser, then return here. You can also <a href="/" target="_blank" rel="noopener">open PocketContext Links</a> and sign in.`,
		Page: appserver.OAuthPage{
			CSS:             oauthPageCSS,
			BrandHTML:       oauthBrandHTML,
			SignInPath:      "/#/signin",
			ConnectionsPath: "/#/connect",
		},
	},
	BudgetExhausted: "Request budget exhausted. Retry after the indicated delay.",
	OTPSubject:      "Log in to PocketContext Links",
	OTPSenderName:   "PocketContext Links",
	OTPLoginPath:    "/#/login",
	OTPCodeEmail:    signInCodeEmail,
}

// The OAuth consent page's strict CSP loads no external images or fonts, so the
// logo is inline SVG and typography uses system sans-serif matching Forms' UI.
// No text is under 16px so iOS Safari never zooms on focus.
const oauthBrandHTML = `<div class="links-brand"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" width="32" height="32" aria-hidden="true"><rect x="2" y="2" width="28" height="28" rx="8" fill="#182026"/><rect x="7" y="7" width="8" height="8" rx="2.2" fill="#ffffff"/><rect x="17" y="7" width="8" height="8" rx="2.2" fill="#c8f169"/><rect x="7" y="17" width="18" height="8" rx="2.2" fill="#ffffff" opacity="0.88"/></svg><div><span>PocketContext</span><strong>Links</strong></div></div>`

const oauthPageCSS = `:root{color-scheme:light}
*{box-sizing:border-box}
[hidden]{display:none!important}
html{background:#f8f9fa}
body{margin:0 auto;min-height:100dvh;max-width:420px;padding:36px 24px;display:flex;flex-direction:column;justify-content:center;background:radial-gradient(ellipse at 50% 20%,#275d450d,transparent 65%);color:#43505b;font:16px/1.6 Inter,ui-sans-serif,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;overflow-wrap:anywhere}
.links-brand{display:inline-flex;align-items:center;gap:10px;margin-bottom:28px}
.links-brand svg{display:block;flex-shrink:0}
.links-brand span{display:block;color:#182026;font:600 16px/1.2 Inter,ui-sans-serif,sans-serif;letter-spacing:-.2px}
.links-brand strong{display:block;margin-top:2px;color:#275d45;font:600 12px/1.1 Inter,ui-sans-serif,sans-serif;letter-spacing:.16em;text-transform:uppercase}
h1{margin:0 0 18px;color:#182026;font:600 28px/1.2 Inter,ui-sans-serif,sans-serif;letter-spacing:-.5px}
p{margin:0 0 14px}
p strong{color:#182026;font-weight:600}
small{display:block;margin:0 0 24px;color:#5c6b77;font-size:16px}
button,a{font:inherit;-webkit-tap-highlight-color:transparent;touch-action:manipulation}
button{cursor:pointer}
button:disabled{opacity:.6;cursor:wait}
a{color:#275d45}
#approve,#signin{display:block;width:100%;padding:12px 18px;border:0;border-radius:8px;background:#275d45;color:#ffffff;font-weight:550;text-align:center;text-decoration:none}
#approve:hover,#signin:hover{background:#1f4c38}
#deny{display:block;margin:8px auto 0;padding:10px 12px;border:0;background:none;color:#5c6b77;text-decoration:underline}
#message{margin:14px 0;color:#b42318;white-space:pre-wrap}
#message:empty{display:none}
#signin+p,#message+p{margin-top:24px;text-align:center}
button:focus-visible,a:focus-visible{outline:2px solid #275d45;outline-offset:3px}`

// Observe lists the diagnostic labels of the MCP tools and the routes they call.
var Observe = mcpobserve.Policy{
	Tools:     strings.Fields("links_read links_search links_schema links_query links_write"),
	APIRoutes: strings.Fields("/api/context/schema /api/context/query /api/context/search /api/links/read /api/links/agent-write"),
}

// Policy returns the public routes, maintenance reads, budgets, and observability lists.
func Policy() appserver.Policy {
	return appserver.Policy{
		Accounts:         appserver.AccountsSingle,
		AllowPublicUIDev: true,
		PublicRoute:      PublicRoute,
		Maintenance: maintenance.Policy{
			ReadPosts: map[string]bool{
				"/api/context/query":  true,
				"/api/context/search": true,
				"/api/links/read":     true,
			},
			ReadGets: map[string]bool{
				"/api/context/schema": true,
			},
		},
		Observe:         Observe,
		OAuthScope:      "links",
		PublicBodyLimit: 110 << 20,
		Hosted: appserver.HostedBudget{
			Label:     "links",
			Burst:     1200,
			PerSecond: 100,
		},
		Legacy: appserver.LegacySchema{
			Migrations:  []string{},
			Tables:      []string{},
			Description: "unsupported",
		},
	}
}

// Hooks returns the product code at each point the server diverges.
func Hooks() appserver.Hooks {
	return appserver.Hooks{
		PreRegister: func(app core.App, _ *appserver.Project, opts appserver.ServeOptions) error {
			if opts.HTTPSDomain == "" {
				return nil
			}
			cfg, err := LoadPublicConfig()
			if err != nil {
				return fmt.Errorf("public mode refused: %w", err)
			}
			if opts.Hosted {
				return nil
			}
			app.OnServe().BindFunc(func(e *core.ServeEvent) error {
				if err := checkPublicReady(e.App, cfg); err != nil {
					return fmt.Errorf("public mode refused: %w", err)
				}
				return e.Next()
			})
			return nil
		},
		Register: func(app core.App, ctx appserver.RegisterContext) error {
			data, err := assets.Assets.ReadFile("server.json")
			if err != nil {
				return err
			}
			server.RegisterDatabaseBytes(app, data, ctx.LivePath)
			bindPublicGuards(app)
			return linksruntime.Register(app, ctx)
		},
		MCPRedirectExceptions: linksruntime.MCPRedirectExceptions,
	}
}

// Runtime is the one validated runtime of this process.
var Runtime = mustRuntime()

// Profiles is this application's private profile registry.
var Profiles *profiles.Store = Runtime.Profiles()

func mustRuntime() *appserver.Runtime {
	rt, err := NewRuntime(Hooks(), Policy())
	if err != nil {
		panic(err)
	}
	return rt
}

// NewRuntime builds a validated pocketcontext-core runtime with custom hooks and policy.
func NewRuntime(hooks appserver.Hooks, policy appserver.Policy) (*appserver.Runtime, error) {
	return appserver.New(appserver.Config{
		Identity: Identity, Version: buildinfo.Version, Commit: buildinfo.Commit, Assets: assets.Assets,
		Policy: policy, Hooks: hooks, Text: Text,
	})
}
