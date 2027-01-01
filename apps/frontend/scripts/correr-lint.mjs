#!/usr/bin/env bun
// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Ejecuta en paralelo los siete linters independientes de `apps/frontend`
// (`oxlint`, diseño, i18n, rutas, terceros, marca y tokens), volcando su salida
// en orden determinista y devolviendo 1 si falla cualquiera.
import { resolve } from 'node:path';

const feRoot = resolve(import.meta.dir, '..');
const tareas = [
  { nombre: 'oxlint', cmd: [process.execPath, 'oxlint', '--type-aware'] },
  { nombre: 'lint:design', cmd: ['./scripts/lint-design.sh'] },
  { nombre: 'lint:i18n', cmd: ['./scripts/lint-i18n.sh'] },
  { nombre: 'lint:rutas', cmd: ['./scripts/lint-rutas-base.sh'] },
  { nombre: 'lint:terceros', cmd: ['./scripts/lint-terceros.sh'] },
  { nombre: 'lint:marca', cmd: ['./scripts/lint-marca.sh'] },
  { nombre: 'lint:tokens', cmd: ['./scripts/lint-tokens.sh'] },
];

const resultados = await Promise.all(
  tareas.map(async (t) => {
    const inicio = performance.now();
    const proc = Bun.spawn(t.cmd, { cwd: feRoot, stdout: 'pipe', stderr: 'pipe' });
    const [stdout, stderr, code] = await Promise.all([
      new Response(proc.stdout).text(),
      new Response(proc.stderr).text(),
      proc.exited,
    ]);
    return { ...t, stdout, stderr, code, secs: ((performance.now() - inicio) / 1000).toFixed(1) };
  }),
);

let fallos = 0;
for (const r of resultados) {
  const marca = r.code === 0 ? '✓' : '✗';
  console.log(`${marca} ${r.nombre} (${r.secs}s)`);
  if (r.stdout.trim()) process.stdout.write(r.stdout);
  if (r.stderr.trim()) process.stderr.write(r.stderr);
  if (r.code !== 0) fallos++;
}

if (fallos > 0) {
  console.error(`✗ lint falló en ${fallos} comprobación(es)`);
  process.exit(1);
}
