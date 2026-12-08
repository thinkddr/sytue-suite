/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué ocupa el panel de Drive: la bóveda (lo que Shell pasa como `children`, la
 * puerta y su explorador) o, en «Compartido», lo que vive en el servidor.
 *
 * «Compartido» va FUERA de la puerta de la bóveda (ADR 0091): ver lo que te
 * comparten y dejar de compartir lo tuyo no pueden depender de abrirla. Quien no
 * puede abrirla —sin PRF, o tras soltar, que vuelve a empezar— se quedaba si no sin
 * forma de retirar un acceso.
 *
 * Va aparte de Shell para poder montar la decisión en una prueba sin montar la
 * puerta ni el explorador de la bóveda.
 */
import type { ComponentChildren } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { SharedWithMeView } from './FileBrowser.js';
import { ServidorPropio } from './ServidorPropio.js';

export function ContenidoDrive({
  compartido,
  navegacion,
  children,
}: {
  /** La sección es «Compartido» y no hay una nube externa elegida. */
  compartido: boolean;
  /** Cambia en cada clic del menú: vuelve a montar las vistas, como el explorador. */
  navegacion: number;
  /** La bóveda: la puerta con su explorador dentro. */
  children: ComponentChildren;
}) {
  // La puerta se monta la primera vez que hace falta y ya no se desmonta: al pasar a
  // «Compartido» solo se oculta. Desmontarla cierra la bóveda, y volver a «Mi unidad»
  // la abriría otra vez desde cero. Dentro, el proveedor de la bóveda tampoco se
  // desmonta, solo su explorador (BovedaAbierta): así siguen las subidas y el ZIP
  // que estuvieran en marcha. Y si se entra directamente a «Compartido» (el
  // aviso «compartido contigo» del Hub) no se monta: abrirla puede llevarse la página
  // a Sytue ID para identificarse, y aquí no hace falta.
  const [boveda, setBoveda] = useState(!compartido);
  useEffect(() => {
    if (!compartido) setBoveda(true);
  }, [compartido]);

  // Lo compartido va en un <section> y la bóveda en un <div> a propósito: la isla se
  // pinta también en el servidor, que no ve `?section=` y pinta siempre la bóveda.
  // Preact hidrata por posición y etiqueta, y sin cambiar de etiqueta reutilizaría el
  // <div> de la bóveda para lo compartido, con su clase (no la corrige al hidratar).
  return (
    <>
      {compartido ? (
        <section class="flex flex-col">
          <SharedWithMeView key={`compartido-${navegacion}`} />
          <ServidorPropio key={`servidor-${navegacion}`} />
        </section>
      ) : null}
      {boveda || !compartido ? (
        <div class={compartido ? 'hidden' : 'contents'}>{children}</div>
      ) : null}
    </>
  );
}
