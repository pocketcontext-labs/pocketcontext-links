# PocketContext Links

Single-binary short links, custom domain routing, QR codes, and click analytics workspace built on [pocketcontext-core](https://github.com/pocketcontext-labs/pocketcontext-core) (`v0.4.2`), with a Vite + React 19 + [UI SDK](https://ui-sdk.dev/) Studio frontend and unified PocketContext Drop guest support. Licensed under the [MIT License](LICENSE).

## Features

- **Short links, campaigns & placements**: Custom or generated short keys, campaigns with aggregated click tracking, link placements (track where each link was published with channel, post URL, and notes), UTM parameter templates, tags, password-protected links, link expiration, iOS/Android/geo targeting, custom Open Graph social preview cards, and QR code export.
- **Dedicated custom-domain isolation**: When hosted on PocketContext Drop with a custom domain (`DROP_CUSTOM_DOMAIN`), the custom domain is dedicated strictly to public short-link redirects (plus configurable root, 404, and expired fallback redirects), while the Studio UI, owner sign-in, and MCP endpoint remain private on your Drop workspace origin.
- **Privacy-first click analytics**: Real-time click and QR-scan timeseries, country/device/OS/browser/referrer/UTM breakdowns, and bot filtering, queryable through the Studio UI, MCP, or read-only SQL.
- **Agent-native via MCP & CLI**: Built-in **Connect & MCP** view with remote MCP OAuth 2.1 (`links_read`, `links_write`, `links_query`, `links_search`, `links_schema`), connected app revocation, native desktop OAuth redirect exceptions, CLI, and embedded agent skill.
- **Backups & Drop parity**: Portable `drop-backup/v1` ZIP backup/restore (`backup`, `restore`, `GET /api/links/portable-backup`) plus unified Linux/amd64 PocketContext Drop guest (`links_drop`, `drop/v2`, `identity_login_v1`, `platform_backup_v1`, `custom_domain_v1`, Litestream, S3 assets).

## Quick start

```sh
make ui
make build
./bin/pocketcontext-links init --db ./links.db
./bin/pocketcontext-links open --db ./links.db
```

## Build the PocketContext Drop guest (Linux/amd64)

```sh
drop/build.sh --version 0.3.0
./drop/build/pocketcontext-links-drop-linux-amd64 --drop-manifest
```

## License

MIT — see [LICENSE](LICENSE).
