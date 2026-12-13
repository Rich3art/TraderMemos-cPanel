import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  tradeIdeasApi,
  type TradeIdea,
  type TradeIdeaBody,
  type TradeIdeaStatus,
} from "@/lib/api/tradeIdeas";

export function useTradeIdeas(status: TradeIdeaStatus | "all" = "all") {
  return useQuery({
    queryKey: ["trade-ideas", status],
    queryFn: () => tradeIdeasApi.list(status),
  });
}

export function useCreateTradeIdea() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: TradeIdeaBody) => tradeIdeasApi.create(body),
    onSuccess: (idea) => {
      upsertTradeIdeaCaches(qc, idea);
      void qc.invalidateQueries({ queryKey: ["trade-ideas"] });
    },
  });
}

export function useUpdateTradeIdea() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: TradeIdeaBody }) =>
      tradeIdeasApi.update(id, body),
    onSuccess: (idea) => {
      upsertTradeIdeaCaches(qc, idea);
      void qc.invalidateQueries({ queryKey: ["trade-ideas"] });
    },
  });
}

export function useDeleteTradeIdea() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => tradeIdeasApi.delete(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["trade-ideas"] }),
  });
}

function upsertTradeIdeaCaches(
  qc: ReturnType<typeof useQueryClient>,
  idea: TradeIdea,
) {
  const statuses: Array<TradeIdeaStatus | "all"> = [
    "all",
    "pending",
    "entered",
    "missed",
    "invalid",
  ];
  for (const status of statuses) {
    qc.setQueryData<TradeIdea[]>(["trade-ideas", status], (current) => {
      if (!current) return current;
      const without = current.filter((item) => item.id !== idea.id);
      if (status !== "all" && idea.status !== status) return without;
      return [idea, ...without].sort(
        (a, b) => Date.parse(b.created_at) - Date.parse(a.created_at),
      );
    });
  }
}
