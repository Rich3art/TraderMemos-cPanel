import { createFileRoute } from "@tanstack/react-router";
import { PlaybookView } from "@/app/screens/PlaybookView";
import { useToastManager } from "@/components/Toast";
import { accountBaseCurrency } from "@/lib/displayPrefs";
import { useFilterParams, useFilters } from "@/lib/filters";
import { useAccounts } from "@/lib/hooks/useAccounts";
import { usePlaybookAnalytics } from "@/lib/hooks/useAnalytics";
import { useDeleteSetup, useSetups } from "@/lib/hooks/useSetups";

const PLAYBOOK_TABS = ["daily-review", "trading-notes", "session-plan", "setup-library"] as const;
type PlaybookTab = (typeof PLAYBOOK_TABS)[number];

function parsePlaybookTab(value: unknown): PlaybookTab | undefined {
  return typeof value === "string" && PLAYBOOK_TABS.includes(value as PlaybookTab)
    ? (value as PlaybookTab)
    : undefined;
}

export const Route = createFileRoute("/playbook")({
  validateSearch: (search) => ({
    tab: parsePlaybookTab(search.tab),
    date:
      typeof search.date === "string" && /^\d{4}-\d{2}-\d{2}$/.test(search.date)
        ? search.date
        : undefined,
  }),
  component: PlaybookPage,
});

function PlaybookPage() {
  const search = Route.useSearch();
  const navigate = Route.useNavigate();
  const toast = useToastManager();
  const filters = useFilterParams();
  const accountIds = useFilters((s) => s.accountIds);

  const setupsQ = useSetups();
  const playbooksQ = usePlaybookAnalytics(filters);
  const accountsQ = useAccounts();
  const currency = accountBaseCurrency(accountsQ.data ?? [], accountIds);

  const deleteM = useDeleteSetup();

  return (
    <PlaybookView
      setups={setupsQ.data ?? []}
      setupsLoading={setupsQ.isLoading}
      setupsError={setupsQ.isError}
      breakdown={playbooksQ.data ?? []}
      breakdownLoading={playbooksQ.isLoading}
      currency={currency}
      initialTab={search.tab}
      initialDate={search.date}
      onTabChange={(tab) => {
        void navigate({
          search: (prev) => ({
            ...prev,
            tab: tab === "setup-library" ? undefined : tab,
          }),
          replace: true,
        });
      }}
      onDelete={async (id) => {
        const name = setupsQ.data?.find((setup) => setup.id === id)?.name ?? "Setup";
        try {
          await deleteM.mutateAsync(id);
          toast.add({
            title: "Setup deleted",
            description: name,
          });
        } catch (err) {
          toast.add({
            title: "Could not delete setup",
            description: err instanceof Error ? err.message : "Request failed",
          });
          throw err;
        }
      }}
    />
  );
}
