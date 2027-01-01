package appconfig

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pocketcontext-labs/pocketcontext-links/internal/pocketcontext/server"
	"github.com/pocketcontext-labs/pocketcontext-links/internal/pocketcontext/sqlread"
)

var sqliteTagOptions = map[string]string{
	"sqlite_math_functions": "ENABLE_MATH_FUNCTIONS",
	"sqlite_percentile":     "ENABLE_PERCENTILE",
	"sqlite_fts5":           "ENABLE_FTS5",
}

var forbiddenSQLiteTags = []string{"sqlite_icu", "icu", "sqlite_userauth", "sqlite_allow_uri_authority", "sqlite_secure_delete",
	"sqlite_secure_delete_fast", "sqlite_vacuum_full", "sqlite_vacuum_incr", "sqlite_foreign_keys", "sqlite_app_armor", "sqlite_os_trace"}

func buildTags(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "build-tags.txt"))
	if err != nil {
		t.Fatal(err)
	}
	tags := map[string]bool{}
	for _, tag := range strings.Split(strings.TrimSpace(string(data)), ",") {
		tags[tag] = true
	}
	return tags
}

func TestSQLiteCompileOptions(t *testing.T) {
	tags := buildTags(t)
	for tag := range sqliteTagOptions {
		if !tags[tag] {
			t.Errorf("build-tags.txt lacks %s", tag)
		}
	}
	for tag := range tags {
		if strings.HasPrefix(tag, "sqlite_") {
			if _, known := sqliteTagOptions[tag]; !known {
				t.Errorf("build-tags.txt enables %s, which this test does not check", tag)
			}
		}
	}
	for _, tag := range forbiddenSQLiteTags {
		if tags[tag] {
			t.Errorf("build-tags.txt must not enable %s", tag)
		}
	}

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	rows, err := db.Query("SELECT compile_options FROM pragma_compile_options")
	if err != nil {
		t.Fatal(err)
	}
	options := map[string]bool{}
	for rows.Next() {
		var option string
		if err := rows.Scan(&option); err != nil {
			t.Fatal(err)
		}
		option, _, _ = strings.Cut(option, "=")
		options[option] = true
	}
	rows.Close()
	for tag, option := range sqliteTagOptions {
		if option != "" && !options[option] {
			t.Errorf("%s: compile option %s missing", tag, option)
		}
	}
	for _, option := range []string{"USER_AUTHENTICATION", "SECURE_DELETE", "ENABLE_ICU", "DEFAULT_FOREIGN_KEYS", "ENABLE_API_ARMOR"} {
		if options[option] {
			t.Errorf("unexpected compile option %s", option)
		}
	}
	for _, statement := range []string{
		"SELECT round(sqrt(16) + pi(), 2)",
		"SELECT median(value) FROM json_each('[1,2,9]')",
		"CREATE VIRTUAL TABLE probe_fts USING fts5(body)",
		"CREATE TABLE probe(id INTEGER PRIMARY KEY, v)",
		"INSERT INTO probe(v) VALUES (1), (2)",
		"SELECT count(*) FROM pragma_function_list",
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Errorf("%s: %v", statement, err)
		}
	}
}

func TestSQLReaderDeniesSQLiteInternalsAndSecrets(t *testing.T) {
	cfg, err := server.LoadConfig(filepath.Join("..", "..", "server.json"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "data.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`PRAGMA journal_mode=WAL;
		CREATE TABLE users(id TEXT PRIMARY KEY, email TEXT, password TEXT, tokenKey TEXT);
		CREATE TABLE short_links(id TEXT PRIMARY KEY, key TEXT, url TEXT, title TEXT, description TEXT, image_asset_id TEXT, image_url TEXT, proxy INTEGER, utm_source TEXT, utm_medium TEXT, utm_campaign TEXT, utm_term TEXT, utm_content TEXT, password_hash TEXT, has_password INTEGER, expires_at TEXT, expired_url TEXT, ios_url TEXT, android_url TEXT, geo_json TEXT, campaign_id TEXT, tags_json TEXT, note TEXT, do_index INTEGER, public_stats INTEGER, clicks_count INTEGER, last_clicked_at TEXT, disabled_at TEXT, archived_at TEXT, created TEXT, updated TEXT);
		CREATE TABLE link_clicks(id TEXT PRIMARY KEY, link_id TEXT, key TEXT, country TEXT, device TEXT, os TEXT, browser TEXT, referer TEXT, utm_source TEXT, utm_medium TEXT, utm_campaign TEXT, utm_term TEXT, utm_content TEXT, qr INTEGER, bot INTEGER, created TEXT);
		CREATE TABLE link_tags(id TEXT PRIMARY KEY, name TEXT, color TEXT, created TEXT, updated TEXT);
		CREATE TABLE campaigns(id TEXT PRIMARY KEY, name TEXT, description TEXT, created TEXT, updated TEXT);
		CREATE TABLE link_placements(id TEXT PRIMARY KEY, link_id TEXT, channel TEXT, url TEXT, note TEXT, placed_at TEXT, created TEXT, updated TEXT);
		CREATE TABLE utm_templates(id TEXT PRIMARY KEY, name TEXT, utm_source TEXT, utm_medium TEXT, utm_campaign TEXT, utm_term TEXT, utm_content TEXT, created TEXT, updated TEXT);
		CREATE TABLE link_assets(id TEXT PRIMARY KEY, link_id TEXT, kind TEXT, sha256 TEXT, storage_key TEXT, mime_type TEXT, size_bytes INTEGER, archived_at TEXT, created TEXT, updated TEXT);
		CREATE TABLE link_audit_events(id TEXT PRIMARY KEY, link_id TEXT, event_type TEXT, actor TEXT, reported_agent TEXT, detail_json TEXT, created TEXT);
		CREATE VIRTUAL TABLE links_fts USING fts5(key, url);
		INSERT INTO users VALUES ('account00000001','account@example.localhost','hash-a','key-a');
		INSERT INTO short_links VALUES ('lnk000000000001','github','https://github.com/pocketcontext-labs','GitHub','','','',0,'','','','','','secret-hash',1,'','','','','{}','','[]','',0,0,42,'2026-01-01','','','2026-01-01','2026-01-01');
		INSERT INTO links_fts(key, url) SELECT key, url FROM short_links;`); err != nil {
		t.Fatal(err)
	}
	queryCfg := sqlread.Config{Tables: cfg.Tables, Timeout: time.Duration(cfg.TimeoutMS) * time.Millisecond, MaxRows: cfg.MaxRows, MaxBytes: cfg.MaxBytes}
	engine, err := sqlread.New(path, queryCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	ctx := context.Background()

	r, err := engine.Query(ctx, "SELECT key, url, clicks_count FROM short_links ORDER BY created")
	if err != nil || len(r.Rows) != 1 || r.Rows[0][0] != "github" {
		t.Fatalf("allowlisted read: %#v %v", r.Rows, err)
	}
	if r, err := engine.Query(ctx, "SELECT median(clicks_count), sqrt(4) FROM short_links"); err != nil || len(r.Rows) != 1 {
		t.Fatalf("math and percentile functions: %#v %v", r.Rows, err)
	}

	denied := []string{
		"SELECT password_hash FROM short_links",
		"SELECT storage_key FROM link_assets",
		"SELECT * FROM dbstat",
		"SELECT * FROM pragma_table_info('short_links')",
		"SELECT * FROM pragma_compile_options",
		"SELECT * FROM sqlite_schema",
		"SELECT * FROM sqlite_master",
		"SELECT * FROM links_fts",
		"SELECT * FROM links_fts_data",
		"SELECT * FROM users",
		"INSERT INTO short_links(id, key) VALUES ('x', 'y')",
		"UPDATE short_links SET key = 'changed'",
		"DELETE FROM short_links",
		"DROP TABLE short_links",
		"ATTACH DATABASE ':memory:' AS other",
		"VACUUM INTO 'copy.db'",
		"SELECT 1; DELETE FROM short_links",
	}
	for _, query := range denied {
		if r, err := engine.Query(ctx, query); err == nil {
			t.Errorf("reader allowed %q: %#v", query, r.Rows)
		}
	}
}
