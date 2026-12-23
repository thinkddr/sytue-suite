/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Renombrar varios a la vez: reemplazar un texto, añadir algo delante o numerarlos. Se ve
 * cómo queda cada nombre antes de aplicarlo, y uno que no vale o que ya está cogido no
 * deja seguir (`lib/nombres.ts`). Pareja de `dialogoRenombrarVarios` en la nativa.
 */
import { useMemo, useState } from 'preact/hooks';
import { Button, FieldGroup, Input, Modal, SegmentedControl, cx } from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';
import { useT } from '../i18n';
import {
  ordenDeCambio,
  renombrarVarios,
  type ConNombre,
  type NombreNuevo,
  type ReglaNombre,
} from '../lib/nombres.js';

export function RenombrarLoteDialog({
  elegidos,
  ocupados,
  onClose,
  onAplicar,
}: {
  elegidos: readonly ConNombre[];
  /** Todo lo que hay en sus carpetas: con quién pueden chocar. */
  ocupados: readonly ConNombre[];
  onClose: () => void;
  /** Los que cambian, en el orden en que ninguno pisa a otro. */
  onAplicar: (filas: NombreNuevo[]) => void;
}) {
  const { locale } = useI18n(),
    t = useT(locale);
  const [modo, setModo] = useState<ReglaNombre['modo']>('reemplazar'),
    [buscar, setBuscar] = useState(''),
    [por, setPor] = useState(''),
    [texto, setTexto] = useState(''),
    [desde, setDesde] = useState('1');
  const filas = useMemo(() => {
    const n = Number.parseInt(desde, 10);
    return renombrarVarios(
      elegidos,
      ocupados,
      modo === 'reemplazar'
        ? { modo, buscar, por }
        : modo === 'prefijo'
          ? { modo, texto }
          : { modo, texto, desde: Number.isFinite(n) ? Math.min(Math.max(n, 0), 999_999) : 1 },
    );
  }, [elegidos, ocupados, modo, buscar, por, texto, desde]);
  const cambian = filas.filter((f) => f.problema === ''),
    mal = filas.some((f) => f.problema === 'invalido' || f.problema === 'repetido');
  const aplicar = () => {
    if (!mal && cambian.length > 0) onAplicar(ordenDeCambio(filas));
  };
  return (
    <Modal
      open
      onClose={onClose}
      title={t('files.renameMany.title', { count: elegidos.length })}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('files.cancel')}
          </Button>
          <Button disabled={mal || cambian.length === 0} onClick={aplicar}>
            {t('files.rename.cta')}
          </Button>
        </>
      }
    >
      <form
        class="space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          aplicar();
        }}
      >
        <SegmentedControl
          aria-label={t('files.renameMany.mode')}
          rejilla={3}
          opciones={[
            { valor: 'reemplazar', rotulo: t('files.renameMany.replace') },
            { valor: 'prefijo', rotulo: t('files.renameMany.prefix') },
            { valor: 'numerar', rotulo: t('files.renameMany.number') },
          ]}
          valor={modo}
          onChange={setModo}
        />
        <div class="grid gap-3 sm:grid-cols-2">
          {modo === 'reemplazar' ? (
            <>
              <FieldGroup label={t('files.renameMany.find')} htmlFor="drive-lote-buscar">
                <Input
                  id="drive-lote-buscar"
                  value={buscar}
                  onInput={(e) => setBuscar(e.currentTarget.value)}
                />
              </FieldGroup>
              <FieldGroup label={t('files.renameMany.with')} htmlFor="drive-lote-por">
                <Input
                  id="drive-lote-por"
                  value={por}
                  onInput={(e) => setPor(e.currentTarget.value)}
                />
              </FieldGroup>
            </>
          ) : (
            <FieldGroup label={t('files.renameMany.text')} htmlFor="drive-lote-texto">
              <Input
                id="drive-lote-texto"
                value={texto}
                onInput={(e) => setTexto(e.currentTarget.value)}
              />
            </FieldGroup>
          )}
          {modo === 'numerar' ? (
            <FieldGroup label={t('files.renameMany.from')} htmlFor="drive-lote-desde">
              <Input
                id="drive-lote-desde"
                type="number"
                min={0}
                max={999_999}
                value={desde}
                onInput={(e) => setDesde(e.currentTarget.value)}
              />
            </FieldGroup>
          ) : null}
        </div>
        {/* Para que Intro aplique desde cualquier campo: el botón de verdad está en el pie. */}
        <button type="submit" hidden />
      </form>
      <h3 class="sytue-overline text-text-subtle mt-4 mb-1">{t('files.renameMany.preview')}</h3>
      <ul class="border-border divide-border max-h-64 divide-y overflow-y-auto rounded-md border">
        {filas.map((f) => (
          <li key={f.id} class="px-3 py-2" data-drive-nuevo-nombre={f.problema || 'cambia'}>
            <p class="text-text-subtle truncate text-sm" title={f.nombre}>
              {f.nombre}
            </p>
            <p
              class={cx(
                'truncate text-base font-medium',
                f.problema === '' || f.problema === 'igual' ? 'text-text' : 'text-danger-text',
              )}
              title={f.nuevo}
            >
              {f.nuevo || '—'}
            </p>
            {f.problema ? (
              <p
                class={cx(
                  'text-sm',
                  f.problema === 'igual' ? 'text-text-subtle' : 'text-danger-text',
                )}
              >
                {t(
                  f.problema === 'igual'
                    ? 'files.renameMany.same'
                    : f.problema === 'invalido'
                      ? 'files.renameMany.invalid'
                      : 'files.renameMany.taken',
                )}
              </p>
            ) : null}
          </li>
        ))}
      </ul>
      <p class="text-danger-text mt-2 min-h-5 text-sm" role="status">
        {mal ? t('files.renameMany.blocked') : ''}
      </p>
    </Modal>
  );
}
