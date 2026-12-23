/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Ayudas para las reglas del borde: las cabeceras de seguridad de siempre y el fichero
 * `_redirects` de otras plataformas. Solo proponen filas; nada se guarda hasta que la persona
 * las ve y pulsa «Guardar».
 */
/** Los topes del dominio (MaxRedirects / MaxHeaders). */
export const MAX_REGLAS = 20;

export interface FilaCabecera {
  name: string;
  value: string;
}

/**
 * Las que valen para cualquier sitio sin romperle nada a la mayoría. Faltan a propósito la
 * CSP y Permissions-Policy: dependen de qué carga y qué usa cada aplicación, y puestas a
 * ciegas la dejan en blanco o sin cámara.
 */
export const CABECERAS_DE_SEGURIDAD: readonly FilaCabecera[] = [
  { name: 'Strict-Transport-Security', value: 'max-age=31536000' },
  { name: 'X-Content-Type-Options', value: 'nosniff' },
  { name: 'X-Frame-Options', value: 'SAMEORIGIN' },
  { name: 'Referrer-Policy', value: 'strict-origin-when-cross-origin' },
];

/** Las de seguridad que faltan y caben. Una que ya esté escrita no se toca. */
export function cabecerasQueFaltan(actuales: readonly FilaCabecera[]): FilaCabecera[] {
  const puestas = actuales.filter((h) => h.name.trim() !== '');
  const nombres = new Set(puestas.map((h) => h.name.trim().toLowerCase()));
  return CABECERAS_DE_SEGURIDAD.filter((h) => !nombres.has(h.name.toLowerCase())).slice(
    0,
    Math.max(0, MAX_REGLAS - puestas.length),
  );
}

export interface FilaRedireccion {
  from: string;
  to: string;
  status?: number;
}

/** Por qué una línea no se va a añadir. */
export type MotivoDescarte = 'formato' | 'codigo' | 'comodin' | 'repetida' | 'tope';

export interface LecturaRedirects {
  nuevas: Required<FilaRedireccion>[];
  descartadas: { linea: number; texto: string; motivo: MotivoDescarte }[];
}

const CODIGOS = [301, 302, 307, 308];

/** Una línea a una regla, o el motivo de que no se pueda. */
function leerLinea(texto: string): Required<FilaRedireccion> | MotivoDescarte {
  const [from = '', destino = '', codigo = '301', ...resto] = texto.split(/\s+/);
  // Detrás del código van las condiciones (`Country=es`), que aquí no existen: aplicar la
  // regla sin su condición mandaría a todo el mundo donde solo iba una parte.
  if (resto.length > 0 || !from.startsWith('/') || from.length > 512) return 'formato';
  // `!` (forzar) es lo que ya hace el borde: la regla se aplica antes de llegar a la app.
  const status = Number(codigo.replace(/!$/, ''));
  if (!CODIGOS.includes(status)) return /^\d{3}!?$/.test(codigo) ? 'codigo' : 'formato';

  // Aquí el `*` final conserva SIEMPRE el resto de la ruta, que es lo que allí se pide con
  // `:splat`. Sin él, `/blog/* /noticias` quiere decir «todo a la misma página», y eso no se
  // puede expresar: añadirlo acabaría en `/noticiasuna-entrada`.
  const comodin = from.endsWith('*');
  if (comodin !== destino.endsWith(':splat')) return 'comodin';
  const to = comodin ? destino.slice(0, -':splat'.length) : destino;
  if (from.slice(0, -1).includes('*') || /\/:/.test(from) || /\/:/.test(to)) return 'comodin';
  // `//sitio` empieza por barra y sale a otro dominio: no es una ruta.
  const valido = (to.startsWith('/') && !to.startsWith('//')) || to.startsWith('https://');
  if (!valido || to.length > 1024) return 'formato';
  return { from, to, status };
}

/**
 * Lee un `_redirects` (el formato de Netlify y de Cloudflare Pages: origen, destino y
 * código) contra las reglas que ya hay. Una que ya tenga ese origen gana: no se sobrescribe.
 */
export function leerRedirects(
  texto: string,
  actuales: readonly FilaRedireccion[],
): LecturaRedirects {
  const puestas = actuales.filter((r) => r.from.trim() !== '');
  const origenes = new Set(puestas.map((r) => r.from.trim()));
  const out: LecturaRedirects = { nuevas: [], descartadas: [] };
  texto.split(/\r?\n/).forEach((cruda, i) => {
    const linea = cruda.replace(/(^|\s)#.*$/, '').trim();
    if (!linea) return;
    const regla = leerLinea(linea);
    const motivo =
      typeof regla === 'string'
        ? regla
        : origenes.has(regla.from)
          ? 'repetida'
          : puestas.length + out.nuevas.length >= MAX_REGLAS
            ? 'tope'
            : null;
    if (typeof regla !== 'string' && motivo === null) {
      origenes.add(regla.from);
      out.nuevas.push(regla);
    } else if (motivo !== null) {
      out.descartadas.push({ linea: i + 1, texto: linea, motivo });
    }
  });
  return out;
}
