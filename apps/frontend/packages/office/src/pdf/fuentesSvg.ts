/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Letras de reserva en el navegador para las fuentes sin incrustar que no tiene nuestro juego
 * (Liberation: latín, griego y cirílico).
 *
 * En una página vectorial, el motor ya deja `<text>` con la familia de reserva; aquí se completa
 * la pila de familias con las del sistema para otras escrituras (CJK, árabe, hebreo, índico,
 * tailandés, símbolos y emojis) para que salgan tanto en la hoja como en las miniaturas.
 * En una página pintada (`<image data-mapa="…">`), el motor descarta el dibujo vectorial y solo
 * manda la imagen (donde esas letras salen en blanco si la fuente no iba incrustada) y la capa de
 * selección transparente `<g class="sypdf-…t">`. Cuando el documento declara fuentes sin incrustar
 * ni parecida, se pintan desde esa capa los tramos con caracteres fuera de nuestro juego, debajo de
 * la selección para no duplicar lo ya rasterizado ni tocar la copia de texto.
 */
import type { FuenteDelDocumento } from './api';
import { densidadDe } from './mapa';

/** Escrituras que no cubre Liberation: hebreo, árabe, índico, tailandés, CJK, hangul, georgiano, armenio, etíope, emojis. */
const FUERA_DE_JUEGO =
  /[\u0530-\u058F\u0590-\u05FF\u0600-\u07BF\u08A0-\u08FF\u0900-\u137F\u1780-\u17FF\u1100-\u11FF\u2600-\u27BF\u2E80-\u9FFF\uAC00-\uD7AF\uF900-\uFAFF\uFB50-\uFDFF\uFE30-\uFE4F\uFE70-\uFEFF\uFF00-\uFFEF\u{1F000}-\u{1FAFF}\u{20000}-\u{2FA1F}]/u;

const RESERVA_SANS_ESCRITURAS =
  "'Noto Sans','Noto Sans CJK SC','Noto Sans CJK JP','Noto Sans CJK KR','PingFang SC','Hiragino Sans','Yu Gothic','Microsoft YaHei','Malgun Gothic','Noto Sans Arabic','Segoe UI','Noto Sans Hebrew','Noto Sans Devanagari','Noto Sans Thai','Noto Color Emoji','Apple Color Emoji','Segoe UI Emoji','Segoe UI Symbol'";

const RESERVA_SERIF_ESCRITURAS =
  "'Noto Serif','Noto Serif CJK SC','Noto Serif CJK JP','Noto Serif CJK KR','Songti SC','Hiragino Mincho ProN','Yu Mincho','SimSun','Batang','Noto Naskh Arabic','Noto Serif Hebrew','Noto Serif Devanagari','Noto Serif Thai','Noto Color Emoji','Apple Color Emoji','Segoe UI Emoji','Segoe UI Symbol'";

const RESERVA_MONO_ESCRITURAS =
  "'Noto Sans Mono','Noto Sans Mono CJK SC','Noto Sans Mono CJK JP','Noto Sans CJK SC','PingFang SC','Microsoft YaHei','Noto Sans Arabic','Noto Color Emoji','Apple Color Emoji','Segoe UI Emoji'";

/** Pilas completas de reserva para CSS y `<canvas>`. */
export const PILAS_RESERVA = {
  sans: `Arial, "Liberation Sans", Helvetica, ${RESERVA_SANS_ESCRITURAS}, sans-serif`,
  serif: `"Times New Roman", "Liberation Serif", Georgia, Times, ${RESERVA_SERIF_ESCRITURAS}, serif`,
  mono: `"Courier New", "Liberation Mono", ui-monospace, ${RESERVA_MONO_ESCRITURAS}, monospace`,
} as const;

const PILA_CSS = {
  sans: `'Helvetica Neue',Helvetica,Arial,'Liberation Sans',${RESERVA_SANS_ESCRITURAS},sans-serif`,
  serif: `Georgia,'Times New Roman','Liberation Serif',${RESERVA_SERIF_ESCRITURAS},serif`,
  mono: `ui-monospace,'Liberation Mono','Courier New',${RESERVA_MONO_ESCRITURAS},monospace`,
} as const;

const CAPA_SELECCION = /<g class="(sypdf-[^"]+t)" transform="([^"]*)">([\s\S]*?)<\/g>/;
const BLOQUE_STYLE = /<style>([\s\S]*?)<\/style>/g;
const ELEMENTO_TEXT = /<text\b([^>]*)>([\s\S]*?)<\/text>/g;
const ELEMENTO_TSPAN = /<tspan\b([^>]*)>([\s\S]*?)<\/tspan>/g;

const decodificarXml = (s: string): string =>
  s
    .replaceAll(/&#x([0-9a-fA-F]+);/g, (_, h: string) => {
      const n = Number.parseInt(h, 16);
      return Number.isFinite(n) ? String.fromCodePoint(n) : '';
    })
    .replaceAll(/&#(\d+);/g, (_, d: string) => {
      const n = Number.parseInt(d, 10);
      return Number.isFinite(n) ? String.fromCodePoint(n) : '';
    })
    .replaceAll('&lt;', '<')
    .replaceAll('&gt;', '>')
    .replaceAll('&quot;', '"')
    .replaceAll('&apos;', "'")
    .replaceAll('&amp;', '&');

/** Si un texto tiene caracteres fuera del juego de reserva del motor (Liberation). */
export const tieneLetrasFueraDeJuego = (texto: string): boolean => FUERA_DE_JUEGO.test(texto);

/** Si el SVG es una página pintada cuya capa de selección trae letras fuera de nuestro juego. */
export function paginaPintadaConLetrasFueraDeJuego(svg: string): boolean {
  if (!svg || densidadDe(svg) === 0) return false;
  const capa = CAPA_SELECCION.exec(svg);
  if (!capa) return false;
  // El motor escribe cada tramo en su `<tspan>`: se miran los mismos que luego se pintan.
  for (const tramo of capa[3]!.matchAll(ELEMENTO_TSPAN)) {
    if (tieneLetrasFueraDeJuego(decodificarXml(tramo[2] ?? ''))) return true;
  }
  return false;
}

/** Si el documento declara al menos una fuente sin incrustar y sin sustituta propia. */
export const hayFuentesFaltantes = (fuentes: readonly FuenteDelDocumento[]): boolean =>
  fuentes.some((f) => !f.dentro && !f.parecida);

const ampliarFamiliaEnAtributos = (attrs: string): string =>
  attrs.replace(/font-family="(serif|monospace|sans-serif)"/g, (_, tipo: string) => {
    const pila =
      tipo === 'serif' ? PILA_CSS.serif : tipo === 'monospace' ? PILA_CSS.mono : PILA_CSS.sans;
    return `font-family="${pila}"`;
  });

const ampliarCss = (css: string): string =>
  css
    .replaceAll(
      "font-family:'Helvetica Neue',Helvetica,Arial,sans-serif",
      `font-family:${PILA_CSS.sans}`,
    )
    .replaceAll('font-family:Arial,Helvetica,sans-serif', `font-family:${PILA_CSS.sans}`)
    .replaceAll("font-family:Georgia,'Times New Roman',serif", `font-family:${PILA_CSS.serif}`)
    .replaceAll('font-family:ui-monospace,monospace', `font-family:${PILA_CSS.mono}`);

/**
 * Completa un SVG de página con pilas de reserva para escrituras fuera de Liberation y, en páginas
 * pintadas de un documento con fuentes sin incrustar, añade la capa visible de reserva para los
 * tramos que el mapa de bits dejó en blanco. Idempotente y sin efecto en SVGs sin `<style>` ni mapa.
 */
export function conFuentesDeReserva(
  svg: string,
  opciones: { sinIncrustar?: boolean } = {},
): string {
  if (!svg) return svg;
  let salida = svg.includes('<style>')
    ? svg.replace(BLOQUE_STYLE, (_, css: string) => `<style>${ampliarCss(css)}</style>`)
    : svg;

  if (
    !opciones.sinIncrustar ||
    densidadDe(salida) === 0 ||
    salida.includes('data-letras-reserva')
  ) {
    return salida;
  }

  const capa = CAPA_SELECCION.exec(salida);
  if (!capa) return salida;
  const [coincidencia, , transform, interior] = capa;

  const renglones: string[] = [];
  for (const mText of interior!.matchAll(ELEMENTO_TEXT)) {
    const attrsText = mText[1] ?? '';
    const cuerpo = mText[2] ?? '';
    const tspans: string[] = [];
    for (const mSpan of cuerpo.matchAll(ELEMENTO_TSPAN)) {
      const attrsSpan = mSpan[1] ?? '';
      const raw = mSpan[2] ?? '';
      if (!tieneLetrasFueraDeJuego(decodificarXml(raw))) continue;
      tspans.push(`<tspan${ampliarFamiliaEnAtributos(attrsSpan)}>${raw}</tspan>`);
    }
    if (tspans.length > 0) {
      renglones.push(`<text${ampliarFamiliaEnAtributos(attrsText)}>${tspans.join('')}</text>`);
    }
  }
  if (renglones.length === 0) return salida;

  const reserva = `<g aria-hidden="true" data-letras-reserva="1" transform="${transform}" fill="#000" style="font-family:${PILA_CSS.sans};white-space:pre;-webkit-user-select:none;user-select:none;pointer-events:none">\n${renglones.join('\n')}\n</g>\n`;
  salida = salida.replace(coincidencia, `${reserva}${coincidencia}`);
  return salida;
}
