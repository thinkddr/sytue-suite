/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El encabezado y el pie de una hoja impresa (`print.headerFooter`). Cada uno son tres zonas, y cada
 * zona, un texto con los códigos de Excel (ECMA-376 §18.3.1.46): los campos (&P página, &N páginas,
 * &D fecha, &T hora, &F libro, &A hoja) y el aspecto (&B, &I, &U y &S se encienden y se apagan; &12
 * es el tamaño y &KRRGGBB, el color). Gemelo de apps/nucleo/formula/analisis/encabezado.go, que es
 * quien los imprime: testdata/encabezado.json los ata.
 */
import type { SheetHeaderFooter, SheetHeaderFooterPart, ZonasHoja } from '../types';

/** Los campos, en el orden de sus botones. */
export const CAMPOS_ZONA = ['P', 'N', 'D', 'T', 'F', 'A'] as const;
export type CampoZona = (typeof CAMPOS_ZONA)[number];
export type NombresCampo = Record<CampoZona, string>;

/** El cuerpo de serie, en puntos. */
const TAM_ZONA = 10;
const MAX_TAM = 409;
/** Las tres juntas: Excel no abre un encabezado de más de 255 con sus códigos. */
export const MAX_ZONAS = 240;
/** De lo que llega, lo que se mira. */
const MAX_CRUDA = 1000;

interface Aspecto {
  b: boolean;
  i: boolean;
  u: boolean;
  s: boolean;
  /** 0 = TAM_ZONA. */
  tam: number;
  /** «RRGGBB»; vacío = negro. */
  color: string;
}
const LISO: Aspecto = { b: false, i: false, u: false, s: false, tam: 0, color: '' };

/** Un texto o un campo, con su aspecto. */
interface Trozo {
  texto: string;
  campo?: CampoZona;
  /** Lo que se le añade al número de página. */
  suma: number;
  aspecto: Aspecto;
}

/** Las palabras con las que Excel, en cada idioma, dice negrita y cursiva en `&"fuente,estilo"`. */
const NEGRITA = /bold|negr|gras|fett|vet|grassetto|fet|pogrub|tučn|félkövér/;
const CURSIVA = /italic|cursiv|kursiv|itáli|italique|corsivo|oblique|kurzív|dőlt/;

const iguales = (a: Aspecto, b: Aspecto): boolean =>
  (Object.keys(LISO) as (keyof Aspecto)[]).every((k) => a[k] === b[k]);

/** El código que empieza en `s` (ya sin su &): el aspecto que deja y lo que ocupa. */
function codigo(s: string, a: Aspecto): [Aspecto, number] {
  const tam = /^\d{1,3}/.exec(s)?.[0];
  if (tam) {
    const n = Number(tam);
    return [n >= 1 && n <= MAX_TAM ? { ...a, tam: n } : a, tam.length];
  }
  switch (s[0]) {
    case 'B':
      return [{ ...a, b: !a.b }, 1];
    case 'I':
      return [{ ...a, i: !a.i }, 1];
    case 'U':
    case 'E': // el doble, como uno
      return [{ ...a, u: !a.u }, 1];
    case 'S':
      return [{ ...a, s: !a.s }, 1];
    case 'K':
      if (/^K[\dA-F]{6}/i.test(s)) return [{ ...a, color: s.slice(1, 7).toUpperCase() }, 7];
      // Un color del tema, con su matiz.
      return /^K..[+-].{3}/su.test(s) ? [{ ...a, color: '' }, 7] : [a, 1];
    case '"': {
      const fin = s.indexOf('"', 1);
      if (fin < 0) return [a, s.length];
      const fuente = s.slice(1, fin);
      const estilo = fuente.slice(fuente.lastIndexOf(',') + 1).toLowerCase();
      return [{ ...a, b: NEGRITA.test(estilo), i: CURSIVA.test(estilo) }, fin + 1];
    }
    default:
      return [a, String.fromCodePoint(s.codePointAt(0)!).length];
  }
}

/** Parte una zona en sus tramos. Lo que no se entiende (una imagen, una fuente) se deja fuera. */
function leerZona(entera: string): Trozo[] {
  const s = Array.from(entera.slice(0, 4 * MAX_CRUDA))
    .slice(0, MAX_CRUDA)
    .join('');
  const out: Trozo[] = [];
  let a = LISO;
  const texto = (c: string): void => {
    const u = out.at(-1);
    if (u && !u.campo && iguales(u.aspecto, a)) u.texto += c;
    else out.push({ texto: c, suma: 0, aspecto: a });
  };
  for (let i = 0; i < s.length;) {
    const c = s[i]!;
    i++;
    if (c !== '&') {
      if (c >= ' ' || c === '\n') texto(c);
      else if (c === '\t') texto(' ');
      continue;
    }
    if (i === s.length) break;
    const d = s[i]!;
    if (d === '&') {
      texto('&');
      i++;
    } else if ((CAMPOS_ZONA as readonly string[]).includes(d)) {
      const suma = d === 'P' ? (/^[+-]\d{1,4}/.exec(s.slice(i + 1))?.[0] ?? '') : '';
      out.push({ texto: '', campo: d as CampoZona, suma: Number(suma) || 0, aspecto: a });
      i += 1 + suma.length;
    } else {
      const [sig, n] = codigo(s.slice(i), a);
      a = sig;
      i += n;
    }
  }
  return out;
}

const conSigno = (n: number): string => (n > 0 ? `+${String(n)}` : n < 0 ? String(n) : '');

/** Los códigos que llevan de un aspecto a otro. */
function cambios(a: Aspecto, sig: Aspecto): string[] {
  return [
    ...(sig.tam !== a.tam ? [String(sig.tam || TAM_ZONA)] : []),
    ...(sig.color !== a.color ? [`K${sig.color || '000000'}`] : []),
    ...(['b', 'i', 'u', 's'] as const).filter((k) => sig[k] !== a[k]).map((k) => k.toUpperCase()),
  ];
}

/** La inversa de leerZona, sin códigos de más. */
function escribirZona(ts: Trozo[]): string {
  let out = '';
  let a = LISO;
  for (const t of ts) {
    if (!t.campo && t.texto === '') continue;
    const cs = cambios(a, t.aspecto);
    a = t.aspecto;
    out += cs.map((c) => `&${c}`).join('');
    if (t.campo) {
      out += `&${t.campo}${conSigno(t.suma)}`;
      continue;
    }
    // Una cifra tras el tamaño sería más tamaño.
    if (/^\d/.test(cs.at(-1) ?? '') && /^\d/.test(t.texto)) out += ' ';
    out += t.texto.replaceAll('&', '&&');
  }
  return out;
}

/** Cada zona como la escribe escribirZona, y las tres dentro de lo que admite Excel. */
function sanearZonas(v: unknown): ZonasHoja {
  let libre = MAX_ZONAS;
  const crudas: unknown[] = Array.isArray(v) ? v : [];
  return [0, 1, 2].map((i) => {
    const cruda = crudas[i];
    const ts = leerZona(typeof cruda === 'string' ? cruda : '');
    let s = escribirZona(ts);
    while (s.length > libre) {
      const u = ts.at(-1)!;
      const cs = Array.from(u.texto);
      if (cs.length > 1) u.texto = cs.slice(0, -1).join('');
      else ts.pop();
      s = escribirZona(ts);
    }
    if (ts.every((t) => !t.campo && /^[ \n]*$/.test(t.texto))) s = '';
    libre -= s.length;
    return s;
  }) as ZonasHoja;
}

/** Lo que sale si la hoja no dice nada. */
export const ENCABEZADO_DE_SERIE: SheetHeaderFooterPart = { footer: ['', '&A   &P / &N', ''] };

function parte(v: unknown): SheetHeaderFooterPart | null {
  if (v === null || typeof v !== 'object') return null;
  const p = v as Record<string, unknown>;
  const header = sanearZonas(p.header);
  const footer = sanearZonas(p.footer);
  return {
    ...(header.some(Boolean) ? { header } : {}),
    ...(footer.some(Boolean) ? { footer } : {}),
  };
}

/** Solo lo que se entiende; null si es lo de serie. */
export function sanearEncabezado(v: unknown): SheetHeaderFooter | null {
  const todas = parte(v);
  if (!todas) return null;
  const { first, even } = v as Record<string, unknown>;
  const [primera, pares] = [parte(first), parte(even)];
  if (!primera && !pares && JSON.stringify(todas) === JSON.stringify(ENCABEZADO_DE_SERIE)) {
    return null;
  }
  return { ...todas, ...(primera ? { first: primera } : {}), ...(pares ? { even: pares } : {}) };
}

// ---- cómo se escribe una zona en el cuadro ----

/**
 * Una zona para escribirla: los campos van por su nombre entre corchetes, como «[Página]», y los
 * cambios de aspecto de dentro, como «[b]», «[12]» o «[#FF0000]». La negrita, la cursiva y el
 * subrayado del principio van aparte, en sus botones.
 */
export interface TextoZona {
  texto: string;
  b: boolean;
  i: boolean;
  u: boolean;
}

export function textoDeZona(zona: string, nombres: NombresCampo): TextoZona {
  const ts = leerZona(zona);
  const { b, i, u } = ts[0]?.aspecto ?? LISO;
  let a: Aspecto = { ...LISO, b, i, u };
  let texto = '';
  for (const t of ts) {
    for (const c of cambios(a, t.aspecto)) {
      texto += c.startsWith('K') ? `[#${c.slice(1)}]` : `[${c.toLowerCase()}]`;
    }
    a = t.aspecto;
    texto += t.campo ? `[${nombres[t.campo]}]${conSigno(t.suma)}` : t.texto;
  }
  return { texto, b, i, u };
}

/** El código de lo que hay entre corchetes; null si es solo texto. */
function corchete(dentro: string, nombres: NombresCampo): string | null {
  const d = dentro.toLowerCase();
  const campo = CAMPOS_ZONA.find((c) => nombres[c].toLowerCase() === d);
  if (campo) return campo;
  if (/^[bius]$/.test(d)) return d.toUpperCase();
  if (/^#[\da-f]{6}$/.test(d)) return `K${d.slice(1).toUpperCase()}`;
  const n = /^\d{1,3}$/.test(d) ? Number(d) : 0;
  return n >= 1 && n <= MAX_TAM ? String(n) : null;
}

/** La inversa de textoDeZona. Lo que va entre corchetes y no es un campo es texto. */
export function zonaDeTexto(t: TextoZona, nombres: NombresCampo): string {
  let out = `${t.b ? '&B' : ''}${t.i ? '&I' : ''}${t.u ? '&U' : ''}`;
  let trasTam = false;
  for (const [trozo] of t.texto.matchAll(/\[[^[\]]+\]|\[|[^[]+/g)) {
    const c =
      trozo.endsWith(']') && trozo.startsWith('[') ? corchete(trozo.slice(1, -1), nombres) : null;
    if (c) {
      out += `&${c}`;
      trasTam = /^\d/.test(c);
      continue;
    }
    out += (trasTam && /^\d/.test(trozo) ? ' ' : '') + trozo.replaceAll('&', '&&');
    trasTam = false;
  }
  return escribirZona(leerZona(out));
}
