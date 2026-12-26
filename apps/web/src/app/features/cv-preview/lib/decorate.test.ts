// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// @vitest-environment jsdom

import { describe, expect, it } from 'vitest';
import {
  HIDDEN_LABEL,
  MAX_VISIBLE_HIGHLIGHTS,
  annotatePreview,
  applyActiveTarget,
  decodeMarkBits,
  decoratePreview,
  resolveClickTarget,
} from './decorate';
import type { PreviewMeta } from './decorate';

const KIND = {
  profile: 0,
  summary: 1,
  accomplishment: 2,
  experience: 3,
  highlight: 4,
  skills: 5,
  education: 6,
  customSection: 7,
  certification: 8,
  customEntry: 9,
};

/** Encodes a marker the way the backend does (markProfilePreview). */
function mark(kind: number, index = 0, sub = 0): string {
  const value = (kind << 20) | (index << 10) | sub;
  let bits = '';
  for (let bit = 23; bit >= 0; bit--) {
    bits += (value >> bit) & 1 ? '\u200C' : '\u200B';
  }
  return `\u2063${bits}\u2063`;
}

/**
 * Builds a preview document the way a template renders marked data. The
 * markup carries no data- attributes at all: everything the preview needs
 * has to come from the invisible markers in the text.
 */
function buildDoc(jobs: { id: string; bullets: number }[], accomplishments = 0) {
  const doc = document.implementation.createHTMLDocument('cv');
  const jobHtml = jobs
    .map(
      (job, i) => `
      <div class="entry">
        <span class="entry-role">${mark(KIND.experience, i)}Role ${job.id}</span>
        ${
          job.bullets > 0
            ? `<ul>${Array.from({ length: job.bullets }, (_, b) => `<li>${mark(KIND.highlight, i, b)}b${b}</li>`).join('')}</ul>`
            : ''
        }
      </div>`,
    )
    .join('');
  doc.body.innerHTML = `
    <header><h1>${mark(KIND.profile)}Name</h1><div>mail@example.com</div></header>
    ${
      accomplishments > 0
        ? `<section><h2>Key Accomplishments</h2><ul>${Array.from(
            { length: accomplishments },
            (_, i) => `<li>${mark(KIND.accomplishment, i)}a${i}</li>`,
          ).join('')}</ul></section>`
        : ''
    }
    ${jobs.length > 0 ? `<section><h2>Experience</h2>${jobHtml}</section>` : ''}
    <section><h2>Skills</h2><table><tr><td>${mark(KIND.skills)}Cloud</td><td>AWS</td></tr></table></section>`;
  return doc;
}

/** The block of one job, as tagged by the preview. */
function entryOf(doc: Document, index: number): Element {
  return doc.querySelector(`[data-cv-entry-index="${index}"]`)!;
}

function metaFor(
  jobs: { id: string; bullets: number; hidden?: boolean; hiddenBullets?: number[] }[],
  accomplishments: boolean[] = [],
): PreviewMeta {
  return {
    experiences: jobs.map((job) => ({
      id: job.id,
      hidden: !!job.hidden,
      details: Array.from({ length: job.bullets }, (_, i) => ({
        id: `${job.id}-d${i}`,
        hidden: !!job.hiddenBullets?.includes(i),
      })),
    })),
    accomplishments: accomplishments.map((hidden, i) => ({ id: `a${i}`, hidden })),
  };
}

const visibleBullets = (entry: Element) =>
  Array.from(entry.querySelectorAll('[data-cv-bullet]')).filter(
    (el) => !el.classList.contains('cvp-collapsed'),
  );

describe('decoratePreview: role-highlight accordion', () => {
  it('shows the first 15 highlights of a job and collapses the rest', () => {
    const jobs = [{ id: 'job-a', bullets: 22 }];
    const doc = buildDoc(jobs);
    decoratePreview(doc, metaFor(jobs), new Set());

    const entry = entryOf(doc, 0);
    expect(visibleBullets(entry)).toHaveLength(MAX_VISIBLE_HIGHLIGHTS);
    // Nothing is removed: every highlight is still in the document.
    expect(entry.querySelectorAll('[data-cv-bullet]')).toHaveLength(22);
    expect(entry.querySelector('.cvp-more')!.textContent).toBe('Show 7 more highlights');
  });

  it('expands and collapses in place, and remembers the state across re-renders', () => {
    const jobs = [{ id: 'job-a', bullets: 16 }];
    const expanded = new Set<string>();
    const doc = buildDoc(jobs);
    decoratePreview(doc, metaFor(jobs), expanded);

    const entry = entryOf(doc, 0);
    const button = entry.querySelector<HTMLButtonElement>('.cvp-more')!;
    expect(button.textContent).toBe('Show 1 more highlight');

    button.click();
    expect(visibleBullets(entry)).toHaveLength(16);
    expect(button.textContent).toBe('Show fewer highlights');
    expect(expanded.has('job-a')).toBe(true);

    // A fresh render of the document (data refresh) keeps it expanded.
    const next = buildDoc(jobs);
    decoratePreview(next, metaFor(jobs), expanded);
    expect(visibleBullets(entryOf(next, 0))).toHaveLength(16);

    button.click();
    expect(visibleBullets(entry)).toHaveLength(MAX_VISIBLE_HIGHLIGHTS);
  });

  it('adds no accordion at 15 or fewer highlights, and never collapses jobs', () => {
    const jobs = [
      { id: 'job-a', bullets: 15 },
      { id: 'job-b', bullets: 3 },
      { id: 'job-c', bullets: 0 },
    ];
    const doc = buildDoc(jobs);
    decoratePreview(doc, metaFor(jobs), new Set());

    expect(doc.querySelectorAll('.cvp-more')).toHaveLength(0);
    expect(doc.querySelectorAll('.cvp-collapsed')).toHaveLength(0);
    expect(doc.querySelectorAll('[data-cv-entry]')).toHaveLength(3);
  });

  it('applies per job', () => {
    const jobs = [
      { id: 'job-a', bullets: 20 },
      { id: 'job-b', bullets: 18 },
    ];
    const doc = buildDoc(jobs);
    decoratePreview(doc, metaFor(jobs), new Set());
    expect(visibleBullets(entryOf(doc, 0))).toHaveLength(15);
    expect(visibleBullets(entryOf(doc, 1))).toHaveLength(15);
    expect(doc.querySelectorAll('.cvp-more')).toHaveLength(2);
  });
});

describe('decoratePreview: hidden labels', () => {
  it('labels a hidden job once and keeps it rendered', () => {
    const jobs = [{ id: 'job-a', bullets: 2, hidden: true, hiddenBullets: [0] }];
    const doc = buildDoc(jobs);
    decoratePreview(doc, metaFor(jobs), new Set());

    const entry = entryOf(doc, 0);
    expect(entry.classList.contains('cvp-hidden')).toBe(true);
    expect(entry.querySelectorAll('.cvp-badge')).toHaveLength(1);
    expect(entry.querySelector('.cvp-badge')!.textContent).toBe(HIDDEN_LABEL);
    expect(entry.querySelectorAll('[data-cv-bullet]')).toHaveLength(2);
  });

  it('labels hidden highlights and hidden accomplishments individually', () => {
    const jobs = [{ id: 'job-a', bullets: 3, hiddenBullets: [1] }];
    const doc = buildDoc(jobs, 3);
    decoratePreview(doc, metaFor(jobs, [false, true, false]), new Set());

    const bullets = doc.querySelectorAll('[data-cv-bullet]');
    expect(Array.from(bullets).map((b) => b.classList.contains('cvp-hidden'))).toEqual([
      false,
      true,
      false,
    ]);
    const items = doc.querySelectorAll('[data-cv-item]');
    expect(Array.from(items).map((b) => b.classList.contains('cvp-hidden'))).toEqual([
      false,
      true,
      false,
    ]);
    expect(doc.querySelectorAll('.cvp-badge')).toHaveLength(2);
  });

  it('re-labels in place when only the hidden flags change', () => {
    const jobs = [{ id: 'job-a', bullets: 17 }];
    const doc = buildDoc(jobs, 2);
    const expanded = new Set<string>();
    decoratePreview(doc, metaFor(jobs, [false, false]), expanded);
    expect(doc.querySelectorAll('.cvp-badge')).toHaveLength(0);

    // The user hides a highlight and an accomplishment: same HTML, new meta.
    decoratePreview(
      doc,
      metaFor([{ id: 'job-a', bullets: 17, hiddenBullets: [2] }], [true, false]),
      expanded,
    );
    expect(doc.querySelectorAll('.cvp-badge')).toHaveLength(2);
    expect(doc.querySelectorAll('.cvp-more')).toHaveLength(1);

    // ...and shows them again: labels go, nothing is duplicated.
    decoratePreview(doc, metaFor(jobs, [false, false]), expanded);
    expect(doc.querySelectorAll('.cvp-badge')).toHaveLength(0);
    expect(doc.querySelectorAll('.cvp-hidden')).toHaveLength(0);
    expect(doc.querySelectorAll('.cvp-more')).toHaveLength(1);
    expect(doc.querySelectorAll('.cvp-collapsed')).toHaveLength(2);
  });

  it('leaves a document without markers untouched', () => {
    const doc = document.implementation.createHTMLDocument('cv');
    doc.body.innerHTML = '<h1>Name</h1><ul><li>one</li></ul>';
    decoratePreview(doc, metaFor([{ id: 'job-a', bullets: 20, hidden: true }]), new Set());
    expect(doc.body.innerHTML).toBe('<h1>Name</h1><ul><li>one</li></ul>');
  });
});

describe('annotatePreview: locating things from the invisible markers', () => {
  it('decodes the fixed vector shared with the backend test', () => {
    // kind 4 (highlight), index 1, sub 17 -> 0100 0000000001 0000010001
    const bits =
      '\u200B\u200C\u200B\u200B' +
      '\u200B\u200B\u200B\u200B\u200B\u200B\u200B\u200B\u200B\u200C' +
      '\u200B\u200B\u200B\u200B\u200B\u200C\u200B\u200B\u200B\u200C';
    expect(decodeMarkBits(bits)).toEqual({ kind: 4, index: 1, sub: 17 });
    expect(mark(4, 1, 17)).toBe(`\u2063${bits}\u2063`);
  });

  it('finds sections, jobs, highlights and accomplishments with no template markup', () => {
    const doc = buildDoc(
      [
        { id: 'job-a', bullets: 2 },
        { id: 'job-b', bullets: 1 },
      ],
      2,
    );
    annotatePreview(doc);

    // Sections are the whole blocks, headings included.
    const section = (name: string) => doc.querySelector(`[data-cv-section="${name}"]`)!;
    expect(section('profile').tagName).toBe('HEADER');
    expect(section('accomplishments').querySelector('h2')!.textContent).toBe('Key Accomplishments');
    expect(section('experience').querySelector('h2')!.textContent).toBe('Experience');
    expect(section('skills').querySelector('h2')!.textContent).toBe('Skills');

    // Each job is its own block, inside the experience section.
    expect(entryOf(doc, 0).className).toBe('entry');
    expect(entryOf(doc, 1).className).toBe('entry');
    expect(entryOf(doc, 0)).not.toBe(entryOf(doc, 1));
    expect(section('experience').contains(entryOf(doc, 1))).toBe(true);

    expect(
      Array.from(doc.querySelectorAll('[data-cv-bullet]')).map((el) => [
        el.tagName,
        el.getAttribute('data-cv-bullet'),
      ]),
    ).toEqual([
      ['LI', '0:0'],
      ['LI', '0:1'],
      ['LI', '1:0'],
    ]);
    expect(doc.querySelectorAll('[data-cv-item]')).toHaveLength(2);
  });

  it('removes the markers from the text', () => {
    const doc = buildDoc([{ id: 'job-a', bullets: 2 }], 1);
    expect(doc.body.textContent).toContain('\u2063');
    annotatePreview(doc);
    expect(doc.body.textContent).not.toMatch(/[\u2063\u200B\u200C]/);
    expect(doc.querySelector('h1')!.textContent).toBe('Name');
    expect(doc.querySelector('[data-cv-bullet="0:1"]')!.textContent).toBe('b1');
  });

  it('keeps a single job separate from its section', () => {
    const doc = buildDoc([{ id: 'job-a', bullets: 1 }]);
    annotatePreview(doc);
    expect(entryOf(doc, 0).className).toBe('entry');
    expect(entryOf(doc, 0).hasAttribute('data-cv-section')).toBe(false);
  });

  it('copes with a flat template: highlights that are not list items or nested in the job', () => {
    const doc = document.implementation.createHTMLDocument('cv');
    doc.body.innerHTML = `
      <h1>${mark(KIND.profile)}Name</h1>
      <div class="exp">
        <h3>${mark(KIND.experience, 0)}Lead</h3>
        ${Array.from({ length: 17 }, (_, b) => `<p>${mark(KIND.highlight, 0, b)}b${b}</p>`).join('')}
        <h3>${mark(KIND.experience, 1)}Dev</h3>
        <p>${mark(KIND.highlight, 1, 0)}old</p>
      </div>`;
    const jobs = [
      { id: 'job-a', bullets: 17, hiddenBullets: [1] },
      { id: 'job-b', bullets: 1, hidden: true },
    ];
    decoratePreview(doc, metaFor(jobs), new Set());

    const bullets = Array.from(doc.querySelectorAll('[data-cv-bullet^="0:"]'));
    expect(bullets).toHaveLength(17);
    expect(bullets.filter((b) => b.classList.contains('cvp-collapsed'))).toHaveLength(2);
    expect(bullets[1]!.classList.contains('cvp-hidden')).toBe(true);
    // The toggle sits right after the job's last highlight.
    expect(bullets[16]!.nextElementSibling!.className).toBe('cvp-more');
    // The hidden job's title is labelled and its highlight dimmed.
    expect(entryOf(doc, 1).querySelector('.cvp-badge')).not.toBeNull();
    expect(doc.querySelector('[data-cv-bullet="1:0"]')!.classList.contains('cvp-hidden')).toBe(true);
    // Clicking a job title still resolves to that job.
    expect(resolveClickTarget(entryOf(doc, 0))).toEqual({ section: 'experience', entryId: 'job-a' });
  });
});

describe('shortcuts and active highlight', () => {
  it('resolves a click on a job to that job, and elsewhere to its section', () => {
    const jobs = [{ id: 'job-a', bullets: 2 }];
    const doc = buildDoc(jobs);
    decoratePreview(doc, metaFor(jobs), new Set());
    expect(resolveClickTarget(doc.querySelector('[data-cv-bullet]'))).toEqual({
      section: 'experience',
      entryId: 'job-a',
    });
    expect(resolveClickTarget(doc.querySelector('[data-cv-section="experience"] h2'))).toEqual({
      section: 'experience',
    });
    expect(resolveClickTarget(doc.querySelector('header h1'))).toEqual({ section: 'profile' });
    expect(resolveClickTarget(doc.body)).toBeNull();
  });

  it('does not navigate when the accordion toggle is clicked', () => {
    const jobs = [{ id: 'job-a', bullets: 16 }];
    const doc = buildDoc(jobs);
    decoratePreview(doc, metaFor(jobs), new Set());
    expect(resolveClickTarget(doc.querySelector('.cvp-more'))).toBeNull();
  });

  it('outlines the active section or job, one at a time', () => {
    const jobs = [
      { id: 'job-a', bullets: 1 },
      { id: 'job-b', bullets: 1 },
    ];
    const doc = buildDoc(jobs);
    decoratePreview(doc, metaFor(jobs), new Set());
    expect(applyActiveTarget(doc, { section: 'skills' }, false)).toBe(true);
    expect(doc.querySelector('.cvp-active')!.getAttribute('data-cv-section')).toBe('skills');

    applyActiveTarget(doc, { section: 'experience', entryId: 'job-b' }, false);
    const active = doc.querySelectorAll('.cvp-active');
    expect(active).toHaveLength(1);
    expect(active[0]!.getAttribute('data-cv-entry')).toBe('job-b');

    // Unknown job falls back to the section.
    applyActiveTarget(doc, { section: 'experience', entryId: 'gone' }, false);
    expect(doc.querySelector('.cvp-active')!.getAttribute('data-cv-section')).toBe('experience');

    expect(applyActiveTarget(doc, null, false)).toBe(false);
    expect(doc.querySelectorAll('.cvp-active')).toHaveLength(0);
  });
});

/**
 * A document with education, certifications and two custom sections, the
 * way a template renders marked data (no data- attributes).
 */
function buildEntriesDoc() {
  const doc = document.implementation.createHTMLDocument('cv');
  doc.body.innerHTML = `
    <header><h1>${mark(KIND.profile)}Name</h1></header>
    <section class="edu"><h2>Education</h2>
      <div class="item"><div class="deg">${mark(KIND.education, 0)}BSc</div><div>MIT</div></div>
      <div class="item"><div class="deg">${mark(KIND.education, 1)}MSc</div><div>ETH</div></div>
    </section>
    <section class="certs"><h2>Certifications</h2>
      <ul><li>${mark(KIND.certification, 0)}CKA</li><li>${mark(KIND.certification, 1)}PMP</li></ul>
    </section>
    <section class="talks"><h2>${mark(KIND.customSection, 0)}Talks</h2>
      <div class="ce"><b>${mark(KIND.customEntry, 0, 0)}GopherCon</b><p>2024</p></div>
      <div class="ce"><b>${mark(KIND.customEntry, 0, 1)}Meetup</b><p>2023</p></div>
    </section>
    <section class="hobbies"><h2>${mark(KIND.customSection, 1)}Hobbies</h2>
      <div class="ce"><b>${mark(KIND.customEntry, 1, 0)}Chess</b></div>
    </section>`;
  return doc;
}

function entriesMeta(overrides: Partial<PreviewMeta> = {}): PreviewMeta {
  return {
    experiences: [],
    accomplishments: [],
    education: [
      { id: 'e0', hidden: false },
      { id: 'e1', hidden: false },
    ],
    certifications: [
      { id: 'c0', hidden: false },
      { id: 'c1', hidden: false },
    ],
    custom_sections: [
      {
        id: 's0',
        hidden: false,
        entries: [
          { id: 's0e0', hidden: false },
          { id: 's0e1', hidden: false },
        ],
      },
      { id: 's1', hidden: false, entries: [{ id: 's1e0', hidden: false }] },
    ],
    ...overrides,
  };
}

describe('education, certifications and custom sections', () => {
  it('finds each entry block and keeps it separate from its section', () => {
    const doc = buildEntriesDoc();
    annotatePreview(doc);

    const edu = doc.querySelectorAll('[data-cv-edu]');
    expect(Array.from(edu).map((el) => el.className)).toEqual(['item', 'item']);
    expect(doc.querySelector('section.edu')!.getAttribute('data-cv-section')).toBe('education');

    // Certifications are their own block, edited on the education page.
    expect(doc.querySelector('section.certs')!.getAttribute('data-cv-section')).toBe('education');
    expect(
      Array.from(doc.querySelectorAll('[data-cv-cert]')).map((el) => el.tagName),
    ).toEqual(['LI', 'LI']);

    expect(doc.querySelector('section.talks')!.getAttribute('data-cv-custom')).toBe('0');
    expect(doc.querySelector('section.hobbies')!.getAttribute('data-cv-custom')).toBe('1');
    expect(
      Array.from(doc.querySelectorAll('[data-cv-custom-entry]')).map((el) => [
        el.className,
        el.getAttribute('data-cv-custom-entry'),
      ]),
    ).toEqual([
      ['ce', '0:0'],
      ['ce', '0:1'],
      ['ce', '1:0'],
    ]);
    expect(doc.body.textContent).not.toMatch(/[\u2063\u200B\u200C]/);
  });

  it('labels hidden education, certification and custom section entries', () => {
    const doc = buildEntriesDoc();
    const meta = entriesMeta();
    meta.education![1]!.hidden = true;
    meta.certifications![0]!.hidden = true;
    meta.custom_sections![0]!.entries[1]!.hidden = true;
    decoratePreview(doc, meta, new Set());

    const hiddenOf = (selector: string) =>
      Array.from(doc.querySelectorAll(selector)).map((el) => el.classList.contains('cvp-hidden'));
    expect(hiddenOf('[data-cv-edu]')).toEqual([false, true]);
    expect(hiddenOf('[data-cv-cert]')).toEqual([true, false]);
    expect(hiddenOf('[data-cv-custom-entry]')).toEqual([false, true, false]);
    expect(doc.querySelectorAll('.cvp-badge')).toHaveLength(3);

    // A multi-line entry gets the label on top; a one-line entry inline.
    const eduBadge = doc.querySelector('[data-cv-edu="1"]')!.firstElementChild!;
    expect(eduBadge.classList.contains('cvp-badge-block')).toBe(true);
    const certBadge = doc.querySelector('[data-cv-cert="0"]')!.lastElementChild!;
    expect(certBadge.className).toBe('cvp-badge');
    expect(certBadge.textContent).toBe(HIDDEN_LABEL);
  });

  it('labels a hidden custom section once and dims its entries', () => {
    const doc = buildEntriesDoc();
    const meta = entriesMeta();
    meta.custom_sections![1]!.hidden = true;
    meta.custom_sections![1]!.entries[0]!.hidden = true;
    decoratePreview(doc, meta, new Set());

    const hobbies = doc.querySelector('section.hobbies')!;
    expect(hobbies.classList.contains('cvp-hidden')).toBe(true);
    expect(hobbies.querySelectorAll('.cvp-badge')).toHaveLength(1);
    expect(hobbies.firstElementChild!.classList.contains('cvp-badge-block')).toBe(true);
    expect(doc.querySelector('section.talks')!.classList.contains('cvp-hidden')).toBe(false);
  });

  it('re-labels in place when only the hidden flags change', () => {
    const doc = buildEntriesDoc();
    const meta = entriesMeta();
    meta.education![0]!.hidden = true;
    meta.custom_sections![0]!.hidden = true;
    decoratePreview(doc, meta, new Set());
    expect(doc.querySelectorAll('.cvp-badge')).toHaveLength(2);

    decoratePreview(doc, entriesMeta(), new Set());
    expect(doc.querySelectorAll('.cvp-badge')).toHaveLength(0);
    expect(doc.querySelectorAll('.cvp-hidden')).toHaveLength(0);
  });

  it('resolves clicks on entries to their section page', () => {
    const doc = buildEntriesDoc();
    decoratePreview(doc, entriesMeta(), new Set());
    expect(resolveClickTarget(doc.querySelector('[data-cv-cert="1"]'))).toEqual({
      section: 'education',
    });
    expect(resolveClickTarget(doc.querySelector('[data-cv-custom-entry="1:0"] b'))).toEqual({
      section: 'custom',
    });
  });
});
