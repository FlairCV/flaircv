// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useCallback, useEffect, useRef, useState } from 'react';
import { useLocation, useNavigate } from '@tanstack/react-router';
import {
  AlertCircle,
  ChevronLeft,
  ChevronRight,
  FileText,
  FileUser,
  GalleryHorizontal,
  Loader2,
  Maximize2,
  PanelRightClose,
  X,
} from 'lucide-react';
import { useCVTemplates, useThumbnailUrl } from '@/app/features/job';
import {
  useInvalidatePreviewOnMutations,
  useProfileCVPreview,
} from '../hooks/useProfileCVPreview';
import type { PreviewSection, PreviewTarget } from '../lib/decorate';
import { ProfilePreviewFrame } from './profile-preview-frame';

const COLLAPSED_KEY = 'flaircv-cv-preview-collapsed';
const TEMPLATE_KEY = 'flaircv-cv-preview-template';
const WIDTH_KEY = 'flaircv-cv-preview-width';
const THEMES_EXPANDED_KEY = 'flaircv-cv-preview-themes-expanded';

/** Docked panel width limits, in CSS pixels. */
const MIN_PANEL_WIDTH = 280;
const MAX_PANEL_WIDTH = 900;
/** Room always left for the sidebar and the page being edited. */
const RESERVED_FOR_CONTENT = 760;
/** Width change per arrow-key press on the resize handle. */
const KEYBOARD_RESIZE_STEP = 24;

/** Keeps a panel width within its limits for the current viewport. */
function clampPanelWidth(width: number): number {
  const viewportMax =
    typeof window !== 'undefined'
      ? window.innerWidth - RESERVED_FOR_CONTENT
      : MAX_PANEL_WIDTH;
  const max = Math.max(MIN_PANEL_WIDTH, Math.min(MAX_PANEL_WIDTH, viewportMax));
  return Math.round(Math.min(max, Math.max(MIN_PANEL_WIDTH, width)));
}

function readStoredWidth(): number | null {
  const raw = Number(readStorage(WIDTH_KEY));
  return Number.isFinite(raw) && raw > 0 ? raw : null;
}

/** Viewport width from which the preview is docked beside the content. */
const DOCK_MEDIA_QUERY = '(min-width: 1280px)';

/**
 * Pages where the preview is shown, and the section each one edits. An
 * overview page (section null) edits nothing: the preview starts collapsed
 * there so the page keeps its full width until the user opens it.
 */
const PREVIEW_ROUTES: { path: string; section: PreviewSection | null }[] = [
  { path: '/dashboard', section: null },
  { path: '/profile', section: 'profile' },
  { path: '/experience', section: 'experience' },
  { path: '/accomplishments', section: 'accomplishments' },
  { path: '/skills', section: 'skills' },
  { path: '/education', section: 'education' },
  { path: '/custom-sections', section: 'custom' },
];

/** Page that edits each section of the CV. */
const SECTION_PATHS = {
  profile: '/profile',
  summary: '/profile',
  accomplishments: '/accomplishments',
  experience: '/experience',
  education: '/education',
  custom: '/custom-sections',
  skills: '/skills',
} as const satisfies Record<PreviewSection, string>;

function readStorage(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeStorage(key: string, value: string | null) {
  try {
    if (value === null) localStorage.removeItem(key);
    else localStorage.setItem(key, value);
  } catch {
    // Storage unavailable (private mode): the choice just isn't remembered.
  }
}

function useMediaQuery(query: string): boolean {
  const [matches, setMatches] = useState(() =>
    typeof window !== 'undefined' ? window.matchMedia(query).matches : false,
  );
  useEffect(() => {
    const mql = window.matchMedia(query);
    const update = () => setMatches(mql.matches);
    update();
    mql.addEventListener('change', update);
    return () => mql.removeEventListener('change', update);
  }, [query]);
  return matches;
}

interface PreviewPage {
  /** The section (and job, if any) the page edits; null on an overview page. */
  active: PreviewTarget | null;
}

/** Whether the current page shows the preview, and what it edits. */
function usePreviewPage(): PreviewPage | null {
  const { pathname, hash } = useLocation();
  const route = PREVIEW_ROUTES.find(
    (r) => pathname === r.path || pathname.startsWith(`${r.path}/`),
  );
  if (!route) return null;
  if (route.section === null) return { active: null };
  if (route.section === 'experience' && hash.startsWith('job-')) {
    return {
      active: { section: 'experience', entryId: hash.slice('job-'.length) },
    };
  }
  return { active: { section: route.section } };
}

/**
 * The always-available CV preview.
 *
 * Mounted once in the app layout, as a sibling of the main content area. On
 * the dashboard and the CV-data pages it shows the user's full CV, rendered on
 * demand from their profile:
 *   - wide screens: a panel docked to the right of the content, collapsible
 *     to a slim tab;
 *   - narrower screens: a floating "CV Preview" pill that opens it full-screen.
 * On every other page it renders nothing.
 */
export function CVPreviewDock() {
  // Always mounted, so a change made on any page marks the preview stale.
  useInvalidatePreviewOnMutations();

  const page = usePreviewPage();
  if (!page) return null;
  return <CVPreview active={page.active} />;
}

function CVPreview({ active }: { active: PreviewTarget | null }) {
  const navigate = useNavigate();
  const isDocked = useMediaQuery(DOCK_MEDIA_QUERY);
  const isOverview = active === null;

  // Editing pages remember the collapsed state in the browser. An overview
  // page always starts collapsed and does not touch that remembered choice.
  const [editingCollapsed, setEditingCollapsed] = useState(
    () => readStorage(COLLAPSED_KEY) === 'true',
  );
  const [overviewOpen, setOverviewOpen] = useState(false);
  const collapsed = isOverview ? !overviewOpen : editingCollapsed;
  const [templateId, setTemplateId] = useState<string | null>(() =>
    readStorage(TEMPLATE_KEY),
  );
  const [fullscreen, setFullscreen] = useState(false);
  // Docked panel theme picker: a compact list by default, expandable into a
  // thumbnail carousel. Remembered in the browser.
  const [themesExpanded, setThemesExpanded] = useState(
    () => readStorage(THEMES_EXPANDED_KEY) === 'true',
  );
  function toggleThemesExpanded() {
    setThemesExpanded((prev) => {
      const next = !prev;
      writeStorage(THEMES_EXPANDED_KEY, String(next));
      return next;
    });
  }

  // Width the user dragged the docked panel to, remembered in the browser;
  // null = the default for the viewport. This is the preferred width: what is
  // applied is clamped to the current window, so a narrower window never
  // overwrites the remembered value.
  const [preferredWidth, setPanelWidth] = useState<number | null>(
    readStoredWidth,
  );
  const [, setViewportTick] = useState(0);
  const panelWidth =
    preferredWidth === null ? null : clampPanelWidth(preferredWidth);
  const [resizing, setResizing] = useState(false);
  const asideRef = useRef<HTMLElement>(null);
  const dragStart = useRef<{ x: number; width: number } | null>(null);

  // Re-render on window resize so the applied width is re-clamped.
  useEffect(() => {
    const onResize = () => setViewportTick((t) => t + 1);
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, []);

  function commitPanelWidth(width: number | null) {
    const next = width === null ? null : clampPanelWidth(width);
    setPanelWidth(next);
    writeStorage(WIDTH_KEY, next === null ? null : String(next));
  }

  function currentPanelWidth(): number {
    return panelWidth ?? asideRef.current?.offsetWidth ?? 360;
  }

  function handleResizeStart(e: React.PointerEvent<HTMLDivElement>) {
    if (e.button !== 0) return;
    e.preventDefault();
    // Capture the pointer so the drag keeps tracking over the preview frame.
    e.currentTarget.setPointerCapture(e.pointerId);
    dragStart.current = { x: e.clientX, width: currentPanelWidth() };
    setResizing(true);
  }

  function handleResizeMove(e: React.PointerEvent<HTMLDivElement>) {
    const start = dragStart.current;
    if (!start) return;
    // The panel sits on the right, so dragging left makes it wider.
    setPanelWidth(clampPanelWidth(start.width + (start.x - e.clientX)));
  }

  function handleResizeEnd(e: React.PointerEvent<HTMLDivElement>) {
    const start = dragStart.current;
    if (!start) return;
    dragStart.current = null;
    setResizing(false);
    commitPanelWidth(start.width + (start.x - e.clientX));
  }

  function handleResizeKey(e: React.KeyboardEvent<HTMLDivElement>) {
    if (e.key === 'ArrowLeft') {
      e.preventDefault();
      commitPanelWidth(currentPanelWidth() + KEYBOARD_RESIZE_STEP);
    } else if (e.key === 'ArrowRight') {
      e.preventDefault();
      commitPanelWidth(currentPanelWidth() - KEYBOARD_RESIZE_STEP);
    } else if (e.key === 'Home') {
      e.preventDefault();
      commitPanelWidth(null);
    }
  }

  // Which jobs have their highlight accordion open; survives re-renders.
  const expandedEntries = useRef(new Set<string>()).current;

  const templates = useCVTemplates();
  const panelOpen = isDocked && !collapsed;
  const preview = useProfileCVPreview(templateId, panelOpen || fullscreen);

  function chooseTemplate(id: string) {
    setTemplateId(id);
    writeStorage(TEMPLATE_KEY, id);
  }

  // A remembered theme that no longer exists (deleted or deactivated) falls
  // back to the server default instead of leaving the preview in an error.
  const templateList = templates.data;
  useEffect(() => {
    if (!templateId || !templateList) return;
    if (!templateList.some((t) => t.id === templateId)) {
      setTemplateId(null);
      writeStorage(TEMPLATE_KEY, null);
    }
  }, [templateId, templateList]);

  function toggleCollapsed() {
    if (isOverview) {
      setOverviewOpen((open) => !open);
      return;
    }
    setEditingCollapsed((prev) => {
      const next = !prev;
      writeStorage(COLLAPSED_KEY, String(next));
      return next;
    });
  }

  const handleNavigate = useCallback(
    (target: PreviewTarget) => {
      setFullscreen(false);
      if (target.section === 'experience' && target.entryId) {
        navigate({ to: '/experience', hash: `job-${target.entryId}` });
        return;
      }
      navigate({ to: SECTION_PATHS[target.section] });
    },
    [navigate],
  );

  const selectedTemplate = preview.data?.template_id ?? templateId ?? '';

  const body = (className: string) => (
    <PreviewBody
      className={className}
      html={preview.data?.html}
      meta={preview.data?.meta}
      isLoading={preview.isLoading}
      isFetching={preview.isFetching}
      error={preview.error}
      active={active}
      onNavigate={handleNavigate}
      expandedEntries={expandedEntries}
    />
  );

  return (
    <>
      {isDocked &&
        (collapsed ? (
          // A page pulled from a stack: half the screen height, centred on the
          // right edge. Two sheets are tucked under it and fan out on hover
          // (or keyboard focus). Inverted theme colours (black on the light
          // theme, white on the dark theme). The left padding leaves room for
          // the fanned sheets.
          <div className="ml-2 flex h-full shrink-0 items-center pl-4">
            <button
              type="button"
              onClick={toggleCollapsed}
              aria-label="Open CV preview"
              title="Open CV preview"
              className="group relative isolate flex h-1/2 w-12 flex-col items-center justify-center gap-2.5 rounded-md bg-foreground px-0.5 text-background shadow-[0_6px_18px_rgba(24,24,27,0.18)] transition-transform duration-150 hover:-translate-x-[3px] focus:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 motion-reduce:transition-none motion-reduce:hover:translate-x-0 dark:shadow-[0_6px_18px_rgba(0,0,0,0.6)]"
            >
              {/* Sheets behind the front page: hidden under it at rest, fanned
                  out on hover/focus (the further one a beat later). Same
                  colour as the page, so where they overlap it nothing
                  changes. */}
              <span
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 -z-10 rounded-md bg-foreground/55 opacity-0 transition-[translate,rotate,opacity] duration-200 ease-out group-hover:-translate-x-[5px] group-hover:translate-y-1 group-hover:-rotate-[1.5deg] group-hover:opacity-100 group-focus-visible:-translate-x-[5px] group-focus-visible:translate-y-1 group-focus-visible:-rotate-[1.5deg] group-focus-visible:opacity-100 motion-reduce:transition-none"
              />
              <span
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 -z-10 rounded-md bg-foreground/30 opacity-0 transition-[translate,rotate,opacity] duration-200 ease-out group-hover:-translate-x-[9px] group-hover:translate-y-2 group-hover:-rotate-3 group-hover:opacity-100 group-hover:delay-75 group-focus-visible:-translate-x-[9px] group-focus-visible:translate-y-2 group-focus-visible:-rotate-3 group-focus-visible:opacity-100 group-focus-visible:delay-75 motion-reduce:transition-none"
              />
              <FileUser className="h-4 w-4" />
              <span className="flex flex-col items-center gap-0.5 text-[10px] font-semibold leading-snug">
                <span>CV</span>
                <span>Preview</span>
              </span>
            </button>
          </div>
        ) : (
          <>
          {/* Resize handle: fills the gap between the content and the panel.
              Drag, or focus it and use the arrow keys; double-click resets. */}
          <div
            role="separator"
            aria-orientation="vertical"
            aria-label="Resize CV preview"
            aria-valuemin={MIN_PANEL_WIDTH}
            aria-valuemax={clampPanelWidth(MAX_PANEL_WIDTH)}
            aria-valuenow={panelWidth ?? undefined}
            tabIndex={0}
            title="Drag to resize. Double-click to reset."
            onPointerDown={handleResizeStart}
            onPointerMove={handleResizeMove}
            onPointerUp={handleResizeEnd}
            onPointerCancel={handleResizeEnd}
            onDoubleClick={() => commitPanelWidth(null)}
            onKeyDown={handleResizeKey}
            className="group flex h-full w-2 shrink-0 cursor-col-resize touch-none items-center justify-center focus:outline-none"
          >
            <span
              className={`h-12 w-1 rounded-full transition-colors group-hover:bg-primary/60 group-focus-visible:bg-primary ${resizing ? 'bg-primary' : 'bg-border'}`}
            />
          </div>
          <aside
            ref={asideRef}
            aria-label="CV preview"
            style={panelWidth !== null ? { width: `${panelWidth}px` } : undefined}
            className={`flex h-full w-[360px] shrink-0 flex-col overflow-hidden rounded-lg border border-border bg-card/50 backdrop-blur-sm 2xl:w-[460px] ${resizing ? 'select-none' : ''}`}
          >
            <div className="flex shrink-0 items-center gap-2 border-b border-border px-3 py-2.5">
              <h2 className="text-[13px] font-semibold uppercase tracking-wide text-muted-foreground">
                CV Preview
              </h2>
              <div className="ml-auto flex min-w-0 items-center gap-1">
                <select
                  value={selectedTemplate}
                  onChange={(e) => chooseTemplate(e.target.value)}
                  disabled={templates.isLoading || !templateList?.length}
                  aria-label="CV theme"
                  className="min-w-0 max-w-[130px] truncate rounded-md border border-input bg-background px-2 py-1 text-[13px] text-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring disabled:opacity-50"
                >
                  {(templateList ?? []).map((t) => (
                    <option key={t.id} value={t.id}>
                      {t.name}
                    </option>
                  ))}
                </select>
                <button
                  type="button"
                  onClick={toggleThemesExpanded}
                  aria-expanded={themesExpanded}
                  aria-controls="cv-preview-theme-carousel"
                  aria-label={themesExpanded ? 'Hide theme previews' : 'Show theme previews'}
                  title={themesExpanded ? 'Hide theme previews' : 'Show theme previews'}
                  className={`rounded-md p-1.5 transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring ${themesExpanded ? 'bg-muted text-foreground' : 'text-muted-foreground'}`}
                >
                  <GalleryHorizontal className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => setFullscreen(true)}
                  aria-label="View CV full screen"
                  title="View full screen"
                  className="rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
                >
                  <Maximize2 className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={toggleCollapsed}
                  aria-label="Close CV preview"
                  title="Close the CV preview"
                  className="inline-flex shrink-0 items-center gap-1 rounded-md px-2 py-1 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
                >
                  <PanelRightClose className="h-3.5 w-3.5" />
                  Close
                </button>
              </div>
            </div>
            {themesExpanded && (
              <ThemeCarousel
                id="cv-preview-theme-carousel"
                templates={templateList ?? []}
                isLoading={templates.isLoading}
                selectedTemplate={selectedTemplate}
                onSelect={chooseTemplate}
              />
            )}
            <p className="shrink-0 border-b border-border px-3 py-1.5 text-[12px] leading-snug text-muted-foreground">
              Your full CV. Applications use a tailored selection of it.
            </p>
            {/* While full-screen is open the document lives there instead, so
                there is only ever one live preview frame. */}
            {fullscreen ? (
              <div className="min-h-0 flex-1 bg-[#e2e8f0]" />
            ) : (
              body('min-h-0 flex-1')
            )}
          </aside>
          </>
        ))}

      {!isDocked && !fullscreen && (
        <button
          type="button"
          onClick={() => setFullscreen(true)}
          className="fixed bottom-[calc(env(safe-area-inset-bottom)+1rem)] left-1/2 z-30 inline-flex -translate-x-1/2 items-center gap-2 rounded-full border border-border bg-foreground px-4 py-2.5 text-[14px] font-medium text-background shadow-lg transition-opacity hover:opacity-90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2"
        >
          <FileText className="h-4 w-4" />
          CV Preview
        </button>
      )}

      {fullscreen && (
        <FullscreenPreview
          onClose={() => setFullscreen(false)}
          templates={templateList ?? []}
          selectedTemplate={selectedTemplate}
          onSelectTemplate={chooseTemplate}
        >
          {body('h-full w-full')}
        </FullscreenPreview>
      )}
    </>
  );
}

interface PreviewBodyProps {
  className: string;
  html: string | undefined;
  meta: React.ComponentProps<typeof ProfilePreviewFrame>['meta'];
  isLoading: boolean;
  isFetching: boolean;
  error: Error | null;
  active: PreviewTarget | null;
  onNavigate: (target: PreviewTarget) => void;
  expandedEntries: Set<string>;
}

/** The preview document with its loading and error states. */
function PreviewBody({
  className,
  html,
  meta,
  isLoading,
  isFetching,
  error,
  active,
  onNavigate,
  expandedEntries,
}: PreviewBodyProps) {
  if (html) {
    return (
      <div className={`relative ${className}`}>
        <ProfilePreviewFrame
          html={html}
          meta={meta}
          active={active}
          onNavigate={onNavigate}
          expandedEntries={expandedEntries}
          className="h-full w-full"
        />
        {isFetching && (
          <div className="pointer-events-none absolute right-2 top-2 inline-flex items-center gap-1.5 rounded-full bg-background/90 px-2.5 py-1 text-[12px] text-muted-foreground shadow-sm">
            <Loader2 className="h-3 w-3 animate-spin" />
            Updating
          </div>
        )}
        {error && !isFetching && (
          <div className="absolute inset-x-2 top-2 flex items-start gap-1.5 rounded-md border border-destructive/30 bg-background/95 px-2.5 py-2 text-[12px] text-destructive shadow-sm">
            <AlertCircle className="mt-0.5 h-3.5 w-3.5 shrink-0" />
            Could not refresh the preview: {error.message}
          </div>
        )}
      </div>
    );
  }

  return (
    <div
      className={`flex items-center justify-center bg-[#e2e8f0] p-4 text-center ${className}`}
    >
      {error ? (
        <div className="flex max-w-xs items-start gap-2 rounded-md border border-destructive/30 bg-background px-3 py-2 text-left text-[13px] text-destructive">
          <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" />
          Could not load the preview: {error.message}
        </div>
      ) : isLoading ? (
        <span className="inline-flex items-center gap-2 text-[13px] text-slate-600">
          <Loader2 className="h-4 w-4 animate-spin" />
          Rendering your CV...
        </span>
      ) : null}
    </div>
  );
}

interface FullscreenPreviewProps {
  onClose: () => void;
  templates: { id: string; name: string }[];
  selectedTemplate: string;
  onSelectTemplate: (id: string) => void;
  children: React.ReactNode;
}

/** Full-screen CV viewer with the theme picker alongside. */
function FullscreenPreview({
  onClose,
  templates,
  selectedTemplate,
  onSelectTemplate,
  children,
}: FullscreenPreviewProps) {
  const closeRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') onClose();
    }
    window.addEventListener('keydown', onKey);
    closeRef.current?.focus();
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  return (
    <div
      className="fixed inset-0 z-[60] flex flex-col bg-black/80 backdrop-blur-sm"
      role="dialog"
      aria-modal="true"
      aria-label="CV full preview"
      onClick={onClose}
    >
      <div className="flex shrink-0 items-center justify-between gap-3 px-4 py-3">
        <div className="min-w-0">
          <span className="text-[14px] font-medium text-white/90">
            CV Preview
          </span>
          <p className="truncate text-[12px] text-white/60">
            Your full CV. Click a section to edit it.
          </p>
        </div>
        <button
          ref={closeRef}
          type="button"
          onClick={onClose}
          aria-label="Close preview"
          className="shrink-0 rounded-md bg-white/10 p-2 text-white transition-colors hover:bg-white/20 focus:outline-none focus:ring-2 focus:ring-white/50"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      <div
        className="mx-auto flex min-h-0 w-full max-w-5xl flex-1 flex-col gap-3 px-3 pb-[calc(env(safe-area-inset-bottom)+0.75rem)] lg:flex-row lg:justify-center"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Themes: a horizontal strip on small screens, a rail on large. */}
        {templates.length > 0 && (
          <div
            role="group"
            aria-label="CV theme"
            className="flex shrink-0 gap-3 overflow-x-auto rounded-md bg-white/10 p-2 lg:order-last lg:w-40 lg:flex-col lg:overflow-y-auto lg:overflow-x-hidden lg:p-3"
          >
            {templates.map((t) => (
              <ThemeOption
                key={t.id}
                id={t.id}
                name={t.name}
                selected={t.id === selectedTemplate}
                onSelect={() => onSelectTemplate(t.id)}
              />
            ))}
          </div>
        )}
        <div className="min-h-0 w-full max-w-3xl flex-1 overflow-hidden rounded-md bg-white">
          {children}
        </div>
      </div>
    </div>
  );
}

interface ThemeCarouselProps {
  id: string;
  templates: { id: string; name: string }[];
  isLoading: boolean;
  selectedTemplate: string;
  onSelect: (id: string) => void;
}

/** Pixels scrolled per arrow press, as a share of the visible strip. */
const CAROUSEL_PAGE = 0.8;

/**
 * Expanded theme picker of the docked panel (the header's list is the
 * compact one): a horizontal strip of template thumbnails, like the one in
 * the mobile full-screen view. Arrow buttons
 * appear on a side that has more themes to scroll to, and the selected theme
 * is kept in view.
 */
function ThemeCarousel({
  id,
  templates,
  isLoading,
  selectedTemplate,
  onSelect,
}: ThemeCarouselProps) {
  const stripRef = useRef<HTMLDivElement>(null);
  const [canScrollLeft, setCanScrollLeft] = useState(false);
  const [canScrollRight, setCanScrollRight] = useState(false);

  const updateArrows = useCallback(() => {
    const strip = stripRef.current;
    if (!strip) return;
    setCanScrollLeft(strip.scrollLeft > 1);
    setCanScrollRight(strip.scrollLeft + strip.clientWidth < strip.scrollWidth - 1);
  }, []);

  // Re-check when the strip is resized (panel drag) or the themes change.
  useEffect(() => {
    const strip = stripRef.current;
    if (!strip) return;
    updateArrows();
    const observer = new ResizeObserver(updateArrows);
    observer.observe(strip);
    return () => observer.disconnect();
  }, [updateArrows, templates.length]);

  // Keep the selected theme in view. Scrolls the strip only, never the page.
  useEffect(() => {
    const strip = stripRef.current;
    if (!strip || !selectedTemplate) return;
    const item = Array.from(
      strip.querySelectorAll<HTMLElement>('[data-theme-id]'),
    ).find((el) => el.dataset.themeId === selectedTemplate);
    if (!item) return;
    // The strip is the items' offset parent, so offsetLeft is in its
    // scroll-content coordinates.
    const left = item.offsetLeft;
    const right = left + item.offsetWidth;
    if (left < strip.scrollLeft) {
      strip.scrollTo({ left: left - 12 });
    } else if (right > strip.scrollLeft + strip.clientWidth) {
      strip.scrollTo({ left: right - strip.clientWidth + 12 });
    }
  }, [selectedTemplate, templates.length]);

  function scrollByPage(direction: -1 | 1) {
    const strip = stripRef.current;
    if (!strip) return;
    strip.scrollBy({ left: direction * strip.clientWidth * CAROUSEL_PAGE, behavior: 'smooth' });
  }

  if (!isLoading && templates.length === 0) return null;

  const arrowClass =
    'absolute top-1/2 z-10 -translate-y-1/2 rounded-full border border-border bg-background/95 p-1 text-foreground shadow-sm transition-colors hover:bg-muted focus:outline-none focus-visible:ring-2 focus-visible:ring-ring';

  return (
    <div id={id} className="relative shrink-0 border-b border-border">
      <div
        ref={stripRef}
        role="group"
        aria-label="CV theme"
        onScroll={updateArrows}
        className="relative flex snap-x gap-2.5 overflow-x-auto scroll-smooth px-3 py-2.5 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
      >
        {isLoading
          ? Array.from({ length: 5 }, (_, i) => (
              <div key={i} className="w-14 shrink-0" aria-hidden="true">
                <div
                  className="animate-pulse rounded border border-border bg-muted"
                  style={{ aspectRatio: '1 / 1.414' }}
                />
                <div className="mt-1 h-2.5 w-10 animate-pulse rounded bg-muted" />
              </div>
            ))
          : templates.map((t) => (
              <ThemeOption
                key={t.id}
                id={t.id}
                name={t.name}
                selected={t.id === selectedTemplate}
                onSelect={() => onSelect(t.id)}
                variant="panel"
              />
            ))}
      </div>
      {canScrollLeft && (
        <>
          <div className="pointer-events-none absolute inset-y-0 left-0 w-8 bg-gradient-to-r from-card to-transparent" />
          <button
            type="button"
            onClick={() => scrollByPage(-1)}
            aria-label="Previous themes"
            className={`${arrowClass} left-1.5`}
          >
            <ChevronLeft className="h-3.5 w-3.5" />
          </button>
        </>
      )}
      {canScrollRight && (
        <>
          <div className="pointer-events-none absolute inset-y-0 right-0 w-8 bg-gradient-to-l from-card to-transparent" />
          <button
            type="button"
            onClick={() => scrollByPage(1)}
            aria-label="More themes"
            className={`${arrowClass} right-1.5`}
          >
            <ChevronRight className="h-3.5 w-3.5" />
          </button>
        </>
      )}
    </div>
  );
}

function ThemeOption({
  id,
  name,
  selected,
  onSelect,
  variant = 'overlay',
}: {
  id: string;
  name: string;
  selected: boolean;
  onSelect: () => void;
  /** overlay: on the dark full-screen backdrop; panel: in the docked panel. */
  variant?: 'overlay' | 'panel';
}) {
  const { data: thumbnailUrl } = useThumbnailUrl(id);
  const panel = variant === 'panel';
  const frameClass = panel
    ? selected
      ? 'border-primary ring-2 ring-primary/40'
      : 'border-border group-hover:border-foreground/40 group-focus-visible:border-primary'
    : selected
      ? 'border-white ring-2 ring-indigo-400'
      : 'border-white/20 group-hover:border-white/60 group-focus-visible:border-white';
  const labelClass = panel
    ? selected
      ? 'font-semibold text-foreground'
      : 'text-muted-foreground group-hover:text-foreground'
    : selected
      ? 'font-semibold text-white'
      : 'text-white/70';
  return (
    <button
      type="button"
      onClick={onSelect}
      aria-pressed={selected}
      title={name}
      data-theme-id={id}
      className={`group shrink-0 focus:outline-none ${panel ? 'w-14 snap-start' : 'w-16 lg:w-full'}`}
    >
      <div
        className={`overflow-hidden rounded border bg-white transition-all ${frameClass}`}
        style={{ aspectRatio: '1 / 1.414' }}
      >
        {thumbnailUrl ? (
          <img
            src={thumbnailUrl}
            alt=""
            className="h-full w-full object-cover object-top"
          />
        ) : (
          <div className="flex h-full w-full items-center justify-center text-[10px] text-slate-400">
            {name}
          </div>
        )}
      </div>
      <span
        className={`mt-1 block truncate ${panel ? 'text-[11px]' : 'text-[12px]'} ${labelClass}`}
      >
        {name}
      </span>
    </button>
  );
}
