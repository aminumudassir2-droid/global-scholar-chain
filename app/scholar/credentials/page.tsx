import Link from "next/link";
import { redirect } from "next/navigation";
import { createClient } from "@/lib/supabase/server";
import CredentialSubmissionForm from "@/components/credential-submission-form";

type Props = { searchParams: Promise<{ submitted?: string; error?: string }> };

const messages: Record<string, string> = {
  invalid: "Please check the qualification details and selected document.",
  upload: "The document could not be uploaded. Please try again.",
  save: "The submission could not be saved. Please try again.",
};

export default async function CredentialsPage({ searchParams }: Props) {
  const supabase = await createClient();
  const { data: auth, error: authError } = await supabase.auth.getUser();
  if (authError || !auth.user) redirect("/auth");

  const [{ data: scholar }, params] = await Promise.all([
    supabase.from("scholar_profiles").select("id").eq("user_id", auth.user.id).maybeSingle(),
    searchParams,
  ]);
  if (!scholar) redirect("/scholar/profile?error=profile_required");

  const { data: credentials } = await supabase
    .from("credentials")
    .select("id, qualification_title, field_of_study, issuer_name_as_submitted, award_date, verification_status, submitted_at")
    .eq("scholar_id", scholar.id)
    .order("submitted_at", { ascending: false });

  return (
    <main className="auth-shell profile-shell">
      <section className="auth-card profile-card credential-card">
        <Link className="auth-brand" href="/">GSC <span>GLOBAL SCHOLAR CHAIN</span></Link>
        <div className="auth-eyebrow">CREDENTIAL WORKSPACE</div>
        <h1>Submit a qualification</h1>
        <p className="auth-description">
          Provide the qualification details and upload a supporting certificate.
          Your document is stored privately and can only be accessed by you through this account.
        </p>
        {params.submitted === "1" && <p className="auth-message" role="status">Your credential was submitted and is awaiting review.</p>}
        {params.error && <p className="auth-message error" role="alert">{messages[params.error] ?? "We could not complete that request."}</p>}
        <CredentialSubmissionForm userId={auth.user.id} />
        <div className="profile-notice">
          <strong>Privacy and verification</strong>
          <p>Accepted formats: PDF, JPG or PNG. Maximum file size: 10 MB. Never upload bank details. Submitting a document does not mean the qualification is verified. GSC checks evidence and issuing institutions, not religious belief.</p>
        </div>
        <div className="credential-history">
          <h2>Your submissions</h2>
          {!credentials?.length ? <p className="field-hint">You have not submitted any qualifications yet.</p> : credentials.map((item) => (
            <article className="credential-item" key={item.id}>
              <strong>{item.qualification_title}</strong>
              <span>{item.issuer_name_as_submitted}{item.field_of_study ? ` · ${item.field_of_study}` : ""}</span>
              <small>Status: {item.verification_status.replaceAll("_", " ")}</small>
              <small>Submitted: {new Date(item.submitted_at).toLocaleDateString("en-GB")}</small>
            </article>
          ))}
        </div>
        <div className="profile-links">
          <Link className="auth-back" href="/scholar">← Back to scholar workspace</Link>
          <Link className="auth-back" href="/">GSC homepage</Link>
        </div>
      </section>
    </main>
  );
}
