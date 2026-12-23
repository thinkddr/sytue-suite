/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Autocorrección al escribir: comillas tipográficas en el idioma del documento, rayas, puntos
 * suspensivos, mayúscula al empezar frase y una lista propia de sustituciones. Aquí solo las
 * reglas (puras) y la preferencia; quien las aplica al folio es `canvas/autocorregir.ts`.
 *
 * Mismos vectores que la app nativa: `test/vectores/docus-funciones.json`
 * (`apps/fyne/editor/docus/autocorreccion.go`).
 */

export interface Autocorreccion {
  activa: boolean;
  comillas: boolean;
  /** «--» y «...»: la raya y los puntos suspensivos. */
  signos: boolean;
  mayuscula: boolean;
  /** Lo propio: `[lo que se escribe, lo que queda]`. */
  lista: [string, string][];
}

export const LISTA_DE_FABRICA: readonly (readonly [string, string])[] = [
  ['(c)', '©'],
  ['(r)', '®'],
  ['(tm)', '™'],
  ['->', '→'],
  ['<-', '←'],
];

export const AUTOCORRECCION: Autocorreccion = {
  activa: true,
  comillas: true,
  signos: true,
  mayuscula: true,
  lista: LISTA_DE_FABRICA.map(([a, b]) => [a, b]),
};

/** Cuántas sustituciones propias caben: más es un diccionario, no una lista. */
export const TOPE_DE_LISTA = 200;

/* ---------- Comillas por idioma ---------- */

/** `[abre, cierra, abre simple, cierra simple]`. El apóstrofo es siempre «’». */
const COMILLAS: Readonly<Record<string, readonly [string, string, string, string]>> = {
  es: ['«', '»', '“', '”'],
  it: ['«', '»', '“', '”'],
  pt: ['«', '»', '“', '”'],
  el: ['«', '»', '“', '”'],
  nb: ['«', '»', '‘', '’'],
  // En francés, con su espacio fino de no separación por dentro.
  fr: ['«\u202f', '\u202f»', '“', '”'],
  de: ['„', '“', '‚', '‘'],
  cs: ['„', '“', '‚', '‘'],
  sk: ['„', '“', '‚', '‘'],
  sl: ['„', '“', '‚', '‘'],
  lt: ['„', '“', '‚', '‘'],
  bg: ['„', '“', '‚', '‘'],
  is: ['„', '“', '‚', '‘'],
  et: ['„', '“', '‚', '‘'],
  hr: ['„', '”', '‘', '’'],
  pl: ['„', '”', '«', '»'],
  ro: ['„', '”', '«', '»'],
  hu: ['„', '”', '»', '«'],
  sv: ['”', '”', '’', '’'],
  fi: ['”', '”', '’', '’'],
  da: ['”', '”', '’', '’'],
};
const INGLESAS = ['“', '”', '‘', '’'] as const; // en, ga, mt, nl, lv y lo que no esté arriba

export const comillasDe = (idioma: string): readonly [string, string, string, string] =>
  COMILLAS[idioma.toLowerCase().split('-')[0]!] ?? INGLESAS;

/* ---------- Reglas ---------- */

export interface Correccion {
  /** Caracteres (UTF-16) que se quitan de antes del cursor. */
  quitar: number;
  /** Lo que se pone en su lugar, sin la tecla. */
  poner: string;
  /** La tecla ya va dentro de `poner` (una comilla recta que sale tipográfica). */
  tecla: boolean;
}

/** Tras estas abreviaturas el punto no acaba la frase. Las de los idiomas de la suite. */
const ABREVIATURAS = new Set(
  (
    'etc ej p pp pág págs art núm nº sr sra srta dr dra d dña prof ing lic vol ed fig cap tel aprox ' +
    'e.g i.e eg ie vs mr mrs ms st no inc ltd approx dept ' +
    'z.b bzw usw ca nr str evtl ggf inkl d.h u.a vgl abs ' +
    'm mm mme mlle av env ex p.ex cf ' +
    'sig dott ecc es pag sigg bijv enz dhr mevr blz tj tzn np ul str. prof'
  ).split(' '),
);

const ABRE = /[\s([{<«“„‘‚¿¡—–/\u00a0\u202f-]/u;
const DELIMITA = /^[\s.,;:!?)\]}»”]$/u;
const LETRA = /\p{L}/u;

/** La palabra sin espacios que acaba en el cursor. */
const ultimaPalabra = (antes: string): string => /[^\s\u00a0\u202f]*$/u.exec(antes)![0];

/** Una dirección a medio escribir no se toca: «www.», «//», un correo. */
export const pareceDireccion = (palabra: string): boolean =>
  /:\/\/|^www\.|@|\\|^[/~]|\.[a-z]{2,}\//i.test(palabra);

/**
 * Lo que cambia al escribir `tecla` tras `antes`, el texto del párrafo hasta el cursor; null
 * si nada. Una regla por tecla: la lista propia manda sobre las demás, porque alguien la
 * escribió.
 */
export function corregir(
  antes: string,
  tecla: string,
  idioma: string,
  pref: Autocorreccion,
): Correccion | null {
  if (!pref.activa) return null;
  const palabra = ultimaPalabra(antes);
  if (pareceDireccion(palabra + (tecla.trim() ? tecla : ''))) return null;

  if (DELIMITA.test(tecla)) {
    for (const [de, a] of pref.lista) {
      if (!de || !antes.endsWith(de)) continue;
      const previo = antes.slice(0, -de.length);
      // «gato» no cambia dentro de «agato»; lo que empieza por un signo, pegado sí («a->»).
      if (LETRA.test(de[0]!) && previo && !ABRE.test(previo.at(-1)!)) continue;
      return { quitar: de.length, poner: a, tecla: false };
    }
  }

  if (pref.comillas && (tecla === '"' || tecla === "'")) {
    const [ab, ci, abS, ciS] = comillasDe(idioma);
    const abre = antes === '' || ABRE.test(antes.at(-1)!);
    if (tecla === '"') return { quitar: 0, poner: abre ? ab : ci, tecla: true };
    if (!abre) {
      // Tras una letra es apóstrofo salvo que haya una simple abierta que cerrar.
      const dentro = abS !== ciS && antes.lastIndexOf(abS) > antes.lastIndexOf(ciS);
      return { quitar: 0, poner: dentro ? ciS : '’', tecla: true };
    }
    return { quitar: 0, poner: abS, tecla: true };
  }

  if (pref.signos) {
    if (tecla === '.' && antes.endsWith('..') && !antes.endsWith('...')) {
      return { quitar: 2, poner: '…', tecla: true };
    }
    if (tecla !== '-' && tecla !== '>' && antes.endsWith('--') && !/[-!<]--$/.test(antes)) {
      // Entre espacios, la raya corta; pegada a algo, la larga de incisos y diálogos.
      const suelta = /\s--$/u.test(antes) && /\s/u.test(tecla);
      return { quitar: 2, poner: suelta ? '–' : '—', tecla: false };
    }
  }

  if (pref.mayuscula && DELIMITA.test(tecla)) {
    const limpia = palabra.replace(/^[«“„‘‚("'¿¡[—–\u202f]+/u, '');
    const primera = Array.from(limpia)[0];
    if (!primera || !/^\p{Ll}$/u.test(primera)) return null;
    // «iPhone», «pH», «a.m.»: quien pone una mayúscula, un punto o una cifra dentro sabe qué
    // escribe. Y «a)» es el rótulo de un apartado, no una frase.
    if (/[\p{Lu}\p{N}.\\/_=]/u.test(limpia) || tecla === ')') return null;
    const previo = antes.slice(0, antes.length - limpia.length);
    if (!empiezaFrase(previo)) return null;
    // Sin el idioma: la mayúscula griega de `toLocaleUpperCase` pierde el acento, que al empezar
    // frase se escribe.
    const mayus = primera.toUpperCase();
    if (mayus === primera || Array.from(mayus).length !== 1) return null; // «ß»
    return { quitar: limpia.length, poner: mayus + limpia.slice(primera.length), tecla: false };
  }
  return null;
}

/** ¿Lo que se escriba tras `previo` empieza frase? */
function empiezaFrase(previo: string): boolean {
  const s = previo.replace(/[«“„‘‚("'¿¡[—–\u202f]+$/u, '');
  if (s.trim() === '') return true;
  const m = /([^\s\u00a0]*)[.!?…]["'»”’)\]]*[\s\u00a0]+$/u.exec(s);
  if (!m) return false;
  // Un «…» o un «?» puede seguir en minúscula; el punto, no, salvo el de una abreviatura.
  if (/…["'»”’)\]]*[\s\u00a0]+$/u.test(s)) return false;
  const palabra = m[1]!.replace(/^[«“„‘‚("'¿¡[]+/u, '').toLowerCase();
  if (/[!?]["'»”’)\]]*[\s\u00a0]+$/u.test(s)) return true;
  return !(ABREVIATURAS.has(palabra) || /^\p{L}$/u.test(palabra) || /^\d+$/.test(palabra));
}

/* ---------- Preferencia ---------- */

/** Lee lo guardado tolerando lo que falte o sobre. */
export function normalizarAutocorreccion(v: unknown): Autocorreccion {
  const r = (v ?? {}) as Partial<Record<keyof Autocorreccion, unknown>>;
  const si = (x: unknown): boolean => x !== false;
  const lista = Array.isArray(r.lista)
    ? r.lista
        .filter(
          (p): p is [string, string] =>
            Array.isArray(p) && typeof p[0] === 'string' && typeof p[1] === 'string' && p[0] !== '',
        )
        .slice(0, TOPE_DE_LISTA)
        .map(([a, b]) => [a, b] as [string, string])
    : LISTA_DE_FABRICA.map(([a, b]) => [a, b] as [string, string]);
  return {
    activa: si(r.activa),
    comillas: si(r.comillas),
    signos: si(r.signos),
    mayuscula: si(r.mayuscula),
    lista,
  };
}
