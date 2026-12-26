// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { SettingsLayout } from '@/app/components/settings-layout';
import {
  Bot,
  ChevronDown,
  Eye,
  EyeOff,
  Globe,
  Key,
  List,
  Loader2,
  Plug,
  Save,
  Shield,
  Sliders,
  Trash2,
} from 'lucide-react';
import { toast } from 'sonner';
import { useState } from 'react';
import {
  PlatformAINotice,
  useAIProvider,
  useFetchAIModels,
  useRemoveAIProviderKey,
  useTestAIEndpoint,
  useUpdateAIProvider,
  useValidateAIProvider,
} from '@/app/features/ai-provider';
import {
  ENDPOINT_HINT,
  providerChoices,
  type ProviderOption,
} from '@/app/features/ai-provider/provider-options';

interface AIProviderPanelProps {
  /** First-run screen: fewer controls, and the key is tested on save. */
  setup?: boolean;
  onConnected?: () => void;
}

function SetupLayout({ children }: { children: React.ReactNode }) {
  return <div className="mx-auto w-full max-w-2xl py-6">{children}</div>;
}

export function AIProviderSettingsPage() {
  return <AIProviderPanel />;
}

export function AIProviderPanel({ setup = false, onConnected }: AIProviderPanelProps) {
  const Layout = setup ? SetupLayout : SettingsLayout;
  const aiProvider = useAIProvider();
  const updateAIProvider = useUpdateAIProvider();
  const validateAIProvider = useValidateAIProvider();
  const testAIEndpoint = useTestAIEndpoint();
  const fetchAIModels = useFetchAIModels();
  const removeAIProviderKey = useRemoveAIProviderKey();

  const [selectedProvider, setSelectedProvider] =
    useState<ProviderOption | null>(null);
  const [apiKey, setApiKey] = useState('');
  const [endpointUrl, setEndpointUrl] = useState('');
  const [model, setModel] = useState('');
  const [maxTokens, setMaxTokens] = useState('');
  const [availableModels, setAvailableModels] = useState<
    { id: string; name?: string }[]
  >([]);
  const [showKey, setShowKey] = useState(false);
  const [validationSuccess, setValidationSuccess] = useState(false);
  const [testSuccess, setTestSuccess] = useState(false);

  // Initialize local state from server data.
  const choices = providerChoices(aiProvider.data?.server_provider);
  const savedProvider = aiProvider.data?.provider as ProviderOption | undefined;
  // Nothing is preselected until the user has something to use.
  const currentProvider =
    selectedProvider ?? choices.find((c) => c.value === savedProvider)?.value ?? null;
  const hasExistingKey = aiProvider.data?.has_api_key ?? false;
  const maskedKey = aiProvider.data?.masked_api_key ?? '';
  const existingEndpointUrl = aiProvider.data?.endpoint_url ?? '';
  const existingModel = aiProvider.data?.model ?? '';
  const existingMaxTokens = aiProvider.data?.max_tokens ?? 0;
  // Defaults to true so a stale client talking to an older API keeps working.
  const byokEnabled = aiProvider.data?.byok_enabled ?? true;
  const needsKey = currentProvider !== null && currentProvider !== 'platform';
  const needsEndpoint = currentProvider === 'openai_compatible';

  // Determine if we have enough info to test the endpoint.
  const hasKeyForTest = apiKey || hasExistingKey;
  const hasEndpointForTest = endpointUrl || existingEndpointUrl;
  const canTestEndpoint = needsEndpoint && apiKey && (endpointUrl || existingEndpointUrl);

  function handleProviderChange(provider: ProviderOption) {
    setSelectedProvider(provider);
    setApiKey('');
    setEndpointUrl('');
    setModel('');
    setMaxTokens('');
    setAvailableModels([]);
    setValidationSuccess(false);
    setTestSuccess(false);
    testAIEndpoint.reset();
    fetchAIModels.reset();
  }

  function handleSave(e: React.FormEvent) {
    e.preventDefault();
    setValidationSuccess(false);
    setTestSuccess(false);
    if (!currentProvider) return;

    const params: {
      provider: ProviderOption;
      api_key?: string;
      endpoint_url?: string;
      model?: string;
      max_tokens?: number;
    } = {
      provider: currentProvider,
    };

    if (needsKey && apiKey) {
      params.api_key = apiKey;
    } else if (needsKey && !apiKey && !hasExistingKey) {
      // User needs to provide a key for BYOK providers.
      return;
    }

    if (needsEndpoint) {
      const url = endpointUrl || existingEndpointUrl;
      if (!url) {
        // Endpoint URL is required for openai_compatible.
        return;
      }
      params.endpoint_url = endpointUrl || existingEndpointUrl;
    }

    // Include model preference for BYOK providers.
    if (needsKey) {
      params.model = model || existingModel;
    }

    // Include max tokens override.
    const tokensVal = maxTokens !== '' ? parseInt(maxTokens, 10) : existingMaxTokens;
    if (!isNaN(tokensVal)) {
      params.max_tokens = tokensVal;
    }

    updateAIProvider.mutate(params, {
      onSuccess: () => {
        setApiKey('');
        setEndpointUrl('');
        setModel('');
        setMaxTokens('');
        setAvailableModels([]);
        setSelectedProvider(null);
        if (!setup) {
          toast.success('AI provider settings saved successfully.');
          return;
        }
        if (params.provider === 'platform') {
          onConnected?.();
          return;
        }
        validateAIProvider.mutate(undefined, {
          onSuccess: () => {
            toast.success('Your AI provider is connected.');
            onConnected?.();
          },
        });
      },
    });
  }

  function handleRemoveKey() {
    if (
      !window.confirm(
        'Remove your stored API key?',
      )
    ) {
      return;
    }
    setValidationSuccess(false);
    setTestSuccess(false);
    removeAIProviderKey.mutate(undefined, {
      onSuccess: () => {
        setApiKey('');
        setEndpointUrl('');
        setModel('');
        setMaxTokens('');
        setAvailableModels([]);
        setSelectedProvider(null);
        toast.success('API key removed.');
      },
    });
  }

  function handleValidate() {
    setValidationSuccess(false);
    validateAIProvider.mutate(undefined, {
      onSuccess: () => {
        setValidationSuccess(true);
        setTimeout(() => setValidationSuccess(false), 5000);
      },
    });
  }

  function handleTestEndpoint() {
    setTestSuccess(false);
    testAIEndpoint.mutate(
      {
        api_key: apiKey,
        endpoint_url: endpointUrl || existingEndpointUrl,
      },
      {
        onSuccess: () => {
          setTestSuccess(true);
          setTimeout(() => setTestSuccess(false), 5000);
        },
      },
    );
  }

  function handleFetchModels() {
    if (!currentProvider || currentProvider === 'platform') return;

    const key = apiKey || '';
    if (!key) return;

    const params: {
      provider: 'anthropic' | 'openai' | 'openai_compatible';
      api_key: string;
      endpoint_url?: string;
    } = {
      provider: currentProvider as 'anthropic' | 'openai' | 'openai_compatible',
      api_key: key,
    };

    if (needsEndpoint) {
      params.endpoint_url = endpointUrl || existingEndpointUrl;
    }

    fetchAIModels.mutate(params, {
      onSuccess: (models) => {
        setAvailableModels(models ?? []);
        // If we got models and no model is selected yet, don't auto-select.
        // Let the user pick from the dropdown.
      },
    });
  }

  // Can we fetch models? Need a provider that supports it + an API key.
  const canFetchModels =
    needsKey &&
    apiKey &&
    (currentProvider !== 'openai_compatible' || endpointUrl || existingEndpointUrl);

  const isSaving = updateAIProvider.isPending;
  const isValidating = validateAIProvider.isPending;
  const isTesting = testAIEndpoint.isPending;
  const isFetchingModels = fetchAIModels.isPending;
  const isRemovingKey = removeAIProviderKey.isPending;

  if (aiProvider.isLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (aiProvider.error) {
    return (
      <Layout>
        <div
          className="rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          Failed to load AI provider settings. Please try again later.
        </div>
      </Layout>
    );
  }

  if (!byokEnabled) {
    return (
      <Layout>
        <h2 className="text-[18px] font-semibold text-foreground">AI Provider</h2>
        <p className="mt-1 text-[14px] text-muted-foreground">
          The AI service used for CV generation and polishing.
        </p>
        <PlatformAINotice />
      </Layout>
    );
  }

  return (
    <Layout>
      <h2 className="text-[18px] font-semibold text-foreground">
        {setup ? 'Connect your AI' : 'AI Provider'}
      </h2>
      <p className="mt-1 text-[14px] text-muted-foreground">
        {setup
          ? 'FlairCV uses a language model to read CVs and write tailored ones. Choose the one you want to use. You can change it later in Settings.'
          : 'The model used to read CVs and write tailored ones.'}
      </p>

      {validationSuccess && (
        <div
          className="mt-4 flex items-center gap-2 rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-[14px] text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-300"
          role="status"
        >
          <Shield className="h-4 w-4 shrink-0" />
          API key is valid and working.
        </div>
      )}

      {testSuccess && (
        <div
          className="mt-4 flex items-center gap-2 rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-[14px] text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-300"
          role="status"
        >
          <Plug className="h-4 w-4 shrink-0" />
          Endpoint is reachable and API key is valid.
        </div>
      )}

      {(updateAIProvider.error ??
        validateAIProvider.error ??
        testAIEndpoint.error ??
        removeAIProviderKey.error) && (
        <div
          className="mt-4 rounded-md border border-destructive/30 bg-destructive/5 px-4 py-3 text-[14px] text-destructive"
          role="alert"
        >
          {(
            updateAIProvider.error ??
            validateAIProvider.error ??
            testAIEndpoint.error ??
            removeAIProviderKey.error
          )?.message}
        </div>
      )}

      {/* fetchAIModels errors are shown inline in the model section */}

      <form className="mt-6" onSubmit={handleSave} noValidate autoComplete="off">
        {/* Hidden honeypot to absorb browser autofill for username/email */}
        <input
          type="text"
          name="prevent_autofill_username"
          autoComplete="username"
          tabIndex={-1}
          aria-hidden="true"
          className="absolute h-0 w-0 overflow-hidden opacity-0"
        />
        <input
          type="password"
          name="prevent_autofill_password"
          autoComplete="current-password"
          tabIndex={-1}
          aria-hidden="true"
          className="absolute h-0 w-0 overflow-hidden opacity-0"
        />

        {/* Provider selection */}
        <div className="space-y-3">
          <p className="text-[14px] font-medium text-foreground">
            Select Provider
          </p>
          {choices.map((provider) => (
            <label
              key={provider.value}
              className={`flex cursor-pointer items-start gap-3 rounded-lg border p-4 transition-colors ${
                currentProvider === provider.value
                  ? 'border-primary bg-primary/5'
                  : 'border-border bg-card hover:border-border/80'
              }`}
            >
              <input
                type="radio"
                name="provider"
                value={provider.value}
                checked={currentProvider === provider.value}
                onChange={() => handleProviderChange(provider.value)}
                className="mt-0.5 h-4 w-4 shrink-0 accent-primary"
              />
              <div>
                <p className="text-[15px] font-medium text-foreground">
                  {provider.label}
                </p>
                <p className="mt-0.5 text-[13px] text-muted-foreground">
                  {provider.description}
                </p>
              </div>
            </label>
          ))}
        </div>

        {/* Endpoint URL input (for openai_compatible provider) */}
        {needsEndpoint && (
          <div className="mt-6 rounded-lg border border-border bg-card p-4">
            <div className="flex items-center gap-2">
              <Globe className="h-4 w-4 text-muted-foreground" />
              <p className="text-[14px] font-medium text-foreground">
                Endpoint URL
              </p>
            </div>

            {existingEndpointUrl && !endpointUrl && (
              <p className="mt-2 text-[14px] text-muted-foreground">
                Current endpoint:{' '}
                <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[13px]">
                  {existingEndpointUrl}
                </code>
              </p>
            )}

            <div className="mt-3">
              <input
                type="text"
                inputMode="url"
                name="ai_endpoint_url"
                value={endpointUrl}
                onChange={(e) => setEndpointUrl(e.target.value)}
                placeholder={
                  existingEndpointUrl
                    ? 'Enter new URL to replace existing...'
                    : 'https://api.example.com/v1/chat/completions'
                }
                className="block w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-[14px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                autoComplete="off"
                data-1p-ignore
                data-lpignore="true"
                data-form-type="other"
              />
            </div>

            <p className="mt-2 text-[12px] text-muted-foreground">
              The chat completions URL of your model server. A URL ending in /v1
              gets /chat/completions added. {ENDPOINT_HINT}
            </p>
          </div>
        )}

        {/* API key input (for BYOK providers) */}
        {needsKey && (
          <div className="mt-6 rounded-lg border border-border bg-card p-4">
            <div className="flex items-center gap-2">
              <Key className="h-4 w-4 text-muted-foreground" />
              <p className="text-[14px] font-medium text-foreground">
                API Key
              </p>
            </div>

            {hasExistingKey && maskedKey && !apiKey && (
              <p className="mt-2 text-[14px] text-muted-foreground">
                Current key:{' '}
                <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[13px]">
                  {maskedKey}
                </code>
              </p>
            )}

            <div className="relative mt-3">
              <input
                type={showKey ? 'text' : 'password'}
                name="ai_api_key"
                value={apiKey}
                onChange={(e) => setApiKey(e.target.value)}
                placeholder={
                  hasExistingKey
                    ? 'Enter new key to replace existing...'
                    : currentProvider === 'anthropic'
                      ? 'sk-ant-...'
                      : 'sk-...'
                }
                className="block w-full rounded-md border border-input bg-background px-3 py-2 pr-10 font-mono text-[14px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                autoComplete="new-password"
                data-1p-ignore
                data-lpignore="true"
                data-form-type="other"
              />
              <button
                type="button"
                onClick={() => setShowKey(!showKey)}
                className="absolute right-2 top-1/2 -translate-y-1/2 rounded-md p-1 text-muted-foreground transition-colors hover:text-foreground"
                aria-label={showKey ? 'Hide API key' : 'Show API key'}
              >
                {showKey ? (
                  <EyeOff className="h-4 w-4" />
                ) : (
                  <Eye className="h-4 w-4" />
                )}
              </button>
            </div>

            <p className="mt-2 text-[12px] text-muted-foreground">
              Your API key is encrypted at rest and never logged. It is only
              decrypted in memory when making AI calls.
            </p>
          </div>
        )}

        {/* Model preference (for BYOK providers) */}
        {needsKey && (
          <div className="mt-6 rounded-lg border border-border bg-card p-4">
            <div className="flex items-center gap-2">
              <Bot className="h-4 w-4 text-muted-foreground" />
              <p className="text-[14px] font-medium text-foreground">
                Model
              </p>
              <span className="text-[12px] text-muted-foreground">(optional)</span>
            </div>

            {existingModel && !model && (
              <p className="mt-2 text-[14px] text-muted-foreground">
                Current model:{' '}
                <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[13px]">
                  {existingModel}
                </code>
              </p>
            )}

            <div className="mt-3 flex gap-2">
              {availableModels.length > 0 ? (
                <div className="relative flex-1">
                  <select
                    name="ai_model"
                    value={model}
                    onChange={(e) => setModel(e.target.value)}
                    className="block w-full appearance-none rounded-md border border-input bg-background px-3 py-2 pr-8 font-mono text-[14px] text-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  >
                    <option value="">
                      {existingModel
                        ? `Keep current (${existingModel})`
                        : 'Select a model...'}
                    </option>
                    {availableModels.map((m) => (
                      <option key={m.id} value={m.id}>
                        {m.name ? `${m.name} (${m.id})` : m.id}
                      </option>
                    ))}
                  </select>
                  <ChevronDown className="pointer-events-none absolute right-2 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                </div>
              ) : (
                <input
                  type="text"
                  name="ai_model"
                  value={model}
                  onChange={(e) => setModel(e.target.value)}
                  placeholder={
                    existingModel
                      ? 'Enter new model to replace existing...'
                      : currentProvider === 'anthropic'
                        ? 'e.g. claude-sonnet-5-5'
                        : currentProvider === 'openai'
                          ? 'e.g. gpt-4o'
                          : 'e.g. llama-3.1-70b'
                  }
                  className="block flex-1 rounded-md border border-input bg-background px-3 py-2 font-mono text-[14px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
                  autoComplete="off"
                  data-1p-ignore
                  data-lpignore="true"
                  data-form-type="other"
                />
              )}

              {canFetchModels && (
                <button
                  type="button"
                  onClick={handleFetchModels}
                  disabled={isFetchingModels}
                  className="inline-flex shrink-0 items-center gap-1.5 rounded-md border border-input px-3 py-2 text-[13px] font-medium text-foreground transition-colors hover:bg-muted focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
                  title="Fetch available models from the provider"
                >
                  {isFetchingModels ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <List className="h-3.5 w-3.5" />
                  )}
                  {availableModels.length > 0 ? 'Refresh' : 'Fetch Models'}
                </button>
              )}
            </div>

            {fetchAIModels.error && (
              <p className="mt-2 text-[12px] text-destructive">
                Failed to fetch models: {fetchAIModels.error.message}
              </p>
            )}

            {availableModels.length > 0 && (
              <p className="mt-2 text-[12px] text-muted-foreground">
                {availableModels.length} model{availableModels.length !== 1 ? 's' : ''} available.
                {' '}You can also type a model name manually by clearing the list.
              </p>
            )}

            <p className="mt-2 text-[12px] text-muted-foreground">
              Leave empty to use the provider's default model. The model specified
              in a prompt template will always take priority over this setting.
            </p>
          </div>
        )}

        {/* Max tokens override */}
        <div hidden={setup} className="mt-6 rounded-lg border border-border bg-card p-4">
          <div className="flex items-center gap-2">
            <Sliders className="h-4 w-4 text-muted-foreground" />
            <p className="text-[14px] font-medium text-foreground">
              Max Tokens
            </p>
            <span className="text-[12px] text-muted-foreground">(optional)</span>
          </div>

          {existingMaxTokens > 0 && maxTokens === '' && (
            <p className="mt-2 text-[14px] text-muted-foreground">
              Current override:{' '}
              <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[13px]">
                {existingMaxTokens}
              </code>
            </p>
          )}

          <div className="mt-3">
            <input
              type="number"
              name="ai_max_tokens"
              value={maxTokens}
              onChange={(e) => setMaxTokens(e.target.value)}
              placeholder={existingMaxTokens > 0 ? String(existingMaxTokens) : '0 (use defaults)'}
              min={0}
              max={32000}
              className="block w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-[14px] text-foreground placeholder:text-muted-foreground focus:border-ring focus:outline-none focus:ring-1 focus:ring-ring"
              autoComplete="off"
            />
          </div>

          <p className="mt-2 text-[12px] text-muted-foreground">
            Override the max output tokens for all AI operations. Set to 0 or leave
            empty to use per-operation defaults. Increase this if you use models
            that need more output tokens.
          </p>
        </div>

        {/* Actions */}
        <div className="mt-6 flex items-center gap-3">
          <button
            type="submit"
            disabled={
              isSaving ||
              isValidating ||
              !currentProvider ||
              (needsKey && !apiKey && !hasExistingKey) ||
              (needsEndpoint && !endpointUrl && !existingEndpointUrl)
            }
            className="inline-flex items-center gap-2 rounded-md bg-primary px-4 py-2 text-[15px] font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
          >
            {isSaving ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <Save className="h-4 w-4" />
            )}
            {setup ? 'Save and test' : 'Save'}
          </button>

          {needsKey && hasExistingKey && !needsEndpoint && (
            <button
              type="button"
              onClick={handleValidate}
              disabled={isValidating}
              className="inline-flex items-center gap-2 rounded-md border border-input px-4 py-2 text-[15px] font-medium text-foreground transition-colors hover:bg-muted focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
            >
              {isValidating ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Shield className="h-4 w-4" />
              )}
              Validate Key
            </button>
          )}

          {canTestEndpoint && (
            <button
              type="button"
              onClick={handleTestEndpoint}
              disabled={isTesting}
              className="inline-flex items-center gap-2 rounded-md border border-input px-4 py-2 text-[15px] font-medium text-foreground transition-colors hover:bg-muted focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
            >
              {isTesting ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Plug className="h-4 w-4" />
              )}
              Test Endpoint
            </button>
          )}

          {needsEndpoint && hasExistingKey && hasEndpointForTest && !canTestEndpoint && (
            <button
              type="button"
              onClick={handleValidate}
              disabled={isValidating}
              className="inline-flex items-center gap-2 rounded-md border border-input px-4 py-2 text-[15px] font-medium text-foreground transition-colors hover:bg-muted focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
            >
              {isValidating ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Shield className="h-4 w-4" />
              )}
              Validate Key
            </button>
          )}

          {hasExistingKey && (
            <button
              type="button"
              onClick={handleRemoveKey}
              disabled={isRemovingKey || isSaving}
              className="ml-auto inline-flex items-center gap-2 rounded-md border border-destructive/30 px-4 py-2 text-[15px] font-medium text-destructive transition-colors hover:bg-destructive/5 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none disabled:opacity-50"
            >
              {isRemovingKey ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Trash2 className="h-4 w-4" />
              )}
              Remove Key
            </button>
          )}
        </div>
      </form>
    </Layout>
  );
}
