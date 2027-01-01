import { useState, type FormEvent } from "react";
import {
  BarChart3,
  Check,
  Link2,
  Megaphone,
  Pencil,
  Plus,
  Trash2,
  X,
} from "lucide-react";
import { api } from "../api";
import type { Campaign } from "../links/types";
import { Button, toast } from "../components/ui/primitives";

export function CampaignsView({
  campaigns,
  onViewLinks,
  onOpenAnalytics,
  onReload,
}: {
  campaigns: Campaign[];
  onViewLinks: (campaignId: string) => void;
  onOpenAnalytics: (campaignId: string) => void;
  onReload: () => void;
}) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [creating, setCreating] = useState(false);
  const [editingId, setEditingId] = useState("");
  const [editName, setEditName] = useState("");
  const [editDesc, setEditDesc] = useState("");
  const [savingEdit, setSavingEdit] = useState(false);

  const totalLinks = campaigns.reduce((acc, c) => acc + (c.links_count || 0), 0);
  const totalClicks = campaigns.reduce((acc, c) => acc + (c.total_clicks || 0), 0);

  const handleCreate = async (e: FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;
    setCreating(true);
    try {
      await api.writeOp("campaign.create", {
        name: name.trim(),
        description: description.trim(),
      });
      setName("");
      setDescription("");
      toast({ title: "Campaign created" });
      onReload();
    } catch (err) {
      toast({ title: "Could not create campaign", description: String(err) });
    } finally {
      setCreating(false);
    }
  };

  const startEdit = (c: Campaign) => {
    setEditingId(c.id);
    setEditName(c.name);
    setEditDesc(c.description || "");
  };

  const saveEdit = async (id: string) => {
    if (!editName.trim()) return;
    setSavingEdit(true);
    try {
      await api.writeOp("campaign.update", {
        campaign_id: id,
        name: editName.trim(),
        description: editDesc.trim(),
      });
      setEditingId("");
      toast({ title: "Campaign updated" });
      onReload();
    } catch (err) {
      toast({ title: "Could not update campaign", description: String(err) });
    } finally {
      setSavingEdit(false);
    }
  };

  const removeCampaign = async (c: Campaign) => {
    if (
      !window.confirm(
        `Delete campaign "${c.name}"? Its short links will be kept and unassigned.`,
      )
    ) {
      return;
    }
    try {
      await api.writeOp("campaign.delete", { campaign_id: c.id });
      toast({ title: "Campaign deleted" });
      onReload();
    } catch (err) {
      toast({ title: "Could not delete campaign", description: String(err) });
    }
  };

  return (
    <div className="max-w-5xl mx-auto space-y-5">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Campaigns</h1>
        <p className="text-sm text-[var(--pc-text-muted)] mt-0.5">
          {campaigns.length} {campaigns.length === 1 ? "campaign" : "campaigns"} ·{" "}
          {totalLinks.toLocaleString()} links · {totalClicks.toLocaleString()} total clicks
        </p>
      </div>

      {/* Create Campaign */}
      <section className="pc-card p-4">
        <form onSubmit={(e) => void handleCreate(e)} className="flex flex-wrap gap-2.5 items-center">
          <input
            required
            className="pc-input flex-1 min-w-[180px]"
            placeholder="Campaign name (e.g. monolith-vs-k8s, berlin-meetup)"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          <input
            className="pc-input flex-[1.3] min-w-[200px]"
            placeholder="Description or goal (optional)"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
          <Button variant="primary" type="submit" disabled={creating}>
            <Plus size={15} />
            {creating ? "Creating…" : "Create campaign"}
          </Button>
        </form>
      </section>

      {/* Campaigns List */}
      {campaigns.length === 0 ? (
        <div className="pc-card p-12 text-center space-y-2.5">
          <Megaphone size={28} className="mx-auto text-[var(--pc-text-muted)]" />
          <div className="text-base font-medium">No campaigns yet</div>
          <p className="text-sm text-[var(--pc-text-muted)] max-w-md mx-auto">
            Group short links for a launch, article, or event into a campaign to compare channels and track aggregated click analytics.
          </p>
        </div>
      ) : (
        <ul className="space-y-2.5">
          {campaigns.map((c) => {
            const isEditing = editingId === c.id;
            return (
              <li
                key={c.id}
                className="pc-card p-4 flex flex-col md:flex-row md:items-center justify-between gap-3 hover:border-[var(--pc-border-strong)] transition-colors"
              >
                {isEditing ? (
                  <div className="flex-1 flex flex-wrap gap-2 items-center">
                    <input
                      className="pc-input flex-1 min-w-[160px]"
                      value={editName}
                      onChange={(e) => setEditName(e.target.value)}
                      placeholder="Campaign name"
                    />
                    <input
                      className="pc-input flex-[1.3] min-w-[180px]"
                      value={editDesc}
                      onChange={(e) => setEditDesc(e.target.value)}
                      placeholder="Description"
                    />
                    <Button
                      variant="primary"
                      size="sm"
                      disabled={savingEdit}
                      onClick={() => void saveEdit(c.id)}
                    >
                      <Check size={14} /> Save
                    </Button>
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label="Cancel edit"
                      onClick={() => setEditingId("")}
                    >
                      <X size={14} />
                    </Button>
                  </div>
                ) : (
                  <>
                    <div className="min-w-0 flex-1 space-y-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <Megaphone size={15} className="text-[var(--pc-accent)] shrink-0" />
                        <span className="font-semibold text-sm text-[var(--pc-text)]">
                          {c.name}
                        </span>
                        <span className="text-xs text-[var(--pc-text-muted)]">
                          {c.links_count} {c.links_count === 1 ? "link" : "links"}
                        </span>
                      </div>
                      {c.description && (
                        <p className="text-xs text-[var(--pc-text-muted)]">{c.description}</p>
                      )}
                    </div>

                    <div className="flex items-center gap-1.5 shrink-0">
                      <button
                        type="button"
                        onClick={() => onOpenAnalytics(c.id)}
                        className="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg border border-[var(--pc-border)] bg-[var(--pc-surface-subtle)]/50 hover:border-[var(--pc-accent)] text-xs font-medium text-[var(--pc-text)] cursor-pointer"
                        title="View campaign analytics"
                      >
                        <BarChart3 size={13} className="text-[var(--pc-accent)]" />
                        <span>{c.total_clicks.toLocaleString()}</span>
                        <span className="text-[var(--pc-text-muted)] hidden sm:inline">clicks</span>
                      </button>

                      <Button
                        variant="secondary"
                        size="sm"
                        onClick={() => onViewLinks(c.id)}
                      >
                        <Link2 size={13} />
                        Links
                      </Button>

                      <Button
                        variant="ghost"
                        size="icon"
                        title="Edit campaign"
                        onClick={() => startEdit(c)}
                      >
                        <Pencil size={14} />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        title="Delete campaign"
                        onClick={() => void removeCampaign(c)}
                      >
                        <Trash2 size={14} className="text-[var(--pc-danger)]" />
                      </Button>
                    </div>
                  </>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
