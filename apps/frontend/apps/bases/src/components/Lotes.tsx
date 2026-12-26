/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se ve de un trabajo de muchas filas (`lib/lote.ts`): por dónde va, con su «Parar»,
 * y el diálogo que pone el mismo valor en todas las filas marcadas.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, FieldGroup, Modal, ProgressBar, Select } from '@sytue/ui';
import type { BasesField, BasesValue } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { admiteDefecto, borradorDeDefecto, valorDeDefecto } from '../lib/defectos.js';
import type { AvanceLote } from '../lib/lote.js';
import { ControlDeValor } from './Dialogos.js';

/** Por dónde va un trabajo en marcha. Va fija abajo: se ve esté donde esté la página. */
export function AvanceDeLote(p: {
  t: T;
  /** Qué se está haciendo («Borrando», «Copiando registros»). */
  rotulo: string;
  avance: AvanceLote;
  onParar: () => void;
}): JSX.Element {
  const { hechas, fallidas, total } = p.avance;
  const van = hechas + fallidas;
  return (
    <div
      class="border-border bg-surface fixed inset-x-4 bottom-4 z-40 mx-auto flex max-w-md items-center gap-3 rounded-lg border p-3 shadow-md max-sm:bottom-[max(1rem,env(safe-area-inset-bottom))]"
      data-lote
    >
      <div class="flex min-w-0 flex-1 flex-col gap-1.5">
        <p class="text-text flex justify-between gap-2 text-sm">
          <span class="truncate">{p.rotulo}</span>
          <span class="text-text-muted shrink-0 tabular-nums">
            {p.t('batch.progress', { n: van, total })}
          </span>
        </p>
        <ProgressBar label={p.rotulo} value={total > 0 ? van / total : 0} />
      </div>
      <Button variant="secondary" size="sm" onClick={p.onParar}>
        {p.t('batch.stop')}
      </Button>
    </div>
  );
}

/** Poner un valor a un campo de todas las filas marcadas (o vaciarlo). */
export function DialogoValorEnLote(p: {
  t: T;
  campos: BasesField[];
  /** Cuántas filas se van a cambiar. */
  n: number;
  onPoner: (campo: BasesField, valor: BasesValue) => void;
  onCerrar: () => void;
}): JSX.Element {
  const { t } = p;
  const campos = p.campos.filter(admiteDefecto);
  // Sin el defecto del campo: aquí se parte de vacío, no de lo que tendría uno nuevo.
  const vacio = (c: BasesField) => borradorDeDefecto({ ...c, default: null });
  const [campo, setCampo] = useState(campos[0]!);
  const [b, setB] = useState(() => vacio(campos[0]!));
  const valor = valorDeDefecto(campo, b);
  const valido = valor !== undefined;
  return (
    <Modal
      open
      size="sm"
      onClose={p.onCerrar}
      title={t('batch.setValue')}
      footer={
        <>
          <Button variant="ghost" onClick={p.onCerrar}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form="form-valor-lote" disabled={!valido}>
            {t('common.save')}
          </Button>
        </>
      }
    >
      <form
        id="form-valor-lote"
        class="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (valor === undefined) return;
          // Una casilla sin marcar es «no», y no «sin valor por defecto».
          p.onPoner(campo, campo.kind === 'checkbox' ? b.marcado : valor);
        }}
      >
        <p class="text-text-muted text-sm">{t('batch.selected', { n: p.n })}</p>
        <FieldGroup label={t('field.name')} htmlFor="lote-campo">
          <Select
            id="lote-campo"
            value={campo.id}
            onChange={(e) => {
              const c = campos.find((x) => x.id === e.currentTarget.value)!;
              setCampo(c);
              setB(vacio(c));
            }}
          >
            {campos.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </Select>
        </FieldGroup>
        <FieldGroup
          label={t('view.filterValue')}
          htmlFor="lote-valor"
          help={t('batch.valueHelp')}
          {...(valido ? {} : { error: t('grid.invalidValue') })}
        >
          <ControlDeValor
            key={campo.id}
            t={t}
            id="lote-valor"
            campo={campo}
            borrador={b}
            onCambiar={setB}
          />
        </FieldGroup>
      </form>
    </Modal>
  );
}
