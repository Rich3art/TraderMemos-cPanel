import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { drawingAlertsApi } from "@/lib/api/drawingAlerts";
import { playAlertSound } from "@/lib/alertSound";
import { useAuth } from "@/lib/auth";
import { useToastManager } from "./Toast";

const POLL_MS = 20_000;

/** Shows fired chart-line alerts as a toast and a sound while the app is open. */
export function DrawingAlertWatcher() {
  const authed = useAuth((s) => s.authed);
  const toast = useToastManager();
  const queryClient = useQueryClient();

  useEffect(() => {
    if (!authed) return;
    let busy = false;
    async function check() {
      if (busy) return;
      busy = true;
      try {
        const events = await drawingAlertsApi.takeEvents();
        if (!Array.isArray(events) || events.length === 0) return;
        for (const event of events) {
          if (event.toast) {
            toast.add({ title: event.title, description: event.body, timeout: 0 });
          }
          if (event.sound) playAlertSound(event.sound_name, event.sound_repeat);
        }
        void queryClient.invalidateQueries({ queryKey: ["drawing-alerts"] });
      } catch {
        // Offline or signed out: the next tick tries again.
      } finally {
        busy = false;
      }
    }
    void check();
    const id = window.setInterval(() => void check(), POLL_MS);
    return () => window.clearInterval(id);
  }, [authed, toast, queryClient]);

  return null;
}
