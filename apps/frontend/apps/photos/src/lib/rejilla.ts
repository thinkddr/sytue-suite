/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
/**
 * La rejilla de tarjetas de álbum: «Álbumes», los álbumes cifrados, «Compartido conmigo»
 * y el esqueleto de los tres. Iba copiada en los cuatro sitios.
 *
 * Desde `sm`, tantas columnas de 11rem como quepan. Por debajo, DOS: en un teléfono de
 * 390 quedan 358 de ancho y dos columnas de 11rem con su hueco piden 376, así que el
 * `auto-fill` daba una sola, con una portada de 358 × 268 por álbum —uno por pantalla—.
 * La app nativa hace lo mismo (`rejillaDeAlbumes` en `apps/fyne/apps/photos`).
 */
const COLUMNAS = 'grid grid-cols-2 sm:grid-cols-[repeat(auto-fill,minmax(11rem,1fr))]';

/** «Álbumes» y los cifrados: portada 4:3 con título y recuento, a `gap-6` (16 en el teléfono). */
export const REJILLA_ALBUMES = `${COLUMNAS} gap-4 sm:gap-6`;

/** «Compartido conmigo»: portadas cuadradas, más juntas. */
export const REJILLA_COMPARTIDOS = `${COLUMNAS} gap-3`;
