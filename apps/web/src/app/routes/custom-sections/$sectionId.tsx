// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import {
  CheckCircle2,
  Eye,
  EyeOff,
  Layers,
  Loader2,
  Pencil,
  Plus,
  Save,
  Sparkles,
  SpellCheck,
  Trash2,
  X,
} from 'lucide-react';
import { toast } from 'sonner';
import { InlineDeleteConfirm } from '@/app/components/inline-delete-confirm';
import { BulkActionBar, SelectionCheckbox } from '@/app/components/bulk-action-bar';
import {
  PageHeader,
  FormCard,
  FieldHeader,
  EntryCard as BaseEntryCard,
} from '@/app/components/page-layout';
import { AiSuggestionBox } from '@/app/components/ai-suggestion-box';
import { UnsavedChangesGuard } from '@/app/components/unsaved-changes-guard';
import type { BulkAction } from '@/app/components/bulk-action-bar';
import { useBulkSelection } from '@/app/hooks/useBulkSelection';
import { useUnsavedChanges } from '@/app/hooks/useUnsavedChanges';
import { useCallback, useMemo, useRef, useState } from 'react';
import { useParams } from '@tanstack/react-router';
import {
  useCustomSections,
  useCustomSectionEntries,
  useCreateCustomSectionEntry,
  useUpdateCustomSectionEntry,
  useDeleteCustomSectionEntry,
  useBulkDeleteCustomSectionEntries,
  useGrammarCheckEntry,
  usePolishEntry,
  useSetCustomSectionEntryVisibility,
  customSectionEntrySchema,
} from '@/app/features/custom-sections';
import type { CustomSectionEntryFormData } from '@/app/features/custom-sections';

type CustomSectionEntry = {
  id: string;
  section_id: string;
  title?: string;
  subtitle?: string;
  description?: string;
  start_date?: string;
  end_date?: string;
  url?: string;
  sort_order: number;
  is_visible: boolean;
  created_at: string;
  updated_at: string;
};

const EMPTY_FORM: CustomSectionEntryFormData = {
  title: '',
  subtitle: '',
  description: '',
  start_date: '',
  end_date: '',
  url: '',
};

export function CustomSectionEntriesPage() {
  const { sectionId } = useParams({ strict: false }) as { sectionId: string };
  const sections = useCustomSections();
  const entries = useCustomSectionEntries(sectionId);
  const createEntry = useCreateCustomSectionEntry(sectionId);
  const updateEntry = useUpdateCustomSectionEntry(sectionId);
  const deleteEntry = useDeleteCustomSectionEntry(sectionId);
  const bulkDeleteEntries = useBulkDeleteCustomSectionEntries(sectionId);
  const grammarCheck = useGrammarCheckEntry(sectionId);
  const polishEntry = usePolishEntry(sectionId);
  const setEntryVisibility = useSetCustomSectionEntryVisibility(sectionId);

  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [formData, setFormData] = useState<CustomSectionEntryFormData>({ ...EMPTY_FORM });
  const [fieldErrors, setFieldErrors] = useState<
    Partial<Record<keyof CustomSectionEntryFormData, string>>
  >({});

  const unsaved = useUnsavedChanges(formData, { enabled: !!editingId });
  const editFormRef = useRef<HTMLDivElement>(null);

  // Grammar check state: maps entryId → corrected text (null = loading)
  const [grammarResults, setGrammarResults] = useState<
    Record<string, string | null>
  >({});

  // AI polish state for saved entries: maps entryId → polished text (null = loading)
  const [polishResults, setPolishResults] = useState<
    Record<string, string | null>
  >({});

  // AI polish state for the open form (create or edit)
  const [formPolishing, setFormPolishing] = useState(false);
  const [formPolishResult, setFormPolishResult] = useState<string | null>(null);

  const section = (sections.data as Array<{ id: string; title: string }> | undefined)?.find(
    (s) => s.id === sectionId,
  );
  const sectionTitle = section?.title ?? 'Section';

  const resetForm = useCallback(() => {
    setFormData({ ...EMPTY_FORM });
    setFieldErrors({});
    setEditingId(null);
    setIsFormOpen(false);
    setFormPolishResult(null);
    setFormPolishing(false);
    unsaved.clear();
  }, [unsaved]);

  function openCreateForm() {
    resetForm();
    setIsFormOpen(true);
  }

  function openEditForm(entry: CustomSectionEntry) {
    unsaved.guardClose(() => {
      const data: CustomSectionEntryFormData = {
        title: entry.title ?? '',
        subtitle: entry.subtitle ?? '',
        description: entry.description ?? '',
        start_date: entry.start_date ?? '',
        end_date: entry.end_date ?? '',
        url: entry.url ?? '',
      };
      setFormData(data);
      unsaved.snapshot(data);
      setFieldErrors({});
      setEditingId(entry.id);
      setIsFormOpen(true);
      // Scroll the inline form into view and focus its first input.
      setTimeout(() => {
        editFormRef.current?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
        editFormRef.current?.querySelector<HTMLElement>('input, select, textarea')?.focus();
      }, 50);
    });
  }

  function handleCloseForm() {
    unsaved.guardClose(resetForm);
  }

  function handleChange(field: keyof CustomSectionEntryFormData, value: string) {
    setFormData((prev) => ({ ...prev, [field]: value }));
    if (fieldErrors[field]) {
      setFieldErrors((prev) => ({ ...prev, [field]: undefined }));
    }
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setFieldErrors({});

    const result = customSectionEntrySchema.safeParse(formData);
    if (!result.success) {
      const errors: Partial<Record<keyof CustomSectionEntryFormData, string>> = {};
      for (const issue of result.error.issues) {
        const field = issue.path[0] as keyof CustomSectionEntryFormData;
        if (!errors[field]) {
          errors[field] = issue.message;
        }
      }
      setFieldErrors(errors);
      return;
    }

    const onSuccess = () => {
      resetForm();
      toast.success('Entry saved successfully.');
    };

    if (editingId) {
      updateEntry.mutate({ ...result.data, id: editingId }, { onSuccess });
    } else {
      createEntry.mutate(result.data, { onSuccess });
    }
  }

  function handleDelete(id: string) {
    setDeletingId(id);
    deleteEntry.mutate(id, {
      onSuccess: () => {
        setDeletingId(null);
        if (editingId === id) resetForm();
      },
      onError: () => setDeletingId(null),
    });
  }

  // Grammar check on a saved entry's description — updates in-place
  function handleGrammarCheck(entry: CustomSectionEntry) {
    if (!entry.description?.trim()) return;
    setGrammarResults((prev) => ({ ...prev, [entry.id]: null }));
    grammarCheck.mutate(
      { entryId: entry.id, description: entry.description },
      {
        onSuccess: (result) => {
          const corrected = (result as { original: string; corrected: string }).corrected;
          setGrammarResults((prev) => ({ ...prev, [entry.id]: corrected }));
        },
        onError: () => {
          setGrammarResults((prev) => {
            const next = { ...prev };
            delete next[entry.id];
            return next;
          });
        },
      },
    );
  }

  function acceptGrammarResult(entryId: string) {
    const corrected = grammarResults[entryId];
    if (!corrected) return;
    updateEntry.mutate(
      { id: entryId, description: corrected },
      {
        onSuccess: () => {
          setGrammarResults((prev) => {
            const next = { ...prev };
            delete next[entryId];
            return next;
          });
        },
      },
    );
  }

  function dismissGrammarResult(entryId: string) {
    setGrammarResults((prev) => {
      const next = { ...prev };
      delete next[entryId];
      return next;
    });
  }

  // AI polish of what is currently typed in the form (works for a brand new
  // entry too: with an empty description the AI drafts one from title/subtitle).
  function runFormPolish() {
    setFormPolishing(true);
    setFormPolishResult(null);
    polishEntry.mutate(
      {
        entryId: editingId ?? undefined,
        title: formData.title,
        subtitle: formData.subtitle,
        description: formData.description,
      },
      {
        onSuccess: (result) => {
          setFormPolishResult((result as { polished: string }).polished);
          setFormPolishing(false);
        },
        onError: () => setFormPolishing(false),
      },
    );
  }

  // AI polish on a saved entry — result shown in-place on the card
  function handlePolish(entry: CustomSectionEntry) {
    setPolishResults((prev) => ({ ...prev, [entry.id]: null }));
    polishEntry.mutate(
      { entryId: entry.id },
      {
        onSuccess: (result) => {
          const polished = (result as { polished: string }).polished;
          setPolishResults((prev) => ({ ...prev, [entry.id]: polished }));
        },
        onError: () => {
          setPolishResults((prev) => {
            const next = { ...prev };
            delete next[entry.id];
            return next;
          });
        },
      },
    );
  }

  function acceptPolishResult(entryId: string) {
    const polished = polishResults[entryId];
    if (!polished) return;
    updateEntry.mutate(
      { id: entryId, description: polished },
      {
        onSuccess: () => {
          setPolishResults((prev) => {
            const next = { ...prev };
            delete next[entryId];
            return next;
          });
        },
      },
    );
  }

  function dismissPolishResult(entryId: string) {
    setPolishResults((prev) => {
      const next = { ...prev };
      delete next[entryId];
      return next;
    });
  }

  const formDescription = formData.description ?? '';
  const formHasAiInput =
    !!(formData.title ?? '').trim() ||
    !!(formData.subtitle ?? '').trim() ||
    !!formDescription.trim();

  const isPending = createEntry.isPending || updateEntry.isPending;

  const entryForm = (
    <FormCard className={editingId ? 'mt-0 sm:mt-0' : undefined}>
      <div className="flex items-center justify-between">
        <h2 className="text-[16px] font-semibold text-foreground">
          {editingId ? 'Edit Entry' : 'New Entry'}
        </h2>
        <button
          type="button"
          onClick={handleCloseForm}
          className="rounded-md p-2 sm:p-1 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
          aria-label="Close form"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      {(createEntry.error ?? updateEntry.error) && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {(createEntry.error ?? updateEntry.error)?.message}
        </div>
      )}

      <form
        className="mt-4 space-y-4"
        onSubmit={handleSubmit}
        noValidate
      >
        {/* Row 1: Title + Subtitle */}
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label
              htmlFor="cse-title"
              className="mb-1.5 block text-[14px] font-medium text-foreground"
            >
              Title{' '}
              <span className="font-normal text-muted-foreground">
                (optional)
              </span>
            </label>
            <input
              id="cse-title"
              type="text"
              value={formData.title}
              onChange={(e) => handleChange('title', e.target.value)}
              className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
              placeholder="Entry title"
            />
          </div>

          <div>
            <label
              htmlFor="cse-subtitle"
              className="mb-1.5 block text-[14px] font-medium text-foreground"
            >
              Subtitle{' '}
              <span className="font-normal text-muted-foreground">
                (optional)
              </span>
            </label>
            <input
              id="cse-subtitle"
              type="text"
              value={formData.subtitle}
              onChange={(e) => handleChange('subtitle', e.target.value)}
              className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
              placeholder="Organization, issuer, etc."
            />
          </div>
        </div>

        {/* Row 2: Start Date + End Date */}
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label
              htmlFor="cse-start-date"
              className="mb-1.5 block text-[14px] font-medium text-foreground"
            >
              Start Date{' '}
              <span className="font-normal text-muted-foreground">
                (optional)
              </span>
            </label>
            <input
              id="cse-start-date"
              type="text"
              placeholder="e.g. 2020, Jun 2020, 2020-06-15"
              value={formData.start_date}
              onChange={(e) => handleChange('start_date', e.target.value)}
              className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
            />
          </div>

          <div>
            <label
              htmlFor="cse-end-date"
              className="mb-1.5 block text-[14px] font-medium text-foreground"
            >
              End Date{' '}
              <span className="font-normal text-muted-foreground">
                (optional)
              </span>
            </label>
            <input
              id="cse-end-date"
              type="text"
              placeholder="e.g. 2024, Dec 2024, Present"
              value={formData.end_date}
              onChange={(e) => handleChange('end_date', e.target.value)}
              className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
            />
          </div>
        </div>

        {/* Row 3: URL */}
        <div>
          <label
            htmlFor="cse-url"
            className="mb-1.5 block text-[14px] font-medium text-foreground"
          >
            URL{' '}
            <span className="font-normal text-muted-foreground">
              (optional)
            </span>
          </label>
          <input
            id="cse-url"
            type="text"
            value={formData.url}
            onChange={(e) => handleChange('url', e.target.value)}
            className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
            placeholder="https://..."
          />
          {fieldErrors.url && (
            <p className="mt-1 text-[13px] text-destructive">
              {fieldErrors.url}
            </p>
          )}
        </div>

        {/* Row 4: Description */}
        <div>
          <FieldHeader htmlFor="cse-description" label="Description" hint="(optional)">
            <button
              type="button"
              disabled={!formHasAiInput || formPolishing}
              onClick={runFormPolish}
              className="inline-flex items-center gap-1 rounded-md bg-ai px-3 py-1.5 text-[13px] min-h-[44px] sm:min-h-0 sm:px-2.5 sm:py-1 sm:text-[12px] font-medium text-ai-foreground shadow-sm transition-colors hover:bg-ai/85 focus:outline-none focus:ring-2 focus:ring-ai focus:ring-offset-1 disabled:pointer-events-none disabled:opacity-50"
              title={
                formDescription.trim()
                  ? 'AI polish this description'
                  : 'Draft a description with AI from the title and subtitle'
              }
            >
              {formPolishing ? (
                <Loader2 className="h-3 w-3 animate-spin" />
              ) : (
                <Sparkles className="h-3 w-3" />
              )}
              {formDescription.trim() ? 'AI Polish' : 'Draft with AI'}
            </button>
          </FieldHeader>
          <textarea
            id="cse-description"
            rows={4}
            value={formData.description}
            onChange={(e) => handleChange('description', e.target.value)}
            className="block w-full rounded-md border border-input bg-background px-3 py-2 text-[15px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
            placeholder="Details, achievements, responsibilities..."
          />
          {fieldErrors.description && (
            <p className="mt-1 text-[13px] text-destructive">
              {fieldErrors.description}
            </p>
          )}
          <AiSuggestionBox
            className="mt-2"
            loading={formPolishing}
            result={formPolishResult}
            onAccept={() => {
              if (!formPolishResult) return;
              handleChange('description', formPolishResult);
              setFormPolishResult(null);
            }}
            onRegenerate={runFormPolish}
            onDismiss={() => {
              setFormPolishResult(null);
              setFormPolishing(false);
            }}
          />
          {polishEntry.error && !formPolishing && (
            <p className="mt-1 text-[13px] text-destructive">
              {polishEntry.error.message}
            </p>
          )}
        </div>

        <div className="flex items-center gap-3 border-t border-border pt-4">
          <button
            type="submit"
            disabled={isPending || (!!editingId && !unsaved.hasChanges)}
            className="inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-[15px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
          >
            {isPending ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <Save className="h-4 w-4" />
            )}
            {editingId ? 'Update' : 'Save'}
          </button>
          <button
            type="button"
            onClick={handleCloseForm}
            className="rounded-md px-4 py-2 text-[15px] font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
          >
            Cancel
          </button>
        </div>
      </form>
    </FormCard>
  );

  const entryList = (entries.data ?? []) as CustomSectionEntry[];

  const allIds = useMemo(() => entryList.map((e) => e.id), [entryList]);
  const bulk = useBulkSelection(allIds);
  const inSelectionMode = !bulk.noneSelected;

  const bulkActions: BulkAction[] = useMemo(
    () => [
      {
        key: 'delete',
        label: 'Delete',
        icon: Trash2,
        destructive: true,
        onExecute: async (ids) => {
          await bulkDeleteEntries.mutateAsync(ids);
        },
      },
    ],
    [bulkDeleteEntries],
  );

  if (entries.isLoading || sections.isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (entries.error) {
    return (
      <div>
        <PageHeader
          title={sectionTitle}
          backHref="/custom-sections"
          backLabel="All sections"
        />
        <div
          className="mt-6 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Failed to load entries. Please try again later.
        </div>
      </div>
    );
  }

  return (
    <div>
      <PageHeader
        title={sectionTitle}
        description="Manage entries for this section. Each entry can have a title, subtitle, dates, URL, and description."
        backHref="/custom-sections"
        backLabel="All sections"
      >
        {!isFormOpen && (
          <button
            type="button"
            onClick={openCreateForm}
            className="inline-flex items-center gap-2 rounded-md bg-primary px-3 py-2 text-[14px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
          >
            <Plus className="h-4 w-4" />
            Add Entry
          </button>
        )}
      </PageHeader>

      {/* Bulk action bar */}
      {entryList.length > 0 && (
        <div className="mt-4 flex items-center justify-between">
          <label className="flex items-center gap-2 text-[13px] text-muted-foreground">
            <input
              type="checkbox"
              checked={bulk.allSelected}
              ref={(el) => {
                if (el) el.indeterminate = bulk.someSelected;
              }}
              onChange={bulk.toggleAll}
              className="h-3.5 w-3.5 cursor-pointer rounded border-border accent-foreground"
            />
            {inSelectionMode
              ? `${bulk.count} of ${entryList.length}`
              : 'Select all'}
          </label>
          <BulkActionBar
            selectedCount={bulk.count}
            selectedIds={bulk.selectedArray}
            actions={bulkActions}
            onDeselectAll={bulk.deselectAll}
          />
        </div>
      )}

      {grammarCheck.error && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Grammar check failed: {grammarCheck.error.message}
        </div>
      )}

      {polishEntry.error && !isFormOpen && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          AI polish failed: {polishEntry.error.message}
        </div>
      )}

      {/* Create form — the edit form renders inline in place of the entry being edited */}
      {isFormOpen && !editingId && entryForm}

      {/* Entries list */}
      {entryList.length === 0 && !isFormOpen ? (
        <div className="mt-6 rounded-lg border border-dashed border-border p-12 text-center">
          <Layers className="mx-auto h-8 w-8 text-muted-foreground/50" />
          <p className="mt-3 text-[15px] text-muted-foreground">
            No entries yet. Add your first entry to this section.
          </p>
          <button
            type="button"
            onClick={openCreateForm}
            className="mt-3 inline-flex items-center gap-1.5 text-[14px] font-medium text-primary transition-colors hover:text-primary/80"
          >
            <Plus className="h-3.5 w-3.5" />
            Add your first entry
          </button>
        </div>
      ) : (
        <div className="mt-4 space-y-3">
          {entryList.map((entry) =>
            editingId === entry.id ? (
              <div key={entry.id} ref={editFormRef}>{entryForm}</div>
            ) : (
              <EntryCard
                key={entry.id}
                entry={entry}
                onEdit={openEditForm}
                onDelete={handleDelete}
                onToggleVisibility={(e) =>
                  setEntryVisibility.mutate({ id: e.id, isVisible: !e.is_visible })
                }
                visibilityPending={setEntryVisibility.isPending}
                onGrammarCheck={handleGrammarCheck}
                onAcceptGrammar={acceptGrammarResult}
                onDismissGrammar={dismissGrammarResult}
                grammarResult={grammarResults[entry.id]}
                hasGrammarResult={entry.id in grammarResults}
                onPolish={handlePolish}
                onAcceptPolish={acceptPolishResult}
                onDismissPolish={dismissPolishResult}
                polishResult={polishResults[entry.id]}
                hasPolishResult={entry.id in polishResults}
                deletingId={deletingId}
                selected={bulk.isSelected(entry.id)}
                onToggleSelect={() => bulk.toggle(entry.id)}
                inSelectionMode={inSelectionMode}
              />
            ),
          )}
        </div>
      )}

      {deleteEntry.error && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {deleteEntry.error.message}
        </div>
      )}

      <UnsavedChangesGuard {...unsaved.dialogProps} />
    </div>
  );
}

function EntryCard({
  entry,
  onEdit,
  onDelete,
  onToggleVisibility,
  visibilityPending,
  onGrammarCheck,
  onAcceptGrammar,
  onDismissGrammar,
  grammarResult,
  hasGrammarResult,
  onPolish,
  onAcceptPolish,
  onDismissPolish,
  polishResult,
  hasPolishResult,
  deletingId,
  selected,
  onToggleSelect,
  inSelectionMode,
}: {
  entry: CustomSectionEntry;
  onEdit: (entry: CustomSectionEntry) => void;
  onDelete: (id: string) => void;
  onToggleVisibility: (entry: CustomSectionEntry) => void;
  visibilityPending: boolean;
  onGrammarCheck: (entry: CustomSectionEntry) => void;
  onAcceptGrammar: (entryId: string) => void;
  onDismissGrammar: (entryId: string) => void;
  grammarResult: string | null | undefined;
  hasGrammarResult: boolean;
  onPolish: (entry: CustomSectionEntry) => void;
  onAcceptPolish: (entryId: string) => void;
  onDismissPolish: (entryId: string) => void;
  polishResult: string | null | undefined;
  hasPolishResult: boolean;
  deletingId: string | null;
  selected: boolean;
  onToggleSelect: () => void;
  inSelectionMode: boolean;
}) {
  const isGrammarLoading = hasGrammarResult && grammarResult === null;
  const hasCorrectedText = hasGrammarResult && grammarResult !== null;
  const isPolishLoading = hasPolishResult && polishResult === null;
  const polishBox = (
    <AiSuggestionBox
      className="mt-2"
      loading={isPolishLoading}
      result={polishResult ?? null}
      onAccept={() => onAcceptPolish(entry.id)}
      onRegenerate={() => onPolish(entry)}
      onDismiss={() => onDismissPolish(entry.id)}
    />
  );

  // Card actions: right column on desktop, row below the text on mobile
  // (same pattern as Accomplishments) so text uses the full width.
  const actions = (
    <>
      {/* Grammar check button */}
      <button
        type="button"
        onClick={() => onGrammarCheck(entry)}
        disabled={isGrammarLoading}
        className="rounded-md border border-ai-border/40 bg-ai-muted p-2.5 sm:p-1.5 text-ai transition-colors hover:bg-ai hover:text-ai-foreground focus:outline-none focus:ring-2 focus:ring-ai disabled:opacity-50"
        aria-label="Grammar check description"
        title="AI grammar check"
      >
        {isGrammarLoading ? (
          <Loader2 className="h-3.5 w-3.5 animate-spin" />
        ) : (
          <SpellCheck className="h-3.5 w-3.5" />
        )}
      </button>
      {/* AI polish button */}
      <button
        type="button"
        onClick={() => onPolish(entry)}
        disabled={isPolishLoading}
        className="rounded-md border border-ai-border/40 bg-ai-muted p-2.5 sm:p-1.5 text-ai transition-colors hover:bg-ai hover:text-ai-foreground focus:outline-none focus:ring-2 focus:ring-ai disabled:opacity-50"
        aria-label="AI polish description"
        title="AI polish description"
      >
        {isPolishLoading ? (
          <Loader2 className="h-3.5 w-3.5 animate-spin" />
        ) : (
          <Sparkles className="h-3.5 w-3.5" />
        )}
      </button>
      <button
        type="button"
        onClick={() => onToggleVisibility(entry)}
        disabled={visibilityPending}
        className="rounded-md p-2.5 sm:p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring disabled:opacity-50"
        aria-label={entry.is_visible ? 'Hide from CVs' : 'Show in CVs'}
        title={entry.is_visible ? 'Hide from CVs' : 'Show in CVs'}
      >
        {entry.is_visible ? (
          <EyeOff className="h-3.5 w-3.5" />
        ) : (
          <Eye className="h-3.5 w-3.5" />
        )}
      </button>
      <button
        type="button"
        onClick={() => onEdit(entry)}
        className="rounded-md p-2.5 sm:p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
        aria-label={`Edit ${entry.title || 'entry'}`}
      >
        <Pencil className="h-3.5 w-3.5" />
      </button>
      <InlineDeleteConfirm
        onConfirm={() => onDelete(entry.id)}
        isDeleting={deletingId === entry.id}
        ariaLabel={`Delete ${entry.title || 'entry'}`}
      />
    </>
  );

  return (
    <BaseEntryCard selected={selected} actions={actions}>
      <div className="flex items-start gap-3">
        <SelectionCheckbox
          checked={selected}
          onChange={onToggleSelect}
          visible={inSelectionMode}
          ariaLabel={`Select ${entry.title || 'entry'}`}
        />
        <div className="min-w-0 flex-1">
            {!entry.is_visible && (
              <span className="mb-1 inline-flex items-center gap-1 rounded-full bg-muted px-2 py-0.5 text-[12px] font-medium text-muted-foreground">
                <EyeOff className="h-3 w-3" />
                Hidden from CVs
              </span>
            )}

            {entry.title && (
              <h3
                className={`text-[15px] font-semibold ${entry.is_visible ? 'text-foreground' : 'text-muted-foreground'}`}
              >
                {entry.title}
              </h3>
            )}

            {entry.subtitle && (
              <p className="mt-0.5 text-[14px] text-muted-foreground">
                {entry.subtitle}
              </p>
            )}

            {(entry.start_date || entry.end_date) && (
              <p className="mt-1 text-[13px] tabular-nums text-muted-foreground/70">
                {entry.start_date && entry.end_date && entry.start_date === entry.end_date
                  ? entry.start_date
                  : entry.start_date && entry.end_date
                    ? `${entry.start_date} — ${entry.end_date}`
                    : (entry.start_date ?? entry.end_date ?? '')}
              </p>
            )}

            {entry.url && (
              <a
                href={entry.url}
                target="_blank"
                rel="noopener noreferrer"
                className="mt-1 block truncate text-[13px] text-primary hover:underline"
              >
                {entry.url}
              </a>
            )}

            {entry.description && (
              <div className="mt-2">
                <p className="whitespace-pre-line text-[14px] leading-relaxed text-muted-foreground">
                  {entry.description}
                </p>

                {/* Grammar check result */}
                {hasCorrectedText && (
                  <div className="mt-2 rounded-md border border-ai-border/30 bg-ai-muted/50 p-3">
                    <p className="mb-2 text-[12px] font-medium uppercase tracking-wider text-ai">
                      Grammar-checked
                    </p>
                    <p className="whitespace-pre-line text-[14px] leading-relaxed text-foreground">
                      {grammarResult}
                    </p>
                    <div className="mt-2 flex items-center gap-2">
                      <button
                        type="button"
                        onClick={() => onAcceptGrammar(entry.id)}
                        className="inline-flex items-center gap-1 rounded-md bg-ai px-3 py-1.5 text-[13px] min-h-[44px] sm:min-h-0 sm:px-2.5 sm:py-1 sm:text-[12px] font-medium text-ai-foreground transition-colors hover:bg-ai/85 focus:outline-none focus:ring-2 focus:ring-ai"
                      >
                        <CheckCircle2 className="h-3 w-3" />
                        Use this
                      </button>
                      <button
                        type="button"
                        onClick={() => onGrammarCheck(entry)}
                        className="inline-flex items-center gap-1 rounded-md border border-ai-border/40 bg-ai-muted px-3 py-1.5 text-[13px] min-h-[44px] sm:min-h-0 sm:px-2.5 sm:py-1 sm:text-[12px] font-medium text-ai transition-colors hover:bg-ai hover:text-ai-foreground focus:outline-none focus:ring-2 focus:ring-ai"
                      >
                        <SpellCheck className="h-3 w-3" />
                        Re-check
                      </button>
                      <button
                        type="button"
                        onClick={() => onDismissGrammar(entry.id)}
                        className="rounded-md px-3 py-1.5 text-[13px] min-h-[44px] sm:min-h-0 sm:px-2.5 sm:py-1 sm:text-[12px] font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                      >
                        Dismiss
                      </button>
                    </div>
                  </div>
                )}

                {polishBox}
              </div>
            )}

            {/* No description yet: offer to draft one from the title/subtitle */}
            {!entry.description && (entry.title || entry.subtitle) && (
              <div className="mt-2">
                <button
                  type="button"
                  onClick={() => onPolish(entry)}
                  disabled={isPolishLoading}
                  className="inline-flex items-center gap-1 rounded-md border border-ai-border/40 bg-ai-muted px-2.5 py-1 text-[12px] font-medium text-ai transition-colors hover:bg-ai hover:text-ai-foreground focus:outline-none focus:ring-2 focus:ring-ai disabled:opacity-50"
                >
                  {isPolishLoading ? (
                    <Loader2 className="h-3 w-3 animate-spin" />
                  ) : (
                    <Sparkles className="h-3 w-3" />
                  )}
                  Draft description with AI
                </button>
                {polishBox}
              </div>
            )}

            {/* Fallback: no content at all */}
            {!entry.title && !entry.subtitle && !entry.description && !entry.url && (
              <p className="text-[14px] italic text-muted-foreground/60">
                Empty entry
              </p>
            )}
        </div>
      </div>
    </BaseEntryCard>
  );
}
