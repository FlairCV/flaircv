// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { Loader2, Save } from 'lucide-react';
import { toast } from 'sonner';
import { useEffect, useState } from 'react';
import { SettingsLayout } from '@/app/components/settings-layout';
import {
  useCVPreferences,
  useUpdateCVPreferences,
} from '@/app/features/settings/hooks/useCVPreferences';

export function CVPreferencesSettingsPage() {
  const preferences = useCVPreferences();
  const updatePreferences = useUpdateCVPreferences();

  const [maxAccomplishments, setMaxAccomplishments] = useState(5);
  const [maxExperienceDetails, setMaxExperienceDetails] = useState(14);

  // Sync form with loaded data.
  useEffect(() => {
    if (preferences.data) {
      setMaxAccomplishments(preferences.data.max_accomplishments || 5);
      setMaxExperienceDetails(preferences.data.max_experience_details || 14);
    }
  }, [preferences.data]);

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();

    updatePreferences.mutate(
      {
        max_accomplishments: maxAccomplishments,
        max_experience_details: maxExperienceDetails,
      },
      {
        onSuccess: () => {
          toast.success('Preferences saved.');
        },
      },
    );
  }

  return (
    <SettingsLayout>
      <div>
        <h2 className="text-[18px] font-semibold tracking-tight text-foreground">
          CV Generation
        </h2>
        <p className="mt-1 text-[14px] text-muted-foreground">
          Set default limits for how many accomplishments and experience details
          are included when generating a CV. You can override these per
          application.
        </p>

        {updatePreferences.error && (
          <div
            className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
            role="alert"
          >
            {updatePreferences.error.message}
          </div>
        )}

        {preferences.isLoading ? (
          <div className="mt-8 flex items-center justify-center py-12">
            <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="mt-6 max-w-md space-y-5">
            <div>
              <label
                htmlFor="max-accomplishments"
                className="mb-1.5 block text-[14px] font-medium text-foreground"
              >
                Max Accomplishments
              </label>
              <input
                id="max-accomplishments"
                type="text"
                inputMode="numeric"
                pattern="[0-9]*"
                value={maxAccomplishments}
                onChange={(e) => {
                  const v = parseInt(e.target.value);
                  if (!isNaN(v)) setMaxAccomplishments(Math.max(1, Math.min(20, v)));
                  else if (e.target.value === '') setMaxAccomplishments(1);
                }}
                className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] tabular-nums text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
              />
              <p className="mt-1 text-[13px] text-muted-foreground">
                Number of accomplishments selected per CV (default: 5).
              </p>
            </div>

            <div>
              <label
                htmlFor="max-experience-details"
                className="mb-1.5 block text-[14px] font-medium text-foreground"
              >
                Max Experience Details per Job
              </label>
              <input
                id="max-experience-details"
                type="text"
                inputMode="numeric"
                pattern="[0-9]*"
                value={maxExperienceDetails}
                onChange={(e) => {
                  const v = parseInt(e.target.value);
                  if (!isNaN(v)) setMaxExperienceDetails(Math.max(1, Math.min(30, v)));
                  else if (e.target.value === '') setMaxExperienceDetails(1);
                }}
                className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] tabular-nums text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
              />
              <p className="mt-1 text-[13px] text-muted-foreground">
                Number of detail lines kept per work experience (default: 14).
              </p>
            </div>

            <div className="pt-2">
              <button
                type="submit"
                disabled={updatePreferences.isPending}
                className="inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-[15px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
              >
                {updatePreferences.isPending ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <Save className="h-4 w-4" />
                )}
                Save Preferences
              </button>
            </div>
          </form>
        )}
      </div>
    </SettingsLayout>
  );
}
