/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LOS TOKENS DICEN LO MISMO EN LOS TRES SITIOS DONDE SE LEEN: `branding/tokens/spacing.json`
 * (el canon que embeben las nativas), `theme.css` (lo que de verdad pinta la web) y la
 * tabla de forma de `docs/design.md` (de la que implementan las personas y los agentes).
 *
 * Por qué hace falta: el 2026-09-15 `theme.css` subió `--z-dropdown` por encima de la
 * barra lateral y spacing.json se quedó con el orden viejo; `shadows.focus` siguió con un
 * verde que ya no era el del anillo, y design.md seguía diciendo que un botón tiene
 * 999 px de esquina cuando el código y sus tests decían 4. Cada copia, sola, parecía bien.
 */
import { expect, test } from 'bun:test';
import { existsSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const ruta = (rel: string) => fileURLToPath(new URL(rel, import.meta.url));

const TEMA = readFileSync(ruta('./theme.css'), 'utf8');
const SPACING_RUTA = ruta('./tokens/spacing.json');
const CANON_RUTA = ruta('../../../../../branding/tokens/spacing.json');
const DESIGN_RUTA = ruta('../../../../../docs/design.md');

type Hoja = {
  radii: Record<string, string>;
  zIndex: Record<string, number | string>;
  motion: { duration: Record<string, string>; easing: Record<string, string> };
  shadows: Record<string, string> & { dark: Record<string, string> };
};
const spacing = JSON.parse(readFileSync(SPACING_RUTA, 'utf8')) as Hoja;

/** Sin las notas (`$note`) del catálogo, que no son tokens. */
const sinNotas = <T>(o: Record<string, T>) =>
  Object.fromEntries(Object.entries(o).filter(([k]) => !k.startsWith('$')));

const sinComentarios = (css: string) => css.replace(/\/\*[\s\S]*?\*\//g, '');
const CSS = sinComentarios(TEMA);

/** El cuerpo del primer bloque que abre `apertura`, con las llaves emparejadas. */
function bloque(css: string, apertura: string, desde = 0): string {
  const i = css.indexOf(apertura, desde);
  if (i < 0) throw new Error(`theme.css no tiene el bloque ${apertura}`);
  const abre = css.indexOf('{', i);
  let nivel = 0;
  for (let j = abre; j < css.length; j++) {
    if (css[j] === '{') nivel++;
    else if (css[j] === '}' && --nivel === 0) return css.slice(abre + 1, j);
  }
  throw new Error(`bloque ${apertura} sin cerrar`);
}

/** Las declaraciones de PRIMER nivel de un bloque (las de bloques anidados no cuentan). */
function declaraciones(cuerpo: string): Map<string, string> {
  let plano = '';
  let nivel = 0;
  for (const c of cuerpo) {
    if (c === '{') nivel++;
    else if (c === '}') nivel--;
    else if (nivel === 0) plano += c;
  }
  const m = new Map<string, string>();
  for (const d of plano.matchAll(/(--[\w-]+)\s*:\s*([^;]+);/g)) {
    m.set(d[1]!, d[2]!.replace(/\s+/g, ' ').trim());
  }
  return m;
}

const tema = declaraciones(bloque(CSS, '@theme'));
const prefijo = (p: string) =>
  Object.fromEntries(
    [...tema].filter(([k]) => k.startsWith(p)).map(([k, v]) => [k.slice(p.length), v]),
  );

/** Las esquinas de forma, que reparte «Tokens de forma» y no son escalones de la escala. */
const RADIOS_DE_FORMA = new Set(['control', 'nav', 'card']);

test('spacing.json (la copia del frontend) es la de branding/', () => {
  if (!existsSync(CANON_RUTA)) return; // Fuera del monorepo (imagen del frontend) no está.
  expect(readFileSync(SPACING_RUTA, 'utf8'), 'ejecutar scripts/sync-branding.sh').toBe(
    readFileSync(CANON_RUTA, 'utf8'),
  );
});

test('el z-index de spacing.json es el orden de theme.css', () => {
  const json = Object.fromEntries(
    Object.entries(sinNotas(spacing.zIndex)).map(([k, v]) => [k, String(v)]),
  );
  expect(json).toEqual(prefijo('--z-'));
});

test('los radios de spacing.json son los de theme.css', () => {
  const json = sinNotas(spacing.radii);
  // `none` y `full` (50 %, relativo a la caja) los trae Tailwind: `rounded-none`/`-full`.
  const { none: _nada, full: _relativo, ...escala } = json;
  const css = Object.fromEntries(
    Object.entries(prefijo('--radius-')).filter(([k]) => !RADIOS_DE_FORMA.has(k)),
  );
  expect(escala).toEqual(css);
});

test('el motion de spacing.json es el de theme.css', () => {
  expect(sinNotas(spacing.motion.easing)).toEqual(prefijo('--ease-'));
  expect(sinNotas(spacing.motion.duration)).toEqual(prefijo('--duration-'));
});

test('las sombras y el anillo de foco de spacing.json son los de theme.css', () => {
  // `none` es `shadow-none` de Tailwind; el foco no es una sombra de elevación.
  const { dark, focus, none: _nada, ...claras } = spacing.shadows;
  expect(sinNotas(claras)).toEqual(prefijo('--shadow-'));
  const oscuro = Object.fromEntries(
    [...declaraciones(bloque(CSS, "[data-theme='dark'] {"))]
      .filter(([k]) => k.startsWith('--shadow-'))
      .map(([k, v]) => [k.slice('--shadow-'.length), v]),
  );
  expect(dark).toEqual(oscuro);
  const anillo = /:where\(:focus-visible\)\s*\{[^}]*box-shadow:\s*([^;]+);/.exec(CSS)?.[1];
  expect(focus).toBe(anillo?.trim());
});

// ---- La tabla de forma ----

/** «999 px», «999px», «0px» y «0»; «1,1» y «1.1»; los rem a px con la raíz de 16. */
function normal(valor: string): string {
  const v = valor
    .trim()
    .replace(/\s+px\b/g, 'px')
    .replace(',', '.');
  const rem = /^([\d.]+)rem$/.exec(v);
  if (rem) return normal(`${Number(rem[1]) * 16}px`);
  return v === '0px' ? '0' : v;
}

/** Filas `| `--token` | valor |` de una tabla en Markdown o en un comentario. */
function tabla(texto: string): Map<string, string> {
  const filas = new Map<string, string>();
  for (const linea of texto.split('\n')) {
    const celdas = linea.trim().split('|').slice(1);
    if (celdas.length < 2 || !celdas[0]!.includes('`--')) continue;
    // `--a` / `--b` con «800 / 700»: una fila por token. Los que abrevian (`-fill`) no
    // tienen nombre completo y son colores de rol, no medidas: no entran.
    const tokens = [...celdas[0]!.matchAll(/`(--[\w-]+)`/g)].map((m) => m[1]!);
    const valores = celdas[1]!.split('/');
    tokens.forEach((t, i) => {
      if (valores[i] !== undefined) filas.set(t, normal(valores[i]));
    });
  }
  return filas;
}

const comentarioDeForma = (() => {
  const i = TEMA.indexOf('---- Tokens de FORMA ----');
  expect(i, 'theme.css no tiene el comentario «Tokens de FORMA»').toBeGreaterThan(-1);
  return TEMA.slice(i, TEMA.indexOf('*/', i));
})();
const tablaDelTema = tabla(comentarioDeForma);

test('la tabla de «Tokens de FORMA» de theme.css es lo que declara theme.css', () => {
  expect(tablaDelTema.size).toBeGreaterThan(8);
  const raiz = declaraciones(bloque(CSS, ':root', CSS.indexOf('--sytue-nav-pad') - 40));
  const declarados = new Map([...tema, ...raiz]);
  const resuelve = (v: string): string => {
    const ref = /^var\((--[\w-]+)\)$/.exec(v);
    return ref ? resuelve(declarados.get(ref[1]!) ?? v) : normal(v);
  };
  const malos: string[] = [];
  for (const [token, valor] of tablaDelTema) {
    const real = declarados.has(token) ? resuelve(declarados.get(token)!) : 'sin declarar';
    if (real !== valor) malos.push(`${token}: tabla ${valor}, CSS ${real}`);
  }
  expect(malos).toEqual([]);
});

test('la tabla de forma de docs/design.md es la de theme.css', () => {
  if (!existsSync(DESIGN_RUTA)) return;
  const design = readFileSync(DESIGN_RUTA, 'utf8');
  const i = design.indexOf('No hay dos juegos de componentes.');
  expect(i, 'design.md ya no tiene la sección de la forma (§1.0.1)').toBeGreaterThan(-1);
  const tablaDelDoc = tabla(design.slice(i, design.indexOf('\n#', i)));
  const malos: string[] = [];
  for (const [token, valor] of tablaDelTema) {
    const doc = tablaDelDoc.get(token);
    if (!doc) malos.push(`${token}: falta en design.md`);
    else if (doc !== valor) malos.push(`${token}: design.md ${doc}, theme.css ${valor}`);
  }
  expect(malos).toEqual([]);
});
