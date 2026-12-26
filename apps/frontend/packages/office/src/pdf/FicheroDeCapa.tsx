/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La imagen o el PDF con que se hace una marca de agua o un fondo, y qué página si es un PDF.
 * Al cambiar una ya puesta, el que lleva sirve mientras no se elija otro. Fyne:
 * `ficherocapa.go`.
 */
import { useState } from 'preact/hooks';
import { cx } from '@sytue/ui';
import type { DocsT } from '../i18n';
import { leerBase64 } from '../lib/base64';
import { CAMPO, Etiquetado } from './camposDeDialogo';
import { TIPOS_DE_IMAGEN } from './objetosDePagina';

/** Lo más grande que se admite, como en el motor (`pdf.MaxLayerFileBytes`). */
const MAX_BYTES = 25 << 20;

export interface FicheroElegido {
  nombre: string;
  /** En base64. Sin ellos es el que ya dibuja la capa que se cambia. */
  datos?: string;
}

export function FicheroDeCapa({
  t,
  fichero,
  onFichero,
  hoja,
  onHoja,
}: {
  t: DocsT;
  fichero: FicheroElegido | null;
  onFichero: (f: FicheroElegido) => void;
  hoja: string;
  onHoja: (v: string) => void;
}) {
  const [fallo, setFallo] = useState('');
  const elegir = (f: File): void => {
    const ilegible = () => setFallo(t('pdf.error.layerFile.unreadable'));
    setFallo('');
    if (f.size > MAX_BYTES) {
      setFallo(t('pdf.error.layerFile.tooLarge'));
      return;
    }
    leerBase64(f)
      .then((datos) => (datos === '' ? ilegible() : onFichero({ nombre: f.name, datos })))
      .catch(ilegible);
  };
  return (
    <>
      <label class="border-border text-text-muted hover:bg-bg-subtle sytue-focus-ring-within flex min-h-11 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-md border border-dashed px-3 py-2 text-xs">
        {fichero && (
          <span class="text-text max-w-full truncate" title={fichero.nombre}>
            {fichero.nombre}
          </span>
        )}
        {t('pdf.open.pick')}
        <input
          type="file"
          accept={`${TIPOS_DE_IMAGEN},application/pdf,.pdf`}
          required={fichero === null}
          class="sr-only"
          onChange={(e) => {
            const f = e.currentTarget.files?.[0];
            e.currentTarget.value = ''; // volver a elegir el MISMO fichero
            if (f) elegir(f);
          }}
        />
      </label>
      {fallo !== '' && (
        <p class="text-danger-text text-2xs" role="alert">
          {fallo}
        </p>
      )}
      {fichero?.datos !== undefined && /\.pdf$/i.test(fichero.nombre) && (
        <Etiquetado rotulo={t('pdf.dialog.capas.filePage')}>
          <input
            type="number"
            min={1}
            value={hoja}
            placeholder="1"
            onInput={(e) => onHoja(e.currentTarget.value)}
            class={cx(CAMPO, 'max-w-32')}
          />
        </Etiquetado>
      )}
    </>
  );
}
