import { useEffect, useState } from "react";
import {
  ArrowLeft,
  Bot,
  Download,
  MousePointerClick,
  QrCode,
} from "lucide-react";
import { api } from "../api";
import type {
  AnalyticsBucket,
  AnalyticsData,
  ClickRecord,
  ShortLink,
} from "../links/types";
import { Button } from "../components/ui/primitives";

const PERIODS: { id: "24h" | "7d" | "30d" | "90d" | "all"; label: string }[] = [
  { id: "24h", label: "24h" },
  { id: "7d", label: "7d" },
  { id: "30d", label: "30d" },
  { id: "90d", label: "90d" },
  { id: "all", label: "All time" },
];

export function AnalyticsView({
  links,
  selectedLinkId,
  onSelectLink,
  onBackToLinks,
}: {
  links: ShortLink[];
  selectedLinkId?: string;
  onSelectLink: (linkId?: string) => void;
  onBackToLinks: () => void;
}) {
  const [period, setPeriod] = useState<"24h" | "7d" | "30d" | "90d" | "all">("30d");
  const [data, setData] = useState<AnalyticsData | null>(null);
  const [clicks, setClicks] = useState<ClickRecord[]>([]);
  const [loading, setLoading] = useState(true);

  const selectedLink = links.find((l) => l.id === selectedLinkId);

  useEffect(() => {
    let active = true;
    setLoading(true);
    Promise.all([
      api.readAnalytics({ link_id: selectedLinkId || "", period }),
      api.readClicks(selectedLinkId, 30),
    ])
      .then(([an, cl]) => {
        if (!active) return;
        setData(an);
        setClicks(cl.clicks || []);
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [selectedLinkId, period]);

  const maxBucket = Math.max(
    1,
    ...(data?.timeseries || []).map((t) => t.clicks),
  );

  return (
    <div className="max-w-5xl mx-auto space-y-5">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div className="flex items-center gap-2.5 min-w-0">
          {selectedLinkId && (
            <Button variant="ghost" size="icon" onClick={onBackToLinks} aria-label="Back">
              <ArrowLeft size={16} />
            </Button>
          )}
          <div className="min-w-0">
            <h1 className="text-2xl font-semibold tracking-tight truncate">
              {selectedLink ? `Analytics · /${selectedLink.key}` : "Analytics"}
            </h1>
            <p className="text-xs text-[var(--pc-text-muted)] truncate">
              {selectedLink
                ? `${selectedLink.short_url} → ${selectedLink.url}`
                : "Privacy-first click analytics across all short links (zero cookies, zero raw IP storage)."}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <select
            value={selectedLinkId || ""}
            onChange={(e) => onSelectLink(e.target.value || undefined)}
            className="pc-select !w-auto text-xs"
          >
            <option value="">All links</option>
            {links.map((l) => (
              <option key={l.id} value={l.id}>
                /{l.key} ({l.clicks_count})
              </option>
            ))}
          </select>

          <div className="flex items-center gap-0.5 rounded-lg border border-[var(--pc-border)] p-0.5 bg-[var(--pc-surface)]">
            {PERIODS.map((p) => (
              <button
                key={p.id}
                type="button"
                onClick={() => setPeriod(p.id)}
                className={`px-2.5 py-1 rounded-md text-xs font-medium border-0 cursor-pointer ${
                  period === p.id
                    ? "bg-[var(--pc-accent-soft)] text-[var(--pc-accent)]"
                    : "bg-transparent text-[var(--pc-text-muted)]"
                }`}
              >
                {p.label}
              </button>
            ))}
          </div>

          <Button
            variant="secondary"
            size="sm"
            onClick={() =>
              void api.downloadAuthenticated(
                `/api/links/export/clicks.csv${selectedLinkId ? `?link_id=${encodeURIComponent(selectedLinkId)}` : ""}`,
                `clicks-${selectedLink?.key || "all"}.csv`,
              )
            }
          >
            <Download size={14} />
            CSV
          </Button>
        </div>
      </div>

      {/* KPIs */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div className="pc-card p-4">
          <div className="text-xs text-[var(--pc-text-muted)] flex items-center gap-1.5">
            <MousePointerClick size={14} /> Total Clicks
          </div>
          <div className="text-3xl font-semibold mt-1">
            {loading ? "—" : (data?.clicks ?? 0).toLocaleString()}
          </div>
        </div>
        <div className="pc-card p-4">
          <div className="text-xs text-[var(--pc-text-muted)] flex items-center gap-1.5">
            <QrCode size={14} /> QR Scans
          </div>
          <div className="text-3xl font-semibold mt-1">
            {loading ? "—" : (data?.qr_scans ?? 0).toLocaleString()}
          </div>
        </div>
        <div className="pc-card p-4">
          <div className="text-xs text-[var(--pc-text-muted)] flex items-center gap-1.5">
            <Bot size={14} /> Bot / Preview Hits
          </div>
          <div className="text-3xl font-semibold mt-1">
            {loading ? "—" : (data?.bot_clicks ?? 0).toLocaleString()}
          </div>
        </div>
      </div>

      {/* Timeseries */}
      <div className="pc-card p-5 space-y-3">
        <div className="text-xs font-semibold uppercase tracking-wider text-[var(--pc-text-muted)]">
          Clicks over time
        </div>
        {!data || data.timeseries.length === 0 ? (
          <div className="h-32 grid place-items-center text-xs text-[var(--pc-text-muted)]">
            No clicks recorded in this period yet.
          </div>
        ) : (
          <div className="flex items-end gap-1.5 h-36">
            {data.timeseries.map((pt) => (
              <div
                key={pt.bucket}
                className="flex-1 h-full flex flex-col justify-end items-center gap-1 group"
                title={`${pt.bucket}: ${pt.clicks} clicks (${pt.qr} QR)`}
              >
                <div
                  className="w-full rounded-t bg-[var(--pc-accent)] transition-opacity group-hover:opacity-80"
                  style={{
                    height: `${Math.max(4, Math.round((pt.clicks / maxBucket) * 100))}%`,
                  }}
                />
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Breakdowns */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {!selectedLinkId && (
          <div className="pc-card p-4 space-y-2.5">
            <div className="text-xs font-semibold uppercase tracking-wider text-[var(--pc-text-muted)]">
              Top Links
            </div>
            {(data?.top_links || []).length === 0 ? (
              <p className="text-xs text-[var(--pc-text-muted)]">No data yet</p>
            ) : (
              <ul className="space-y-2 text-sm">
                {(data?.top_links || []).map((tl) => (
                  <li key={tl.link_id} className="flex items-center justify-between gap-2">
                    <button
                      type="button"
                      onClick={() => onSelectLink(tl.link_id)}
                      className="text-left font-mono text-xs text-[var(--pc-accent)] hover:underline bg-transparent border-0 p-0 cursor-pointer truncate"
                    >
                      /{tl.key}
                    </button>
                    <span className="font-mono text-xs font-semibold">{tl.clicks}</span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
        <BreakdownCard title="Referrers" rows={data?.referers || []} />
        <BreakdownCard title="Countries" rows={data?.countries || []} />
        <BreakdownCard title="Devices" rows={data?.devices || []} />
        <BreakdownCard title="Operating Systems" rows={data?.os || []} />
        <BreakdownCard title="Browsers" rows={data?.browsers || []} />
        {(data?.utm_sources?.length || 0) > 0 && (
          <BreakdownCard title="UTM Sources" rows={data?.utm_sources || []} />
        )}
        {(data?.utm_campaigns?.length || 0) > 0 && (
          <BreakdownCard title="UTM Campaigns" rows={data?.utm_campaigns || []} />
        )}
      </div>

      {/* Recent Click Events */}
      <div className="pc-card overflow-x-auto">
        <div className="px-4 py-3 border-b border-[var(--pc-border)] text-xs font-semibold uppercase tracking-wider text-[var(--pc-text-muted)]">
          Recent clicks
        </div>
        {clicks.length === 0 ? (
          <div className="p-6 text-xs text-[var(--pc-text-muted)] text-center">
            No click events recorded yet.
          </div>
        ) : (
          <table className="w-full text-xs border-collapse">
            <thead>
              <tr className="border-b border-[var(--pc-border)] text-left text-[var(--pc-text-muted)]">
                <th className="p-2.5">Link</th>
                <th className="p-2.5">Country</th>
                <th className="p-2.5">Device / OS</th>
                <th className="p-2.5">Browser</th>
                <th className="p-2.5">Referer</th>
                <th className="p-2.5">Source</th>
                <th className="p-2.5">Time</th>
              </tr>
            </thead>
            <tbody>
              {clicks.map((c) => (
                <tr key={c.id} className="border-b border-[var(--pc-border)] last:border-b-0">
                  <td className="p-2.5 font-mono">/{c.key}</td>
                  <td className="p-2.5">{c.country || "—"}</td>
                  <td className="p-2.5">{c.device} · {c.os}</td>
                  <td className="p-2.5">{c.browser}</td>
                  <td className="p-2.5">{c.referer || "Direct"}</td>
                  <td className="p-2.5">
                    {c.qr ? <span className="pc-chip pc-chip--published">QR</span> : c.utm_source || "Link"}
                  </td>
                  <td className="p-2.5 text-[var(--pc-text-muted)] whitespace-nowrap">
                    {c.created.slice(0, 19).replace("T", " ")}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}

function BreakdownCard({ title, rows }: { title: string; rows: AnalyticsBucket[] }) {
  const max = Math.max(1, ...rows.map((r) => r.count));
  return (
    <div className="pc-card p-4 space-y-2.5">
      <div className="text-xs font-semibold uppercase tracking-wider text-[var(--pc-text-muted)]">
        {title}
      </div>
      {rows.length === 0 ? (
        <p className="text-xs text-[var(--pc-text-muted)]">No data yet</p>
      ) : (
        <ul className="space-y-1.5 text-xs">
          {rows.map((r, i) => (
            <li key={i} className="space-y-0.5">
              <div className="flex items-center justify-between gap-2">
                <span className="truncate font-medium">{r.label}</span>
                <span className="font-mono text-[var(--pc-text-muted)]">{r.count}</span>
              </div>
              <div className="h-1.5 rounded-full bg-[var(--pc-surface-subtle)] overflow-hidden">
                <div
                  className="h-full rounded-full bg-[var(--pc-accent)]/70"
                  style={{ width: `${Math.max(4, Math.round((r.count / max) * 100))}%` }}
                />
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
