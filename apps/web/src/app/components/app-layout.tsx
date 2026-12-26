// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useRef, useState } from 'react';
import { useLocation } from '@tanstack/react-router';
import { motion, AnimatePresence } from 'motion/react';
import { AppSidebar } from './app-sidebar';
import { SidebarProvider } from './sidebar-context';
import { CVPreviewDock } from '@/app/features/cv-preview';
import { FeedbackBubble } from '@/features/enterprise';

interface AppLayoutProps {
  children: React.ReactNode;
}

const SIDEBAR_MINIMISED_KEY = 'flaircv-sidebar-minimised';

/**
 * Main application layout with floating glassmorphism sidebar.
 * The sidebar floats inside the viewport with padding, backdrop-blur,
 * and a thin border — not touching the viewport edges.
 *
   * Mobile: sidebar hidden, opened via the burger button in each page's
   * PageHeader, with an animated overlay. No dedicated top bar.
 * Desktop: sidebar visible by default, can be minimised to icon rail.
 */
export function AppLayout({ children }: AppLayoutProps) {
  const [sidebarOpen, setSidebarOpen] = useState(() =>
    typeof window !== 'undefined'
      ? window.matchMedia('(min-width: 1024px)').matches
      : false,
  );

  // Desktop minimised state — persisted to localStorage.
  const [minimised, setMinimised] = useState(() => {
    if (typeof window === 'undefined') return false;
    return localStorage.getItem(SIDEBAR_MINIMISED_KEY) === 'true';
  });

  function toggleMinimised() {
    setMinimised((prev) => {
      const next = !prev;
      localStorage.setItem(SIDEBAR_MINIMISED_KEY, String(next));
      return next;
    });
  }

  // Close sidebar on route change — only on mobile (< lg breakpoint).
  const { pathname } = useLocation();
  const prevPathRef = useRef(pathname);

  useEffect(() => {
    // Skip the initial render — only react to actual route changes.
    if (prevPathRef.current === pathname) return;
    prevPathRef.current = pathname;

    if (typeof window !== 'undefined' && !window.matchMedia('(min-width: 1024px)').matches) {
      setSidebarOpen(false);
    }
  }, [pathname]);

  const toggleMobileSidebar = () => setSidebarOpen((v) => !v);

  return (
    <SidebarProvider value={{ mobileSidebarOpen: sidebarOpen, toggleMobileSidebar }}>
    <div className="flex h-screen overflow-hidden bg-background lg:p-2">
      {/* Skip-to-content link (WCAG 2.1 AA) */}
      <a href="#main-content" className="skip-to-content">
        Skip to content
      </a>

      {/* Mobile overlay */}
      <AnimatePresence>
        {sidebarOpen && (
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2 }}
            className="fixed inset-0 z-40 bg-black/20 backdrop-blur-sm lg:hidden"
            onClick={() => setSidebarOpen(false)}
            aria-hidden="true"
          />
        )}
      </AnimatePresence>

      {/* Floating sidebar — glassmorphism surface, separated from viewport edges */}
      <div className="z-50 lg:relative lg:z-10 lg:h-full">
        <div className="fixed inset-y-0 left-0 p-2 lg:static lg:h-full lg:p-0">
          <AppSidebar
            collapsed={!sidebarOpen}
            minimised={minimised}
            onToggle={() => setSidebarOpen(!sidebarOpen)}
            onToggleMinimise={toggleMinimised}
          />
        </div>
      </div>

      {/* Main content area */}
      <div className="flex flex-1 flex-col overflow-hidden bg-background lg:ml-2 lg:rounded-lg lg:border lg:border-border lg:bg-card/50 lg:backdrop-blur-sm">
        {/* Scrollable content */}
        <main
          id="main-content"
          className="flex-1 overflow-y-auto"
          role="main"
        >
          <div className="mx-auto max-w-6xl px-3 py-4 sm:px-4 sm:py-6 lg:px-8">
            {children}
          </div>
        </main>
      </div>

      {/* CV preview: docked panel on wide screens, floating pill otherwise.
          Renders nothing outside the dashboard and the CV-data pages. */}
      <CVPreviewDock />

      {/* Enterprise-only feedback bubble (null-stubbed in OSS builds). */}
      {FeedbackBubble && <FeedbackBubble />}
    </div>
    </SidebarProvider>
  );
}
