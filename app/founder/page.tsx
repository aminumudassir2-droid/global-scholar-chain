import Link from "next/link";
import { notFound, redirect } from "next/navigation";
import { createClient } from "@/lib/supabase/server";

export default async function FounderDashboardPage() {
  const supabase = await createClient();
  const { data, error } = await supabase.auth.getUser();

  if (error || !data.user) redirect("/auth");

  const founderEmail = process.env.GSC_FOUNDER_EMAIL?.trim().toLowerCase();
  const accountEmail = data.user.email?.trim().toLowerCase();

  // Fail closed: only the explicitly configured founder account can access this page.
  if (!founderEmail || !accountEmail || accountEmail !== founderEmail) notFound();

  const displayName =
    typeof data.user.user_metadata?.display_name === "string"
      ? data.user.user_metadata.display_name
      : "GSC Founder";

  return (
    <main className="founder-shell">
      <div className="founder-container">
        <header className="founder-header">
          <Link className="auth-brand" href="/">GSC <span>GLOBAL SCHOLAR CHAIN</span></Link>
          <span className="founder-role">FOUNDER WORKSPACE</span>
        </header>

        <section className="founder-welcome">
          <div className="auth-eyebrow">GLOBAL SCHOLAR CHAIN · BUILDER CONSOLE</div>
          <h1>Welcome, {displayName}</h1>
          <p>
            This is your private workspace for building and governing the GSC platform.
            You are here as the founder and blockchain builder—not as a scholar submitting credentials.
          </p>
          <div className="founder-account">
            <span>AUTHENTICATED FOUNDER ACCOUNT</span>
            <strong>{data.user.email}</strong>
          </div>
        </section>

        <section className="founder-status-grid" aria-label="GSC project status">
          <article className="founder-status-card">
            <span className="founder-card-label">PLATFORM</span>
            <strong>Foundation prototype</strong>
            <p>Website, authentication, scholar profile and credential submission foundations are in place.</p>
          </article>
          <article className="founder-status-card">
            <span className="founder-card-label">BLOCKCHAIN</span>
            <strong>Prototype stage</strong>
            <p>Credential state logic and a Cosmos SDK keeper foundation exist. No live chain or validator network is running.</p>
          </article>
          <article className="founder-status-card">
            <span className="founder-card-label">RELEASE</span>
            <strong>Private preview</strong>
            <p>Work remains on the feature branch and draft pull request. Production has not been changed.</p>
          </article>
        </section>

        <section className="founder-section">
          <div className="founder-section-heading">
            <div>
              <div className="auth-eyebrow">BUILD THE NETWORK</div>
              <h2>Founder control room</h2>
            </div>
            <span className="founder-section-note">Planned workspace modules</span>
          </div>
          <div className="founder-module-grid">
            <article className="founder-module-card">
              <span>01</span><h3>Blockchain network</h3>
              <p>Chain configuration, node health, consensus and network upgrades.</p>
              <small>Next: local single-node app wiring</small>
            </article>
            <article className="founder-module-card">
              <span>02</span><h3>Validators</h3>
              <p>Approved operators, validator identities, signing-key policy and governance.</p>
              <small>Not active yet</small>
            </article>
            <article className="founder-module-card">
              <span>03</span><h3>Credential ledger</h3>
              <p>Attestation, revocation and supersession events with public proof references.</p>
              <small>Keeper prototype in progress</small>
            </article>
            <article className="founder-module-card">
              <span>04</span><h3>Security and privacy</h3>
              <p>Access control, key custody, private evidence storage and independent review.</p>
              <small>Design and safeguards required</small>
            </article>
            <article className="founder-module-card">
              <span>05</span><h3>Institutions</h3>
              <p>Institution onboarding, issuer verification and authorized signer management.</p>
              <small>Workflow not launched</small>
            </article>
            <article className="founder-module-card">
              <span>06</span><h3>Network explorer</h3>
              <p>Committed blocks, transactions and credential proof lookups.</p>
              <small>Requires a running chain</small>
            </article>
          </div>
        </section>

        <section className="founder-next-step">
          <div>
            <div className="auth-eyebrow">RECOMMENDED NEXT MILESTONE</div>
            <h2>Connect the credential keeper to a real Cosmos SDK application.</h2>
            <p>Next we should generate and validate the protobuf Go code, wire the keeper into the module and message server, then test it in a local chain. This still will not make it a public blockchain.</p>
          </div>
          <Link className="founder-primary-link" href="/scholar">Open scholar workspace <span aria-hidden="true">→</span></Link>
        </section>

        <footer className="founder-footer">
          <Link href="/scholar">Scholar workspace</Link>
          <a href="https://github.com/aminumudassir2-droid/global-scholar-chain" target="_blank" rel="noreferrer">GSC source repository</a>
          <Link href="/">GSC homepage</Link>
        </footer>
      </div>
    </main>
  );
}
