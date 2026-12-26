/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * DirectorioDirecciones — todas las direcciones de la organización, con su persona.
 *
 * «¿De quién es facturas@?» no lo contestaba nada sin abrir las fichas una a una: los
 * alias solo se veían dentro de la de cada persona. El fichero lo arma el servidor y es
 * solo para quien administra la organización.
 */
import { useEffect, useState } from 'preact/hooks';
import { Badge, Button, Icon, Input, Modal, withBase } from '@sytue/ui';
import { contiene, type Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTGestion } from '../i18n/gestion/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import type { DireccionDeCorreo } from '../lib/gestion.js';
import { pedirJson, useCarga } from '../lib/useCarga.js';
import { EstadoDeCarga } from './EstadoDeCarga.js';

/** Las que se pintan; el resto se busca. Diez mil filas no las lee nadie. */
const A_LA_VISTA = 100;

export default function DirectorioDirecciones({
  locale,
  puedeExportar,
  onCerrar,
}: {
  locale: Locale;
  puedeExportar: boolean;
  onCerrar: () => void;
}) {
  const t = useT(locale);
  const tg = useTGestion(locale);
  const th = useTHerramientas(locale);
  const [q, setQ] = useState('');
  const [carga, ver] = useCarga(() =>
    pedirJson<{ items: DireccionDeCorreo[] }>('/api/admin/mailboxes/directory'),
  );
  useEffect(() => {
    void ver();
    // Una vez, al abrir.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  const todas = carga.estado === 'ok' ? carga.datos.items : [];
  const buscado = q.trim();
  const encontradas = buscado
    ? todas.filter((d) => [d.address, d.name, d.email].some((v) => contiene(v, buscado)))
    : todas;

  return (
    <Modal open onClose={onCerrar} title={th('herr.direcciones.titulo')} size="lg">
      <div class="flex flex-col gap-3">
        <p class="text-text-muted text-sm">{th('herr.direcciones.ayuda')}</p>
        <EstadoDeCarga carga={carga} locale={locale} onReintentar={() => void ver()} />
        {carga.estado === 'ok' ? (
          <>
            <div class="flex flex-wrap items-center gap-2">
              <div class="w-full sm:w-72">
                <Input
                  type="search"
                  value={q}
                  placeholder={th('herr.direcciones.buscar')}
                  aria-label={th('herr.direcciones.buscar')}
                  leadingIcon={<Icon name="search" size={16} />}
                  onInput={(e) => setQ(e.currentTarget.value)}
                />
              </div>
              <span class="text-text-muted text-sm tabular-nums" aria-live="polite">
                {th('herr.recuento', { count: encontradas.length, total: todas.length })}
              </span>
              {puedeExportar && todas.length > 0 ? (
                <Button
                  size="sm"
                  variant="secondary"
                  class="sm:ml-auto"
                  href={withBase(import.meta.env.BASE_URL, '/api/admin/mailboxes/export.csv')}
                >
                  {tg('gestion.directorio.exportar')}
                </Button>
              ) : null}
            </div>
            {puedeExportar && todas.length > 0 ? (
              <p class="text-text-muted text-sm">{th('herr.direcciones.aviso')}</p>
            ) : null}
            {encontradas.length === 0 ? (
              <p class="text-text-muted py-2 text-sm">{th('herr.direcciones.vacia')}</p>
            ) : (
              <ul class="border-border divide-border divide-y rounded-md border">
                {encontradas.slice(0, A_LA_VISTA).map((d) => (
                  <li
                    key={`${d.address}/${d.userId}`}
                    class="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2"
                  >
                    <span class="text-text min-w-0 flex-1 basis-52 text-sm font-medium break-all">
                      {d.address}
                    </span>
                    <Badge tone={d.primary ? 'info' : 'neutral'}>
                      {d.primary ? t('users.mailbox.primary') : th('herr.direcciones.alias')}
                    </Badge>
                    <span class="text-text-muted min-w-0 basis-52 truncate text-sm" title={d.email}>
                      {d.name || d.email || d.userId}
                    </span>
                  </li>
                ))}
              </ul>
            )}
            {encontradas.length > A_LA_VISTA ? (
              <p class="text-text-muted text-sm">
                {th('herr.direcciones.masQueVer', { count: A_LA_VISTA })}
              </p>
            ) : null}
          </>
        ) : null}
      </div>
    </Modal>
  );
}
