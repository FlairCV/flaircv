// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export {
  useJobApplications,
  useJobApplication,
  useCreateJobApplication,
  useUpdateJobApplication,
  useDeleteJobApplication,
  useGenerateCV,
  useGeneratedCV,
  useGenerateCoverLetter,
  useCoverLetter,
} from './hooks/useJobApplications';
export {
  useCVTemplates,
  useTemplatePreview,
  useThumbnailUrl,
  useRenderCV,
  useDownloadCV,
  useImportCVTemplate,
  useExportCVTemplate,
  useDeleteCVTemplate,
} from './hooks/useCVTemplates';
export {
  createJobApplicationSchema,
  updateJobApplicationSchema,
  applicationStageSchema,
  applicationStageValues,
} from './types/schemas';
export type {
  CreateJobApplicationFormData,
  UpdateJobApplicationFormData,
  ApplicationStage,
} from './types/schemas';
export type { GenerateCVInput } from './hooks/useJobApplications';
