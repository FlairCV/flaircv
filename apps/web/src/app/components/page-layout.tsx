// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { ArrowLeft } from 'lucide-react';
import { Link } from '@tanstack/react-router';
import { cn } from '@/lib/utils';
import { SidebarToggle } from './sidebar-context';

// ── Page Header ─────────────────────────────────────────────
// On mobile the sidebar burger is inlined next to the title (no top bar).
// Detail pages pass `backHref` — the back arrow takes the burger's slot.
// Stacks title above actions on mobile, side-by-side on sm+.
// Descriptions are desktop-only by default; `mobileDescription` opts in to
// rendering it full-width below the title row instead of hidden.

interface PageHeaderProps {
  title: string;
  description?: string;
  /** Show the description on mobile, full-width below the title row. */
  mobileDescription?: boolean;
  /** Renders a back arrow in the leading slot instead of the mobile burger. */
  backHref?: string;
  /** aria-label for the back arrow. */
  backLabel?: string;
  className?: string;
  children?: React.ReactNode; // action buttons
}

export function PageHeader({
  title,
  description,
  mobileDescription,
  backHref,
  backLabel,
  className,
  children,
}: PageHeaderProps) {
  return (
    <div
      className={cn(
        'flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between',
        className,
      )}
    >
      <div className="min-w-0">
        <div className="flex min-w-0 items-start gap-1">
          {backHref ? (
            <Link
              to={backHref as never}
              className="mt-0.5 shrink-0 rounded-md p-2 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring"
              aria-label={backLabel ?? 'Go back'}
            >
              <ArrowLeft className="h-5 w-5" />
            </Link>
          ) : (
            <SidebarToggle />
          )}
          <div className="min-w-0">
            <h1 className="truncate text-[22px] font-semibold tracking-tight text-foreground sm:text-[26px]">
              {title}
            </h1>
            {description && (
              <p className="mt-1 hidden text-[15px] text-muted-foreground sm:block">
                {description}
              </p>
            )}
          </div>
        </div>
        {description && mobileDescription && (
          <p className="mt-1.5 text-[13px] leading-relaxed text-muted-foreground sm:hidden">
            {description}
          </p>
        )}
      </div>
      {children && (
        <div className="flex items-center gap-2">{children}</div>
      )}
    </div>
  );
}

// ── Entry Card ──────────────────────────────────────────────
// Card with optional selection checkbox and action buttons.
// Desktop: content and actions side-by-side.
// Mobile: actions below content.

interface EntryCardProps {
  selected?: boolean;
  className?: string;
  children: React.ReactNode;
  actions?: React.ReactNode;
}

export function EntryCard({
  selected,
  className,
  children,
  actions,
}: EntryCardProps) {
  return (
    <div
      className={cn(
        'group rounded-lg border bg-card transition-colors hover:border-border/80',
        selected
          ? 'border-primary/40 bg-primary/[0.02]'
          : 'border-border',
        className,
      )}
    >
      <div className="p-3 sm:p-4">
        <div className="sm:flex sm:items-start sm:justify-between sm:gap-3">
          <div className="min-w-0 flex-1">{children}</div>
          {actions && (
            <div className="hidden shrink-0 items-center gap-1 sm:flex">
              {actions}
            </div>
          )}
        </div>
        {actions && (
          <div className="mt-2 flex items-center gap-1 sm:hidden">
            {actions}
          </div>
        )}
      </div>
    </div>
  );
}

// ── Form Card ───────────────────────────────────────────────
// Responsive padding wrapper for create/edit forms.

interface FormCardProps {
  children: React.ReactNode;
  className?: string;
}

export function FormCard({ children, className }: FormCardProps) {
  return (
    <div
      className={cn(
        'mt-4 rounded-lg border border-border bg-card p-4 sm:mt-6 sm:p-6',
        className,
      )}
    >
      {children}
    </div>
  );
}

// ── Field Header ────────────────────────────────────────────
// Label + optional action (e.g. AI Polish button). Stacks on mobile.

interface FieldHeaderProps {
  htmlFor?: string;
  label: string;
  hint?: string; // e.g. "(optional)"
  children?: React.ReactNode; // right-side actions
}

export function FieldHeader({
  htmlFor,
  label,
  hint,
  children,
}: FieldHeaderProps) {
  return (
    <div className="mb-1.5 flex flex-col gap-1.5 sm:flex-row sm:items-center sm:justify-between">
      <label
        htmlFor={htmlFor}
        className="block text-[14px] font-medium text-foreground"
      >
        {label}
        {hint && (
          <>
            {' '}
            <span className="font-normal text-muted-foreground">{hint}</span>
          </>
        )}
      </label>
      {children && (
        <div className="flex items-center gap-3">{children}</div>
      )}
    </div>
  );
}

// ── Detail Line ─────────────────────────────────────────────
// Bullet-point item with text + action buttons.
// Mobile: actions below text (full width, always visible).
// Desktop: actions right-aligned on same row, hover-reveal.

interface DetailLineProps {
  children: React.ReactNode; // text content
  actions?: React.ReactNode; // action buttons
  polished?: React.ReactNode; // polished/AI version below text
  suggestion?: React.ReactNode; // inline AI suggestion panel
}

export function DetailLine({
  children,
  actions,
  polished,
  suggestion,
}: DetailLineProps) {
  return (
    <li className="rounded-md px-2 py-1.5 transition-colors hover:bg-muted/50">
      <div className="flex items-start gap-2">
        <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-muted-foreground/40" />
        <span className="min-w-0 flex-1 text-[14px] leading-relaxed text-foreground">
          {children}
        </span>
        {/* Desktop: inline right-aligned */}
        {actions && (
          <div className="hidden shrink-0 items-center gap-0.5 sm:flex">
            {actions}
          </div>
        )}
      </div>
      {polished && <div className="mt-1 ml-3.5">{polished}</div>}
      {/* Mobile: actions below text */}
      {actions && (
        <div className="mt-1 ml-3.5 flex items-center gap-0.5 sm:hidden">
          {actions}
        </div>
      )}
      {suggestion && <div className="mt-1.5 ml-3.5">{suggestion}</div>}
    </li>
  );
}
