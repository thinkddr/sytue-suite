/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los enlaces de un mensaje, para leer a dónde llevan ANTES de abrirlos. No se pide nada:
 * se lee lo que el mensaje trae.
 *
 * Gemelo de `EnlacesDelCorreo` y `SinSeguimiento` en `apps/fyne/apps/mail`; los casos, en
 * `apps/fyne/apps/mail/testdata/enlaces-del-correo.json`.
 */
import { maquinaDelDestino, TOPE_HTML } from './revisarHtml.js';

export interface EnlaceDelCorreo {
  /** Lo que se lee en el enlace; vacío si el mensaje no traía texto. */
  texto: string;
  url: string;
  dominio: string;
  /** La misma dirección sin parámetros de seguimiento. */
  limpia: string;
}

const TOPE_ENLACES = 100;
const LARGO_TEXTO = 120;

const SEGUIMIENTO = new Set(
  (
    'fbclid gclid dclid msclkid yclid igshid mc_cid mc_eid mkt_tok vero_id ' +
    '_hsenc _hsmi oly_anon_id oly_enc_id'
  ).split(' '),
);

/** Sobre el texto y sin recodificar: `URL` cambiaría lo que no se ha pedido cambiar. */
export function sinSeguimiento(url: string): string {
  const almohadilla = url.indexOf('#');
  const ancla = almohadilla < 0 ? '' : url.slice(almohadilla);
  const base = almohadilla < 0 ? url : url.slice(0, almohadilla);
  const interrogacion = base.indexOf('?');
  if (interrogacion < 0) return url;
  const quedan = base
    .slice(interrogacion + 1)
    .split('&')
    .filter((p) => {
      const nombre = p.split('=', 1)[0]!.toLowerCase();
      return !nombre.startsWith('utm_') && !SEGUIMIENTO.has(nombre);
    });
  const consulta = quedan.join('&');
  return `${base.slice(0, interrogacion)}${consulta ? `?${consulta}` : ''}${ancla}`;
}

export function enlacesDelCorreo(html: string, texto: string): EnlaceDelCorreo[] {
  const pares: { texto: string; url: string }[] = html
    ? // `DOMParser` da un documento inerte: ni ejecuta scripts ni pide imágenes.
      [
        ...new DOMParser()
          .parseFromString(html.slice(0, TOPE_HTML), 'text/html')
          .querySelectorAll('a[href]'),
      ].map((a) => ({
        texto: Array.from((a.textContent ?? '').replace(/\s+/gu, ' ').trim())
          .slice(0, LARGO_TEXTO)
          .join(''),
        url: (a.getAttribute('href') ?? '').trim(),
      }))
    : (texto.slice(0, TOPE_HTML).match(/https?:\/\/[^\s<>"']+/gi) ?? []).map((u) => ({
        texto: '',
        url: u.replace(/[.,;:!?)]+$/, ''),
      }));
  const vistas = new Set<string>();
  const enlaces: EnlaceDelCorreo[] = [];
  for (const par of pares) {
    if (!/^https?:/i.test(par.url) || vistas.has(par.url)) continue;
    vistas.add(par.url);
    enlaces.push({ ...par, dominio: maquinaDelDestino(par.url), limpia: sinSeguimiento(par.url) });
    if (enlaces.length === TOPE_ENLACES) break;
  }
  return enlaces;
}
