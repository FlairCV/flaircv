// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export type ProviderOption = 'platform' | 'anthropic' | 'openai' | 'openai_compatible';

export interface ProviderChoice {
  value: ProviderOption;
  label: string;
  description: string;
}

export const OWN_KEY_PROVIDERS: ProviderChoice[] = [
  {
    value: 'anthropic',
    label: 'Anthropic (Claude)',
    description: 'Use your own Anthropic API key.',
  },
  {
    value: 'openai',
    label: 'OpenAI (GPT)',
    description: 'Use your own OpenAI API key.',
  },
  {
    value: 'openai_compatible',
    label: 'OpenAI Compatible',
    description:
      'Use any OpenAI-compatible endpoint, such as Ollama, LM Studio, Together AI, Azure OpenAI or vLLM.',
  },
];
