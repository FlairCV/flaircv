// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import {
  AlertTriangle,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  FileCode2,
  Loader2,
  Pencil,
  Plus,
  RotateCcw,
  Save,
  X,
} from 'lucide-react';
import { toast } from 'sonner';
import { InlineDeleteConfirm } from '@/app/components/inline-delete-confirm';
import { PageHeader } from '@/app/components/page-layout';
import { useAuthConfig } from '@/app/features/auth/hooks/useAuthConfig';
import { useEffect, useState } from 'react';
import {
  useActiveTemplateDetail,
  useActiveTemplates,
  useCreateCustomTemplate,
  useCustomTemplates,
  useDeleteCustomTemplate,
  useSetActiveTemplate,
  useUpdateCustomTemplate,
} from '@/app/features/prompt';
import { useTemplateSyncStatus } from '@/app/features/settings/hooks/useTemplateSyncStatus';

type PipelineStep =
  | 'parse_job'
  | 'research_company'
  | 'select_accomplishments'
  | 'select_experience_details'
  | 'cover_letter'
  | 'suggest_accomplishments'
  | 'suggest_experience_details'
  | 'polish_experience_detail'
  | 'suggest_accomplishment_tags'
  | 'parse_cv_upload'
  | 'polish_accomplishment'
  | 'polish_experience'
  | 'polish_profile_summary'
  | 'suggest_skills'
  | 'grammar_check_custom_section'
  | 'recover_accomplishments'
  | 'polish_custom_section_entry'
  | 'polish_education';

const PIPELINE_STEPS: {
  step: PipelineStep;
  label: string;
  description: string;
}[] = [
  {
    step: 'parse_job',
    label: 'Parse Job Description',
    description:
      'Extracts title, requirements, skills, and responsibilities from raw job text.',
  },
  {
    step: 'research_company',
    label: 'Research Company',
    description:
      'Extracts company context and culture indicators from the job posting.',
  },
  {
    step: 'select_accomplishments',
    label: 'Select Accomplishments',
    description:
      'Matches your accomplishments to job requirements by relevance.',
  },
  {
    step: 'select_experience_details',
    label: 'Select Experience Details',
    description:
      'Selects the most relevant detail lines from a work experience for the target role.',
  },
  {
    step: 'cover_letter',
    label: 'Cover Letter',
    description:
      'Generates a cover letter connecting your experience to the role.',
  },
  {
    step: 'suggest_accomplishments',
    label: 'Suggest Accomplishments',
    description:
      'Suggests new accomplishments you could add based on a target role.',
  },
  {
    step: 'suggest_experience_details',
    label: 'Suggest Experience Details',
    description:
      'Suggests what-you-did detail lines for a work experience based on job title and company.',
  },
  {
    step: 'polish_experience_detail',
    label: 'Polish Experience Detail',
    description:
      'Rewrites a single raw experience detail line into a polished, ATS-friendly CV bullet point.',
  },
  {
    step: 'suggest_accomplishment_tags',
    label: 'Suggest Accomplishment Tags',
    description:
      'Suggests relevant tags for an accomplishment based on its description and impact.',
  },
  {
    step: 'parse_cv_upload',
    label: 'Parse CV Upload',
    description:
      'Extracts structured data from an uploaded CV (experiences, skills, etc.).',
  },
  {
    step: 'polish_accomplishment',
    label: 'Polish Accomplishment',
    description:
      'Rewrites a raw accomplishment description into a polished, ATS-friendly version.',
  },
  {
    step: 'polish_experience',
    label: 'Polish Experience',
    description:
      'Rewrites a work experience description into a polished, professional summary paragraph.',
  },
  {
    step: 'polish_profile_summary',
    label: 'Polish Profile Summary',
    description:
      'Generates a competency-based professional profile summary from experience descriptions.',
  },
  {
    step: 'suggest_skills',
    label: 'Suggest Skills',
    description:
      'Suggests professional skills based on your work experiences and accomplishments.',
  },
  {
    step: 'grammar_check_custom_section',
    label: 'Grammar Check Custom Section',
    description:
      'Fixes grammar, spelling, and punctuation in custom section entry descriptions.',
  },
  {
    step: 'recover_accomplishments',
    label: 'Recover Accomplishments',
    description:
      'Extracts accomplishments from CV text when the initial parse missed them.',
  },
  {
    step: 'polish_custom_section_entry',
    label: 'Polish Custom Section Entry',
    description:
      'Rewrites a custom section entry description into polished CV text, or drafts one from the title and subtitle.',
  },
  {
    step: 'polish_education',
    label: 'Polish Education',
    description:
      'Rewrites an education or certification description into polished CV text, or drafts one from the degree and institution.',
  },
];

interface CustomTemplate {
  id: string;
  pipeline_step: PipelineStep;
  name: string;
  description?: string;
  prompt_body: string;
  model_hint?: string;
  version: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

interface FormState {
  mode: 'create' | 'edit';
  step: PipelineStep;
  templateId?: string;
  name: string;
  description: string;
  promptBody: string;
  modelHint: string;
  /** The source template used to pre-fill the form (create mode only). */
  prefillSource?: { ownerType: 'platform' | 'user'; name: string } | null;
  /** Required {{variable}} names for the pipeline step. */
  requiredPlaceholders?: string[];
}

function PromptsPageContent() {
  const activeTemplates = useActiveTemplates();
  const customTemplates = useCustomTemplates();
  const createTemplate = useCreateCustomTemplate();
  const updateTemplate = useUpdateCustomTemplate();
  const deleteTemplate = useDeleteCustomTemplate();
  const setActive = useSetActiveTemplate();
  const syncStatus = useTemplateSyncStatus();

  const [expandedStep, setExpandedStep] = useState<PipelineStep | null>(null);
  const [formState, setFormState] = useState<FormState | null>(null);
  const [successMessage, setSuccessMessage] = useState('');

  // Tracks which step we're loading the prefill for.
  const [prefillStep, setPrefillStep] = useState<PipelineStep | null>(null);
  const templateDetail = useActiveTemplateDetail(prefillStep);

  // When the detail data arrives, populate the form (create) or
  // enrich it with required placeholders (edit).
  useEffect(() => {
    if (!prefillStep || !templateDetail.data) return;

    setFormState((prev) => {
      // Edit mode: only inject required placeholders, keep everything else.
      if (prev && prev.mode === 'edit') {
        setPrefillStep(null);
        return {
          ...prev,
          requiredPlaceholders: templateDetail.data!.required_placeholders,
        };
      }

      // Create mode: pre-fill the entire form from the active template.
      setPrefillStep(null);
      return {
        mode: 'create',
        step: prefillStep,
        name: `Custom \u2014 ${templateDetail.data!.name}`,
        description: '',
        promptBody: templateDetail.data!.prompt_body,
        modelHint: templateDetail.data!.model_hint ?? '',
        prefillSource: {
          ownerType: templateDetail.data!.owner_type,
          name: templateDetail.data!.name,
        },
        requiredPlaceholders: templateDetail.data!.required_placeholders,
      };
    });
  }, [prefillStep, templateDetail.data]);

  function showSuccess(message: string) {
    toast.success(message);
  }

  function getActiveForStep(step: PipelineStep) {
    return activeTemplates.data?.find(
      (template) => template.pipeline_step === step,
    );
  }

  function getCustomForStep(step: PipelineStep) {
    return (
      (customTemplates.data?.filter(
        (template) => template.pipeline_step === step,
      ) as CustomTemplate[] | undefined) ?? []
    );
  }

  function toggleStep(step: PipelineStep) {
    setExpandedStep(expandedStep === step ? null : step);
  }

  function openCreateForm(step: PipelineStep) {
    // Trigger an on-demand fetch of the active template's prompt body.
    // The useEffect above will populate the form when the data arrives.
    setPrefillStep(step);
  }

  function openEditForm(template: CustomTemplate) {
    // Set the form immediately with existing data; prefillStep triggers
    // a detail fetch so we get requiredPlaceholders for validation.
    setFormState({
      mode: 'edit',
      step: template.pipeline_step,
      templateId: template.id,
      name: template.name,
      description: template.description ?? '',
      promptBody: template.prompt_body,
      modelHint: template.model_hint ?? '',
      prefillSource: null,
    });
    // Fetch detail to obtain requiredPlaceholders (the useEffect
    // below only applies pre-fill in create mode, not edit).
    setPrefillStep(template.pipeline_step);
  }

  function closeForm() {
    setFormState(null);
    setPrefillStep(null);
  }

  function handleSave(e: React.FormEvent) {
    e.preventDefault();
    if (!formState) return;

    if (formState.mode === 'create') {
      createTemplate.mutate(
        {
          pipeline_step: formState.step,
          name: formState.name,
          prompt_body: formState.promptBody,
          description: formState.description || undefined,
          model_hint: formState.modelHint || undefined,
        },
        {
          onSuccess: () => {
            closeForm();
            showSuccess('Custom template created.');
          },
        },
      );
    } else {
      updateTemplate.mutate(
        {
          id: formState.templateId!,
          name: formState.name,
          prompt_body: formState.promptBody,
          description: formState.description || undefined,
          model_hint: formState.modelHint || undefined,
        },
        {
          onSuccess: () => {
            closeForm();
            showSuccess('Custom template updated.');
          },
        },
      );
    }
  }

  function handleDelete(templateId: string) {
    deleteTemplate.mutate(templateId, {
      onSuccess: () => {
        showSuccess('Custom template deleted.');
      },
    });
  }

  function handleActivate(step: PipelineStep, templateId: string) {
    setActive.mutate(
      { pipeline_step: step, template_id: templateId },
      {
        onSuccess: () => {
          showSuccess('Active template switched.');
        },
      },
    );
  }

  function handleRevertToDefault(step: PipelineStep) {
    setActive.mutate(
      { pipeline_step: step, template_id: null },
      {
        onSuccess: () => {
          showSuccess('Reverted to platform default.');
        },
      },
    );
  }

  const isLoading = activeTemplates.isLoading || customTemplates.isLoading;
  const loadError = activeTemplates.error ?? customTemplates.error;
  const isSaving = createTemplate.isPending || updateTemplate.isPending;
  const mutationError =
    createTemplate.error ??
    updateTemplate.error ??
    deleteTemplate.error ??
    setActive.error;

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (loadError) {
    return (
      <div>
        <PageHeader title="AI Prompt Templates" />
        <div
          className="mt-6 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Failed to load prompt templates. Please try again later.
        </div>
      </div>
    );
  }

  return (
    <div>
      <PageHeader
        title="AI Prompt Templates"
        description="View and manage custom prompt templates for each pipeline step. Platform defaults are used when no custom template is active."
      />

      {mutationError && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {mutationError.message}
        </div>
      )}

      {syncStatus.data?.configured && syncStatus.data?.error && (
        <div
          className="mt-4 flex items-start gap-2 rounded-md border border-amber-300 bg-amber-50 px-4 py-3 text-[14px] text-amber-800 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-300"
          role="status"
        >
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
          <div>
            <p className="font-medium">Template sync failed</p>
            <p className="mt-0.5 text-[13px] opacity-80">
              Prompt templates could not be synced from the git repository. The
              prompts shown below may be outdated.{' '}
              <span className="font-mono text-[12px]">
                {syncStatus.data.error}
              </span>
            </p>
          </div>
        </div>
      )}

      {/* Pipeline steps accordion */}
      <div className="mt-6 space-y-2">
        {PIPELINE_STEPS.map(({ step, label, description }) => {
          const active = getActiveForStep(step);
          const customs = getCustomForStep(step);
          const isExpanded = expandedStep === step;
          const isActiveCustom = active?.owner_type === 'user';

          return (
            <div
              key={step}
              className="rounded-lg border border-border bg-card"
            >
              {/* Step header */}
              <button
                type="button"
                onClick={() => toggleStep(step)}
                className="flex w-full items-center gap-3 px-4 py-3 text-left transition-colors hover:bg-muted/50"
                aria-expanded={isExpanded}
              >
                {isExpanded ? (
                  <ChevronDown className="h-4 w-4 shrink-0 text-muted-foreground" />
                ) : (
                  <ChevronRight className="h-4 w-4 shrink-0 text-muted-foreground" />
                )}

                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <span className="text-[15px] font-medium text-foreground">
                      {label}
                    </span>
                    <span
                      className={`inline-flex rounded-full px-2 py-0.5 text-[12px] font-medium ${
                        isActiveCustom
                          ? 'bg-primary/10 text-primary'
                          : 'bg-muted text-muted-foreground'
                      }`}
                    >
                      {isActiveCustom ? 'Custom' : 'Platform Default'}
                    </span>
                  </div>
                  <p className="mt-0.5 text-[13px] text-muted-foreground">
                    {description}
                  </p>
                </div>

                {active && (
                  <span className="shrink-0 text-right text-[13px] text-muted-foreground">
                    v{active.version}
                  </span>
                )}
              </button>

              {/* Expanded content */}
              {isExpanded && (
                <div className="border-t border-border px-4 py-3">
                  {/* Active template info */}
                  {active && (
                    <div className="mb-3 rounded-md bg-muted/50 px-3 py-2">
                      <p className="text-[13px] font-medium text-muted-foreground">
                        Active Template
                      </p>
                      <p className="mt-0.5 text-[14px] text-foreground">
                        {active.name}
                      </p>
                      {active.model_hint && (
                        <p className="mt-0.5 font-mono text-[12px] text-muted-foreground">
                          Model: {active.model_hint}
                        </p>
                      )}
                    </div>
                  )}

                  {/* Custom templates for this step */}
                  {customs.length > 0 && (
                    <div className="space-y-2">
                      <p className="text-[13px] font-medium text-muted-foreground">
                        Your Custom Templates
                      </p>
                      {customs.map((template) => (
                        <div
                          key={template.id}
                          className={`rounded-md border px-3 py-2 ${
                            template.is_active
                              ? 'border-primary/30 bg-primary/5'
                              : 'border-border'
                          }`}
                        >
                          <div className="flex items-center justify-between gap-2">
                            <div className="min-w-0 flex-1">
                              <div className="flex items-center gap-2">
                                <span className="text-[14px] font-medium text-foreground">
                                  {template.name}
                                </span>
                                <span className="font-mono text-[12px] text-muted-foreground">
                                  v{template.version}
                                </span>
                                {template.is_active && (
                                  <span className="rounded-full bg-primary/10 px-1.5 py-0.5 text-[10px] font-medium text-primary">
                                    Active
                                  </span>
                                )}
                              </div>
                              {template.description && (
                                <p className="mt-0.5 text-[13px] text-muted-foreground">
                                  {template.description}
                                </p>
                              )}
                            </div>

                            <div className="flex shrink-0 items-center gap-1">
                              {!template.is_active && (
                                <button
                                  type="button"
                                  onClick={() =>
                                    handleActivate(step, template.id)
                                  }
                                  disabled={setActive.isPending}
                                  className="rounded-md px-2 py-1 text-[13px] font-medium text-primary transition-colors hover:bg-primary/10 disabled:opacity-50"
                                  title="Set as active"
                                >
                                  Activate
                                </button>
                              )}
                              <button
                                type="button"
                                onClick={() =>
                                  openEditForm(template)
                                }
                                className="rounded-md p-1 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                                aria-label={`Edit ${template.name}`}
                              >
                                <Pencil className="h-3.5 w-3.5" />
                              </button>
                              <InlineDeleteConfirm
                                onConfirm={() => handleDelete(template.id)}
                                isDeleting={deleteTemplate.isPending}
                                ariaLabel={`Delete ${template.name}`}
                              />
                            </div>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}

                  {/* Actions */}
                  <div className="mt-3 flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => openCreateForm(step)}
                      disabled={prefillStep === step && templateDetail.isLoading}
                      className="inline-flex items-center gap-1.5 rounded-md border border-input px-3 py-1.5 text-[13px] font-medium text-foreground transition-colors hover:bg-muted disabled:pointer-events-none disabled:opacity-50"
                    >
                      {prefillStep === step && templateDetail.isLoading ? (
                        <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      ) : (
                        <Plus className="h-3.5 w-3.5" />
                      )}
                      New Custom Template
                    </button>

                    {isActiveCustom && (
                      <button
                        type="button"
                        onClick={() => handleRevertToDefault(step)}
                        disabled={setActive.isPending}
                        className="inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:opacity-50"
                      >
                        <RotateCcw className="h-3.5 w-3.5" />
                        Revert to Default
                      </button>
                    )}
                  </div>
                </div>
              )}
            </div>
          );
        })}
      </div>

      {/* Create/Edit form modal */}
      {formState && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
          role="dialog"
          aria-modal="true"
          aria-label={
            formState.mode === 'create'
              ? 'Create custom template'
              : 'Edit custom template'
          }
        >
          <div className="mx-4 w-full max-w-2xl rounded-lg border border-border bg-background shadow-lg">
            {/* Dialog header */}
            <div className="flex items-center justify-between border-b border-border px-6 py-4">
              <div className="flex items-center gap-2">
                <FileCode2 className="h-5 w-5 text-muted-foreground" />
                <h2 className="text-[16px] font-semibold text-foreground">
                  {formState.mode === 'create'
                    ? 'New Custom Template'
                    : 'Edit Template'}
                </h2>
              </div>
              <button
                type="button"
                onClick={closeForm}
                className="rounded-md p-1 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                aria-label="Close"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            {/* Form */}
            <form onSubmit={handleSave} className="px-6 py-4" noValidate>
              <div className="space-y-4">
                {/* Pipeline step (read-only in form) */}
                <div>
                  <p className="text-[13px] font-medium text-muted-foreground">
                    Pipeline Step
                  </p>
                  <p className="mt-0.5 text-[14px] font-medium text-foreground">
                    {
                      PIPELINE_STEPS.find((s) => s.step === formState.step)
                        ?.label
                    }
                  </p>
                </div>

                {/* Name */}
                <div>
                  <label
                    htmlFor="template-name"
                    className="block text-[14px] font-medium text-foreground"
                  >
                    Name
                  </label>
                  <input
                    id="template-name"
                    type="text"
                    value={formState.name}
                    onChange={(e) =>
                      setFormState({ ...formState, name: e.target.value })
                    }
                    placeholder="My custom job parser..."
                    maxLength={255}
                    required
                    className="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-[14px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  />
                </div>

                {/* Description */}
                <div>
                  <label
                    htmlFor="template-description"
                    className="block text-[14px] font-medium text-foreground"
                  >
                    Description{' '}
                    <span className="font-normal text-muted-foreground">
                      (optional)
                    </span>
                  </label>
                  <input
                    id="template-description"
                    type="text"
                    value={formState.description}
                    onChange={(e) =>
                      setFormState({
                        ...formState,
                        description: e.target.value,
                      })
                    }
                    placeholder="A brief description of what this template does..."
                    maxLength={2000}
                    className="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-[14px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  />
                </div>

                {/* Model hint */}
                <div>
                  <label
                    htmlFor="template-model-hint"
                    className="block text-[14px] font-medium text-foreground"
                  >
                    Model Hint{' '}
                    <span className="font-normal text-muted-foreground">
                      (optional)
                    </span>
                  </label>
                  <input
                    id="template-model-hint"
                    type="text"
                    value={formState.modelHint}
                    onChange={(e) =>
                      setFormState({ ...formState, modelHint: e.target.value })
                    }
                    placeholder="e.g. claude-sonnet-5-5"
                    maxLength={100}
                    className="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-[13px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  />
                  <p className="mt-1 text-[12px] text-muted-foreground">
                    Suggested AI model for this step. Leave blank to use the
                    provider's default.
                  </p>
                </div>

                {/* Prompt body */}
                <div>
                  <label
                    htmlFor="template-prompt-body"
                    className="block text-[14px] font-medium text-foreground"
                  >
                    Prompt Template
                  </label>

                  {/* "Based on" badge (create mode only) */}
                  {formState.mode === 'create' && formState.prefillSource && (
                    <div className="mt-1.5 inline-flex items-center gap-1.5 rounded-full bg-ai-muted px-2.5 py-1 text-[12px] font-medium text-ai">
                      <FileCode2 className="h-3 w-3" />
                      {formState.prefillSource.ownerType === 'platform'
                        ? 'Based on Platform Default'
                        : `Based on: ${formState.prefillSource.name}`}
                    </div>
                  )}

                  <textarea
                    id="template-prompt-body"
                    value={formState.promptBody}
                    onChange={(e) =>
                      setFormState({
                        ...formState,
                        promptBody: e.target.value,
                      })
                    }
                    placeholder={`Enter your prompt template...\n\nUse {{variable}} placeholders for dynamic content.`}
                    rows={12}
                    required
                    maxLength={50000}
                    className="mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-[13px] leading-relaxed text-foreground placeholder:font-sans placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  />

                  {/* Placeholder validation bar */}
                  {formState.requiredPlaceholders &&
                    formState.requiredPlaceholders.length > 0 && (
                      <div className="mt-2 rounded-md border border-border bg-muted/30 px-3 py-2">
                        <p className="mb-1.5 text-[12px] font-medium text-muted-foreground">
                          Required placeholders
                        </p>
                        <div className="flex flex-wrap gap-1.5">
                          {formState.requiredPlaceholders.map((placeholder) => {
                            const token = `{{${placeholder}}}`;
                            const isPresent =
                              formState.promptBody.includes(token);
                            return (
                              <span
                                key={placeholder}
                                className={`inline-flex items-center gap-1 rounded-md px-2 py-0.5 font-mono text-[11px] font-medium ${
                                  isPresent
                                    ? 'bg-ai-muted text-ai'
                                    : 'bg-destructive/10 text-destructive'
                                }`}
                              >
                                {isPresent ? (
                                  <CheckCircle2 className="h-3 w-3" />
                                ) : (
                                  <AlertTriangle className="h-3 w-3" />
                                )}
                                {token}
                              </span>
                            );
                          })}
                        </div>
                      </div>
                    )}

                  <p className="mt-1 text-[12px] text-muted-foreground">
                    Use {'{{variable}}'} placeholders. The pipeline fills these
                    with context at runtime.
                  </p>
                </div>
              </div>

              {/* Form actions */}
              {(() => {
                const missingPlaceholders = (
                  formState.requiredPlaceholders ?? []
                ).filter(
                  (p) => !formState.promptBody.includes(`{{${p}}}`),
                );
                const hasPlaceholderError = missingPlaceholders.length > 0;

                return (
                  <div className="mt-6 border-t border-border pt-4">
                    {hasPlaceholderError && (
                      <p className="mb-3 text-[12px] text-destructive">
                        Missing required placeholder
                        {missingPlaceholders.length > 1 ? 's' : ''}:{' '}
                        {missingPlaceholders
                          .map((p) => `{{${p}}}`)
                          .join(', ')}
                      </p>
                    )}
                    <div className="flex items-center justify-end gap-3">
                      <button
                        type="button"
                        onClick={closeForm}
                        className="rounded-md border border-input px-4 py-2 text-[14px] font-medium text-foreground transition-colors hover:bg-muted"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        disabled={
                          isSaving ||
                          !formState.name ||
                          !formState.promptBody ||
                          hasPlaceholderError
                        }
                        className="inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-[14px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
                        title={
                          hasPlaceholderError
                            ? `Missing required placeholders: ${missingPlaceholders.map((p) => `{{${p}}}`).join(', ')}`
                            : undefined
                        }
                      >
                        {isSaving ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Save className="h-4 w-4" />
                        )}
                        {formState.mode === 'create'
                          ? 'Create'
                          : 'Save Changes'}
                      </button>
                    </div>
                  </div>
                );
              })()}
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export function PromptsPage() {
  const { userPromptsEnabled } = useAuthConfig();

  if (!userPromptsEnabled) {
    return (
      <div>
        <PageHeader title="AI Prompt Templates" />
        <div className="rounded-lg border border-border bg-card p-6">
          <div className="flex items-start gap-3">
            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
            <div>
              <p className="text-[14px] font-medium text-foreground">
                Prompt templates are not available
              </p>
              <p className="mt-1 text-[14px] text-muted-foreground">
                AI prompt templates are managed by the platform and cannot be
                viewed or edited on this deployment.
              </p>
            </div>
          </div>
        </div>
      </div>
    );
  }

  return <PromptsPageContent />;
}
