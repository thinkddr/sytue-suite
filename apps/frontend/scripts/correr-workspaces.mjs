#!/usr/bin/env bun
// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Ejecuta un script en todos los workspaces con concurrencia acotada, para evitar picos
// de RAM.
//
// `build` y `typecheck` compilan antes los paquetes compartidos con `bun run build`, que es
// un solo `tsc -b`: saca el orden de las `references` de cada `tsconfig.lib.json`, compila
// en paralelo y se salta lo que no ha cambiado (1,6 s en limpio y 0,1 s sin cambios; los
// trece `tsc -p` que había tardaban 2,7 s siempre). Comprueba los tipos igual que `--noEmit`
// y deja en `dist` los `.d.ts` que leen las apps. `test` no necesita orden: los paquetes
// ya están construidos. `bun run --filter '*' test` lo respetaba igualmente y la pasada
// esperaba dos minutos a `offline` antes de empezar con ninguna app. `bun run --parallel`
// tampoco sirve: lanza los treinta a la vez y descarta los argumentos (el `--timeout`).
//
// Uso:
//   bun scripts/correr-workspaces.mjs build [-- --timings]
//   bun scripts/correr-workspaces.mjs typecheck
//   bun scripts/correr-workspaces.mjs test [args de bun test]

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
const esTest = script === 'test';

function defaultConcurrency() {
  const env = Number(process.env.SYTUE_FE_CONCURRENCY);
  if (Number.isInteger(env) && env >= 1) return env;
  const memGiB = totalmem() / 1024 ** 3;
  // En equipos de 8 GiB, 2. Con 16 o más, 3 para compilar (cada Vite pasa del giga) y 6
  // para tipos y pruebas, que ocupan mucho menos.
  const cap = memGiB < 14 ? 2 : script === 'build' ? 3 : 6;
  return Math.max(1, Math.min(cap, availableParallelism()));
}

/** ¿Lo compila `bun run build`? Entonces no hay que lanzarlo aparte. */
const esBiblioteca = ({ dir }) => existsSync(join(dir, 'tsconfig.lib.json'));

/** Los workspaces de un grupo (`packages` o `apps`) que tienen este script. */
function conScript(grupo) {
  const raiz = join(feRoot, grupo);
  return readdirSync(raiz, { withFileTypes: true })
    .filter((d) => d.isDirectory())
    .map((d) => {
      const dir = join(raiz, d.name);
      const pkgPath = join(dir, 'package.json');
      if (!existsSync(pkgPath)) return null;
      const pkg = JSON.parse(readFileSync(pkgPath, 'utf8'));
      if (!pkg.scripts?.[script]) return null;
      return { name: pkg.name ?? d.name, dir, scriptCmd: pkg.scripts[script] };
    })
    .filter(Boolean)
    .sort((a, b) => a.name.localeCompare(b.name));
}

const IGNORAR_PRUEBAS = /^(?:node_modules|dist|\.astro)\//;
const listarPruebas = ({ dir }) =>
  [...new Bun.Glob('**/*.{test,spec}.{ts,tsx,js,jsx,mjs,cjs}').scanSync({ cwd: dir })]
    .filter((f) => !IGNORAR_PRUEBAS.test(f) && !f.includes('/node_modules/'))
    .sort((a, b) => a.localeCompare(b));

// Solo fragmentamos suites grandes sin estado compartido entre ficheros (p. ej. photos,
// mail, notes). `@sytue/office` usa `--parallel=N` propio para aislar Happy DOM por fichero
// y `@sytue/ui` es rápido (~20 s) y comparte estado de idioma global entre ficheros.
const NO_FRAGMENTAR = new Set(['@sytue/office', '@sytue/ui', '@sytue/rooms']);
const UMBRAL_SHARD = 70;
const MAX_SHARDS = 2;
const esBunTestSimple = (cmd) => cmd.trim() === 'bun test';
const OPCIONES_CON_VALOR = new Set(['--timeout', '--test-name-pattern', '-t']);
const tieneFiltroPosicional = extraArgs.some(
  (a, i) => !a.startsWith('-') && !OPCIONES_CON_VALOR.has(extraArgs[i - 1]),
);

let targets;
if (esTest) {
  // Primero las suites (o fragmentos) con más ficheros, para que ninguna larga acabe sola
  // al final mientras el resto del pool queda ocioso.
  targets = [...conScript('packages'), ...conScript('apps')]
    .flatMap((t) => {
      const ficheros = listarPruebas(t);
      if (
        !tieneFiltroPosicional &&
        !NO_FRAGMENTAR.has(t.name) &&
        ficheros.length > UMBRAL_SHARD &&
        esBunTestSimple(t.scriptCmd)
      ) {
        const n = Math.min(MAX_SHARDS, Math.ceil(ficheros.length / UMBRAL_SHARD));
        return Array.from({ length: n }, (_, i) => {
          // Reparto alterno (i % n) para equilibrar carpetas lentas como client/ o components/.
          const lote = ficheros.filter((_, idx) => idx % n === i);
          return {
            name: `${t.name} [${i + 1}/${n}]`,
            dir: t.dir,
            peso: lote.length,
            cmd: [process.execPath, 'test', ...extraArgs, ...lote],
          };
        }).filter((s) => s.peso > 0);
      }
      const cmd =
        t.name === '@sytue/office' && !tieneFiltroPosicional
          ? [process.execPath, 'test', '--parallel=3', ...extraArgs]
          : [process.execPath, 'run', script, ...extraArgs];
      return [{ ...t, peso: ficheros.length, cmd }];
    })
    .sort((a, b) => b.peso - a.peso);
} else {
  // Sin `extraArgs`: son para las apps (`--timings` es de Astro y `tsc` no lo conoce).
  const proc = Bun.spawnSync([process.execPath, 'run', 'build'], {
    cwd: feRoot,
    stdout: 'inherit',
    stderr: 'inherit',
  });
  if (proc.exitCode !== 0) process.exit(proc.exitCode ?? 1);
  // Lo demás depende solo de esas bibliotecas, ya compiladas. `office` no emite: su
  // `typecheck` es como el de una app.
  targets = [...conScript('packages').filter((t) => !esBiblioteca(t)), ...conScript('apps')].map(
    (t) => ({ ...t, cmd: [process.execPath, 'run', script, ...extraArgs] }),
  );
}

const concurrency = defaultConcurrency();
console.log(
  `▸ ${script}: ${targets.length} tareas en paralelo acotado (concurrencia=${concurrency})`,
);

// Pico de memoria del contenedor (solo la de los procesos, sin caché de disco): es el dato
// con el que se decide si el tope de arriba puede subir. Fuera de un cgroup v2 no sale.
let picoMiB = 0;
function medirMemoria() {
  try {
    const anon = /^anon (\d+)$/m.exec(readFileSync('/sys/fs/cgroup/memory.stat', 'utf8'));
    picoMiB = Math.max(picoMiB, Math.round(Number(anon?.[1] ?? 0) / 1024 ** 2));
  } catch {
    clearInterval(medidor);
  }
}
const medidor = setInterval(medirMemoria, 500);

let nextIdx = 0;
const failures = [];

async function worker() {
  while (nextIdx < targets.length) {
    const target = targets[nextIdx++];
    const start = performance.now();
    const proc = Bun.spawn(target.cmd, {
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
      const resumen = esTest ? ` · ${/^Ran .* files?\./m.exec(stderr)?.[0] ?? 'sin resumen'}` : '';
      console.log(`  ✓ ${target.name} ${script} (${secs}s)${resumen}`);
    } else {
      console.error(`  ✗ ${target.name} ${script} (código ${code}, ${secs}s)`);
      if (stdout.trim()) process.stdout.write(stdout);
      if (stderr.trim()) process.stderr.write(stderr);
      failures.push({ name: target.name, code });
    }
  }
}

await Promise.all(Array.from({ length: Math.min(concurrency, targets.length) }, worker));

clearInterval(medidor);
if (picoMiB > 0) console.log(`  pico de memoria: ${picoMiB} MiB`);

if (failures.length > 0) {
  console.error(
    `✗ ${script} falló en ${failures.length} workspace(s): ${failures.map((f) => f.name).join(', ')}`,
  );
  process.exit(1);
}
