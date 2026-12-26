// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export { CVPreviewDock } from './components/cv-preview-dock';
export {
  useProfileCVPreview,
  useInvalidatePreviewOnMutations,
} from './hooks/useProfileCVPreview';
export {
  MAX_VISIBLE_HIGHLIGHTS,
  decoratePreview,
  applyActiveTarget,
  resolveClickTarget,
} from './lib/decorate';
export type {
  PreviewMeta,
  PreviewSection,
  PreviewTarget,
} from './lib/decorate';
