"use server";

import { createClient } from "@/lib/supabase/server";

type Submission = {
  qualificationTitle: string;
  issuerName: string;
  fieldOfStudy: string;
  awardDate: string;
  storagePath: string;
};

export async function saveCredentialSubmission(input: Submission): Promise<{ ok: boolean }> {
  const supabase = await createClient();
  const { data: auth, error: authError } = await supabase.auth.getUser();
  if (authError || !auth.user) return { ok: false };

  const title = input.qualificationTitle.trim();
  const issuer = input.issuerName.trim();
  const field = input.fieldOfStudy.trim();
  const path = input.storagePath;

  if (!title || title.length > 200 || !issuer || issuer.length > 200 ||
      field.length > 200 || !path.startsWith(`${auth.user.id}/`) ||
      !/^[0-9a-f-]+\.(pdf|jpg|png)$/i.test(path.slice(auth.user.id.length + 1)) ||
      (input.awardDate && !/^\d{4}-\d{2}-\d{2}$/.test(input.awardDate))) {
    return { ok: false };
  }

  const { data: scholar, error: scholarError } = await supabase
    .from("scholar_profiles").select("id").eq("user_id", auth.user.id).maybeSingle();
  if (scholarError || !scholar) return { ok: false };

  const { error } = await supabase.from("credentials").insert({
    scholar_id: scholar.id,
    qualification_title: title,
    field_of_study: field || null,
    award_date: input.awardDate || null,
    certificate_storage_path: path,
    issuer_name_as_submitted: issuer,
    verification_status: "pending",
  });
  return { ok: !error };
}
