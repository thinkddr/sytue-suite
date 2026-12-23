/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Añadir a la tabla abierta las filas de un CSV: se elige el fichero, se empareja cada
 * campo con una columna (por nombre ya viene hecho) y se dice ANTES de empezar cuántos
 * registros saldrán y cuántos valores no encajan. Lo puede hacer quien edita registros:
 * no cambia el esquema. Crear una tabla nueva desde un CSV es `DialogoImportar`.
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { Button, FieldGroup, Modal, Select } from '@sytue/ui';
import type { BasesField, BasesValue } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import {
  camposDeCsv,
  emparejar,
  leerCsv,
  MAX_FILAS_ANADIDAS,
  registrosDeCsv,
  type Csv,
} from '../lib/csv.js';
import { MAX_BYTES_CSV } from '../lib/limites.js';

export function DialogoAnadirCsv(p: {
  t: T;
  tabla: string;
  campos: BasesField[];
  onAnadir: (filas: Record<string, BasesValue>[]) => void;
  onCerrar: () => void;
}): JSX.Element {
  const { t, campos } = p;
  const [csv, setCsv] = useState<Csv | null>(null);
  const [error, setError] = useState('');
  const [parejas, setParejas] = useState<Record<string, number>>({});
  const { nuevos, saltados } = useMemo(
    () => (csv ? registrosDeCsv(campos, parejas, csv.filas) : { nuevos: [], saltados: 0 }),
    [csv, campos, parejas],
  );
  const pasa = nuevos.length > MAX_FILAS_ANADIDAS;

  async function leer(f: File | undefined): Promise<void> {
    setCsv(null);
    setError('');
    if (!f) return;
    if (f.size > MAX_BYTES_CSV) {
      setError(t('import.tooBig'));
      return;
    }
    const leido = leerCsv(await f.text());
    if (!leido || leido.filas.length === 0) {
      setError(t('append.unreadable'));
      return;
    }
    setCsv(leido);
    setParejas(emparejar(campos, leido.cabecera));
  }

  return (
    <Modal
      open
      onClose={p.onCerrar}
      title={`${t('append.open')} · ${p.tabla}`}
      footer={
        <>
          <Button variant="ghost" onClick={p.onCerrar}>
            {t('common.cancel')}
          </Button>
          <Button disabled={nuevos.length === 0 || pasa} onClick={() => p.onAnadir(nuevos)}>
            {t('append.open')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4">
        <p class="text-text-muted text-sm">{t('append.help')}</p>
        <FieldGroup label={t('import.file')} htmlFor="anadir-fichero">
          <input
            id="anadir-fichero"
            type="file"
            accept=".csv,text/csv"
            class="text-text text-sm"
            onChange={(e) => void leer(e.currentTarget.files?.[0])}
          />
        </FieldGroup>
        {csv ? (
          <fieldset class="flex flex-col gap-3">
            <legend class="text-text mb-1 text-sm font-semibold">{t('append.match')}</legend>
            {camposDeCsv(campos).map((c) => (
              <FieldGroup key={c.id} label={c.name} htmlFor={`anadir-${c.id}`}>
                <Select
                  id={`anadir-${c.id}`}
                  value={String(parejas[c.id] ?? -1)}
                  onChange={(e) =>
                    setParejas({ ...parejas, [c.id]: Number(e.currentTarget.value) })
                  }
                >
                  <option value="-1">{t('view.none')}</option>
                  {csv.cabecera.map((x, i) => (
                    <option key={i} value={String(i)}>
                      {x || `#${i + 1}`}
                    </option>
                  ))}
                </Select>
              </FieldGroup>
            ))}
          </fieldset>
        ) : null}
        {csv ? (
          <p class="text-text text-sm" role="status">
            {t('append.count', { n: nuevos.length })}
            {saltados > 0 ? ` ${t('append.skipped', { n: saltados })}` : ''}
          </p>
        ) : null}
        {error || pasa ? (
          <p role="alert" class="text-danger-text text-sm">
            {error || t('append.tooMany', { max: MAX_FILAS_ANADIDAS })}
          </p>
        ) : null}
      </div>
    </Modal>
  );
}
