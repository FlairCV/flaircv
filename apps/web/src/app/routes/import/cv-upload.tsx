// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { PageHeader } from '@/app/components/page-layout';
import {
  AlertCircle,
  Award,
  Briefcase,
  CheckCircle2,
  FileText,
  Globe,
  GraduationCap,
  Info,
  LayoutList,
  Loader2,
  ShieldAlert,
  Sparkles,
  Trophy,
  Upload,
  Wrench,
} from 'lucide-react';
import { Github, Linkedin } from '@/components/brand-icons';
import * as Dialog from '@radix-ui/react-dialog';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useUploadCV, useCVImport, useConfirmCVImport, useCancelCVImport } from '@/app/features/cv-import';
import type { components } from '@flaircv/api-client';

type ParsedData = components['schemas']['CVImportParsedData'];

/** Formats bytes into a human-readable size string. */
function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

/** Formats a start/end date pair for display, deduplicating identical values. */
function formatDateRange(start?: string, end?: string): string {
  if (!start && !end) return '';
  if (start && end && start === end) return start;
  return [start, end].filter(Boolean).join(' — ');
}

const SESSION_KEY = 'cv-import-id';

export function CvUploadPage() {
  const uploadCV = useUploadCV();
  const confirmImport = useConfirmCVImport();
  const cancelImport = useCancelCVImport();

  const [dragActive, setDragActive] = useState(false);
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [importId, setImportId] = useState<string | null>(() => {
    // Restore in-progress import ID from session storage on mount.
    if (typeof window !== 'undefined') {
      return sessionStorage.getItem(SESSION_KEY);
    }
    return null;
  });
  const [parsedData, setParsedData] = useState<ParsedData | null>(null);
  const [isConfirmed, setIsConfirmed] = useState(false);
  const [parseError, setParseError] = useState<string | null>(null);
  const [confirmResult, setConfirmResult] = useState<{
    experiences: number;
    detail_lines: number;
    skills: number;
    education: number;
    certifications: number;
    accomplishments: number;
    custom_sections: number;
    custom_section_entries: number;
  } | null>(null);

  const [pendingFile, setPendingFile] = useState<File | null>(null);
  const [consentOpen, setConsentOpen] = useState(false);

  const fileInputRef = useRef<HTMLInputElement>(null);

  // Persist importId to session storage so it survives navigation.
  useEffect(() => {
    if (importId) {
      sessionStorage.setItem(SESSION_KEY, importId);
    } else {
      sessionStorage.removeItem(SESSION_KEY);
    }
  }, [importId]);

  // Poll the import status while AI is parsing (every 2s).
  // Also re-fetches a completed import when restoring from session storage.
  const importQuery = useCVImport(importId);
  const isParsing = importQuery.data?.status === 'parsing';

  // When polling detects parsing is complete, extract the parsed data.
  // Also handles restoring state when navigating back to a completed import.
  useEffect(() => {
    if (!importQuery.data) return;
    const { status, parsed_data, error_message } = importQuery.data;
    if (status === 'parsed' && parsed_data && !parsedData) {
      setParsedData(parsed_data);
      setParseError(null);
    } else if (status === 'failed' && error_message) {
      setParseError(error_message);
    } else if (status === 'confirmed') {
      // Import was already confirmed (e.g. restored from session storage).
      // Clear session and show the drop zone for a fresh import.
      setImportId(null);
    }
  }, [importQuery.data, parsedData]);

  const handleFile = useCallback(
    (file: File) => {
      const validTypes = [
        'application/pdf',
        'application/msword',
        'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
      ];
      const ext = file.name.toLowerCase();
      if (!validTypes.includes(file.type) && !ext.endsWith('.pdf') && !ext.endsWith('.doc') && !ext.endsWith('.docx')) {
        return;
      }
      if (file.size > 10 * 1024 * 1024) {
        return;
      }

      // Stage the file and show the PII consent dialog before uploading.
      setPendingFile(file);
      setConsentOpen(true);
    },
    [],
  );

  const handleConsentConfirm = useCallback(() => {
    if (!pendingFile) return;

    setConsentOpen(false);
    setSelectedFile(pendingFile);
    setParsedData(null);
    setImportId(null);
    setIsConfirmed(false);
    setConfirmResult(null);
    setParseError(null);

    uploadCV.mutate(pendingFile, {
      onSuccess: (data) => {
        setImportId(data.id);
        // The POST now returns immediately with status "parsing".
        // parsed_data will arrive via the polling hook (useCVImport).
        if (data.parsed_data) {
          setParsedData(data.parsed_data);
        }
      },
    });

    setPendingFile(null);
  }, [pendingFile, uploadCV]);

  const handleConsentCancel = useCallback(() => {
    setConsentOpen(false);
    setPendingFile(null);
    // Reset the file input so the same file can be re-selected.
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  }, []);

  const handleDrop = useCallback(
    (e: React.DragEvent) => {
      e.preventDefault();
      setDragActive(false);
      const file = e.dataTransfer.files[0];
      if (file) handleFile(file);
    },
    [handleFile],
  );

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setDragActive(true);
  }, []);

  const handleDragLeave = useCallback(() => {
    setDragActive(false);
  }, []);

  const handleConfirm = useCallback(() => {
    if (!importId) return;
    confirmImport.mutate(
      { id: importId },
      {
        onSuccess: (data) => {
          setIsConfirmed(true);
          setImportId(null);
          setConfirmResult({
            experiences: data.counts?.experiences ?? 0,
            detail_lines: data.counts?.detail_lines ?? 0,
            skills: data.counts?.skills ?? 0,
            education: data.counts?.education ?? 0,
            certifications: data.counts?.certifications ?? 0,
            accomplishments: data.counts?.accomplishments ?? 0,
            custom_sections: data.counts?.custom_sections ?? 0,
            custom_section_entries: data.counts?.custom_section_entries ?? 0,
          });
        },
      },
    );
  }, [importId, confirmImport]);

  const handleReset = useCallback(() => {
    // Delete the import record from the database so no extracted/parsed
    // data is retained. Fire-and-forget — we reset local state regardless
    // of whether the API call succeeds.
    if (importId) {
      cancelImport.mutate(importId);
    }
    setSelectedFile(null);
    setParsedData(null);
    setImportId(null);
    setIsConfirmed(false);
    setConfirmResult(null);
    uploadCV.reset();
    confirmImport.reset();
  }, [importId, cancelImport, uploadCV, confirmImport]);

  const experienceCount = parsedData?.work_experiences?.length ?? 0;
  const skillCount = parsedData?.skills?.length ?? 0;
  const degrees = parsedData?.education?.filter((e) => !e.is_certification) ?? [];
  // Merge certifications from both the dedicated array and legacy education entries with is_certification=true.
  const legacyCerts = (parsedData?.education?.filter((e) => e.is_certification) ?? []).map((e) => ({
    name: e.degree || e.institution,
    issuing_body: e.degree ? e.institution : undefined,
    date: e.start_date,
  }));
  const dedicatedCerts = parsedData?.certifications ?? [];
  const certifications = [...dedicatedCerts, ...legacyCerts];
  const educationCount = degrees.length;
  const certificationCount = certifications.length;
  const detailLineCount =
    parsedData?.work_experiences?.reduce(
      (sum, exp) => sum + (exp.accomplishments?.length ?? 0),
      0,
    ) ?? 0;
  const accomplishmentCount = parsedData?.accomplishments?.length ?? 0;
  const customSectionCount = parsedData?.custom_sections?.length ?? 0;
  const customSectionEntryCount =
    parsedData?.custom_sections?.reduce(
      (sum, sec) => sum + (sec.entries?.length ?? 0),
      0,
    ) ?? 0;

  return (
    <div className="mx-auto max-w-3xl">
      <PageHeader
        title="Import CV"
        description="Upload an existing CV (PDF, DOC, or DOCX) and let AI extract your work experience, skills, and education."
      />

      {/* Best-effort note */}
      <div className="mt-4 flex gap-3 rounded-lg border border-blue-200/60 bg-blue-50/40 px-4 py-3 dark:border-blue-900/40 dark:bg-blue-950/20">
        <Info className="mt-0.5 h-4 w-4 shrink-0 text-blue-500 dark:text-blue-400" />
        <div className="space-y-1">
          <p className="text-[13px] leading-relaxed text-foreground/80">
            CV imports work on a best-effort basis. Due to the wide variety of
            formats and layouts, the AI may not capture every detail perfectly
            — especially in heavily formatted or multi-column documents.
          </p>
          <p className="text-[13px] leading-relaxed text-foreground/80">
            The good news: once imported, you can easily refine and complete
            your information using the sidebar sections — Experience,
            Skills, Education, and more.
          </p>
        </div>
      </div>

      {/* Success state */}
      {isConfirmed && confirmResult && (
        <div className="mt-6 space-y-4">
          <div className="rounded-lg border border-green-200 bg-green-50/50 p-5 dark:border-green-900 dark:bg-green-950/30">
            <div className="flex items-center gap-2">
              <CheckCircle2 className="h-5 w-5 text-green-600 dark:text-green-400" />
              <span className="text-[14px] font-medium text-green-700 dark:text-green-300">
                CV imported successfully
              </span>
            </div>
            <div className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
              <div className="rounded-md border border-green-200/50 bg-white/50 px-3 py-2 dark:border-green-800/30 dark:bg-green-900/20">
                <div className="flex items-center gap-2">
                  <Briefcase className="h-4 w-4 text-green-600 dark:text-green-400" />
                  <p className="text-[20px] font-semibold tabular-nums text-foreground">
                    {confirmResult.experiences}
                  </p>
                </div>
                <p className="mt-1 text-[11px] text-muted-foreground">Experiences</p>
              </div>
              <div className="rounded-md border border-green-200/50 bg-white/50 px-3 py-2 dark:border-green-800/30 dark:bg-green-900/20">
                <div className="flex items-center gap-2">
                  <Sparkles className="h-4 w-4 text-green-600 dark:text-green-400" />
                  <p className="text-[20px] font-semibold tabular-nums text-foreground">
                    {confirmResult.detail_lines}
                  </p>
                </div>
                <p className="mt-1 text-[11px] text-muted-foreground">Detail Lines</p>
              </div>
              <div className="rounded-md border border-green-200/50 bg-white/50 px-3 py-2 dark:border-green-800/30 dark:bg-green-900/20">
                <div className="flex items-center gap-2">
                  <Trophy className="h-4 w-4 text-green-600 dark:text-green-400" />
                  <p className="text-[20px] font-semibold tabular-nums text-foreground">
                    {confirmResult.accomplishments}
                  </p>
                </div>
                <p className="mt-1 text-[11px] text-muted-foreground">Accomplishments</p>
              </div>
              <div className="rounded-md border border-green-200/50 bg-white/50 px-3 py-2 dark:border-green-800/30 dark:bg-green-900/20">
                <div className="flex items-center gap-2">
                  <Wrench className="h-4 w-4 text-green-600 dark:text-green-400" />
                  <p className="text-[20px] font-semibold tabular-nums text-foreground">
                    {confirmResult.skills}
                  </p>
                </div>
                <p className="mt-1 text-[11px] text-muted-foreground">Skills</p>
              </div>
              <div className="rounded-md border border-green-200/50 bg-white/50 px-3 py-2 dark:border-green-800/30 dark:bg-green-900/20">
                <div className="flex items-center gap-2">
                  <GraduationCap className="h-4 w-4 text-green-600 dark:text-green-400" />
                  <p className="text-[20px] font-semibold tabular-nums text-foreground">
                    {confirmResult.education}
                  </p>
                </div>
                <p className="mt-1 text-[11px] text-muted-foreground">Education</p>
              </div>
              <div className="rounded-md border border-green-200/50 bg-white/50 px-3 py-2 dark:border-green-800/30 dark:bg-green-900/20">
                <div className="flex items-center gap-2">
                  <Award className="h-4 w-4 text-green-600 dark:text-green-400" />
                  <p className="text-[20px] font-semibold tabular-nums text-foreground">
                    {confirmResult.certifications}
                  </p>
                </div>
                <p className="mt-1 text-[11px] text-muted-foreground">Certifications</p>
              </div>
              {confirmResult.custom_sections > 0 && (
                <div className="rounded-md border border-green-200/50 bg-white/50 px-3 py-2 dark:border-green-800/30 dark:bg-green-900/20">
                  <div className="flex items-center gap-2">
                    <LayoutList className="h-4 w-4 text-green-600 dark:text-green-400" />
                    <p className="text-[20px] font-semibold tabular-nums text-foreground">
                      {confirmResult.custom_sections}
                    </p>
                  </div>
                  <p className="mt-1 text-[11px] text-muted-foreground">Custom Sections</p>
                </div>
              )}
              {confirmResult.custom_section_entries > 0 && (
                <div className="rounded-md border border-green-200/50 bg-white/50 px-3 py-2 dark:border-green-800/30 dark:bg-green-900/20">
                  <div className="flex items-center gap-2">
                    <FileText className="h-4 w-4 text-green-600 dark:text-green-400" />
                    <p className="text-[20px] font-semibold tabular-nums text-foreground">
                      {confirmResult.custom_section_entries}
                    </p>
                  </div>
                  <p className="mt-1 text-[11px] text-muted-foreground">Section Entries</p>
                </div>
              )}
            </div>
          </div>
          <button
            type="button"
            onClick={handleReset}
            className="rounded-md bg-primary px-4 py-2 text-[15px] font-medium text-primary-foreground hover:bg-primary/90"
          >
            Import another CV
          </button>
        </div>
      )}

      {/* Upload + Parse + Review flow */}
      {!isConfirmed && (
        <div className="mt-6 space-y-6">
          {/* Drop zone — hidden while parsing or when parsed data is ready */}
          {!parsedData && !isParsing && (
            <div
              onDrop={handleDrop}
              onDragOver={handleDragOver}
              onDragLeave={handleDragLeave}
              onClick={() => fileInputRef.current?.click()}
              className={`cursor-pointer rounded-lg border-2 border-dashed p-12 text-center transition-colors ${
                dragActive
                  ? 'border-primary bg-primary/5'
                  : 'border-border hover:border-primary/40 hover:bg-muted/30'
              }`}
            >
              <input
                ref={fileInputRef}
                type="file"
                accept=".pdf,.doc,.docx,application/pdf,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
                className="hidden"
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  if (file) handleFile(file);
                }}
              />

              {uploadCV.isPending ? (
                <div>
                  <Loader2 className="mx-auto h-8 w-8 animate-spin text-primary" />
                  <p className="mt-3 text-[14px] font-medium text-foreground">
                    Uploading...
                  </p>
                  <p className="mt-1 text-[12px] text-muted-foreground">
                    {selectedFile?.name} ({formatFileSize(selectedFile?.size ?? 0)})
                  </p>
                </div>
              ) : (
                <div>
                  <Upload className="mx-auto h-8 w-8 text-muted-foreground/50" />
                  <p className="mt-3 text-[14px] font-medium text-foreground">
                    Drop your CV here, or click to browse
                  </p>
                  <p className="mt-1 text-[12px] text-muted-foreground">
                    PDF, DOC, or DOCX, up to 10 MB
                  </p>
                </div>
              )}
            </div>
          )}

          {/* AI parsing in progress */}
          {isParsing && !parsedData && (
            <div className="rounded-lg border border-border p-12 text-center">
              <Loader2 className="mx-auto h-8 w-8 animate-spin text-primary" />
              <p className="mt-3 text-[14px] font-medium text-foreground">
                AI is parsing your CV...
              </p>
              <p className="mt-1 text-[12px] text-muted-foreground">
                {selectedFile?.name} — this may take a minute depending on the AI provider
              </p>
            </div>
          )}

          {/* Parse error */}
          {parseError && (
            <div className="flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/5 p-4">
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-destructive" />
              <div>
                <p className="text-[13px] font-medium text-destructive">
                  AI parsing failed
                </p>
                <p className="mt-0.5 text-[12px] text-destructive/80">
                  {parseError}
                </p>
                <button
                  type="button"
                  onClick={handleReset}
                  className="mt-2 text-[12px] font-medium text-destructive underline underline-offset-2"
                >
                  Try again
                </button>
              </div>
            </div>
          )}

          {/* Upload error */}
          {uploadCV.isError && (
            <div className="flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/5 p-4">
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-destructive" />
              <div>
                <p className="text-[13px] font-medium text-destructive">
                  Upload failed
                </p>
                <p className="mt-0.5 text-[12px] text-destructive/80">
                  {uploadCV.error.message}
                </p>
                <button
                  type="button"
                  onClick={handleReset}
                  className="mt-2 text-[12px] font-medium text-destructive underline underline-offset-2"
                >
                  Try again
                </button>
              </div>
            </div>
          )}

          {/* Parsed data review */}
          {parsedData && (
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <Sparkles className="h-4 w-4 text-primary" />
                  <span className="text-[14px] font-medium text-foreground">
                    Review extracted data
                  </span>
                </div>
                {selectedFile && (
                  <span className="flex items-center gap-1.5 text-[12px] text-muted-foreground">
                    <FileText className="h-3.5 w-3.5" />
                    {selectedFile.name}
                  </span>
                )}
              </div>

              <p className="text-[13px] text-muted-foreground">
                The AI extracted the following from your CV. Review the data
                below, then confirm to add it to your profile.
              </p>

              {/* Summary counts */}
              <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
                <SummaryCard
                  icon={<Briefcase className="h-4 w-4" />}
                  label="Experiences"
                  count={experienceCount}
                />
                <SummaryCard
                  icon={<Sparkles className="h-4 w-4" />}
                  label="Detail Lines"
                  count={detailLineCount}
                />
                <SummaryCard
                  icon={<Trophy className="h-4 w-4" />}
                  label="Accomplishments"
                  count={accomplishmentCount}
                />
                <SummaryCard
                  icon={<Wrench className="h-4 w-4" />}
                  label="Skills"
                  count={skillCount}
                />
                <SummaryCard
                  icon={<GraduationCap className="h-4 w-4" />}
                  label="Education"
                  count={educationCount}
                />
                <SummaryCard
                  icon={<Award className="h-4 w-4" />}
                  label="Certifications"
                  count={certificationCount}
                />
                {customSectionCount > 0 && (
                  <SummaryCard
                    icon={<LayoutList className="h-4 w-4" />}
                    label="Custom Sections"
                    count={customSectionCount}
                  />
                )}
                {customSectionEntryCount > 0 && (
                  <SummaryCard
                    icon={<FileText className="h-4 w-4" />}
                    label="Section Entries"
                    count={customSectionEntryCount}
                  />
                )}
              </div>

              {/* Professional Summary & Links */}
              {(parsedData.professional_summary ||
                parsedData.linkedin_url ||
                parsedData.github_url ||
                parsedData.portfolio_url) && (
                <div className="rounded-lg border border-border">
                  <div className="border-b border-border px-4 py-2.5">
                    <h3 className="text-[13px] font-medium text-foreground">
                      Professional Profile
                    </h3>
                  </div>
                  <div className="px-4 py-3 space-y-3">
                    {parsedData.professional_summary && (
                      <p className="text-[13px] leading-relaxed text-foreground/80">
                        {parsedData.professional_summary}
                      </p>
                    )}
                    {(parsedData.linkedin_url ||
                      parsedData.github_url ||
                      parsedData.portfolio_url) && (
                      <div className="flex flex-wrap gap-3">
                        {parsedData.linkedin_url && (
                          <span className="inline-flex items-center gap-1.5 text-[12px] text-muted-foreground">
                            <Linkedin className="h-3.5 w-3.5" />
                            {parsedData.linkedin_url}
                          </span>
                        )}
                        {parsedData.github_url && (
                          <span className="inline-flex items-center gap-1.5 text-[12px] text-muted-foreground">
                            <Github className="h-3.5 w-3.5" />
                            {parsedData.github_url}
                          </span>
                        )}
                        {parsedData.portfolio_url && (
                          <span className="inline-flex items-center gap-1.5 text-[12px] text-muted-foreground">
                            <Globe className="h-3.5 w-3.5" />
                            {parsedData.portfolio_url}
                          </span>
                        )}
                      </div>
                    )}
                  </div>
                </div>
              )}

              {/* Work experiences */}
              {parsedData.work_experiences &&
                parsedData.work_experiences.length > 0 && (
                  <div className="rounded-lg border border-border">
                    <div className="border-b border-border px-4 py-2.5">
                      <h3 className="text-[13px] font-medium text-foreground">
                        Work Experience
                      </h3>
                    </div>
                    <div className="divide-y divide-border">
                      {parsedData.work_experiences.map((exp, i) => (
                        <div key={i} className="px-4 py-3">
                          <div className="flex items-baseline justify-between">
                            <p className="text-[13px] font-medium text-foreground">
                              {exp.title || 'Unknown Position'}
                            </p>
                            <span className="text-[11px] text-muted-foreground">
                              {[exp.start_date, exp.end_date]
                                .filter(Boolean)
                                .join(' - ')}
                            </span>
                          </div>
                          <p className="text-[12px] text-muted-foreground">
                            {exp.company}
                            {exp.location ? ` - ${exp.location}` : ''}
                          </p>
                          {exp.description && (
                            <p className="mt-1.5 text-[12px] italic leading-relaxed text-foreground/70">
                              {exp.description}
                            </p>
                          )}
                          {exp.accomplishments &&
                            exp.accomplishments.length > 0 && (
                              <ul className="mt-2 space-y-1">
                                {exp.accomplishments.map((acc, j) => (
                                  <li
                                    key={j}
                                    className="text-[12px] leading-relaxed text-foreground/80 before:mr-2 before:content-['•']"
                                  >
                                    {acc}
                                  </li>
                                ))}
                              </ul>
                            )}
                        </div>
                      ))}
                    </div>
                  </div>
                )}

              {/* Skills */}
              {parsedData.skills && parsedData.skills.length > 0 && (
                <div className="rounded-lg border border-border">
                  <div className="border-b border-border px-4 py-2.5">
                    <h3 className="text-[13px] font-medium text-foreground">
                      Skills
                    </h3>
                  </div>
                  <div className="flex flex-wrap gap-2 p-4">
                    {parsedData.skills.map((skill, i) => (
                      <span
                        key={i}
                        className="inline-flex items-center rounded-md border border-border bg-muted/30 px-2.5 py-1 text-[12px] text-foreground"
                      >
                        {skill.name}
                        {skill.category && (
                          <span className="ml-1.5 text-muted-foreground">
                            ({skill.category})
                          </span>
                        )}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              {/* Standalone accomplishments */}
              {parsedData.accomplishments &&
                parsedData.accomplishments.length > 0 && (
                  <div className="rounded-lg border border-border">
                    <div className="border-b border-border px-4 py-2.5">
                      <h3 className="text-[13px] font-medium text-foreground">
                        Accomplishments
                      </h3>
                    </div>
                    <div className="divide-y divide-border">
                      {parsedData.accomplishments.map((acc, i) => (
                        <div key={i} className="px-4 py-3">
                          <p className="text-[13px] leading-relaxed text-foreground">
                            {acc.description}
                          </p>
                          {acc.impact && (
                            <p className="mt-0.5 text-[12px] text-muted-foreground">
                              <span className="font-medium">Impact:</span> {acc.impact}
                            </p>
                          )}
                          <div className="mt-1.5 flex flex-wrap items-center gap-2">
                            {acc.category && (
                              <span className="inline-flex items-center rounded-full bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground">
                                {acc.category}
                              </span>
                            )}
                            {acc.tags?.map((tag) => (
                              <span
                                key={tag}
                                className="inline-flex items-center rounded-full border border-border px-2 py-0.5 text-[11px] text-muted-foreground"
                              >
                                {tag}
                              </span>
                            ))}
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                )}

              {/* Education (degrees only) */}
              {degrees.length > 0 && (
                <div className="rounded-lg border border-border">
                  <div className="border-b border-border px-4 py-2.5">
                    <h3 className="text-[13px] font-medium text-foreground">
                      Education
                    </h3>
                  </div>
                  <div className="divide-y divide-border">
                    {degrees.map((edu, i) => {
                      const dateStr = formatDateRange(edu.start_date, edu.end_date);
                      return (
                        <div key={i} className="px-4 py-3">
                          <p className="text-[13px] font-medium text-foreground">
                            {edu.institution}
                          </p>
                          <p className="text-[12px] text-muted-foreground">
                            {[edu.degree, edu.field].filter(Boolean).join(' in ')}
                            {dateStr ? ` (${dateStr})` : ''}
                          </p>
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}

              {/* Certifications */}
              {certifications.length > 0 && (
                <div className="rounded-lg border border-border">
                  <div className="border-b border-border px-4 py-2.5">
                    <h3 className="text-[13px] font-medium text-foreground">
                      Certifications
                    </h3>
                  </div>
                  <div className="divide-y divide-border">
                    {certifications.map((cert, i) => {
                      return (
                        <div key={i} className="px-4 py-3">
                          <p className="text-[13px] font-medium text-foreground">
                            {cert.name}
                          </p>
                          <p className="text-[12px] text-muted-foreground">
                            {cert.issuing_body ?? ''}
                            {cert.date ? ` (${cert.date})` : ''}
                          </p>
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}

              {/* Custom Sections */}
              {parsedData.custom_sections &&
                parsedData.custom_sections.length > 0 && (
                  <div className="space-y-3">
                    {parsedData.custom_sections.map((section, i) => (
                      <div key={i} className="rounded-lg border border-border">
                        <div className="border-b border-border px-4 py-2.5">
                          <div className="flex items-center gap-2">
                            <LayoutList className="h-3.5 w-3.5 text-muted-foreground" />
                            <h3 className="text-[13px] font-medium text-foreground">
                              {section.title}
                            </h3>
                          </div>
                        </div>
                        {section.entries && section.entries.length > 0 && (
                          <div className="divide-y divide-border">
                            {section.entries.map((entry, j) => (
                              <div key={j} className="px-4 py-3">
                                {entry.title && (
                                  <div className="flex items-baseline justify-between">
                                    <p className="text-[13px] font-medium text-foreground">
                                      {entry.title}
                                    </p>
                                    {(entry.start_date || entry.end_date) && (
                                      <span className="text-[11px] text-muted-foreground">
                                        {formatDateRange(entry.start_date, entry.end_date)}
                                      </span>
                                    )}
                                  </div>
                                )}
                                {entry.subtitle && (
                                  <p className="text-[12px] text-muted-foreground">
                                    {entry.subtitle}
                                  </p>
                                )}
                                {entry.description && (
                                  <p className="mt-1 text-[12px] leading-relaxed text-foreground/80">
                                    {entry.description}
                                  </p>
                                )}
                                {entry.url && (
                                  <p className="mt-1 text-[11px] text-muted-foreground truncate">
                                    {entry.url}
                                  </p>
                                )}
                              </div>
                            ))}
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                )}

              {/* Action buttons */}
              <div className="flex items-center gap-3 pt-2">
                <button
                  type="button"
                  onClick={handleConfirm}
                  disabled={confirmImport.isPending}
                  className="inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-[15px] font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
                >
                  {confirmImport.isPending ? (
                    <>
                      <Loader2 className="h-3.5 w-3.5 animate-spin" />
                      Importing...
                    </>
                  ) : (
                    <>
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      Confirm & Import
                    </>
                  )}
                </button>
                <button
                  type="button"
                  onClick={handleReset}
                  disabled={confirmImport.isPending}
                  className="rounded-md border border-border px-4 py-2 text-[15px] font-medium text-muted-foreground hover:bg-muted/50 disabled:opacity-50"
                >
                  Cancel
                </button>
              </div>

              {/* Confirm error */}
              {confirmImport.isError && (
                <div className="flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/5 p-4">
                  <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-destructive" />
                  <p className="text-[13px] text-destructive">
                    {confirmImport.error.message}
                  </p>
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {/* PII consent dialog — shown before uploading the CV */}
      <Dialog.Root open={consentOpen} onOpenChange={(open) => { if (!open) handleConsentCancel(); }}>
        <Dialog.Portal>
          <Dialog.Overlay className="fixed inset-0 z-50 bg-black/50" />
          <Dialog.Content className="fixed left-1/2 top-1/2 z-50 w-full max-w-md -translate-x-1/2 -translate-y-1/2 rounded-lg border border-border bg-card-solid p-6 shadow-lg focus:outline-none">
            <div className="flex items-start gap-3">
              <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-amber-100 text-amber-600 dark:bg-amber-900/30 dark:text-amber-400">
                <ShieldAlert className="h-4 w-4" />
              </div>
              <div className="flex-1">
                <Dialog.Title className="text-[15px] font-semibold text-foreground">
                  Personal data will be sent to AI
                </Dialog.Title>
                <Dialog.Description asChild>
                  <div className="mt-2 space-y-3 text-[14px] leading-relaxed text-muted-foreground">
                    <p>
                      To parse your CV, its text content will be sent to a
                      third-party AI provider for processing. This includes
                      your work history, skills, education, and
                      accomplishments.
                    </p>
                    <p>
                      If you have filled in your{' '}
                      <a
                        href="/profile"
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-medium text-primary underline underline-offset-2 hover:text-primary/80"
                      >
                        Profile
                      </a>
                      , the following details will be <strong>automatically
                      removed</strong> from the text before it is sent to the AI:
                    </p>
                    <ul className="list-disc space-y-1 pl-5">
                      <li>Full name</li>
                      <li>Email address</li>
                      <li>Phone number</li>
                      <li>Physical address</li>
                    </ul>
                    <p>
                      If you prefer not to send any data to the AI, you can
                      skip the import and enter your information manually.
                    </p>
                    <p>
                      By proceeding, you acknowledge and consent to the
                      remaining CV content being transmitted to the configured
                      AI provider in accordance with our{' '}
                      <a
                        href="/legal/privacy"
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-medium text-primary underline underline-offset-2 hover:text-primary/80"
                      >
                        Privacy Policy
                      </a>
                      .
                    </p>
                  </div>
                </Dialog.Description>
              </div>
            </div>

            {pendingFile && (
              <div className="mt-4 flex items-center gap-2 rounded-md border border-border bg-muted/50 px-3 py-2">
                <FileText className="h-4 w-4 shrink-0 text-muted-foreground" />
                <span className="truncate text-[13px] text-foreground">
                  {pendingFile.name}
                </span>
                <span className="ml-auto shrink-0 text-[12px] text-muted-foreground">
                  {formatFileSize(pendingFile.size)}
                </span>
              </div>
            )}

            <div className="mt-5 flex items-center justify-end gap-2">
              <button
                type="button"
                onClick={handleConsentCancel}
                className="rounded-md px-3 py-2 text-[14px] font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
              >
                Cancel
              </button>
              <button
                type="button"
                onClick={handleConsentConfirm}
                className="rounded-md bg-primary px-3 py-2 text-[14px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
              >
                I understand, proceed
              </button>
            </div>
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    </div>
  );
}

/** Small metric card for the parsed data summary. */
function SummaryCard({
  icon,
  label,
  count,
}: {
  icon: React.ReactNode;
  label: string;
  count: number;
}) {
  return (
    <div className="rounded-lg border border-border p-3">
      <div className="flex items-center gap-2">
        <div className="flex h-6 w-6 items-center justify-center rounded-md bg-muted/50 text-muted-foreground">
          {icon}
        </div>
        <p className="text-[18px] font-semibold tabular-nums text-foreground">
          {count}
        </p>
      </div>
      <p className="mt-1 text-[11px] text-muted-foreground">{label}</p>
    </div>
  );
}
