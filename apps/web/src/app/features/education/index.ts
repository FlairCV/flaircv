// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export {
  useEducation,
  useCreateEducation,
  useUpdateEducation,
  useDeleteEducation,
  useBulkDeleteEducation,
  usePolishEducation,
  useSetEducationVisibility,
} from './hooks/useEducation';
export { educationSchema } from './types/schemas';
export type { EducationFormData } from './types/schemas';
