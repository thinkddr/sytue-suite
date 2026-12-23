#!/usr/bin/env bun
// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Gate de techo de dependencias (ratchet) para controlar la superficie de ataque
// de la cadena de suministro y evitar que la toolchain vuelva a diversificarse.
//
// Uso:
//   bun scripts/check-dependency-budget.mjs                  # comprueba contra compliance/supply-chain/dependency-budget.tsv
//   bun scripts/check-dependency-budget.mjs --print          # imprime los valores observados actuales en formato TSV
//   bun scripts/check-dependency-budget.mjs --root <dir>     # evalúa un árbol alternativo (usado por los tests)

import { readFileSync, existsSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { execFileSync } from 'node:child_process';

const ARCHIVED_GO_DIRECT = new Set([
  'gopkg.in/yaml.v3',
  'gopkg.in/yaml.v2',
  'github.com/pkg/errors',
]);

// Excepción única y documentada de invocación a `node` en workflows (CONVENTIONS.md §3.1).
const ALLOWED_WORKFLOW_NODE_FILES = new Set(['.github/workflows/dependencias.yml']);

// `-z`: sin comillas ni escapes en rutas con espacios o acentos. El búfer por
// defecto de execFileSync es 1 MiB y la lista de ficheros ya lo pasa (ENOBUFS
// en el security del 21-12-2026 con 1 049 265 bytes): se deja margen amplio.
export const LS_FILES_MAX_BUFFER = 256 * 1024 * 1024;

export function listTrackedFiles(root) {
  const out = execFileSync('git', ['-C', root, 'ls-files', '-z'], {
    encoding: 'utf8',
    maxBuffer: LS_FILES_MAX_BUFFER,
  });
  return out.split('\0').filter(Boolean);
}

export function countGoMod(content) {
  let direct = 0;
  let indirect = 0;
  const archivedDirect = [];
  let inRequire = false;

  for (const raw of content.split('\n')) {
    const line = raw.trim();
    if (!line || line.startsWith('//')) continue;
    if (line.startsWith('require (')) {
      inRequire = true;
      continue;
    }
    if (inRequire && line === ')') {
      inRequire = false;
      continue;
    }
    let spec = null;
    if (inRequire) {
      spec = line;
    } else if (line.startsWith('require ') && !line.includes('(')) {
      spec = line.slice('require '.length).trim();
    }
    if (!spec) continue;
    const isIndirect = spec.includes('// indirect');
    const modPath = spec.split(/\s+/)[0];
    if (isIndirect) {
      indirect++;
    } else {
      direct++;
      if (ARCHIVED_GO_DIRECT.has(modPath)) {
        archivedDirect.push(modPath);
      }
    }
  }
  return { direct, indirect, total: direct + indirect, archivedDirect };
}

export function countBunLockPackages(content) {
  // bun.lock (v1/v3) enumera los paquetes resueltos en el bloque "packages": { "clave": ["nombre@ver", ...], }
  const idx = content.indexOf('"packages"');
  if (idx === -1) return 0;
  const sub = content.slice(idx);
  const matches = sub.match(/^\s{4}"[^"]+":\s*\[/gm);
  return matches ? matches.length : 0;
}

export function countOverrides(pkgJson) {
  const ov = pkgJson?.overrides;
  if (!ov || typeof ov !== 'object') return 0;
  let count = 0;
  for (const val of Object.values(ov)) {
    if (val && typeof val === 'object') {
      count += Object.keys(val).length;
    } else {
      count += 1;
    }
  }
  return count;
}

export function countActiveDataLines(content) {
  let count = 0;
  for (const raw of content.split('\n')) {
    const line = raw.trim();
    if (!line || line.startsWith('#')) continue;
    count++;
  }
  return count;
}

export function measureRepo(root, trackedFiles = null) {
  const files = trackedFiles ?? listTrackedFiles(root);
  const metrics = new Map();
  const violations = [];

  // 1. Módulos Go
  const goMods = files
    .filter((f) => (f === 'go.mod' || f.endsWith('/go.mod')) && !f.startsWith('.deps/'))
    .sort();
  for (const rel of goMods) {
    const full = join(root, rel);
    if (!existsSync(full)) continue;
    const { direct, total, archivedDirect } = countGoMod(readFileSync(full, 'utf8'));
    metrics.set(`go_direct:${rel}`, direct);
    metrics.set(`go_total:${rel}`, total);
    for (const mod of archivedDirect) {
      violations.push(`${rel} importa directamente la dependencia archivada ${mod}`);
    }
  }

  // 2. Lockfiles Bun y overrides
  const bunLocks = files.filter((f) => f === 'bun.lock' || f.endsWith('/bun.lock')).sort();
  for (const rel of bunLocks) {
    const full = join(root, rel);
    if (!existsSync(full)) continue;
    metrics.set(`bun_packages:${rel}`, countBunLockPackages(readFileSync(full, 'utf8')));
    const pkgRel = rel.replace(/bun\.lock$/, 'package.json');
    const pkgFull = join(root, pkgRel);
    if (existsSync(pkgFull)) {
      const pkg = JSON.parse(readFileSync(pkgFull, 'utf8'));
      const ovCount = countOverrides(pkg);
      if (ovCount > 0) {
        metrics.set(`bun_overrides:${pkgRel}`, ovCount);
      }
    }
  }

  // 3. Dependencias duplicadas fuera del catalog en workspaces de apps/frontend
  const feWorkspacePkgs = files
    .filter((f) => /^apps\/frontend\/(apps|packages)\/[^/]+\/package\.json$/.test(f))
    .sort();
  const nonCatalogSeen = new Map();
  for (const rel of feWorkspacePkgs) {
    const full = join(root, rel);
    if (!existsSync(full)) continue;
    const pkg = JSON.parse(readFileSync(full, 'utf8'));
    for (const sec of ['dependencies', 'devDependencies']) {
      const deps = pkg[sec] ?? {};
      for (const [name, ver] of Object.entries(deps)) {
        if (typeof ver !== 'string') continue;
        if (ver.startsWith('workspace:') || ver === 'catalog:') continue;
        const list = nonCatalogSeen.get(name) ?? [];
        list.push(`${rel}@${ver}`);
        nonCatalogSeen.set(name, list);
      }
    }
  }
  const duplicatedNonCatalog = [...nonCatalogSeen.entries()].filter(([, list]) => list.length >= 2);
  metrics.set('frontend_non_catalog_duplicates', duplicatedNonCatalog.length);
  for (const [name, list] of duplicatedNonCatalog) {
    violations.push(
      `dependencia duplicada fuera del catalog en apps/frontend: ${name} (${list.length} workspaces: ${list.slice(0, 3).join(', ')})`,
    );
  }

  // 4. Imágenes upstream, reconstruidas y deuda de cadena de suministro
  const upstreamFile = join(root, 'deploy/production/upstream-images.txt');
  if (existsSync(upstreamFile)) {
    metrics.set('upstream_images', countActiveDataLines(readFileSync(upstreamFile, 'utf8')));
  }
  const reconstruidasFile = join(root, 'deploy/upstream-reconstruidas/catalogo.txt');
  if (existsSync(reconstruidasFile)) {
    metrics.set(
      'upstream_reconstruidas',
      countActiveDataLines(readFileSync(reconstruidasFile, 'utf8')),
    );
  }
  const baselineFile = join(root, 'compliance/supply-chain/blocked-baseline.tsv');
  if (existsSync(baselineFile)) {
    metrics.set(
      'blocked_baseline_rows',
      countActiveDataLines(readFileSync(baselineFile, 'utf8')),
    );
  }

  // 5. Consolidación en Bun: cero npm/pnpm/npx y solo Renovate en node
  const workflowFiles = files
    .filter((f) => /^\.github\/workflows\/[^/]+\.ya?ml$/.test(f))
    .sort();
  let forbiddenPkgMgrCalls = 0;
  let workflowNodeCalls = 0;
  for (const rel of workflowFiles) {
    const full = join(root, rel);
    if (!existsSync(full)) continue;
    const lines = readFileSync(full, 'utf8').split('\n');
    lines.forEach((raw, i) => {
      // Quita comentarios YAML
      const code = raw.replace(/#.*$/, '');
      if (/\b(npm|pnpm|npx)\s+/.test(code)) {
        forbiddenPkgMgrCalls++;
        violations.push(`${rel}:${i + 1} invoca un gestor JS prohibido (usa bun): ${code.trim()}`);
      }
      if (/(?:^|[\s;|&(])node\s+/.test(code)) {
        workflowNodeCalls++;
        if (!ALLOWED_WORKFLOW_NODE_FILES.has(rel)) {
          violations.push(
            `${rel}:${i + 1} invoca node fuera de la única excepción (dependencias.yml): ${code.trim()}`,
          );
        }
      }
    });
  }
  const mobileAndFePkgs = files
    .filter((f) => /^(apps\/frontend|apps\/mobile\/[^/]+|tools\/[^/]+|test\/e2e)\/package\.json$/.test(f))
    .sort();
  for (const rel of mobileAndFePkgs) {
    const full = join(root, rel);
    if (!existsSync(full)) continue;
    const pkg = JSON.parse(readFileSync(full, 'utf8'));
    for (const [scriptName, cmd] of Object.entries(pkg.scripts ?? {})) {
      if (typeof cmd !== 'string') continue;
      if (/\b(npm|pnpm|npx|node)\s+/.test(cmd)) {
        forbiddenPkgMgrCalls++;
        violations.push(`${rel} scripts.${scriptName} invoca node/npm/pnpm/npx (usa bun): ${cmd}`);
      }
    }
  }
  metrics.set('forbidden_js_runtime_calls', forbiddenPkgMgrCalls);
  metrics.set('workflow_node_calls', workflowNodeCalls);

  return { metrics, violations };
}

export function parseBudgetTsv(content) {
  const budget = new Map();
  for (const raw of content.split('\n')) {
    const line = raw.trim();
    if (!line || line.startsWith('#')) continue;
    const parts = line.split('\t');
    if (parts.length < 2) {
      throw new Error(`Línea inválida en dependency-budget.tsv: ${line}`);
    }
    const max = Number(parts[1]);
    if (!Number.isInteger(max) || max < 0) {
      throw new Error(`Techo inválido para ${parts[0]}: ${parts[1]}`);
    }
    budget.set(parts[0], { max, note: parts[2] ?? '' });
  }
  return budget;
}

export function evaluateBudget(root, { budgetPath = 'compliance/supply-chain/dependency-budget.tsv', trackedFiles = null } = {}) {
  const { metrics, violations } = measureRepo(root, trackedFiles);
  const fullBudget = join(root, budgetPath);
  if (!existsSync(fullBudget)) {
    return {
      ok: false,
      errors: [`Falta el archivo de presupuesto: ${budgetPath}`],
      tips: [],
      metrics,
    };
  }
  const budget = parseBudgetTsv(readFileSync(fullBudget, 'utf8'));
  const errors = [...violations];
  const tips = [];

  for (const [key, actual] of metrics.entries()) {
    const entry = budget.get(key);
    if (!entry) {
      errors.push(`Métrica sin techo declarado en ${budgetPath}: ${key}=${actual} (añádela revisando si es necesaria)`);
      continue;
    }
    if (actual > entry.max) {
      errors.push(
        `Techo superado en ${key}: actual=${actual} > máximo=${entry.max} (+${actual - entry.max})`,
      );
    } else if (actual < entry.max) {
      tips.push(`Puedes apretar el techo de ${key}: ${entry.max} → ${actual} (−${entry.max - actual})`);
    }
  }

  for (const key of budget.keys()) {
    if (!metrics.has(key)) {
      errors.push(`Entrada obsoleta en ${budgetPath} (ya no existe en el repo): ${key} — bórrala`);
    }
  }

  return { ok: errors.length === 0, errors, tips, metrics };
}

if (import.meta.main) {
  const args = process.argv.slice(2);
  let root = resolve(import.meta.dir, '..');
  let printOnly = false;
  for (let i = 0; i < args.length; i++) {
    if (args[i] === '--print') printOnly = true;
    else if (args[i] === '--root' && args[i + 1]) root = resolve(args[++i]);
  }

  if (printOnly) {
    const { metrics } = measureRepo(root);
    console.log('# metric\tmax\tnote');
    console.log('# Techos de dependencias y superficie de cadena de suministro (ratchet).');
    console.log('# Superar un techo rompe el gate de security CI; bajar un valor permite apretar el techo.');
    for (const [k, v] of [...metrics.entries()].sort((a, b) => a[0].localeCompare(b[0]))) {
      console.log(`${k}\t${v}`);
    }
    process.exit(0);
  }

  const res = evaluateBudget(root);
  for (const tip of res.tips) {
    console.log(`ℹ ${tip}`);
  }
  if (!res.ok) {
    for (const err of res.errors) {
      console.error(`✗ dependency-budget: ${err}`);
    }
    process.exit(1);
  }
  console.log(`✓ dependency-budget OK (${res.metrics.size} métricas dentro de techo, 0 infracciones)`);
}
