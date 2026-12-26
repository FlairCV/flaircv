// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export {
  useAccomplishments,
  useCreateAccomplishment,
  useUpdateAccomplishment,
  useDeleteAccomplishment,
  useBulkDeleteAccomplishments,
  useSuggestAccomplishmentTags,
  usePolishAccomplishment,
  useSetAccomplishmentVisibility,
} from './hooks/useAccomplishments';
export {
  useSuggestAccomplishments,
  useBulkCreateAccomplishments,
} from './hooks/useSuggestions';
export { accomplishmentSchema } from './types/schemas';
export type { AccomplishmentFormData } from './types/schemas';
