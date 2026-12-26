// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export {
  useExperienceDetails,
  useCreateExperienceDetail,
  useBulkCreateExperienceDetails,
  useUpdateExperienceDetail,
  useDeleteExperienceDetail,
  useReorderExperienceDetails,
  useSuggestExperienceDetails,
  usePolishExperienceDetail,
  useSetExperienceDetailVisibility,
} from './hooks/useExperienceDetails';
export {
  experienceDetailSchema,
  bulkExperienceDetailSchema,
  cleanDetailContent,
} from './types/schemas';
export type {
  ExperienceDetailFormData,
  BulkExperienceDetailFormData,
} from './types/schemas';
