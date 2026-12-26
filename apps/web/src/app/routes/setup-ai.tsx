// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { Link, useNavigate } from '@tanstack/react-router';
import { AIProviderPanel } from './settings/ai-provider';

/** The one-time screen a new self-hosted install opens to connect a model. */
export function SetupAIPage() {
  const navigate = useNavigate();

  return (
    <>
      <AIProviderPanel setup onConnected={() => void navigate({ to: '/dashboard' })} />
      <p className="mx-auto w-full max-w-2xl text-[14px]">
        <Link to="/dashboard" className="text-muted-foreground underline underline-offset-4">
          Skip for now
        </Link>
      </p>
    </>
  );
}
