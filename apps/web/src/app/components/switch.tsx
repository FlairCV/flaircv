// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

interface SwitchProps {
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  disabled?: boolean;
  /** `md` for settings pages, `sm` for compact rows such as rail cards. */
  size?: 'sm' | 'md';
  'aria-label'?: string;
  'aria-labelledby'?: string;
  className?: string;
}

const sizes = {
  md: { track: 'h-6 w-11', thumb: 'h-5 w-5', on: 'translate-x-[22px]', off: 'translate-x-0.5' },
  sm: { track: 'h-5 w-9', thumb: 'h-4 w-4', on: 'translate-x-[18px]', off: 'translate-x-0.5' },
} as const;

/** On/off toggle with `role="switch"`. */
export function Switch({
  checked,
  onCheckedChange,
  disabled,
  size = 'md',
  className = '',
  ...aria
}: SwitchProps) {
  const s = sizes[size];
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      disabled={disabled}
      onClick={() => onCheckedChange(!checked)}
      className={`relative inline-flex shrink-0 items-center rounded-full transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:opacity-50 ${s.track} ${
        checked ? 'bg-primary' : 'bg-muted-foreground/30'
      } ${className}`}
      {...aria}
    >
      <span
        className={`inline-block rounded-full bg-background shadow transition-transform ${s.thumb} ${
          checked ? s.on : s.off
        }`}
      />
    </button>
  );
}
