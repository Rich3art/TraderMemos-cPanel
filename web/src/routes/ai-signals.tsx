import { createFileRoute } from "@tanstack/react-router";
import { AISignalsView } from "@/app/screens/AISignalsView";
import { useAISignals } from "@/lib/hooks/useAiSignals";

export const Route = createFileRoute("/ai-signals")({
  component: AISignalsPage,
});

function AISignalsPage() {
  const signalsQ = useAISignals();
  return (
    <AISignalsView
      signals={signalsQ.data}
      loading={signalsQ.isLoading}
      error={signalsQ.isError}
    />
  );
}
