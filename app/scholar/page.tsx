import Link from "next/link";
import { redirect } from "next/navigation";
import { createClient } from "@/lib/supabase/server";
import { signOut } from "./actions";

export default async function ScholarPage() {
  const supabase = await createClient();
  const { data, error } = await supabase.auth.getUser();

  if (error || !data.user) redirect("/auth");

  const displayName =
    typeof data.user.user_metadata?.display_name === "string"
      ? data.user.user_metadata.display_name
      : "Scholar";

  const { data: profile } = await supabase
    .from("scholar_profiles")
    .select("id")
    .eq("user_id", data.user.id)
    .maybeSingle();

  const founderEmail = process.env.GSC_FOUNDER_EMAIL?.trim().toLowerCase();
  const isFounder = Boolean(
    founderEmail && data.user.email?.trim().toLowerCase() === founderEmail,
  );

  return (
    <main className="auth-shell">
      <section className="auth-card scholar-card">
        <Link className="auth-brand" href="/">GSC <span>GLOBAL SCHOLAR CHAIN</span></Link>
        <div className="auth-eyebrow">SCHOLAR WORKSPACE</div>
        <h1>Welcome, {displayName}</h1>
        <p className="auth-description">
          Your GSC account is active. Start by creating your scholar profile.
          Credential submission and institutional review will be separate steps.
        </p>
        <div className="account-detail">
          <span>ACCOUNT EMAIL</span>
          <strong>{data.user.email}</strong>
        </div>
        <div className="account-detail">
          <span>SCHOLAR PROFILE</span>
          <strong>{profile ? "Profile created" : "Not created yet"}</strong>
        </div>
        {isFounder && (
          <Link className="auth-submit scholar-action-link founder-entry-link" href="/founder">
            Open Founder Dashboard <span aria-hidden="true">→</span>
          </Link>
        )}
        <Link className="auth-submit scholar-action-link" href="/scholar/profile">
          {profile ? "Edit scholar profile" : "Create scholar profile"} <span aria-hidden="true">→</span>
        </Link>
        {profile && (
          <Link className="auth-submit scholar-action-link" href="/scholar/credentials">
            Submit a qualification <span aria-hidden="true">→</span>
          </Link>
        )}
        <form action={signOut}>
          <button className="auth-submit auth-secondary-submit" type="submit">Sign out</button>
        </form>
        <Link className="auth-back" href="/">Return to GSC homepage</Link>
      </section>
    </main>
  );
}
