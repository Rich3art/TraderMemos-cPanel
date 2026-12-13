import { apiFetch, publicFetch } from "./client";

export interface AppBranding {
  app_name: string;
  logo_url: string;
  favicon_url: string;
  updated_at?: string;
}

export interface AppBrandingPut {
  app_name: string;
}

export const DEFAULT_APP_BRANDING: AppBranding = {
  app_name: "TraderMemos",
  logo_url: "",
  favicon_url: "",
};

export const brandingApi = {
  getPublic: () => publicFetch<AppBranding>("/public/branding"),
  getAdmin: () => apiFetch<AppBranding>("/settings/branding"),
  putAdmin: (body: AppBrandingPut) =>
    apiFetch<AppBranding>("/settings/branding", {
      method: "PUT",
      body: JSON.stringify(body),
    }),
  uploadLogo: (file: File) => uploadBrandingImage("/settings/branding/logo", file),
  uploadFavicon: (file: File) => uploadBrandingImage("/settings/branding/favicon", file),
};

function uploadBrandingImage(path: string, file: File) {
  const body = new FormData();
  body.append("file", file);
  return apiFetch<AppBranding>(path, {
    method: "POST",
    body,
  });
}
