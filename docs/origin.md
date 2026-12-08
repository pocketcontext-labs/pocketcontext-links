# Origin and maintenance

PocketContext Links (`pocketcontext-links`) was derived from
`pocketcontext-labs/pocketcontext-template` (`0.6.0`) on `pocketcontext-core`
`v0.4.2` with unified PocketContext Drop guest (`links_drop`) and
`drop-backup/v1` portable backup patterns from `pocketcontext-forms`,
`pocketcontext-atlas`, and `pocketcontext-crew`.

- **Kept:** `pocketcontext-core` single-binary architecture, sync-safe SQLite
  handling, local/tunnel/native-HTTPS/hosted serving, MCP + OAuth 2.1,
  vendored SQL/search server in `internal/pocketcontext/`, `build-tags.txt`,
  `tests/identity_check.py`, and `tests/name_check.py`.
- **Renamed:** All template identity fields, executable (`pocketcontext-links`),
  default port (`8104`), environment prefix (`POCKETCONTEXT_LINKS_*`), skill,
  installer, and workflow names.
- **Replaced:** The placeholder data model was replaced from scratch with
  short-link collections (`short_links`, `link_clicks`, `link_tags`,
  `link_folders`, `link_utm_templates`, `link_settings`, `link_audit_events`),
  custom owner/agent APIs, a public short-link redirect & password-gate engine
  with dedicated custom-domain isolation, and a Vite + React 19 + UI SDK
  (`@ui-sdk/core` + `@ui-sdk/react`) Studio frontend.
- **Added:** Unified Linux/amd64 PocketContext Drop guest (`links_drop`),
  `custom_domain_v1` dedicated redirect routing, embedded Litestream supervisor,
  `dropfiles` S3 asset storage, `platform_backup_v1`, and CLI/HTTP portable
  `drop-backup/v1` backup/restore.

Security fixes in `pocketcontext-template`, `pocketcontext-core`,
`pocketcontext-forms`, `pocketcontext-atlas`, `pocketcontext-crew`, and
`internal/pocketcontext/` must be reviewed and ported deliberately.
