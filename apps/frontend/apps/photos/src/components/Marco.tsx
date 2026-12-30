/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El marco de Sytue Photos: la Sytue Shell (barra superior con el conmutador de
 * aplicaciones, la búsqueda global y la cuenta) y, debajo, el AppShell con el carril de
 * navegación, la cabecera de la vista y sus fotos. El editor NO lo usa: es un espacio de
 * trabajo a pantalla completa.
 */
import type { ComponentChildren, JSX } from 'preact';
import { AppShell, Icon, IconButton, SectionHeader } from '@sytue/ui';
import { SytueShell } from '@sytue/shell';
import type { SytueUser } from '@sytue/auth';
import type { Locale } from '@sytue/i18n';
import { getAccessToken } from '@sytue/auth/client';
import { useT } from '../i18n/index.js';
import { Nav, type Seccion } from './Nav.js';

/**
 * La caja de contenido de TODAS las vistas: el mismo canalón que la cabecera, sin tope de
 * ancho. Son filas de fotos: en una pantalla grande caben más, y un tope solo dejaba dos
 * bandas vacías a los lados. Quien necesite más (`flex h-full flex-col`) lo añade con `cx`.
 */
export const PAGINA = 'w-full px-4 pt-3 pb-6';

export interface MarcoProps {
  user: SytueUser;
  hubBaseUrl: string;
  locale: Locale;
  /** El título de la barra del teléfono. */
  title: string;
  /** La sección del carril en la que se está. */
  activa: Seccion;
  /** La `Cabecera` de la vista: se queda arriba y las fotos pasan por debajo. */
  cabecera?: ComponentChildren;
  children: ComponentChildren;
  /** El «+» flotante de la vista (`BotonFlotante`): «Añadir fotos» en la galería. */
  flotante?: ComponentChildren;
}

export function Marco({
  user,
  hubBaseUrl,
  locale,
  title,
  activa,
  cabecera,
  children,
  flotante,
}: MarcoProps): JSX.Element {
  const t = useT(locale);
  return (
    <SytueShell
      currentApp="photos"
      user={user}
      hubBaseUrl={hubBaseUrl}
      accessToken={getAccessToken}
      locale={locale}
    >
      {/* La topbar global la pinta la Sytue Shell: el AppShell ocupa el resto. */}
      <AppShell
        topbar={null}
        class="h-[calc(100dvh-var(--spacing-topbar))]!"
        title={title}
        sidebar={<Nav t={t} locale={locale} activa={activa} />}
      >
        <div class="flex h-full min-h-0 flex-col">
          {cabecera}
          {/* `relative`: el que desplaza es este panel, no el `main` del AppShell; lo que
              lleva dentro (un `sr-only`) se ancla a él y no un piso más arriba. Con el «+»
              flotante, acaba con su hueco (`sytue-reserva-flotante`, que sin él no hace
              nada): la última fila de fotos se baja por encima. */}
          <div class="sytue-reserva-flotante relative min-h-0 flex-1 overflow-y-auto">
            {children}
          </div>
        </div>
      </AppShell>
      {/* FUERA del AppShell, como en las demás apps: es `fixed`. */}
      {flotante}
    </SytueShell>
  );
}

/**
 * La cabecera de una vista: la de la suite (`SectionHeader`), con el título de la página.
 * Con `volver`, la flecha a la página de la que cuelga (el álbum, a los álbumes); sin él,
 * el título es el de la barra del teléfono y ahí no se repite.
 */
export function Cabecera({
  titulo,
  detalle,
  volver,
  acciones,
}: {
  titulo: ComponentChildren;
  detalle?: ComponentChildren;
  volver?: { href: string; rotulo: string };
  acciones?: ComponentChildren;
}): JSX.Element {
  return (
    <SectionHeader
      level={1}
      title={titulo}
      {...(detalle ? { subtitle: detalle } : {})}
      {...(volver
        ? {
            icon: (
              <IconButton href={volver.href} label={volver.rotulo}>
                <Icon name="chevronLeft" size={18} />
              </IconButton>
            ),
          }
        : { repiteLaBarra: true })}
      {...(acciones ? { actions: acciones } : {})}
    />
  );
}
