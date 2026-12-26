// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

/**
 * OSS edition router.
 *
 * In OSS, unauthenticated users go straight to /auth/login (no landing page).
 * Enterprise-only routes (registration, OAuth, password reset, credits) are
 * not included.
 */

import { createRoute, createRouter, redirect } from '@tanstack/react-router';
import { useAuthStore } from './stores/auth-store';
import {
  rootRoute,
  authLoginRoute,
  appLayoutRoute,
  createAppRoutes,
} from './router-base';

const {
  dashboardRoute,
  profileRoute,
  experienceRoute,
  accomplishmentsRoute,
  skillsRoute,
  educationRoute,
  customSectionsRoute,
  customSectionEntriesRoute,
  applicationsRoute,
  applicationsNewRoute,
  applicationDetailRoute,
  promptsRoute,
  settingsProfileRoute,
  settingsAIProviderRoute,
  setupAIRoute,
  settingsStorageRoute,
  settingsTemplatesRoute,
  settingsDangerZoneRoute,
  settingsNotificationsRoute,
  settingsCVPreferencesRoute,
  importCvRoute,
} = createAppRoutes(appLayoutRoute);

// In OSS, '/' redirects to login (or dashboard if authenticated).
const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  beforeLoad: () => {
    const { isAuthenticated } = useAuthStore.getState();
    throw redirect({ to: isAuthenticated ? '/dashboard' : '/auth/login' });
  },
});

const routeTree = rootRoute.addChildren([
  indexRoute,
  authLoginRoute,
  appLayoutRoute.addChildren([
    dashboardRoute,
    profileRoute,
    experienceRoute,
    accomplishmentsRoute,
    skillsRoute,
    educationRoute,
    customSectionsRoute,
    customSectionEntriesRoute,
    applicationsRoute,
    applicationsNewRoute,
    applicationDetailRoute,
    promptsRoute,
    settingsProfileRoute,
    settingsAIProviderRoute,
    setupAIRoute,
    settingsStorageRoute,
    settingsTemplatesRoute,
    settingsDangerZoneRoute,
    settingsNotificationsRoute,
    settingsCVPreferencesRoute,
    importCvRoute,
  ]),
]);

export const router = createRouter({ routeTree });

// Type-safe router declaration for TanStack Router
declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router;
  }
}
