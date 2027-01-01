export type TagColor =
  | "blue"
  | "green"
  | "red"
  | "yellow"
  | "purple"
  | "pink"
  | "brown"
  | "gray";

export interface ShortLink {
  id: string;
  key: string;
  url: string;
  short_url: string;
  platform_url?: string;
  title: string;
  description: string;
  image_asset_id?: string;
  image_url?: string;
  proxy: boolean;
  utm_source?: string;
  utm_medium?: string;
  utm_campaign?: string;
  utm_term?: string;
  utm_content?: string;
  has_password: boolean;
  expires_at?: string;
  expired_url?: string;
  ios_url?: string;
  android_url?: string;
  geo?: Record<string, string>;
  campaign_id?: string;
  tag_ids: string[];
  placements: LinkPlacement[];
  note?: string;
  do_index: boolean;
  public_stats: boolean;
  clicks_count: number;
  last_clicked_at?: string;
  disabled_at?: string;
  archived_at?: string;
  created?: string;
  updated?: string;
}

export interface LinkTag {
  id: string;
  name: string;
  color: TagColor;
  links_count?: number;
  created?: string;
}

export interface Campaign {
  id: string;
  name: string;
  description: string;
  links_count: number;
  total_clicks: number;
  created?: string;
  updated?: string;
}

export interface LinkPlacement {
  id?: string;
  link_id?: string;
  link_key?: string;
  channel: string;
  url?: string;
  note?: string;
  placed_at?: string;
  created?: string;
  updated?: string;
}

export interface UTMTemplate {
  id: string;
  name: string;
  utm_source?: string;
  utm_medium?: string;
  utm_campaign?: string;
  utm_term?: string;
  utm_content?: string;
}

export interface DomainSettings {
  root_redirect_url: string;
  not_found_url: string;
  expired_url: string;
}

export interface CustomDomainView {
  hostname: string;
  manage_url?: string;
  support_url?: string;
}

export interface WorkspaceInfo {
  primary_domain?: string;
  custom_domain?: string;
  canonical_base_url: string;
  platform_base_url?: string;
  links_count: number;
  total_clicks: number;
  domain_settings: DomainSettings;
}

export interface AnalyticsBucket {
  label: string;
  count: number;
}

export interface AnalyticsData {
  period: string;
  clicks: number;
  qr_scans: number;
  bot_clicks: number;
  timeseries: { bucket: string; clicks: number; qr: number }[];
  top_links: {
    link_id: string;
    key: string;
    short_url: string;
    url: string;
    clicks: number;
  }[];
  campaigns: AnalyticsBucket[];
  countries: AnalyticsBucket[];
  devices: AnalyticsBucket[];
  os: AnalyticsBucket[];
  browsers: AnalyticsBucket[];
  referers: AnalyticsBucket[];
  utm_sources: AnalyticsBucket[];
  utm_mediums: AnalyticsBucket[];
  utm_campaigns: AnalyticsBucket[];
}

export interface ClickRecord {
  id: string;
  link_id: string;
  key: string;
  country: string;
  device: string;
  os: string;
  browser: string;
  referer: string;
  utm_source?: string;
  utm_medium?: string;
  utm_campaign?: string;
  qr: boolean;
  bot: boolean;
  created: string;
}

export const TAG_COLORS: Record<TagColor, { bg: string; fg: string }> = {
  blue: { bg: "#dbeafe", fg: "#1d4ed8" },
  green: { bg: "#dcfce7", fg: "#15803d" },
  red: { bg: "#fee2e2", fg: "#b91c1c" },
  yellow: { bg: "#fef9c3", fg: "#a16207" },
  purple: { bg: "#f3e8ff", fg: "#7e22ce" },
  pink: { bg: "#fce7f3", fg: "#be185d" },
  brown: { bg: "#ffedd5", fg: "#9a3412" },
  gray: { bg: "#f3f4f6", fg: "#374151" },
};

export function randomKey(len = 7): string {
  const chars = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789";
  let out = "";
  const arr = new Uint8Array(len);
  crypto.getRandomValues(arr);
  for (let i = 0; i < len; i++) {
    out += chars[arr[i] % chars.length];
  }
  return out;
}

export function buildDestinationPreview(
  rawUrl: string,
  utm: {
    utm_source?: string;
    utm_medium?: string;
    utm_campaign?: string;
    utm_term?: string;
    utm_content?: string;
  },
): string {
  if (!rawUrl) return "";
  try {
    const u = new URL(rawUrl);
    for (const [k, v] of Object.entries(utm)) {
      if (v && v.trim()) u.searchParams.set(k, v.trim());
    }
    return u.toString();
  } catch {
    return rawUrl;
  }
}

export function hostOf(rawUrl: string): string {
  try {
    return new URL(rawUrl).hostname.replace(/^www\./, "");
  } catch {
    return rawUrl;
  }
}
