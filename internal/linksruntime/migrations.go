package linksruntime

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	// Compatibility no-op for early 0.1.x dev databases so in-place upgrades to
	// the Dub-style 0.2.x schema succeed cleanly.
	m.Register(func(core.App) error { return nil }, nil, "1770000100_links_initial.go")

	m.Register(func(app core.App) error {
		ensureCollection := func(name string, fields []core.Field, _ []string) error {
			col, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				col = core.NewBaseCollection(name)
			}
			for _, f := range fields {
				if col.Fields.GetByName(f.GetName()) == nil {
					col.Fields.Add(f)
				}
			}
			return app.Save(col)
		}

		if err := ensureCollection("short_links", []core.Field{
			&core.TextField{Name: "key", Required: true},
			&core.TextField{Name: "url", Required: true},
			&core.TextField{Name: "title"},
			&core.TextField{Name: "description"},
			&core.TextField{Name: "image_asset_id"},
			&core.TextField{Name: "image_url"},
			&core.BoolField{Name: "proxy"},
			&core.TextField{Name: "utm_source"},
			&core.TextField{Name: "utm_medium"},
			&core.TextField{Name: "utm_campaign"},
			&core.TextField{Name: "utm_term"},
			&core.TextField{Name: "utm_content"},
			&core.TextField{Name: "password_hash"},
			&core.BoolField{Name: "has_password"},
			&core.TextField{Name: "expires_at"},
			&core.TextField{Name: "expired_url"},
			&core.TextField{Name: "ios_url"},
			&core.TextField{Name: "android_url"},
			&core.TextField{Name: "geo_json"},
			&core.TextField{Name: "folder_id"},
			&core.TextField{Name: "tags_json"},
			&core.TextField{Name: "comments"},
			&core.BoolField{Name: "do_index"},
			&core.BoolField{Name: "public_stats"},
			&core.NumberField{Name: "clicks_count"},
			&core.TextField{Name: "last_clicked_at"},
			&core.TextField{Name: "disabled_at"},
			&core.TextField{Name: "archived_at"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		}, []string{"key", "folder_id", "archived_at", "clicks_count"}); err != nil {
			return err
		}

		if err := ensureCollection("link_clicks", []core.Field{
			&core.TextField{Name: "link_id", Required: true},
			&core.TextField{Name: "key"},
			&core.TextField{Name: "country"},
			&core.TextField{Name: "device"},
			&core.TextField{Name: "os"},
			&core.TextField{Name: "browser"},
			&core.TextField{Name: "referer"},
			&core.TextField{Name: "utm_source"},
			&core.TextField{Name: "utm_medium"},
			&core.TextField{Name: "utm_campaign"},
			&core.TextField{Name: "utm_term"},
			&core.TextField{Name: "utm_content"},
			&core.BoolField{Name: "qr"},
			&core.BoolField{Name: "bot"},
			&core.AutodateField{Name: "created", OnCreate: true},
		}, []string{"link_id", "created", "country", "device", "referer"}); err != nil {
			return err
		}

		if err := ensureCollection("link_tags", []core.Field{
			&core.TextField{Name: "name", Required: true},
			&core.TextField{Name: "color"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		}, []string{"name"}); err != nil {
			return err
		}

		if err := ensureCollection("link_folders", []core.Field{
			&core.TextField{Name: "name", Required: true},
			&core.TextField{Name: "description"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		}, []string{"name"}); err != nil {
			return err
		}

		if err := ensureCollection("utm_templates", []core.Field{
			&core.TextField{Name: "name", Required: true},
			&core.TextField{Name: "utm_source"},
			&core.TextField{Name: "utm_medium"},
			&core.TextField{Name: "utm_campaign"},
			&core.TextField{Name: "utm_term"},
			&core.TextField{Name: "utm_content"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		}, []string{"name"}); err != nil {
			return err
		}

		if err := ensureCollection("link_assets", []core.Field{
			&core.TextField{Name: "link_id"},
			&core.TextField{Name: "kind"},
			&core.TextField{Name: "sha256", Required: true},
			&core.TextField{Name: "storage_key", Required: true},
			&core.TextField{Name: "mime_type", Required: true},
			&core.NumberField{Name: "size_bytes"},
			&core.TextField{Name: "archived_at"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		}, []string{"link_id", "sha256"}); err != nil {
			return err
		}

		if err := ensureCollection("link_audit_events", []core.Field{
			&core.TextField{Name: "link_id"},
			&core.TextField{Name: "event_type", Required: true},
			&core.TextField{Name: "actor"},
			&core.TextField{Name: "reported_agent"},
			&core.TextField{Name: "detail_json"},
			&core.AutodateField{Name: "created", OnCreate: true},
		}, []string{"link_id", "created"}); err != nil {
			return err
		}

		if _, err := app.DB().NewQuery(`
			CREATE TABLE IF NOT EXISTS _links_settings (
				key TEXT PRIMARY KEY NOT NULL,
				value TEXT NOT NULL DEFAULT '',
				updated TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
			);
			CREATE TABLE IF NOT EXISTS _links_idempotency (
				key TEXT PRIMARY KEY NOT NULL,
				op TEXT NOT NULL,
				response_json TEXT NOT NULL,
				created TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
			);
			CREATE UNIQUE INDEX IF NOT EXISTS idx_short_links_key_unique ON short_links(key) WHERE archived_at = '';
			CREATE INDEX IF NOT EXISTS idx_short_links_folder ON short_links(folder_id);
			CREATE INDEX IF NOT EXISTS idx_short_links_clicks ON short_links(clicks_count);
			CREATE INDEX IF NOT EXISTS idx_link_clicks_link_created ON link_clicks(link_id, created);
			CREATE INDEX IF NOT EXISTS idx_link_clicks_country ON link_clicks(country);
			CREATE INDEX IF NOT EXISTS idx_link_assets_link ON link_assets(link_id);
			CREATE INDEX IF NOT EXISTS idx_link_audit_link ON link_audit_events(link_id, created);
		`).Execute(); err != nil {
			return err
		}
		return nil
	}, nil, "1825000001_dub_short_links.js")
}
