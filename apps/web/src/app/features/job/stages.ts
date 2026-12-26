// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export const STAGE_CONFIG: Record<string, { label: string; chip: string; dot: string }> =
  {
    saved: {
      label: 'Saved',
      chip: 'border-slate-200 bg-slate-100 text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300',
      dot: 'bg-slate-400',
    },
    applied: {
      label: 'Applied',
      chip: 'border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-800 dark:bg-blue-950 dark:text-blue-300',
      dot: 'bg-blue-500',
    },
    interview: {
      label: 'Interview',
      chip: 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-300',
      dot: 'bg-amber-500',
    },
    offer: {
      label: 'Offer',
      chip: 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-300',
      dot: 'bg-emerald-500',
    },
    rejected: {
      label: 'Rejected',
      chip: 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-800 dark:bg-rose-950 dark:text-rose-300',
      dot: 'bg-rose-500',
    },
  };
