/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El prefijo de las rutas internas de Sytue Fotos, con barra final.
 *
 * POR QUÉ NO VALEN LAS RELATIVAS. La app se sirve bajo `/photos`, y un
 * `href="similar?id=…"` se resuelve contra el DIRECTORIO de la página actual:
 * desde `/photos/` da `/photos/similar`, pero desde `/photos` —sin barra— da
 * `/similar`, que es un 404 en la raíz del dominio de la organización.
 *
 * Y a `/photos` sin barra se llega por el camino normal: pedirlo redirige al
 * login con `returnTo=%2Fphotos`, y al volver se aterriza justo ahí. Medido en
 * producción el 2026-09-12: «Fotos parecidas» abría
 * `https://corporate.sytue.eu/similar?id=…` → `404 page not found`.
 *
 * Es PREFIJO y no envoltorio (`ruta('/similar')`) para que cada sitio cambie en
 * un solo punto: los enlaces se arman con plantillas de varias líneas y añadir
 * un paréntesis a ocho de ellas es cómo se descuadra el noveno.
 *
 * LA ORGANIZACIÓN VIAJA DENTRO (ADR 0056). En el navegador el prefijo lleva la
 * org de la URL actual (`/photos/<org>/`), para que la navegación entre páginas
 * conserve el segmento sin pagar el 302 del middleware en cada salto. En SSR no
 * hay URL de navegador: sale sin org y es ese middleware quien la añade. Solo
 * llevan página las rutas que construyen con `RUTA`; `p` (álbum público) y la
 * plomería (`api`, `auth`) van por su lado, fuera de escopia.
 *
 * `withBase` respeta además el prefijo que publica el servidor
 * (`window.__sytueBase`), que no tiene por qué ser el del build.
 */
import { orgActual, rutaConOrg } from '@sytue/config';
import { withBase } from '@sytue/ui';

export const RUTA = withBase(
  import.meta.env.BASE_URL,
  rutaConOrg('', orgActual(import.meta.env.BASE_URL), '/'),
);

/** La página de un álbum: la tarjeta, «Ver el álbum» y la vuelta del editor. */
export const rutaDelAlbum = (id: string): string => `${RUTA}album?id=${encodeURIComponent(id)}`;

/**
 * El editor de una foto. `album`: el álbum del que se sale, para volver a él. Quien lo lee
 * lo toma como un id y compone el enlace con `RUTA`; nunca como una ruta (ver `edit.astro`).
 */
export const rutaDelEditor = (id: string, album?: string): string =>
  `${RUTA}edit?id=${encodeURIComponent(id)}${album ? `&album=${encodeURIComponent(album)}` : ''}`;

/**
 * El álbum del que se vino al editor, o `undefined`. Llega en la URL: solo vale lo que
 * parece un id, y nunca se usa como ruta.
 */
export const albumDeVuelta = (valor: string | null): string | undefined =>
  valor && /^[A-Za-z0-9-]{1,64}$/.test(valor) ? valor : undefined;

/** La vuelta del editor al álbum, con la foto que se editaba para dejarla a la vista. */
export const rutaDeVueltaAlAlbum = (album: string, foto: string): string =>
  `${rutaDelAlbum(album)}&foto=${encodeURIComponent(foto)}`;

/** La vuelta del editor a la galería, con la búsqueda que tenía si se vino de ella. */
export function rutaDeVueltaALaGaleria(anterior: string): string {
  try {
    const u = new URL(anterior);
    const suya = u.pathname === RUTA || `${u.pathname}/` === RUTA;
    return u.origin === location.origin && suya ? `${RUTA}${u.search}` : RUTA;
  } catch {
    // Sin página anterior (una pestaña nueva) se vuelve a la galería sin más.
    return RUTA;
  }
}

/**
 * «Ver en la galería» desde otra página: el día de la foto —en UTC, que es como agrupa la
 * galería— y cuál es. `PhotosApp` lo lee al entrar y lo quita de la barra.
 */
export const rutaEnLaGaleria = (foto: { id: string; takenAt: string }): string =>
  `${RUTA}?desde=${diaDe(foto.takenAt)}&foto=${encodeURIComponent(foto.id)}`;

/** El día en UTC de un instante (`AAAA-MM-DD`), o vacío si no se entiende. */
export function diaDe(iso: string): string {
  const ms = Date.parse(iso);
  return Number.isNaN(ms) ? '' : new Date(ms).toISOString().slice(0, 10);
}
