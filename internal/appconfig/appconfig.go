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
		ConnectionsHTML: `<p>These apps can read, search, query, create, edit, pause, and archive your short links, campaigns, placements, tags, and UTM templates and inspect click analytics through MCP tools. Revoke access to disconnect an app.</p>`,
		RequestHTML:     `<p>This assistant will be able to read, search, query, create, edit, pause, archive, and delete short links, campaigns, placements, tags, and UTM templates and inspect click analytics (no server administration or shell access).</p>`,
		SignInHTML:      `If you are not signed in, open your fresh {{.Product}} sign-in link in another tab of this browser, then return here. You can also <a href="/" target="_blank" rel="noopener">open PocketContext Links</a> and sign in.`,
		Page: appserver.OAuthPage{
			BrandHTML:        oauthBrandHTML,
			SignInPath:       "/#/signin",
			ConnectionsPath:  "/#/connect",
			ConnectionsLabel: "Connect & MCP",
		},
	},
	BudgetExhausted: "Request budget exhausted. Retry after the indicated delay.",
	OTPSubject:      "Log in to PocketContext Links",
	OTPSenderName:   "PocketContext Links",
	OTPLoginPath:    "/#/login",
	OTPCodeEmail:    signInCodeEmail,
}

// The OAuth consent page's strict CSP loads no external images, so the compact
// product icon is inline SVG using pocketcontext-core's accent tokens.
const oauthBrandHTML = `<div class="brand"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" width="22" height="22" aria-hidden="true"><rect x="2" y="2" width="28" height="28" rx="8" fill="var(--accent)"/><rect x="7" y="7" width="8" height="8" rx="2.2" fill="var(--accent-text)"/><rect x="17" y="7" width="8" height="12" rx="2.2" fill="var(--accent-text)" opacity="0.88"/><rect x="7" y="17" width="8" height="8" rx="2.2" fill="var(--accent-text)" opacity="0.72"/><rect x="17" y="21" width="8" height="4" rx="1.8" fill="var(--accent-text)" opacity="0.95"/></svg><span>PocketContext Links</span></div>`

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
