// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { Link, useMatchRoute } from '@tanstack/react-router';
import {
  AlertTriangle,
  Bell,
  Bot,
  FileText,
  HardDrive,
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { SidebarToggle } from './sidebar-context';

interface SettingsNavItem {
  label: string;
  href: string;
  icon: React.ComponentType<{ className?: string }>;
  destructive?: boolean;
}

const settingsNavItems: SettingsNavItem[] = [
  { label: 'AI Provider', href: '/settings/ai-provider', icon: Bot },
  { label: 'CV Generation', href: '/settings/cv-preferences', icon: FileText },
  { label: 'Storage', href: '/settings/storage', icon: HardDrive },
  { label: 'Notifications', href: '/settings/notifications', icon: Bell },
  {
    label: 'Danger Zone',
    href: '/settings/danger-zone',
    icon: AlertTriangle,
    destructive: true,
  },
];

interface SettingsLayoutProps {
  children: React.ReactNode;
}

export function SettingsLayout({ children }: SettingsLayoutProps) {
  const matchRoute = useMatchRoute();

  return (
    <div>
      <div className="flex items-center gap-1">
        <SidebarToggle />
        <h1 className="text-[22px] font-semibold tracking-tight text-foreground sm:text-[26px]">
          Settings
        </h1>
      </div>
      <div className="mt-6 lg:flex lg:gap-8">
      {/* Desktop side nav */}
      <nav
        className="hidden shrink-0 lg:block lg:w-[200px]"
        aria-label="Settings navigation"
      >
        <div className="sticky top-6 flex flex-col gap-0.5">
          {settingsNavItems.map((item) => {
            const isActive = matchRoute({ to: item.href });
            return (
              <Link
                key={item.href}
                to={item.href}
                className={cn(
                  'flex items-center gap-2.5 rounded-md px-3 py-2 text-[14px] font-medium transition-colors',
                  isActive
                    ? 'bg-accent text-foreground'
                    : item.destructive
                      ? 'text-muted-foreground hover:bg-destructive/5 hover:text-destructive'
                      : 'text-muted-foreground hover:bg-accent/50 hover:text-foreground',
                )}
                aria-current={isActive ? 'page' : undefined}
              >
                <item.icon className={cn('h-4 w-4 shrink-0', item.destructive && isActive && 'text-destructive')} />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </div>
      </nav>

      {/* Mobile horizontal nav */}
      <nav
        className="mb-6 -mx-3 overflow-x-auto px-3 sm:-mx-4 sm:px-4 lg:hidden"
        aria-label="Settings navigation"
      >
        <div className="flex gap-1 border-b border-border pb-px">
          {settingsNavItems.map((item) => {
            const isActive = matchRoute({ to: item.href });
            return (
              <Link
                key={item.href}
                to={item.href}
                className={cn(
                  'inline-flex shrink-0 items-center gap-1.5 border-b-2 px-3 py-2 text-[13px] font-medium transition-colors',
                  isActive
                    ? 'border-foreground text-foreground'
                    : 'border-transparent text-muted-foreground hover:border-border hover:text-foreground',
                )}
                aria-current={isActive ? 'page' : undefined}
              >
                <item.icon className="h-3.5 w-3.5 shrink-0" />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </div>
      </nav>

      {/* Content area */}
      <div className="min-w-0 flex-1">{children}</div>
      </div>
    </div>
  );
}
