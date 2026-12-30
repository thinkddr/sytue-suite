/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Estilo de tabla», en Docus y en Diapos: la galería, donde cada muestra es una tabla pequeña con
 * las partes que estén encendidas, y las casillas de esas partes. El cálculo está en `estilosTabla.ts`.
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { cx } from '@sytue/ui';
import type { DocsKey } from '../../i18n';
import { estadoDeTabla } from '../canvas/ordenes';
import {
  aspectosDeTabla,
  COLORES_DE_TABLA,
  conOrdenDeTabla,
  FAMILIAS_DE_TABLA,
  PARTES_DE_TABLA,
  type ColorDeTabla,
  type EstiloDeTabla,
  type FamiliaDeTabla,
  type ParteDeTabla,
} from '../estilosTabla';
import type { EditorContext } from '../types';
import { Casilla } from './docus/cuerpos';
import { RibbonPopover } from './emergente';
import { CONTENT_PALETTE } from './primitives';

const FAMILIA: Record<FamiliaDeTabla, DocsKey> = {
  lineas: 'canvasTheme.light',
  rejilla: 'sheet.gridlines',
  media: 'watermark.size.medium',
  oscura: 'table.style.dark',
};
const COLOR: Record<ColorDeTabla, DocsKey> = {
  slate: 'table.style.slate',
  blue: 'table.style.blue',
  green: 'table.style.green',
  amber: 'table.style.amber',
  red: 'pdf.color.red',
  violet: 'pdf.color.violet',
};
const PARTE: Record<ParteDeTabla, DocsKey> = {
  encabezado: 'table.headerRow',
  total: 'data.table.totalsRow',
  filas: 'pivot.bandRows',
  primera: 'table.firstCol',
  ultima: 'table.lastCol',
  columnas: 'pivot.bandCols',
};

/** La rejilla de una muestra. */
const LADO = 4;
const SITIOS = Array.from({ length: LADO * LADO }, (_, k) => ({
  r: Math.floor(k / LADO),
  c: k % LADO,
  rs: 1,
  cs: 1,
}));

export function EstilosDeTablaButton({ ctx }: { ctx: EditorContext }): JSX.Element {
  return (
    <RibbonPopover
      commandId="tableStyle"
      icon="table"
      label={ctx.t('data.table.style')}
      clase="w-72"
      render={() => <EstilosDeTabla ctx={ctx} />}
    />
  );
}

export function EstilosDeTabla({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const [puesto, setPuesto] = useState(() => estadoDeTabla()?.estilo ?? null);
  const poner = (orden: string): void => {
    ctx.exec('tableStyle', orden);
    setPuesto(estadoDeTabla()?.estilo ?? null);
  };
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <div role="group" aria-label={t('data.table.style')} class="grid grid-cols-6 gap-1">
        {FAMILIAS_DE_TABLA.flatMap((familia) =>
          COLORES_DE_TABLA.map((color) => {
            const id = `${familia}-${color}`;
            const nombre = `${t(FAMILIA[familia])}, ${t(COLOR[color])}`;
            return (
              <button
                key={id}
                type="button"
                aria-label={nombre}
                title={nombre}
                aria-pressed={puesto?.familia === familia && puesto.color === color}
                class={cx(
                  'border-border aria-pressed:border-accent flex h-9 items-center justify-center rounded-sm border p-1',
                  'aria-pressed:border-2 pointer-coarse:h-11',
                  'sytue-focus-ring',
                )}
                // El papel es blanco también en el tema oscuro, como el folio.
                style={{ backgroundColor: CONTENT_PALETTE[3] }}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => poner(id)}
              >
                <Muestra estilo={conOrdenDeTabla(puesto, id)!} />
              </button>
            );
          }),
        )}
      </div>
      <button
        type="button"
        disabled={!puesto}
        class={cx(
          'text-text hover:bg-bg-subtle flex h-8 w-full items-center rounded-sm px-2 text-left text-sm disabled:opacity-40',
          'pointer-coarse:h-auto pointer-coarse:min-h-[max(44px,2.75rem)]',
          'sytue-focus-ring',
        )}
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => poner('none')}
      >
        {t('pivot.style.none')}
      </button>
      <div class="border-border grid grid-cols-2 gap-x-2 gap-y-1 border-t px-2 pt-2">
        {PARTES_DE_TABLA.map((parte) => (
          <Casilla
            key={parte}
            texto={t(PARTE[parte])}
            marcada={puesto?.partes.includes(parte) ?? false}
            apagada={!puesto}
            alCambiar={() => poner(`parte:${parte}`)}
          />
        ))}
      </div>
    </div>
  );
}

/** Una tabla de 4 × 4 con ese estilo: una raya hace de texto en cada celda. */
function Muestra({ estilo }: { estilo: EstiloDeTabla }): JSX.Element {
  const celdas = useMemo(() => aspectosDeTabla(estilo, SITIOS, LADO, LADO), [estilo]);
  const raya = (v: string): string => (v ? `1px solid #${v.split(' ')[1]}` : '0');
  return (
    <span aria-hidden="true" class="grid h-full w-full grid-cols-4">
      {celdas.map((a, k) => (
        <span
          key={k}
          class="flex items-center justify-center"
          // Cada raya la pinta la celda de su izquierda o la de encima.
          style={{
            backgroundColor: a.fondo && `#${a.fondo}`,
            borderTop: k < LADO ? raya(a.bordes[0]) : '0',
            borderRight: raya(a.bordes[1]),
            borderBottom: raya(a.bordes[2]),
            borderLeft: k % LADO === 0 ? raya(a.bordes[3]) : '0',
          }}
        >
          <span
            class="w-1"
            style={{
              height: a.negrita ? '2px' : '1px',
              backgroundColor: a.tinta ? `#${a.tinta}` : CONTENT_PALETTE[0],
            }}
          />
        </span>
      ))}
    </span>
  );
}
