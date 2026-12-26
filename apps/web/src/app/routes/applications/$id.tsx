// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { PageHeader } from '@/app/components/page-layout';
import { ConfirmDialog } from '@/app/components/confirm-dialog';
import {
  AlertCircle,
  Check,
  ChevronDown,
  Download,
  ExternalLink,
  FileText,
  LayoutTemplate,
  Loader2,
  Maximize2,
  MoreVertical,
  Pencil,
  Save,
  Sparkles,
  Trash2,
  X,
} from 'lucide-react';
import { toast } from 'sonner';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from '@tanstack/react-router';
import {
  useJobApplication,
  useUpdateJobApplication,
  useDeleteJobApplication,
  useGenerateCV,
  useGeneratedCV,
  useGenerateCoverLetter,
  useCoverLetter,
  useCVTemplates,
  useRenderCV,
  useDownloadCV,
  useThumbnailUrl,
  updateJobApplicationSchema,
} from '@/app/features/job';
import type { UpdateJobApplicationFormData } from '@/app/features/job';
import { useProfile } from '@/app/features/profile';
import { useExperiences } from '@/app/features/experience';
import { useSkills } from '@/app/features/skill';
import { useEducation } from '@/app/features/education';
import { GenerationProgress } from '@/app/components/generation-progress';
import { ExperienceLinkDetails } from '@/features/enterprise';
import { openLinksInNewTab } from '@/lib/open-links-in-new-tab';

/** Formats an ISO date string as "Jan 15, 2026 at 3:45 PM". */
function formatDateTime(dateStr: string): string {
  const date = new Date(dateStr);
  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  });
}

/**
 * Wraps rendered CV HTML with styles that show visible A4 page borders inside
 * the iframe so the preview matches the printed PDF output.
 */
function wrapWithPageBorder(html: string): string {
  const pageStyle = `<style>
    html {
      background: #e2e8f0;
      overflow-x: hidden;
    }
    body {
      box-shadow: 0 1px 4px rgba(0,0,0,0.15), 0 0 0 1px rgba(0,0,0,0.06);
    }
  </style>`;
  if (html.includes('</head>')) {
    return html.replace('</head>', pageStyle + '</head>');
  }
  return pageStyle + html;
}

// --- Application stage chip ---

type ApplicationStage =
  | 'none'
  | 'saved'
  | 'applied'
  | 'interview'
  | 'offer'
  | 'rejected';

const STAGES: {
  value: ApplicationStage;
  label: string;
  chip: string;
  dot: string;
}[] = [
  {
    value: 'none',
    label: 'No stage',
    chip: 'border-border bg-muted text-muted-foreground',
    dot: 'bg-muted-foreground/40',
  },
  {
    value: 'saved',
    label: 'Saved',
    chip: 'border-slate-200 bg-slate-100 text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300',
    dot: 'bg-slate-400',
  },
  {
    value: 'applied',
    label: 'Applied',
    chip: 'border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-800 dark:bg-blue-950 dark:text-blue-300',
    dot: 'bg-blue-500',
  },
  {
    value: 'interview',
    label: 'Interview',
    chip: 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-300',
    dot: 'bg-amber-500',
  },
  {
    value: 'offer',
    label: 'Offer',
    chip: 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-300',
    dot: 'bg-emerald-500',
  },
  {
    value: 'rejected',
    label: 'Rejected',
    chip: 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-800 dark:bg-rose-950 dark:text-rose-300',
    dot: 'bg-rose-500',
  },
];

/** Chip-styled dropdown for moving the application through its lifecycle. */
function StageChip({
  value,
  disabled,
  onChange,
  className,
}: {
  value: ApplicationStage;
  disabled?: boolean;
  onChange: (stage: ApplicationStage) => void;
  className?: string;
}) {
  const current =
    STAGES.find((s) => s.value === value) ??
    STAGES.find((s) => s.value === 'none')!;
  return (
    <span className={`relative inline-flex ${className ?? ''}`}>
      <select
        value={value}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value as ApplicationStage)}
        aria-label="Application stage"
        className={`appearance-none cursor-pointer rounded-full border py-1 pl-3 pr-7 text-[13px] font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-ring disabled:pointer-events-none disabled:opacity-50 ${current.chip}`}
      >
        {STAGES.map((s) => (
          <option key={s.value} value={s.value}>
            {s.label}
          </option>
        ))}
      </select>
      <ChevronDown className="pointer-events-none absolute right-2 top-1/2 h-3 w-3 -translate-y-1/2 opacity-60" />
    </span>
  );
}

// --- Overflow (kebab) menu ---

function KebabMenu({
  items,
  triggerClassName,
}: {
  items: { label: string; icon: React.ReactNode; onClick: () => void; destructive?: boolean }[];
  triggerClassName?: string;
}) {
  const [open, setOpen] = useState(false);
  return (
    <div className="relative">
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-label="More actions"
        aria-expanded={open}
        className={`rounded-md p-2 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring ${triggerClassName ?? ''}`}
      >
        <MoreVertical className="h-4 w-4" />
      </button>
      {open && (
        <>
          <div
            className="fixed inset-0 z-20"
            onClick={() => setOpen(false)}
            aria-hidden="true"
          />
          <div className="absolute right-0 top-full z-30 mt-1 w-52 overflow-hidden rounded-md border border-border bg-card py-1 shadow-lg">
            {items.map((item) => (
              <button
                key={item.label}
                type="button"
                onClick={() => {
                  setOpen(false);
                  item.onClick();
                }}
                className={`flex w-full items-center gap-2 px-3 py-2 text-left text-[14px] transition-colors hover:bg-muted ${
                  item.destructive ? 'text-destructive' : 'text-foreground'
                }`}
              >
                {item.icon}
                {item.label}
              </button>
            ))}
          </div>
        </>
      )}
    </div>
  );
}

// --- Progress stepper ---

/** Sticky horizontal progress stepper showing the application workflow.
 *  On mobile only the dots and the active step label are shown. */
function ApplicationStepper({
  hasDescription,
  isGenerating,
  hasCv,
  hasCoverLetter,
}: {
  hasDescription: boolean;
  isGenerating: boolean;
  hasCv: boolean;
  hasCoverLetter: boolean;
}) {
  const steps = [
    {
      label: 'Job Description',
      completed: hasDescription,
      active: !hasDescription,
    },
    {
      label: 'Generate CV',
      completed: hasCv,
      active: hasDescription && !hasCv,
    },
    {
      label: 'Cover Letter',
      completed: hasCoverLetter,
      active: hasCv && !hasCoverLetter,
    },
  ];

  return (
    <div className="mb-6 border-b border-border py-3 lg:sticky lg:top-0 lg:z-10 lg:bg-background/95 lg:backdrop-blur-sm">
      <div className="flex items-center">
        {steps.map((step, i) => (
          <div key={step.label} className="flex flex-1 items-center last:flex-none">
            {/* Step circle + label */}
            <div className="flex items-center gap-2">
              {step.completed ? (
                <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-emerald-500 dark:bg-emerald-400">
                  <Check className="h-3.5 w-3.5 text-white dark:text-emerald-950" />
                </div>
              ) : (step.active || (isGenerating && i === 1)) ? (
                <div className="relative flex h-6 w-6 shrink-0 items-center justify-center">
                  <div className="absolute h-6 w-6 animate-pulse rounded-full bg-ai/20" />
                  <div className="h-2.5 w-2.5 rounded-full bg-ai" />
                </div>
              ) : (
                <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border-2 border-muted-foreground/25">
                  <div className="h-1.5 w-1.5 rounded-full bg-muted-foreground/25" />
                </div>
              )}
              <span
                className={`text-[13px] font-medium ${
                  step.completed
                    ? 'text-emerald-600 dark:text-emerald-400'
                    : step.active || (isGenerating && i === 1)
                      ? 'text-foreground'
                      : 'text-muted-foreground'
                } ${step.active || (isGenerating && i === 1) ? '' : 'hidden sm:inline'}`}
              >
                {isGenerating && i === 1 ? 'Generating...' : step.label}
              </span>
            </div>
            {/* Connector line */}
            {i < steps.length - 1 && (
              <div
                className={`mx-3 h-px flex-1 ${
                  step.completed
                    ? 'bg-emerald-300 dark:bg-emerald-700'
                    : 'bg-border'
                }`}
              />
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

// --- Tabs ---

type TabId = 'cv' | 'cover-letter' | 'description' | 'details';

function TabBar({
  active,
  onChange,
}: {
  active: TabId;
  onChange: (tab: TabId) => void;
}) {
  const tabs: { id: TabId; label: string; mobileOnly?: boolean }[] = [
    { id: 'cv', label: 'CV' },
    { id: 'cover-letter', label: 'Cover Letter' },
    { id: 'description', label: 'Job Description' },
    { id: 'details', label: 'Details', mobileOnly: true },
  ];

  return (
    <div
      role="tablist"
      aria-label="Application sections"
      className="flex gap-1 rounded-lg border border-border bg-muted/50 p-1"
    >
      {tabs.map((t) => (
        <button
          key={t.id}
          role="tab"
          type="button"
          aria-selected={active === t.id}
          onClick={() => onChange(t.id)}
          className={`min-w-0 flex-[1_1_auto] rounded-md px-1 py-1.5 text-center text-[13px] font-medium leading-tight [overflow-wrap:anywhere] transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-ring sm:px-2 ${
            t.mobileOnly ? 'lg:hidden' : ''
          } ${
            active === t.id
              ? 'bg-sidebar-accent text-sidebar-accent-foreground'
              : 'text-muted-foreground hover:bg-sidebar-accent/60 hover:text-foreground'
          }`}
        >
          {t.label}
        </button>
      ))}
    </div>
  );
}

// --- Main page ---

interface JobApplicationView {
  id: string;
  job_url?: string;
  job_title?: string;
  company_name?: string;
  location?: string;
  job_description?: string;
  fetch_status: string;
  fetch_error?: string;
  status: string;
  application_stage?: ApplicationStage;
  created_at: string;
  updated_at: string;
}

export function ApplicationDetailPage() {
  const { id } = useParams({ strict: false }) as { id: string };
  const navigate = useNavigate();
  const jobApplication = useJobApplication(id);
  const updateJobApplication = useUpdateJobApplication();
  const updateStage = useUpdateJobApplication();
  const deleteJobApplication = useDeleteJobApplication();
  const generateCV = useGenerateCV();
  const generatedCV = useGeneratedCV(id, true);
  const generateCoverLetter = useGenerateCoverLetter();
  const coverLetter = useCoverLetter(id, true);
  const downloadCV = useDownloadCV();
  const templates = useCVTemplates();
  const renderCV = useRenderCV();
  const [templateOverride, setTemplateOverride] = useState<string | null>(
    null,
  );
  const profile = useProfile();
  const experiences = useExperiences();
  const skills = useSkills();
  const education = useEducation();
  const [jdRequestEdit, setJdRequestEdit] = useState(false);
  const [activeTab, setActiveTab] = useState<TabId>('cv');
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
  // True from the moment generation starts until the new CV row has been
  // fetched from the backend.  Keeps the old preview hidden during the gap
  // between the pipeline completing and the new data arriving.
  const [isLoadingNewCV, setIsLoadingNewCV] = useState(false);

  // Same pattern for the cover letter: keeps the old content hidden while the
  // new cover letter is being generated, then reveals the result once the
  // query cache has been updated with the fresh data.
  const [isLoadingNewCoverLetter, setIsLoadingNewCoverLetter] = useState(false);

  // Track whether we've seen 'generating' status so we can detect the
  // transition to 'completed' and fetch the CV data.  This lives in the
  // parent (not in GenerationProgress) because GenerationProgress unmounts
  // the moment isGenerating flips to false — before its own effect can fire.
  const hasSeenGenerating = useRef(false);
  const hasHandledCompletion = useRef(false);

  const job = jobApplication.data as JobApplicationView | undefined;

  if (job?.status === 'generating') {
    hasSeenGenerating.current = true;
  }

  // Detect when generation finishes and fetch the generated CV.
  // This MUST live in the parent because GenerationProgress unmounts
  // the instant isGenerating becomes false (before its own effect can fire).
  useEffect(() => {
    if (
      hasSeenGenerating.current &&
      !hasHandledCompletion.current &&
      job &&
      job.status !== 'generating' &&
      job.status !== 'draft'
    ) {
      hasHandledCompletion.current = true;

      (async () => {
        const result = await generatedCV.refetch();
        generateCV.reset();

        if (result.data) {
          setIsLoadingNewCV(false);
        } else {
          // Retry once after a short delay in case of eventual consistency.
          setTimeout(async () => {
            await generatedCV.refetch();
            setIsLoadingNewCV(false);
          }, 2000);
        }
      })();
    }
  }, [job?.status]); // eslint-disable-line react-hooks/exhaustive-deps

  // Auto-render if the stored CV row has no rendered HTML yet — e.g. after a
  // page refresh before the render endpoint was ever called.
  useEffect(() => {
    const cv = generatedCV.data as
      | { cv_html?: string | null; template_id?: string }
      | null
      | undefined;
    if (cv && !cv.cv_html && !renderCV.isPending) {
      const tpl =
        templateOverride ??
        (cv.template_id && cv.template_id !== 'default'
          ? cv.template_id
          : 'clean');
      renderCV.mutate({ jobId: id, templateId: tpl });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [generatedCV.data]);

  function startEditJobDetails() {
    setActiveTab('description');
    setJdRequestEdit(true);
  }

  async function saveJobDetails(data: UpdateJobApplicationFormData) {
    try {
      await updateJobApplication.mutateAsync({
        ...data,
        id,
        // Keep the current stage: PUT replaces the record, so always echo it
        // back to avoid blanking it on backends without partial updates.
        application_stage: job?.application_stage,
      });
      toast.success('Application updated successfully.');
    } catch (err) {
      toast.error((err as Error).message);
      throw err;
    }
  }

  function handleStageChange(stage: ApplicationStage) {
    if (!job) return;
    updateStage.mutate(
      {
        id,
        job_title: job.job_title ?? '',
        company_name: job.company_name ?? '',
        location: job.location ?? '',
        job_description: job.job_description ?? '',
        application_stage: stage,
      },
      {
        onSuccess: () => toast.success('Stage updated.'),
        onError: (err) => toast.error(err.message),
      },
    );
  }

  function startCVGeneration() {
    hasSeenGenerating.current = false;
    hasHandledCompletion.current = false;
    setIsLoadingNewCV(true);
    setTemplateOverride(null);
    setActiveTab('cv');
    generateCV.mutate({ jobId: id }, {
      onError: () => setIsLoadingNewCV(false),
    });
  }

  function startCoverLetterGeneration() {
    setIsLoadingNewCoverLetter(true);
    setActiveTab('cover-letter');
    generateCoverLetter.mutate(id, {
      onSuccess: async () => {
        // Wait for the query cache to be updated with fresh data
        // before revealing the new cover letter.
        await coverLetter.refetch();
        setIsLoadingNewCoverLetter(false);
      },
      onError: () => {
        setIsLoadingNewCoverLetter(false);
      },
    });
  }

  function handleDownloadCV() {
    downloadCV.mutate(
      { jobId: id },
      {
        onSuccess: (blobUrl) => {
          const link = document.createElement('a');
          link.href = blobUrl;
          link.download = `cv-${id.slice(0, 8)}.pdf`;
          document.body.appendChild(link);
          link.click();
          document.body.removeChild(link);
          URL.revokeObjectURL(blobUrl);
        },
        onError: (err) => toast.error(err.message),
      },
    );
  }

  if (jobApplication.isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (jobApplication.error) {
    return (
      <div>
        <PageHeader
          title="Job Application"
          backHref="/applications"
          backLabel="Back to applications"
        />
        <div
          className="mt-6 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {jobApplication.error.message}
        </div>
      </div>
    );
  }

  if (!job) {
    return null;
  }

  const hasFetchError = job.fetch_status === 'failed' && job.fetch_error;
  const hasDescription =
    job.job_description && job.job_description.trim().length > 0;
  const canGenerate =
    !!hasDescription &&
    (job.status === 'draft' ||
      job.status === 'failed' ||
      job.status === 'completed');
  const isGenerating =
    generateCV.isPending || job.status === 'generating';

  const cvData = generatedCV.data as
    | {
        id: string;
        cv_content: Record<string, unknown>;
        cv_html?: string | null;
        template_id: string;
        ai_model_used?: string;
        input_tokens: number;
        output_tokens: number;
        total_cost: string;
        generation_time_ms?: number;
        created_at: string;
      }
    | null
    | undefined;

  const stage = job.application_stage ?? 'none';

  const activeTemplate =
    templateOverride ??
    (cvData?.template_id && cvData.template_id !== 'default'
      ? cvData.template_id
      : 'clean');

  function handleTemplateChange(templateId: string) {
    if (templateId === activeTemplate) return;
    setTemplateOverride(templateId);
    renderCV.mutate({ jobId: id, templateId });
  }

  const showTemplates =
    activeTab === 'cv' && !!cvData && !isGenerating && !isLoadingNewCV;

  // Which CTA the mobile bottom bar shows.
  const mobileCta: { label: string; onClick: () => void; disabled?: boolean; icon: React.ReactNode; loading?: boolean } | null =
    !hasDescription
        ? {
            label: 'Add job description',
            onClick: startEditJobDetails,
            icon: <Pencil className="h-4 w-4" />,
          }
        : isGenerating || isLoadingNewCV
          ? {
              label: 'Generating…',
              onClick: () => {},
              disabled: true,
              loading: true,
              icon: <Loader2 className="h-4 w-4 animate-spin" />,
            }
          : cvData && !coverLetter.data
            ? {
                label: 'Generate Cover Letter',
                onClick: startCoverLetterGeneration,
                icon: <Sparkles className="h-4 w-4" />,
              }
            : cvData
              ? {
                  label: 'Download PDF',
                  onClick: handleDownloadCV,
                  disabled: downloadCV.isPending,
                  loading: downloadCV.isPending,
                  icon: downloadCV.isPending ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <Download className="h-4 w-4" />
                  ),
                }
              : {
                  label: 'Generate CV',
                  onClick: startCVGeneration,
                  icon: <Sparkles className="h-4 w-4" />,
                };

  return (
    <div className="pb-24 lg:pb-0">
      {/* Header */}
      <div className="flex items-start justify-between gap-3">
        <PageHeader
          className="min-w-0"
          title={job.job_title || 'Untitled Position'}
          description={
            job.company_name || job.location
              ? [job.company_name, job.location]
                  .filter(Boolean)
                  .join(' · ')
              : undefined
          }
          backHref="/applications"
          backLabel="Back to applications"
        />
        <div className="hidden shrink-0 items-center gap-2 lg:flex">
          {job.job_url && (
            <KebabMenu
              triggerClassName="border border-border bg-secondary shadow-sm hover:bg-secondary/75"
              items={[
                {
                  label: 'Open source URL',
                  icon: <ExternalLink className="h-3.5 w-3.5" />,
                  onClick: () =>
                    window.open(job.job_url, '_blank', 'noopener'),
                },
              ]}
            />
          )}
        </div>
      </div>

      {/* Progress stepper */}
      <ApplicationStepper
        hasDescription={!!hasDescription}
        isGenerating={isGenerating}
        hasCv={!!cvData}
        hasCoverLetter={!!coverLetter.data}
      />

      {/* Fetch error banner */}
      {hasFetchError && (
        <div
          className="mb-4 flex items-start gap-2 rounded-md border border-amber-200 bg-amber-50 px-4 py-3 text-[14px] text-amber-700 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-300"
          role="alert"
        >
          <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
          <div>
            <p className="font-medium">URL fetch failed</p>
            <p className="mt-0.5">{job.fetch_error}</p>
            <button
              type="button"
              onClick={startEditJobDetails}
              className="mt-1.5 text-[13px] font-medium underline underline-offset-2 transition-colors hover:text-amber-900 dark:hover:text-amber-200"
            >
              Paste the job description manually
            </button>
          </div>
        </div>
      )}

      {/* Two-column layout: details rail + tabbed workspace */}
      <div className="grid gap-6 lg:grid-cols-[280px_minmax(0,1fr)]">
        {/* Details rail — desktop only; mirrors into the mobile "Details" tab */}
        <aside className="relative hidden lg:block">
          <div className={showTemplates ? 'absolute inset-0' : 'h-full'}>
            <div className="sticky top-20 flex h-full max-h-[calc(100vh-5.5rem)] flex-col gap-4">
              <div className="shrink-0">
                <DetailsCard
                  job={job}
                  stage={stage}
                  stagePending={updateStage.isPending}
                  onStageChange={handleStageChange}
                  hasCoverLetter={!!coverLetter.data}
                  onDelete={() => setShowDeleteConfirm(true)}
                  cvVersion={generatedCV.dataUpdatedAt}
                />
              </div>
              {activeTab === 'cv' && (
                <div className="shrink-0">
                  <ProfileCompletenessWarning
                    profile={profile.data ?? null}
                    experienceCount={experiences.data?.length ?? null}
                    skillCount={skills.data?.length ?? null}
                    educationCount={education.data?.length ?? null}
                  />
                </div>
              )}
              {showTemplates && (
                <TemplateRailCard
                  templates={templates.data ?? []}
                  isLoading={templates.isLoading}
                  selected={activeTemplate}
                  pending={renderCV.isPending}
                  onSelect={handleTemplateChange}
                />
              )}
            </div>
          </div>
        </aside>

        {/* Workspace */}
        <main className="min-w-0 space-y-4">
          {/* Mobile: sticky control bar */}
          <div className="-mx-4 sticky top-0 z-20 flex items-center gap-2 border-b border-border bg-background/95 px-3 py-2 backdrop-blur-sm lg:static lg:mx-0 lg:border-0 lg:bg-transparent lg:p-0 lg:backdrop-blur-none">
            <div className="min-w-0 flex-1">
              <TabBar active={activeTab} onChange={setActiveTab} />
            </div>
          </div>

          {activeTab === 'cv' && (
            <>
              {/* Mobile: profile warnings belong next to the generate action */}
              <div className="lg:hidden">
                <ProfileCompletenessWarning
                  profile={profile.data ?? null}
                  experienceCount={experiences.data?.length ?? null}
                  skillCount={skills.data?.length ?? null}
                  educationCount={education.data?.length ?? null}
                />
              </div>

              {/* Generating state — step-by-step progress */}
              {(isGenerating || isLoadingNewCV) && (
                <GenerationProgress jobId={id} />
              )}

              {/* Generated CV result — hidden while generating / loading
                  so the stale preview doesn't linger on screen. */}
              {cvData && !isGenerating && !isLoadingNewCV && (
                <GeneratedCVSection
                  cvData={cvData}
                  jobId={id}
                  canGenerate={canGenerate}
                  isGenerating={isGenerating}
                  onRegenerate={startCVGeneration}
                  regenerateError={generateCV.error?.message}
                  templates={templates.data ?? []}
                  templatesLoading={templates.isLoading}
                  selectedTemplate={activeTemplate}
                  onTemplateChange={handleTemplateChange}
                  renderPending={renderCV.isPending}
                  renderError={renderCV.error}
                />
              )}

              {/* Empty state — ready to generate */}
              {canGenerate && !cvData && !isLoadingNewCV && !isGenerating && (
                <div className="rounded-lg border border-border bg-card p-8">
                  <div className="text-center">
                    <Sparkles className="mx-auto h-7 w-7 text-muted-foreground/50" />
                    <p className="mt-3 text-[15px] font-medium text-foreground">
                      Ready to generate a tailored CV
                    </p>
                    <p className="mx-auto mt-1 max-w-md text-[14px] text-muted-foreground">
                      The CV will be tailored to this position using your
                      profile, experience, skills, and education.
                    </p>
                  </div>

                  <p className="mt-4 text-center text-[13px] text-muted-foreground">
                    The number of accomplishments and experience details per job
                    can be configured in{' '}
                    <Link
                      to="/settings/cv-preferences"
                      className="font-medium text-primary hover:text-primary/80"
                    >
                      Settings &rsaquo; CV Generation
                    </Link>
                    .
                  </p>

                  <div className="mt-5 text-center">
                    <button
                      type="button"
                      onClick={startCVGeneration}
                      disabled={isGenerating}
                      className="inline-flex items-center gap-2 rounded-md bg-primary px-5 py-2.5 text-[15px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
                    >
                      <Sparkles className="h-4 w-4" />
                      Generate CV
                    </button>
                    {generateCV.error && (
                      <p className="mt-3 text-[14px] text-destructive">
                        {generateCV.error.message}
                      </p>
                    )}
                  </div>
                </div>
              )}
            </>
          )}

          {activeTab === 'cover-letter' && (
            <>
              {(isGenerating || isLoadingNewCV) && (
                <GenerationProgress jobId={id} />
              )}
              {cvData && !isGenerating && !isLoadingNewCV ? (
                <CoverLetterSection
                  jobId={id}
                  coverLetterData={coverLetter.data ?? null}
                  isGenerating={generateCoverLetter.isPending}
                  isLoadingNew={isLoadingNewCoverLetter}
                  onGenerate={startCoverLetterGeneration}
                  generateError={generateCoverLetter.error?.message}
                />
              ) : !isGenerating && !isLoadingNewCV ? (
                <div className="rounded-lg border border-dashed border-border bg-card/50 p-8 text-center">
                  <FileText className="mx-auto h-6 w-6 text-muted-foreground/40" />
                  <p className="mt-2 text-[14px] text-muted-foreground">
                    Generate the CV first — the cover letter builds on it.
                  </p>
                  {hasDescription && (
                    <button
                      type="button"
                      onClick={() => setActiveTab('cv')}
                      className="mt-2 text-[14px] font-medium text-primary transition-colors hover:text-primary/80"
                    >
                      Go to CV
                    </button>
                  )}
                </div>
              ) : null}
            </>
          )}

          {activeTab === 'description' && (
            <JobDescriptionCard
              job={job}
              onSave={saveJobDetails}
              saving={updateJobApplication.isPending}
              requestEdit={jdRequestEdit}
              onEditHandled={() => setJdRequestEdit(false)}
            />
          )}

          {/* Mobile-only details tab — mirrors the desktop rail */}
          {activeTab === 'details' && (
            <div className="space-y-4 lg:hidden">
              <DetailsCard
                job={job}
                stage={stage}
                stagePending={updateStage.isPending}
                onStageChange={handleStageChange}
                hasCoverLetter={!!coverLetter.data}
                cvVersion={generatedCV.dataUpdatedAt}
              />
              <div className="rounded-lg border border-border bg-card p-4">
                <button
                  type="button"
                  onClick={() => setShowDeleteConfirm(true)}
                  className="inline-flex items-center gap-2 text-[14px] font-medium text-destructive transition-colors hover:text-destructive/80"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                  Delete application
                </button>
              </div>
            </div>
          )}
        </main>
      </div>

      {/* Edit dialog */}

      {/* Delete confirmation */}
      <ConfirmDialog
        open={showDeleteConfirm}
        onOpenChange={setShowDeleteConfirm}
        title="Delete this application?"
        description="The generated CV and cover letter for this application will also be permanently removed. This cannot be undone."
        confirmLabel="Delete"
        destructive
        onConfirm={() => {
          deleteJobApplication.mutate(id, {
            onSuccess: () => {
              toast.success('Application deleted.');
              navigate({ to: '/applications' });
            },
            onError: (err) => toast.error(err.message),
          });
        }}
      />

      {/* Mobile sticky action bar */}
      {mobileCta && (
        <div className="fixed inset-x-0 bottom-0 z-30 border-t border-border bg-background/95 p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] backdrop-blur-sm lg:hidden">
          <button
            type="button"
            onClick={mobileCta.onClick}
            disabled={mobileCta.disabled}
            className="inline-flex w-full items-center justify-center gap-2 rounded-md bg-primary px-4 py-3 text-[15px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
          >
            {mobileCta.icon}
            {mobileCta.label}
          </button>
        </div>
      )}
    </div>
  );
}

// --- Details card (desktop rail / mobile details tab) ---

function DetailsCard({
  job,
  stage,
  stagePending,
  onStageChange,
  hasCoverLetter,
  onDelete,
  cvVersion,
}: {
  job: JobApplicationView;
  stage: ApplicationStage;
  stagePending: boolean;
  onStageChange: (stage: ApplicationStage) => void;
  hasCoverLetter: boolean;
  /** Desktop-only: renders a delete action in the card header. */
  onDelete?: () => void;
  /** Changes when the generated CV is re-fetched, so the link list follows it. */
  cvVersion: string | number;
}) {
  return (
    <div className="rounded-lg border border-border bg-card">
      <div className="flex items-center justify-between gap-2 border-b border-border px-4 py-3">
        <h3 className="text-[13px] font-semibold uppercase tracking-wide text-muted-foreground">
          Details
        </h3>
        {onDelete && (
          <button
            type="button"
            onClick={onDelete}
            className="inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-[13px] font-medium text-destructive transition-colors hover:bg-destructive/10 focus:outline-none focus:ring-2 focus:ring-destructive"
          >
            <Trash2 className="h-3.5 w-3.5" />
            Delete
          </button>
        )}
      </div>
      <dl className="divide-y divide-border text-[14px]">
        <div className="flex items-center justify-between gap-3 px-4 py-2.5">
          <dt className="text-muted-foreground">Stage</dt>
          <dd>
            <StageChip value={stage} disabled={stagePending} onChange={onStageChange} />
          </dd>
        </div>
        <div className="flex items-center justify-between gap-3 px-4 py-2.5">
          <dt className="text-muted-foreground">Pipeline</dt>
          <dd className="font-medium capitalize text-foreground">
            {job.status}
          </dd>
        </div>
        <div className="flex items-center justify-between gap-3 px-4 py-2.5">
          <dt className="text-muted-foreground">Cover letter</dt>
          <dd className="font-medium text-foreground">
            {hasCoverLetter ? 'Generated' : '—'}
          </dd>
        </div>
        <div className="flex items-center justify-between gap-3 px-4 py-2.5">
          <dt className="shrink-0 text-muted-foreground">Created</dt>
          <dd className="truncate tabular-nums text-foreground">
            {formatDateTime(job.created_at)}
          </dd>
        </div>
        <div className="flex items-center justify-between gap-3 px-4 py-2.5">
          <dt className="shrink-0 text-muted-foreground">Updated</dt>
          <dd className="truncate tabular-nums text-foreground">
            {formatDateTime(job.updated_at)}
          </dd>
        </div>
        {job.job_url && (
          <div className="px-4 py-2.5">
            <dt className="text-muted-foreground">Source</dt>
            <dd className="mt-1">
              <a
                href={job.job_url}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex max-w-full items-center gap-1 text-[14px] text-primary transition-colors hover:text-primary/80"
              >
                <span className="truncate">{job.job_url}</span>
                <ExternalLink className="h-3 w-3 shrink-0" />
              </a>
            </dd>
          </div>
        )}
      </dl>
      {/* Enterprise: per-application full experience links. */}
      {ExperienceLinkDetails && (
        <ExperienceLinkDetails jobId={job.id} cvVersion={cvVersion} />
      )}
    </div>
  );
}

// --- Job description card with inline editing ---

const inputClass =
  'block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring';

/** Mobile-friendly action button sizing: full-width, 44px touch target on
 *  small screens; compact inline buttons from sm up. */
const actionButtonBase =
  'inline-flex min-h-[44px] w-full items-center justify-center gap-2 rounded-md px-4 text-[15px] font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 sm:h-9 sm:w-auto sm:px-3.5 sm:text-[14px]';

/** Shared header for the application workspace cards. */
function PreviewSectionHeader({
  icon,
  title,
  actions,
}: {
  icon: React.ReactNode;
  title: string;
  actions?: React.ReactNode;
}) {
  return (
    <div className="flex flex-col items-start gap-3 border-b border-border p-4 sm:flex-row sm:items-center sm:justify-between">
      <div className="flex min-w-0 items-center gap-2">
        {icon}
        <h3 className="text-[15px] font-semibold text-foreground">{title}</h3>
      </div>
      {actions && <div className="flex w-full flex-wrap items-center gap-2 sm:w-auto sm:justify-end">{actions}</div>}
    </div>
  );
}

/** Common action-button styling used in preview section headers. */
const previewActionButtonClass =
  'inline-flex items-center gap-1.5 rounded-md border border-border px-3 py-1.5 text-[13px] font-medium text-foreground transition-colors hover:bg-accent disabled:pointer-events-none disabled:opacity-50';

function JobDescriptionCard({
  job,
  onSave,
  saving,
  requestEdit,
  onEditHandled,
}: {
  job: JobApplicationView;
  onSave: (data: UpdateJobApplicationFormData) => Promise<void>;
  saving: boolean;
  requestEdit: boolean;
  onEditHandled: () => void;
}) {
  const [editing, setEditing] = useState(false);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const descriptionRef = useRef<HTMLDivElement>(null);
  const [descriptionHeight, setDescriptionHeight] = useState(120);
  const [formData, setFormData] = useState<UpdateJobApplicationFormData>({
    job_title: '',
    company_name: '',
    location: '',
    job_description: '',
  });
  const [fieldErrors, setFieldErrors] = useState<
    Partial<Record<keyof UpdateJobApplicationFormData, string>>
  >({});

  const description = job.job_description ?? '';

  function beginEdit() {
    setFormData({
      job_title: job.job_title ?? '',
      company_name: job.company_name ?? '',
      location: job.location ?? '',
      job_description: job.job_description ?? '',
    });
    setFieldErrors({});
    setEditing(true);
  }

  // External requests (fetch-error banner, mobile CTA) open the editor.
  useEffect(() => {
    if (requestEdit) {
      beginEdit();
      onEditHandled();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [requestEdit]);

  useEffect(() => {
    if (editing) textareaRef.current?.focus();
  }, [editing]);

  useLayoutEffect(() => {
    const container = descriptionRef.current;
    if (!container) return;
    const updateHeight = () => {
      const main = document.getElementById('main-content');
      const content = main?.firstElementChild;
      const label = container.querySelector('label');
      if (!main || !(content instanceof HTMLElement) || !label) return;

      const contentPadding = parseFloat(getComputedStyle(content).paddingBottom) || 0;
      const labelMargin = parseFloat(getComputedStyle(label).marginBottom) || 0;
      const top = label.getBoundingClientRect().bottom + labelMargin + main.scrollTop;
      const mobilePadding = window.innerWidth < 1024 ? 96 : 0;
      const bottom = main.getBoundingClientRect().bottom - contentPadding - mobilePadding - 34;
      const minimumHeight = mobilePadding ? Math.max(320, window.innerHeight * 0.45) : 120;
      setDescriptionHeight(Math.max(minimumHeight, Math.floor(bottom - top)));
    };
    updateHeight();
    window.addEventListener('resize', updateHeight);
    const observer = new ResizeObserver(updateHeight);
    if (container.parentElement) observer.observe(container.parentElement);
    const main = document.getElementById('main-content');
    if (main) observer.observe(main);
    return () => {
      window.removeEventListener('resize', updateHeight);
      observer.disconnect();
    };
  }, []);

  function handleChange(
    field: keyof UpdateJobApplicationFormData,
    value: string,
  ) {
    setFormData((prev) => ({ ...prev, [field]: value }));
    if (fieldErrors[field]) {
      setFieldErrors((prev) => ({ ...prev, [field]: undefined }));
    }
  }

  async function handleSaveClick() {
    const result = updateJobApplicationSchema.safeParse(formData);
    if (!result.success) {
      const errors: Partial<
        Record<keyof UpdateJobApplicationFormData, string>
      > = {};
      for (const issue of result.error.issues) {
        const field = issue.path[0] as keyof UpdateJobApplicationFormData;
        if (!errors[field]) {
          errors[field] = issue.message;
        }
      }
      setFieldErrors(errors);
      return;
    }
    try {
      await onSave(result.data);
      setEditing(false);
    } catch {
      // Keep the editor open; the toast is raised by the caller.
    }
  }

  const displayClass =
    'block w-full rounded-md border border-border bg-background px-3 py-2 text-[15px] leading-relaxed text-foreground';

  const jdFields = [
    { field: 'job_title' as const, label: 'Job Title', placeholder: 'Job Title' },
    { field: 'company_name' as const, label: 'Company', placeholder: 'Company' },
    { field: 'location' as const, label: 'Location', placeholder: 'Location' },
  ];

  return (
    <div className="rounded-lg border border-border bg-card">
      <PreviewSectionHeader
        icon={<FileText className="h-4 w-4 text-muted-foreground" />}
        title="Job Description"
        actions={
          editing ? (
            <>
              <button
                type="button"
                onClick={() => setEditing(false)}
                disabled={saving}
                className={previewActionButtonClass}
              >
                Cancel
              </button>
              <button
                type="button"
                onClick={handleSaveClick}
                disabled={saving}
                className={`${previewActionButtonClass} border-primary bg-primary text-primary-foreground hover:bg-primary/90`}
              >
                {saving ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <Save className="h-3.5 w-3.5" />
                )}
                Save
              </button>
            </>
          ) : (
            <button
              type="button"
              onClick={beginEdit}
              className={previewActionButtonClass}
            >
              <Pencil className="h-3.5 w-3.5" />
              Edit
            </button>
          )
        }
      />

      <div className="p-4">
        <div className="grid gap-3 sm:grid-cols-3">
        {jdFields.map(({ field, label, placeholder }) => (
          <div key={field}>
            <label
              htmlFor={`jd-${field}`}
              className="mb-1.5 block text-[13px] font-medium text-muted-foreground"
            >
              {label}
            </label>
            {editing ? (
              <input
                id={`jd-${field}`}
                type="text"
                value={formData[field]}
                onChange={(e) => handleChange(field, e.target.value)}
                className={inputClass}
                placeholder={placeholder}
              />
            ) : (
              <div
                id={`jd-${field}`}
                className={`${displayClass} ${
                  job[field] ? '' : 'text-muted-foreground'
                }`}
              >
                {job[field] || '—'}
              </div>
            )}
            {fieldErrors[field] && (
              <p className="mt-1 text-[13px] text-destructive">
                {fieldErrors[field]}
              </p>
            )}
          </div>
        ))}
      </div>

      <div ref={descriptionRef} className="mt-3">
        <label
          htmlFor="jd-description"
          className="mb-1.5 block text-[13px] font-medium text-muted-foreground"
        >
          Description
        </label>
        {editing ? (
          <textarea
            id="jd-description"
            ref={textareaRef}
            value={formData.job_description}
            onChange={(e) => handleChange('job_description', e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Escape') setEditing(false);
            }}
            style={{ height: descriptionHeight }}
            className="block w-full resize-none overflow-y-auto rounded-md border border-input bg-background px-3 py-2 text-[15px] leading-relaxed whitespace-pre-wrap text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
            placeholder="Paste the full job description here..."
          />
        ) : description ? (
          <div
            id="jd-description"
            tabIndex={0}
            style={{ maxHeight: descriptionHeight }}
            className={`${displayClass} overflow-y-auto whitespace-pre-wrap`}
          >
            {description}
          </div>
        ) : (
          <div
            id="jd-description"
            className={`${displayClass} italic text-muted-foreground`}
          >
            No job description yet. Click Edit to paste one.
          </div>
        )}
        {fieldErrors.job_description && (
          <p className="mt-1 text-[13px] text-destructive">
            {fieldErrors.job_description}
          </p>
        )}
        </div>
      </div>
    </div>
  );
}

// --- Profile completeness warning (single combined card) ---

interface ProfileCompletenessWarningProps {
  profile: {
    name?: string;
    phone?: string;
    address?: string;
    linkedin_url?: string;
    github_url?: string;
  } | null;
  experienceCount: number | null;
  skillCount: number | null;
  educationCount: number | null;
}

function ProfileCompletenessWarning({
  profile,
  experienceCount,
  skillCount,
  educationCount,
}: ProfileCompletenessWarningProps) {
  // Don't render until we have enough data to check.
  if (!profile && experienceCount === null && skillCount === null && educationCount === null) {
    return null;
  }

  const missing: { label: string; link: string }[] = [];

  if (profile && !profile.name) {
    missing.push({ label: 'Name (Profile)', link: '/profile' });
  }
  if (experienceCount !== null && experienceCount === 0) {
    missing.push({ label: 'Work experience', link: '/experience' });
  }
  if (skillCount !== null && skillCount === 0) {
    missing.push({ label: 'Skills', link: '/skills' });
  }
  if (educationCount !== null && educationCount === 0) {
    missing.push({ label: 'Education', link: '/education' });
  }

  // Optional contact fields — shown as softer recommendations.
  const recommended: { label: string; link: string }[] = [];

  if (profile) {
    if (!profile.phone) {
      recommended.push({ label: 'Phone number', link: '/profile' });
    }
    if (!profile.address) {
      recommended.push({ label: 'Address', link: '/profile' });
    }
    if (!profile.linkedin_url) {
      recommended.push({ label: 'LinkedIn URL', link: '/profile' });
    }
    if (!profile.github_url) {
      recommended.push({ label: 'GitHub URL', link: '/profile' });
    }
  }

  if (missing.length === 0 && recommended.length === 0) {
    return null;
  }

  return (
    <div
      className="rounded-lg border border-amber-200 bg-amber-50 p-4 text-amber-700 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-300"
      role="alert"
    >
      <div className="flex items-start gap-2">
        <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
        <div className="min-w-0 text-[13px]">
          <p className="font-medium">Before you generate</p>
          {missing.length > 0 && (
            <>
              <p className="mt-1">
                Your CV will be missing information. Please fill in:
              </p>
              <ul className="mt-1 space-y-0.5">
                {missing.map((item) => (
                  <li key={item.label}>
                    <Link
                      to={item.link}
                      className="font-medium underline underline-offset-2 transition-colors hover:text-amber-900 dark:hover:text-amber-200"
                    >
                      {item.label}
                    </Link>
                  </li>
                ))}
              </ul>
            </>
          )}
          {recommended.length > 0 && (
            <>
              <p className={`mt-2 ${missing.length > 0 ? 'border-t border-amber-200/60 pt-2 dark:border-amber-800/60' : ''}`}>
                Recommended for a stronger CV:
              </p>
              <ul className="mt-1 space-y-0.5">
                {recommended.map((item) => (
                  <li key={item.label}>
                    <Link
                      to={item.link}
                      className="underline underline-offset-2 transition-colors hover:text-amber-900 dark:hover:text-amber-200"
                    >
                      {item.label}
                    </Link>
                  </li>
                ))}
              </ul>
            </>
          )}
        </div>
      </div>
    </div>
  );
}

// --- Generated CV Section with template picker, preview, and download ---

interface GeneratedCVData {
  id: string;
  cv_content: Record<string, unknown>;
  cv_html?: string | null;
  template_id: string;
  ai_model_used?: string;
  input_tokens: number;
  output_tokens: number;
  total_cost: string;
  generation_time_ms?: number;
  created_at: string;
}

interface GeneratedCVSectionProps {
  cvData: GeneratedCVData;
  jobId: string;
  canGenerate: boolean;
  isGenerating: boolean;
  onRegenerate: () => void;
  regenerateError?: string;
  templates: { id: string; name: string }[];
  templatesLoading: boolean;
  selectedTemplate: string;
  onTemplateChange: (templateId: string) => void;
  renderPending: boolean;
  renderError: Error | null;
}

/** Single thumbnail button; fixed width in the mobile strip, fluid in the rail. */
function TemplateOption({
  id,
  name,
  selected,
  disabled,
  onSelect,
  widthPx,
}: {
  id: string;
  name: string;
  selected: boolean;
  disabled: boolean;
  onSelect: () => void;
  widthPx?: number;
}) {
  const { data: thumbnailUrl } = useThumbnailUrl(id);
  const widthStyle = widthPx ? { width: `${widthPx}px` } : { width: '100%' };
  return (
    <button
      type="button"
      onClick={onSelect}
      disabled={disabled}
      aria-pressed={selected}
      className={`group shrink-0 focus:outline-none ${
        disabled ? 'pointer-events-none opacity-50' : ''
      }`}
    >
      <div
        className={`overflow-hidden rounded border bg-white transition-all ${
          selected
            ? 'border-primary ring-2 ring-ring'
            : 'border-border group-hover:border-foreground/30'
        }`}
        style={{ ...widthStyle, aspectRatio: '1 / 1.414' }}
      >
        {thumbnailUrl ? (
          <img
            src={thumbnailUrl}
            alt={name}
            className="h-full w-full origin-top object-cover object-top"
          />
        ) : (
          <div className="flex h-full w-full items-center justify-center bg-muted/50">
            <FileText className="h-4 w-4 text-muted-foreground/40" />
          </div>
        )}
      </div>
      <p
        className={`mt-1 truncate text-center text-[11px] ${
          selected ? 'font-medium text-foreground' : 'text-muted-foreground'
        }`}
        style={widthStyle}
        title={name}
      >
        {name}
      </p>
    </button>
  );
}

/** Desktop rail card: vertical grid of larger template thumbnails. */
function TemplateRailCard({
  templates,
  isLoading,
  selected,
  pending,
  onSelect,
}: {
  templates: { id: string; name: string }[];
  isLoading: boolean;
  selected: string;
  pending: boolean;
  onSelect: (id: string) => void;
}) {
  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg border border-border bg-card">
      <div className="flex shrink-0 items-center justify-between border-b border-border px-4 py-3">
        <h3 className="text-[13px] font-semibold uppercase tracking-wide text-muted-foreground">
          Template
        </h3>
        {pending && (
          <Loader2 className="h-3.5 w-3.5 animate-spin text-muted-foreground" />
        )}
      </div>
      {/* Scrolls independently on desktop; card height matches the viewport. */}
      <div className="grid min-h-0 flex-1 grid-cols-2 content-start gap-3 overflow-y-auto p-4">
        {isLoading ? (
          <span className="col-span-2 text-[13px] text-muted-foreground">
            Loading templates...
          </span>
        ) : (
          templates.map((t) => (
            <TemplateOption
              key={t.id}
              id={t.id}
              name={t.name}
              selected={t.id === selected}
              disabled={pending}
              onSelect={() => onSelect(t.id)}
            />
          ))
        )}
      </div>
    </div>
  );
}

/** A4 page width in CSS pixels (210mm at 96dpi). */
const A4_WIDTH_PX = 794;

/**
 * Scaled document frame for the CV preview. Renders the document at its true
 * A4 width and scales it down with a CSS transform so it always fits the
 * container width — no horizontal scrollbar. Vertical scrolling happens
 * inside the iframe.
 */
function CVPreviewFrame({
  html,
  className,
}: {
  html: string;
  className?: string;
}) {
  const wrapperRef = useRef<HTMLDivElement>(null);
  const iframeRef = useRef<HTMLIFrameElement>(null);
  const [containerWidth, setContainerWidth] = useState(0);
  /** Rendered page width of the document — measured on load; templates are
   *  210mm but margins/borders can push the real content past 794px. */
  const [pageWidth, setPageWidth] = useState(A4_WIDTH_PX);

  useEffect(() => {
    const el = wrapperRef.current;
    if (!el) return;
    const update = () => setContainerWidth(el.clientWidth);
    update();
    const observer = new ResizeObserver(update);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  function handleFrameLoad() {
    try {
      const doc = iframeRef.current?.contentDocument;
      if (!doc) return;
      // Links in the CV open in a new tab instead of replacing the preview.
      openLinksInNewTab(doc);
      const measured = Math.max(
        doc.documentElement?.scrollWidth ?? 0,
        doc.body?.scrollWidth ?? 0,
        A4_WIDTH_PX,
      );
      setPageWidth(measured);
    } catch {
      // Cross-origin guard: keep the A4 default.
    }
  }

  const iframeWidth = Math.max(pageWidth, containerWidth || 0);
  const scale =
    containerWidth > 0 ? Math.min(1, containerWidth / iframeWidth) : 1;

  return (
    <div
      ref={wrapperRef}
      className={`overflow-hidden bg-[#e2e8f0] ${className ?? ''}`}
    >
      {containerWidth > 0 && (
        <iframe
          ref={iframeRef}
          onLoad={handleFrameLoad}
          srcDoc={html}
          title="CV Preview"
          sandbox="allow-same-origin"
          className="block"
          style={{
            width: `${iframeWidth}px`,
            height: `calc(100% / ${scale})`,
            transform: `scale(${scale})`,
            transformOrigin: 'top left',
            border: 'none',
          }}
        />
      )}
    </div>
  );
}

/** Full-screen document viewer overlay for the CV preview. */
function PreviewOverlay({
  html,
  onClose,
}: {
  html: string;
  onClose: () => void;
}) {
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') onClose();
    }
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  return (
    <div
      className="fixed inset-0 z-50 flex flex-col bg-black/70"
      role="dialog"
      aria-modal="true"
      aria-label="CV full preview"
      onClick={onClose}
    >
      <div className="flex items-center justify-between px-4 py-3">
        <span className="text-[14px] font-medium text-white/90">
          CV Preview
        </span>
        <button
          type="button"
          onClick={onClose}
          aria-label="Close preview"
          className="rounded-md bg-white/10 p-2 text-white transition-colors hover:bg-white/20 focus:outline-none focus:ring-2 focus:ring-white/50"
        >
          <X className="h-4 w-4" />
        </button>
      </div>
      <div
        className="mx-auto mb-4 w-full max-w-3xl flex-1 overflow-hidden rounded-md bg-white"
        onClick={(e) => e.stopPropagation()}
      >
        <CVPreviewFrame html={html} className="h-full w-full" />
      </div>
    </div>
  );
}

function GeneratedCVSection({
  cvData,
  jobId,
  canGenerate,
  isGenerating,
  onRegenerate,
  regenerateError,
  templates,
  templatesLoading,
  selectedTemplate,
  onTemplateChange,
  renderPending,
  renderError,
}: GeneratedCVSectionProps) {
  const downloadCV = useDownloadCV();
  const [showJSON, setShowJSON] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);

  function handleDownload() {
    downloadCV.mutate(
      { jobId },
      {
        onSuccess: (blobUrl) => {
          const link = document.createElement('a');
          link.href = blobUrl;
          link.download = `cv-${jobId.slice(0, 8)}.pdf`;
          document.body.appendChild(link);
          link.click();
          document.body.removeChild(link);
          URL.revokeObjectURL(blobUrl);
        },
      },
    );
  }

  // The HTML to display: from the stored cv_html.
  const rawHTML = cvData.cv_html ?? null;

  // Wrap with page-border styles so the preview matches the printed output.
  const displayHTML = rawHTML ? wrapWithPageBorder(rawHTML) : null;

  return (
    <div className="rounded-lg border border-border bg-card">
      {/* Template header + actions */}
      <PreviewSectionHeader
        icon={<LayoutTemplate className="h-4 w-4 text-muted-foreground" />}
        title="Template"
        actions={
          <>
            {renderPending && (
              <Loader2 className="h-3.5 w-3.5 animate-spin text-muted-foreground" />
            )}
            {/* Toggle JSON view */}
            <button
              type="button"
              onClick={() => setShowJSON(!showJSON)}
              className={previewActionButtonClass}
            >
              {showJSON ? 'Preview' : 'JSON'}
            </button>

            {/* Download PDF */}
            <button
              type="button"
              onClick={() => handleDownload()}
              disabled={!displayHTML || downloadCV.isPending}
              className={previewActionButtonClass}
            >
              {downloadCV.isPending ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Download className="h-3.5 w-3.5" />
              )}
              PDF
            </button>

            {/* Regenerate */}
            {canGenerate && (
              <button
                type="button"
                onClick={onRegenerate}
                disabled={isGenerating}
                className={previewActionButtonClass}
              >
                <Sparkles className="h-3.5 w-3.5" />
                Regenerate
              </button>
            )}
          </>
        }
      />

      {/* Scrollable template thumbnails — mobile only; desktop uses the rail */}
      {!showJSON && (
        <div className="flex gap-3 overflow-x-auto border-b border-border px-4 pb-3 lg:hidden">
          {templatesLoading ? (
            <span className="text-[13px] text-muted-foreground">
              Loading templates...
            </span>
          ) : (
            templates.map((t) => (
              <TemplateOption
                key={t.id}
                id={t.id}
                name={t.name}
                selected={t.id === selectedTemplate}
                disabled={renderPending}
                onSelect={() => onTemplateChange(t.id)}
                widthPx={84}
              />
            ))
          )}
        </div>
      )}

      {/* Error states */}
      {renderError && (
        <div className="border-b border-destructive/20 bg-destructive/5 px-4 py-2 text-[13px] text-destructive">
          Render failed: {renderError.message}
        </div>
      )}
      {downloadCV.error && (
        <div className="border-b border-destructive/20 bg-destructive/5 px-4 py-2 text-[13px] text-destructive">
          Download failed: {downloadCV.error.message}
        </div>
      )}
      {regenerateError && (
        <div className="border-b border-destructive/20 bg-destructive/5 px-4 py-2 text-[13px] text-destructive">
          Regenerate failed: {regenerateError}
        </div>
      )}

      {/* CV Preview or JSON */}
      <div className="p-4">
        {showJSON ? (
          <pre className="max-h-[60vh] overflow-auto rounded-md bg-muted/50 p-4 text-[14px] leading-relaxed text-foreground">
            {JSON.stringify(cvData.cv_content, null, 2)}
          </pre>
        ) : displayHTML ? (
          <div className="relative">
            <CVPreviewFrame
              html={displayHTML}
              className="h-[65vh] rounded-md border border-border"
            />
            <button
              type="button"
              onClick={() => setFullscreen(true)}
              className="absolute right-2 top-2 rounded-md border border-border bg-background/90 p-1.5 text-muted-foreground shadow-sm backdrop-blur-sm transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
              aria-label="Open full-screen preview"
            >
              <Maximize2 className="h-3.5 w-3.5" />
            </button>
          </div>
        ) : renderPending ? (
          <div className="flex items-center justify-center py-12">
            <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
            <span className="ml-2 text-[14px] text-muted-foreground">
              Rendering preview...
            </span>
          </div>
        ) : (
          <div className="py-8 text-center text-[14px] text-muted-foreground">
            Select a template above to render the CV preview.
          </div>
        )}
      </div>

      {fullscreen && displayHTML && (
        <PreviewOverlay
          html={displayHTML}
          onClose={() => setFullscreen(false)}
        />
      )}
    </div>
  );
}

// --- Cover Letter Section ---

interface CoverLetterSectionProps {
  jobId: string;
  coverLetterData: {
    job_application_id: string;
    content: string;
    model_used?: string;
    input_tokens?: number;
    output_tokens?: number;
  } | null;
  isGenerating: boolean;
  /** True while waiting for the fresh cover letter data after generation. */
  isLoadingNew: boolean;
  onGenerate: () => void;
  generateError?: string;
}

function CoverLetterSection({
  coverLetterData,
  isGenerating,
  isLoadingNew,
  onGenerate,
  generateError,
}: CoverLetterSectionProps) {
  // Whether the cover letter content is expanded.  Defaults to true so the
  // cover letter is visible as soon as data exists (including after generation).
  const [showPreview, setShowPreview] = useState(true);
  const [copied, setCopied] = useState(false);

  // The cover letter content is "ready" when we have data and are not in the
  // middle of generating or waiting for the fresh data to arrive — exactly the
  // same gate the CV section uses with `cvData && !isGenerating && !isLoadingNewCV`.
  const showResult = !!coverLetterData && !isGenerating && !isLoadingNew;

  function handleCopy() {
    if (coverLetterData?.content) {
      navigator.clipboard.writeText(coverLetterData.content);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  }

  return (
    <div className="rounded-lg border border-border bg-card">
      <PreviewSectionHeader
        icon={<FileText className="h-4 w-4 text-muted-foreground" />}
        title="Cover Letter"
        actions={
          showResult ? (
            <>
              <button
                type="button"
                onClick={handleCopy}
                className={previewActionButtonClass}
              >
                {copied ? (
                  <>
                    <Check className="h-3.5 w-3.5 text-green-500" />
                    Copied!
                  </>
                ) : (
                  'Copy'
                )}
              </button>
              <button
                type="button"
                onClick={() => setShowPreview(!showPreview)}
                className={previewActionButtonClass}
              >
                {showPreview ? 'Hide' : 'Preview'}
              </button>
              <button
                type="button"
                onClick={onGenerate}
                className={previewActionButtonClass}
              >
                <Sparkles className="h-3.5 w-3.5" />
                <span className="hidden sm:inline">Regenerate</span>
                <span className="sm:hidden">New</span>
              </button>
            </>
          ) : undefined
        }
      />

      <div className="p-4">
        {!coverLetterData && !isGenerating && !isLoadingNew && (
          <div className="text-center">
            <FileText className="mx-auto h-6 w-6 text-muted-foreground/50" />
            <p className="mt-2 text-[15px] text-muted-foreground">
              Generate a tailored cover letter for this application.
            </p>
            <button
              type="button"
              onClick={onGenerate}
              className="mt-3 inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-[15px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
            >
              <Sparkles className="h-4 w-4" />
              Generate Cover Letter
            </button>
            {generateError && (
              <p className="mt-3 text-[14px] text-destructive">
                {generateError}
              </p>
            )}
          </div>
        )}

        {(isGenerating || isLoadingNew) && (
          <div className="flex items-center justify-center py-8">
            <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
            <span className="ml-2 text-[14px] text-muted-foreground">
              Generating cover letter...
            </span>
          </div>
        )}

        {showResult && (
          <div className="space-y-4">
            {/* Stats */}
            {coverLetterData.model_used && (
              <div className="flex flex-wrap gap-3 text-[13px] text-muted-foreground">
                <span>Model: {coverLetterData.model_used}</span>
                {coverLetterData.input_tokens != null && (
                  <span>
                    Tokens: {coverLetterData.input_tokens?.toLocaleString()}{' '}
                    in / {coverLetterData.output_tokens?.toLocaleString()} out
                  </span>
                )}
              </div>
            )}

            {/* Cover letter content */}
            {showPreview && (
              <div className="max-h-[60vh] overflow-auto whitespace-pre-wrap rounded-md border border-border bg-background p-4 text-[15px] leading-relaxed text-foreground">
                {coverLetterData.content}
              </div>
            )}

            {generateError && (
              <span className="text-[13px] text-destructive">
                {generateError}
              </span>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
