// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { Check, Loader2 } from 'lucide-react';
import { useEffect, useRef } from 'react';
import { motion, AnimatePresence } from 'motion/react';
import { useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useJobApplication } from '@/app/features/job';
import { useCVPreferences } from '@/app/features/settings/hooks/useCVPreferences';

/** Pipeline steps in execution order. */
const PIPELINE_STEPS = [
  { key: 'parsing_job', label: 'Parsing job description' },
  { key: 'researching_company', label: 'Researching company' },
  { key: 'selecting_accomplishments', label: 'Selecting accomplishments' },
  { key: 'selecting_details', label: 'Selecting experience details' },
  { key: 'assembling_cv', label: 'Assembling CV' },
  { key: 'rendering', label: 'Rendering document' },
] as const;

/** Returns the step label with an inline settings link for selection steps. */
function StepLabel({
  stepKey,
  baseLabel,
  maxAccomplishments,
  maxExperienceDetails,
}: {
  stepKey: string;
  baseLabel: string;
  maxAccomplishments?: number;
  maxExperienceDetails?: number;
}) {
  if (stepKey === 'selecting_accomplishments' && maxAccomplishments != null) {
    return (
      <>
        {baseLabel}{' '}
        <Link
          to="/settings/cv-preferences"
          className="underline decoration-dotted underline-offset-2 opacity-70 transition-opacity hover:opacity-100"
        >
          (up to {maxAccomplishments})
        </Link>
      </>
    );
  }
  if (stepKey === 'selecting_details' && maxExperienceDetails != null) {
    return (
      <>
        {baseLabel}{' '}
        <Link
          to="/settings/cv-preferences"
          className="underline decoration-dotted underline-offset-2 opacity-70 transition-opacity hover:opacity-100"
        >
          (up to {maxExperienceDetails} per job)
        </Link>
      </>
    );
  }
  return <>{baseLabel}</>;
}

type StepKey = (typeof PIPELINE_STEPS)[number]['key'];

interface GenerationProgressProps {
  /** The job application ID to poll. */
  jobId: string;
  /** Called when generation completes (status changes away from 'generating'). */
  onComplete?: () => void;
}

/**
 * Displays a step-by-step progress indicator during CV generation
 * with Framer Motion layout transitions for AI streaming/polishing states.
 * Polls GET /api/v1/jobs/:id every 2 seconds to read the generation_step field.
 */
export function GenerationProgress({
  jobId,
  onComplete,
}: GenerationProgressProps) {
  const queryClient = useQueryClient();
  const { data: job } = useJobApplication(jobId);
  const { data: cvPrefs } = useCVPreferences();

  const isGenerating = job?.status === 'generating';
  const currentStep = (job?.generation_step ?? '') as StepKey | '';

  // Track whether we have ever observed the 'generating' status.
  const hasSeenGenerating = useRef(false);
  if (isGenerating) {
    hasSeenGenerating.current = true;
  }

  // Keep a stable ref to onComplete so the effect below doesn't
  // re-fire every time the parent re-renders with a new closure.
  const onCompleteRef = useRef(onComplete);
  onCompleteRef.current = onComplete;

  // Guard against calling onComplete more than once.
  const hasCalledComplete = useRef(false);

  // Poll every 2 seconds while generation is in progress.
  useEffect(() => {
    const interval = setInterval(() => {
      queryClient.invalidateQueries({
        queryKey: ['job-applications', jobId],
      });
    }, 2000);

    return () => clearInterval(interval);
  }, [jobId, queryClient]);

  // Notify parent when generation finishes.
  useEffect(() => {
    if (
      hasSeenGenerating.current &&
      !hasCalledComplete.current &&
      job &&
      job.status !== 'generating' &&
      job.status !== 'draft'
    ) {
      hasCalledComplete.current = true;
      onCompleteRef.current?.();
    }
  }, [job?.status, job]);

  const currentStepIndex = currentStep
    ? PIPELINE_STEPS.findIndex((s) => s.key === currentStep)
    : -1;

  return (
    <motion.div
      layout
      initial={{ opacity: 0, scale: 0.98 }}
      animate={{ opacity: 1, scale: 1 }}
      transition={{ duration: 0.3, ease: [0.25, 1, 0.5, 1] }}
      className="rounded-lg border border-primary/30 bg-card p-5 shadow-[0_8px_30px_rgb(0,0,0,0.04)] backdrop-blur-md"
    >
      <div className="mb-4 flex items-center gap-2">
        <motion.div
          animate={{ rotate: 360 }}
          transition={{ duration: 1.5, repeat: Infinity, ease: 'linear' }}
        >
          <Loader2 className="h-4 w-4 text-primary" />
        </motion.div>
        <span className="text-[14px] font-semibold text-foreground">
          Generating your tailored CV...
        </span>
      </div>

      <div className="space-y-2.5">
        <AnimatePresence mode="popLayout">
          {PIPELINE_STEPS.map((step, index) => {
            const isCompleted = currentStepIndex > index;
            const isActive = currentStepIndex === index;

            return (
              <motion.div
                key={step.key}
                layout
                initial={{ opacity: 0, x: -8 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{
                  duration: 0.25,
                  delay: index * 0.03,
                  ease: [0.25, 1, 0.5, 1],
                }}
                className="flex items-center gap-3"
              >
                {/* Step indicator */}
                <div className="flex h-5 w-5 shrink-0 items-center justify-center">
                  <AnimatePresence mode="wait">
                    {isCompleted ? (
                      <motion.div
                        key="completed"
                        initial={{ scale: 0.5, opacity: 0 }}
                        animate={{ scale: 1, opacity: 1 }}
                        transition={{ duration: 0.2, ease: [0.25, 1, 0.5, 1] }}
                        className="flex h-5 w-5 items-center justify-center rounded-full bg-success"
                      >
                        <Check className="h-3 w-3 text-white" />
                      </motion.div>
                    ) : isActive ? (
                      <motion.div
                        key="active"
                        initial={{ scale: 0.8, opacity: 0 }}
                        animate={{ scale: 1, opacity: 1 }}
                        transition={{ duration: 0.2 }}
                        className="flex h-5 w-5 items-center justify-center rounded-full border-2 border-primary bg-primary/10"
                      >
                        <motion.div
                          animate={{ opacity: [0.4, 1, 0.4] }}
                          transition={{ duration: 1.5, repeat: Infinity, ease: 'easeInOut' }}
                          className="h-2 w-2 rounded-full bg-primary"
                        />
                      </motion.div>
                    ) : (
                      <div className="h-5 w-5 rounded-full border-2 border-border" />
                    )}
                  </AnimatePresence>
                </div>

                {/* Step label */}
                <span
                  className={`text-[14px] transition-colors duration-200 ${
                    isCompleted
                      ? 'font-medium text-success'
                      : isActive
                        ? 'font-semibold text-primary'
                        : 'text-muted-foreground'
                  }`}
                >
                  <StepLabel
                    stepKey={step.key}
                    baseLabel={step.label}
                    maxAccomplishments={cvPrefs?.max_accomplishments}
                    maxExperienceDetails={cvPrefs?.max_experience_details}
                  />
                </span>
              </motion.div>
            );
          })}
        </AnimatePresence>
      </div>

      <motion.p
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ delay: 0.3, duration: 0.3 }}
        className="mt-4 text-[12px] text-faint"
      >
        This typically takes 30-60 seconds.
      </motion.p>
    </motion.div>
  );
}
