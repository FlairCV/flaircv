// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useRef, useState } from 'react';
import { Download, HardDrive, Loader2, Upload } from 'lucide-react';
import { SettingsLayout } from '@/app/components/settings-layout';
import {
  useStorageStatus,
  useExportData,
  useImportData,
} from '@/app/features/storage';
import type { ImportResult } from '@/app/features/storage';
import { StorageSettings, SyncStatus } from '@/features/enterprise';

export function StorageSettingsPage() {
  const storageStatus = useStorageStatus();
  const exportData = useExportData();
  const importData = useImportData();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [importResult, setImportResult] = useState<ImportResult | null>(null);
  const [importError, setImportError] = useState<string | null>(null);

  const handleExport = () => {
    exportData.mutate();
  };

  const handleImportClick = () => {
    fileInputRef.current?.click();
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setImportResult(null);
    setImportError(null);

    importData.mutate(file, {
      onSuccess: (result) => {
        setImportResult(result);
      },
      onError: (error) => {
        setImportError(
          error instanceof Error ? error.message : 'Import failed',
        );
      },
    });

    // Reset the input so the same file can be re-selected.
    e.target.value = '';
  };

  if (storageStatus.isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (storageStatus.error) {
    return (
      <SettingsLayout>
        <div
          className="rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Failed to load storage settings. Please try again later.
        </div>
      </SettingsLayout>
    );
  }

  const status = storageStatus.data;
  const providerLabel =
    status?.provider === 'local'
      ? 'Local Filesystem'
      : status?.provider === 's3'
        ? 'S3 / R2'
        : status?.provider === 'gdrive'
          ? 'Google Drive'
          : status?.provider === 'dropbox'
            ? 'Dropbox'
            : status?.provider ?? 'Unknown';

  return (
    <SettingsLayout>
      <h2 className="text-[18px] font-semibold text-foreground">Storage</h2>
      <p className="mt-1 text-[14px] text-muted-foreground">
        Manage how generated CVs and exports are stored. Connect cloud storage or use the default provider.
      </p>

      <div className="mt-6 grid grid-cols-1 gap-4 lg:grid-cols-2">
        {/* Current provider status card */}
        <div className="rounded-lg border border-border bg-card p-6">
          <div className="flex items-center justify-between">
            <p className="text-[13px] font-medium uppercase tracking-wider text-muted-foreground">
              Current Provider
            </p>
            <span className="rounded-md bg-muted p-1.5 text-muted-foreground">
              <HardDrive className="h-4 w-4" />
            </span>
          </div>

          <p className="mt-3 text-[20px] font-semibold tabular-nums text-foreground">
            {providerLabel}
          </p>

          <div className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-3">
            <div>
              <p className="text-[12px] text-muted-foreground">Status</p>
              <p className="text-[14px] font-medium text-foreground">
                {status?.available ? (
                  <span className="text-emerald-600 dark:text-emerald-400">
                    Available
                  </span>
                ) : (
                  <span className="text-destructive">Unavailable</span>
                )}
              </p>
            </div>
            {status?.files_count !== undefined && (
              <div>
                <p className="text-[12px] text-muted-foreground">Files</p>
                <p className="font-mono text-[14px] font-medium tabular-nums text-foreground">
                  {status.files_count}
                </p>
              </div>
            )}
            {status?.account_email && (
              <div className="min-w-0">
                <p className="text-[12px] text-muted-foreground">Connected as</p>
                <p
                  className="truncate text-[14px] font-medium text-foreground"
                  title={status.account_email}
                >
                  {status.account_email}
                </p>
              </div>
            )}
            {status?.base_path && (
              <div className="min-w-0 flex-1">
                <p className="text-[12px] text-muted-foreground">Path</p>
                <p className="truncate font-mono text-[13px] text-muted-foreground">
                  {status.base_path}
                </p>
              </div>
            )}
          </div>
        </div>

        {/* Enterprise cloud storage settings (null in OSS) */}
        {StorageSettings && (
          <StorageSettings currentProvider={status?.provider ?? 'local'} />
        )}
      </div>

      {/* Cloud sync status — Enterprise-only, null in OSS */}
      {SyncStatus && (
        <div className="mt-4">
          <SyncStatus />
        </div>
      )}

      {/* Data export & import section */}
      <div className="mt-6 space-y-4">
        <div className="rounded-lg border border-border bg-card p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-[15px] font-medium text-foreground">
                Export Data
              </p>
              <p className="mt-0.5 text-[13px] text-muted-foreground">
                Download all your data as a ZIP archive: profile, experiences,
                accomplishments, skills, education and certifications, custom
                sections, applications with cover letters and generated CVs
                (JSON + CSV), and stored files
              </p>
            </div>
            <button
              onClick={handleExport}
              disabled={exportData.isPending}
              className="inline-flex items-center gap-2 rounded-md border border-border px-4 py-2 text-[14px] font-medium text-foreground transition-colors hover:bg-muted disabled:pointer-events-none disabled:opacity-50"
            >
              {exportData.isPending ? (
                <>
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  Exporting...
                </>
              ) : (
                <>
                  <Download className="h-3.5 w-3.5" />
                  Export ZIP
                </>
              )}
            </button>
          </div>
        </div>

        <div className="rounded-lg border border-border bg-card p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-[15px] font-medium text-foreground">
                Import Data
              </p>
              <p className="mt-0.5 text-[13px] text-muted-foreground">
                Restore data from a previously exported ZIP archive. Imported
                records are added alongside existing data — nothing is
                overwritten or deleted.
              </p>
            </div>
            <input
              ref={fileInputRef}
              type="file"
              accept=".zip"
              onChange={handleFileChange}
              className="hidden"
              aria-label="Select ZIP file to import"
            />
            <button
              onClick={handleImportClick}
              disabled={importData.isPending}
              className="inline-flex items-center gap-2 rounded-md border border-border px-4 py-2 text-[14px] font-medium text-foreground transition-colors hover:bg-muted disabled:pointer-events-none disabled:opacity-50"
            >
              {importData.isPending ? (
                <>
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  Importing...
                </>
              ) : (
                <>
                  <Upload className="h-3.5 w-3.5" />
                  Import ZIP
                </>
              )}
            </button>
          </div>

          {/* Import success feedback */}
          {importResult && (
            <div
              className="mt-4 rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-[13px] text-emerald-800 dark:border-emerald-800/30 dark:bg-emerald-950/20 dark:text-emerald-300"
              role="status"
            >
              <p className="font-medium">{importResult.message}</p>
              <ul className="mt-1.5 space-y-0.5 text-[12px] text-emerald-700 dark:text-emerald-400">
                {importResult.counts.profile_updated && <li>Profile updated</li>}
                {importSummary(importResult.counts).map((line) => (
                  <li key={line}>{line}</li>
                ))}
              </ul>
              {(importResult.counts.skipped ?? 0) > 0 && (
                <div className="mt-2 rounded border border-amber-300/60 bg-amber-50 px-3 py-2 text-[12px] text-amber-800 dark:border-amber-700/40 dark:bg-amber-950/20 dark:text-amber-300">
                  <p className="font-medium">
                    {importResult.counts.skipped} record
                    {importResult.counts.skipped !== 1 ? 's' : ''} could not be imported
                  </p>
                  {importResult.counts.skipped_items && importResult.counts.skipped_items.length > 0 && (
                    <ul className="mt-1 list-disc space-y-0.5 pl-4">
                      {importResult.counts.skipped_items.map((item, i) => (
                        <li key={i}>{item}</li>
                      ))}
                    </ul>
                  )}
                </div>
              )}
            </div>
          )}

          {/* Import error feedback */}
          {importError && (
            <div
              className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[13px] text-destructive"
              role="alert"
            >
              {importError}
            </div>
          )}
        </div>
      </div>
    </SettingsLayout>
  );
}

/** Pluralised "N things" lines for every non-zero import count. */
function importSummary(counts: ImportResult['counts']): string[] {
  const rows: Array<[number | undefined, string, string]> = [
    [counts.experiences, 'experience', 'experiences'],
    [counts.experience_details, 'experience detail', 'experience details'],
    [counts.accomplishments, 'accomplishment', 'accomplishments'],
    [counts.skills, 'skill', 'skills'],
    [counts.education, 'education entry', 'education entries'],
    [counts.custom_sections, 'custom section', 'custom sections'],
    [counts.custom_section_entries, 'custom section entry', 'custom section entries'],
    [counts.applications, 'application', 'applications'],
    [counts.generated_cvs, 'generated CV', 'generated CVs'],
  ];
  return rows
    .filter(([n]) => (n ?? 0) > 0)
    .map(([n, one, many]) => `${n} ${n === 1 ? one : many}`);
}
