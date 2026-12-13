import { cn } from "@/lib/cn";
import appIcon from "@/assets/app-icon.png";
import appIconSmall from "@/assets/app-icon-small.png";
import { useBranding } from "@/lib/hooks/useBranding";

type AppLogoProps = {
  size?: number;
  className?: string;
  title?: string;
};

/**
 * TraderMemos app-icon tile — white T over a blue gradient with rising
 * candlesticks and mini P&L bars. Rendered from the raster master; keep
 * web/public icons and brand/app-icon-1024.png cut from the same source
 * (brand/app-icon-source.png).
 */
export function AppLogo({ size = 32, className, title = "TraderMemos" }: AppLogoProps) {
  const branding = useBranding();
  const logoURL = branding.data?.logo_url?.trim();
  return (
    <img
      src={logoURL || (size <= 32 ? appIconSmall : appIcon)}
      width={size}
      height={size}
      alt={branding.data?.app_name || title}
      draggable={false}
      className={cn("shrink-0 select-none", className)}
    />
  );
}
