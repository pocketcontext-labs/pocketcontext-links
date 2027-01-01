import { useMemo, useState } from "react";
import {
  Archive,
  BarChart3,
  Check,
  Copy,
  CopyPlus,
  Download,
  ExternalLink,
  Globe,
  Link2,
  Lock,
  MapPin,
  Megaphone,
  Pause,
  Pencil,
  Play,
  Plus,
  QrCode,
  RotateCcw,
  Search,
  Smartphone,
  Timer,
  Trash2,
} from "lucide-react";
import { api } from "../api";
import {
  hostOf,
  TAG_COLORS,
  type Campaign,
  type LinkTag,
  type ShortLink,
  type WorkspaceInfo,
} from "../links/types";
import { Button, toast } from "../components/ui/primitives";

export function LinksView({
  workspace,
  links,
  tags,
  campaigns,
  search,
  onSearchChange,
  campaignFilter,
  onCampaignFilterChange,
  tagFilter,
  onTagFilterChange,
  sort,
  onSortChange,
  showArchived,
  onShowArchivedChange,
  onCreate,
  onEdit,
  onOpenAnalytics,
  onOpenQR,
  onOpenDomains,
  onReload,
}: {
  workspace: WorkspaceInfo | null;
  links: ShortLink[];
  tags: LinkTag[];
  campaigns: Campaign[];
  search: string;
  onSearchChange: (v: string) => void;
  campaignFilter: string;
  onCampaignFilterChange: (v: string) => void;
  tagFilter: string;
  onTagFilterChange: (v: string) => void;
  sort: "created" | "clicks" | "last_clicked";
  onSortChange: (v: "created" | "clicks" | "last_clicked") => void;
  showArchived: boolean;
  onShowArchivedChange: (v: boolean) => void;
  onCreate: () => void;
  onEdit: (link: ShortLink) => void;
  onOpenAnalytics: (linkId: string) => void;
  onOpenQR: (link: ShortLink) => void;
  onOpenDomains: () => void;
  onReload: () => void;
}) {
  const [copiedId, setCopiedId] = useState("");
  const tagMap = useMemo(() => new Map(tags.map((t) => [t.id, t])), [tags]);
  const campaignMap = useMemo(
    () => new Map(campaigns.map((c) => [c.id, c])),
    [campaigns],
  );

  const copyShort = async (link: ShortLink) => {
    try {
      await navigator.clipboard.writeText(link.short_url);
      setCopiedId(link.id);
      toast({ title: "Short link copied", description: link.short_url });
      window.setTimeout(() => setCopiedId(""), 1500);
    } catch {
      toast({ title: "Could not copy URL" });
    }
  };

  const runAction = async (op: string, linkId: string, doneMsg: string) => {
    try {
      await api.writeOp(op, { link_id: linkId });
      toast({ title: doneMsg });
      onReload();
    } catch (e) {
      toast({ title: "Action failed", description: String(e) });
    }
  };

  return (
    <div className="max-w-5xl mx-auto space-y-5">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Links</h1>
          <p className="text-sm text-[var(--pc-text-muted)] mt-0.5">
            {workspace?.links_count ?? links.length} short links ·{" "}
            {(workspace?.total_clicks ?? 0).toLocaleString()} total clicks
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="secondary"
            size="sm"
            onClick={() =>
              void api.downloadAuthenticated(
                "/api/links/export/links.csv",
                "pocketcontext-links.csv",
              )
            }
          >
            <Download size={14} />
            Export CSV
          </Button>
          <Button variant="primary" onClick={onCreate}>
            <Plus size={16} />
            Create link
          </Button>
        </div>
      </div>

      {/* Custom domain banner */}
      {workspace?.custom_domain ? (
        <div className="pc-card p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-2 bg-[var(--pc-accent-soft)]/55 border-[var(--pc-accent)]/30">
          <div className="flex items-center gap-2.5 text-sm min-w-0">
            <Globe size={16} className="text-[var(--pc-accent)] shrink-0" />
            <span className="truncate">
              Custom short-link domain active:{" "}
              <strong className="font-mono">{workspace.custom_domain}</strong>
            </span>
          </div>
          <Button variant="ghost" size="sm" onClick={onOpenDomains}>
            Routing settings
          </Button>
        </div>
      ) : (
        <div className="pc-card p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
          <div className="flex items-center gap-2.5 text-xs text-[var(--pc-text-muted)]">
            <Globe size={15} className="shrink-0" />
            <span>
              Using platform domain{" "}
              <code className="text-[var(--pc-text)]">
                {workspace?.primary_domain || window.location.host}
              </code>
              . Connect a custom domain from your Drop app page to brand every short link.
            </span>
          </div>
          <Button variant="secondary" size="sm" onClick={onOpenDomains}>
            Domains
          </Button>
        </div>
      )}

      {/* Filters bar */}
      <div className="pc-card p-3 flex flex-wrap items-center gap-2.5">
        <div className="relative flex-1 min-w-[200px]">
          <Search
            size={14}
            className="absolute left-3 top-1/2 -translate-y-1/2 text-[var(--pc-text-muted)]"
          />
          <input
            type="search"
            value={search}
            onChange={(e) => onSearchChange(e.target.value)}
            placeholder="Search key, destination URL, placement, or note…"
            className="pc-input pl-8"
          />
        </div>
        {campaigns.length > 0 && (
          <select
            value={campaignFilter}
            onChange={(e) => onCampaignFilterChange(e.target.value)}
            className="pc-select !w-auto text-xs"
          >
            <option value="">All campaigns</option>
            {campaigns.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        )}
        {tags.length > 0 && (
          <select
            value={tagFilter}
            onChange={(e) => onTagFilterChange(e.target.value)}
            className="pc-select !w-auto text-xs"
          >
            <option value="">All tags</option>
            {tags.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name}
              </option>
            ))}
          </select>
        )}
        <select
          value={sort}
          onChange={(e) =>
            onSortChange(e.target.value as "created" | "clicks" | "last_clicked")
          }
          className="pc-select !w-auto text-xs"
        >
          <option value="created">Newest</option>
          <option value="clicks">Most clicks</option>
          <option value="last_clicked">Recently clicked</option>
        </select>
        <Button
          variant={showArchived ? "primary" : "secondary"}
          size="sm"
          onClick={() => onShowArchivedChange(!showArchived)}
        >
          <Archive size={13} />
          {showArchived ? "Archived" : "Active"}
        </Button>
      </div>

      {/* Links list */}
      {links.length === 0 ? (
        <div className="pc-card p-12 text-center space-y-3">
          <Link2 size={28} className="mx-auto text-[var(--pc-text-muted)]" />
          <div className="text-base font-medium">
            {showArchived ? "No archived links" : "Create your first short link"}
          </div>
          <p className="text-sm text-[var(--pc-text-muted)] max-w-md mx-auto">
            Shorten any URL on your custom domain, generate scannable QR codes, attach UTMs, target by country or OS, and track real-time click analytics.
          </p>
          {!showArchived && (
            <Button variant="primary" onClick={onCreate}>
              <Plus size={16} />
              Create link
            </Button>
          )}
        </div>
      ) : (
        <ul className="space-y-2.5">
          {links.map((link) => {
            const expired =
              Boolean(link.expires_at) &&
              new Date(link.expires_at!).getTime() < Date.now();
            const hasTargeting =
              Boolean(link.ios_url) ||
              Boolean(link.android_url) ||
              Object.keys(link.geo || {}).length > 0;

            return (
              <li
                key={link.id}
                className="pc-card p-4 flex flex-col md:flex-row md:items-center justify-between gap-3 hover:border-[var(--pc-border-strong)] transition-colors"
              >
                <div className="min-w-0 flex-1 space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <a
                      href={`/${encodeURIComponent(link.key)}`}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="font-semibold text-sm font-mono text-[var(--pc-text)] hover:text-[var(--pc-accent)] no-underline truncate"
                    >
                      {link.short_url.replace(/^https?:\/\//, "")}
                    </a>
                    <button
                      type="button"
                      onClick={() => void copyShort(link)}
                      title="Copy short link"
                      aria-label="Copy short link"
                      className="inline-flex items-center justify-center w-6 h-6 rounded-full bg-[var(--pc-surface-subtle)] hover:bg-[var(--pc-accent-soft)] text-[var(--pc-text-muted)] hover:text-[var(--pc-accent)] border-0 cursor-pointer"
                    >
                      {copiedId === link.id ? <Check size={12} /> : <Copy size={12} />}
                    </button>
                    {link.disabled_at && (
                      <span className="pc-chip pc-chip--archived">Paused</span>
                    )}
                    {expired && (
                      <span className="pc-chip pc-chip--archived">Expired</span>
                    )}
                    {link.has_password && (
                      <span className="pc-chip pc-chip--draft" title="Password protected">
                        <Lock size={11} /> Locked
                      </span>
                    )}
                    {hasTargeting && (
                      <span className="pc-chip pc-chip--draft" title="Device or geo targeting active">
                        <Smartphone size={11} /> Targeted
                      </span>
                    )}
                    {link.expires_at && !expired && (
                      <span className="pc-chip pc-chip--draft" title={`Expires ${link.expires_at}`}>
                        <Timer size={11} /> Expiring
                      </span>
                    )}
                    {link.campaign_id && campaignMap.has(link.campaign_id) && (
                      <button
                        type="button"
                        onClick={() =>
                          onCampaignFilterChange(
                            campaignFilter === link.campaign_id
                              ? ""
                              : link.campaign_id!,
                          )
                        }
                        title="Filter by campaign"
                        className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[11px] font-medium border border-[var(--pc-accent)]/35 bg-[var(--pc-accent-soft)] text-[var(--pc-accent)] cursor-pointer hover:opacity-85"
                      >
                        <Megaphone size={10} />
                        {campaignMap.get(link.campaign_id)!.name}
                      </button>
                    )}
                    {link.tag_ids.map((tid) => {
                      const t = tagMap.get(tid);
                      if (!t) return null;
                      const c = TAG_COLORS[t.color] || TAG_COLORS.blue;
                      return (
                        <span
                          key={tid}
                          className="px-2 py-0.5 rounded-full text-[11px] font-medium"
                          style={{ backgroundColor: c.bg, color: c.fg }}
                        >
                          {t.name}
                        </span>
                      );
                    })}
                  </div>

                  <div className="flex items-center gap-2 text-xs text-[var(--pc-text-muted)] min-w-0">
                    <span className="truncate" title={link.url}>
                      ↳ {link.url}
                    </span>
                    <span className="shrink-0 opacity-60">· {hostOf(link.url)}</span>
                  </div>

                  {((link.placements && link.placements.length > 0) || link.note) && (
                    <div className="flex flex-wrap items-center gap-1.5 pt-0.5 text-xs text-[var(--pc-text-muted)]">
                      {(link.placements || []).map((p, idx) => {
                        const label = p.channel || (p.url ? hostOf(p.url) : "Placement");
                        const titleText = p.note
                          ? `${p.url ? `${p.url} — ` : ""}${p.note}`
                          : p.url || label;
                        if (p.url) {
                          return (
                            <a
                              key={p.id || idx}
                              href={p.url}
                              target="_blank"
                              rel="noopener noreferrer"
                              title={titleText}
                              className="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-[var(--pc-border)] bg-[var(--pc-surface-subtle)]/70 hover:border-[var(--pc-accent)] hover:text-[var(--pc-accent)] text-[11px] font-medium text-[var(--pc-text)] no-underline transition-colors"
                            >
                              <MapPin size={10} className="text-[var(--pc-accent)] shrink-0" />
                              <span className="max-w-[200px] truncate">{label}</span>
                              <ExternalLink size={10} className="opacity-70 shrink-0" />
                            </a>
                          );
                        }
                        return (
                          <span
                            key={p.id || idx}
                            title={titleText}
                            className="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border border-[var(--pc-border)] bg-[var(--pc-surface-subtle)]/50 text-[11px] font-medium text-[var(--pc-text-muted)]"
                          >
                            <MapPin size={10} className="shrink-0" />
                            <span className="max-w-[200px] truncate">{label}</span>
                          </span>
                        );
                      })}
                      {link.note && (
                        <span className="text-[11px] text-[var(--pc-text-muted)] truncate max-w-md" title={link.note}>
                          {link.placements?.length ? "· " : ""}
                          {link.note}
                        </span>
                      )}
                    </div>
                  )}
                </div>

                {/* Right controls */}
                <div className="flex items-center gap-1.5 shrink-0">
                  <button
                    type="button"
                    onClick={() => onOpenAnalytics(link.id)}
                    className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg border border-[var(--pc-border)] bg-[var(--pc-surface-subtle)]/50 hover:border-[var(--pc-accent)] text-xs font-medium text-[var(--pc-text)] cursor-pointer"
                    title="View link analytics"
                  >
                    <BarChart3 size={13} className="text-[var(--pc-accent)]" />
                    <span>{link.clicks_count.toLocaleString()}</span>
                    <span className="text-[var(--pc-text-muted)] hidden sm:inline">clicks</span>
                  </button>

                  <Button variant="ghost" size="icon" title="QR Code" onClick={() => onOpenQR(link)}>
                    <QrCode size={14} />
                  </Button>
                  <Button variant="ghost" size="icon" title="Edit link" onClick={() => onEdit(link)}>
                    <Pencil size={14} />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    title="Duplicate"
                    onClick={() => void runAction("link.duplicate", link.id, "Link duplicated")}
                  >
                    <CopyPlus size={14} />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    title={link.disabled_at ? "Resume link" : "Pause link"}
                    onClick={() =>
                      void runAction(
                        "link.toggle_disabled",
                        link.id,
                        link.disabled_at ? "Link resumed" : "Link paused",
                      )
                    }
                  >
                    {link.disabled_at ? <Play size={14} /> : <Pause size={14} />}
                  </Button>
                  {showArchived ? (
                    <>
                      <Button
                        variant="ghost"
                        size="icon"
                        title="Restore link"
                        onClick={() => void runAction("link.restore", link.id, "Link restored")}
                      >
                        <RotateCcw size={14} />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        title="Delete permanently"
                        onClick={() => {
                          if (!window.confirm(`Permanently delete /${link.key} and its click history?`)) return;
                          void runAction("link.delete", link.id, "Link deleted");
                        }}
                      >
                        <Trash2 size={14} className="text-[var(--pc-danger)]" />
                      </Button>
                    </>
                  ) : (
                    <Button
                      variant="ghost"
                      size="icon"
                      title="Archive link"
                      onClick={() => void runAction("link.archive", link.id, "Link archived")}
                    >
                      <Archive size={14} />
                    </Button>
                  )}
                  <a
                    href={`/${encodeURIComponent(link.key)}`}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="pc-btn pc-btn--ghost pc-btn--icon"
                    title="Test redirect"
                  >
                    <ExternalLink size={14} />
                  </a>
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
