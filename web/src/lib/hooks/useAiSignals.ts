import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { aiSignalsApi, type AISignalBody, type AISignalGenerateBody } from "@/lib/api/aiSignals";

export function useAISignals() {
  return useQuery({
    queryKey: ["ai-signals"],
    queryFn: () => aiSignalsApi.list(),
  });
}

export function useAISignalPerformance() {
  return useQuery({
    queryKey: ["ai-signals", "performance"],
    queryFn: () => aiSignalsApi.performance(),
  });
}

export function useGenerateAISignal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: AISignalGenerateBody) => aiSignalsApi.generate(body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["ai-signals"] }),
  });
}

export function useSaveAISignal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: AISignalBody }) => aiSignalsApi.update(id, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["ai-signals"] }),
  });
}

export function useDeleteAISignal() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => aiSignalsApi.delete(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["ai-signals"] }),
  });
}
