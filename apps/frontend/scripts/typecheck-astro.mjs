#!/usr/bin/env bun
// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Ejecuta `tsc --noEmit --runExternalCode` componiendo el `tsconfig.json` del
// workspace actual con el content mapper de Astro de TypeScript 7.1.
//
// Por qué se compone aquí y no en `packages/config/tsconfig.astro.json`:
// `oxlint --type-aware` (oxlint-tsgolint) parsea cada `tsconfig.json` sin
// `--runExternalCode` y aborta con `tsconfig-error` si el fichero declara
// `contentMappers`. Componerlo en este envoltorio conserva tanto el linting
// type-aware de los .ts/.tsx como el typecheck completo de los .astro.

import { randomBytes } from 'node:crypto';
import { rmSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';

const cwd = process.cwd();
const tmpConfig = resolve(cwd, `.tsconfig.astro-check.${randomBytes(4).toString('hex')}.json`);

writeFileSync(
  tmpConfig,
  `${JSON.stringify(
    {
      extends: './tsconfig.json',
      contentMappers: [
        {
          package: '@astrojs/ts-content-mapper',
          extensions: ['.astro'],
        },
      ],
    },
    null,
    2,
  )}\n`,
  'utf8',
);

try {
  const proc = Bun.spawnSync(
    [process.execPath, 'x', 'tsc', '-p', tmpConfig, '--noEmit', '--runExternalCode'],
    {
      cwd,
      stdout: 'inherit',
      stderr: 'inherit',
    },
  );
  process.exit(proc.exitCode ?? 1);
} finally {
  rmSync(tmpConfig, { force: true });
}
