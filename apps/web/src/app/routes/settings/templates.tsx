// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useRef, useState } from 'react';
import { PageHeader } from '@/app/components/page-layout';
import {
  AlertTriangle,
  ArrowLeft,
  Download,
  FileText,
  Loader2,
  Plus,
  Upload,
} from 'lucide-react';
import { InlineDeleteConfirm } from '@/app/components/inline-delete-confirm';
import {
  useCVTemplates,
  useTemplatePreview,
  useThumbnailUrl,
  useImportCVTemplate,
  useExportCVTemplate,
  useDeleteCVTemplate,
} from '@/app/features/job';
import { useTemplateSyncStatus } from '@/app/features/settings/hooks/useTemplateSyncStatus';

// ── Types ───────────────────────────────────────────────────

interface TemplateInfo {
  id: string;
  name: string;
  ownerType: string;
}

// ── Thumbnail card (shared by all groups) ───────────────────

function TemplateCard({
  id,
  name,
  description,
  ownerType,
  badge,
  badgeClass,
  onClick,
  actions,
}: {
  id: string;
  name: string;
  description?: string;
  ownerType: string;
  badge?: string;
  badgeClass?: string;
  onClick: () => void;
  actions?: React.ReactNode;
}) {
  const { data: thumbnailUrl, isLoading: thumbLoading } = useThumbnailUrl(id);

  return (
    <div className="group flex flex-col overflow-hidden rounded-md border border-border transition-colors hover:border-foreground/20">
      {/* Thumbnail — A4 ratio, fetched with auth token */}
      <button
        type="button"
        onClick={onClick}
        className="relative aspect-[1/1.414] w-full overflow-hidden bg-white text-left"
      >
        {thumbnailUrl ? (
          <img
            src={thumbnailUrl}
            alt={name}
            className="h-full w-full object-cover object-top"
          />
        ) : (
          <div className="flex h-full w-full items-center justify-center bg-muted/50">
            {thumbLoading ? (
              <Loader2 className="h-5 w-5 animate-spin text-muted-foreground/40" />
            ) : (
              <FileText className="h-8 w-8 text-muted-foreground/30" />
            )}
          </div>
        )}
      </button>
      {/* Info + actions */}
      <div className="flex flex-1 flex-col border-t border-border px-3 py-2">
        <div className="flex items-center justify-between gap-2">
          <button
            type="button"
            onClick={onClick}
            className="min-w-0 flex-1 text-left"
          >
            <p className="truncate text-[13px] font-medium text-foreground">
              {name}
            </p>
          </button>
          {badge && (
            <span className={`shrink-0 rounded px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wider ${badgeClass}`}>
              {badge}
            </span>
          )}
        </div>
        {description && (
          <p className="mt-0.5 line-clamp-2 text-[12px] text-muted-foreground">
            {description}
          </p>
        )}
        {actions && <div className="mt-2 flex items-center gap-1">{actions}</div>}
      </div>
    </div>
  );
}

// ── Preview view ────────────────────────────────────────────

function TemplatePreviewView({
  template,
}: {
  template: TemplateInfo;
}) {
  const { data: preview, isLoading, error } = useTemplatePreview(template.id);
  const iframeRef = useRef<HTMLIFrameElement>(null);

  return (
    <div>
      {/* Header */}
      <div className="flex items-center gap-3">
        <button
          type="button"
          onClick={() => history.back()}
          className="inline-flex items-center gap-1.5 rounded-md border border-input bg-background px-2.5 py-1.5 text-[13px] font-medium text-foreground transition-colors hover:bg-muted"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Back
        </button>
        <div className="min-w-0">
          <h2 className="truncate text-[18px] font-semibold text-foreground">
            {template.name}
          </h2>
        </div>
      </div>

      {/* Content */}
      <div className="mt-4">
        {isLoading && (
          <div className="flex items-center justify-center py-24">
            <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
          </div>
        )}
        {error && (
          <div className="rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive">
            Failed to load preview: {error instanceof Error ? error.message : 'Unknown error'}
          </div>
        )}
        {preview && (
          <div className="mx-auto max-w-4xl overflow-hidden rounded-md border border-border bg-white">
            <iframe
              ref={iframeRef}
              srcDoc={preview.html}
              title={`Preview: ${preview.name}`}
              className="w-full"
              sandbox="allow-same-origin"
              style={{ border: 'none', minHeight: '297mm' }}
              onLoad={() => {
                const iframe = iframeRef.current;
                if (iframe?.contentDocument?.body) {
                  const height = iframe.contentDocument.body.scrollHeight;
                  iframe.style.height = `${height + 40}px`;
                }
              }}
            />
          </div>
        )}
      </div>
    </div>
  );
}

// ── Main page ───────────────────────────────────────────────

export function TemplatesSettingsPage() {
  const templates = useCVTemplates();
  const importTemplate = useImportCVTemplate();
  const exportTemplate = useExportCVTemplate();
  const deleteTemplate = useDeleteCVTemplate();
  const syncStatus = useTemplateSyncStatus();

  const fileInputRef = useRef<HTMLInputElement>(null);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [previewTemplate, setPreviewTemplate] = useState<TemplateInfo | null>(null);

  const userTemplates = templates.data?.filter(
    (t) => t.owner_type === 'user',
  );
  const defaultTemplates = templates.data?.filter(
    (t) => t.owner_type === 'default',
  );
  const platformTemplates = templates.data?.filter(
    (t) => t.owner_type === 'platform',
  );

  function handleFileSelect(event: React.ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    if (!file) return;

    setError(null);
    setSuccess(null);

    const reader = new FileReader();
    reader.onload = (e) => {
      try {
        const content = JSON.parse(e.target?.result as string);

        if (!content.name || !content.html_template) {
          setError(
            'Invalid template file. Must contain "name" and "html_template" fields.',
          );
          return;
        }

        importTemplate.mutate(
          {
            name: content.name,
            description: content.description,
            html_template: content.html_template,
          },
          {
            onSuccess: () => {
              setSuccess(`Template "${content.name}" imported successfully.`);
              if (fileInputRef.current) {
                fileInputRef.current.value = '';
              }
            },
            onError: (err) => {
              setError(err.message);
            },
          },
        );
      } catch {
        setError('Failed to parse JSON file. Please check the file format.');
      }
    };
    reader.readAsText(file);
  }

  function handleExport(templateId: string, templateName: string) {
    setError(null);
    exportTemplate.mutate(templateId, {
      onSuccess: (data) => {
        const blob = new Blob([JSON.stringify(data, null, 2)], {
          type: 'application/json',
        });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `${templateName.toLowerCase().replace(/\s+/g, '-')}.json`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
      },
      onError: (err) => {
        setError(err.message);
      },
    });
  }

  function handleDelete(templateId: string, templateName: string) {
    setError(null);
    setSuccess(null);
    deleteTemplate.mutate(templateId, {
      onSuccess: () => {
        setSuccess(`Template "${templateName}" deleted.`);
      },
      onError: (err) => {
        setError(err.message);
      },
    });
  }

  // --- Preview mode ---
  // Push a history entry when entering preview so the browser back button works.
  // The popstate listener below will clear previewTemplate when the user presses back.
  useEffect(() => {
    if (!previewTemplate) return;

    history.pushState({ templatePreview: true }, '');

    function onPopState() {
      setPreviewTemplate(null);
    }

    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
  }, [previewTemplate]);

  if (previewTemplate) {
    return <TemplatePreviewView template={previewTemplate} />;
  }

  // --- List mode ---

  if (templates.isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  return (
    <>
      <PageHeader
        title="CV Templates"
        description="Manage your CV templates. Click a thumbnail to preview. Import custom templates from JSON files or use the built-in defaults."
      />

      {/* Status messages */}
      {error && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {error}
        </div>
      )}
      {success && (
        <div
          className="mt-4 rounded-md border border-emerald-500/30 bg-emerald-500/5 px-4 py-3 text-[14px] text-emerald-700 dark:text-emerald-400"
          role="status"
        >
          {success}
        </div>
      )}

      {syncStatus.data?.configured && syncStatus.data?.error && (
        <div
          className="mt-4 flex items-start gap-2 rounded-md border border-amber-300 bg-amber-50 px-4 py-3 text-[14px] text-amber-800 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-300"
          role="status"
        >
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
          <div>
            <p className="font-medium">Template sync failed</p>
            <p className="mt-0.5 text-[13px] opacity-80">
              CV templates could not be synced from the git repository. The
              templates shown below may be outdated.{' '}
              <span className="font-mono text-[12px]">
                {syncStatus.data.error}
              </span>
            </p>
          </div>
        </div>
      )}

      {/* My Templates */}
      <div className="mt-8">
        <div className="flex items-center justify-between">
          <div>
            <h2 className="text-[16px] font-semibold text-foreground">
              My Templates
            </h2>
            <p className="mt-0.5 text-[14px] text-muted-foreground">
              Custom templates you've imported. These are private to your
              account.
            </p>
          </div>
          <div>
            <input
              ref={fileInputRef}
              type="file"
              accept=".json"
              onChange={handleFileSelect}
              className="hidden"
              aria-label="Import template JSON file"
            />
            <button
              type="button"
              onClick={() => fileInputRef.current?.click()}
              disabled={importTemplate.isPending}
              className="inline-flex items-center gap-1.5 rounded-md border border-input bg-background px-3 py-1.5 text-[14px] font-medium text-foreground shadow-sm transition-colors hover:bg-muted disabled:pointer-events-none disabled:opacity-50"
            >
              {importTemplate.isPending ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Plus className="h-3.5 w-3.5" />
              )}
              Import Template
            </button>
          </div>
        </div>

        <div className="mt-4">
          {!userTemplates || userTemplates.length === 0 ? (
            <div className="rounded-md border border-dashed border-border px-6 py-8 text-center">
              <Upload className="mx-auto h-8 w-8 text-muted-foreground/50" />
              <p className="mt-2 text-[14px] text-muted-foreground">
                No custom templates yet. Import a JSON file to get started.
              </p>
              <p className="mt-1 text-[13px] text-muted-foreground/70">
                Expected format:{' '}
                <code className="rounded bg-muted px-1 py-0.5 font-mono text-[12px]">
                  {'{ "name": "...", "html_template": "..." }'}
                </code>
              </p>
            </div>
          ) : (
            <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
              {userTemplates.map((t) => (
                <TemplateCard
                  key={t.id}
                  id={t.id}
                  name={t.name}
                  description={t.description}
                  ownerType={t.owner_type}
                  onClick={() => setPreviewTemplate({ id: t.id, name: t.name, ownerType: t.owner_type })}
                  actions={
                    <>
                      <button
                        type="button"
                        onClick={(e) => { e.stopPropagation(); handleExport(t.id, t.name); }}
                        disabled={exportTemplate.isPending}
                        className="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[12px] font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:pointer-events-none disabled:opacity-50"
                        title="Export as JSON"
                      >
                        <Download className="h-3 w-3" />
                        Export
                      </button>
                      <InlineDeleteConfirm
                        onConfirm={() => handleDelete(t.id, t.name)}
                        isDeleting={deleteTemplate.isPending}
                        ariaLabel={`Delete ${t.name}`}
                      />
                    </>
                  }
                />
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Built-in templates */}
      {defaultTemplates && defaultTemplates.length > 0 && (
        <div className="mt-8">
          <h2 className="text-[16px] font-semibold text-foreground">
            Built-in Templates
          </h2>
          <p className="mt-0.5 text-[14px] text-muted-foreground">
            Default templates that ship with the platform. These cannot be
            modified or exported.
          </p>
          <div className="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            {defaultTemplates.map((t) => (
              <TemplateCard
                key={t.id}
                id={t.id}
                name={t.name}
                description={t.description}
                ownerType={t.owner_type}
                badge="Built-in"
                badgeClass="bg-muted text-muted-foreground"
                onClick={() => setPreviewTemplate({ id: t.id, name: t.name, ownerType: t.owner_type })}
              />
            ))}
          </div>
        </div>
      )}

      {/* Platform templates */}
      {platformTemplates && platformTemplates.length > 0 && (
        <div className="mt-8">
          <h2 className="text-[16px] font-semibold text-foreground">
            Platform Templates
          </h2>
          <p className="mt-0.5 text-[14px] text-muted-foreground">
            Templates managed by the platform administrator. Available to all
            users.
          </p>
          <div className="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
            {platformTemplates.map((t) => (
              <TemplateCard
                key={t.id}
                id={t.id}
                name={t.name}
                description={t.description}
                ownerType={t.owner_type}
                badge="Platform"
                badgeClass="bg-purple-100 text-purple-700 dark:bg-purple-900 dark:text-purple-300"
                onClick={() => setPreviewTemplate({ id: t.id, name: t.name, ownerType: t.owner_type })}
              />
            ))}
          </div>
        </div>
      )}
    </>
  );
}
