import Link from "next/link";
import { redirect } from "next/navigation";
import { createClient } from "@/lib/supabase/server";
import { saveScholarProfile } from "./actions";

type ProfilePageProps = {
  searchParams: Promise<{ saved?: string; error?: string }>;
};

const errorMessages: Record<string, string> = {
  length: "Please shorten your headline or biography to fit the limits.",
  slug: "Use a public profile address with lowercase letters, numbers and hyphens only.",
  visibility: "Choose a valid profile visibility option.",
  expertise: "Each area of expertise must be 80 characters or fewer.",
  slug_taken: "That public profile address is already in use. Please choose another.",
  save: "We could not save your scholar profile. Please try again.",
  profile_sync: "Your scholar profile was saved, but the basic account profile could not be updated. Please contact support.",
};

export default async function ScholarProfilePage({ searchParams }: ProfilePageProps) {
  const supabase = await createClient();
  const { data: authData, error: authError } = await supabase.auth.getUser();

  if (authError || !authData.user) redirect("/auth");

  const [{ data: scholarProfile }, params] = await Promise.all([
    supabase
      .from("scholar_profiles")
      .select("public_slug, headline, biography, expertise_areas, visibility")
      .eq("user_id", authData.user.id)
      .maybeSingle(),
    searchParams,
  ]);

  const defaultName =
    typeof authData.user.user_metadata?.display_name === "string"
      ? authData.user.user_metadata.display_name
      : "Scholar";
  const defaultSlug = defaultName
    .toLowerCase()
    .normalize("NFKD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "") || "scholar";

  return (
    <main className="auth-shell profile-shell">
      <section className="auth-card profile-card">
        <Link className="auth-brand" href="/">GSC <span>GLOBAL SCHOLAR CHAIN</span></Link>
        <div className="auth-eyebrow">YOUR SCHOLAR IDENTITY</div>
        <h1>Scholar profile</h1>
        <p className="auth-description">
          Introduce your area of knowledge. You can keep this profile private
          while you prepare your credentials. GSC verifies evidence, not religious belief.
        </p>

        {params.saved === "1" && (
          <p className="auth-message" role="status">Your scholar profile has been saved.</p>
        )}
        {params.error && (
          <p className="auth-message error" role="alert">
            {errorMessages[params.error] ?? "Something went wrong. Please try again."}
          </p>
        )}

        <form action={saveScholarProfile} className="auth-form profile-form">
          <label>
            Public profile address
            <div className="slug-input-wrap">
              <span>gsc /</span>
              <input
                name="public_slug"
                type="text"
                required
                minLength={3}
                maxLength={80}
                pattern="[a-z0-9]+(-[a-z0-9]+)*"
                defaultValue={scholarProfile?.public_slug ?? defaultSlug}
                autoComplete="off"
              />
            </div>
            <small className="field-hint">Use lowercase letters, numbers and hyphens. This address must be unique.</small>
          </label>

          <label>
            Professional headline
            <input
              name="headline"
              type="text"
              maxLength={180}
              defaultValue={scholarProfile?.headline ?? ""}
              placeholder="e.g. Islamic Studies Educator and Researcher"
            />
          </label>

          <label>
            Biography
            <textarea
              name="biography"
              rows={5}
              maxLength={3000}
              defaultValue={scholarProfile?.biography ?? ""}
              placeholder="Share your educational background, teaching experience and areas of work."
            />
          </label>

          <label>
            Areas of expertise
            <textarea
              name="expertise_areas"
              rows={3}
              placeholder="Enter up to 12 areas, separated by commas or new lines"
              defaultValue={(scholarProfile?.expertise_areas ?? []).join(", ")}
            />
            <small className="field-hint">Examples: History, Arabic, Theology, Education, Philosophy.</small>
          </label>

          <label>
            Profile visibility
            <select name="visibility" defaultValue={scholarProfile?.visibility ?? "private"}>
              <option value="private">Private — only you can view it</option>
              <option value="public">Public — visible in the GSC directory when that feature launches</option>
            </select>
          </label>

          <button className="auth-submit" type="submit">Save scholar profile</button>
        </form>

        <div className="profile-notice">
          <strong>Important</strong>
          <p>Do not upload certificates, identity documents or bank details here. Credential submission will use a separate secure workflow. A public profile does not mean your qualifications have been verified.</p>
        </div>
        <div className="profile-links">
          <Link className="auth-back" href="/scholar">← Back to scholar workspace</Link>
          <Link className="auth-back" href="/">GSC homepage</Link>
        </div>
      </section>
    </main>
  );
}
