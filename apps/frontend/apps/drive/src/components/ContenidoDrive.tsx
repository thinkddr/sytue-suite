/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué ocupa el panel de Drive: la bóveda (lo que Shell pasa como `children`, la
 * puerta y su explorador) o lo que vive en el servidor: «Compartido», «Documentos»,
 * «Unidades de equipo» y la nube personal que se abra.
 *
 * Del 2026-10-29 al 2026-12-24 esas tres últimas llegaban al explorador de la bóveda, que
 * no las conoce, y siempre decían «No se pudo cargar la carpeta».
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
import { useI18n } from '@sytue/i18n/preact';
import { FranjaPeticion } from '@sytue/shell';
import { DocumentsView } from './DocumentsView.js';
import type { Section } from './DriveSidebar.js';
import { SharedWithMeView } from './FileBrowser.js';
import { CloudView, type Cloud } from './PersonalClouds.js';
import { ServidorPropio } from './ServidorPropio.js';
import { TeamDrivesView } from './TeamDrives.js';

/** Si lo que se mira vive en el servidor y se ve sin abrir la bóveda. */
export const fueraDeLaBoveda = (section: Section, cloud: Cloud | null): boolean =>
  cloud !== null || section === 'shared' || section === 'documents' || section === 'team';

export function ContenidoDrive({
  section,
  cloud,
  onDesconectada,
  navegacion,
  children,
}: {
  section: Section;
  /** La nube personal abierta, si hay una: manda sobre la sección. */
  cloud: Cloud | null;
  /** Se ha desconectado la nube abierta. */
  onDesconectada: () => void;
  /** Cambia en cada clic del menú: vuelve a montar las vistas, como el explorador. */
  navegacion: number;
  /** La bóveda: la puerta con su explorador dentro. */
  children: ComponentChildren;
}) {
  // La puerta se monta la primera vez que hace falta y ya no se desmonta: al pasar a lo
  // del servidor solo se oculta. Desmontarla cierra la bóveda, y volver a «Mi unidad»
  // la abriría otra vez desde cero. Dentro, el proveedor de la bóveda tampoco se
  // desmonta, solo su explorador (BovedaAbierta): así siguen las subidas y el ZIP
  // que estuvieran en marcha. Y si se entra directamente a «Compartido» (el
  // aviso «compartido contigo» del Hub) no se monta: abrirla puede llevarse la página
  // a Sytue ID para identificarse, y aquí no hace falta.
  const { locale } = useI18n();
  // El aviso «alguien pide editar» (`hubnotify.EnlacePeticionDrive`) entra con `?request=`:
  // quien compartió ve quién lo pide y lo concede con un clic.
  const [peticion, setPeticion] = useState('');
  useEffect(() => {
    setPeticion(new URLSearchParams(window.location.search).get('request') ?? '');
  }, []);
  const fuera = fueraDeLaBoveda(section, cloud);
  const [boveda, setBoveda] = useState(!fuera);
  useEffect(() => {
    if (!fuera) setBoveda(true);
  }, [fuera]);

  // Lo del servidor va en un <section> y la bóveda en un <div> a propósito: la isla se
  // pinta también en el servidor, que no ve `?section=` y pinta siempre la bóveda.
  // Preact hidrata por posición y etiqueta, y sin cambiar de etiqueta reutilizaría el
  // <div> de la bóveda para lo otro, con su clase (no la corrige al hidratar).
  return (
    <>
      {peticion ? (
        <FranjaPeticion
          endpoint={`/api/edit-requests?id=${encodeURIComponent(peticion)}`}
          soloLectura={false}
          puedeConceder
          mensaje=""
          locale={locale}
        />
      ) : null}
      {fuera ? (
        <section class="flex flex-col">
          {cloud ? (
            <CloudView key={cloud.instance_id} cloud={cloud} onDisconnected={onDesconectada} />
          ) : section === 'documents' ? (
            <DocumentsView key={`documentos-${navegacion}`} />
          ) : section === 'team' ? (
            <TeamDrivesView key={`equipo-${navegacion}`} />
          ) : (
            <>
              <SharedWithMeView key={`compartido-${navegacion}`} />
              <ServidorPropio key={`servidor-${navegacion}`} />
            </>
          )}
        </section>
      ) : null}
      {boveda || !fuera ? <div class={fuera ? 'hidden' : 'contents'}>{children}</div> : null}
    </>
  );
}
