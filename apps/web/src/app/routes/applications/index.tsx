// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import {
  AlertCircle,
  ArrowRight,
  Calendar,
  CheckCircle2,
  Clock,
  FileText,
  Loader2,
  Plus,
  XCircle,
} from 'lucide-react';
import { InlineDeleteConfirm } from '@/app/components/inline-delete-confirm';
import { PageHeader } from '@/app/components/page-layout';
import { useState } from 'react';
import { Link } from '@tanstack/react-router';
import {
  useJobApplications,
  useDeleteJobApplication,
} from '@/app/features/job';
import { STAGE_CONFIG } from '@/app/features/job/stages';

type JobApplication = {
  id: string;
  job_url?: string;
  job_title?: string;
  company_name?: string;
  location?: string;
  job_description?: string;
  fetch_status: string;
  fetch_error?: string;
  status: string;
  application_stage?: string;
  has_cover_letter?: boolean;
  created_at: string;
  updated_at: string;
};

type StatusFilter = '' | 'draft' | 'generating' | 'completed' | 'failed';

const STATUS_OPTIONS: { value: StatusFilter; label: string }[] = [
  { value: '', label: 'All statuses' },
  { value: 'draft', label: 'Draft' },
  { value: 'generating', label: 'Generating' },
  { value: 'completed', label: 'Completed' },
  { value: 'failed', label: 'Failed' },
];

/** Returns a human-friendly label and style for the workflow status. */
function statusConfig(status: string) {
  switch (status) {
    case 'draft':
      return {
        label: 'Draft',
        icon: Clock,
        className:
          'border-border bg-muted/50 text-muted-foreground',
      };
    case 'generating':
      return {
        label: 'Generating',
        icon: Loader2,
        className:
          'border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-800 dark:bg-blue-950 dark:text-blue-300',
      };
    case 'completed':
      return {
        label: 'Completed',
        icon: CheckCircle2,
        className:
          'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-300',
      };
    case 'failed':
      return {
        label: 'Failed',
        icon: XCircle,
        className:
          'border-destructive/30 bg-destructive/5 text-destructive',
      };
    default:
      return {
        label: status,
        icon: Clock,
        className:
          'border-border bg-muted/50 text-muted-foreground',
      };
  }
}



/** Formats an ISO date string as "Jan 15, 2026". */
function formatDate(dateStr: string): string {
  const date = new Date(dateStr);
  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  });
}

export function ApplicationsPage() {
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('');
  const jobApplications = useJobApplications({
    status: statusFilter || undefined,
  });
  const deleteJobApplication = useDeleteJobApplication();
  const [deletingId, setDeletingId] = useState<string | null>(null);

  function handleDelete(id: string) {
    setDeletingId(id);
    deleteJobApplication.mutate(id, {
      onSuccess: () => setDeletingId(null),
      onError: () => setDeletingId(null),
    });
  }

  if (jobApplications.isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (jobApplications.error) {
    return (
      <div>
        <PageHeader title="Job Applications" />
        <div
          className="mt-6 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Failed to load job applications. Please try again later.
        </div>
      </div>
    );
  }

  const items = (jobApplications.data ?? []) as JobApplication[];

  return (
    <div>
      <PageHeader
        title="Job Applications"
        description="Track your job applications and generate tailored CVs."
      >
        <Link
          to="/applications/new"
          className="inline-flex items-center gap-2 rounded-md bg-primary px-3 py-2 text-[14px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
        >
          <Plus className="h-4 w-4" />
          New Application
        </Link>
      </PageHeader>

      {/* Filters */}
      <div className="mt-4 flex items-center gap-3">
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value as StatusFilter)}
          className="rounded-md border border-input bg-background px-3 py-2 text-[14px] text-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
          aria-label="Filter by status"
        >
          {STATUS_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
        <div className="flex items-center gap-1.5 text-[13px] text-muted-foreground">
          <Calendar className="h-3.5 w-3.5" />
          <span>Sorted by most recent</span>
        </div>
      </div>

      {deleteJobApplication.error && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {deleteJobApplication.error.message}
        </div>
      )}

      {items.length === 0 ? (
        <div className="mt-6 rounded-lg border border-dashed border-border p-12 text-center">
          <FileText className="mx-auto h-8 w-8 text-muted-foreground/50" />
          <p className="mt-3 text-[15px] text-muted-foreground">
            {statusFilter
              ? 'No applications match this filter.'
              : 'No job applications yet. Paste a job URL or description to get started.'}
          </p>
          {!statusFilter && (
            <Link
              to="/applications/new"
              className="mt-3 inline-flex items-center gap-1.5 text-[14px] font-medium text-primary transition-colors hover:text-primary/80"
            >
              <Plus className="h-3.5 w-3.5" />
              Create your first application
            </Link>
          )}
        </div>
      ) : (
        <div className="mt-4 space-y-3">
          {items.map((item) => {
            const config = statusConfig(item.status);
            const StatusIcon = config.icon;
            const stageConfig =
              item.application_stage && item.application_stage !== 'none'
                ? STAGE_CONFIG[item.application_stage]
                : undefined;
            const hasFetchError =
              item.fetch_status === 'failed' && item.fetch_error;

            return (
              <Link
                key={item.id}
                to="/applications/$id"
                params={{ id: item.id }}
                className="group block rounded-lg border border-border bg-card p-4 transition-colors hover:border-border/80"
              >
                <div className="flex items-start justify-between gap-4">
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <h3 className="truncate text-[15px] font-semibold text-foreground">
                        {item.job_title || 'Untitled Position'}
                      </h3>
                      <span
                        className={`inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-[12px] font-medium ${config.className}`}
                      >
                        <StatusIcon
                          className={`h-3 w-3 ${item.status === 'generating' ? 'animate-spin' : ''}`}
                        />
                        {config.label}
                      </span>
                      {stageConfig && (
                        <span
                          className={`inline-flex shrink-0 items-center gap-1.5 rounded-full border px-2 py-0.5 text-[12px] font-medium ${stageConfig.chip}`}
                        >
                          <span
                            className={`h-1.5 w-1.5 rounded-full ${stageConfig.dot}`}
                          />
                          {stageConfig.label}
                        </span>
                      )}
                      {item.has_cover_letter && (
                        <span className="inline-flex shrink-0 items-center gap-1 rounded-full border border-border px-2 py-0.5 text-[12px] font-medium text-muted-foreground">
                          <FileText className="h-2.5 w-2.5" />
                          Cover Letter
                        </span>
                      )}
                    </div>

                    {item.company_name && (
                      <p className="mt-0.5 text-[14px] text-muted-foreground">
                        {item.company_name}
                        {item.location ? ` · ${item.location}` : ''}
                      </p>
                    )}

                    {!item.company_name && item.location && (
                      <p className="mt-0.5 text-[14px] text-muted-foreground">
                        {item.location}
                      </p>
                    )}

                    {hasFetchError && (
                      <div className="mt-1.5 flex items-center gap-1 text-[13px] text-amber-600 dark:text-amber-400">
                        <AlertCircle className="h-3 w-3 shrink-0" />
                        <span className="truncate">
                          URL fetch failed — paste the description manually
                        </span>
                      </div>
                    )}

                    <p className="mt-1 text-[13px] tabular-nums text-muted-foreground/70">
                      {formatDate(item.created_at)}
                    </p>
                  </div>

                  <div className="flex shrink-0 items-center gap-0.5">
                    <span className="rounded-md p-1.5 text-muted-foreground">
                      <ArrowRight className="h-3.5 w-3.5" />
                    </span>
                    <span
                      onClick={(e) => {
                        e.preventDefault();
                        e.stopPropagation();
                      }}
                    >
                      <InlineDeleteConfirm
                        onConfirm={() => handleDelete(item.id)}
                        isDeleting={deletingId === item.id}
                        ariaLabel={`Delete ${item.job_title || 'application'}`}
                      />
                    </span>
                  </div>
                </div>
              </Link>
            );
          })}
        </div>
      )}
    </div>
  );
}
