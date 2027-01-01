import { act, render, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";
import { api, pb } from "./api";
import { rememberDropReturn } from "./oauthReturn";

function makeValidJwt(): string {
  const header = btoa(JSON.stringify({ alg: "HS256", typ: "JWT" }));
  const payload = btoa(
    JSON.stringify({ exp: Math.floor(Date.now() / 1000) + 3600 }),
  );
  return `${header}.${payload}.sig`;
}

describe("App Drop SSO callback fragment cleanup", () => {
  beforeEach(() => {
    window.localStorage.clear();
    window.sessionStorage.clear();
    pb.authStore.save(makeValidJwt(), {
      id: "owner1",
      collectionId: "users",
      collectionName: "users",
      email: "owner@example.com",
    });

    vi.spyOn(api, "refreshSession").mockResolvedValue(undefined);
    vi.spyOn(api, "connection").mockResolvedValue({
      kind: "local",
    });
    vi.spyOn(api, "readWorkspaceInfo").mockResolvedValue({
      primary_domain: "links.example.test",
      custom_domain: "",
      canonical_base_url: "https://links.example.test",
      links_count: 0,
      total_clicks: 0,
      domain_settings: {
        root_redirect_url: "",
        not_found_url: "",
        expired_url: "",
      },
    });
    vi.spyOn(api, "readLinks").mockResolvedValue({
      links: [],
      canonical_base_url: "https://links.example.test",
    });
    vi.spyOn(api, "readTags").mockResolvedValue({ tags: [] });
    vi.spyOn(api, "readCampaigns").mockResolvedValue({ campaigns: [] });
    vi.spyOn(api, "readUTMs").mockResolvedValue({ templates: [] });
    vi.spyOn(api, "readAnalytics").mockResolvedValue({
      period: "7d",
      clicks: 0,
      qr_scans: 0,
      bot_clicks: 0,
      timeseries: [],
      top_links: [],
      campaigns: [],
      countries: [],
      devices: [],
      os: [],
      browsers: [],
      referers: [],
      utm_sources: [],
      utm_mediums: [],
      utm_campaigns: [],
    });
    vi.spyOn(api, "readClicks").mockResolvedValue({ clicks: [] });
    vi.spyOn(api, "connectedApps").mockResolvedValue([]);
    vi.spyOn(api, "readSettings").mockResolvedValue({
      mcp_redirect_exceptions: [],
      domain_settings: {
        root_redirect_url: "",
        not_found_url: "",
        expired_url: "",
      },
      canonical_base_url: "https://links.example.test",
    });
    vi.spyOn(api, "readCustomDomain").mockResolvedValue({ hostname: "" });
  });

  afterEach(() => {
    pb.authStore.clear();
    window.history.replaceState(null, "", "/");
    vi.restoreAllMocks();
  });

  it("strips #code=...&state=... on initial mount when already signed in, falling back to #/", async () => {
    window.history.replaceState(null, "", "/#code=abc123&state=xyz789");
    const replaceSpy = vi.spyOn(window.history, "replaceState");

    render(<App />);

    await waitFor(() => {
      expect(window.location.hash).toBe("#/");
    });
    expect(replaceSpy).toHaveBeenCalledWith(null, "", "/#/");
  });

  it("restores saved Drop return hash on initial mount when already signed in", async () => {
    rememberDropReturn("#/domains");
    window.history.replaceState(null, "", "/#code=abc123&state=xyz789");
    const replaceSpy = vi.spyOn(window.history, "replaceState");

    render(<App />);

    await waitFor(() => {
      expect(window.location.hash).toBe("#/domains");
    });
    expect(replaceSpy).toHaveBeenCalledWith(null, "", "/#/domains");
  });

  it("strips #code=...&state=... on hashchange when already signed in", async () => {
    window.history.replaceState(null, "", "/#/analytics");
    render(<App />);

    await waitFor(() => {
      expect(window.location.hash).toBe("#/analytics");
    });

    rememberDropReturn("#/connect");
    const replaceSpy = vi.spyOn(window.history, "replaceState");

    act(() => {
      window.history.replaceState(null, "", "/#code=newcode&state=newstate");
      window.dispatchEvent(new HashChangeEvent("hashchange"));
    });

    await waitFor(() => {
      expect(window.location.hash).toBe("#/connect");
    });
    expect(replaceSpy).toHaveBeenCalledWith(null, "", "/#/connect");

    replaceSpy.mockClear();

    act(() => {
      window.history.replaceState(null, "", "/#code=second&state=state2");
      window.dispatchEvent(new HashChangeEvent("hashchange"));
    });

    await waitFor(() => {
      expect(window.location.hash).toBe("#/");
    });
    expect(replaceSpy).toHaveBeenCalledWith(null, "", "/#/");
  });
});
