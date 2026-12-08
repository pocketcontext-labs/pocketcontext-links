# PocketContext Links for Drop

Build on Linux/amd64 with Go from `go.mod`, Node, pnpm, and `musl-gcc`. Run `drop/build.sh` to build the Studio UI and the static, single executable in `drop/build/`. The script verifies the pinned Litestream 0.5.18 payload and the 90 MiB release limit. Run `go test -tags "$(cat build-tags.txt),links_drop" ./...`. The binary reports a 256 MiB memory minimum through `--drop-manifest`, which maps to Drop's 1× tier, and applies adaptive `GOMEMLIMIT` soft caps across the supervisor, backend, and Litestream processes when running inside small Drop microVMs.

Drop provides one guest volume, the owner's verified email, the node sign-in email service, optional app-scoped S3 proxy, optional federated Drop sign-in (`identity_login_v1`), portable platform backups (`platform_backup_v1`), and optional custom domain routing (`custom_domain_v1`). Links uses Drop's `drop/v2` managed environment contract. It serves the workspace on 8080 and authenticated lifecycle hooks on 8081.

When `DROP_CUSTOM_DOMAIN` is set by Drop, Links dedicates that hostname strictly to public short-link redirects and fallback redirects, keeping Studio UI, owner sign-in, and MCP private on `DROP_DOMAIN`. Custom domain setup, DNS verification, and billing are handled in PocketContext Drop (`DROP_APP_MANAGE_URL`).
