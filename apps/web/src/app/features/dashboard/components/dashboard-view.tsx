// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect } from 'react';
import {
  ArrowRight,
  Briefcase,
  CheckCircle2,
  Circle,
  FileText,
  Loader2,
} from 'lucide-react';
import { Link } from '@tanstack/react-router';
import { useQueryClient } from '@tanstack/react-query';
import { PageHeader } from '@/app/components/page-layout';
import { useJobApplications } from '@/app/features/job';
import { STAGE_CONFIG } from '@/app/features/job/stages';
import { useProfile } from '@/app/features/profile';
import { useDashboard } from '../hooks/useDashboard';

const STAGES = ['saved', 'applied', 'interview', 'offer', 'rejected'] as const;

const STATUS_LABEL: Record<string, { label: string; className: string }> = {
  draft: { label: 'Draft', className: 'text-muted-foreground' },
  generating: { label: 'Generating', className: 'text-blue-600 dark:text-blue-400' },
  completed: { label: 'CV ready', className: 'text-emerald-700 dark:text-emerald-400' },
  failed: { label: 'Failed', className: 'text-destructive' },
};

const PANEL = 'rounded-xl border border-border bg-card p-5';
const SECONDARY =
  'inline-flex items-center gap-2 rounded-md border border-input px-3 py-2 text-[14px] font-medium text-foreground transition-colors hover:bg-muted';

/** The signed-in home page. */
export function DashboardView({ notice }: { notice?: React.ReactNode }) {
  const dashboard = useDashboard();
  const applications = useJobApplications();
  const profile = useProfile();
  const queryClient = useQueryClient();

  // Queries stay fresh for 5 minutes app-wide; opening the dashboard should
  // show what was just added or changed, so fetch again.
  useEffect(() => {
    void queryClient.invalidateQueries({ queryKey: ['job-applications'] });
    void queryClient.invalidateQueries({ queryKey: ['dashboard'] });
  }, [queryClient]);

  if (dashboard.isLoading || applications.isLoading || profile.isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  const counts = dashboard.data;
  const items = applications.data ?? [];
  // Newest activity first; the card scrolls through the rest.
  const recent = [...items].sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at));
  const firstName = profile.data?.name?.trim().split(/\s+/)[0];

  const profileParts = [
    { label: 'Name', done: !!profile.data?.name, to: '/profile' },
    { label: 'Professional summary', done: !!profile.data?.professional_summary, to: '/profile' },
    { label: 'Experience', done: !!counts?.experience_count, count: counts?.experience_count, to: '/experience' },
    { label: 'Accomplishments', done: !!counts?.accomplishment_count, count: counts?.accomplishment_count, to: '/accomplishments' },
    { label: 'Skills', done: !!counts?.skill_count, count: counts?.skill_count, to: '/skills' },
    { label: 'Education', done: !!counts?.education_count, count: counts?.education_count, to: '/education' },
  ] as const;
  const done = profileParts.filter((p) => p.done).length;
  const hasCareerData = !!counts && counts.experience_count > 0;

  return (
    <div>
      <PageHeader
        title={firstName ? `Welcome back, ${firstName}` : 'Dashboard'}
        description="Your applications and career profile at a glance."
      />
      {notice}

      {(dashboard.error || applications.error) && (
        <div
          className="mt-6 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Some dashboard data failed to load. Please try again later.
        </div>
      )}

      {items.length > 0 && (
        <ul className="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5" aria-label="Applications by stage">
          {STAGES.map((stage) => (
            <li key={stage} className={`rounded-xl border p-4 ${STAGE_CONFIG[stage]?.chip}`}>
              <p className="text-[28px] font-semibold leading-none tabular-nums">
                {items.filter((a) => a.application_stage === stage).length}
              </p>
              <p className="mt-2 text-[13px] font-medium">{STAGE_CONFIG[stage]?.label}</p>
            </li>
          ))}
        </ul>
      )}

      <div className="mt-4 grid items-start gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <section className={PANEL}>
          {items.length > 0 ? (
            <>
              <div className="flex items-center justify-between gap-3">
                <h2 className="text-[15px] font-semibold">Recent applications</h2>
                <Link to="/applications" className="inline-flex items-center gap-1 text-[13px] font-medium text-primary hover:underline">
                  View all {items.length}
                  <ArrowRight className="h-3.5 w-3.5" />
                </Link>
              </div>
              <ul
                className="-mx-2 mt-3 max-h-[420px] divide-y divide-border overflow-y-auto overscroll-contain px-2"
                tabIndex={0}
                aria-label="Recent applications, newest first"
              >
                {recent.map((item) => {
                  const status = STATUS_LABEL[item.status];
                  const stage = STAGE_CONFIG[item.application_stage ?? ''];
                  return (
                    <li key={item.id}>
                      <Link
                        to="/applications/$id"
                        params={{ id: item.id }}
                        className="-mx-2 flex items-center gap-3 rounded-md px-2 py-3 transition-colors hover:bg-muted"
                      >
                        <span className="rounded-md bg-primary/10 p-2 text-primary">
                          <FileText className="h-4 w-4" />
                        </span>
                        <span className="min-w-0 flex-1">
                          <span className="block truncate text-[14px] font-medium">
                            {item.job_title || 'Untitled position'}
                          </span>
                          <span className="block truncate text-[13px] text-muted-foreground">
                            {[item.company_name, new Date(item.updated_at).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })]
                              .filter(Boolean)
                              .join(' · ')}
                          </span>
                        </span>
                        {stage && (
                          <span className={`hidden rounded-full border px-2 py-0.5 text-[12px] font-medium sm:inline ${stage.chip}`}>
                            {stage.label}
                          </span>
                        )}
                        <span className={`shrink-0 text-[13px] font-medium ${status?.className ?? ''}`}>
                          {status?.label ?? item.status}
                        </span>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </>
          ) : (
            <>
              <h2 className="text-[15px] font-semibold">Create your first tailored CV</h2>
              <ol className="mt-4 space-y-4">
                {[
                  { title: 'Import your CV', body: 'Upload a PDF or Word file to fill your career database.', done: hasCareerData, to: '/import/cv-upload', action: 'Import CV' },
                  { title: 'Check your career profile', body: 'Add the roles, accomplishments and skills your old CV left out.', done: done === profileParts.length, to: '/experience', action: 'Review' },
                  { title: 'Paste a job listing', body: 'Get a CV and cover letter matched to it.', done: false, to: '/applications/new', action: 'New application' },
                ].map((step) => (
                  <li key={step.title} className="flex flex-wrap items-center gap-3">
                    {step.done ? (
                      <CheckCircle2 className="h-5 w-5 text-emerald-600" />
                    ) : (
                      <Circle className="h-5 w-5 text-muted-foreground" />
                    )}
                    <span className="min-w-0 flex-1">
                      <span className="block text-[14px] font-medium">{step.title}</span>
                      <span className="block text-[13px] text-muted-foreground">{step.body}</span>
                    </span>
                    <Link to={step.to} className={SECONDARY}>
                      {step.action}
                    </Link>
                  </li>
                ))}
              </ol>
            </>
          )}
        </section>

        <div>
          <section className={PANEL}>
            <div className="flex items-center justify-between">
              <h2 className="flex items-center gap-2 text-[15px] font-semibold">
                <Briefcase className="h-4 w-4 text-primary" />
                Career profile
              </h2>
              <span className="text-[13px] text-muted-foreground tabular-nums">
                {done} of {profileParts.length}
              </span>
            </div>
            <div className="mt-3 h-2 overflow-hidden rounded-full bg-muted">
              <div className="h-full rounded-full bg-emerald-500" style={{ width: `${(done / profileParts.length) * 100}%` }} />
            </div>
            <ul className="mt-3">
              {profileParts.map((part) => (
                <li key={part.label}>
                  <Link to={part.to} className="-mx-2 flex items-center gap-2 rounded-md px-2 py-1.5 text-[14px] transition-colors hover:bg-muted">
                    {part.done ? (
                      <CheckCircle2 className="h-4 w-4 text-emerald-600" />
                    ) : (
                      <Circle className="h-4 w-4 text-muted-foreground" />
                    )}
                    <span className="flex-1">{part.label}</span>
                    <span className="text-[13px] text-muted-foreground tabular-nums">
                      {'count' in part ? part.count : part.done ? '' : 'Add'}
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </section>
        </div>
      </div>
    </div>
  );
}
