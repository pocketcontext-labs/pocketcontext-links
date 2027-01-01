import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  ChevronDown,
  ChevronRight,
  Dices,
  Globe,
  Image as ImageIcon,
  Lock,
  MapPin,
  Megaphone,
  Plus,
  Smartphone,
  Tag,
  Timer,
  Trash2,
  Upload,
  X,
} from "lucide-react";
import { api } from "../api";
import {
  buildDestinationPreview,
  randomKey,
  TAG_COLORS,
  type Campaign,
  type LinkPlacement,
  type LinkTag,
  type ShortLink,
  type UTMTemplate,
} from "../links/types";
import { QRCodeSVG } from "../links/QRCodeSVG";
import {
  Button,
  Dialog,
  DialogBackdrop,
  DialogClose,
  DialogContent,
  DialogTitle,
  Switch,
  toast,
} from "../components/ui/primitives";

type GeoRow = { code: string; url: string };
type PlacementRow = { id?: string; channel: string; url: string; note: string };

export function LinkModal({
  open,
  onOpenChange,
  editing,
  domainLabel,
  tags,
  campaigns,
  utmTemplates,
  onSaved,
  onCampaignCreated,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editing: ShortLink | null;
  domainLabel: string;
  tags: LinkTag[];
  campaigns: Campaign[];
  utmTemplates: UTMTemplate[];
  onSaved: () => void;
  onCampaignCreated?: () => void;
}) {
  const [url, setUrl] = useState("");
  const [key, setKey] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [imageAssetId, setImageAssetId] = useState("");
  const [imageUrl, setImageUrl] = useState("");
  const [proxy, setProxy] = useState(false);
  const [utmSource, setUtmSource] = useState("");
  const [utmMedium, setUtmMedium] = useState("");
  const [utmCampaign, setUtmCampaign] = useState("");
  const [utmTerm, setUtmTerm] = useState("");
  const [utmContent, setUtmContent] = useState("");
  const [password, setPassword] = useState("");
  const [clearPassword, setClearPassword] = useState(false);
  const [expiresAt, setExpiresAt] = useState("");
  const [expiredUrl, setExpiredUrl] = useState("");
  const [iosUrl, setIosUrl] = useState("");
  const [androidUrl, setAndroidUrl] = useState("");
  const [geoRows, setGeoRows] = useState<GeoRow[]>([]);
  const [campaignId, setCampaignId] = useState("");
  const [addingCampaign, setAddingCampaign] = useState(false);
  const [newCampaignName, setNewCampaignName] = useState("");
  const [creatingCampaign, setCreatingCampaign] = useState(false);
  const [selectedTags, setSelectedTags] = useState<string[]>([]);
  const [placements, setPlacements] = useState<PlacementRow[]>([]);
  const [note, setNote] = useState("");
  const [doIndex, setDoIndex] = useState(false);
  const [busy, setBusy] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [openSec, setOpenSec] = useState<Record<string, boolean>>({});
  const fileRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!open) return;
    setAddingCampaign(false);
    setNewCampaignName("");
    if (editing) {
      setUrl(editing.url);
      setKey(editing.key);
      setTitle(editing.title || "");
      setDescription(editing.description || "");
      setImageAssetId(editing.image_asset_id || "");
      setImageUrl(editing.image_url || "");
      setProxy(Boolean(editing.proxy));
      setUtmSource(editing.utm_source || "");
      setUtmMedium(editing.utm_medium || "");
      setUtmCampaign(editing.utm_campaign || "");
      setUtmTerm(editing.utm_term || "");
      setUtmContent(editing.utm_content || "");
      setPassword("");
      setClearPassword(false);
      setExpiresAt(editing.expires_at ? editing.expires_at.slice(0, 16) : "");
      setExpiredUrl(editing.expired_url || "");
      setIosUrl(editing.ios_url || "");
      setAndroidUrl(editing.android_url || "");
      setGeoRows(
        Object.entries(editing.geo || {}).map(([code, u]) => ({ code, url: u })),
      );
      setCampaignId(editing.campaign_id || "");
      setSelectedTags(editing.tag_ids || []);
      setPlacements(
        editing.placements && editing.placements.length > 0
          ? editing.placements.map((p: LinkPlacement) => ({
              id: p.id,
              channel: p.channel || "",
              url: p.url || "",
              note: p.note || "",
            }))
          : [{ channel: "", url: "", note: "" }],
      );
      setNote(editing.note || "");
      setDoIndex(Boolean(editing.do_index));
      setOpenSec({
        utm: Boolean(editing.utm_source || editing.utm_medium || editing.utm_campaign),
        og: Boolean(editing.proxy || editing.image_asset_id || editing.image_url),
        pw: Boolean(editing.has_password),
        exp: Boolean(editing.expires_at),
        target: Boolean(editing.ios_url || editing.android_url || Object.keys(editing.geo || {}).length > 0),
      });
    } else {
      setUrl("");
      setKey(randomKey(7));
      setTitle("");
      setDescription("");
      setImageAssetId("");
      setImageUrl("");
      setProxy(false);
      setUtmSource("");
      setUtmMedium("");
      setUtmCampaign("");
      setUtmTerm("");
      setUtmContent("");
      setPassword("");
      setClearPassword(false);
      setExpiresAt("");
      setExpiredUrl("");
      setIosUrl("");
      setAndroidUrl("");
      setGeoRows([]);
      setCampaignId("");
      setSelectedTags([]);
      setPlacements([{ channel: "", url: "", note: "" }]);
      setNote("");
      setDoIndex(false);
      setOpenSec({});
    }
  }, [open, editing]);

  const handleQuickCreateCampaign = async () => {
    const trimmed = newCampaignName.trim();
    if (!trimmed) return;
    setCreatingCampaign(true);
    try {
      const res = await api.writeOp<{ campaign: Campaign }>("campaign.create", {
        name: trimmed,
      });
      setCampaignId(res.campaign.id);
      setNewCampaignName("");
      setAddingCampaign(false);
      toast({ title: "Campaign created", description: res.campaign.name });
      onCampaignCreated?.();
    } catch (err) {
      toast({ title: "Could not create campaign", description: String(err) });
    } finally {
      setCreatingCampaign(false);
    }
  };

  const toggleSec = (name: string) =>
    setOpenSec((p) => ({ ...p, [name]: !p[name] }));

  const toggleTag = (id: string) =>
    setSelectedTags((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id],
    );

  const handleUploadOG = async (file?: File) => {
    if (!file) return;
    setUploading(true);
    try {
      const res = await api.uploadAsset(editing?.id || "", "og_image", file);
      setImageAssetId(res.id);
      setProxy(true);
      toast({ title: "OG image uploaded" });
    } catch (e) {
      toast({ title: "Upload failed", description: String(e) });
    } finally {
      setUploading(false);
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    try {
      const geo: Record<string, string> = {};
      for (const r of geoRows) {
        const c = r.code.trim().toUpperCase();
        const u = r.url.trim();
        if (c && u) geo[c] = u;
      }
      const payload: Record<string, unknown> = {
        url: url.trim(),
        key: key.trim(),
        title: title.trim(),
        description: description.trim(),
        image_asset_id: imageAssetId,
        image_url: imageUrl.trim(),
        proxy,
        utm_source: utmSource.trim(),
        utm_medium: utmMedium.trim(),
        utm_campaign: utmCampaign.trim(),
        utm_term: utmTerm.trim(),
        utm_content: utmContent.trim(),
        expires_at: expiresAt ? new Date(expiresAt).toISOString() : "",
        expired_url: expiredUrl.trim(),
        ios_url: iosUrl.trim(),
        android_url: androidUrl.trim(),
        geo,
        campaign_id: campaignId,
        tag_ids: selectedTags,
        placements: placements
          .map((p) => ({
            ...(p.id ? { id: p.id } : {}),
            channel: p.channel.trim(),
            url: p.url.trim(),
            note: p.note.trim(),
          }))
          .filter((p) => p.channel || p.url || p.note),
        note: note.trim(),
        do_index: doIndex,
      };
      if (password.trim()) {
        payload.password = password.trim();
      } else if (clearPassword) {
        payload.clear_password = true;
      }
      if (editing) {
        payload.link_id = editing.id;
        await api.writeOp("link.update", payload);
        toast({ title: "Short link updated" });
      } else {
        await api.writeOp("link.create", payload);
        toast({ title: "Short link created" });
      }
      onSaved();
      onOpenChange(false);
    } catch (err) {
      toast({
        title: editing ? "Could not update link" : "Could not create link",
        description: String(err),
      });
    } finally {
      setBusy(false);
    }
  };

  const shortPreview = `https://${domainLabel}/${key || "your-slug"}`;
  const destPreview = buildDestinationPreview(url, {
    utm_source: utmSource,
    utm_medium: utmMedium,
    utm_campaign: utmCampaign,
    utm_term: utmTerm,
    utm_content: utmContent,
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogBackdrop className="pc-dialog-backdrop" />
      <DialogContent className="pc-dialog-content !w-[min(780px,calc(100vw-2rem))] space-y-4">
        <div className="flex items-center justify-between gap-2 pb-2 border-b border-[var(--pc-border)]">
          <DialogTitle className="text-lg font-semibold">
            {editing ? `Edit /${editing.key}` : "Create short link"}
          </DialogTitle>
          <DialogClose className="pc-btn pc-btn--ghost pc-btn--icon" aria-label="Close">
            <X size={16} />
          </DialogClose>
        </div>

        <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-[1fr_200px] gap-4 items-start">
            <div className="space-y-3">
              <label className="block space-y-1">
                <span className="text-xs font-semibold">Destination URL *</span>
                <input
                  required
                  type="url"
                  value={url}
                  onChange={(e) => setUrl(e.target.value)}
                  placeholder="https://example.com/your-long-url"
                  className="pc-input"
                />
              </label>

              <label className="block space-y-1">
                <span className="text-xs font-semibold">Short Link</span>
                <div className="flex items-center gap-1.5">
                  <span className="px-2.5 py-2 rounded-lg bg-[var(--pc-surface-subtle)] border border-[var(--pc-border)] text-xs font-mono text-[var(--pc-text-muted)] truncate max-w-[200px]">
                    {domainLabel}/
                  </span>
                  <input
                    required
                    type="text"
                    value={key}
                    onChange={(e) => setKey(e.target.value)}
                    placeholder="launch"
                    className="pc-input font-mono flex-1"
                  />
                  <Button
                    variant="secondary"
                    size="icon"
                    title="Generate random key"
                    aria-label="Generate random key"
                    onClick={() => setKey(randomKey(7))}
                  >
                    <Dices size={15} />
                  </Button>
                </div>
              </label>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div className="space-y-1">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-medium flex items-center gap-1">
                      <Megaphone size={12} /> Campaign
                    </span>
                    <button
                      type="button"
                      onClick={() => setAddingCampaign((v) => !v)}
                      className="text-[11px] font-medium text-[var(--pc-accent)] hover:underline bg-transparent border-0 p-0 cursor-pointer"
                    >
                      {addingCampaign ? "Cancel" : "+ New campaign"}
                    </button>
                  </div>
                  {addingCampaign ? (
                    <div className="flex gap-1.5">
                      <input
                        type="text"
                        value={newCampaignName}
                        onChange={(e) => setNewCampaignName(e.target.value)}
                        onKeyDown={(e) => {
                          if (e.key === "Enter") {
                            e.preventDefault();
                            void handleQuickCreateCampaign();
                          }
                        }}
                        placeholder="e.g. monolith-vs-k8s"
                        className="pc-input text-xs flex-1"
                        autoFocus
                      />
                      <Button
                        variant="secondary"
                        size="sm"
                        disabled={creatingCampaign || !newCampaignName.trim()}
                        onClick={() => void handleQuickCreateCampaign()}
                      >
                        Add
                      </Button>
                    </div>
                  ) : (
                    <select
                      value={campaignId}
                      onChange={(e) => setCampaignId(e.target.value)}
                      className="pc-select"
                    >
                      <option value="">No campaign</option>
                      {campaigns.map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.name}
                        </option>
                      ))}
                    </select>
                  )}
                </div>
                <label className="block space-y-1">
                  <span className="text-xs font-medium">Note</span>
                  <input
                    type="text"
                    value={note}
                    onChange={(e) => setNote(e.target.value)}
                    placeholder="Internal note (visible in list)"
                    className="pc-input"
                  />
                </label>
              </div>

              {/* Placements ("Where it's used") */}
              <div className="space-y-1.5">
                <div className="flex items-center justify-between">
                  <span className="text-xs font-medium flex items-center gap-1">
                    <MapPin size={12} /> Where it&apos;s used (Placements)
                  </span>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() =>
                      setPlacements((prev) => [
                        ...prev,
                        { channel: "", url: "", note: "" },
                      ])
                    }
                  >
                    <Plus size={12} /> Add placement
                  </Button>
                </div>
                <div className="space-y-2">
                  {placements.map((row, idx) => (
                    <div
                      key={row.id || idx}
                      className="grid grid-cols-1 sm:grid-cols-[135px_1fr_auto] gap-1.5 items-center"
                    >
                      <input
                        type="text"
                        className="pc-input text-xs"
                        placeholder="Channel (e.g. r/k8s, X)"
                        value={row.channel}
                        onChange={(e) =>
                          setPlacements((prev) =>
                            prev.map((x, i) =>
                              i === idx ? { ...x, channel: e.target.value } : x,
                            ),
                          )
                        }
                      />
                      <div className="flex gap-1.5 min-w-0">
                        <input
                          type="url"
                          className="pc-input text-xs flex-1 min-w-0"
                          placeholder="Post or page URL (optional)"
                          value={row.url}
                          onChange={(e) =>
                            setPlacements((prev) =>
                              prev.map((x, i) =>
                                i === idx ? { ...x, url: e.target.value } : x,
                              ),
                            )
                          }
                        />
                        <input
                          type="text"
                          className="pc-input text-xs w-[110px] hidden sm:block"
                          placeholder="Note"
                          value={row.note}
                          onChange={(e) =>
                            setPlacements((prev) =>
                              prev.map((x, i) =>
                                i === idx ? { ...x, note: e.target.value } : x,
                              ),
                            )
                          }
                        />
                      </div>
                      {placements.length > 1 || row.channel || row.url || row.note ? (
                        <Button
                          variant="ghost"
                          size="icon"
                          aria-label="Remove placement"
                          onClick={() =>
                            setPlacements((prev) => {
                              const next = prev.filter((_, i) => i !== idx);
                              return next.length > 0
                                ? next
                                : [{ channel: "", url: "", note: "" }];
                            })
                          }
                        >
                          <Trash2 size={13} />
                        </Button>
                      ) : (
                        <div className="w-8" />
                      )}
                    </div>
                  ))}
                </div>
              </div>

              {tags.length > 0 && (
                <div className="space-y-1.5">
                  <span className="text-xs font-medium flex items-center gap-1">
                    <Tag size={12} /> Tags
                  </span>
                  <div className="flex flex-wrap gap-1.5">
                    {tags.map((t) => {
                      const active = selectedTags.includes(t.id);
                      const c = TAG_COLORS[t.color] || TAG_COLORS.blue;
                      return (
                        <button
                          key={t.id}
                          type="button"
                          onClick={() => toggleTag(t.id)}
                          className="px-2.5 py-1 rounded-full text-xs font-medium border cursor-pointer transition-opacity"
                          style={{
                            backgroundColor: active ? c.bg : "transparent",
                            color: active ? c.fg : "var(--pc-text-muted)",
                            borderColor: active ? c.fg : "var(--pc-border)",
                          }}
                        >
                          {t.name}
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>

            {/* Live QR Preview */}
            <div className="pc-card p-3 flex flex-col items-center gap-2 bg-[var(--pc-surface-subtle)]/40">
              <div className="text-[11px] font-semibold uppercase tracking-wider text-[var(--pc-text-muted)]">
                QR Code
              </div>
              <QRCodeSVG value={`${shortPreview}?qr=1`} size={136} />
              <div className="text-[11px] font-mono text-[var(--pc-text-muted)] truncate max-w-full">
                /{key || "..."}
              </div>
            </div>
          </div>

          {/* Collapsible Dub Power Features */}
          <div className="space-y-2 pt-2 border-t border-[var(--pc-border)]">
            {/* UTM Builder */}
            <SectionToggle
              title="UTM Parameters"
              badge={utmSource || utmCampaign ? "Active" : undefined}
              open={Boolean(openSec.utm)}
              onToggle={() => toggleSec("utm")}
            >
              {utmTemplates.length > 0 && (
                <div className="flex items-center gap-2 mb-2">
                  <span className="text-xs text-[var(--pc-text-muted)]">Apply template:</span>
                  <select
                    className="pc-select !w-auto text-xs"
                    defaultValue=""
                    onChange={(e) => {
                      const tpl = utmTemplates.find((x) => x.id === e.target.value);
                      if (!tpl) return;
                      setUtmSource(tpl.utm_source || "");
                      setUtmMedium(tpl.utm_medium || "");
                      setUtmCampaign(tpl.utm_campaign || "");
                      setUtmTerm(tpl.utm_term || "");
                      setUtmContent(tpl.utm_content || "");
                    }}
                  >
                    <option value="">Choose UTM template…</option>
                    {utmTemplates.map((tpl) => (
                      <option key={tpl.id} value={tpl.id}>
                        {tpl.name}
                      </option>
                    ))}
                  </select>
                </div>
              )}
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
                <input className="pc-input text-xs" placeholder="utm_source (e.g. twitter)" value={utmSource} onChange={(e) => setUtmSource(e.target.value)} />
                <input className="pc-input text-xs" placeholder="utm_medium (e.g. social)" value={utmMedium} onChange={(e) => setUtmMedium(e.target.value)} />
                <input className="pc-input text-xs" placeholder="utm_campaign (e.g. launch)" value={utmCampaign} onChange={(e) => setUtmCampaign(e.target.value)} />
                <input className="pc-input text-xs" placeholder="utm_term" value={utmTerm} onChange={(e) => setUtmTerm(e.target.value)} />
                <input className="pc-input text-xs sm:col-span-2" placeholder="utm_content" value={utmContent} onChange={(e) => setUtmContent(e.target.value)} />
              </div>
              {destPreview && (
                <div className="mt-2 text-[11px] font-mono text-[var(--pc-text-muted)] break-all bg-[var(--pc-surface-subtle)] rounded px-2.5 py-1.5">
                  Preview: {destPreview}
                </div>
              )}
            </SectionToggle>

            {/* Custom Social Preview (OG Proxy) */}
            <SectionToggle
              title="Custom Link Preview (OpenGraph / Twitter Card)"
              icon={<ImageIcon size={14} />}
              badge={proxy ? "Enabled" : undefined}
              open={Boolean(openSec.og)}
              onToggle={() => toggleSec("og")}
            >
              <div className="space-y-2.5">
                <div className="flex items-center justify-between">
                  <span className="text-xs">Serve custom OG metadata to social bots</span>
                  <Switch checked={proxy} onCheckedChange={setProxy} />
                </div>
                <input className="pc-input text-xs" placeholder="OG Title" value={title} onChange={(e) => setTitle(e.target.value)} />
                <textarea className="pc-textarea text-xs !min-h-[3.5rem]" placeholder="OG Description (max 280 chars)" maxLength={280} value={description} onChange={(e) => setDescription(e.target.value)} />
                <div className="flex flex-wrap items-center gap-2">
                  <input ref={fileRef} type="file" accept="image/png,image/jpeg,image/webp,image/gif" className="hidden" onChange={(e) => void handleUploadOG(e.target.files?.[0])} />
                  <Button variant="secondary" size="sm" disabled={uploading} onClick={() => fileRef.current?.click()}>
                    <Upload size={13} />
                    {imageAssetId ? "Replace OG image" : "Upload OG image"}
                  </Button>
                  <input className="pc-input text-xs flex-1" placeholder="or external OG image URL" value={imageUrl} onChange={(e) => setImageUrl(e.target.value)} />
                </div>
              </div>
            </SectionToggle>

            {/* Password Protection */}
            <SectionToggle
              title="Password Protection"
              icon={<Lock size={14} />}
              badge={password || (editing?.has_password && !clearPassword) ? "Locked" : undefined}
              open={Boolean(openSec.pw)}
              onToggle={() => toggleSec("pw")}
            >
              <div className="flex flex-wrap items-center gap-2">
                <input
                  type="password"
                  className="pc-input text-xs flex-1"
                  placeholder={editing?.has_password ? "Enter new password to replace" : "Set access password"}
                  value={password}
                  onChange={(e) => {
                    setPassword(e.target.value);
                    setClearPassword(false);
                  }}
                />
                {editing?.has_password && !clearPassword && (
                  <Button variant="ghost" size="sm" onClick={() => { setPassword(""); setClearPassword(true); }}>
                    Remove password
                  </Button>
                )}
              </div>
            </SectionToggle>

            {/* Expiration */}
            <SectionToggle
              title="Link Expiration"
              icon={<Timer size={14} />}
              badge={expiresAt ? "Scheduled" : undefined}
              open={Boolean(openSec.exp)}
              onToggle={() => toggleSec("exp")}
            >
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                <label className="block space-y-1">
                  <span className="text-xs text-[var(--pc-text-muted)]">Expires at</span>
                  <input type="datetime-local" className="pc-input text-xs" value={expiresAt} onChange={(e) => setExpiresAt(e.target.value)} />
                </label>
                <label className="block space-y-1">
                  <span className="text-xs text-[var(--pc-text-muted)]">Expired redirect URL</span>
                  <input type="url" className="pc-input text-xs" placeholder="https://example.com/ended" value={expiredUrl} onChange={(e) => setExpiredUrl(e.target.value)} />
                </label>
              </div>
            </SectionToggle>

            {/* Targeting (iOS / Android / Geo) */}
            <SectionToggle
              title="Device & Geo Targeting"
              icon={<Smartphone size={14} />}
              badge={iosUrl || androidUrl || geoRows.length > 0 ? "Active" : undefined}
              open={Boolean(openSec.target)}
              onToggle={() => toggleSec("target")}
            >
              <div className="space-y-2.5">
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                  <input type="url" className="pc-input text-xs" placeholder="iOS destination URL (App Store)" value={iosUrl} onChange={(e) => setIosUrl(e.target.value)} />
                  <input type="url" className="pc-input text-xs" placeholder="Android destination URL (Play Store)" value={androidUrl} onChange={(e) => setAndroidUrl(e.target.value)} />
                </div>
                <div className="space-y-1.5">
                  <div className="flex items-center justify-between">
                    <span className="text-xs text-[var(--pc-text-muted)] flex items-center gap-1">
                      <Globe size={12} /> Country redirects (2-letter ISO code, e.g. IT, US, DE)
                    </span>
                    <Button variant="ghost" size="sm" onClick={() => setGeoRows((p) => [...p, { code: "", url: "" }])}>
                      <Plus size={12} /> Add country
                    </Button>
                  </div>
                  {geoRows.map((row, idx) => (
                    <div key={idx} className="flex gap-2 items-center">
                      <input
                        className="pc-input text-xs !w-20 font-mono uppercase"
                        maxLength={2}
                        placeholder="IT"
                        value={row.code}
                        onChange={(e) =>
                          setGeoRows((p) =>
                            p.map((x, i) => (i === idx ? { ...x, code: e.target.value.toUpperCase() } : x)),
                          )
                        }
                      />
                      <input
                        type="url"
                        className="pc-input text-xs flex-1"
                        placeholder="https://example.com/it"
                        value={row.url}
                        onChange={(e) =>
                          setGeoRows((p) =>
                            p.map((x, i) => (i === idx ? { ...x, url: e.target.value } : x)),
                          )
                        }
                      />
                      <Button variant="ghost" size="icon" onClick={() => setGeoRows((p) => p.filter((_, i) => i !== idx))}>
                        <Trash2 size={13} />
                      </Button>
                    </div>
                  ))}
                </div>
              </div>
            </SectionToggle>
          </div>

          <div className="flex items-center justify-between pt-3 border-t border-[var(--pc-border)]">
            <label className="flex items-center gap-2 text-xs text-[var(--pc-text-muted)]">
              <Switch checked={doIndex} onCheckedChange={setDoIndex} />
              Allow search indexing
            </label>
            <div className="flex gap-2">
              <Button variant="secondary" onClick={() => onOpenChange(false)}>
                Cancel
              </Button>
              <Button variant="primary" type="submit" disabled={busy}>
                {busy ? "Saving…" : editing ? "Save changes" : "Create link"}
              </Button>
            </div>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}

function SectionToggle({
  title,
  icon,
  badge,
  open,
  onToggle,
  children,
}: {
  title: string;
  icon?: React.ReactNode;
  badge?: string;
  open: boolean;
  onToggle: () => void;
  children: React.ReactNode;
}) {
  return (
    <div className="rounded-xl border border-[var(--pc-border)] overflow-hidden">
      <button
        type="button"
        onClick={onToggle}
        className="w-full flex items-center justify-between gap-2 px-3.5 py-2.5 text-xs font-medium bg-[var(--pc-surface-subtle)]/40 hover:bg-[var(--pc-surface-subtle)] border-0 cursor-pointer text-[var(--pc-text)]"
      >
        <span className="flex items-center gap-2">
          {open ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
          {icon}
          {title}
        </span>
        {badge && <span className="pc-chip pc-chip--published">{badge}</span>}
      </button>
      {open && <div className="p-3.5 border-t border-[var(--pc-border)]">{children}</div>}
    </div>
  );
}
