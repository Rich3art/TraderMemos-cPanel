import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  settingsApi,
  type AnalyticsEmailSettings,
  type DailyJournalReminderSettings,
  type EmailTemplate,
  type SmtpSettingsPut,
} from "@/lib/api/settings";

const smtpSettingsKey = ["settings", "email", "smtp"] as const;
const emailTemplatesKey = ["settings", "email", "templates"] as const;
const analyticsEmailSettingsKey = ["settings", "email", "analytics"] as const;
const dailyJournalReminderSettingsKey = ["settings", "rules", "daily-journal-reminder"] as const;

export function useSmtpSettings() {
  return useQuery({
    queryKey: smtpSettingsKey,
    queryFn: () => settingsApi.getSmtpSettings(),
  });
}

export function useSaveSmtpSettings() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: SmtpSettingsPut) => settingsApi.putSmtpSettings(body),
    onSuccess: (data) => qc.setQueryData(smtpSettingsKey, data),
  });
}

export function useEmailTemplates() {
  return useQuery({
    queryKey: emailTemplatesKey,
    queryFn: () => settingsApi.listEmailTemplates(),
  });
}

export function useSaveEmailTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (template: Pick<EmailTemplate, "key" | "name" | "subject" | "body">) =>
      settingsApi.putEmailTemplate(template.key, {
        name: template.name,
        subject: template.subject,
        body: template.body,
      }),
    onSuccess: (saved) => {
      qc.setQueryData<EmailTemplate[]>(emailTemplatesKey, (current) =>
        current?.map((template) => (template.key === saved.key ? saved : template)) ?? [saved],
      );
    },
  });
}

export function useTestSmtpSettings() {
  return useMutation({
    mutationFn: (body: { to_email: string }) => settingsApi.testSmtpSettings(body),
  });
}

export function useAnalyticsEmailSettings() {
  return useQuery({
    queryKey: analyticsEmailSettingsKey,
    queryFn: () => settingsApi.getAnalyticsEmailSettings(),
  });
}

export function useSaveAnalyticsEmailSettings() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: AnalyticsEmailSettings) => settingsApi.putAnalyticsEmailSettings(body),
    onSuccess: (data) => qc.setQueryData(analyticsEmailSettingsKey, data),
  });
}

export function useDailyJournalReminderSettings() {
  return useQuery({
    queryKey: dailyJournalReminderSettingsKey,
    queryFn: () => settingsApi.getDailyJournalReminderSettings(),
  });
}

export function useSaveDailyJournalReminderSettings() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: DailyJournalReminderSettings) =>
      settingsApi.putDailyJournalReminderSettings(body),
    onSuccess: (data) => qc.setQueryData(dailyJournalReminderSettingsKey, data),
  });
}
