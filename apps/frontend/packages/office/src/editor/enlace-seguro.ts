/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los enlaces que se pueden abrir desde un documento: `http:`, `https:` y `mailto:`. Un
 * `javascript:` o un `data:` que llegue de un fichero importado o de un coeditor no se
 * convierte nunca en algo que se pulsa. Lo usan las celdas de Calcus (`sheets/enlaces.ts`)
 * y los objetos de Diapos (`slides/estilo.ts`). Sin DOM salvo al abrir.
 */

const ESQUEMAS_PERMITIDOS = new Set(['http:', 'https:', 'mailto:']);

/**
 * El `href` que se puede abrir para un texto, o null si no es un enlace permitido. Exige el
 * esquema escrito (nada de adivinar «www.…»: un texto cualquiera con un punto no debe
 * volverse un enlace) y sin espacios dentro, que es lo que distingue una URL de una frase
 * que empieza por «http».
 */
export function hrefSeguro(texto: string): string | null {
  const t = texto.trim();
  if (t === '' || /\s/.test(t)) return null;
  // Esquema explícito antes de `new URL`: así un «a:b» no pasa por URL relativa ni rara.
  const esquema = /^([a-z][a-z0-9+.-]*):/i.exec(t)?.[1]?.toLowerCase();
  if (!esquema || !ESQUEMAS_PERMITIDOS.has(`${esquema}:`)) return null;
  let url: URL;
  try {
    url = new URL(t);
  } catch {
    return null;
  }
  if (!ESQUEMAS_PERMITIDOS.has(url.protocol)) return null;
  if (url.protocol === 'mailto:') return url.pathname === '' ? null : url.href;
  // «http://» sin máquina no lleva a ninguna parte.
  return url.hostname === '' ? null : url.href;
}

/** Lo que enseña el chip de un enlace: la máquina de una web o la dirección de un correo. */
export function rotuloDeEnlace(href: string): string {
  try {
    const url = new URL(href);
    if (url.protocol === 'mailto:') return decodeURIComponent(url.pathname);
    return url.hostname.replace(/^www\./, '');
  } catch {
    return href;
  }
}

/**
 * Abre el enlace en otra pestaña sin darle a la página de destino acceso a la nuestra
 * (`noopener`) ni nuestra dirección (`noreferrer`). Se vuelve a filtrar aquí por si alguien
 * llama sin filtrar.
 */
export function abrirEnlace(
  href: string,
  abrir: (url: string, destino: string, rasgos: string) => unknown = (u, d, r) =>
    window.open(u, d, r),
): boolean {
  const seguro = hrefSeguro(href);
  if (!seguro) return false;
  abrir(seguro, '_blank', 'noopener,noreferrer');
  return true;
}
