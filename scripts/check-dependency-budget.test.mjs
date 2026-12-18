// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Pruebas del guardián de techo de dependencias (CONVENTIONS.md §13.4: verificar que falla
// cuando se invierte cada condición que vigila).

import { describe, test, expect } from 'bun:test';
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs';
import { join } from 'node:path';
import { tmpdir } from 'node:os';
import { evaluateBudget, countGoMod, countBunLockPackages } from './check-dependency-budget.mjs';

function makeFixture(overrides = {}) {
  const dir = mkdtempSync(join(tmpdir(), 'sytue-dep-budget-'));
  const files = {
    'go.mod': `module example.com/test\n\ngo 1.27.5\n\nrequire (\n\tgithub.com/go-chi/chi/v5 v5.5.0\n)\n\nrequire (\n\tgolang.org/x/sys v0.50.0 // indirect\n)\n`,
    'apps/frontend/package.json': JSON.stringify({
      catalog: { preact: '10.29.8' },
      overrides: { vite: '8.3.7' },
    }),
    'apps/frontend/bun.lock': `{\n  "packages": {\n    "preact": ["preact@10.29.8", "", {}, "sha512-x"],\n  }\n}\n`,
    'apps/frontend/apps/a/package.json': JSON.stringify({ dependencies: { preact: 'catalog:' } }),
    'apps/frontend/apps/b/package.json': JSON.stringify({ dependencies: { preact: 'catalog:' } }),
    'deploy/production/upstream-images.txt': 'traefik v3.8.3 docker.io/library/traefik sha256:aaa\n',
    'deploy/upstream-reconstruidas/catalogo.txt': 'crane v0.22.1-sytue.1\n',
    'compliance/supply-chain/blocked-baseline.tsv': 'go.dev\tservices/id/Dockerfile\n',
    '.github/workflows/ci.yml': 'steps:\n  - run: bun test\n',
    '.github/workflows/dependencias.yml': 'steps:\n  - run: node renovate.js\n',
    'compliance/supply-chain/dependency-budget.tsv': [
      '# metric\tmax',
      'blocked_baseline_rows\t1',
      'bun_overrides:apps/frontend/package.json\t1',
      'bun_packages:apps/frontend/bun.lock\t1',
      'forbidden_js_runtime_calls\t0',
      'frontend_non_catalog_duplicates\t0',
      'go_direct:go.mod\t1',
      'go_total:go.mod\t2',
      'upstream_images\t1',
      'upstream_reconstruidas\t1',
      'workflow_node_calls\t1',
    ].join('\n') + '\n',
    ...overrides,
  };
  for (const [rel, content] of Object.entries(files)) {
    const full = join(dir, rel);
    mkdirSync(join(full, '..'), { recursive: true });
    writeFileSync(full, content);
  }
  return { dir, trackedFiles: Object.keys(files) };
}

describe('check-dependency-budget', () => {
  test('acepta un repositorio dentro de techo', () => {
    const { dir, trackedFiles } = makeFixture();
    try {
      const res = evaluateBudget(dir, { trackedFiles });
      expect(res.ok).toBe(true);
      expect(res.errors).toEqual([]);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  test('falla al superar el techo de dependencias directas de Go', () => {
    const { dir, trackedFiles } = makeFixture({
      'go.mod': `module example.com/test\n\ngo 1.27.5\n\nrequire (\n\tgithub.com/go-chi/chi/v5 v5.5.0\n\tgithub.com/google/uuid v1.6.0\n)\n`,
    });
    try {
      const res = evaluateBudget(dir, { trackedFiles });
      expect(res.ok).toBe(false);
      expect(res.errors.some((e) => e.includes('go_direct:go.mod'))).toBe(true);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  test('falla si reaparece una dependencia Go archivada como directa', () => {
    const { dir, trackedFiles } = makeFixture({
      'go.mod': `module example.com/test\n\ngo 1.27.5\n\nrequire (\n\tgopkg.in/yaml.v3 v3.0.1\n)\n`,
    });
    try {
      const res = evaluateBudget(dir, { trackedFiles });
      expect(res.ok).toBe(false);
      expect(res.errors.some((e) => e.includes('gopkg.in/yaml.v3'))).toBe(true);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  test('falla si dos workspaces duplican una versión fuera del catalog', () => {
    const { dir, trackedFiles } = makeFixture({
      'apps/frontend/apps/a/package.json': JSON.stringify({ dependencies: { preact: '10.29.8' } }),
      'apps/frontend/apps/b/package.json': JSON.stringify({ dependencies: { preact: '10.29.8' } }),
    });
    try {
      const res = evaluateBudget(dir, { trackedFiles });
      expect(res.ok).toBe(false);
      expect(res.errors.some((e) => e.includes('dependencia duplicada fuera del catalog'))).toBe(true);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  test('falla si un workflow nuevo invoca node o npm/pnpm/npx', () => {
    const { dir, trackedFiles } = makeFixture({
      '.github/workflows/ci.yml': 'steps:\n  - run: node script.mjs\n  - run: npx foo\n',
    });
    try {
      const res = evaluateBudget(dir, { trackedFiles });
      expect(res.ok).toBe(false);
      expect(res.errors.some((e) => e.includes('invoca node fuera'))).toBe(true);
      expect(res.errors.some((e) => e.includes('gestor JS prohibido'))).toBe(true);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  test('falla si aparece un go.mod o bun.lock nuevo sin declarar techo', () => {
    const { dir, trackedFiles } = makeFixture({
      'tools/nuevo/go.mod': 'module example.com/nuevo\n\ngo 1.27.5\n',
    });
    try {
      const res = evaluateBudget(dir, { trackedFiles });
      expect(res.ok).toBe(false);
      expect(res.errors.some((e) => e.includes('go_direct:tools/nuevo/go.mod'))).toBe(true);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  test('countGoMod y countBunLockPackages cuentan con precisión', () => {
    const gm = countGoMod('require (\n\ta v1.0.0\n\tb v1.0.0 // indirect\n)\nrequire c v1.0.0\n');
    expect(gm).toEqual({ direct: 2, indirect: 1, total: 3, archivedDirect: [] });
    expect(countBunLockPackages('{\n  "packages": {\n    "a": ["a@1.0.0"],\n    "b": ["b@2.0.0"],\n  }\n}')).toBe(2);
  });
});
