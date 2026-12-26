// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

const MARKER = 'data-links-new-tab';

/**
 * Makes web links inside a previewed document (e.g. a CV in an iframe) open in
 * a new browser tab instead of replacing the preview. Preview frames are
 * sandboxed without popups, so the parent page opens the tab. Same-page
 * anchors (`#...`) and other schemes behave as before.
 *
 * Call it on every load of the frame: a new `srcDoc` is a new document.
 */
export function openLinksInNewTab(doc: Document, open: typeof window.open = window.open.bind(window)) {
  const root = doc.documentElement;
  if (!root || root.hasAttribute(MARKER)) return;
  root.setAttribute(MARKER, '');

  doc.addEventListener('click', (event) => {
    // Elements of the frame aren't instances of this window's classes, so no
    // instanceof checks here.
    const target = event.target as Element | null;
    const anchor = target?.closest?.('a[href]') as HTMLAnchorElement | null;
    if (!anchor) return;
    let url: URL;
    try {
      url = new URL(anchor.getAttribute('href') ?? '', doc.baseURI);
    } catch {
      return;
    }
    if (url.protocol !== 'http:' && url.protocol !== 'https:') return;
    event.preventDefault();
    open(url.href, '_blank', 'noopener,noreferrer');
  });
}
