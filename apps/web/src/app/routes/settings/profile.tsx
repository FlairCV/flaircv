// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { Loader2 } from 'lucide-react';
import { SettingsLayout } from '@/app/components/settings-layout';
import { useProfile } from '@/app/features/profile';
import { useVersionInfo } from '@/app/features/settings/hooks/useVersionInfo';

export function ProfileSettingsPage() {
  const profile = useProfile();
  const version = useVersionInfo();

  if (profile.isLoading) {
    return (
      <SettingsLayout>
        <div className="flex items-center justify-center py-24">
          <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
        </div>
      </SettingsLayout>
    );
  }

  if (profile.error) {
    return (
      <SettingsLayout>
        <div
          className="rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Failed to load profile. Please try again later.
        </div>
      </SettingsLayout>
    );
  }

  return (
    <SettingsLayout>
      <h2 className="text-[18px] font-semibold text-foreground">Account</h2>
      <p className="mt-1 text-[14px] text-muted-foreground">
        Account details and settings.
      </p>

      {profile.data && (
        <section className="mt-6">
          <div>
            <p className="text-[14px] font-medium text-muted-foreground">
              Email
            </p>
            <p className="mt-0.5 text-[15px] font-mono text-foreground">
              {profile.data.email}
            </p>
          </div>
        </section>
      )}

      {/* Version info */}
      <section className="mt-10">
        <h2 className="text-[18px] font-semibold text-foreground">About</h2>
        <p className="mt-1 text-[14px] text-muted-foreground">
          Build and version information.
        </p>

        <div className="mt-4 rounded-md border border-border bg-muted/30 px-4 py-3">
          {version.isLoading ? (
            <div className="flex items-center gap-2 text-[13px] text-muted-foreground">
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
              Loading version info...
            </div>
          ) : version.error ? (
            <p className="text-[13px] text-muted-foreground">
              Version info unavailable.
            </p>
          ) : version.data ? (
            <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-1.5 text-[13px]">
              <dt className="text-muted-foreground">Version</dt>
              <dd className="font-mono text-foreground">
                {version.data.app}
              </dd>

              <dt className="text-muted-foreground">Edition</dt>
              <dd className="text-foreground capitalize">
                {version.data.edition === 'oss'
                  ? 'Community (OSS)'
                  : 'Enterprise'}
              </dd>

              <dt className="text-muted-foreground">API</dt>
              <dd className="font-mono text-foreground">
                {version.data.api}
              </dd>

              {version.data.commit !== 'unknown' && (
                <>
                  <dt className="text-muted-foreground">Commit</dt>
                  <dd className="font-mono text-foreground">
                    {version.data.commit}
                  </dd>
                </>
              )}
            </dl>
          ) : null}
        </div>
      </section>
    </SettingsLayout>
  );
}
