/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo sale la marca de agua, la numeración o el encabezado: dónde, desde qué número, con
 * cuántas cifras, a qué tamaño, cuánto girado, con qué opacidad y en qué páginas. Lo que se
 * deja como está no se manda, y el motor pone lo suyo (`layerFromFields` en Go). Fyne:
 * `opcionescapa.go`.
 */
import { useId } from 'preact/hooks';
import type { DocsKey, DocsT } from '../i18n';
import type { Pagina } from './api';
import { CAMPO, CampoDePaginas, Etiquetado, usePaso } from './camposDeDialogo';
import { admiteFichero, cuentaLaCapa, posicionesDeCapa, type Capa } from './visor';

export const ROTULOS_DE_POSICION: Record<string, DocsKey> = {
  'superior-izquierda': 'pdf.dialog.capas.position.topLeft',
  'superior-centro': 'pdf.dialog.capas.position.topCenter',
  'superior-derecha': 'pdf.dialog.firmar.posicion.arribaDerecha',
  'inferior-izquierda': 'pdf.dialog.firmar.posicion.abajoIzquierda',
  'inferior-centro': 'pdf.dialog.firmar.posicion.abajoCentro',
  'inferior-derecha': 'pdf.dialog.firmar.posicion.abajoDerecha',
};

/** Lo más largo que admite el motor (`MaxLayerName` en Go). */
const MAX_NOMBRE = 100;

/** La escala que ajusta el fichero a la página (`EscalaDePagina` en Go). */
const DE_PAGINA = 'pagina';

export function OpcionesDeCapa({
  t,
  op,
  conFichero,
  total,
  hojas,
  campos,
  onOpciones,
}: {
  t: DocsT;
  op: Capa;
  /** Se hace con una imagen o un PDF, y no con un texto. */
  conFichero: boolean;
  total: number;
  hojas: readonly Pagina[];
  campos: Record<string, string>;
  /** Los campos que se suman a `{op, texto}`, pasados antes por `camposDeCapa`. */
  onOpciones: (campos: Record<string, string>) => void;
}) {
  const paso = usePaso();
  const ayuda = useId();
  const poner = (clave: string, valor: string) => onOpciones({ ...campos, [clave]: valor });
  const posiciones = posicionesDeCapa(op, conFichero);
  // Sin tocarla, la que pone el motor.
  const escala = campos.escala ?? (op === 'fondo' ? DE_PAGINA : '50');
  const cuenta = cuentaLaCapa(op);
  const numero = (clave: string, rotulo: DocsKey, min: number, max: number, valor?: string) => (
    <Etiquetado rotulo={t(rotulo)}>
      <input
        type="number"
        min={min}
        max={max}
        required={valor !== undefined}
        value={valor ?? campos[clave] ?? ''}
        onInput={(e) => poner(clave, e.currentTarget.value)}
        class={CAMPO}
      />
    </Etiquetado>
  );
  return (
    <details
      class="border-border rounded-md border p-2"
      open={paso !== null}
      // Cerrado, el navegador no puede llevar al campo que falla y no diría nada al aplicar.
      onInvalidCapture={(e) => (e.currentTarget.open = true)}
    >
      <summary class="text-text sytue-focus-ring cursor-pointer rounded text-xs">
        {t('pdf.dialog.capas.options')}
      </summary>
      <div class="mt-2 grid grid-cols-2 gap-2">
        {posiciones.length > 0 && (
          <Etiquetado rotulo={t('pdf.dialog.firmar.posicion')} class="col-span-2 min-w-0">
            <select
              value={posiciones.includes(campos.posicion ?? '') ? campos.posicion : ''}
              onChange={(e) => poner('posicion', e.currentTarget.value)}
              class={CAMPO}
            >
              <option value="">
                {t(conFichero ? 'image.align.center' : 'pdf.dialog.capas.position.default')}
              </option>
              {posiciones.map((p) => (
                <option key={p} value={p}>
                  {t(ROTULOS_DE_POSICION[p]!)}
                </option>
              ))}
            </select>
          </Etiquetado>
        )}
        {cuenta && numero('desde', 'pdf.dialog.capas.first', 1, 999999999)}
        {cuenta && numero('digitos', 'pdf.dialog.capas.digits', 1, 12)}
        {conFichero ? (
          <>
            <Etiquetado rotulo={t('pdf.dialog.capas.fileSize')} class="col-span-2 min-w-0">
              <select
                value={escala === DE_PAGINA ? DE_PAGINA : ''}
                onChange={(e) => poner('escala', e.currentTarget.value || '50')}
                class={CAMPO}
              >
                <option value={DE_PAGINA}>{t('pdf.zoom.page')}</option>
                <option value="">{t('pdf.dialog.capas.percent')}</option>
              </select>
            </Etiquetado>
            {escala !== DE_PAGINA && numero('escala', 'pdf.dialog.capas.percent', 1, 100, escala)}
            {numero('giro', 'pdf.dialog.capas.rotation', -360, 360)}
          </>
        ) : (
          numero('tamano', 'pdf.dialog.capas.size', 4, 240)
        )}
        {numero('opacidad', 'pdf.opacity', 1, 100)}
        <CampoDePaginas
          t={t}
          total={total}
          hojas={hojas}
          valor={campos.paginas ?? ''}
          onValor={(v) => poner('paginas', v)}
          class="col-span-2 min-w-0"
        />
        {admiteFichero(op) && (
          <div class="col-span-2 flex min-w-0 flex-col gap-1">
            <Etiquetado rotulo={t('pdf.layer.name')}>
              <input
                value={campos.capa ?? ''}
                maxLength={MAX_NOMBRE}
                onInput={(e) => poner('capa', e.currentTarget.value)}
                aria-describedby={ayuda}
                class={CAMPO}
              />
            </Etiquetado>
            <p id={ayuda} class="text-text-subtle text-2xs">
              {t('pdf.dialog.capas.layerHint')}
            </p>
          </div>
        )}
      </div>
      <p class="text-text-subtle text-2xs mt-2">{t('pdf.dialog.capas.optionsHint')}</p>
    </details>
  );
}
