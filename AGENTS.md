# PocketContext Links

Single-owner short links, custom domain routing, QR codes, and click analytics workspace built as one Go binary (`pocketcontext-links`) on `pocketcontext-core v0.4.2`, also shipping the Linux/amd64 PocketContext Drop guest (`pocketcontext-links-drop-linux-amd64`) behind the `linux && links_drop` build tag. Read `README.md` and `drop/README.md` before changes.

- Keep the project to `links.db`, `storage/`, `pocketcontext-links.json`, and the binary. Everything machine-specific belongs in the per-machine cache. Never open the synced database directly; always use `pocketcontext-core`'s copy-in + `VACUUM INTO` atomic write-back and explicit `recover`.
- All server hooks and migrations are native Go (zero PocketBase JSVM / goja; `internal/appconfig/hooks_test.go` enforces it).
- Auth stays on for every owner/agent route. When `DROP_CUSTOM_DOMAIN` is configured, requests on the custom domain are strictly restricted to public short-link redirects, password gates, and fallback redirects; Studio UI, login, and MCP stay private on the Drop origin.
- Custom domain management (Cloudflare, DNS, billing) lives exclusively in PocketContext Drop. Links only reads `DROP_CUSTOM_DOMAIN` and the non-privileged `DROP_APP_MANAGE_URL` link.
- Keep `pocketcontext-core` pinned to an exact tag in `go.mod` (no `replace`). Keep `build-tags.txt` identical to `pocketcontext-core`.
- Keep `tests/name_check.py` and `tests/identity_check.py` passing on the repository and built binaries.
- Never commit `bin/`, `ui/dist/`, `drop/build/`, `internal/dropsupervisor/assets/litestream-linux-amd64.gz`, databases, secrets, or real user data.
