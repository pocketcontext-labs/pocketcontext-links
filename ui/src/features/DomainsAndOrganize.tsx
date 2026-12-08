import { useEffect, useState, type FormEvent } from "react";
import { Folder, Plus, Tag, Trash2, UtensilsCrossed } from "lucide-react";
import { api } from "../api";
import {
  TAG_COLORS,
  type DomainSettings,
  type LinkFolder,
  type LinkTag,
  type TagColor,
  type UTMTemplate,
  type WorkspaceInfo,
} from "../links/types";
import { CustomDomainCard } from "../components/CustomDomainCard";
import { Button, toast } from "../components/ui/primitives";

export function DomainsView({
  workspace,
  onUpdated,
}: {
  workspace: WorkspaceInfo | null;
  onUpdated: () => void;
}) {
  const [rootUrl, setRootUrl] = useState("");
  const [notFoundUrl, setNotFoundUrl] = useState("");
  const [expiredUrl, setExpiredUrl] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!workspace?.domain_settings) return;
    setRootUrl(workspace.domain_settings.root_redirect_url || "");
    setNotFoundUrl(workspace.domain_settings.not_found_url || "");
    setExpiredUrl(workspace.domain_settings.expired_url || "");
  }, [workspace]);

  const save = async (e: FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      const ds: DomainSettings = {
        root_redirect_url: rootUrl.trim(),
        not_found_url: notFoundUrl.trim(),
        expired_url: expiredUrl.trim(),
      };
      await api.updateDomainSettings(ds);
      toast({ title: "Domain routing saved" });
      onUpdated();
    } catch (err) {
      toast({ title: "Save failed", description: String(err) });
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="max-w-3xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Domains &amp; Routing</h1>
        <p className="text-sm text-[var(--pc-text-muted)] mt-1">
          Your custom domain is dedicated exclusively to short-link redirects — Studio UI, login, and MCP remain private on your Drop origin.
        </p>
      </div>

      <CustomDomainCard
        primaryDomain={workspace?.primary_domain}
        runtimeDomain={workspace?.custom_domain}
        originDescription="Drop workspace origin (Studio UI, owner sign-in, MCP endpoint, and fallback short links)."
        activeDescription="Used automatically for all short links. Studio UI, sign-in, and MCP stay on your Drop origin."
        loadDomain={api.readCustomDomain}
        onUpdated={onUpdated}
      />

      <section className="pc-card p-5">
        <form onSubmit={(e) => void save(e)} className="space-y-4">
          <div>
            <h2 className="text-base font-semibold">Domain Fallback Redirects</h2>
            <p className="text-xs text-[var(--pc-text-muted)] mt-0.5">
              Configure where visitors land when opening your custom domain root or an invalid/expired short link.
            </p>
          </div>

          <label className="block space-y-1">
            <span className="text-xs font-medium">
              Root Domain Redirect (<code>https://{workspace?.custom_domain || "go.yourdomain.com"}/</code>)
            </span>
            <input
              type="url"
              value={rootUrl}
              onChange={(e) => setRootUrl(e.target.value)}
              placeholder="https://www.yourdomain.com"
              className="pc-input"
            />
          </label>

          <label className="block space-y-1">
            <span className="text-xs font-medium">Not Found (404) Redirect URL</span>
            <input
              type="url"
              value={notFoundUrl}
              onChange={(e) => setNotFoundUrl(e.target.value)}
              placeholder="https://www.yourdomain.com/404"
              className="pc-input"
            />
          </label>

          <label className="block space-y-1">
            <span className="text-xs font-medium">Default Expired Link Redirect URL</span>
            <input
              type="url"
              value={expiredUrl}
              onChange={(e) => setExpiredUrl(e.target.value)}
              placeholder="https://www.yourdomain.com/expired"
              className="pc-input"
            />
          </label>

          <Button variant="primary" type="submit" disabled={saving}>
            {saving ? "Saving…" : "Save routing settings"}
          </Button>
        </form>
      </section>
    </div>
  );
}

export function OrganizeView({
  tags,
  folders,
  utmTemplates,
  onReload,
}: {
  tags: LinkTag[];
  folders: LinkFolder[];
  utmTemplates: UTMTemplate[];
  onReload: () => void;
}) {
  const [tagName, setTagName] = useState("");
  const [tagColor, setTagColor] = useState<TagColor>("blue");
  const [folderName, setFolderName] = useState("");
  const [folderDesc, setFolderDesc] = useState("");
  const [utmName, setUtmName] = useState("");
  const [utmSource, setUtmSource] = useState("");
  const [utmMedium, setUtmMedium] = useState("");
  const [utmCampaign, setUtmCampaign] = useState("");

  const addTag = async (e: FormEvent) => {
    e.preventDefault();
    if (!tagName.trim()) return;
    try {
      await api.writeOp("tag.create", { name: tagName.trim(), color: tagColor });
      setTagName("");
      toast({ title: "Tag created" });
      onReload();
    } catch (err) {
      toast({ title: "Could not create tag", description: String(err) });
    }
  };

  const addFolder = async (e: FormEvent) => {
    e.preventDefault();
    if (!folderName.trim()) return;
    try {
      await api.writeOp("folder.create", {
        name: folderName.trim(),
        description: folderDesc.trim(),
      });
      setFolderName("");
      setFolderDesc("");
      toast({ title: "Folder created" });
      onReload();
    } catch (err) {
      toast({ title: "Could not create folder", description: String(err) });
    }
  };

  const addUTM = async (e: FormEvent) => {
    e.preventDefault();
    if (!utmName.trim()) return;
    try {
      await api.writeOp("utm.create", {
        name: utmName.trim(),
        utm_source: utmSource.trim(),
        utm_medium: utmMedium.trim(),
        utm_campaign: utmCampaign.trim(),
      });
      setUtmName("");
      setUtmSource("");
      setUtmMedium("");
      setUtmCampaign("");
      toast({ title: "UTM template saved" });
      onReload();
    } catch (err) {
      toast({ title: "Could not save UTM template", description: String(err) });
    }
  };

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Tags, Folders &amp; UTMs</h1>
        <p className="text-sm text-[var(--pc-text-muted)] mt-1">
          Organize short links into folders and tags, and keep reusable UTM campaign presets.
        </p>
      </div>

      {/* Tags */}
      <section className="pc-card p-5 space-y-4">
        <div className="flex items-center gap-2">
          <Tag size={16} className="text-[var(--pc-accent)]" />
          <h2 className="text-base font-semibold">Tags</h2>
        </div>
        <form onSubmit={(e) => void addTag(e)} className="flex flex-wrap gap-2">
          <input
            required
            className="pc-input flex-1 min-w-[160px]"
            placeholder="New tag name (e.g. Newsletter)"
            value={tagName}
            onChange={(e) => setTagName(e.target.value)}
          />
          <select
            className="pc-select !w-auto"
            value={tagColor}
            onChange={(e) => setTagColor(e.target.value as TagColor)}
          >
            {Object.keys(TAG_COLORS).map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </select>
          <Button variant="primary" size="sm" type="submit">
            <Plus size={14} /> Add tag
          </Button>
        </form>
        <div className="flex flex-wrap gap-2">
          {tags.map((t) => {
            const c = TAG_COLORS[t.color] || TAG_COLORS.blue;
            return (
              <span
                key={t.id}
                className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-medium"
                style={{ backgroundColor: c.bg, color: c.fg }}
              >
                {t.name} ({t.links_count ?? 0})
                <button
                  type="button"
                  onClick={async () => {
                    await api.writeOp("tag.delete", { tag_id: t.id });
                    onReload();
                  }}
                  className="bg-transparent border-0 p-0 cursor-pointer opacity-70 hover:opacity-100"
                  style={{ color: c.fg }}
                  aria-label={`Delete ${t.name}`}
                >
                  ×
                </button>
              </span>
            );
          })}
          {tags.length === 0 && (
            <p className="text-xs text-[var(--pc-text-muted)]">No tags yet.</p>
          )}
        </div>
      </section>

      {/* Folders */}
      <section className="pc-card p-5 space-y-4">
        <div className="flex items-center gap-2">
          <Folder size={16} className="text-[var(--pc-accent)]" />
          <h2 className="text-base font-semibold">Folders</h2>
        </div>
        <form onSubmit={(e) => void addFolder(e)} className="flex flex-wrap gap-2">
          <input
            required
            className="pc-input flex-1 min-w-[160px]"
            placeholder="Folder name (e.g. Q4 Launch)"
            value={folderName}
            onChange={(e) => setFolderName(e.target.value)}
          />
          <input
            className="pc-input flex-1 min-w-[180px]"
            placeholder="Description (optional)"
            value={folderDesc}
            onChange={(e) => setFolderDesc(e.target.value)}
          />
          <Button variant="primary" size="sm" type="submit">
            <Plus size={14} /> Add folder
          </Button>
        </form>
        {folders.length === 0 ? (
          <p className="text-xs text-[var(--pc-text-muted)]">No folders yet.</p>
        ) : (
          <ul className="divide-y divide-[var(--pc-border)]">
            {folders.map((f) => (
              <li key={f.id} className="py-2.5 flex items-center justify-between gap-2 text-sm">
                <div>
                  <span className="font-medium">{f.name}</span>
                  <span className="text-xs text-[var(--pc-text-muted)] ml-2">
                    {f.links_count ?? 0} links
                  </span>
                  {f.description && (
                    <div className="text-xs text-[var(--pc-text-muted)]">{f.description}</div>
                  )}
                </div>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={async () => {
                    await api.writeOp("folder.delete", { folder_id: f.id });
                    onReload();
                  }}
                >
                  <Trash2 size={14} />
                </Button>
              </li>
            ))}
          </ul>
        )}
      </section>

      {/* UTM Templates */}
      <section className="pc-card p-5 space-y-4">
        <div className="flex items-center gap-2">
          <UtensilsCrossed size={16} className="text-[var(--pc-accent)]" />
          <h2 className="text-base font-semibold">UTM Templates</h2>
        </div>
        <form onSubmit={(e) => void addUTM(e)} className="grid grid-cols-1 sm:grid-cols-4 gap-2">
          <input required className="pc-input text-xs" placeholder="Template name" value={utmName} onChange={(e) => setUtmName(e.target.value)} />
          <input className="pc-input text-xs" placeholder="utm_source" value={utmSource} onChange={(e) => setUtmSource(e.target.value)} />
          <input className="pc-input text-xs" placeholder="utm_medium" value={utmMedium} onChange={(e) => setUtmMedium(e.target.value)} />
          <div className="flex gap-2">
            <input className="pc-input text-xs flex-1" placeholder="utm_campaign" value={utmCampaign} onChange={(e) => setUtmCampaign(e.target.value)} />
            <Button variant="primary" size="sm" type="submit">
              <Plus size={14} />
            </Button>
          </div>
        </form>
        {utmTemplates.length === 0 ? (
          <p className="text-xs text-[var(--pc-text-muted)]">No UTM templates yet.</p>
        ) : (
          <ul className="divide-y divide-[var(--pc-border)]">
            {utmTemplates.map((u) => (
              <li key={u.id} className="py-2.5 flex items-center justify-between gap-2 text-xs">
                <div>
                  <div className="font-semibold text-sm">{u.name}</div>
                  <div className="font-mono text-[var(--pc-text-muted)]">
                    {[
                      u.utm_source && `source=${u.utm_source}`,
                      u.utm_medium && `medium=${u.utm_medium}`,
                      u.utm_campaign && `campaign=${u.utm_campaign}`,
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                  </div>
                </div>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={async () => {
                    await api.writeOp("utm.delete", { template_id: u.id });
                    onReload();
                  }}
                >
                  <Trash2 size={14} />
                </Button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
