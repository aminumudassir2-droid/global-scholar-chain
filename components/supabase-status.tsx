"use client";

import { useEffect, useState } from "react";

type ConnectionState = "checking" | "connected" | "unavailable";

export default function SupabaseStatus() {
  const [state, setState] = useState<ConnectionState>("checking");

  useEffect(() => {
    let active = true;

    fetch("/api/health/supabase", { cache: "no-store" })
      .then((response) => {
        if (!response.ok) throw new Error("Supabase connection check failed");
        return response.json() as Promise<{ status: string }>;
      })
      .then((result) => {
        if (active) {
          setState(result.status === "connected" ? "connected" : "unavailable");
        }
      })
      .catch(() => {
        if (active) setState("unavailable");
      });

    return () => {
      active = false;
    };
  }, []);

  const connected = state === "connected";
  const label =
    state === "checking"
      ? "Checking platform services…"
      : connected
        ? "Core database service reachable"
        : "Database connection needs attention";

  return (
    <div
      role="status"
      aria-live="polite"
      style={{
        display: "flex",
        alignItems: "center",
        gap: "0.65rem",
        width: "fit-content",
        maxWidth: "100%",
        margin: "1.5rem auto 0",
        padding: "0.7rem 1rem",
        border: "1px solid var(--line, #d9dedb)",
        borderRadius: "999px",
        color: "var(--ink, #17231f)",
        background: "rgba(255,255,255,0.72)",
        fontSize: "0.82rem",
      }}
    >
      <span
        aria-hidden="true"
        style={{
          width: "0.55rem",
          height: "0.55rem",
          flex: "0 0 auto",
          borderRadius: "50%",
          background:
            state === "checking" ? "#b58a38" : connected ? "#27865b" : "#b34b42",
        }}
      />
      {label}
    </div>
  );
}
