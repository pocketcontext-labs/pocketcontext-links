package client

// Usage is the help text.
const Usage = `pocketcontext-links — short links, custom domains & click analytics in one binary

The project is the database file (default: links.db beside this binary,
or --db PATH, or POCKETCONTEXT_LINKS_DB), the storage/ folder and pocketcontext-links.json
beside it. They may live in iCloud Drive, OneDrive, Dropbox or Google Drive.

Setup, server and backups:
  init [--port N] [--password-stdin]
                       create the project and its one account, start the server
  ensure-running       start the server in the background unless it runs (alias: start)
  serve [--ui-dev URL] run in the foreground; optionally proxy a loopback Vite UI
  serve --headless --domain HOST [--acme-email EMAIL] [--mcp]
                       public mode: serve short links and studio on HOST with native
                       HTTPS (ports 443 and 80); --mcp adds remote MCP with OAuth
  stop                 write back the database and stop the server
  status               show paths, port, lease and whether the server runs
  open [--no-browser]  open the studio signed in (single-use link, valid 2 min)
  open --public        print a sign-in link for the public origin
  password [--password-stdin]
                       change the account password
  login-code [--ttl SECONDS]
                       print a one-time sign-in code (30-600s) for remote login
  flush                write the database back to the synced folder now
  recover --keep local|synced
                       resolve unsaved changes when the synced file also changed
  backup --out FILE    create a portable drop-backup/v1 ZIP backup
  restore FILE [--owner-email EMAIL] [--unpublish-all]
                       restore a portable drop-backup/v1 ZIP backup
  skill [--agent claude-code|codex|antigravity|all] [--dir DIR]
                       install the agent skill with this computer's paths

Links (reads use custom ops, SQL, and full-text search; every studio request needs a sign-in):
  read OP [JSON|-]                   run a read op (workspace.info, link.list, link.get, analytics.get, clicks.list, campaign.list, placement.list, tag.list, utm.list)
  write OP [JSON|-] [--idempotency-key KEY] [--agent NAME]
                                     run a write op (link.*, campaign.*, placement.*, tag.*, utm.*, settings.domain.set)
  search TERMS [--index links|tags|campaigns|placements] [--limit N] [--offset N --generation G]
                                     full-text search across links, tags, campaigns, or placements
  sql|query SQL|-                    run one read-only SELECT
  whoami | schema                    the session's account ID; the readable schema

Tunnel (carry the server's port to another computer; foreground, Ctrl-C stops):
  tunnel serve [--new-address]       expose the project's port over tailcat
  tunnel forward (ADDRESS | --address-stdin) [--url URL]
                                     listen on loopback (default http://127.0.0.1:8104)

Remote client (--url URL or POCKETCONTEXT_LINKS_URL):
  login --url URL (--code-stdin | [--password-stdin])
  logout --url URL | status --url URL | open --url URL | skill --url URL
  Links commands work with --url (loopback URLs only).

Run ` + "`pocketcontext-links help COMMAND`" + ` or ` + "`pocketcontext-links COMMAND --help`" + ` for usage, details and an example.
Options for every command: --db PATH or --url URL, --pretty.
Exit codes: 0 ok, 1 HTTP or transport error, 2 usage, 4 HTTP 409.
`
