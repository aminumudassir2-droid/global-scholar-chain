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

  return (
    <main className="auth-shell">
      <section className="auth-card scholar-card">
        <Link className="auth-brand" href="/">GSC <span>GLOBAL SCHOLAR CHAIN</span></Link>
        <div className="auth-eyebrow">SIGNED IN SUCCESSFULLY</div>
        <h1>Welcome, {displayName}</h1>
        <p className="auth-description">
          Your GSC account is active. Your scholar profile and credential
          submission workspace are the next steps in development.
        </p>
        <div className="account-detail">
          <span>ACCOUNT EMAIL</span>
          <strong>{data.user.email}</strong>
        </div>
        <div className="account-detail">
          <span>ACCOUNT STATUS</span>
          <strong>Authenticated</strong>
        </div>
        <form action={signOut}>
          <button className="auth-submit" type="submit">Sign out</button>
        </form>
        <Link className="auth-back" href="/">Return to GSC homepage</Link>
      </section>
    </main>
  );
}
