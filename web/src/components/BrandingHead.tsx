import { useEffect } from "react";
import { useBranding } from "@/lib/hooks/useBranding";

const DEFAULT_TITLE = "TraderMemos";

function ensureIconLink(rel: string): HTMLLinkElement {
  let link = document.querySelector<HTMLLinkElement>(`link[rel="${rel}"]`);
  if (!link) {
    link = document.createElement("link");
    link.rel = rel;
    document.head.appendChild(link);
  }
  return link;
}

export function BrandingHead() {
  const branding = useBranding();
  const appName = branding.data?.app_name?.trim() || DEFAULT_TITLE;
  const faviconURL = branding.data?.favicon_url?.trim() || "";

  useEffect(() => {
    document.title = appName;
    document.querySelector('meta[name="application-name"]')?.setAttribute("content", appName);
    document.querySelector('meta[name="apple-mobile-web-app-title"]')?.setAttribute("content", appName);

    if (faviconURL) {
      const icon = ensureIconLink("icon");
      icon.href = faviconURL;
      const shortcut = ensureIconLink("shortcut icon");
      shortcut.href = faviconURL;
      const apple = ensureIconLink("apple-touch-icon");
      apple.href = faviconURL;
    }

    const manifest = document.querySelector<HTMLLinkElement>('link[rel="manifest"]');
    if (manifest) {
      const manifestData = {
        name: appName,
        short_name: appName,
        display: "standalone",
        start_url: "/",
        scope: "/",
        icons: faviconURL ? [{ src: faviconURL, sizes: "any", type: "image/png" }] : undefined,
      };
      const blob = new Blob([JSON.stringify(manifestData)], { type: "application/manifest+json" });
      const url = URL.createObjectURL(blob);
      const previous = manifest.href.startsWith("blob:") ? manifest.href : "";
      manifest.href = url;
      if (previous) URL.revokeObjectURL(previous);
      return () => URL.revokeObjectURL(url);
    }
  }, [appName, faviconURL]);

  return null;
}
