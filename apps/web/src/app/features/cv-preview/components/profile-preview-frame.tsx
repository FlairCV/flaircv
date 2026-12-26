// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useRef, useState } from 'react';
import {
  applyActiveTarget,
  decoratePreview,
  resolveClickTarget,
} from '../lib/decorate';
import type { PreviewMeta, PreviewTarget } from '../lib/decorate';

/** A4 page width in CSS pixels (210mm at 96dpi). */
const A4_WIDTH_PX = 794;

/** Adds the grey desk + page shadow around the document, like the PDF view. */
function wrapWithPageBorder(html: string): string {
  const pageStyle = `<style>
    html { background: #e2e8f0; overflow-x: hidden; }
    body { box-shadow: 0 1px 4px rgba(0,0,0,0.15), 0 0 0 1px rgba(0,0,0,0.06); }
  </style>`;
  if (html.includes('</head>')) {
    return html.replace('</head>', pageStyle + '</head>');
  }
  return pageStyle + html;
}

function targetKey(target: PreviewTarget | null): string {
  if (!target) return '';
  return `${target.section}:${target.entryId ?? ''}`;
}

interface ProfilePreviewFrameProps {
  html: string;
  meta: PreviewMeta | undefined;
  /** Section or job to outline and scroll to. */
  active: PreviewTarget | null;
  /** Called when the user clicks a section or job in the preview. */
  onNavigate: (target: PreviewTarget) => void;
  /** Jobs whose highlight accordion is expanded; shared across re-renders. */
  expandedEntries: Set<string>;
  className?: string;
}

/**
 * The full CV in a scaled A4 frame. The document renders at its true page
 * width and is scaled down to the container, so it never scrolls sideways;
 * vertical scrolling happens inside the frame.
 *
 * The frame is sandboxed without scripts: the CV HTML can come from a
 * user-imported template, so nothing in it may execute. All interactivity is
 * attached from here, onto the frame's document.
 */
export function ProfilePreviewFrame({
  html,
  meta,
  active,
  onNavigate,
  expandedEntries,
  className,
}: ProfilePreviewFrameProps) {
  const wrapperRef = useRef<HTMLDivElement>(null);
  const iframeRef = useRef<HTMLIFrameElement>(null);
  const [containerWidth, setContainerWidth] = useState(0);
  const [pageWidth, setPageWidth] = useState(A4_WIDTH_PX);

  // Latest values for the load handler, which must not be re-bound per render.
  const metaRef = useRef(meta);
  metaRef.current = meta;
  const activeRef = useRef(active);
  activeRef.current = active;
  const onNavigateRef = useRef(onNavigate);
  onNavigateRef.current = onNavigate;

  /** Scroll position of the previous document, restored after a re-render. */
  const lastScrollTop = useRef(0);
  /** The target last scrolled to, so a data refresh does not jump the view. */
  const lastScrolledKey = useRef('');

  useEffect(() => {
    const el = wrapperRef.current;
    if (!el) return;
    const update = () => setContainerWidth(el.clientWidth);
    update();
    const observer = new ResizeObserver(update);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  function handleFrameLoad() {
    let doc: Document | null | undefined;
    try {
      doc = iframeRef.current?.contentDocument;
    } catch {
      doc = null;
    }
    if (!doc) return;

    setPageWidth(
      Math.max(
        doc.documentElement?.scrollWidth ?? 0,
        doc.body?.scrollWidth ?? 0,
        A4_WIDTH_PX,
      ),
    );

    decoratePreview(doc, metaRef.current, expandedEntries);

    doc.addEventListener('click', (event) => {
      // Never follow links inside the CV; the preview is navigation only.
      event.preventDefault();
      const target = resolveClickTarget(event.target as Element | null);
      if (target) onNavigateRef.current(target);
    });

    const scroller = doc.scrollingElement ?? doc.documentElement;
    doc.addEventListener(
      'scroll',
      () => {
        lastScrollTop.current = scroller.scrollTop;
      },
      { passive: true },
    );

    // A refresh of the same view keeps the reader's place; a new target
    // (different page or job) scrolls to it.
    const key = targetKey(activeRef.current);
    const isNewTarget = key !== lastScrolledKey.current;
    if (!isNewTarget) scroller.scrollTop = lastScrollTop.current;
    applyActiveTarget(doc, activeRef.current, isNewTarget);
    lastScrolledKey.current = key;
  }

  // Hiding or showing an item changes the meta but not the HTML, so the
  // frame does not reload: re-apply the labels to the document in place.
  useEffect(() => {
    let doc: Document | null | undefined;
    try {
      doc = iframeRef.current?.contentDocument;
    } catch {
      doc = null;
    }
    if (!doc || doc.readyState !== 'complete' || !doc.body?.childElementCount) {
      return;
    }
    decoratePreview(doc, meta, expandedEntries);
  }, [meta, expandedEntries]);

  // The route changed without a re-render of the document: move the outline.
  const activeKey = targetKey(active);
  useEffect(() => {
    let doc: Document | null | undefined;
    try {
      doc = iframeRef.current?.contentDocument;
    } catch {
      doc = null;
    }
    if (!doc || doc.readyState !== 'complete') return;
    const isNewTarget = activeKey !== lastScrolledKey.current;
    applyActiveTarget(doc, activeRef.current, isNewTarget);
    lastScrolledKey.current = activeKey;
  }, [activeKey]);

  const iframeWidth = Math.max(pageWidth, containerWidth || 0);
  const scale =
    containerWidth > 0 ? Math.min(1, containerWidth / iframeWidth) : 1;

  return (
    <div
      ref={wrapperRef}
      className={`overflow-hidden bg-[#e2e8f0] ${className ?? ''}`}
    >
      {containerWidth > 0 && (
        <iframe
          ref={iframeRef}
          onLoad={handleFrameLoad}
          srcDoc={wrapWithPageBorder(html)}
          title="CV Preview"
          sandbox="allow-same-origin"
          className="block"
          style={{
            width: `${iframeWidth}px`,
            height: `calc(100% / ${scale})`,
            transform: `scale(${scale})`,
            transformOrigin: 'top left',
            border: 'none',
          }}
        />
      )}
    </div>
  );
}
