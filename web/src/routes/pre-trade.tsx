import { createFileRoute } from "@tanstack/react-router";
import { PreTradeAnalysisView } from "@/app/screens/PreTradeAnalysisView";
import { useTradeIdeas } from "@/lib/hooks/useTradeIdeas";

export const Route = createFileRoute("/pre-trade")({
  component: PreTradePage,
});

function PreTradePage() {
  const ideasQ = useTradeIdeas("all");
  return (
    <PreTradeAnalysisView
      ideas={ideasQ.data ?? []}
      loading={ideasQ.isLoading}
      error={ideasQ.isError}
    />
  );
}
