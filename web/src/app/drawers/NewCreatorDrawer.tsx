import { useForm } from "@tanstack/react-form";
import { X } from "lucide-react";
import {
  Drawer,
  DrawerBody,
  DrawerClose,
  DrawerContent,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
} from "@/components/Drawer";
import { Field } from "@/components/Field";
import { FormInput } from "@/components/FormInput";
import { RichTextEditor } from "@/components/RichTextEditor";
import { useToastManager } from "@/components/Toast";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { useCreateTradeIdea } from "@/lib/hooks/useTradeIdeas";
import { useAccounts } from "@/lib/hooks/useAccounts";
import { useSetups } from "@/lib/hooks/useSetups";
import { inferMarketFromSymbol } from "@/lib/marketInference";
import { useUI } from "@/lib/ui";

const DEFAULTS = {
  accountId: "",
  setupId: "",
  title: "",
  symbol: "",
  market: "",
  direction: "unknown",
  timeframe: "",
  session: "",
  plannedFor: "",
  body: "",
};

const MARKET_OPTIONS = [
  { value: "forex", label: "Forex" },
  { value: "crypto", label: "Crypto" },
  { value: "stocks", label: "Stocks" },
  { value: "options", label: "Options" },
  { value: "etf", label: "ETF" },
  { value: "commodities", label: "Commodities" },
];

function creatorMarketFromSymbol(symbol: string) {
  switch (inferMarketFromSymbol(symbol)) {
    case "option":
      return "options";
    case "crypto":
      return "crypto";
    case "forex":
      return "forex";
    case "future":
      return "commodities";
    case "stock":
    default:
      return "stocks";
  }
}

export function NewCreatorDrawer() {
  const open = useUI((s) => s.modal === "new-creator");
  const closeModal = useUI((s) => s.closeModal);
  const create = useCreateTradeIdea();
  const accountsQ = useAccounts();
  const setupsQ = useSetups();
  const toast = useToastManager();
  const form = useForm({
    formId: "new-creator",
    defaultValues: DEFAULTS,
    onSubmit: async ({ value }) => {
      const symbol = value.symbol.trim().toUpperCase();
      if (!symbol) return;
      try {
        await create.mutateAsync({
          account_id: value.accountId || undefined,
          setup_id: value.setupId || undefined,
          title: value.title.trim() || symbol,
          symbol,
          market: value.market || creatorMarketFromSymbol(symbol),
          direction: value.direction as "long" | "short" | "unknown",
          timeframe: value.timeframe.trim(),
          session: value.session.trim().toLowerCase(),
          planned_for: value.plannedFor,
          body: value.body,
          description: value.body.replace(/<[^>]+>/g, " ").replace(/\s+/g, " ").trim(),
          status: "pending",
        });
        toast.add({ title: "Pre-trade idea saved", description: symbol });
        form.reset(DEFAULTS);
        closeModal();
      } catch (err) {
        toast.add({
          title: "Could not save pre-trade idea",
          description: err instanceof Error ? err.message : "Request failed",
        });
      }
    },
  });

  return (
    <Drawer open={open} onOpenChange={(next) => !next && closeModal()} modal>
      <DrawerContent>
        <DrawerHeader>
          <DrawerTitle>New Creator</DrawerTitle>
          <DrawerClose render={<Button type="button" variant="ghost" size="icon" />}>
            <X size={16} />
          </DrawerClose>
        </DrawerHeader>
        <DrawerBody>
          <form
            className="space-y-4"
            onSubmit={(event) => {
              event.preventDefault();
              void form.handleSubmit();
            }}
          >
            <form.Field name="title">
              {(field) => (
                <Field label="Title">
                  <FormInput
                    value={field.state.value}
                    onChange={(event) => field.handleChange(event.target.value)}
                    placeholder="Asian range sweep idea"
                  />
                </Field>
              )}
            </form.Field>
            <div className="grid gap-3 sm:grid-cols-2">
              <form.Field name="accountId">
                {(field) => (
                  <Field label="Account">
                    <NativeSelect
                      value={field.state.value}
                      onChange={(event) => field.handleChange(event.target.value)}
                    >
                      <NativeSelectOption value="">Any account</NativeSelectOption>
                      {(accountsQ.data ?? []).map((account) => (
                        <NativeSelectOption key={account.id} value={account.id}>
                          {account.name}
                        </NativeSelectOption>
                      ))}
                    </NativeSelect>
                  </Field>
                )}
              </form.Field>
              <form.Field name="setupId">
                {(field) => (
                  <Field label="Setup Library">
                    <NativeSelect
                      value={field.state.value}
                      onChange={(event) => field.handleChange(event.target.value)}
                    >
                      <NativeSelectOption value="">No setup linked</NativeSelectOption>
                      {(setupsQ.data ?? []).map((setup) => (
                        <NativeSelectOption key={setup.id} value={setup.id}>
                          {setup.name}
                        </NativeSelectOption>
                      ))}
                    </NativeSelect>
                  </Field>
                )}
              </form.Field>
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              <form.Field name="symbol">
                {(field) => (
                  <Field label="Symbol">
                    <FormInput
                      value={field.state.value}
                      onChange={(event) => field.handleChange(event.target.value.toUpperCase())}
                      placeholder="BTCUSD"
                    />
                  </Field>
                )}
              </form.Field>
              <form.Field name="market">
                {(field) => (
                  <Field label="Market">
                    <NativeSelect
                      value={field.state.value}
                      onChange={(event) => field.handleChange(event.target.value)}
                    >
                      <NativeSelectOption value="">Auto from symbol</NativeSelectOption>
                      {MARKET_OPTIONS.map((option) => (
                        <NativeSelectOption key={option.value} value={option.value}>
                          {option.label}
                        </NativeSelectOption>
                      ))}
                    </NativeSelect>
                  </Field>
                )}
              </form.Field>
              <form.Field name="timeframe">
                {(field) => (
                  <Field label="Timeframe">
                    <FormInput
                      value={field.state.value}
                      onChange={(event) => field.handleChange(event.target.value)}
                      placeholder="5m"
                    />
                  </Field>
                )}
              </form.Field>
              <form.Field name="plannedFor">
                {(field) => (
                  <Field label="Planned date">
                    <FormInput
                      type="date"
                      value={field.state.value}
                      onChange={(event) => field.handleChange(event.target.value)}
                    />
                  </Field>
                )}
              </form.Field>
              <form.Field name="direction">
                {(field) => (
                  <Field label="Direction">
                    <NativeSelect
                      value={field.state.value}
                      onChange={(event) => field.handleChange(event.target.value)}
                    >
                      <NativeSelectOption value="unknown">?</NativeSelectOption>
                      <NativeSelectOption value="long">Long</NativeSelectOption>
                      <NativeSelectOption value="short">Short</NativeSelectOption>
                    </NativeSelect>
                  </Field>
                )}
              </form.Field>
              <form.Field name="session">
                {(field) => (
                  <Field label="Session">
                    <NativeSelect
                      value={field.state.value}
                      onChange={(event) => field.handleChange(event.target.value)}
                    >
                      <NativeSelectOption value="">Any</NativeSelectOption>
                      <NativeSelectOption value="asia">Asia</NativeSelectOption>
                      <NativeSelectOption value="london">London</NativeSelectOption>
                      <NativeSelectOption value="newyork">New York</NativeSelectOption>
                      <NativeSelectOption value="overlap">Overlap</NativeSelectOption>
                    </NativeSelect>
                  </Field>
                )}
              </form.Field>
            </div>
            <form.Field name="body">
              {(field) => (
                <Field label="Notes">
                  <RichTextEditor
                    value={field.state.value}
                    onChange={field.handleChange}
                    placeholder="Bias, trigger, invalidation, risk context..."
                    minHeight={180}
                    showTemplates
                  />
                </Field>
              )}
            </form.Field>
          </form>
        </DrawerBody>
        <DrawerFooter>
          <Button type="button" variant="outline" onClick={() => closeModal()}>
            Cancel
          </Button>
          <Button type="button" onClick={() => void form.handleSubmit()} disabled={create.isPending}>
            {create.isPending ? "Saving..." : "Save idea"}
          </Button>
        </DrawerFooter>
      </DrawerContent>
    </Drawer>
  );
}
