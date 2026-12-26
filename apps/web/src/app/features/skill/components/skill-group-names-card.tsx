// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useState } from 'react';
import { ChevronDown, Languages, Loader2, Save } from 'lucide-react';
import { toast } from 'sonner';
import { useSkillGroupNames, useUpdateSkillGroupNames } from '../hooks/useSkillGroupNames';

const MAX_NAME_LENGTH = 60;

interface SkillGroupNamesCardProps {
  /** How the Skills page names a stored category (e.g. "soft" → "Soft Skills"). */
  categoryLabel: (category: string) => string;
}

/**
 * Skills page section: the user's own names for their skill groups on CVs, in
 * the CV language. Each name overrides the automatic one, which isn't always
 * right; an empty box keeps the automatic name.
 */
export function SkillGroupNamesCard({ categoryLabel }: SkillGroupNamesCardProps) {
  const names = useSkillGroupNames();
  const update = useUpdateSkillGroupNames();
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState<Record<string, string>>({});

  const data = names.data;
  if (!data || data.groups.length === 0) return null;

  const customCount = data.groups.filter((g) => g.custom).length;
  const saved = Object.fromEntries(data.groups.map((g) => [g.key, g.custom ?? '']));
  const dirty = data.groups.some((g) => (draft[g.key] ?? saved[g.key]) !== saved[g.key]);

  function toggle() {
    if (!open) setDraft(saved);
    setOpen((v) => !v);
  }

  function save(e: React.FormEvent) {
    e.preventDefault();
    const body: Record<string, string> = {};
    for (const g of data!.groups) {
      const value = (draft[g.key] ?? '').trim();
      if (value) body[g.key] = value;
    }
    update.mutate(body, {
      onSuccess: (next) => {
        setDraft(Object.fromEntries(next.groups.map((g) => [g.key, g.custom ?? ''])));
        toast.success('Group names saved. New and regenerated CVs will use them.');
      },
      onError: (err) => toast.error(err.message),
    });
  }

  return (
    <section aria-labelledby="skill-group-names-heading" className="mt-4 rounded-lg border border-border bg-card">
      <button
        type="button"
        onClick={toggle}
        aria-expanded={open}
        aria-controls="skill-group-names-body"
        className="flex w-full items-center gap-3 px-4 py-3 text-left focus:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <Languages className="h-4 w-4 shrink-0 text-muted-foreground" />
        <span className="min-w-0 flex-1">
          <span id="skill-group-names-heading" className="block text-[14px] font-medium text-foreground">
            Group names on your CV
          </span>
          <span className="block text-[13px] text-muted-foreground">
            {data.language_label} · {customCount === 0 ? 'automatic names' : `${customCount} of ${data.groups.length} set by you`}
          </span>
        </span>
        <ChevronDown
          className={`h-4 w-4 shrink-0 text-muted-foreground transition-transform ${open ? 'rotate-180' : ''}`}
        />
      </button>

      {open && (
        <form id="skill-group-names-body" onSubmit={save} className="border-t border-border px-4 pb-4 pt-3">
          <p className="text-[13px] text-muted-foreground">
            CVs in {data.language_label} use these names for your skill groups. Type your own to replace an
            automatic translation that isn&rsquo;t right; leave a box empty to keep the automatic name.
          </p>

          <div className="mt-3 space-y-2">
            {data.groups.map((g) => {
              const id = `skill-group-name-${g.key.replace(/[^a-z0-9]+/gi, '-')}`;
              return (
                <div key={g.key} className="grid items-center gap-1.5 sm:grid-cols-[minmax(0,12rem)_minmax(0,1fr)] sm:gap-3">
                  <label htmlFor={id} className="truncate text-[14px] text-foreground">
                    {categoryLabel(g.category)}
                  </label>
                  <input
                    id={id}
                    type="text"
                    value={draft[g.key] ?? ''}
                    onChange={(e) => setDraft((d) => ({ ...d, [g.key]: e.target.value }))}
                    placeholder={g.automatic}
                    maxLength={MAX_NAME_LENGTH}
                    className="block w-full rounded-md border border-input bg-background px-3 py-1.5 text-[14px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  />
                </div>
              );
            })}
          </div>

          <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
            <p className="text-[12px] text-muted-foreground">
              CVs already generated keep their names until you regenerate them or change their template.
            </p>
            <div className="flex gap-2">
              <button
                type="button"
                onClick={() => {
                  setDraft(saved);
                  setOpen(false);
                }}
                className="rounded-md px-3 py-1.5 text-[14px] font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={!dirty || update.isPending}
                className="inline-flex items-center gap-1.5 rounded-md bg-primary px-3 py-1.5 text-[14px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
              >
                {update.isPending ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Save className="h-3.5 w-3.5" />}
                Save names
              </button>
            </div>
          </div>
        </form>
      )}
    </section>
  );
}
