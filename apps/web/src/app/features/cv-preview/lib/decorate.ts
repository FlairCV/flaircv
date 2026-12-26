// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

/**
 * Decoration of the rendered CV preview document.
 *
 * The CV HTML comes from the same templates that produce the PDF, and those
 * templates are authored elsewhere (the templates repository, the platform
 * admin, user imports), so the preview cannot rely on any markup in them.
 *
 * Instead the server marks the *data*: each text the preview needs to locate
 * (job titles, role highlights, accomplishments, one text per section) is
 * prefixed with an invisible token of zero-width characters. This module
 * reads those tokens out of the rendered document, removes them, and tags the
 * elements they were found in with `data-cv-*` attributes. Everything the
 * preview adds on top — the role-highlight accordion, hidden labels, hover
 * outlines, click shortcuts and the active highlight — then works from those
 * attributes, for any template.
 */

/** Role highlights shown per job before the "show more" accordion. */
export const MAX_VISIBLE_HIGHLIGHTS = 15;

export const HIDDEN_LABEL = 'Hidden – not used for generated CVs';

/** Sections a template can mark with `data-cv-section`. */
export type PreviewSection =
  | 'profile'
  | 'summary'
  | 'accomplishments'
  | 'experience'
  | 'education'
  | 'custom'
  | 'skills';

export interface PreviewItemMeta {
  id: string;
  hidden: boolean;
}

export interface PreviewExperienceMeta {
  id: string;
  hidden: boolean;
  details: PreviewItemMeta[];
}

export interface PreviewCustomSectionMeta {
  id: string;
  hidden: boolean;
  entries: PreviewItemMeta[];
}

export interface PreviewMeta {
  experiences: PreviewExperienceMeta[];
  accomplishments: PreviewItemMeta[];
  /** Education entries (degrees), in render order. */
  education?: PreviewItemMeta[];
  /** Certifications, in render order. */
  certifications?: PreviewItemMeta[];
  /** Custom sections, in render order. */
  custom_sections?: PreviewCustomSectionMeta[];
}

/** What the preview should outline: a whole section or one job. */
export interface PreviewTarget {
  section: PreviewSection;
  /** Work experience ID, when a single job is targeted. */
  entryId?: string;
}

// --- Invisible markers -----------------------------------------------------
//
// Token layout, mirrored by markProfilePreview in the backend
// (internal/service/cv_profile_preview.go): U+2063, then 24 bits written as
// U+200B (0) / U+200C (1) — 4 bits kind, 10 bits index, 10 bits sub-index,
// most significant bit first — then U+2063.

const MARK_PATTERN = /\u2063([\u200B\u200C]{24})\u2063/g;

/** Marker kinds. Values are part of the wire format shared with the backend. */
const MARK_KIND = {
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
} as const;

export interface PreviewMark {
  kind: number;
  index: number;
  sub: number;
}

/** Decodes the 24 marker bits of one token. */
export function decodeMarkBits(bits: string): PreviewMark {
  let value = 0;
  for (const ch of bits) value = (value << 1) | (ch === '\u200C' ? 1 : 0);
  return {
    kind: value >> 20,
    index: (value >> 10) & 0x3ff,
    sub: value & 0x3ff,
  };
}

interface LocatedMark extends PreviewMark {
  el: Element;
}

/** Which section a mark belongs to; marks with the same key share a section. */
function sectionKeyOf(mark: PreviewMark): string {
  switch (mark.kind) {
    case MARK_KIND.profile:
      return 'profile';
    case MARK_KIND.summary:
      return 'summary';
    case MARK_KIND.accomplishment:
      return 'accomplishments';
    case MARK_KIND.experience:
    case MARK_KIND.highlight:
      return 'experience';
    case MARK_KIND.skills:
      return 'skills';
    case MARK_KIND.education:
      return 'education';
    case MARK_KIND.certification:
      return 'certifications';
    default:
      // Custom section titles and their entries.
      return `custom:${mark.index}`;
  }
}

/** The `data-cv-section` value for a section key. */
function sectionNameOf(key: string): PreviewSection {
  if (key.startsWith('custom:')) return 'custom';
  // Certifications are edited on the education page.
  if (key === 'certifications') return 'education';
  return key as PreviewSection;
}

/** Same item: marks that identify the same rendered entry. */
function sameItem(a: PreviewMark, b: PreviewMark): boolean {
  return a.kind === b.kind && a.index === b.index && a.sub === b.sub;
}

/** Entry-level marks: the attribute each kind tags its entry block with. */
const ENTRY_ATTRIBUTE: Partial<Record<number, string>> = {
  [MARK_KIND.education]: 'data-cv-edu',
  [MARK_KIND.certification]: 'data-cv-cert',
  [MARK_KIND.customEntry]: 'data-cv-custom-entry',
};

/**
 * Climbs from `start` to the largest ancestor that `accept` still allows,
 * never reaching <body>.
 */
function climb(
  doc: Document,
  start: Element,
  accept: (candidate: Element) => boolean,
): Element {
  let el = start;
  while (
    el.parentElement &&
    el.parentElement !== doc.body &&
    el.parentElement !== doc.documentElement &&
    accept(el.parentElement)
  ) {
    el = el.parentElement;
  }
  return el;
}

/** The list item (or equivalent) that holds one marked text. */
function itemElement(el: Element): Element {
  return el.closest('li') ?? el;
}

/**
 * Reads the invisible markers out of the document, strips them from the
 * text, and tags the elements they identify:
 *
 *   data-cv-section="<name>"   the block of one section
 *   data-cv-entry-index="<i>"  the block of job i
 *   data-cv-bullet="<i>:<j>"   role highlight j of job i
 *   data-cv-item="<i>"         accomplishment i
 *   data-cv-edu="<i>"          education entry i
 *   data-cv-cert="<i>"         certification i
 *   data-cv-custom="<i>"       the block of custom section i
 *   data-cv-custom-entry="<i>:<j>"  entry j of custom section i
 *
 * The blocks are found structurally: a section is the largest element around
 * its marked text that contains no other section's text, and a job is the
 * largest element around its title that contains no other job's title. That
 * holds for any reasonable template without the template knowing about it.
 *
 * Runs once per document; later calls are no-ops.
 */
export function annotatePreview(doc: Document) {
  const body = doc.body;
  if (!body || body.hasAttribute('data-cvp-annotated')) return;
  body.setAttribute('data-cvp-annotated', '');

  // 1. Collect the marks and remove the tokens from the text.
  const marks: LocatedMark[] = [];
  const walker = doc.createTreeWalker(body, 4 /* NodeFilter.SHOW_TEXT */);
  const textNodes: Text[] = [];
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if ((node as Text).data.includes('\u2063')) textNodes.push(node as Text);
  }
  for (const node of textNodes) {
    const parent = node.parentElement;
    if (!parent) continue;
    node.data = node.data.replace(MARK_PATTERN, (_token, bits: string) => {
      marks.push({ ...decodeMarkBits(bits), el: parent });
      return '';
    });
  }
  if (marks.length === 0) return;

  // 2. Sections.
  const firstByKey = new Map<string, LocatedMark>();
  for (const mark of marks) {
    const key = sectionKeyOf(mark);
    if (!firstByKey.has(key)) firstByKey.set(key, mark);
  }
  const sectionEls = new Map<string, Element>();
  for (const [key, first] of firstByKey) {
    const others = marks.filter((m) => sectionKeyOf(m) !== key);
    const el = climb(
      doc,
      first.el,
      (candidate) => !others.some((m) => candidate.contains(m.el)),
    );
    el.setAttribute('data-cv-section', sectionNameOf(key));
    if (key.startsWith('custom:')) {
      el.setAttribute('data-cv-custom', key.slice('custom:'.length));
    }
    sectionEls.set(key, el);
  }

  // 3. Jobs: the block around each job title.
  const titles = marks.filter((m) => m.kind === MARK_KIND.experience);
  const experienceSection = sectionEls.get('experience');
  const foreign = marks.filter((m) => sectionKeyOf(m) !== 'experience');
  for (const title of titles) {
    const otherTitles = titles.filter((m) => m !== title);
    const otherJobHighlights = marks.filter(
      (m) => m.kind === MARK_KIND.highlight && m.index !== title.index,
    );
    const el = climb(
      doc,
      title.el,
      (candidate) =>
        candidate !== experienceSection &&
        !otherTitles.some((m) => candidate.contains(m.el)) &&
        !otherJobHighlights.some((m) => candidate.contains(m.el)) &&
        !foreign.some((m) => candidate.contains(m.el)),
    );
    el.setAttribute('data-cv-entry-index', String(title.index));
  }

  // 4. Education, certification and custom section entries: the largest
  //    block around the marked text that holds no other mark and is not the
  //    section itself. `data-cvp-own` records whether the block is just the
  //    marked text's element, so labels can go inline there.
  for (const mark of marks) {
    const attribute = ENTRY_ATTRIBUTE[mark.kind];
    if (!attribute) continue;
    const section = sectionEls.get(sectionKeyOf(mark));
    const others = marks.filter((m) => !sameItem(m, mark));
    const el = climb(
      doc,
      mark.el,
      (candidate) =>
        candidate !== section && !others.some((m) => candidate.contains(m.el)),
    );
    if (el === section) continue;
    el.setAttribute(
      attribute,
      mark.kind === MARK_KIND.customEntry
        ? `${mark.index}:${mark.sub}`
        : String(mark.index),
    );
    if (el === mark.el) el.setAttribute('data-cvp-own', '');
  }

  // 5. Role highlights and accomplishments.
  for (const mark of marks) {
    if (mark.kind === MARK_KIND.highlight) {
      itemElement(mark.el).setAttribute(
        'data-cv-bullet',
        `${mark.index}:${mark.sub}`,
      );
    } else if (mark.kind === MARK_KIND.accomplishment) {
      itemElement(mark.el).setAttribute('data-cv-item', String(mark.index));
    }
  }
}

const STYLE_ID = 'cvp-style';

const STYLE = `
  [data-cv-section], [data-cv-entry-index] {
    cursor: pointer;
    border-radius: 4px;
    outline: 2px solid transparent;
    outline-offset: 4px;
    transition: outline-color 120ms ease;
  }
  [data-cv-section]:hover { outline-color: rgba(79, 70, 229, 0.28); }
  [data-cv-entry-index]:hover { outline-color: rgba(79, 70, 229, 0.45); }
  /* Outline only: no fill, so the CV's own colours are never tinted. */
  .cvp-active {
    outline-color: #4f46e5 !important;
  }
  .cvp-hidden, .cvp-hidden * { color: #9ca3af !important; }
  .cvp-hidden img { opacity: 0.5; }
  .cvp-badge, .cvp-hidden .cvp-badge {
    display: inline-block;
    font: 600 8pt/1.5 system-ui, -apple-system, 'Segoe UI', sans-serif;
    letter-spacing: 0;
    text-transform: none;
    white-space: nowrap;
    color: #92400e !important;
    background: #fef3c7;
    border: 1px solid #fcd34d;
    border-radius: 999px;
    padding: 0 8px;
    margin-left: 6px;
    vertical-align: middle;
  }
  .cvp-badge-block { display: block; width: fit-content; margin: 0 0 4px 0; }
  .cvp-collapsed { display: none !important; }
  .cvp-more {
    display: inline-block;
    font: 600 8.5pt/1.5 system-ui, -apple-system, 'Segoe UI', sans-serif;
    color: #4338ca;
    background: #eef2ff;
    border: 1px solid #c7d2fe;
    border-radius: 999px;
    padding: 2px 12px;
    margin: 4px 0 2px 0;
    cursor: pointer;
  }
  .cvp-more:hover { background: #e0e7ff; }
`;

function ensureStyle(doc: Document) {
  if (doc.getElementById(STYLE_ID)) return;
  const style = doc.createElement('style');
  style.id = STYLE_ID;
  style.textContent = STYLE;
  (doc.head ?? doc.documentElement).appendChild(style);
}

function badge(doc: Document, block: boolean): HTMLElement {
  const el = doc.createElement('span');
  el.className = block ? 'cvp-badge cvp-badge-block' : 'cvp-badge';
  el.textContent = HIDDEN_LABEL;
  return el;
}

function moreLabel(hiddenCount: number, expanded: boolean): string {
  if (expanded) return 'Show fewer highlights';
  return `Show ${hiddenCount} more highlight${hiddenCount === 1 ? '' : 's'}`;
}

/**
 * Collapses role highlights beyond the first {@link MAX_VISIBLE_HIGHLIGHTS}
 * of one job behind a toggle. `expandedEntries` remembers which jobs the user
 * expanded so the state survives a re-render of the preview.
 */
function applyHighlightAccordion(
  doc: Document,
  entry: Element | undefined,
  entryKey: string,
  bullets: Element[],
  expandedEntries: Set<string>,
) {
  if (bullets.length <= MAX_VISIBLE_HIGHLIGHTS) return;

  const extra = bullets.slice(MAX_VISIBLE_HIGHLIGHTS);
  const setExpanded = (expanded: boolean) => {
    for (const el of extra) el.classList.toggle('cvp-collapsed', !expanded);
    button.textContent = moreLabel(extra.length, expanded);
    button.setAttribute('aria-expanded', String(expanded));
  };

  const button = doc.createElement('button');
  button.type = 'button';
  button.className = 'cvp-more';
  button.addEventListener('click', (event) => {
    event.preventDefault();
    event.stopPropagation();
    const next = !expandedEntries.has(entryKey);
    if (next) expandedEntries.add(entryKey);
    else expandedEntries.delete(entryKey);
    setExpanded(next);
  });

  // Place the toggle right after the list that holds the highlights: after
  // the <ul>/<ol> when they are list items, otherwise after the last one.
  const last = bullets[bullets.length - 1];
  const list = last?.closest('ul, ol');
  const anchor = list ?? last;
  if (anchor?.parentElement) {
    anchor.parentElement.insertBefore(button, anchor.nextSibling);
  } else {
    entry?.appendChild(button);
  }

  setExpanded(expandedEntries.has(entryKey));
}

/** Removes everything a previous {@link decoratePreview} call added. */
function clearDecoration(doc: Document) {
  doc.querySelectorAll('.cvp-badge, .cvp-more').forEach((el) => el.remove());
  doc
    .querySelectorAll('.cvp-hidden, .cvp-collapsed')
    .forEach((el) => el.classList.remove('cvp-hidden', 'cvp-collapsed'));
}

/**
 * Decorates the preview document: accordion per job and labels on items
 * hidden from generated CVs.
 *
 * Safe to call repeatedly on the same document. Hiding or showing an item
 * changes only the meta, not the rendered HTML, so the document is not
 * reloaded and has to be re-decorated in place.
 */
export function decoratePreview(
  doc: Document,
  meta: PreviewMeta | undefined,
  expandedEntries: Set<string>,
) {
  if (!doc.body) return;
  ensureStyle(doc);
  annotatePreview(doc);
  clearDecoration(doc);

  const experiences = meta?.experiences ?? [];

  // Role highlights grouped by job, in render order.
  const bulletsByJob = new Map<number, { sub: number; el: Element }[]>();
  doc.querySelectorAll('[data-cv-bullet]').forEach((el) => {
    const [job, sub] = (el.getAttribute('data-cv-bullet') ?? '')
      .split(':')
      .map(Number);
    if (job === undefined || sub === undefined) return;
    if (Number.isNaN(job) || Number.isNaN(sub)) return;
    const list = bulletsByJob.get(job) ?? [];
    list.push({ sub, el });
    bulletsByJob.set(job, list);
  });

  // Jobs: the id for shortcuts, and the label when the whole job is hidden.
  const entryByJob = new Map<number, Element>();
  doc.querySelectorAll('[data-cv-entry-index]').forEach((entry) => {
    const job = Number(entry.getAttribute('data-cv-entry-index'));
    entryByJob.set(job, entry);
    const expMeta = experiences[job];
    if (expMeta) entry.setAttribute('data-cv-entry', expMeta.id);
    else entry.removeAttribute('data-cv-entry');

    if (expMeta?.hidden) {
      // One label for the whole job; its highlights are dimmed, not labelled.
      entry.classList.add('cvp-hidden');
      entry.insertBefore(badge(doc, true), entry.firstChild);
    }
  });

  for (const [job, bullets] of bulletsByJob) {
    const expMeta = experiences[job];
    for (const { sub, el } of bullets) {
      if (expMeta?.hidden) {
        el.classList.add('cvp-hidden');
      } else if (expMeta?.details[sub]?.hidden) {
        el.classList.add('cvp-hidden');
        el.appendChild(badge(doc, false));
      }
    }
    applyHighlightAccordion(
      doc,
      entryByJob.get(job),
      expMeta?.id ?? `index-${job}`,
      bullets.map((b) => b.el),
      expandedEntries,
    );
  }

  const accomplishments = meta?.accomplishments ?? [];
  doc.querySelectorAll('[data-cv-item]').forEach((item) => {
    const index = Number(item.getAttribute('data-cv-item'));
    if (accomplishments[index]?.hidden) {
      item.classList.add('cvp-hidden');
      item.appendChild(badge(doc, false));
    }
  });

  const education = meta?.education ?? [];
  doc.querySelectorAll('[data-cv-edu]').forEach((entry) => {
    const index = Number(entry.getAttribute('data-cv-edu'));
    if (education[index]?.hidden) labelHiddenEntry(doc, entry);
  });

  const certifications = meta?.certifications ?? [];
  doc.querySelectorAll('[data-cv-cert]').forEach((entry) => {
    const index = Number(entry.getAttribute('data-cv-cert'));
    if (certifications[index]?.hidden) labelHiddenEntry(doc, entry);
  });

  // Custom sections: one label for a hidden section (its entries are dimmed,
  // not labelled), otherwise one per hidden entry.
  const customSections = meta?.custom_sections ?? [];
  const hiddenSections = new Set<number>();
  doc.querySelectorAll('[data-cv-custom]').forEach((section) => {
    const index = Number(section.getAttribute('data-cv-custom'));
    if (customSections[index]?.hidden) {
      hiddenSections.add(index);
      section.classList.add('cvp-hidden');
      section.insertBefore(badge(doc, true), section.firstChild);
    }
  });
  doc.querySelectorAll('[data-cv-custom-entry]').forEach((entry) => {
    const [section, sub] = (entry.getAttribute('data-cv-custom-entry') ?? '')
      .split(':')
      .map(Number);
    if (section === undefined || sub === undefined) return;
    if (hiddenSections.has(section)) return;
    if (customSections[section]?.entries[sub]?.hidden) {
      labelHiddenEntry(doc, entry);
    }
  });
}

/**
 * Dims an entry hidden from generated CVs and labels it: inline after the
 * text when the entry is a single element, otherwise as a block on top.
 */
function labelHiddenEntry(doc: Document, entry: Element) {
  entry.classList.add('cvp-hidden');
  if (entry.hasAttribute('data-cvp-own')) {
    entry.appendChild(badge(doc, false));
  } else {
    entry.insertBefore(badge(doc, true), entry.firstChild);
  }
}

function findTarget(doc: Document, target: PreviewTarget): Element | null {
  if (target.entryId) {
    const entry = Array.from(doc.querySelectorAll('[data-cv-entry]')).find(
      (el) => el.getAttribute('data-cv-entry') === target.entryId,
    );
    if (entry) return entry;
  }
  return doc.querySelector(`[data-cv-section="${target.section}"]`);
}

/**
 * Outlines the section (or job) being edited and, when `scroll` is set,
 * scrolls the preview document to it. Returns whether a target was found.
 */
export function applyActiveTarget(
  doc: Document,
  target: PreviewTarget | null,
  scroll: boolean,
): boolean {
  doc
    .querySelectorAll('.cvp-active')
    .forEach((el) => el.classList.remove('cvp-active'));
  if (!target) return false;

  const el = findTarget(doc, target);
  if (!el) return false;
  el.classList.add('cvp-active');

  if (scroll) {
    // Scroll the preview document itself; scrollIntoView would also scroll
    // the surrounding app page.
    const scroller = doc.scrollingElement ?? doc.documentElement;
    const top = el.getBoundingClientRect().top + scroller.scrollTop - 24;
    scroller.scrollTo({ top: Math.max(0, top), behavior: 'smooth' });
  }
  return true;
}

/**
 * Resolves a click inside the preview document to the section or job it
 * landed on. Returns null for clicks outside any marked region.
 */
export function resolveClickTarget(element: Element | null): PreviewTarget | null {
  if (!element) return null;
  if (element.closest('.cvp-more')) return null;

  const sectionEl = element.closest('[data-cv-section]');
  const entryEl = element.closest('[data-cv-entry]');
  const entryId = entryEl?.getAttribute('data-cv-entry') || undefined;

  if (entryEl && entryId) {
    return { section: 'experience', entryId };
  }
  const section = sectionEl?.getAttribute('data-cv-section');
  if (!section) return null;
  return { section: section as PreviewSection };
}
