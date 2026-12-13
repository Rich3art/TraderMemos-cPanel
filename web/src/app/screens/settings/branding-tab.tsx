import { Image, Save, Type, Upload } from "lucide-react";
import { useEffect, useState } from "react";
import { AppLogo } from "@/components/AppLogo";
import { FormInput } from "@/components/FormInput";
import { FormSkeleton } from "@/components/skeletons/form-skeleton";
import { Button } from "@/components/ui/button";
import {
  useBranding,
  useSaveBranding,
  useUploadBrandingFavicon,
  useUploadBrandingLogo,
} from "@/lib/hooks/useBranding";
import { SettingsCard, SettingsCardNote, SettingsCardRow, SettingsSection } from "./settings-ui";

export function BrandingTab() {
  const branding = useBranding();
  const saveBranding = useSaveBranding();
  const uploadLogo = useUploadBrandingLogo();
  const uploadFavicon = useUploadBrandingFavicon();
  const [appName, setAppName] = useState("TraderMemos");
  const [logoFile, setLogoFile] = useState<File | null>(null);
  const [faviconFile, setFaviconFile] = useState<File | null>(null);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (!branding.data) return;
    setAppName(branding.data.app_name || "TraderMemos");
  }, [branding.data]);

  async function save() {
    setMessage("");
    setError("");
    try {
      await saveBranding.mutateAsync({
        app_name: appName,
      });
      setMessage("Branding saved. The app name, browser title and install metadata have been updated.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save branding.");
    }
  }

  async function upload(kind: "logo" | "favicon") {
    const file = kind === "logo" ? logoFile : faviconFile;
    if (!file) return;
    setMessage("");
    setError("");
    try {
      if (kind === "logo") {
        await uploadLogo.mutateAsync(file);
        setLogoFile(null);
        setMessage("Logo uploaded. The app navigation and login screens now use the new image.");
      } else {
        await uploadFavicon.mutateAsync(file);
        setFaviconFile(null);
        setMessage("Favicon uploaded. Browser and install icons now use the new image.");
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : `Could not upload ${kind}.`);
    }
  }

  const logoURL = branding.data?.logo_url?.trim() || "";
  const faviconURL = branding.data?.favicon_url?.trim() || "";

  return (
    <SettingsSection
      title="Branding"
      footer="Images are uploaded to this server. PNG, JPEG and WebP are supported; favicon also supports ICO."
    >
      <SettingsCard
        title="App identity"
        description="Change the visible app name, logo and favicon used by the web app and install prompt."
      >
        {branding.isPending && !branding.data ? (
          <FormSkeleton fields={2} />
        ) : branding.isError ? (
          <SettingsCardNote tone="destructive">Failed to load branding settings.</SettingsCardNote>
        ) : (
          <>
            <SettingsCardRow
              icon={Type}
              label="App name"
              detail="Shown in the sidebar, login screen, browser title and PWA install metadata."
            >
              <FormInput
                value={appName}
                onChange={(event) => setAppName(event.target.value)}
                maxLength={80}
                className="w-[240px]"
                aria-label="App name"
              />
            </SettingsCardRow>
            <SettingsCardRow
              icon={Image}
              label="Logo"
              detail="Upload the image shown in the sidebar, login screen and shared pages."
            >
              <div className="flex flex-wrap items-center gap-3">
                {logoURL ? (
                  <img
                    src={logoURL}
                    alt="Current logo"
                    className="h-10 w-10 rounded-md border border-border/70 object-contain"
                  />
                ) : (
                  <AppLogo size={40} className="rounded-md border border-border/70" />
                )}
                <FormInput
                  type="file"
                  accept="image/png,image/jpeg,image/webp"
                  onChange={(event) => setLogoFile(event.target.files?.[0] ?? null)}
                  className="w-[280px]"
                  aria-label="Upload logo"
                />
                <Button
                  type="button"
                  variant="secondary"
                  disabled={!logoFile || uploadLogo.isPending}
                  onClick={() => {
                    void upload("logo");
                  }}
                >
                  <Upload className="mr-2 h-4 w-4" />
                  {uploadLogo.isPending ? "Uploading..." : "Upload logo"}
                </Button>
              </div>
            </SettingsCardRow>
            <SettingsCardRow
              icon={Image}
              label="Favicon"
              detail="Upload a square icon for the browser tab and install prompt."
            >
              <div className="flex flex-wrap items-center gap-3">
                {faviconURL ? (
                  <img
                    src={faviconURL}
                    alt="Current favicon"
                    className="h-10 w-10 rounded-md border border-border/70 object-contain"
                  />
                ) : (
                  <AppLogo size={40} className="rounded-md border border-border/70" />
                )}
                <FormInput
                  type="file"
                  accept="image/png,image/jpeg,image/webp,image/x-icon"
                  onChange={(event) => setFaviconFile(event.target.files?.[0] ?? null)}
                  className="w-[280px]"
                  aria-label="Upload favicon"
                />
                <Button
                  type="button"
                  variant="secondary"
                  disabled={!faviconFile || uploadFavicon.isPending}
                  onClick={() => {
                    void upload("favicon");
                  }}
                >
                  <Upload className="mr-2 h-4 w-4" />
                  {uploadFavicon.isPending ? "Uploading..." : "Upload favicon"}
                </Button>
              </div>
            </SettingsCardRow>
            <SettingsCardRow icon={Save} label="Save branding" detail="Changes apply immediately after save.">
              <Button
                type="button"
                disabled={saveBranding.isPending || !appName.trim()}
                onClick={() => {
                  void save();
                }}
              >
                {saveBranding.isPending ? "Saving..." : "Save branding"}
              </Button>
            </SettingsCardRow>
            {error ? <SettingsCardNote tone="destructive">{error}</SettingsCardNote> : null}
            {message ? <SettingsCardNote>{message}</SettingsCardNote> : null}
          </>
        )}
      </SettingsCard>
    </SettingsSection>
  );
}
