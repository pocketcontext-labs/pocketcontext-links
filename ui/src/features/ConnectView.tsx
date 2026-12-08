import { useCallback, useEffect, useState } from "react";
import {
  Check,
  Copy,
  Plug,
  Plus,
  RefreshCw,
  ShieldCheck,
  Terminal,
  Trash2,
} from "lucide-react";
import { api, type ConnectedApp, type ConnectionState } from "../api";
import { message } from "../errors";
import { Button, Switch, toast } from "../components/ui/primitives";

const CURSOR_CALLBACK_URI = "cursor://anysphere.cursor-mcp/oauth/callback";
const SKILL_COMMAND = "./pocketcontext-links skill";

const MCP_TOOLS = [
  {
    name: "links_read",
    desc: "Inspect workspace info (including custom domain), short links, click analytics, tags, folders, and UTM templates.",
  },
  {
    name: "links_write",
    desc: "Create, edit, duplicate, pause, archive, or delete short links, tags, folders, UTMs, and domain redirects.",
  },
  {
    name: "links_query",
    desc: "Run bounded read-only SQL SELECT queries over short_links and link_clicks.",
  },
  {
    name: "links_search",
    desc: "Full-text search across short links, tags, and folders.",
  },
  {
    name: "links_schema",
    desc: "Discover SQL-readable tables, columns, limits, and search indexes.",
  },
];

function CopyBox({ value, label }: { value: string; label: string }) {
  const [copied, setCopied] = useState(false);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      toast({ title: `${label} copied` });
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      toast({ title: `Could not copy ${label.toLowerCase()}` });
    }
  };

  return (
    <div className="flex flex-col sm:flex-row sm:items-center gap-2 rounded-lg border border-[var(--pc-border-strong)] bg-[var(--pc-surface-subtle)] px-3 py-2">
      <code className="flex-1 min-w-0 break-all text-xs sm:text-sm font-mono text-[var(--pc-text)]">
        {value}
      </code>
      <Button
        variant="secondary"
        size="sm"
        className="self-start sm:self-auto"
        onClick={() => void handleCopy()}
      >
        {copied ? <Check size={14} /> : <Copy size={14} />}
        {copied ? "Copied" : "Copy"}
      </Button>
    </div>
  );
}

export function ConnectView({
  connection,
  onRetryConnection,
}: {
  connection: ConnectionState;
  onRetryConnection: () => void;
}) {
  const [apps, setApps] = useState<ConnectedApp[] | null>(null);
  const [appsLoading, setAppsLoading] = useState(true);
  const [exceptions, setExceptions] = useState<string[]>([]);
  const [newURI, setNewURI] = useState("");
  const [saving, setSaving] = useState(false);

  const loadApps = useCallback(async () => {
    setAppsLoading(true);
    try {
      setApps(await api.connectedApps());
    } catch {
      setApps(null);
    } finally {
      setAppsLoading(false);
    }
  }, []);

  const loadSettings = useCallback(async () => {
    try {
      const res = await api.readSettings();
      setExceptions(res.mcp_redirect_exceptions || []);
    } catch {
      // ignore
    }
  }, []);

  useEffect(() => {
    void loadApps();
    void loadSettings();
  }, [loadApps, loadSettings]);

  const saveExceptions = async (next: string[]) => {
    setSaving(true);
    try {
      const res = await api.updateMCPRedirectExceptions(next);
      setExceptions(res.mcp_redirect_exceptions || []);
      toast({ title: "Redirect exceptions updated" });
    } catch (e) {
      toast({ title: "Update failed", description: message(e) });
    } finally {
      setSaving(false);
    }
  };

  const hasCursor = exceptions.includes(CURSOR_CALLBACK_URI);

  return (
    <div className="max-w-3xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Connect &amp; MCP</h1>
        <p className="text-sm text-[var(--pc-text-muted)] mt-1">
          Connect coding agents and MCP clients to manage your link pages, blocks, and analytics.
        </p>
      </div>

      <section className="pc-card p-5 space-y-4">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Plug size={17} className="text-[var(--pc-accent)]" />
            <h2 className="text-base font-semibold">Remote MCP endpoint</h2>
          </div>
          <Button variant="ghost" size="sm" onClick={onRetryConnection}>
            <RefreshCw size={14} />
            Refresh
          </Button>
        </div>

        {connection.kind === "mcp" ? (
          <div className="space-y-2">
            <CopyBox value={connection.url} label="MCP URL" />
            <p className="text-xs text-[var(--pc-text-muted)]">
              Add this URL as a remote MCP server in Claude, ChatGPT, Cursor, or Antigravity. OAuth 2.1 consent runs in your browser.
            </p>
          </div>
        ) : connection.kind === "local" ? (
          <div className="space-y-2">
            <p className="text-sm text-[var(--pc-text-muted)]">
              This workspace is running in local mode. Install the local CLI skill for your coding agent:
            </p>
            <CopyBox value={SKILL_COMMAND} label="Skill command" />
          </div>
        ) : (
          <p className="text-sm text-[var(--pc-text-muted)]">
            {connection.kind === "checking"
              ? "Checking MCP availability…"
              : "Could not detect MCP endpoint."}
          </p>
        )}

        <div className="pt-2 border-t border-[var(--pc-border)]">
          <div className="text-xs font-semibold uppercase tracking-wider text-[var(--pc-text-muted)] mb-2 flex items-center gap-1.5">
            <Terminal size={13} />
            Available MCP tools
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
            {MCP_TOOLS.map((t) => (
              <div
                key={t.name}
                className="rounded-lg border border-[var(--pc-border)] p-2.5 text-xs"
              >
                <code className="font-semibold text-[var(--pc-accent)]">{t.name}</code>
                <div className="text-[var(--pc-text-muted)] mt-0.5">{t.desc}</div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {connection.kind === "mcp" && (
        <>
          <section className="pc-card p-5 space-y-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <ShieldCheck size={17} className="text-[var(--pc-accent)]" />
                <h2 className="text-base font-semibold">Connected apps</h2>
              </div>
              <Button variant="ghost" size="sm" onClick={() => void loadApps()}>
                <RefreshCw size={14} />
                Refresh
              </Button>
            </div>
            {appsLoading ? (
              <p className="text-xs text-[var(--pc-text-muted)]">Loading…</p>
            ) : !apps || apps.length === 0 ? (
              <p className="text-xs text-[var(--pc-text-muted)]">
                No MCP clients connected yet.
              </p>
            ) : (
              <ul className="space-y-2">
                {apps.map((app) => (
                  <li
                    key={app.id}
                    className="flex items-center justify-between gap-3 rounded-lg border border-[var(--pc-border)] px-3 py-2 text-sm"
                  >
                    <span className="font-medium truncate">{app.name}</span>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={async () => {
                        await api.revokeConnectedApp(app.id);
                        toast({ title: `${app.name} disconnected` });
                        await loadApps();
                      }}
                    >
                      <Trash2 size={14} />
                      Disconnect
                    </Button>
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className="pc-card p-5 space-y-4">
            <div>
              <h2 className="text-base font-semibold">Custom OAuth redirect URIs</h2>
              <p className="text-xs text-[var(--pc-text-muted)] mt-0.5">
                Allow specific desktop IDE callback schemes (such as Cursor) during MCP sign-in.
              </p>
            </div>
            <div className="flex items-center justify-between gap-3 rounded-lg border border-[var(--pc-border)] px-3 py-2.5">
              <div className="text-sm">
                <div className="font-medium">Allow Cursor desktop OAuth callback</div>
                <code className="text-xs text-[var(--pc-text-muted)]">
                  {CURSOR_CALLBACK_URI}
                </code>
              </div>
              <Switch
                checked={hasCursor}
                disabled={saving}
                aria-label="Allow Cursor OAuth callback"
                onCheckedChange={(checked) => {
                  const next = checked
                    ? Array.from(new Set([...exceptions, CURSOR_CALLBACK_URI]))
                    : exceptions.filter((u) => u !== CURSOR_CALLBACK_URI);
                  void saveExceptions(next);
                }}
              />
            </div>

            <div className="flex gap-2">
              <input
                type="text"
                value={newURI}
                onChange={(e) => setNewURI(e.target.value)}
                placeholder="app-scheme://oauth/callback"
                className="pc-input flex-1"
              />
              <Button
                variant="secondary"
                size="sm"
                disabled={saving || !newURI.trim()}
                onClick={() => {
                  const val = newURI.trim();
                  if (!val) return;
                  setNewURI("");
                  void saveExceptions(Array.from(new Set([...exceptions, val])));
                }}
              >
                <Plus size={14} />
                Add
              </Button>
            </div>

            {exceptions.length > 0 && (
              <ul className="space-y-1.5">
                {exceptions.map((uri) => (
                  <li
                    key={uri}
                    className="flex items-center justify-between gap-2 text-xs rounded-lg bg-[var(--pc-surface-subtle)] px-3 py-1.5"
                  >
                    <code className="truncate">{uri}</code>
                    <button
                      type="button"
                      disabled={saving}
                      onClick={() =>
                        void saveExceptions(exceptions.filter((x) => x !== uri))
                      }
                      className="text-[var(--pc-danger)] bg-transparent border-0 cursor-pointer text-xs"
                    >
                      Remove
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </div>
  );
}
