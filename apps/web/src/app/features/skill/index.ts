// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export {
  useSkills,
  useCreateSkill,
  useUpdateSkill,
  useDeleteSkill,
  useBulkDeleteSkills,
  useSuggestSkills,
} from './hooks/useSkills';
export { useSkillGroupNames, useUpdateSkillGroupNames } from './hooks/useSkillGroupNames';
export { SkillGroupNamesCard } from './components/skill-group-names-card';
export type { SkillGroupName, SkillGroupNames } from './hooks/useSkillGroupNames';
export { skillSchema, CATEGORIES, PROFICIENCIES } from './types/schemas';
export type { SkillFormData } from './types/schemas';
