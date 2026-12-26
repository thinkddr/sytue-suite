/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los caracteres de «Insertar símbolo» y su búsqueda: por el propio carácter, por la letra sin
 * su tilde («n» da ñ, ń, ň), por el código («U+20AC», «20ac»), por el nombre de su grupo
 * (traducido) o por su nombre corto, el de la entidad HTML o el inglés. Los que no se ven llevan
 * además su nombre traducido, que es lo único que los distingue.
 *
 * La app nativa lleva la misma lista (`editor/caracteres.go`); lo comprueba
 * `test/vectores/docus-funciones.json`.
 */
import { plegar } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';

export type GrupoDeCaracteres =
  | 'espacios'
  | 'puntuacion'
  | 'moneda'
  | 'matematicas'
  | 'flechas'
  | 'latinas'
  | 'griego'
  | 'simbolos';

export interface Caracter {
  c: string;
  g: GrupoDeCaracteres;
  /** Nombres cortos, separados por espacios. */
  n: string;
}

/** Los que no se ven, con la clave de su nombre y lo que se pinta en su botón. */
export const INVISIBLES: Readonly<Record<string, { nombre: DocsKey; muestra: string }>> = {
  '\u00a0': { nombre: 'chars.nbsp', muestra: '␣' },
  '\u202f': { nombre: 'chars.nnbsp', muestra: '␣' },
  '\u2011': { nombre: 'chars.nbhyphen', muestra: '‑' },
  '\u00ad': { nombre: 'chars.shy', muestra: '¬' },
  '\u2009': { nombre: 'chars.thinsp', muestra: '␣' },
  '\u2003': { nombre: 'chars.emsp', muestra: '␣' },
};

/* «carácter nombre nombre…», separados por «;». */
const LISTA: Readonly<Record<GrupoDeCaracteres, string>> = {
  espacios: '',
  puntuacion:
    '— mdash;– ndash;… hellip;« laquo;» raquo;“ ldquo;” rdquo;„ bdquo;‘ lsquo;’ rsquo apostrophe;‚ sbquo;‹ lsaquo;› rsaquo;¿ iquest;¡ iexcl;· middot;• bull;‽ interrobang;§ sect;¶ para;† dagger;‡ ddagger;′ prime;″ prime;※ reference;‰ permil',
  moneda:
    '€ euro;£ pound;¥ yen;$ dollar;¢ cent;zł zloty;₴ hryvnia;₺ lira;₽ ruble;₹ rupee;₿ bitcoin;¤ curren',
  matematicas:
    '± plusmn;× times;÷ divide;− minus;≠ ne;≈ asymp;≡ equiv;≤ le;≥ ge;∞ infin;√ radic;∑ sum;∏ prod;∫ int;∂ part;∆ delta;∇ nabla;∈ isin;∉ notin;⊂ sub;⊆ sube;∪ cup;∩ cap;∅ empty;∀ forall;∃ exist;∧ and;∨ or;¬ not;∝ prop;∠ ang;⊥ perp;∥ parallel;° deg;¹ sup1;² sup2;³ sup3;½ frac12;¼ frac14;¾ frac34;⅓ frac13;⅔ frac23',
  flechas:
    '← larr left;↑ uarr up;→ rarr right;↓ darr down;↔ harr;↕ varr;⇐ larr;⇑ uarr;⇒ rarr;⇓ darr;⇔ harr;↩ hookleft;↪ hookright;↗ nearr;↘ searr;↻ clockwise;↺ anticlockwise;➜ arrow',
  latinas:
    'á aacute;à agrave;â acirc;ä auml;ã atilde;å aring;ą aogon;ā amacr;ă abreve;æ aelig;ç ccedil;ć cacute;č ccaron;ċ cdot;ď dcaron;đ dstrok;ð eth;é eacute;è egrave;ê ecirc;ë euml;ę eogon;ė edot;ě ecaron;ē emacr;ğ gbreve;ġ gdot;ģ gcedil;ħ hstrok;í iacute;ì igrave;î icirc;ï iuml;į iogon;ī imacr;ı inodot;ķ kcedil;ł lstrok;ľ lcaron;ĺ lacute;ļ lcedil;ñ ntilde;ń nacute;ň ncaron;ņ ncedil;ó oacute;ò ograve;ô ocirc;ö ouml;õ otilde;ő odblac;ø oslash;œ oelig;ř rcaron;ŕ racute;ś sacute;š scaron;ş scedil;ș scomma;ß szlig;ť tcaron;ț tcomma;þ thorn;ú uacute;ù ugrave;û ucirc;ü uuml;ű udblac;ů uring;ų uogon;ū umacr;ý yacute;ÿ yuml;ź zacute;ž zcaron;ż zdot;ª ordf;º ordm',
  griego:
    'α alpha;β beta;γ gamma;δ delta;ε epsilon;ζ zeta;η eta;θ theta;ι iota;κ kappa;λ lambda;μ mu;ν nu;ξ xi;ο omicron;π pi;ρ rho;σ sigma;ς sigmaf;τ tau;υ upsilon;φ phi;χ chi;ψ psi;ω omega;Γ gamma;Δ delta;Θ theta;Λ lambda;Ξ xi;Π pi;Σ sigma;Φ phi;Ψ psi;Ω omega ohm',
  simbolos:
    '© copy copyright;® reg registered;™ trade trademark;℠ servicemark;№ numero;℃ celsius;℉ fahrenheit;✓ check;✗ cross;☐ box;☑ boxcheck;★ star;☆ star;♥ heart hearts;♦ diams;♣ clubs;♠ spades;♪ note music;☎ phone;✉ mail envelope;⚠ warning;♻ recycle;☀ sun;☂ umbrella;■ square;□ square;▲ triangle;▼ triangle;● circle;○ circle;◆ diamond;◇ diamond',
};

export const GRUPOS_DE_CARACTERES = Object.keys(LISTA) as GrupoDeCaracteres[];

const NOMBRES_INVISIBLES: Readonly<Record<string, string>> = {
  '\u00a0': 'nbsp',
  '\u202f': 'nnbsp',
  '\u2011': 'nbhyphen',
  '\u00ad': 'shy',
  '\u2009': 'thinsp',
  '\u2003': 'emsp',
};

export const CARACTERES: readonly Caracter[] = GRUPOS_DE_CARACTERES.flatMap((g): Caracter[] =>
  g === 'espacios'
    ? Object.keys(INVISIBLES).map((c) => ({ c, g, n: NOMBRES_INVISIBLES[c]! }))
    : LISTA[g].split(';').map((x) => {
        const i = x.indexOf(' ');
        return { c: x.slice(0, i), g, n: x.slice(i + 1) };
      }),
);

/** «U+20AC»; de más de un carácter (zł), el del primero. */
export const codigoDe = (c: string): string =>
  `U+${c.codePointAt(0)!.toString(16).toUpperCase().padStart(4, '0')}`;

/** Los que casan con `busca`; en blanco, todos. */
export function buscarCaracteres(busca: string, t: DocsT): Caracter[] {
  const q = busca.trim();
  if (!q) return [...CARACTERES];
  const p = plegar(q);
  const hex = /^(?:u\+|0x|\\u)?([0-9a-f]{4,5})$/i.exec(q)?.[1]?.toUpperCase().padStart(4, '0');
  return CARACTERES.filter(
    (x) =>
      x.c === q ||
      plegar(x.c) === p ||
      (hex !== undefined && codigoDe(x.c) === `U+${hex}`) ||
      ((p.length > 1 || x.g === 'latinas') && x.n.split(' ').some((n) => n.startsWith(p))) ||
      (p.length > 2 &&
        plegar(
          t(`chars.group.${x.g}`) + ' ' + (INVISIBLES[x.c] ? t(INVISIBLES[x.c]!.nombre) : ''),
        ).includes(p)),
  );
}
