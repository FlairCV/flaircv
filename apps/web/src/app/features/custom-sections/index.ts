// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export {
  useCustomSections,
  useCreateCustomSection,
  useUpdateCustomSection,
  useDeleteCustomSection,
  useBulkDeleteCustomSections,
  useCustomSectionEntries,
  useCreateCustomSectionEntry,
  useUpdateCustomSectionEntry,
  useDeleteCustomSectionEntry,
  useBulkDeleteCustomSectionEntries,
  useGrammarCheckEntry,
  usePolishEntry,
  useSetCustomSectionEntryVisibility,
  entryQueryKey,
} from './hooks/useCustomSections';
export { customSectionSchema, customSectionEntrySchema } from './types/schemas';
export type {
  CustomSectionFormData,
  CustomSectionEntryFormData,
} from './types/schemas';
