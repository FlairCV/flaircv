// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { Bot, ShieldCheck } from 'lucide-react';

/**
 * Shown in place of the provider form when the deployment has
 * bring-your-own-key switched off (byok_enabled=false on the API).
 * Nothing here is interactive: the account can only use the platform key.
 */
export function PlatformAINotice() {
  return (
    <div className="mt-6 rounded-lg border border-border bg-card p-5">
      <div className="flex items-start gap-3">
        <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary/10">
          <Bot className="h-[18px] w-[18px] text-primary" />
        </div>
        <div className="min-w-0">
          <p className="text-[15px] font-medium text-foreground">Platform AI</p>
          <p className="mt-1 text-[14px] text-muted-foreground">
            Your account uses the platform&apos;s AI service. AI operations are
            billed in credits, and there is nothing to configure here.
          </p>
        </div>
      </div>

      <div className="mt-4 flex items-start gap-2 rounded-md bg-muted/60 px-3 py-2.5 text-[13px] text-muted-foreground">
        <ShieldCheck className="mt-0.5 h-4 w-4 shrink-0" />
        <p>
          This deployment does not store third-party API keys on your behalf. To
          use your own Anthropic, OpenAI or compatible key, run the open-source
          edition on your own infrastructure.
        </p>
      </div>
    </div>
  );
}
