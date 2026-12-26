#!/usr/bin/env bun
// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Ejecuta `bun check` componiendo el `tsconfig.json` del workspace actual con el
// content mapper de Astro de TypeScript 7.1.
//
// `bun check` y no `tsc`: es el comprobador de TypeScript 7.1 que trae Bun 1.5, y tarda y
// ocupa la mitad (docus: 0,28 s y 310 MB; tsc, 0,70 s y 700 MB). Antes de cambiarlo se
// sembraron 4.577 errores de tipos en office y once apps: los dos dieron los mismos, con
// el mismo mensaje y en la misma posición. Los paquetes siguen con `tsc`, que además emite.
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

// `process.exit` termina en el acto y no pasa por el `finally`: dentro del `try`
// dejaba el tsconfig temporal en cada workspace, y el `format:check` que va
// detrás en el hook de pre-push fallaba siempre por esos ficheros.
let codigo = 1;
try {
  const proc = Bun.spawnSync(
    [process.execPath, 'check', '--no-script', '-p', tmpConfig, '--noEmit', '--runExternalCode'],
    {
      cwd,
      stdout: 'inherit',
      stderr: 'inherit',
    },
  );
  codigo = proc.exitCode ?? 1;
} finally {
  rmSync(tmpConfig, { force: true });
}
process.exit(codigo);
