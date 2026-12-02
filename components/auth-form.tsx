"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { createClient } from "@/lib/supabase/client";

type Mode = "signup" | "login";

export default function AuthForm() {
  const [mode, setMode] = useState<Mode>("signup");
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [isError, setIsError] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setMessage("");
    setIsError(false);

    if (mode === "signup" && displayName.trim().length < 2) {
      setIsError(true);
      setMessage("Please enter your full name (at least 2 characters).");
      return;
    }
    if (password.length < 8 || !/\d/.test(password)) {
      setIsError(true);
      setMessage("Use at least 8 characters and include at least one number.");
      return;
    }

    setBusy(true);
    try {
      const supabase = createClient();

      if (mode === "signup") {
        const { data, error } = await supabase.auth.signUp({
          email: email.trim(),
          password,
          options: {
            data: { display_name: displayName.trim() },
            emailRedirectTo: `${window.location.origin}/auth/callback`,
          },
        });
        if (error) throw error;

        if (data.session) {
          window.location.assign("/scholar");
          return;
        }
        setMessage("Account created. Check your email and confirm your address before signing in.");
      } else {
        const { error } = await supabase.auth.signInWithPassword({
          email: email.trim(),
          password,
        });
        if (error) throw error;
        window.location.assign("/scholar");
        return;
      }
    } catch (error) {
      setIsError(true);
      setMessage(error instanceof Error ? error.message : "We could not complete your request. Please try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="auth-card">
      <Link className="auth-brand" href="/">GSC <span>GLOBAL SCHOLAR CHAIN</span></Link>
      <div className="auth-eyebrow">A GLOBAL HOME FOR VERIFIED KNOWLEDGE</div>
      <h1>{mode === "signup" ? "Create your account" : "Welcome back"}</h1>
      <p className="auth-description">
        {mode === "signup"
          ? "Join the GSC community. Scholar verification is a separate evidence-based process."
          : "Sign in to continue to your GSC scholar workspace."}
      </p>

      <div className="auth-tabs" role="tablist" aria-label="Account access">
        <button type="button" role="tab" aria-selected={mode === "signup"} className={mode === "signup" ? "active" : ""} onClick={() => { setMode("signup"); setMessage(""); }}>Create account</button>
        <button type="button" role="tab" aria-selected={mode === "login"} className={mode === "login" ? "active" : ""} onClick={() => { setMode("login"); setMessage(""); }}>Sign in</button>
      </div>

      <form className="auth-form" onSubmit={handleSubmit}>
        {mode === "signup" && (
          <label>
            Full name
            <input autoComplete="name" value={displayName} onChange={(event) => setDisplayName(event.target.value)} placeholder="Your full name" required minLength={2} />
          </label>
        )}
        <label>
          Email address
          <input type="email" autoComplete="email" value={email} onChange={(event) => setEmail(event.target.value)} placeholder="you@example.com" required />
        </label>
        <label>
          Password
          <input type="password" autoComplete={mode === "signup" ? "new-password" : "current-password"} value={password} onChange={(event) => setPassword(event.target.value)} placeholder="At least 8 characters" required minLength={8} />
        </label>
        {mode === "signup" && <p className="auth-hint">Use 8 or more characters and include a number.</p>}
        {message && <p className={isError ? "auth-message error" : "auth-message"} role="status">{message}</p>}
        <button className="auth-submit" type="submit" disabled={busy}>
          {busy ? "Please wait…" : mode === "signup" ? "Create GSC account" : "Sign in securely"}
        </button>
      </form>

      <p className="auth-legal">
        By continuing, you agree to use GSC respectfully. Creating an account does not mean a scholar or credential has been verified.
      </p>
      <Link className="auth-back" href="/">← Back to homepage</Link>
    </section>
  );
}
