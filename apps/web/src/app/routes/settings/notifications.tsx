// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { Loader2 } from 'lucide-react';
import { toast } from 'sonner';
import { SettingsLayout } from '@/app/components/settings-layout';
import {
  useNotificationPreferences,
  useUpdateNotificationPreferences,
} from '@/app/features/notifications';

type PrefKey = 'cv_generation' | 'low_credit' | 'credit_expiry';

const EMAIL_NOTIFICATIONS: {
  key: PrefKey;
  label: string;
  description: string;
}[] = [
  {
    key: 'cv_generation',
    label: 'CV generation complete',
    description:
      'Receive an email when a tailored CV has finished generating.',
  },
  {
    key: 'low_credit',
    label: 'Low credit balance',
    description:
      'Receive a warning email when your credit balance drops below the threshold.',
  },
  // Credits only expire in the enterprise edition.
  ...(import.meta.env.VITE_EDITION === 'enterprise'
    ? [
        {
          key: 'credit_expiry' as const,
          label: 'Credit expiry reminders',
          description:
            'Receive an email 30 and 7 days before your credits expire, and when they have expired.',
        },
      ]
    : []),
];

export function NotificationSettingsPage() {
  const prefs = useNotificationPreferences();
  const updatePrefs = useUpdateNotificationPreferences();

  function handleToggle(key: PrefKey, checked: boolean) {
    if (!prefs.data) return;

    const updated = {
      cv_generation: prefs.data.cv_generation,
      low_credit: prefs.data.low_credit,
      credit_expiry: prefs.data.credit_expiry,
      [key]: checked,
    };

    updatePrefs.mutate(updated, {
      onSuccess: () => {
        toast.success('Preferences saved.');
      },
    });
  }

  if (prefs.isLoading) {
    return (
      <SettingsLayout>
        <div className="flex items-center justify-center py-24">
          <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
        </div>
      </SettingsLayout>
    );
  }

  if (prefs.error) {
    return (
      <SettingsLayout>
        <div
          className="rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Failed to load notification preferences. Please try again later.
        </div>
      </SettingsLayout>
    );
  }

  return (
    <SettingsLayout>
      <h2 className="text-[18px] font-semibold text-foreground">
        Notifications
      </h2>
      <p className="mt-1 text-[14px] text-muted-foreground">
        Choose which email notifications you receive.
      </p>

      {updatePrefs.error && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {updatePrefs.error.message}
        </div>
      )}

      <section className="mt-6">
        <h3 className="text-[16px] font-semibold text-foreground">
          Email Notifications
        </h3>
        <p className="mt-1 text-[14px] text-muted-foreground">
          Transactional emails (welcome, password reset) are always sent and
          cannot be disabled.
        </p>

        <div className="mt-4 space-y-1">
          {EMAIL_NOTIFICATIONS.map((item) => (
            <label
              key={item.key}
              className="flex cursor-pointer items-start gap-3 rounded-lg border border-border bg-card p-4 transition-colors hover:border-border/80"
            >
              <input
                type="checkbox"
                checked={prefs.data?.[item.key] ?? true}
                onChange={(e) => handleToggle(item.key, e.target.checked)}
                disabled={updatePrefs.isPending}
                className="mt-0.5 h-4 w-4 shrink-0 rounded border-input accent-primary disabled:opacity-50"
              />
              <div className="min-w-0">
                <p className="text-[14px] font-medium text-foreground">
                  {item.label}
                </p>
                <p className="mt-0.5 text-[13px] text-muted-foreground">
                  {item.description}
                </p>
              </div>
            </label>
          ))}
        </div>
      </section>
    </SettingsLayout>
  );
}
