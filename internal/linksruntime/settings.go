package linksruntime

import (
	"encoding/json"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	settingMCPRedirectExceptions = "mcp_redirect_exceptions"
	settingDomainSettings        = "domain_settings"
)

func getSettingValue(app core.App, key string) string {
	var raw string
	_ = app.DB().NewQuery("SELECT value FROM _links_settings WHERE key={:k}").
		Bind(dbx.Params{"k": key}).Row(&raw)
	return raw
}

func setSettingValue(app core.App, key, value string) error {
	_, err := app.DB().NewQuery(`INSERT INTO _links_settings(key, value, updated)
		VALUES({:k}, {:v}, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated=CURRENT_TIMESTAMP`).
		Bind(dbx.Params{"k": key, "v": value}).Execute()
	return err
}

func getDomainSettings(app core.App) DomainSettings {
	var ds DomainSettings
	if raw := getSettingValue(app, settingDomainSettings); raw != "" {
		_ = json.Unmarshal([]byte(raw), &ds)
	}
	return ds
}

func setDomainSettings(app core.App, ds DomainSettings) error {
	ds.RootRedirectURL = strings.TrimSpace(ds.RootRedirectURL)
	ds.NotFoundURL = strings.TrimSpace(ds.NotFoundURL)
	ds.ExpiredURL = strings.TrimSpace(ds.ExpiredURL)
	if !validHTTPURL(ds.RootRedirectURL) {
		return badRequest("root_redirect_url must be a valid http(s) URL.")
	}
	if !validHTTPURL(ds.NotFoundURL) {
		return badRequest("not_found_url must be a valid http(s) URL.")
	}
	if !validHTTPURL(ds.ExpiredURL) {
		return badRequest("expired_url must be a valid http(s) URL.")
	}
	raw, _ := json.Marshal(ds)
	return setSettingValue(app, settingDomainSettings, string(raw))
}

func getMCPRedirectExceptions(app core.App) []string {
	raw := getSettingValue(app, settingMCPRedirectExceptions)
	if raw == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []string{}
	}
	return out
}

// MCPRedirectExceptions returns custom OAuth redirect URI exceptions configured by the owner.
func MCPRedirectExceptions(app core.App) ([]string, error) {
	return getMCPRedirectExceptions(app), nil
}

func setMCPRedirectExceptions(app core.App, uris []string) error {
	cleaned := make([]string, 0, len(uris))
	seen := map[string]bool{}
	for _, u := range uris {
		u = strings.TrimSpace(u)
		if u == "" || len(u) > 512 {
			continue
		}
		if !strings.Contains(u, "://") {
			return badRequest("Invalid redirect URI: " + u)
		}
		if !seen[u] {
			seen[u] = true
			cleaned = append(cleaned, u)
		}
	}
	if len(cleaned) > 32 {
		return badRequest("At most 32 redirect URI exceptions are allowed.")
	}
	raw, _ := json.Marshal(cleaned)
	return setSettingValue(app, settingMCPRedirectExceptions, string(raw))
}
