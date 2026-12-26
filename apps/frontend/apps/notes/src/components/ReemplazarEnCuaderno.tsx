/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Reemplazar en el cuaderno»: un texto por otro en todas sus notas, también las que esconde
 * un filtro. Dice cuántas veces sale y en cuántas notas mientras se escribe, porque es un
 * cambio que se hace a ciegas. Las protegidas no cambian, y se dice cuántas son.
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { Button, Checkbox, FieldGroup, Input, Modal } from '@sytue/ui';
import type { Note } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { estaProtegida } from '../client/marcas.js';
import { reemplazarEnNota } from './useVariasNotas.js';

const FORMULARIO = 'notes-reemplazar';

export function ReemplazarEnCuaderno({
  t,
  notas,
  onReemplazar,
  onClose,
}: {
  t: T;
  /** Todas las del cuaderno, ya legibles. */
  notas: readonly Note[];
  /** `true` si alguna ha cambiado: entonces el diálogo ha acabado. */
  onReemplazar: (buscar: string, por: string, mayusculas: boolean) => Promise<boolean>;
  onClose: () => void;
}): JSX.Element {
  const [buscar, setBuscar] = useState('');
  const [por, setPor] = useState('');
  const [mayusculas, setMayusculas] = useState(false);
  const [ocupado, setOcupado] = useState(false);
  const cuenta = useMemo(() => {
    const c = { veces: 0, notas: 0, protegidas: 0 };
    for (const n of notas) {
      const { veces } = reemplazarEnNota(
        { kind: n.kind, title: n.title ?? '', content: n.content ?? '' },
        buscar,
        '',
        mayusculas,
      );
      if (!veces) continue;
      if (estaProtegida(n.data)) {
        c.protegidas++;
        continue;
      }
      c.veces += veces;
      c.notas++;
    }
    return c;
  }, [notas, buscar, mayusculas]);
  const reemplazar = async () => {
    if (ocupado || cuenta.veces === 0) return;
    setOcupado(true);
    const hecho = await onReemplazar(buscar, por, mayusculas).finally(() => setOcupado(false));
    if (hecho) onClose();
  };
  return (
    <Modal
      open
      size="sm"
      title={t('replaceAll.title')}
      onClose={() => {
        if (!ocupado) onClose();
      }}
      footer={
        <>
          <Button variant="ghost" disabled={ocupado} onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form={FORMULARIO} loading={ocupado} disabled={cuenta.veces === 0}>
            {t('editor.replaceAll')}
          </Button>
        </>
      }
    >
      <form
        id={FORMULARIO}
        class="grid gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          void reemplazar();
        }}
      >
        <FieldGroup label={t('editor.find')} htmlFor="notes-reemplazar-buscar">
          <Input
            id="notes-reemplazar-buscar"
            value={buscar}
            autoComplete="off"
            onInput={(e) => setBuscar((e.target as HTMLInputElement).value)}
          />
        </FieldGroup>
        <FieldGroup label={t('editor.replaceWith')} htmlFor="notes-reemplazar-por">
          <Input
            id="notes-reemplazar-por"
            value={por}
            autoComplete="off"
            onInput={(e) => setPor((e.target as HTMLInputElement).value)}
          />
        </FieldGroup>
        <Checkbox
          label={t('editor.matchCase')}
          checked={mayusculas}
          onChange={(e) => setMayusculas((e.target as HTMLInputElement).checked)}
        />
        {/* Las dos cuentas cambian sin foco, mientras se escribe. */}
        <div role="status" class="text-text-muted grid min-h-10 content-start gap-0.5 text-sm">
          {buscar.trim() ? (
            <p>
              {cuenta.veces
                ? t('replaceAll.found', { count: cuenta.veces, notes: cuenta.notas })
                : t('find.none')}
            </p>
          ) : null}
          {cuenta.protegidas ? (
            <p>{t('replaceAll.protected', { count: cuenta.protegidas })}</p>
          ) : null}
        </div>
      </form>
    </Modal>
  );
}
