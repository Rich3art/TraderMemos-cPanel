import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { brandingApi, DEFAULT_APP_BRANDING, type AppBrandingPut } from "@/lib/api/branding";

export const brandingKey = ["branding"] as const;

export function useBranding() {
  return useQuery({
    queryKey: brandingKey,
    queryFn: brandingApi.getPublic,
    staleTime: 5 * 60 * 1000,
    placeholderData: DEFAULT_APP_BRANDING,
  });
}

export function useSaveBranding() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: AppBrandingPut) => brandingApi.putAdmin(body),
    onSuccess: (data) => qc.setQueryData(brandingKey, data),
  });
}

export function useUploadBrandingLogo() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (file: File) => brandingApi.uploadLogo(file),
    onSuccess: (data) => qc.setQueryData(brandingKey, data),
  });
}

export function useUploadBrandingFavicon() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (file: File) => brandingApi.uploadFavicon(file),
    onSuccess: (data) => qc.setQueryData(brandingKey, data),
  });
}
