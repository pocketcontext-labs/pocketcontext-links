import { useCallback, useEffect, useState } from "react";
import {
  BarChart3,
  Globe,
  HardDriveDownload,
  Link2,
  LogOut,
  Megaphone,
  Menu,
  Moon,
  Plug,
  Plus,
  Sun,
  Tag,
  X,
} from "lucide-react";
import { api, pb, type ConnectionState } from "./api";
import Brand from "./Brand";
import SignIn from "./SignIn";
import { AppToastRegion, Button, toast } from "./components/ui/primitives";
import type {
  Campaign,
  LinkTag,
  ShortLink,
  UTMTemplate,
  WorkspaceInfo,
} from "./links/types";
import { LinksView } from "./features/LinksView";
import { CampaignsView } from "./features/CampaignsView";
import { AnalyticsView } from "./features/AnalyticsView";
import { DomainsView, OrganizeView } from "./features/DomainsAndOrganize";
import { ConnectView } from "./features/ConnectView";
import { BackupsDialog } from "./features/BackupsDialog";
import { LinkModal } from "./features/LinkModal";
import { QRModal } from "./features/QRModal";
import {
  browserNavigation,
  isDropCallbackHash,
  isSigninHash,
  oauthTargetFromHash,
  takeDropReturn,
} from "./oauthReturn";
import { parseRoute, routeToHash, type AppRoute } from "./routes";

const COLOR_SCHEME_KEY = "pocketcontext.links.color-scheme";

function getInitialScheme(): "light" | "dark" {
  if (typeof window === "undefined") return "light";
  const saved = window.localStorage.getItem(COLOR_SCHEME_KEY);
  if (saved === "dark" || saved === "light") return saved;
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";
}

function currentHash(): string {
  return typeof window === "undefined" ? "" : window.location.hash;
}

export default function App() {
  const [signedIn, setSignedIn] = useState(pb.authStore.isValid);
  const [hash, setHash] = useState<string>(currentHash);
  const [scheme, setScheme] = useState<"light" | "dark">(getInitialScheme);
  const [workspace, setWorkspace] = useState<WorkspaceInfo | null>(null);
  const [links, setLinks] = useState<ShortLink[]>([]);
  const [tags, setTags] = useState<LinkTag[]>([]);
  const [campaigns, setCampaigns] = useState<Campaign[]>([]);
  const [utmTemplates, setUtmTemplates] = useState<UTMTemplate[]>([]);
  const [connection, setConnection] = useState<ConnectionState>({
    kind: "checking",
  });
  const [search, setSearch] = useState("");
  const [campaignFilter, setCampaignFilter] = useState("");
  const [tagFilter, setTagFilter] = useState("");
  const [sort, setSort] = useState<"created" | "clicks" | "last_clicked">("created");
  const [showArchived, setShowArchived] = useState(false);

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [backupsOpen, setBackupsOpen] = useState(false);
  const [linkModalOpen, setLinkModalOpen] = useState(false);
  const [editingLink, setEditingLink] = useState<ShortLink | null>(null);
  const [qrLink, setQrLink] = useState<ShortLink | null>(null);

  const signinHash = isSigninHash(hash) ? hash : "";
  const oauthTarget = signinHash ? oauthTargetFromHash(signinHash) : null;
  const route = parseRoute(hash);

  const navigate = useCallback((next: AppRoute, options?: { replace?: boolean }) => {
    const nextHash = routeToHash(next);
    setDrawerOpen(false);
    if (window.location.hash !== nextHash) {
      const nextUrl = window.location.pathname + window.location.search + nextHash;
      if (options?.replace) {
        window.history.replaceState(null, "", nextUrl);
      } else {
        window.history.pushState(null, "", nextUrl);
      }
    }
    setHash(nextHash);
  }, []);

  useEffect(() => {
    const syncHash = () => setHash(window.location.hash);
    window.addEventListener("popstate", syncHash);
    window.addEventListener("hashchange", syncHash);
    return () => {
      window.removeEventListener("popstate", syncHash);
      window.removeEventListener("hashchange", syncHash);
    };
  }, []);

  useEffect(() => {
    if (!signedIn) return;
    const cleanDropCallbackHash = () => {
      if (!isDropCallbackHash(window.location.hash)) return;
      const nextHash = takeDropReturn() || "#/";
      window.history.replaceState(
        null,
        "",
        window.location.pathname + window.location.search + nextHash,
      );
      setHash(nextHash);
    };
    cleanDropCallbackHash();
    window.addEventListener("hashchange", cleanDropCallbackHash);
    return () => {
      window.removeEventListener("hashchange", cleanDropCallbackHash);
    };
  }, [signedIn]);

  useEffect(() => {
    if (!signinHash || oauthTarget) return;
    window.history.replaceState(
      null,
      "",
      window.location.pathname + window.location.search,
    );
    setHash("");
  }, [signinHash, oauthTarget]);

  useEffect(() => {
    if (!oauthTarget || !signedIn) return;
    let active = true;
    void api
      .refreshSession()
      .then(() => {
        if (active) browserNavigation.replace(oauthTarget);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [oauthTarget, signedIn]);

  useEffect(() => {
    document.documentElement.dataset.colorScheme = scheme;
    try {
      window.localStorage.setItem(COLOR_SCHEME_KEY, scheme);
    } catch {
      // ignore
    }
  }, [scheme]);

  useEffect(() => {
    const unsub = pb.authStore.onChange(() => {
      setSignedIn(pb.authStore.isValid);
    });
    if (pb.authStore.isValid && !oauthTarget) {
      void api.refreshSession().catch(() => {});
    }
    return () => unsub();
  }, [oauthTarget]);

  const loadConnection = useCallback(async () => {
    setConnection({ kind: "checking" });
    try {
      setConnection(await api.connection());
    } catch {
      setConnection({ kind: "unknown" });
    }
  }, []);

  const loadAll = useCallback(async () => {
    if (!pb.authStore.isValid) return;
    try {
      const [info, list, tagRes, campaignRes, utmRes] = await Promise.all([
        api.readWorkspaceInfo(),
        api.readLinks({
          search: search.trim() || undefined,
          campaign_id: campaignFilter || undefined,
          tag_id: tagFilter || undefined,
          archived: showArchived,
          sort,
        }),
        api.readTags(),
        api.readCampaigns(),
        api.readUTMs(),
      ]);
      setWorkspace(info);
      setLinks(list.links || []);
      setTags(tagRes.tags || []);
      setCampaigns(campaignRes.campaigns || []);
      setUtmTemplates(utmRes.templates || []);
    } catch (e) {
      toast({ title: "Could not load workspace", description: String(e) });
    }
  }, [search, campaignFilter, tagFilter, showArchived, sort]);

  useEffect(() => {
    if (signedIn && !oauthTarget) {
      void loadAll();
      void loadConnection();
    } else if (!signedIn) {
      setLinks([]);
    }
  }, [signedIn, oauthTarget, loadAll, loadConnection]);

  if (!signedIn) {
    return (
      <>
        <SignIn
          oauthReturn={Boolean(oauthTarget)}
          onHashRestored={(restored) => setHash(restored)}
        />
        <AppToastRegion />
      </>
    );
  }

  if (oauthTarget) {
    return (
      <main className="min-h-dvh grid place-items-center p-6 bg-[var(--pc-bg)] text-[var(--pc-text)]">
        <section className="pc-card w-full max-w-[410px] p-7 space-y-4">
          <Brand />
          <p role="status" className="text-sm text-[var(--pc-text-muted)]">
            Returning to the connection request…
          </p>
        </section>
      </main>
    );
  }

  const domainLabel =
    workspace?.custom_domain ||
    workspace?.primary_domain ||
    window.location.host;

  const openCreate = () => {
    setEditingLink(null);
    setLinkModalOpen(true);
  };

  const navItems: { kind: AppRoute["kind"]; label: string; icon: React.ReactNode }[] = [
    { kind: "links", label: "Links", icon: <Link2 size={16} /> },
    { kind: "campaigns", label: "Campaigns", icon: <Megaphone size={16} /> },
    { kind: "analytics", label: "Analytics", icon: <BarChart3 size={16} /> },
    { kind: "domains", label: "Domains", icon: <Globe size={16} /> },
    { kind: "organize", label: "Tags & UTMs", icon: <Tag size={16} /> },
    { kind: "connect", label: "Connect & MCP", icon: <Plug size={16} /> },
  ];

  const sidebarContent = (
    <div className="flex flex-col h-full">
      <div className="p-4 flex items-center justify-between border-b border-[var(--pc-border)]">
        <button
          type="button"
          onClick={() => navigate({ kind: "links" })}
          aria-label="PocketContext Links home"
          className="text-left bg-transparent border-0 p-0 cursor-pointer rounded-lg hover:opacity-85"
        >
          <Brand />
        </button>
        <button
          type="button"
          className="md:hidden pc-btn pc-btn--ghost pc-btn--icon"
          aria-label="Close navigation"
          onClick={() => setDrawerOpen(false)}
        >
          <X size={16} />
        </button>
      </div>

      <div className="p-3 space-y-1.5 flex-1">
        <Button variant="primary" className="w-full mb-2" onClick={openCreate}>
          <Plus size={16} />
          Create link
        </Button>

        {navItems.map((item) => {
          const active = route.kind === item.kind;
          return (
            <button
              key={item.kind}
              type="button"
              onClick={() => navigate({ kind: item.kind } as AppRoute)}
              className={`w-full flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm font-medium border-0 cursor-pointer transition-colors ${
                active
                  ? "bg-[var(--pc-accent-soft)] text-[var(--pc-accent)]"
                  : "bg-transparent text-[var(--pc-text-muted)] hover:bg-[var(--pc-surface-subtle)] hover:text-[var(--pc-text)]"
              }`}
            >
              {item.icon}
              <span className="flex-1 text-left">{item.label}</span>
            </button>
          );
        })}

        {workspace?.custom_domain && (
          <div className="mt-4 mx-1 p-2.5 rounded-lg bg-[var(--pc-surface-subtle)] text-[11px] space-y-0.5">
            <div className="text-[var(--pc-text-muted)] uppercase tracking-wider font-semibold">
              Short domain
            </div>
            <div className="font-mono text-[var(--pc-accent)] truncate">
              {workspace.custom_domain}
            </div>
          </div>
        )}
      </div>

      <div className="p-3 border-t border-[var(--pc-border)] flex items-center justify-between gap-1">
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setBackupsOpen(true)}
          title="Backups"
        >
          <HardDriveDownload size={15} />
          Backups
        </Button>
        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            aria-label="Toggle color theme"
            onClick={() => setScheme((s) => (s === "light" ? "dark" : "light"))}
          >
            {scheme === "light" ? <Moon size={15} /> : <Sun size={15} />}
          </Button>
          <Button
            variant="ghost"
            size="icon"
            aria-label="Sign out"
            onClick={() => api.logout()}
          >
            <LogOut size={15} />
          </Button>
        </div>
      </div>
    </div>
  );

  return (
    <div className="min-h-dvh flex bg-[var(--pc-bg)] text-[var(--pc-text)]">
      <aside className="hidden md:block w-[248px] shrink-0 border-r border-[var(--pc-border)] bg-[var(--pc-surface)] sticky top-0 h-dvh">
        {sidebarContent}
      </aside>

      {drawerOpen && (
        <div className="md:hidden fixed inset-0 z-50 flex">
          <div
            className="fixed inset-0 bg-black/40"
            onClick={() => setDrawerOpen(false)}
          />
          <aside className="relative z-10 w-[264px] bg-[var(--pc-surface)] h-full shadow-xl">
            {sidebarContent}
          </aside>
        </div>
      )}

      <div className="flex-1 min-w-0 flex flex-col">
        <header className="md:hidden flex items-center justify-between px-4 py-3 border-b border-[var(--pc-border)] bg-[var(--pc-surface)]">
          <button
            type="button"
            className="pc-btn pc-btn--ghost pc-btn--icon"
            aria-label="Open menu"
            onClick={() => setDrawerOpen(true)}
          >
            <Menu size={18} />
          </button>
          <Brand />
          <div className="w-8" />
        </header>

        <main className="flex-1 p-4 sm:p-6 md:p-8 min-w-0">
          {route.kind === "campaigns" ? (
            <CampaignsView
              campaigns={campaigns}
              onViewLinks={(campaignId) => {
                setCampaignFilter(campaignId);
                navigate({ kind: "links" });
              }}
              onOpenAnalytics={(campaignId) =>
                navigate({ kind: "analytics", campaignId })
              }
              onReload={() => void loadAll()}
            />
          ) : route.kind === "analytics" ? (
            <AnalyticsView
              links={links}
              campaigns={campaigns}
              tags={tags}
              selectedLinkId={route.linkId}
              selectedCampaignId={route.campaignId}
              onSelectLink={(linkId) => navigate({ kind: "analytics", linkId })}
              onSelectCampaign={(campaignId) =>
                navigate({ kind: "analytics", campaignId })
              }
              onBackToLinks={() => navigate({ kind: "links" })}
            />
          ) : route.kind === "domains" ? (
            <DomainsView workspace={workspace} onUpdated={() => void loadAll()} />
          ) : route.kind === "organize" ? (
            <OrganizeView
              tags={tags}
              utmTemplates={utmTemplates}
              onReload={() => void loadAll()}
            />
          ) : route.kind === "connect" ? (
            <ConnectView
              connection={connection}
              onRetryConnection={() => void loadConnection()}
            />
          ) : (
            <LinksView
              workspace={workspace}
              links={links}
              tags={tags}
              campaigns={campaigns}
              search={search}
              onSearchChange={setSearch}
              campaignFilter={campaignFilter}
              onCampaignFilterChange={setCampaignFilter}
              tagFilter={tagFilter}
              onTagFilterChange={setTagFilter}
              sort={sort}
              onSortChange={setSort}
              showArchived={showArchived}
              onShowArchivedChange={setShowArchived}
              onCreate={openCreate}
              onEdit={(l) => {
                setEditingLink(l);
                setLinkModalOpen(true);
              }}
              onOpenAnalytics={(linkId) => navigate({ kind: "analytics", linkId })}
              onOpenQR={setQrLink}
              onOpenDomains={() => navigate({ kind: "domains" })}
              onReload={() => void loadAll()}
            />
          )}
        </main>
      </div>

      <LinkModal
        open={linkModalOpen}
        onOpenChange={setLinkModalOpen}
        editing={editingLink}
        domainLabel={domainLabel}
        tags={tags}
        campaigns={campaigns}
        utmTemplates={utmTemplates}
        onSaved={() => void loadAll()}
        onCampaignCreated={() => void loadAll()}
      />
      <QRModal link={qrLink} onClose={() => setQrLink(null)} />
      <BackupsDialog open={backupsOpen} onOpenChange={setBackupsOpen} />
      <AppToastRegion />
    </div>
  );
}
