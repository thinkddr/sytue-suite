/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La navegación de Sytue Fotos: el carril de la suite, como en Mail, Drive o Cast. En el
 * teléfono es el cajón del AppShell. Antes era una tira de seis pestañas encima de las
 * fotos, que ocupaba su fila en todas las páginas. Los enlaces son RELATIVOS: se resuelven
 * bajo el prefijo de la app sin ayudante.
 */
import type { JSX } from 'preact';
import { Glifo, Icon, Sidebar, SidebarItem, SidebarSection } from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';

export type Seccion = 'photos' | 'favorites' | 'albums' | 'shared' | 'duplicates' | 'trash';

export function Nav({
  t,
  locale,
  activa,
}: {
  t: T;
  /** Para el rótulo común de «Compartido conmigo» (@sytue/i18n). */
  locale: Locale;
  activa: Seccion;
}): JSX.Element {
  const seccion = (clave: Seccion, href: string, icono: JSX.Element, rotulo: string) => (
    <SidebarItem href={href} icon={icono} label={rotulo} active={activa === clave} />
  );
  return (
    <Sidebar>
      <SidebarSection>
        {seccion('photos', './', <Icon name="image" size={16} />, t('nav.photos'))}
        {seccion('favorites', 'favorites', <Icon name="corazon" size={16} />, t('nav.favorites'))}
        {seccion('albums', 'albums', <Icon name="album" size={16} />, t('nav.albums'))}
        {/* «Compartido conmigo»: los álbumes que otras personas me han dado. */}
        {seccion(
          'shared',
          'shared',
          <Icon name="users" size={16} />,
          translate(locale, 'sharedWithMe.title'),
        )}
      </SidebarSection>
      {/* Aparte, las dos de ordenar la galería y no de mirarla. */}
      <SidebarSection>
        {seccion('duplicates', 'duplicates', <GlifoRepetidas />, t('nav.duplicates'))}
        {seccion('trash', 'trash', <Icon name="trash" size={16} />, t('nav.trash'))}
      </SidebarSection>
    </Sidebar>
  );
}

/** Dos marcos superpuestos: «repetidas» no puede llevar el mismo icono que «álbumes». */
function GlifoRepetidas(): JSX.Element {
  return <Glifo d="M8 8h12v12H8zM4 16V4h12" size={16} />;
}
