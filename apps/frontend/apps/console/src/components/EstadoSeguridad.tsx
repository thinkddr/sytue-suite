/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EstadoSeguridad — los seis ajustes de seguridad de la organización, cómo están y dónde
 * se cambian. Lo decide `lib/estado-seguridad.ts`. No necesita JS: la página lo pinta en
 * el servidor sin hidratarlo.
 */
import { Badge, Card, CardBody, CardHeader, CardTitle, type BadgeTone } from '@sytue/ui';
import { formatNumber, type Locale } from '@sytue/i18n';
import { useTHerramientas, type ClaveHerramientas } from '../i18n/herramientas/index.js';
import { useT, type ConsoleMessageKey } from '../i18n/index.js';
import type { AjusteSeguridad, EstadoAjuste, FilaSeguridad } from '../lib/estado-seguridad.js';
import { r } from '../lib/rutas.js';

const AJUSTE: Record<
  AjusteSeguridad,
  { titulo: ConsoleMessageKey; cuenta: ClaveHerramientas | null; href: () => string }
> = {
  segundo_factor: {
    titulo: 'users.state.withoutMfa',
    cuenta: 'herr.estado.cuantas',
    href: () => `${r('/users')}?filter=without_mfa`,
  },
  contrasenas: {
    titulo: 'passwordPolicy.title',
    cuenta: 'herr.estado.minimo',
    href: () => '#contrasenas',
  },
  sso: { titulo: 'nav.sso', cuenta: 'herr.estado.activos', href: () => r('/sso') },
  reglas: { titulo: 'access.title', cuenta: 'herr.estado.activos', href: () => r('/access') },
  auditoria: { titulo: 'sink.title', cuenta: null, href: () => r('/audit') },
  dominio: {
    titulo: 'orgDomain.title',
    cuenta: 'herr.estado.activos',
    href: () => '#dominio',
  },
};

const ESTADO: Record<EstadoAjuste, { tono: BadgeTone; rotulo: ClaveHerramientas }> = {
  bien: { tono: 'success', rotulo: 'herr.estado.bien' },
  revisar: { tono: 'warning', rotulo: 'herr.estado.revisar' },
  opcional: { tono: 'neutral', rotulo: 'herr.estado.opcional' },
  sin_datos: { tono: 'neutral', rotulo: 'herr.estado.sinDatos' },
};

export default function EstadoSeguridad({
  filas,
  locale,
}: {
  filas: readonly FilaSeguridad[];
  locale: Locale;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  return (
    <Card>
      <CardHeader>
        <CardTitle>{th('herr.estado.titulo')}</CardTitle>
      </CardHeader>
      <CardBody class="flex flex-col gap-3">
        <p class="text-text-muted text-sm">{th('herr.estado.ayuda')}</p>
        <ul class="divide-border divide-y">
          {filas.map((f) => {
            const a = AJUSTE[f.id];
            const e = ESTADO[f.estado];
            const detalle =
              f.estado === 'sin_datos' || f.estado === 'opcional'
                ? null
                : a.cuenta
                  ? th(a.cuenta, { count: formatNumber(locale, f.cuenta) })
                  : f.estado === 'revisar'
                    ? th('herr.estado.envioFalla')
                    : null;
            return (
              <li key={f.id} class="flex flex-wrap items-center gap-x-3 gap-y-1 py-2">
                <a
                  href={a.href()}
                  class="text-text sytue-focus-ring min-w-0 flex-1 basis-40 rounded text-sm font-medium hover:underline"
                >
                  {t(a.titulo)}
                </a>
                {detalle ? <span class="text-text-muted text-sm">{detalle}</span> : null}
                <Badge tone={e.tono}>{th(e.rotulo)}</Badge>
              </li>
            );
          })}
        </ul>
      </CardBody>
    </Card>
  );
}
