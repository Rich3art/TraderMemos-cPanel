import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Copy } from "lucide-react";
import { useState } from "react";
import { Card } from "@/components/Card";
import { Field } from "@/components/Field";
import { useToastManager } from "@/components/Toast";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { apiRootUrl, getBaseUrl } from "@/lib/api/client";
import { tradeWebhooksApi } from "@/lib/api/tradeWebhooks";
import type { Account } from "@/lib/api/types";

/** For strategy alerts: TradingView fills in the order it just simulated. */
export const STRATEGY_MESSAGE = `{
  "symbol": "{{ticker}}",
  "side": "{{strategy.order.action}}",
  "quantity": "{{strategy.order.contracts}}",
  "price": "{{strategy.order.price}}",
  "time": "{{timenow}}"
}`;

/** For price or indicator alerts: the side and size are typed by the user. */
export const PRICE_ALERT_MESSAGE = `{
  "symbol": "{{ticker}}",
  "side": "buy",
  "quantity": "1",
  "price": "{{close}}",
  "time": "{{timenow}}"
}`;

function webhookUrl(path: string): string {
  const url = apiRootUrl(getBaseUrl(), path);
  return /^https?:\/\//i.test(url) ? url : `${window.location.origin}${url}`;
}

function CopyBlock({ label, value }: { label: string; value: string }) {
  const toast = useToastManager();
  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className="text-[12px] font-medium text-foreground">{label}</span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          aria-label={`Copy ${label}`}
          onClick={() => {
            void navigator.clipboard.writeText(value).then(
              () => toast.add({ title: `${label} copied` }),
              () => toast.add({ type: "error", title: "Could not copy. Select the text instead." }),
            );
          }}
        >
          <Copy size={13} strokeWidth={1.75} aria-hidden />
          Copy
        </Button>
      </div>
      <pre className="m-0 whitespace-pre-wrap break-all rounded-md bg-muted px-3 py-2.5 text-[12px] text-foreground select-all">
        {value}
      </pre>
    </div>
  );
}

export function TradingViewWebhookCard({
  accounts,
  defaultAccountId,
}: {
  accounts: Account[];
  defaultAccountId?: string;
}) {
  const toast = useToastManager();
  const queryClient = useQueryClient();
  const [picked, setPicked] = useState("");
  // The secret URL is shown once, for the account it was made for.
  const [created, setCreated] = useState<{ accountId: string; url: string } | null>(null);

  const accountId =
    [picked, defaultAccountId].find((id) => id && accounts.some((a) => a.id === id)) ??
    accounts[0]?.id ??
    "";

  const hooksQ = useQuery({
    queryKey: ["trade-webhooks"],
    queryFn: () => tradeWebhooksApi.list(),
    // Shows a test message arriving without a page reload.
    refetchInterval: 10_000,
  });
  const hook = hooksQ.data?.find((h) => h.account_id === accountId);

  const refresh = () => queryClient.invalidateQueries({ queryKey: ["trade-webhooks"] });
  const create = useMutation({
    mutationFn: (id: string) => tradeWebhooksApi.create(id),
    onSuccess: (made) => {
      setCreated({ accountId: made.account_id, url: webhookUrl(made.path ?? "") });
      return refresh();
    },
    onError: (e) =>
      toast.add({ type: "error", title: "Could not create the webhook", description: e.message }),
  });
  const remove = useMutation({
    mutationFn: (id: string) => tradeWebhooksApi.remove(id),
    onSuccess: () => {
      setCreated(null);
      return refresh();
    },
    onError: (e) =>
      toast.add({ type: "error", title: "Could not turn the webhook off", description: e.message }),
  });

  const url = created && created.accountId === accountId ? created.url : "";

  return (
    <Card
      title="TradingView webhook"
      description="Let a TradingView alert add a trade to your journal. TradingView only sends webhooks from alerts, not from orders you place by hand, and needs two-factor authentication on your TradingView account."
    >
      {accounts.length === 0 ? (
        <p className="m-0 text-[12px] text-muted-foreground">
          Create an account in Settings first.
        </p>
      ) : (
        <div className="flex flex-col gap-4">
          <Field label="Account" className="w-full sm:max-w-xs">
            <NativeSelect
              value={accountId}
              onChange={(event) => setPicked(event.target.value)}
              aria-label="Webhook account select"
              wrapperClassName="w-full"
            >
              {accounts.map((a) => (
                <NativeSelectOption key={a.id} value={a.id}>
                  {a.name}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </Field>

          {hook ? (
            <p className="m-0 text-[12px] leading-relaxed text-muted-foreground">
              {hook.last_received_at === 0 ? (
                "Webhook is on. Nothing has been received yet."
              ) : (
                <>
                  Last message {new Date(hook.last_received_at * 1000).toLocaleString()}:{" "}
                  <span className={hook.last_ok ? "text-profit" : "text-destructive"}>
                    {hook.last_message}
                  </span>
                </>
              )}
            </p>
          ) : null}

          <div className="flex flex-col gap-2 sm:flex-row">
            <Button
              type="button"
              disabled={create.isPending || hooksQ.isLoading}
              onClick={() => create.mutate(accountId)}
              className="w-full sm:w-auto"
            >
              {hook ? "Replace webhook URL" : "Create webhook URL"}
            </Button>
            {hook ? (
              <Button
                type="button"
                variant="outline"
                disabled={remove.isPending}
                onClick={() => remove.mutate(hook.id)}
                className="w-full sm:w-auto"
              >
                Turn off
              </Button>
            ) : null}
          </div>

          {hook && !url ? (
            <p className="m-0 text-[11px] leading-relaxed text-muted-foreground">
              The URL is shown only when it is made. If you lost it, replace it and update your
              TradingView alert. The old URL stops working.
            </p>
          ) : null}

          {url ? (
            <>
              <CopyBlock label="Webhook URL" value={url} />
              <p className="m-0 text-[11px] leading-relaxed text-muted-foreground">
                Copy it now: it is not shown again. Anyone who has it can add trades to this
                account.
              </p>
            </>
          ) : null}

          {hook ? (
            <>
              <p className="m-0 text-[12px] leading-relaxed text-muted-foreground">
                In TradingView, create an alert, paste the URL under Notifications → Webhook URL,
                and put one of these in the message box.
              </p>
              <CopyBlock label="Strategy alert message" value={STRATEGY_MESSAGE} />
              <CopyBlock label="Price alert message" value={PRICE_ALERT_MESSAGE} />
              <p className="m-0 text-[11px] leading-relaxed text-muted-foreground">
                For a price alert, change side and quantity to match your trade. An alert does not
                prove your order filled, so check the trade afterwards.
              </p>
            </>
          ) : null}
        </div>
      )}
    </Card>
  );
}
