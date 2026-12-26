// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { OWN_KEY_PROVIDERS, type ProviderChoice } from './provider-base';

export type { ProviderOption, ProviderChoice } from './provider-base';

/** Extra help under the endpoint field. */
export const ENDPOINT_HINT: string =
  'For Ollama on the machine running FlairCV, use http://host.docker.internal:11434/v1 and type any text as the API key.';

/** The server's own key is offered only when its environment holds one. */
export function providerChoices(serverProvider?: string): ProviderChoice[] {
  if (!serverProvider) return OWN_KEY_PROVIDERS;
  const name = serverProvider === 'anthropic' ? 'Anthropic' : 'OpenAI';
  return [
    {
      value: 'platform',
      label: 'Server default',
      description: `Use the ${name} key from the server's .env file.`,
    },
    ...OWN_KEY_PROVIDERS,
  ];
}
