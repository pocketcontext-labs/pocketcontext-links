import { StrictMode, useEffect, useState, type FormEvent } from "react";
import { createRoot } from "react-dom/client";

function getKey(): string {
  const meta = document.querySelector<HTMLMetaElement>('meta[name="links-key"]');
  if (meta?.content) return meta.content.trim();
  const seg = window.location.pathname.replace(/^\/+|\/+$/g, "").split("/")[0];
  return seg ? decodeURIComponent(seg) : "";
}

function PasswordGateApp() {
  const key = getKey();
  const [title, setTitle] = useState("Protected link");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!key) return;
    fetch(`/api/links/public/meta/${encodeURIComponent(key)}`)
      .then((r) => (r.ok ? r.json() : null))
      .then((data: { title?: string } | null) => {
        if (data?.title) setTitle(data.title);
      })
      .catch(() => {});
  }, [key]);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      const qr = new URLSearchParams(window.location.search).get("qr") === "1";
      const res = await fetch("/api/links/public/unlock", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ key, password, qr }),
      });
      if (!res.ok) {
        const body = (await res.json().catch(() => ({}))) as { message?: string };
        throw new Error(body.message || "Incorrect password.");
      }
      const data = (await res.json()) as { url?: string };
      if (data.url) {
        window.location.replace(data.url);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not unlock link.");
      setBusy(false);
    }
  };

  return (
    <main
      style={{
        minHeight: "100dvh",
        display: "grid",
        placeItems: "center",
        padding: "24px",
        background: "#f8f9fa",
        color: "#182026",
        fontFamily: 'Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
      }}
    >
      <section
        style={{
          width: "100%",
          maxWidth: 400,
          background: "#ffffff",
          border: "1px solid #e2e6ea",
          borderRadius: 14,
          padding: 28,
          boxShadow: "0 10px 30px rgba(0,0,0,0.06)",
        }}
      >
        <div
          style={{
            width: 36,
            height: 36,
            borderRadius: 10,
            background: "#e9f2ee",
            color: "#275d45",
            display: "grid",
            placeItems: "center",
            marginBottom: 14,
            fontSize: 18,
          }}
          aria-hidden="true"
        >
          🔒
        </div>
        <h1 style={{ margin: 0, fontSize: "1.15rem", fontWeight: 600 }}>
          {title}
        </h1>
        <p style={{ margin: "6px 0 18px", fontSize: "0.875rem", color: "#5c6b77" }}>
          This short link is password protected. Enter the password to continue.
        </p>
        <form onSubmit={(e) => void submit(e)} style={{ display: "grid", gap: 12 }}>
          <input
            required
            autoFocus
            type="password"
            placeholder="Enter password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            style={{
              width: "100%",
              boxSizing: "border-box",
              padding: "10px 12px",
              borderRadius: 8,
              border: "1px solid #cbd2d9",
              fontSize: "0.92rem",
            }}
          />
          {error && (
            <div
              role="alert"
              style={{
                fontSize: "0.82rem",
                color: "#b42318",
                background: "#fef3f2",
                padding: "8px 10px",
                borderRadius: 8,
              }}
            >
              {error}
            </div>
          )}
          <button
            type="submit"
            disabled={busy}
            style={{
              width: "100%",
              padding: "10px 14px",
              borderRadius: 8,
              border: 0,
              background: "#275d45",
              color: "#ffffff",
              fontWeight: 600,
              fontSize: "0.9rem",
              cursor: busy ? "wait" : "pointer",
            }}
          >
            {busy ? "Verifying…" : "Continue"}
          </button>
        </form>
      </section>
    </main>
  );
}

const el = document.getElementById("public-root");
if (el) {
  createRoot(el).render(
    <StrictMode>
      <PasswordGateApp />
    </StrictMode>,
  );
}
