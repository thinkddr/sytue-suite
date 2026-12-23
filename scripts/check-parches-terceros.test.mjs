// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Pruebas del vigilante de parches de terceros (CONVENTIONS.md §13.4: verificar
// que falla cuando se invierte cada condición que vigila).

import { afterEach, describe, expect, test } from 'bun:test';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import {
  aplicaSinFuzz,
  compararVersiones,
  REGISTRO,
  revisar,
  revisarConRed,
  versionesEnLock,
} from './check-parches-terceros.mjs';

const HOY = '2026-12-21';
const PARCHE_FOO = `diff --git a/index.js b/index.js
--- a/index.js
+++ b/index.js
@@ -1,2 +1,3 @@
 const a = 1;
+const b = 2;
 module.exports = a;
`;
const PARCHE_GO = `--- a/mod.go
+++ b/mod.go
@@ -1,2 +1,3 @@
 package mod
+// sytue
 const X = 1
`;
const PARCHE_HELM = `--- a/values.yaml
+++ b/values.yaml
@@ -1,2 +1,2 @@
 rbac:
-  secrets: cluster
+  secrets: namespace
`;

const dirs = [];
afterEach(() => {
  while (dirs.length) rmSync(dirs.pop(), { recursive: true, force: true });
});

function lockDe({ version = '1.0.0', conParche = true } = {}) {
  return `{
  "lockfileVersion": 1,
  "workspaces": {},
${conParche ? '  "patchedDependencies": {\n    "foo@1.0.0": "patches/foo@1.0.0.patch",\n  },\n' : ''}  "packages": {
    "foo": ["foo@${version}", "", {}, "sha512-x"],
  }
}
`;
}

function fila(ruta, tipo, aplicaA, fecha = '2027-03-21', motivo = 'porque sí, hasta que upstream lo arregle') {
  return [ruta, tipo, aplicaA, fecha, motivo].join('\t');
}

function repo({
  filas = null,
  ficheros = {},
  pkg = { name: 'app', patchedDependencies: { 'foo@1.0.0': 'patches/foo@1.0.0.patch' } },
  lock = lockDe(),
} = {}) {
  const root = mkdtempSync(join(tmpdir(), 'sytue-parches-'));
  dirs.push(root);
  const chart = join(root, 'chart');
  mkdirSync(chart, { recursive: true });
  writeFileSync(join(chart, 'values.yaml'), 'rbac:\n  secrets: cluster\n');
  const base = {
    'app/package.json': JSON.stringify(pkg, null, 2),
    'app/bun.lock': lock,
    'app/patches/foo@1.0.0.patch': PARCHE_FOO,
    'go.mod': 'module example.com/yo\n\ngo 1.27.5\n\nrequire example.com/mod v1.2.3\n',
    'deps/patches/mod-v1.2.3.patch': PARCHE_GO,
    'helm/parches/0001.patch': PARCHE_HELM,
    'apps/fyne/upstream/0001-fork.patch': PARCHE_FOO,
    [REGISTRO]: (
      filas ?? [
        '# ruta\ttipo\taplica_a\trevisar_antes_de\tmotivo',
        fila('app/patches/foo@1.0.0.patch', 'bun', 'foo@1.0.0'),
        fila('deps/patches/mod-v1.2.3.patch', 'go', 'example.com/mod@v1.2.3'),
        fila('helm/parches/0001.patch', 'helm', 'helm/chart.tgz'),
      ]
    ).join('\n') + '\n',
    ...ficheros,
  };
  for (const [ruta, contenido] of Object.entries(base)) {
    if (contenido === null) continue;
    mkdirSync(dirname(join(root, ruta)), { recursive: true });
    writeFileSync(join(root, ruta), contenido);
  }
  mkdirSync(join(root, 'helm'), { recursive: true });
  execFileSync('tar', ['-czf', join(root, 'helm/chart.tgz'), '-C', root, 'chart']);
  rmSync(chart, { recursive: true, force: true });
  execFileSync('git', ['-C', root, 'init', '-q']);
  execFileSync('git', ['-C', root, 'add', '-A']);
  return root;
}

const con = (lista, texto) => lista.some((e) => e.includes(texto));

describe('check-parches-terceros', () => {
  test('acepta un repositorio con todo registrado y casado', () => {
    const r = revisar(repo(), { hoy: HOY });
    expect(r.errores).toEqual([]);
    expect(r.filas.length).toBe(3);
  });

  test('las exportaciones de los forks de Fyne no hacen falta en el registro', () => {
    const r = revisar(repo(), { hoy: HOY });
    expect(con(r.errores, 'apps/fyne/upstream')).toBe(false);
  });

  test('falla con un parche sin registrar', () => {
    const r = revisar(repo({ ficheros: { 'otro/patches/bar@2.0.0.patch': PARCHE_FOO } }), { hoy: HOY });
    expect(con(r.errores, 'otro/patches/bar@2.0.0.patch: parche de terceros sin registrar')).toBe(true);
  });

  test('falla con una fila cuyo fichero no existe', () => {
    const filas = [
      fila('app/patches/foo@1.0.0.patch', 'bun', 'foo@1.0.0'),
      fila('deps/patches/mod-v1.2.3.patch', 'go', 'example.com/mod@v1.2.3'),
      fila('helm/parches/0001.patch', 'helm', 'helm/chart.tgz'),
      fila('app/patches/viejo@0.1.0.patch', 'bun', 'viejo@0.1.0'),
    ];
    const r = revisar(repo({ filas }), { hoy: HOY });
    expect(con(r.errores, 'viejo@0.1.0.patch no existe')).toBe(true);
  });

  test('falla si el bun.lock ya instala otra versión: parche muerto', () => {
    const r = revisar(repo({ lock: lockDe({ version: '1.1.0' }) }), { hoy: HOY });
    expect(con(r.errores, 'parche MUERTO')).toBe(true);
  });

  test('falla si el bun.lock no registra el parche', () => {
    const r = revisar(repo({ lock: lockDe({ conParche: false }) }), { hoy: HOY });
    expect(con(r.errores, 'no lo registra en patchedDependencies')).toBe(true);
  });

  test('falla si el package.json no lo declara', () => {
    const r = revisar(repo({ pkg: { name: 'app' } }), { hoy: HOY });
    expect(con(r.errores, 'no lo declara en patchedDependencies')).toBe(true);
  });

  test('avisa si el bun.lock instala otra versión del paquete sin parchear', () => {
    const lock = lockDe().replace(
      '"foo": ["foo@1.0.0", "", {}, "sha512-x"],',
      '"foo": ["foo@1.0.0", "", {}, "sha512-x"],\n    "otra/foo": ["foo@0.9.0", "", {}, "sha512-y"],',
    );
    const r = revisar(repo({ lock }), { hoy: HOY });
    expect(r.errores).toEqual([]);
    expect(con(r.avisos, 'foo@0.9.0, SIN el parche')).toBe(true);
  });

  test('falla cuando vence la revisión y avisa 21 días antes', () => {
    const vencida = [
      fila('app/patches/foo@1.0.0.patch', 'bun', 'foo@1.0.0', '2026-12-20'),
      fila('deps/patches/mod-v1.2.3.patch', 'go', 'example.com/mod@v1.2.3', '2027-01-05'),
      fila('helm/parches/0001.patch', 'helm', 'helm/chart.tgz'),
    ];
    const r = revisar(repo({ filas: vencida }), { hoy: HOY });
    expect(con(r.errores, 'la revisión venció el 2026-12-20')).toBe(true);
    expect(con(r.avisos, 'le quedan 15 días')).toBe(true);
  });

  test('falla sin motivo o con una fecha rara', () => {
    const filas = [
      fila('app/patches/foo@1.0.0.patch', 'bun', 'foo@1.0.0', 'pronto'),
      ['deps/patches/mod-v1.2.3.patch', 'go', 'example.com/mod@v1.2.3', '2027-03-21', ''].join('\t'),
      fila('helm/parches/0001.patch', 'helm', 'helm/chart.tgz'),
    ];
    const r = revisar(repo({ filas }), { hoy: HOY });
    expect(con(r.errores, 'fecha de revisión rara')).toBe(true);
    expect(con(r.errores, 'sin motivo')).toBe(true);
  });

  test('falla si ningún go.mod pide esa versión del módulo', () => {
    const r = revisar(
      repo({ ficheros: { 'go.mod': 'module example.com/yo\n\nrequire example.com/mod v1.3.0\n' } }),
      { hoy: HOY },
    );
    expect(con(r.errores, 'ningún go.mod pide example.com/mod v1.2.3')).toBe(true);
  });

  test('falla si no está el chart de un parche de Helm', () => {
    const filas = [
      fila('app/patches/foo@1.0.0.patch', 'bun', 'foo@1.0.0'),
      fila('deps/patches/mod-v1.2.3.patch', 'go', 'example.com/mod@v1.2.3'),
      fila('helm/parches/0001.patch', 'helm', 'helm/otro.tgz'),
    ];
    const r = revisar(repo({ filas }), { hoy: HOY });
    expect(con(r.errores, 'no está el chart')).toBe(true);
  });

  test('el de Helm se aplica sin fuzz sobre su chart; uno que no casa es rojo', async () => {
    const root = repo();
    const helm = revisar(root, { hoy: HOY }).filas.filter((f) => f.tipo === 'helm');
    expect((await revisarConRed(root, helm)).errores).toEqual([]);
    writeFileSync(join(root, 'helm/parches/0001.patch'), PARCHE_HELM.replace('secrets: cluster', 'secrets: global'));
    const r = await revisarConRed(root, helm);
    expect(con(r.errores, 'NO se aplica limpio')).toBe(true);
  });

  // El caso real del 21-12-2026: Bun aplicaba un parche de plist cuyo fichero
  // original no termina en salto de línea, y el parche lo daba por puesto. Bun lo
  // perdona; `patch` y `git apply` no, y con otra herramienta habría fallado.
  test('sin fuzz: un parche que olvida el «sin salto final» del original no pasa', () => {
    const dir = mkdtempSync(join(tmpdir(), 'sytue-fuzz-'));
    dirs.push(dir);
    writeFileSync(join(dir, 'index.js'), 'const a = 1;\nmodule.exports = a;'); // sin \n final
    const malo = join(dir, 'malo.patch');
    writeFileSync(malo, PARCHE_FOO);
    expect(aplicaSinFuzz(dir, malo).ok).toBe(false);
    const bueno = join(dir, 'bueno.patch');
    writeFileSync(bueno, `${PARCHE_FOO.trimEnd()}\n\\ No newline at end of file\n`);
    expect(aplicaSinFuzz(dir, bueno).ok).toBe(true);
  });

  test('versionesEnLock ve también las anidadas y compararVersiones ordena', () => {
    const lock = '    "foo": ["foo@1.0.0", ""],\n    "x/foo": ["foo@0.9.0", ""],\n    "foobar": ["foobar@3.0.0", ""],\n';
    expect(versionesEnLock(lock, 'foo')).toEqual(['1.0.0', '0.9.0']);
    expect(compararVersiones('45.4.0', '45.0.0')).toBeGreaterThan(0);
    expect(compararVersiones('v2.20.1', 'v2.20.1')).toBe(0);
    expect(compararVersiones('5.2.2', '5.10.0')).toBeLessThan(0);
  });
});
