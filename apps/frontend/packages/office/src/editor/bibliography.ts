/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Bibliografía y citas — AYUDAS PURAS (sin DOM). El pegamento con el folio
 * (leer/escribir las fuentes embebidas, insertar citas, (re)generar la sección)
 * vive en ribbon/tabs/Bibliografia.tsx; aquí solo la lógica no trivial y
 * testeable: formatear una cita en texto «(Autor, año)» y una entrada en el estilo
 * elegido (APA, MLA, Chicago, ISO 690 o IEEE) y (re)construir la lista de bibliografía
 * con las fuentes CITADAS, ordenadas por autor —en IEEE, por orden de cita—. Los campos de las fuentes son de usuario: se ESCAPAN al
 * volcarlos a HTML (frontera de confianza, anti-XSS), igual que en mailmerge.
 * Ejecutar el self-test:
 *   cd apps/frontend && bun test packages/office/test/bibliography.test.ts
 */

/** Tipo de fuente (define el formateo APA: cursiva del título o de la revista). */
export type SourceType = 'libro' | 'articulo' | 'web';

/** Fuente bibliográfica. Los campos son texto libre del usuario (se escapan al
 *  volcarlos a HTML). `publisher` es editorial (libro) · revista (artículo) ·
 *  sitio (web); `url` solo aplica a `web`. */
export interface Source {
  id: string;
  type: SourceType;
  author: string;
  title: string;
  year: string;
  publisher: string;
  url?: string;
}

/** Los estilos de cita, en el orden del selector. Los nombres propios no se traducen. */
export const ESTILOS_DE_CITA = ['apa', 'mla', 'chicago', 'iso690', 'ieee'] as const;
export type EstiloDeCita = (typeof ESTILOS_DE_CITA)[number];
export const NOMBRE_DE_ESTILO: Readonly<Record<EstiloDeCita, string>> = {
  apa: 'APA',
  mla: 'MLA',
  chicago: 'Chicago',
  iso690: 'ISO 690',
  ieee: 'IEEE',
};
export const esEstiloDeCita = (v: unknown): v is EstiloDeCita =>
  ESTILOS_DE_CITA.includes(v as EstiloDeCita);

const HTML_ESCAPES: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;',
};

/** Escapa texto para inyectarlo como HTML (mismo criterio que exec.ts/mailmerge). */
export function escapeHtml(text: string): string {
  return text.replace(/[&<>"']/g, (ch) => HTML_ESCAPES[ch] ?? ch);
}

/**
 * Apellido para la cita en texto: lo previo a la 1.ª coma («Apellido, Nombre»),
 * o el autor entero si no hay coma (una entidad, un único nombre).
 * ponytail: un solo autor; «et al.» y varios autores llegarán si se piden.
 */
export function authorSurname(author: string): string {
  const a = author.trim();
  const comma = a.indexOf(',');
  return (comma >= 0 ? a.slice(0, comma) : a).trim();
}

/**
 * Cita en texto: «(Autor, año)» en APA e ISO 690, «(Autor año)» en Chicago, «(Autor)» en
 * MLA y «[n]» en IEEE, con `n` el orden en que se citó por primera vez. Sin autor → título;
 * sin ninguno → «Anónimo». Sin año → «s.f.» (sin fecha, criterio APA).
 */
export function citationText(source: Source, estilo: EstiloDeCita = 'apa', n = 1): string {
  if (estilo === 'ieee') return `[${n}]`;
  const who = authorSurname(source.author) || source.title.trim() || 'Anónimo';
  if (estilo === 'mla') return `(${who})`;
  const year = source.year.trim() || 's.f.';
  return estilo === 'chicago' ? `(${who} ${year})` : `(${who}, ${year})`;
}

/**
 * Entrada de bibliografía en HTML estilo APA básico, con los campos ESCAPADOS:
 * «Autor (Año). Título. Fuente. URL». Va en cursiva el título del libro/web y la
 * revista del artículo. Los segmentos vacíos se omiten; el año siempre aparece.
 */
export function apaEntry(source: Source): string {
  const a = escapeHtml(source.author.trim());
  const y = escapeHtml(source.year.trim() || 's.f.');
  const t = escapeHtml(source.title.trim());
  const p = escapeHtml(source.publisher.trim());
  const u = escapeHtml((source.url ?? '').trim());
  const italicTitle = source.type !== 'articulo'; // libro/web: título en cursiva

  const segs: string[] = [];
  segs.push(a ? `${a} (${y}).` : `(${y}).`);
  if (t) segs.push(italicTitle ? `<i>${t}</i>.` : `${t}.`);
  if (p) segs.push(source.type === 'articulo' ? `<i>${p}</i>.` : `${p}.`);
  if (u) segs.push(u);
  return segs.join(' ');
}

/** «Apellido, Nombre» → «N. Apellido», como firma IEEE; una entidad se queda como está. */
function autorIEEE(author: string): string {
  const [apellido = '', nombre = ''] = author.split(',').map((x) => x.trim());
  if (!nombre) return apellido;
  const iniciales = nombre
    .split(/[\s.]+/)
    .filter(Boolean)
    .map((x) => `${Array.from(x)[0]!.toUpperCase()}.`);
  return `${iniciales.join(' ')} ${apellido}`;
}

/** «Apellido, Nombre» → «APELLIDO, Nombre», como lo pide ISO 690. */
function autorISO(author: string): string {
  const [apellido = '', ...resto] = author.split(',');
  return resto.length ? [apellido.toUpperCase(), ...resto].join(',') : author;
}

/**
 * La entrada de una fuente en el estilo elegido, con los campos ESCAPADOS. Los segmentos
 * vacíos se omiten. `n` es su número en IEEE.
 */
export function entryHtml(source: Source, estilo: EstiloDeCita = 'apa', n = 1): string {
  if (estilo === 'apa') return apaEntry(source);
  const e = (v: string | undefined): string => escapeHtml((v ?? '').trim());
  const [y, t, p, u] = [
    e(source.year) || 's.f.',
    e(source.title),
    e(source.publisher),
    e(source.url),
  ];
  const libro = source.type === 'libro';
  const cursiva = (v: string): string => (v ? `<i>${v}</i>` : '');
  // Dentro de otra obra (una revista, un sitio) el título va entre comillas.
  const comillas = (v: string, signo: string): string => (v ? `“${v}${signo}”` : '');
  /** Une lo que no está vacío y cierra con punto. */
  const frase = (...v: string[]): string => {
    const s = v.filter(Boolean).join(', ');
    return s && !/[.!?]”?$/.test(s) ? `${s}.` : s;
  };
  const segs =
    estilo === 'mla'
      ? [
          frase(e(source.author)),
          libro ? frase(cursiva(t)) : comillas(t, '.'),
          frase(libro ? p : cursiva(p), y, u),
        ]
      : estilo === 'chicago'
        ? [
            frase(e(source.author)),
            frase(y),
            libro ? frase(cursiva(t)) : comillas(t, '.'),
            frase(libro ? p : cursiva(p)),
            u,
          ]
        : estilo === 'iso690'
          ? [
              frase(e(autorISO(source.author)), y),
              frase(source.type === 'articulo' ? t : cursiva(t)),
              frase(source.type === 'articulo' ? cursiva(p) : p),
              u,
            ]
          : [
              `[${n}]`,
              libro
                ? frase(e(autorIEEE(source.author)), cursiva(t))
                : [frase(e(autorIEEE(source.author))).replace(/\.$/, ','), comillas(t, ',')]
                    .filter((x) => x && x !== ',')
                    .join(' '),
              frase(libro ? p : cursiva(p), y),
              u,
            ];
  return segs.filter(Boolean).join(' ');
}

/** Sangría francesa de cada entrada, inline para sobrevivir al export (mismo
 *  criterio que la sangría del TDC y el estilo de las leyendas). */
const ENTRY_STYLE = 'margin:.35em 0;padding-left:2em;text-indent:-2em';

/**
 * (Re)construye el cuerpo de la bibliografía: las fuentes CITADAS (por id),
 * ordenadas por apellido y luego por título —en IEEE, por orden de cita—, cada una como
 * un `<p>` con sangría francesa y su entrada. Cadena vacía si ninguna fuente citada existe (los
 * ids colgantes —citas cuya fuente se borró— se ignoran). Pura: la cubre el
 * self-test. La ordenación por autor no depende del orden de `sources` ni de `citedIds`.
 */
export function buildBibliographyList(
  sources: Source[],
  citedIds: readonly string[],
  estilo: EstiloDeCita = 'apa',
): string {
  const numero = numerosDeCita(sources, citedIds);
  return sources
    .filter((s) => numero.has(s.id))
    .sort((a, b) =>
      estilo === 'ieee'
        ? numero.get(a.id)! - numero.get(b.id)!
        : authorSurname(a.author).localeCompare(authorSurname(b.author), 'es') ||
          a.title.localeCompare(b.title, 'es'),
    )
    .map(
      (s) =>
        `<p data-bib-entry style="${ENTRY_STYLE}">${entryHtml(s, estilo, numero.get(s.id))}</p>`,
    )
    .join('');
}

/** El número de cada fuente citada, por orden de primera cita (1, 2…). */
export function numerosDeCita(
  sources: readonly Source[],
  citedIds: readonly string[],
): Map<string, number> {
  const hay = new Set(sources.map((s) => s.id));
  const out = new Map<string, number>();
  for (const id of citedIds) if (hay.has(id) && !out.has(id)) out.set(id, out.size + 1);
  return out;
}

/**
 * HTML del marcador de cita (FUENTE ÚNICA del formato, para que insertar y
 * refrescar no diverjan). `contenteditable=false` lo hace una ficha atómica; el
 * id (nuestro) y el texto de la cita van escapados.
 */
export function citationHtml(source: Source, estilo: EstiloDeCita = 'apa', n = 1): string {
  return `<span data-citation="${escapeHtml(source.id)}" contenteditable="false">${escapeHtml(
    citationText(source, estilo, n),
  )}</span>`;
}
