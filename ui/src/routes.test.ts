import { describe, expect, it } from "vitest";
import { parseRoute, routeToHash } from "./routes";
import { buildDestinationPreview } from "./links/types";

describe("routes & links helpers", () => {
  it("parses and serializes studio routes", () => {
    expect(parseRoute("")).toEqual({ kind: "links" });
    expect(parseRoute("#/campaigns")).toEqual({ kind: "campaigns" });
    expect(parseRoute("#/analytics")).toEqual({ kind: "analytics", linkId: undefined });
    expect(parseRoute("#/analytics/lnk123")).toEqual({ kind: "analytics", linkId: "lnk123" });
    expect(parseRoute("#/analytics/campaign/cmp123")).toEqual({
      kind: "analytics",
      campaignId: "cmp123",
    });
    expect(parseRoute("#/domains")).toEqual({ kind: "domains" });
    expect(parseRoute("#/organize")).toEqual({ kind: "organize" });
    expect(parseRoute("#/connect")).toEqual({ kind: "connect" });
    expect(routeToHash({ kind: "campaigns" })).toBe("#/campaigns");
    expect(routeToHash({ kind: "analytics", linkId: "lnk123" })).toBe("#/analytics/lnk123");
    expect(routeToHash({ kind: "analytics", campaignId: "cmp123" })).toBe(
      "#/analytics/campaign/cmp123",
    );
  });

  it("merges UTM params onto destination URLs cleanly", () => {
    expect(
      buildDestinationPreview("https://example.com/pricing?plan=pro", {
        utm_source: "twitter",
        utm_campaign: "launch",
      }),
    ).toBe("https://example.com/pricing?plan=pro&utm_source=twitter&utm_campaign=launch");
  });
});
