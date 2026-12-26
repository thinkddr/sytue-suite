#!/usr/bin/env bun
// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Vigila los parches que aplicamos a código de terceros al construir
// (compliance/supply-chain/parches-terceros.tsv). Un parche de terceros caduca
// sin avisar: el paquete sube de versión y el parche deja de aplicarse (o se
// aplica con «fuzz» donde no debe), o upstream ya publica el arreglo y el
// parche sobra pero nadie lo retira. Este guardián obliga a que cada uno:
//
//   1. Esté en el registro, con a qué se aplica, por qué, cuándo se retira y
//      una fecha de revisión. Ningún .patch fuera del registro, ninguna fila
//      sin fichero.
//   2. Coincida con lo que de verdad se instala. En los de Bun, la entrada de
//      `patchedDependencies` del package.json, la del bun.lock y la versión
//      resuelta en el bun.lock tienen que ser la misma; un parche para una
//      versión que ya no se instala es un parche muerto. En los de Go, algún
//      go.mod tiene que pedir esa versión del módulo. En los de Helm, el chart
//      fijado tiene que estar en el repositorio.
//   3. No haya pasado su fecha de revisión (aviso 21 días antes).
//
// Con `--red`, además:
//   4. Se aplica, en seco y SIN FUZZ (`patch --dry-run --fuzz=0`), sobre la
//      fuente ORIGINAL: el tarball del registro de npm, el zip del proxy de Go o
//      el .tgz del chart que está en el repositorio (este, también sin red).
//   5. Avisa si upstream ya publica una versión más nueva: puede traer el
//      arreglo y dejar el parche de sobra. Es un aviso, no un rojo: subir de
//      versión es una decisión, y la fecha de revisión es la que obliga.
//
// Fuera de su alcance, a propósito (ver EXCLUIDOS): las exportaciones de los
// commits de nuestros forks de Fyne y GLFW (los aplica el fork, con su propia
// política en el ADR 0048) y los parches de PR pendientes de importar en la
// suite, que no tocan código de terceros.
import { execFileSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';

export const REGISTRO = 'compliance/supply-chain/parches-terceros.tsv';
export const AVISO_DIAS = 21;

export const EXCLUIDOS = [
  // Copias exportadas de los commits de thinkddr/fyne y thinkddr/glfw, para
  // proponerlos upstream; el build usa el fork, no estos ficheros (ADR 0048).
  'apps/fyne/upstream/',
  // PRs de la suite pendientes de importar (tools/publicar-suite), no parches
  // a terceros.
  'tools/publicar-suite/pendientes/',
];

const TIPOS = new Set(['bun', 'go', 'helm']);
const esFecha = /^\d{4}-\d{2}-\d{2}$/;

function git(root, args) {
  return execFileSync('git', ['-C', root, ...args], { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 });
}

export function parchesVersionados(root) {
  return git(root, ['ls-files', '-z', '--', '*.patch'])
    .split('\0')
    .filter(Boolean)
    .filter((f) => !EXCLUIDOS.some((e) => f.startsWith(e)))
    .sort();
}

export function leerRegistro(texto) {
  const filas = [];
  const errores = [];
  texto.split('\n').forEach((linea, i) => {
    if (!linea.trim() || linea.startsWith('#')) return;
    const campos = linea.split('\t');
    if (campos.length < 5) {
      errores.push(`${REGISTRO}:${i + 1}: hacen falta 5 columnas separadas por tabuladores (ruta, tipo, aplica_a, revisar_antes_de, motivo)`);
      return;
    }
    const [ruta, tipo, aplicaA, revisar, ...motivo] = campos.map((c) => c.trim());
    filas.push({ linea: i + 1, ruta, tipo, aplicaA, revisar, motivo: motivo.join(' ').trim() });
  });
  return { filas, errores };
}

// `nombre@versión`, con nombres de ámbito (`@scope/pkg@1.2.3`).
export function partirPaquete(spec) {
  const i = spec.lastIndexOf('@');
  if (i <= 0) return null;
  return { nombre: spec.slice(0, i), version: spec.slice(i + 1) };
}

const escapar = (s) => s.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&');

// bun.lock es JSONC (comas finales): se lee con expresiones, como hace
// check-dependency-budget.mjs, sin intentar un JSON.parse que no aguanta.
export function versionesEnLock(lock, nombre) {
  const re = new RegExp(`^\\s*"(?:[^"]*/)?${escapar(nombre)}": \\["${escapar(nombre)}@([^"]+)"`, 'gm');
  return [...lock.matchAll(re)].map((m) => m[1]);
}

export function parchesEnLock(lock) {
  const m = lock.match(/"patchedDependencies": \{([^}]*)\}/);
  if (!m) return {};
  return Object.fromEntries([...m[1].matchAll(/"([^"]+)": "([^"]+)"/g)].map((x) => [x[1], x[2]]));
}

function revisarBun(root, fila, errores, avisos) {
  const pkgDir = dirname(dirname(fila.ruta)); // <paquete>/patches/<fichero>
  const relPatch = fila.ruta.slice(pkgDir === '.' ? 0 : pkgDir.length + 1);
  const pkgPath = join(root, pkgDir, 'package.json');
  const lockPath = join(root, pkgDir, 'bun.lock');
  if (!existsSync(pkgPath) || !existsSync(lockPath)) {
    errores.push(`${fila.ruta}: un parche de Bun va en <paquete>/patches/, junto a su package.json y su bun.lock`);
    return;
  }
  const pkg = JSON.parse(readFileSync(pkgPath, 'utf8'));
  const enPkg = pkg.patchedDependencies?.[fila.aplicaA];
  if (enPkg !== relPatch) {
    errores.push(`${fila.ruta}: ${pkgDir}/package.json no lo declara en patchedDependencies como "${fila.aplicaA}": "${relPatch}"`);
  }
  const lock = readFileSync(lockPath, 'utf8');
  if (parchesEnLock(lock)[fila.aplicaA] !== relPatch) {
    errores.push(`${fila.ruta}: ${pkgDir}/bun.lock no lo registra en patchedDependencies (¿falta un bun install?)`);
  }
  const p = partirPaquete(fila.aplicaA);
  const versiones = versionesEnLock(lock, p.nombre);
  if (!versiones.includes(p.version)) {
    errores.push(`${fila.ruta}: parche MUERTO: ${pkgDir}/bun.lock no instala ${fila.aplicaA} (instala ${versiones.join(', ') || 'ninguna versión'}); rehazlo para la versión nueva o retíralo`);
  }
  const otras = [...new Set(versiones.filter((v) => v !== p.version))];
  if (otras.length) {
    avisos.push(`${fila.ruta}: ${pkgDir}/bun.lock instala también ${p.nombre}@${otras.join(', ')}, SIN el parche`);
  }
}

function revisarGo(root, fila, errores) {
  const p = partirPaquete(fila.aplicaA);
  const gomods = git(root, ['ls-files', '-z', '--', 'go.mod', '*/go.mod']).split('\0').filter(Boolean);
  const re = new RegExp(`^\\s*(?:require\\s+)?${escapar(p.nombre)}\\s+${escapar(p.version)}(\\s|$)`, 'm');
  if (!gomods.some((f) => re.test(readFileSync(join(root, f), 'utf8')))) {
    errores.push(`${fila.ruta}: parche MUERTO: ningún go.mod pide ${p.nombre} ${p.version}`);
  }
}

function revisarHelm(root, fila, errores) {
  if (!existsSync(join(root, fila.aplicaA))) {
    errores.push(`${fila.ruta}: no está el chart al que se aplica (${fila.aplicaA})`);
  }
}

export function revisar(root, { hoy = new Date().toISOString().slice(0, 10) } = {}) {
  const errores = [];
  const avisos = [];
  const regPath = join(root, REGISTRO);
  if (!existsSync(regPath)) return { errores: [`falta ${REGISTRO}`], avisos, filas: [] };
  const { filas, errores: deFormato } = leerRegistro(readFileSync(regPath, 'utf8'));
  errores.push(...deFormato);

  const versionados = parchesVersionados(root);
  const registrados = new Set(filas.map((f) => f.ruta));
  for (const f of versionados) {
    if (!registrados.has(f)) {
      errores.push(`${f}: parche de terceros sin registrar en ${REGISTRO} (a qué se aplica, por qué, cuándo se retira y fecha de revisión)`);
    }
  }
  const vistos = new Set();
  for (const fila of filas) {
    const donde = `${REGISTRO}:${fila.linea}`;
    if (vistos.has(fila.ruta)) errores.push(`${donde}: ${fila.ruta} está dos veces`);
    vistos.add(fila.ruta);
    if (!versionados.includes(fila.ruta)) {
      errores.push(`${donde}: ${fila.ruta} no existe (o no está versionado): retira la fila`);
      continue;
    }
    if (!TIPOS.has(fila.tipo)) {
      errores.push(`${donde}: tipo «${fila.tipo}» desconocido (bun, go o helm)`);
      continue;
    }
    if (fila.tipo !== 'helm' && !partirPaquete(fila.aplicaA)) {
      errores.push(`${donde}: aplica_a tiene que ser paquete@versión, no «${fila.aplicaA}»`);
      continue;
    }
    if (!fila.motivo) errores.push(`${donde}: sin motivo ni condición de retirada`);
    if (!esFecha.test(fila.revisar)) {
      errores.push(`${donde}: fecha de revisión rara: «${fila.revisar}» (AAAA-MM-DD)`);
    } else if (fila.revisar < hoy) {
      errores.push(`${fila.ruta}: la revisión venció el ${fila.revisar}: comprueba si upstream ya lo arregla, y retíralo o renueva la fecha diciendo por qué sigue`);
    } else {
      const dias = Math.round((Date.parse(fila.revisar) - Date.parse(hoy)) / 86400000);
      if (dias <= AVISO_DIAS) avisos.push(`${fila.ruta}: le quedan ${dias} días para su revisión (${fila.revisar})`);
    }
    if (fila.tipo === 'bun') revisarBun(root, fila, errores, avisos);
    if (fila.tipo === 'go') revisarGo(root, fila, errores);
    if (fila.tipo === 'helm') revisarHelm(root, fila, errores);
  }
  return { errores, avisos, filas };
}

// `patch` en seco y sin fuzz: o entra exacto, o es rojo.
export function aplicaSinFuzz(dir, parche) {
  try {
    execFileSync('patch', ['--dry-run', '--batch', '--forward', '--fuzz=0', '-p1', '-d', dir, '-i', parche], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    return { ok: true };
  } catch (e) {
    return { ok: false, salida: `${e.stdout ?? ''}${e.stderr ?? ''}`.trim() };
  }
}

async function bajar(url, destino) {
  const r = await fetch(url, { signal: AbortSignal.timeout(120_000) });
  if (!r.ok) throw new Error(`${url}: HTTP ${r.status}`);
  writeFileSync(destino, new Uint8Array(await r.arrayBuffer()));
}

// Módulo de Go para el proxy: mayúsculas como `!minúscula`.
const escaparModulo = (m) => m.replace(/[A-Z]/g, (c) => `!${c.toLowerCase()}`);

const registroNpm = process.env.SYTUE_NPM_REGISTRY || 'https://registry.npmjs.org';
const proxyGo = process.env.SYTUE_GOPROXY_URL || 'https://proxy.golang.org';

export function compararVersiones(a, b) {
  const pa = a.replace(/^v/, '').split(/[.+-]/).map((x) => Number.parseInt(x, 10) || 0);
  const pb = b.replace(/^v/, '').split(/[.+-]/).map((x) => Number.parseInt(x, 10) || 0);
  for (let i = 0; i < Math.max(pa.length, pb.length); i++) {
    if ((pa[i] ?? 0) !== (pb[i] ?? 0)) return (pa[i] ?? 0) - (pb[i] ?? 0);
  }
  return 0;
}

// Fuente original del parche, extraída en `tmp`. Devuelve el directorio raíz.
async function fuenteOriginal(root, fila, tmp) {
  if (fila.tipo === 'helm') {
    const dir = join(tmp, 'chart');
    execFileSync('mkdir', ['-p', dir]);
    execFileSync('tar', ['-xzf', join(root, fila.aplicaA), '-C', dir, '--strip-components=1']);
    return { dir };
  }
  const p = partirPaquete(fila.aplicaA);
  if (fila.tipo === 'bun') {
    const meta = await (await fetch(`${registroNpm}/${p.nombre.replaceAll('/', '%2F')}`, { signal: AbortSignal.timeout(60_000) })).json();
    const tarball = meta.versions?.[p.version]?.dist?.tarball;
    if (!tarball) throw new Error(`el registro de npm no tiene ${fila.aplicaA}`);
    const tgz = join(tmp, 'paquete.tgz');
    await bajar(tarball, tgz);
    const dir = join(tmp, 'paquete');
    execFileSync('mkdir', ['-p', dir]);
    execFileSync('tar', ['-xzf', tgz, '-C', dir, '--strip-components=1']);
    return { dir, ultima: meta['dist-tags']?.latest };
  }
  const zip = join(tmp, 'modulo.zip');
  await bajar(`${proxyGo}/${escaparModulo(p.nombre)}/@v/${p.version}.zip`, zip);
  execFileSync('unzip', ['-q', zip, '-d', join(tmp, 'mod')]);
  let ultima;
  try {
    const r = await fetch(`${proxyGo}/${escaparModulo(p.nombre)}/@latest`, { signal: AbortSignal.timeout(60_000) });
    if (r.ok) ultima = (await r.json()).Version;
  } catch {
    // sin @latest no hay aviso de frescura; el parche se comprueba igual
  }
  return { dir: join(tmp, 'mod', `${p.nombre}@${p.version}`), ultima };
}

export async function revisarConRed(root, filas) {
  const errores = [];
  const avisos = [];
  for (const fila of filas) {
    if (!TIPOS.has(fila.tipo)) continue;
    const tmp = mkdtempSync(join(tmpdir(), 'sytue-parche-'));
    try {
      const { dir, ultima } = await fuenteOriginal(root, fila, tmp);
      const r = aplicaSinFuzz(dir, resolve(root, fila.ruta));
      if (!r.ok) {
        errores.push(`${fila.ruta}: NO se aplica limpio (sin fuzz) sobre ${fila.aplicaA} original:\n${r.salida}`);
      }
      const p = partirPaquete(fila.aplicaA);
      if (ultima && p && compararVersiones(ultima, p.version) > 0) {
        avisos.push(`${fila.ruta}: upstream ya publica ${p.nombre}@${ultima} (parcheamos ${p.version}): mira si trae el arreglo y el parche sobra`);
      }
    } catch (e) {
      errores.push(`${fila.ruta}: no se ha podido comprobar contra la fuente original: ${e.message}`);
    } finally {
      rmSync(tmp, { recursive: true, force: true });
    }
  }
  return { errores, avisos };
}

function informar(errores, avisos) {
  const gha = process.env.GITHUB_ACTIONS === 'true';
  for (const a of avisos) console.log(gha ? `::warning::${a.replaceAll('\n', '%0A')}` : `⚠ ${a}`);
  for (const e of errores) console.log(gha ? `::error::${e.replaceAll('\n', '%0A')}` : `✗ ${e}`);
}

if (import.meta.main) {
  const root = resolve(process.env.SYTUE_REPO_ROOT || join(import.meta.dir, '..'));
  const conRed = process.argv.includes('--red');
  const { errores, avisos, filas } = revisar(root, { hoy: process.env.SYTUE_HOY || undefined });
  if (conRed && errores.length === 0) {
    const r = await revisarConRed(root, filas);
    errores.push(...r.errores);
    avisos.push(...r.avisos);
  }
  informar(errores, avisos);
  if (errores.length) {
    console.log(`✗ parches de terceros: ${errores.length} problema(s) en ${filas.length} parche(s)`);
    process.exit(1);
  }
  console.log(`✓ parches de terceros: ${filas.length} registrados${conRed ? ', todos aplican sin fuzz sobre su fuente original' : ''}${avisos.length ? `, ${avisos.length} aviso(s)` : ''}`);
}
