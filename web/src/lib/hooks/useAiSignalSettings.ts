import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { LlmApiModelsRequest, LlmApiSettingsTestRequest } from "@/lib/llmApiSettings";
import { type AISignalSettingsPut, settingsApi } from "@/lib/api/settings";

export function useAISignalSettings() {
  return useQuery({
    queryKey: ["settings", "ai-signals"],
    queryFn: () => settingsApi.getAISignalSettings(),
  });
}

export function useSaveAISignalSettings() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: AISignalSettingsPut) => settingsApi.putAISignalSettings(body),
    onSuccess: (data) => {
      qc.setQueryData(["settings", "ai-signals"], data);
    },
  });
}

export function useTestAISignalSettings() {
  return useMutation({
    mutationFn: (body: LlmApiSettingsTestRequest) => settingsApi.testAISignalSettings(body),
  });
}

export function useListAISignalModels() {
  return useMutation({
    mutationFn: (body: LlmApiModelsRequest) => settingsApi.listAISignalModels(body),
  });
}
