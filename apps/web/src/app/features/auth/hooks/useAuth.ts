// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation } from '@tanstack/react-query';
import { useRouter } from '@tanstack/react-router';
import { apiClient } from '@/lib/api';
import { useAuthStore } from '@/app/stores/auth-store';
import type { components } from '@flaircv/api-client';

type UserSummary = components['schemas']['UserSummary'];
type AuthResponse = components['schemas']['AuthResponse'];
type LoginChallengeResponse = components['schemas']['LoginChallengeResponse'];

/**
 * The shared API contract lets a login answer 202 with a challenge (an
 * emailed confirmation code). Only the enterprise edition ever sends one;
 * this edition issues the session directly.
 */
function isAuthResponse(data: AuthResponse | LoginChallengeResponse): data is AuthResponse {
  return 'access_token' in data.data;
}

/** Maps an API UserSummary to the auth store's User shape. */
function mapUser(apiUser: UserSummary) {
  return {
    id: apiUser.id,
    email: apiUser.email,
    aiProvider: apiUser.ai_provider,
    storageProvider: apiUser.storage_provider,
    hasPassword: apiUser.has_password,
  };
}

/** Hook for user login. Stores tokens and redirects to dashboard. */
export function useLogin() {
  const { setTokens, setUser } = useAuthStore();
  const router = useRouter();

  return useMutation({
    mutationFn: async (params: { email: string; password: string }) => {
      const { data, error } = await apiClient.POST('/api/v1/auth/login', {
        body: { email: params.email, password: params.password },
      });

      if (error) {
        throw new Error(error.error.message);
      }

      if (!isAuthResponse(data)) {
        throw new Error('Login confirmation codes are not available in this edition.');
      }

      return data;
    },
    onSuccess: (data) => {
      setTokens(data.data.access_token, data.data.refresh_token);
      setUser(mapUser(data.data.user));
      router.navigate({ to: '/dashboard' });
    },
  });
}

/** Hook for user logout. Calls API, clears store, redirects to login. */
export function useLogout() {
  const { accessToken, refreshToken, logout } = useAuthStore();
  const router = useRouter();

  return useMutation({
    mutationFn: async () => {
      if (!refreshToken) return;

      // Best-effort server call. Even if it fails, we clear local state.
      await apiClient.POST('/api/v1/auth/logout', {
        body: { refresh_token: refreshToken },
        headers: { Authorization: `Bearer ${accessToken}` },
      });
    },
    onSettled: () => {
      // Always clear local state, even if server call failed.
      logout();
      router.navigate({ to: '/auth/login' });
    },
  });
}

/**
 * Attempts to refresh the access token using the stored refresh token.
 * Returns the new tokens on success, or null on failure.
 * This is called by the auth middleware, not directly by components.
 */
export async function refreshAccessToken(): Promise<{
  accessToken: string;
  refreshToken: string;
} | null> {
  const { refreshToken } = useAuthStore.getState();
  if (!refreshToken) return null;

  const { data, error } = await apiClient.POST('/api/v1/auth/refresh', {
    body: { refresh_token: refreshToken },
  });

  if (error) {
    // Refresh failed — force logout.
    useAuthStore.getState().logout();
    return null;
  }

  const newTokens = {
    accessToken: data.data.access_token,
    refreshToken: data.data.refresh_token,
  };

  useAuthStore.getState().setTokens(newTokens.accessToken, newTokens.refreshToken);
  return newTokens;
}
