import PocketBase, {
  BaseAuthStore,
  LocalAuthStore,
  type RecordAuthResponse,
  type SendOptions,
} from "pocketbase";
import type {
  AnalyticsData,
  Campaign,
  ClickRecord,
  CustomDomainView,
  DomainSettings,
  LinkPlacement,
  LinkTag,
  ShortLink,
  UTMTemplate,
  WorkspaceInfo,
} from "./links/types";

export const sessionKey = "pocketcontext.links.reader.auth";
export const ACCOUNT_EMAIL = "account@local.invalid";

function browserAuthStore(): BaseAuthStore {
  try {
    const probe = `${sessionKey}.probe.${Math.random()}`;
    window.localStorage.setItem(probe, "1");
    window.localStorage.removeItem(probe);
    return new LocalAuthStore(sessionKey);
  } catch {
    return new BaseAuthStore();
  }
}

const authStore = browserAuthStore();
if (typeof window !== "undefined" && authStore instanceof LocalAuthStore) {
  window.addEventListener("storage", (event) => {
    if (event.storageArea !== window.localStorage) return;
    if (event.key === null || event.key === sessionKey) cancelLogin();
    if (event.key === null) authStore.clear();
  });
}
if (authStore.record?.collectionName !== "users" || !authStore.isValid) {
  authStore.clear();
}

export let sessionGeneration = 0;
function identityKey() {
  return authStore.token
    ? `${authStore.record?.collectionName}:${authStore.record?.id}`
    : "";
}
let activeIdentity = identityKey();
authStore.onChange(() => {
  const next = identityKey();
  if (next === activeIdentity) {
    if (next) {
      refreshedAt = Date.now();
      refreshedToken = authStore.token;
    }
    return;
  }
  activeIdentity = next;
  sessionGeneration++;
});

export const pb = new PocketBase(
  typeof window === "undefined" ? "http://localhost" : window.location.origin,
  authStore,
);
pb.autoCancellation(false);

const send = pb.send.bind(pb);
pb.send = async <T = unknown>(
  path: string,
  options: SendOptions = {},
): Promise<T> => {
  const generation = sessionGeneration;
  const token = authStore.token;
  const identity = identityKey();
  try {
    const result = await send<T>(path, options);
    if (generation !== sessionGeneration || identity !== identityKey()) {
      throw new Error("Session changed");
    }
    return result;
  } catch (error) {
    const status = (error as { status?: number }).status;
    if (
      generation === sessionGeneration &&
      token &&
      token === authStore.token &&
      (status === 401 || status === 403)
    ) {
      authStore.clear();
    }
    throw error;
  }
};

let pendingSignIn: { cancel: (message?: string) => void } | null = null;
async function signIn(
  exchange: (client: PocketBase) => Promise<RecordAuthResponse>,
): Promise<void> {
  pendingSignIn?.cancel();
  const generation = sessionGeneration;
  const token = authStore.token;
  const client = new PocketBase(pb.baseURL, new BaseAuthStore());
  client.autoCancellation(false);
  let ended = false;
  let rejectAttempt: (error: Error) => void = () => {};
  const attempt = {
    cancel(message = "Sign-in cancelled. You can try again.") {
      if (ended) return;
      ended = true;
      client.cancelAllRequests();
      rejectAttempt(Object.assign(new Error(message), { isAbort: true }));
    },
  };
  pendingSignIn = attempt;
  try {
    const result = await new Promise<RecordAuthResponse>((resolve, reject) => {
      rejectAttempt = reject;
      exchange(client).then(resolve, reject);
    });
    if (
      ended ||
      pendingSignIn !== attempt ||
      generation !== sessionGeneration ||
      token !== authStore.token
    ) {
      throw new Error("Session changed");
    }
    if (
      typeof result?.token !== "string" ||
      !result.token ||
      result.record?.collectionName !== "users"
    ) {
      throw new Error("Invalid account identity");
    }
    refreshedAt = Date.now();
    refreshedToken = result.token;
    authStore.save(result.token, result.record);
  } finally {
    ended = true;
    if (pendingSignIn === attempt) pendingSignIn = null;
  }
}

export function cancelLogin(): void {
  pendingSignIn?.cancel();
}

export type AuthMode = "email" | "email-code" | "password";

export async function loginMode(): Promise<{
  mode: AuthMode;
  identitySignIn: boolean;
}> {
  const client = new PocketBase(pb.baseURL, new BaseAuthStore());
  const result = await client.send<{
    mode: string;
    codeOnly?: boolean;
    identitySignIn?: boolean;
  }>("/api/bundle/auth-mode", { method: "GET" });
  if (result.mode !== "email" && result.mode !== "password") {
    throw new Error("Unable to load sign-in options.");
  }
  const mode: AuthMode =
    result.mode === "email" && result.codeOnly ? "email-code" : result.mode;
  return {
    mode,
    identitySignIn: result.mode === "email" && result.identitySignIn === true,
  };
}

export async function loginPassword(password: string): Promise<void> {
  await signIn((client) =>
    client.collection("users").authWithPassword(ACCOUNT_EMAIL, password),
  );
}

export function normalizeCode(input: string): string {
  let code = input.trim();
  const hash = code.indexOf("#");
  if (hash >= 0) code = code.slice(hash + 1);
  if (!/^[A-Za-z0-9_-]{8,256}$/.test(code)) {
    throw new Error("Enter the sign-in code exactly as it was given to you");
  }
  return code;
}

export async function loginCode(input: string): Promise<void> {
  const code = normalizeCode(input);
  await signIn((client) =>
    client.send<RecordAuthResponse>("/api/bundle/redeem", {
      method: "POST",
      body: { code },
    }),
  );
}

export async function requestEmailLogin(email: string): Promise<string> {
  const client = new PocketBase(pb.baseURL, new BaseAuthStore());
  const result = await client.collection("users").requestOTP(email.trim());
  return result.otpId;
}

export async function loginEmail(otpId: string, password: string): Promise<void> {
  await signIn((client) =>
    client.collection("users").authWithOTP(otpId, password),
  );
}

export async function loginEmailCode(otpId: string, code: string): Promise<void> {
  await signIn((client) =>
    client.send<RecordAuthResponse>("/api/collections/users/auth-with-otp-code", {
      method: "POST",
      body: { otpId, code },
    }),
  );
}

export async function loginWithDrop(code: string, state: string): Promise<void> {
  await signIn((client) =>
    client.send<RecordAuthResponse>("/api/drop/sign-in", {
      method: "POST",
      body: { code, state },
    }),
  );
}

let refreshedAt = 0;
let refreshedToken = "";
export async function refreshSession(): Promise<void> {
  const initiatingToken = pb.authStore.token;
  if (!initiatingToken) throw new Error("Please sign in to continue");
  const generation = sessionGeneration;
  if (initiatingToken === refreshedToken && Date.now() - refreshedAt < 300000) {
    return;
  }
  const result = await pb.send<RecordAuthResponse>(
    "/api/collections/users/auth-refresh",
    { method: "POST", headers: { Authorization: initiatingToken } },
  );
  if (
    pb.authStore.token !== initiatingToken ||
    generation !== sessionGeneration
  ) {
    return;
  }
  if (result.record.collectionName !== "users") {
    throw new Error("Invalid account identity");
  }
  refreshedAt = Date.now();
  refreshedToken = result.token;
  pb.authStore.save(result.token, result.record);
}

export function logout(): void {
  cancelLogin();
  pb.authStore.clear();
}

// --- Dub-style Links domain API ---

export async function readOp<T = Record<string, unknown>>(
  op: string,
  input: Record<string, unknown> = {},
): Promise<T> {
  return pb.send<T>("/api/links/read", {
    method: "POST",
    body: { op, input },
  });
}

export async function writeOp<T = Record<string, unknown>>(
  op: string,
  input: Record<string, unknown> = {},
): Promise<T> {
  return pb.send<T>("/api/links/write", {
    method: "POST",
    body: { op, input },
  });
}

export async function readWorkspaceInfo(): Promise<WorkspaceInfo> {
  return readOp<WorkspaceInfo>("workspace.info");
}

export async function readLinks(params: {
  search?: string;
  tag_id?: string;
  campaign_id?: string;
  channel?: string;
  archived?: boolean;
  sort?: "created" | "clicks" | "last_clicked";
  limit?: number;
} = {}): Promise<{
  links: ShortLink[];
  primary_domain?: string;
  custom_domain?: string;
  canonical_base_url: string;
}> {
  return readOp("link.list", params);
}

export async function readAnalytics(params: {
  link_id?: string;
  campaign_id?: string;
  tag_id?: string;
  period: "24h" | "7d" | "30d" | "90d" | "all";
  include_bots?: boolean;
}): Promise<AnalyticsData> {
  return readOp("analytics.get", params);
}

export async function readClicks(params: {
  link_id?: string;
  campaign_id?: string;
  tag_id?: string;
  limit?: number;
} = {}): Promise<{ clicks: ClickRecord[] }> {
  return readOp("clicks.list", {
    link_id: params.link_id || "",
    campaign_id: params.campaign_id || "",
    tag_id: params.tag_id || "",
    limit: params.limit ?? 40,
  });
}

export async function readTags(): Promise<{ tags: LinkTag[] }> {
  return readOp("tag.list");
}

export async function readCampaigns(): Promise<{ campaigns: Campaign[] }> {
  return readOp("campaign.list");
}

export async function readPlacements(params: {
  link_id?: string;
  campaign_id?: string;
  channel?: string;
  limit?: number;
} = {}): Promise<{ placements: LinkPlacement[] }> {
  return readOp("placement.list", params);
}

export async function readUTMs(): Promise<{ templates: UTMTemplate[] }> {
  return readOp("utm.list");
}

export async function readSettings(): Promise<{
  mcp_redirect_exceptions: string[];
  domain_settings: DomainSettings;
  primary_domain?: string;
  custom_domain?: string;
  canonical_base_url: string;
  platform_base_url?: string;
}> {
  return readOp("settings.get");
}

export async function updateDomainSettings(
  settings: DomainSettings,
): Promise<{ domain_settings: DomainSettings }> {
  return writeOp("settings.domain.set", {
    root_redirect_url: settings.root_redirect_url,
    not_found_url: settings.not_found_url,
    expired_url: settings.expired_url,
  });
}

export async function readCustomDomain(): Promise<CustomDomainView> {
  return readOp("custom_domain.get");
}

export async function updateMCPRedirectExceptions(
  exceptions: string[],
): Promise<{ mcp_redirect_exceptions: string[] }> {
  return writeOp("settings.mcp_redirects.set", { exceptions });
}

export async function uploadAsset(
  linkId: string,
  kind: string,
  file: File,
): Promise<{
  id: string;
  url: string;
  public_url: string;
  mime_type: string;
  size_bytes: number;
}> {
  const formData = new FormData();
  formData.append("link_id", linkId);
  formData.append("kind", kind);
  formData.append("file", file);
  return pb.send("/api/links/asset", {
    method: "POST",
    body: formData,
  });
}

export async function downloadAuthenticated(
  path: string,
  filename: string,
): Promise<void> {
  const res = await fetch(path, {
    headers: { Authorization: pb.authStore.token },
  });
  if (!res.ok) {
    throw new Error(`Download failed (${res.status})`);
  }
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

export interface WorkspaceCopy {
  id: string;
  created_at: string;
  size_bytes: number;
  note?: string;
}

export type Connection = { kind: "mcp"; url: string } | { kind: "local" };
export type ConnectionState =
  | Connection
  | { kind: "checking" }
  | { kind: "unknown" };

export interface ConnectedApp {
  id: string;
  name: string;
  created: number;
}

async function oauthConnectionsRequest<T>(body?: { id: string }): Promise<T> {
  const response = await fetch("/oauth/connections", {
    method: body ? "POST" : "GET",
    credentials: "same-origin",
    redirect: "error",
    headers: {
      Authorization: `Bearer ${pb.authStore.token}`,
      Accept: "application/json",
      "Content-Type": "application/json",
    },
    body: body ? JSON.stringify(body) : undefined,
  });
  if (!response.ok) {
    throw new Error("Connected apps are unavailable.");
  }
  return (await response.json()) as T;
}

export async function connection(): Promise<Connection> {
  const response = await fetch("/.well-known/oauth-protected-resource", {
    cache: "no-store",
    credentials: "same-origin",
  });
  if (response.status === 404) return { kind: "local" };
  if (!response.ok) throw new Error("Connection details unavailable.");
  const { resource } = (await response.json()) as { resource?: unknown };
  if (typeof resource !== "string") {
    throw new Error("Connection details unavailable.");
  }
  const url = new URL(resource);
  if (url.protocol !== "https:" || url.pathname !== "/mcp") {
    throw new Error("Connection details unavailable.");
  }
  return { kind: "mcp", url: resource };
}

export async function connectedApps(): Promise<ConnectedApp[]> {
  const { connections } = await oauthConnectionsRequest<{
    connections: ConnectedApp[];
  }>();
  return Array.isArray(connections) ? connections : [];
}

export async function revokeConnectedApp(id: string): Promise<void> {
  await oauthConnectionsRequest({ id });
}

export async function listWorkspaceCopies(): Promise<{ copies: WorkspaceCopy[] } | null> {
  try {
    return await pb.send("/api/workspace/copies", { method: "GET" });
  } catch {
    return null;
  }
}

export async function createWorkspaceCopy(note?: string): Promise<unknown> {
  return pb.send("/api/workspace/copies", {
    method: "POST",
    body: note ? { note } : {},
  });
}

export async function restoreWorkspaceCopy(id: string): Promise<unknown> {
  return pb.send("/api/workspace/copies/restore", {
    method: "POST",
    body: { id },
  });
}

export const api = {
  cancelLogin,
  loginMode,
  loginPassword,
  loginCode,
  requestEmailLogin,
  loginEmail,
  loginEmailCode,
  loginWithDrop,
  refreshSession,
  logout,
  readOp,
  writeOp,
  readWorkspaceInfo,
  readLinks,
  readAnalytics,
  readClicks,
  readTags,
  readCampaigns,
  readPlacements,
  readUTMs,
  readSettings,
  readCustomDomain,
  updateDomainSettings,
  updateMCPRedirectExceptions,
  uploadAsset,
  downloadAuthenticated,
  connection,
  connectedApps,
  revokeConnectedApp,
  listWorkspaceCopies,
  createWorkspaceCopy,
  restoreWorkspaceCopy,
};
