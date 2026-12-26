// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import path from 'node:path';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// API backend URL: defaults to localhost for local dev, overridden in Docker.
const apiTarget = process.env.VITE_API_TARGET || 'http://localhost:8080';

export default defineConfig({
  plugins: [
    react(),
    tailwindcss(),
  ],
  resolve: {
    alias: [
      // Must come before the general '@' alias so it matches first.
      {
        find: '@/features/enterprise',
        replacement: path.resolve(__dirname, 'src/app/features/enterprise-stub.ts'),
      },
      { find: '@', replacement: path.resolve(__dirname, './src') },
    ],
  },
  define: {
    'import.meta.env.VITE_EDITION': JSON.stringify(
      process.env.VITE_EDITION || 'oss',
    ),
  },
  server: {
    port: 3000,
    host: true, // Listen on all interfaces (needed in Docker)
    proxy: {
      '/api': {
        target: apiTarget,
        changeOrigin: true,
      },
      '/webhooks': {
        target: apiTarget,
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    sourcemap: true,
  },
  test: {
    exclude: [
      '**/node_modules/**',
      '**/dist/**',
    ],
  },
});
