export type AppRoute =
  | { kind: "links" }
  | { kind: "campaigns" }
  | { kind: "analytics"; linkId?: string; campaignId?: string }
  | { kind: "domains" }
  | { kind: "organize" }
  | { kind: "connect" };

export function parseRoute(hash: string): AppRoute {
  const clean = hash.replace(/^#/, "").split("?")[0] || "/";
  const parts = clean.split("/").filter(Boolean);
  if (parts[0] === "campaigns") return { kind: "campaigns" };
  if (parts[0] === "analytics") {
    if (parts[1] === "campaign" && parts[2]) {
      return {
        kind: "analytics",
        campaignId: decodeURIComponent(parts[2]),
      };
    }
    return {
      kind: "analytics",
      linkId: parts[1] ? decodeURIComponent(parts[1]) : undefined,
    };
  }
  if (parts[0] === "domains") return { kind: "domains" };
  if (parts[0] === "organize") return { kind: "organize" };
  if (parts[0] === "connect") return { kind: "connect" };
  return { kind: "links" };
}

export function routeToHash(route: AppRoute): string {
  switch (route.kind) {
    case "links":
      return "#/";
    case "campaigns":
      return "#/campaigns";
    case "analytics":
      if (route.campaignId) {
        return `#/analytics/campaign/${encodeURIComponent(route.campaignId)}`;
      }
      return route.linkId
        ? `#/analytics/${encodeURIComponent(route.linkId)}`
        : "#/analytics";
    case "domains":
      return "#/domains";
    case "organize":
      return "#/organize";
    case "connect":
      return "#/connect";
  }
}
