// @vitest-environment jsdom
// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { describe, expect, it, vi } from 'vitest';
import { openLinksInNewTab } from './open-links-in-new-tab';

function previewDoc(body: string) {
  const doc = document.implementation.createHTMLDocument('cv');
  doc.body.innerHTML = body;
  return doc;
}

function click(el: Element) {
  const event = new MouseEvent('click', { bubbles: true, cancelable: true });
  el.dispatchEvent(event);
  return event;
}

describe('openLinksInNewTab', () => {
  it('opens web links in a new tab instead of navigating the preview', () => {
    const open = vi.fn();
    const doc = previewDoc('<p>See <a href="https://example.test/page"><span>the page</span></a></p>');
    openLinksInNewTab(doc, open);

    const event = click(doc.querySelector('span')!);
    expect(event.defaultPrevented).toBe(true);
    expect(open).toHaveBeenCalledWith('https://example.test/page', '_blank', 'noopener,noreferrer');
  });

  it('leaves same-page anchors, other schemes and plain text alone', () => {
    const open = vi.fn();
    const doc = previewDoc('<a href="#skills">Skills</a><a href="mailto:a@b.test">Mail</a><p>Text</p>');
    openLinksInNewTab(doc, open);

    for (const el of Array.from(doc.querySelectorAll('a, p'))) {
      expect(click(el).defaultPrevented).toBe(false);
    }
    expect(open).not.toHaveBeenCalled();
  });

  it('attaches once per document', () => {
    const open = vi.fn();
    const doc = previewDoc('<a href="https://example.test">x</a>');
    openLinksInNewTab(doc, open);
    openLinksInNewTab(doc, open);
    click(doc.querySelector('a')!);
    expect(open).toHaveBeenCalledTimes(1);
  });
});
