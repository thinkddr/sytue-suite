/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que Sytue One ofrece en ⌘K: abrir una app, empezar algo nuevo e ir a sus páginas. No
 * pinta nada: registra su capa en la paleta de la suite, como `ComandosDeConsola`.
 */
import { esCuentaPersonal } from '@sytue/auth';
import { orgActual } from '@sytue/config';
import { translate, type Locale } from '@sytue/i18n';
import {
  useAppsDesplegadas,
  useCapaDePaleta,
  usePaletaDeLaSuite,
  useProductMap,
  useShell,
  type ComandoDeApp,
} from '@sytue/shell';
import type { IconName } from '@sytue/ui';
import { useEffect } from 'preact/hooks';
import { useT } from '../i18n/index.js';
import { altasDe, appsDelLanzador, type QuienMira } from '../lib/lanzador.js';
import { r } from '../lib/rutas.js';

const PAGINAS = [
  { ruta: '/', clave: 'shell.sections.home', icono: 'home' },
  { ruta: '/notificaciones', clave: 'inbox.heading', icono: 'bell' },
  { ruta: '/actividad', clave: 'activity.heading', icono: 'clock' },
  { ruta: '/buscar', clave: 'quick.search', icono: 'search' },
  { ruta: '/descargas', clave: 'downloads.title', icono: 'download' },
  { ruta: '/dispositivos', clave: 'quick.devices', icono: 'device' },
  { ruta: '/datos', clave: 'quick.data', icono: 'database' },
] as const satisfies readonly { ruta: string; clave: string; icono: IconName }[];

export function ComandosDelPortal({
  locale,
  puedeAdmin,
}: {
  locale: Locale;
  /** Lo decide el servidor, igual que en la galería. */
  puedeAdmin: boolean;
}): null {
  const t = useT(locale);
  const { user, accessToken, hubBaseUrl } = useShell();
  const { abierta } = usePaletaDeLaSuite();
  const { map, load } = useProductMap(accessToken);
  const { desplegadas, load: cargarApps } = useAppsDesplegadas(hubBaseUrl, accessToken);
  // Al abrir la paleta por primera vez y no al montar: la mayoría de páginas no la abren.
  useEffect(() => {
    if (!abierta) return;
    load();
    cargarApps();
  }, [abierta, load, cargarApps]);

  const quien: QuienMira = {
    locale,
    desplegadas,
    sustitutas: map,
    puedeAdmin,
    cuentaPersonal: esCuentaPersonal(user),
    org: orgActual(import.meta.env.BASE_URL) ?? user.tenant,
  };
  const apps = appsDelLanzador(quien);
  const ir = (href: string) => () => {
    window.location.href = href;
  };
  useCapaDePaleta('portal', {
    comandos: [
      ...apps
        .filter((a) => !a.disabled)
        .map((a): ComandoDeApp => ({
          id: `app:${a.key}`,
          rotulo: a.name,
          grupo: t('launcher.apps'),
          icono: 'grid',
          palabras: a.description,
          ejecutar: ir(a.href),
        })),
      ...altasDe(apps, quien).map((x): ComandoDeApp => ({
        id: x.clave,
        rotulo: t(x.clave),
        grupo: t('command.create'),
        icono: 'plus',
        ejecutar: ir(x.href),
      })),
      ...PAGINAS.map((p): ComandoDeApp => ({
        id: `ir:${p.ruta}`,
        rotulo: p.clave === 'shell.sections.home' ? translate(locale, p.clave) : t(p.clave),
        grupo: t('command.go'),
        icono: p.icono,
        ejecutar: ir(r(p.ruta)),
      })),
    ],
  });
  return null;
}
