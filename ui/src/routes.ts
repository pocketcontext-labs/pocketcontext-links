export type AppRoute =
  | { kind: "links" }
  | { kind: "analytics"; linkId?: string }
  | { kind: "domains" }
  | { kind: "organize" }
  | { kind: "connect" };

export function parseRoute(hash: string): AppRoute {
  const clean = hash.replace(/^#/, "").split("?")[0] || "/";
  const parts = clean.split("/").filter(Boolean);
  if (parts[0] === "analytics") {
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
    case "analytics":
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
