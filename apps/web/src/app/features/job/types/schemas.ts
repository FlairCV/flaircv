// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { z } from 'zod';

/** User-managed lifecycle stage of a job application. */
export const applicationStageValues = [
  'none',
  'saved',
  'applied',
  'interview',
  'offer',
  'rejected',
] as const;

export const applicationStageSchema = z.enum(applicationStageValues);

export type ApplicationStage = z.infer<typeof applicationStageSchema>;

/** Schema for creating a new job application. */
export const createJobApplicationSchema = z
  .object({
    job_url: z
      .string()
      .max(2048, 'URL must be at most 2,048 characters.')
      .optional()
      .or(z.literal('')),
    job_title: z
      .string()
      .max(255, 'Job title must be at most 255 characters.')
      .optional()
      .or(z.literal('')),
    company_name: z
      .string()
      .max(255, 'Company name must be at most 255 characters.')
      .optional()
      .or(z.literal('')),
    location: z
      .string()
      .max(255, 'Location must be at most 255 characters.')
      .optional()
      .or(z.literal('')),
    job_description: z
      .string()
      .max(100000, 'Job description must be at most 100,000 characters.')
      .optional()
      .or(z.literal('')),
  })
  .refine(
    (data) => {
      const hasUrl = data.job_url && data.job_url.trim().length > 0;
      const hasDescription =
        data.job_description && data.job_description.trim().length > 0;
      return hasUrl || hasDescription;
    },
    {
      message: 'Provide either a job URL or paste the job description.',
      path: ['job_url'],
    },
  );

export type CreateJobApplicationFormData = z.infer<
  typeof createJobApplicationSchema
>;

/** Schema for updating an existing job application. */
export const updateJobApplicationSchema = z.object({
  job_title: z
    .string()
    .max(255, 'Job title must be at most 255 characters.')
    .optional()
    .or(z.literal('')),
  company_name: z
    .string()
    .max(255, 'Company name must be at most 255 characters.')
    .optional()
    .or(z.literal('')),
  location: z
    .string()
    .max(255, 'Location must be at most 255 characters.')
    .optional()
    .or(z.literal('')),
  job_description: z
    .string()
    .max(100000, 'Job description must be at most 100,000 characters.')
    .optional()
    .or(z.literal('')),
  application_stage: applicationStageSchema.optional(),
});

export type UpdateJobApplicationFormData = z.infer<
  typeof updateJobApplicationSchema
>;
