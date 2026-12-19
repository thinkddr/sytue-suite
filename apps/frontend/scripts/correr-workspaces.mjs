#!/usr/bin/env bun
// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Ejecuta un script de workspace (`build` o `typecheck`) primero en los paquetes
// compartidos (respetando el orden topológico de `packages/*`) y después en las
// aplicaciones (`apps/*`) con concurrencia acotada para evitar picos de RAM.
//
// Uso:
//   bun scripts/correr-workspaces.mjs build [-- --timings]
//   bun scripts/correr-workspaces.mjs typecheck

import { readdirSync, readFileSync, existsSync } from 'node:fs';
import { availableParallelism, totalmem } from 'node:os';
import { join, resolve } from 'node:path';

const script = process.argv[2];
if (!script) {
  console.error('Uso: bun scripts/correr-workspaces.mjs <script> [args...]');
  process.exit(2);
}
const extraArgs = process.argv.slice(3);
const feRoot = resolve(import.meta.dir, '..');

function defaultConcurrency() {
  const env = Number(process.env.SYTUE_FE_CONCURRENCY);
  if (Number.isInteger(env) && env >= 1) return env;
  const memGiB = totalmem() / 1024 ** 3;
  const cpus = availableParallelism();
  // En equipos de 8 GiB capamos a 2; en runners/estaciones con >=16 GiB subimos a 3.
  const cap = memGiB >= 14 ? 3 : 2;
  return Math.max(1, Math.min(cap, cpus));
}

function runInherited(args, cwd) {
  const proc = Bun.spawnSync(args, { cwd, stdout: 'inherit', stderr: 'inherit' });
  return proc.exitCode ?? 1;
}

// 1. Paquetes compartidos primero (en orden de dependencias de workspace).
const pkgCode = runInherited(
  [process.execPath, 'run', '--filter', './packages/*', script, ...extraArgs],
  feRoot,
);
if (pkgCode !== 0) {
  process.exit(pkgCode);
}

// 2. Aplicaciones en paralelo acotado (todas dependen sólo de packages/* ya compilados).
const appsDir = join(feRoot, 'apps');
const appTargets = readdirSync(appsDir, { withFileTypes: true })
  .filter((d) => d.isDirectory())
  .map((d) => {
    const dir = join(appsDir, d.name);
    const pkgPath = join(dir, 'package.json');
    if (!existsSync(pkgPath)) return null;
    const pkg = JSON.parse(readFileSync(pkgPath, 'utf8'));
    if (!pkg.scripts?.[script]) return null;
    return { name: pkg.name ?? d.name, dir };
  })
  .filter(Boolean)
  .sort((a, b) => a.name.localeCompare(b.name));

const concurrency = defaultConcurrency();
console.log(
  `▸ ${script}: ${appTargets.length} apps en paralelo acotado (concurrencia=${concurrency})`,
);

let nextIdx = 0;
const failures = [];

async function worker() {
  while (nextIdx < appTargets.length) {
    const target = appTargets[nextIdx++];
    const start = performance.now();
    const proc = Bun.spawn([process.execPath, 'run', script, ...extraArgs], {
      cwd: target.dir,
      stdout: 'pipe',
      stderr: 'pipe',
    });
    const [stdout, stderr, code] = await Promise.all([
      new Response(proc.stdout).text(),
      new Response(proc.stderr).text(),
      proc.exited,
    ]);
    const secs = ((performance.now() - start) / 1000).toFixed(1);
    if (code === 0) {
      console.log(`  ✓ ${target.name} ${script} (${secs}s)`);
    } else {
      console.error(`  ✗ ${target.name} ${script} (código ${code}, ${secs}s)`);
      if (stdout.trim()) process.stdout.write(stdout);
      if (stderr.trim()) process.stderr.write(stderr);
      failures.push({ name: target.name, code });
    }
  }
}

await Promise.all(Array.from({ length: Math.min(concurrency, appTargets.length) }, worker));

if (failures.length > 0) {
  console.error(
    `✗ ${script} falló en ${failures.length} app(s): ${failures.map((f) => f.name).join(', ')}`,
  );
  process.exit(1);
}
