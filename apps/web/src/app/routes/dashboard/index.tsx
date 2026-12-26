// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect } from 'react';
import { Link, useNavigate } from '@tanstack/react-router';
import { Bot } from 'lucide-react';
import { useAIProvider } from '@/app/features/ai-provider';
import { DashboardView } from '@/app/features/dashboard/components/dashboard-view';

const SETUP_SHOWN_KEY = 'flaircv-ai-setup-shown';
// Only the self-hosted router has this page; the other edition's types don't.
const SETUP_PATH: string = '/setup/ai';

export function DashboardPage() {
  const navigate = useNavigate();
  const { data } = useAIProvider();
  const missing = !!data && data.provider === 'platform' && !data.server_provider;

  // Open the setup screen once; after that the notice below is the reminder.
  useEffect(() => {
    if (!missing || localStorage.getItem(SETUP_SHOWN_KEY)) return;
    localStorage.setItem(SETUP_SHOWN_KEY, '1');
    void navigate({ to: SETUP_PATH });
  }, [missing, navigate]);

  return (
    <DashboardView
      notice={
        missing && (
          <div className="mb-4 flex flex-wrap items-center gap-3 rounded-xl border border-primary/30 bg-primary/5 p-4">
            <Bot className="h-5 w-5 shrink-0 text-primary" />
            <p className="min-w-0 flex-1 text-[14px] text-foreground">
              Connect your AI to import CVs and generate tailored ones.
            </p>
            <Link
              to={SETUP_PATH}
              className="rounded-md bg-primary px-3 py-1.5 text-[14px] font-medium text-primary-foreground hover:bg-primary/90"
            >
              Connect your AI
            </Link>
          </div>
        )
      }
    />
  );
}
