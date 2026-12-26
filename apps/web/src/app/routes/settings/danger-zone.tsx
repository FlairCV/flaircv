// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useState } from 'react';
import { CheckCircle2, ShieldAlert } from 'lucide-react';
import { SettingsLayout } from '@/app/components/settings-layout';
import { InlineDeleteConfirm } from '@/app/components/inline-delete-confirm';
import { AccountDeletion } from '@/features/enterprise';
import {
  useAccountDeletionStatus,
  useRequestAccountDeletion,
} from '@/app/features/account';
import { useAuthStore } from '@/app/stores/auth-store';

export function DangerZoneSettingsPage() {
  // If the enterprise AccountDeletion component is available, render it.
  if (AccountDeletion) {
    return (
      <SettingsLayout>
        <h2 className="text-[18px] font-semibold text-foreground">Danger Zone</h2>
        <p className="mt-1 text-[14px] text-muted-foreground">
          Irreversible account actions
        </p>

        <div className="mt-6">
          <AccountDeletion />
        </div>
      </SettingsLayout>
    );
  }

  // OSS fallback — simple delete account UI without grace period.
  return <OSSAccountDeletion />;
}

/** OSS edition: simple account deletion without grace period. */
function OSSAccountDeletion() {
  const [deleted, setDeleted] = useState(false);
  const [secondsLeft, setSecondsLeft] = useState(5);
  const { data: status, isLoading } = useAccountDeletionStatus(!deleted);
  const requestDeletion = useRequestAccountDeletion();
  const logout = useAuthStore((s) => s.logout);

  useEffect(() => {
    if (!deleted) return;

    const interval = window.setInterval(() => {
      setSecondsLeft((prev) => (prev > 0 ? prev - 1 : 0));
    }, 1000);

    const timeout = window.setTimeout(() => {
      logout();
      window.location.assign('/');
    }, 5000);

    return () => {
      window.clearInterval(interval);
      window.clearTimeout(timeout);
    };
  }, [deleted, logout]);

  if (deleted) {
    return (
      <SettingsLayout>
        <h2 className="text-[18px] font-semibold text-foreground">Danger Zone</h2>
        <p className="mt-1 text-[14px] text-muted-foreground">
          Irreversible account actions
        </p>

        <div className="mt-6 rounded-lg border border-emerald-300/40 bg-emerald-50 p-6">
          <div className="flex items-start gap-3">
            <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-emerald-100">
              <CheckCircle2 className="h-4 w-4 text-emerald-700" />
            </div>
            <div className="flex-1">
              <h3 className="text-sm font-semibold text-foreground">Account deleted</h3>
              <p className="mt-1 text-xs text-muted-foreground">
                Your account and associated data were removed successfully.
              </p>
              <p className="mt-2 text-xs text-muted-foreground">
                Redirecting to the landing page in{' '}
                <span className="font-medium text-foreground">{secondsLeft}s</span>...
              </p>
            </div>
          </div>
        </div>
      </SettingsLayout>
    );
  }

  return (
    <SettingsLayout>
      <h2 className="text-[18px] font-semibold text-foreground">Danger Zone</h2>
      <p className="mt-1 text-[14px] text-muted-foreground">
        Irreversible account actions
      </p>

      <div className="mt-6 rounded-lg border border-destructive/30 bg-card p-6">
        <div className="flex items-start gap-3">
          <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-destructive/10">
            <ShieldAlert className="h-4 w-4 text-destructive" />
          </div>
          <div className="flex-1">
            <h3 className="text-sm font-semibold text-foreground">
              Delete Account
            </h3>
            <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
              Permanently delete your account and all associated data. This
              action is immediate and cannot be undone.
            </p>

            {!status?.deletion_pending && (
              <div className="mt-4 flex items-center gap-2">
                <InlineDeleteConfirm
                  onConfirm={() =>
                    requestDeletion.mutate(undefined, {
                      onSuccess: () => {
                        setDeleted(true);
                        setSecondsLeft(5);
                      },
                    })
                  }
                  isDeleting={requestDeletion.isPending || isLoading}
                  ariaLabel="Delete my account"
                />
              </div>
            )}

            {requestDeletion.isError && (
              <p className="mt-2 text-xs text-destructive">
                {requestDeletion.error instanceof Error
                  ? requestDeletion.error.message
                  : 'Failed to delete account'}
              </p>
            )}
          </div>
        </div>
      </div>
    </SettingsLayout>
  );
}
