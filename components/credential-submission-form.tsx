"use client";

import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import { createClient } from "@/lib/supabase/client";
import { saveCredentialSubmission } from "@/app/scholar/credentials/actions";

const MAX_BYTES = 10 * 1024 * 1024;
const ALLOWED_TYPES = ["application/pdf", "image/jpeg", "image/png"];

export default function CredentialSubmissionForm({ userId }: { userId: string }) {
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [file, setFile] = useState<File | null>(null);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    const form = event.currentTarget;
    const data = new FormData(form);
    const title = String(data.get("qualification_title") ?? "").trim();
    const issuer = String(data.get("issuer_name_as_submitted") ?? "").trim();
    const field = String(data.get("field_of_study") ?? "").trim();
    const awardDate = String(data.get("award_date") ?? "");

    if (!title || title.length > 200 || !issuer || issuer.length > 200 || field.length > 200) {
      setError("Enter a qualification title and issuing institution. Keep each field within its stated limit.");
      return;
    }
    if (!file || !ALLOWED_TYPES.includes(file.type) || file.size > MAX_BYTES) {
      setError("Choose a PDF, JPG or PNG document no larger than 10 MB.");
      return;
    }

    setBusy(true);
    try {
      const extension = file.type === "application/pdf" ? "pdf" : file.type === "image/png" ? "png" : "jpg";
      const path = `${userId}/${crypto.randomUUID()}.${extension}`;
      const supabase = createClient();
      const { error: uploadError } = await supabase.storage
        .from("credential-documents")
        .upload(path, file, { contentType: file.type, upsert: false });
      if (uploadError) throw new Error("upload");

      const result = await saveCredentialSubmission({
        qualificationTitle: title,
        issuerName: issuer,
        fieldOfStudy: field,
        awardDate,
        storagePath: path,
      });
      if (!result.ok) throw new Error("save");
      router.push("/scholar/credentials?submitted=1");
      router.refresh();
    } catch (cause) {
      setError(cause instanceof Error && cause.message === "upload"
        ? "The secure upload failed. Check your connection and try again."
        : "The submission could not be saved. Please try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="auth-form profile-form" onSubmit={submit}>
      <label>Qualification title
        <input name="qualification_title" required maxLength={200} placeholder="e.g. Bachelor of Arts" />
      </label>
      <label>Issuing institution
        <input name="issuer_name_as_submitted" required maxLength={200} placeholder="Name of university or institution" />
      </label>
      <label>Field of study
        <input name="field_of_study" maxLength={200} placeholder="e.g. Islamic Studies, History, Medicine" />
      </label>
      <label>Date awarded
        <input name="award_date" type="date" />
      </label>
      <label>Certificate document
        <input type="file" accept=".pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png"
          required onChange={(event) => setFile(event.target.files?.[0] ?? null)} />
        <small className="field-hint">PDF, JPG or PNG · Maximum 10 MB</small>
      </label>
      {error && <p className="auth-message error" role="alert">{error}</p>}
      <button className="auth-submit" type="submit" disabled={busy}>{busy ? "Uploading securely…" : "Submit for verification"}</button>
    </form>
  );
}
