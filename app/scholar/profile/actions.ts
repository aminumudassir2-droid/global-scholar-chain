"use server";

import { redirect } from "next/navigation";
import { createClient } from "@/lib/supabase/server";

export async function saveScholarProfile(formData: FormData) {
  const supabase = await createClient();
  const { data: authData, error: authError } = await supabase.auth.getUser();

  if (authError || !authData.user) redirect("/auth");

  const headline = String(formData.get("headline") ?? "").trim();
  const biography = String(formData.get("biography") ?? "").trim();
  const publicSlug = String(formData.get("public_slug") ?? "")
    .trim()
    .toLowerCase();
  const expertiseText = String(formData.get("expertise_areas") ?? "");
  const visibility = String(formData.get("visibility") ?? "private");

  if (headline.length > 180 || biography.length > 3000) {
    redirect("/scholar/profile?error=length");
  }

  if (!/^[a-z0-9]+(-[a-z0-9]+)*$/.test(publicSlug) || publicSlug.length > 80) {
    redirect("/scholar/profile?error=slug");
  }

  if (visibility !== "private" && visibility !== "public") {
    redirect("/scholar/profile?error=visibility");
  }

  const expertiseAreas = [...new Set(
    expertiseText
      .split(/[\n,]/)
      .map((item) => item.trim())
      .filter(Boolean)
  )].slice(0, 12);

  if (expertiseAreas.some((item) => item.length > 80)) {
    redirect("/scholar/profile?error=expertise");
  }

  const { error: scholarError } = await supabase
    .from("scholar_profiles")
    .upsert(
      {
        user_id: authData.user.id,
        public_slug: publicSlug,
        headline: headline || null,
        biography: biography || null,
        expertise_areas: expertiseAreas,
        visibility,
        updated_at: new Date().toISOString(),
      },
      { onConflict: "user_id" }
    );

  if (scholarError) {
    if (scholarError.code === "23505") {
      redirect("/scholar/profile?error=slug_taken");
    }
    redirect("/scholar/profile?error=save");
  }

  const displayName =
    typeof authData.user.user_metadata?.display_name === "string"
      ? authData.user.user_metadata.display_name
      : "Scholar";

  const { error: baseProfileError } = await supabase
    .from("profiles")
    .upsert(
      {
        id: authData.user.id,
        display_name: displayName,
        bio: biography || null,
        updated_at: new Date().toISOString(),
      },
      { onConflict: "id" }
    );

  if (baseProfileError) {
    redirect("/scholar/profile?error=profile_sync");
  }

  redirect("/scholar/profile?saved=1");
}
