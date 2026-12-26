// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { spawnSync } from 'node:child_process';

function tsc(project) {
  console.log(`tsc --noEmit -p ${project}`);
  const r = spawnSync('tsc', ['--noEmit', '-p', project], { stdio: 'inherit', shell: true });
  if (r.status !== 0) process.exit(r.status ?? 1);
}

tsc('tsconfig.json');
