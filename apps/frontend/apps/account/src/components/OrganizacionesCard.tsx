/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * TUS ORGANIZACIONES: en cuáles está esta cuenta, con qué rol y en qué estado, y pasar a
 * trabajar en otra. El selector del menú de la Shell solo da el nombre; el rol y que una
 * esté suspendida no se veían en ningún sitio.
 *
 * Una organización que no está activa se enseña y se dice, pero no se ofrece cambiar a
 * ella: Sytue ID no lo dejaría. Entrar en una, o dejarla, lo gestiona su administración.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Badge, Button, Card, EmptyState } from '@sytue/ui';
import { cambiarDeOrganizacion } from '@sytue/auth/client';
import type { AccountMessageKey, T } from '../i18n/index.js';
import { useRecurso } from '../lib/recurso.js';
import type { Yo } from '../lib/yo.js';
import { FilasCargando } from './FilasCargando.js';
import { FILA_CON_ACCIONES, LISTA, TEXTO_DE_FILA } from './filas.js';

const ROL: Record<string, AccountMessageKey> = {
  owner: 'orgs.role.owner',
  admin: 'orgs.role.admin',
  member: 'orgs.role.member',
  billing: 'orgs.role.billing',
};

export function OrganizacionesCard({ t }: { t: T }): JSX.Element {
  const { valor: yo, error, releer } = useRecurso<Yo>('/api/me');
  const [cambiando, setCambiando] = useState('');
  const [fallo, setFallo] = useState(false);
  const orgs = yo?.memberships ?? [];

  async function cambiar(id: string): Promise<void> {
    setCambiando(id);
    setFallo(false);
    // Si sale bien, la página se va al inicio de sesión de la otra y vuelve.
    if (await cambiarDeOrganizacion(id)) return;
    setCambiando('');
    setFallo(true);
  }

  return (
    <Card id="organizaciones">
      <div class="flex flex-col gap-4 p-4 sm:p-5">
        <h2 class="text-lg font-semibold">{t('orgs.title')}</h2>
        {fallo ? (
          <p role="alert" class="text-danger-text text-sm">
            {t('orgs.switch_failed')}
          </p>
        ) : null}
        {!yo && error ? (
          <div role="alert" class="flex items-center justify-between gap-3">
            <p class="text-danger-text text-sm">{t('orgs.failed')}</p>
            <Button variant="ghost" onClick={() => void releer()}>
              {t('common.retry')}
            </Button>
          </div>
        ) : !yo ? (
          <FilasCargando etiqueta={t('common.loading')} accion="boton" />
        ) : orgs.length === 0 ? (
          <EmptyState compact headingLevel={3} title={t('orgs.empty')} />
        ) : (
          <ul class={LISTA}>
            {orgs.map((o) => {
              const enUso = o.slug === yo.active_org;
              const activa = o.status === 'active';
              return (
                <li key={o.org_id} class={FILA_CON_ACCIONES}>
                  <div class={TEXTO_DE_FILA}>
                    <p class="flex flex-wrap items-center gap-2 text-sm font-medium">
                      <span class="min-w-0 break-words">{o.name || o.slug}</span>
                      {enUso ? <Badge tone="success">{t('orgs.in_use')}</Badge> : null}
                      {activa ? null : <Badge tone="warning">{t('orgs.not_active')}</Badge>}
                    </p>
                    <p class="text-text-muted text-xs">
                      {o.kind === 'personal'
                        ? t('orgs.personal')
                        : Object.hasOwn(ROL, o.role)
                          ? t(ROL[o.role]!)
                          : o.role}
                    </p>
                  </div>
                  {!enUso && activa ? (
                    <Button
                      variant="secondary"
                      size="sm"
                      loading={cambiando === o.org_id}
                      disabled={cambiando !== ''}
                      aria-label={t('orgs.switch_named', { org: o.name || o.slug })}
                      onClick={() => void cambiar(o.org_id)}
                    >
                      {t('orgs.switch')}
                    </Button>
                  ) : null}
                </li>
              );
            })}
          </ul>
        )}
        <p class="text-text-muted text-xs">{t('orgs.hint')}</p>
      </div>
    </Card>
  );
}

export default OrganizacionesCard;
