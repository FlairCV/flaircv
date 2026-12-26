// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { PageHeader } from '@/app/components/page-layout';
import {
  AlertCircle,
  CheckCircle2,
  Globe,
  Loader2,
  Save,
  Type,
} from 'lucide-react';
import { useState } from 'react';
import { Link, useNavigate } from '@tanstack/react-router';
import {
  useCreateJobApplication,
  createJobApplicationSchema,
} from '@/app/features/job';
import type { CreateJobApplicationFormData } from '@/app/features/job';

type InputMode = 'url' | 'paste';

export function NewApplicationPage() {
  const createJobApplication = useCreateJobApplication();
  const navigate = useNavigate();

  const [inputMode, setInputMode] = useState<InputMode>('url');
  const [formData, setFormData] = useState<CreateJobApplicationFormData>({
    job_url: '',
    job_title: '',
    company_name: '',
    location: '',
    job_description: '',
  });
  const [fieldErrors, setFieldErrors] = useState<
    Partial<Record<keyof CreateJobApplicationFormData, string>>
  >({});
  const [fetchWarning, setFetchWarning] = useState<string | null>(null);

  function handleChange(
    field: keyof CreateJobApplicationFormData,
    value: string,
  ) {
    setFormData((prev) => ({ ...prev, [field]: value }));
    if (fieldErrors[field]) {
      setFieldErrors((prev) => ({ ...prev, [field]: undefined }));
    }
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setFieldErrors({});
    setFetchWarning(null);

    const result = createJobApplicationSchema.safeParse(formData);
    if (!result.success) {
      const errors: Partial<
        Record<keyof CreateJobApplicationFormData, string>
      > = {};
      for (const issue of result.error.issues) {
        const field = issue.path[0] as keyof CreateJobApplicationFormData;
        if (!errors[field]) {
          errors[field] = issue.message;
        }
      }
      setFieldErrors(errors);
      return;
    }

    createJobApplication.mutate(result.data, {
      onSuccess: (data) => {
        // If the URL fetch failed, show the detail page so the user can paste manually.
        if (data.fetch_status === 'failed') {
          setFetchWarning(
            data.fetch_error ??
              'Could not fetch the URL. You can paste the job description manually.',
          );
          navigate({ to: '/applications/$id', params: { id: data.id } });
        } else {
          navigate({ to: '/applications/$id', params: { id: data.id } });
        }
      },
    });
  }

  const isPending = createJobApplication.isPending;

  return (
    <div>
      <PageHeader
        title="New Application"
        description="Provide a job posting URL or paste the description directly."
        backHref="/applications"
        backLabel="Back to applications"
      />

      {/* Input mode tabs */}
      <div className="mt-6 flex gap-1 rounded-lg border border-border bg-muted/30 p-1">
        <button
          type="button"
          onClick={() => setInputMode('url')}
          className={`inline-flex flex-1 items-center justify-center gap-2 rounded-md px-3 py-2 text-[14px] font-medium transition-colors ${
            inputMode === 'url'
              ? 'bg-background text-foreground shadow-sm'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Globe className="h-4 w-4" />
          Paste URL
        </button>
        <button
          type="button"
          onClick={() => setInputMode('paste')}
          className={`inline-flex flex-1 items-center justify-center gap-2 rounded-md px-3 py-2 text-[14px] font-medium transition-colors ${
            inputMode === 'paste'
              ? 'bg-background text-foreground shadow-sm'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <Type className="h-4 w-4" />
          Paste Text
        </button>
      </div>

      {/* Error from mutation */}
      {createJobApplication.error && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {createJobApplication.error.message}
        </div>
      )}

      {/* Fetch warning */}
      {fetchWarning && (
        <div
          className="mt-4 flex items-center gap-2 rounded-md border border-amber-200 bg-amber-50 px-4 py-3 text-[14px] text-amber-700 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-300"
          role="alert"
        >
          <AlertCircle className="h-4 w-4 shrink-0" />
          {fetchWarning}
        </div>
      )}

      {/* Form */}
      <form className="mt-4" onSubmit={handleSubmit} noValidate>
        <div className="rounded-lg border border-border bg-card p-6">
          {/* URL input (shown only in URL mode) */}
          {inputMode === 'url' && (
            <div>
              <label
                htmlFor="job-url"
                className="mb-1.5 block text-[14px] font-medium text-foreground"
              >
                Job Posting URL
              </label>
              <input
                id="job-url"
                type="url"
                value={formData.job_url}
                onChange={(e) => handleChange('job_url', e.target.value)}
                className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                placeholder="https://example.com/careers/software-engineer"
                aria-invalid={!!fieldErrors.job_url}
                aria-describedby={
                  fieldErrors.job_url ? 'job-url-error' : 'job-url-help'
                }
              />
              {fieldErrors.job_url ? (
                <p
                  id="job-url-error"
                  className="mt-1 text-[13px] text-destructive"
                >
                  {fieldErrors.job_url}
                </p>
              ) : (
                <p
                  id="job-url-help"
                  className="mt-1 text-[13px] text-muted-foreground"
                >
                  We&apos;ll try to extract the job description. If it fails,
                  you can paste it manually.
                </p>
              )}
            </div>
          )}

          {/* Paste input (shown only in paste mode) */}
          {inputMode === 'paste' && (
            <div>
              <label
                htmlFor="job-description"
                className="mb-1.5 block text-[14px] font-medium text-foreground"
              >
                Job Description
              </label>
              <textarea
                id="job-description"
                rows={10}
                value={formData.job_description}
                onChange={(e) =>
                  handleChange('job_description', e.target.value)
                }
                className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                placeholder="Paste the full job description here..."
                aria-invalid={!!fieldErrors.job_description}
                aria-describedby={
                  fieldErrors.job_description
                    ? 'job-description-error'
                    : undefined
                }
              />
              {fieldErrors.job_description && (
                <p
                  id="job-description-error"
                  className="mt-1 text-[13px] text-destructive"
                >
                  {fieldErrors.job_description}
                </p>
              )}
            </div>
          )}

          {/* Optional fields */}
          <div className="mt-6 border-t border-border pt-6">
            <p className="mb-4 text-[14px] font-medium text-muted-foreground">
              Optional details (can be filled later)
            </p>
            <div className="grid gap-4 sm:grid-cols-3">
              <div>
                <label
                  htmlFor="job-title"
                  className="mb-1.5 block text-[14px] font-medium text-foreground"
                >
                  Job Title
                </label>
                <input
                  id="job-title"
                  type="text"
                  value={formData.job_title}
                  onChange={(e) => handleChange('job_title', e.target.value)}
                  className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  placeholder="Software Engineer"
                />
              </div>
              <div>
                <label
                  htmlFor="company-name"
                  className="mb-1.5 block text-[14px] font-medium text-foreground"
                >
                  Company
                </label>
                <input
                  id="company-name"
                  type="text"
                  value={formData.company_name}
                  onChange={(e) => handleChange('company_name', e.target.value)}
                  className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  placeholder="Acme Corp"
                />
              </div>
              <div>
                <label
                  htmlFor="job-location"
                  className="mb-1.5 block text-[14px] font-medium text-foreground"
                >
                  Location
                </label>
                <input
                  id="job-location"
                  type="text"
                  value={formData.location}
                  onChange={(e) => handleChange('location', e.target.value)}
                  className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  placeholder="Remote / San Francisco, CA"
                />
              </div>
            </div>
          </div>
        </div>

        {/* Submit */}
        <div className="mt-4 flex items-center gap-3">
          <button
            type="submit"
            disabled={isPending}
            className="inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-[15px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
          >
            {isPending ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <Save className="h-4 w-4" />
            )}
            {inputMode === 'url' ? 'Fetch & Create' : 'Create Application'}
          </button>
          <Link
            to="/applications"
            className="rounded-md px-4 py-2 text-[15px] font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
          >
            Cancel
          </Link>
        </div>
      </form>
    </div>
  );
}
