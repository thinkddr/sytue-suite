/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El código de inserción de un vídeo: el mismo `<iframe>` que devuelve el oEmbed
 * del servicio (`services/cast/internal/http/handlers.go`, OEmbed), para que pegar
 * el código a mano y pegar el enlace en un sitio con oEmbed den lo mismo.
 */
import { inicioDeUrl } from './marcas.js';

function escapar(s: string): string {
  return s
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

/** Los anchos que se ofrecen; el primero es el de siempre, el del oEmbed. */
export const ANCHOS = [640, 480, 960, 1280] as const;

/** Cómo empieza el reproductor insertado. Van en la dirección: `?t=83&autoplay=1&loop=1`. */
export interface OpcionesInsercion {
  /** El segundo en que empieza; 0, desde el principio. */
  inicio: number;
  /** Sin sonido, que es como los navegadores lo dejan. */
  autoplay: boolean;
  bucle: boolean;
}

/**
 * Las opciones de la dirección de un reproductor insertado. Solo vale lo que se escribe
 * aquí (`1` y un tiempo de menos de un día): lo demás se ignora, y sin nada —un código de
 * antes— el reproductor se comporta como siempre.
 */
export function opcionesDeUrl(q: URLSearchParams): OpcionesInsercion {
  const s = inicioDeUrl(q.get('t')) ?? 0;
  return {
    inicio: s < 86_400 ? s : 0,
    autoplay: q.get('autoplay') === '1',
    bucle: q.get('loop') === '1',
  };
}

/** La dirección del reproductor con esas opciones; sin ninguna, la de siempre. */
export function urlConOpciones(url: string, o: OpcionesInsercion): string {
  const q = new URLSearchParams();
  if (o.inicio > 0) q.set('t', String(Math.floor(o.inicio)));
  if (o.autoplay) q.set('autoplay', '1');
  if (o.bucle) q.set('loop', '1');
  const consulta = q.toString();
  return consulta ? `${url}?${consulta}` : url;
}

/** El ancho pedido y el alto de la proporción del vídeo (16:9 si no se sabe). */
export function medidas(
  ancho: number | null,
  alto: number | null,
  w: number = ANCHOS[0],
): { w: number; h: number } {
  if (!ancho || !alto || ancho <= 0 || alto <= 0) return { w, h: Math.round((w * 9) / 16) };
  return { w, h: Math.round((w * alto) / ancho) };
}

export function codigoDeInsercion(
  urlIncrustado: string,
  titulo: string,
  ancho: number | null,
  alto: number | null,
  w: number = ANCHOS[0],
): string {
  const { h } = medidas(ancho, alto, w);
  return (
    `<iframe src="${escapar(urlIncrustado)}" width="${w}" height="${h}" frameborder="0" ` +
    `allow="autoplay; fullscreen; picture-in-picture" allowfullscreen title="${escapar(titulo)}"></iframe>`
  );
}
