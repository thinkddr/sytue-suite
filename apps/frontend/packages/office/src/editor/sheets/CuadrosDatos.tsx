/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cuadros del filtro avanzado y de «Crear nombres desde la selección».
 */
import type { JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import { Checkbox, FieldGroup, Input } from '@sytue/ui';
import type { DocsKey } from '../../i18n';
import { useT } from '../context';
import { rangoDeHoja } from './consolidar';
import { Cuadro } from './CuadroHoja';
import type { Salidas } from './DialogosHoja';
import type { OrdenFiltroAvanzado } from './filtroAvanzado';
import type { LadosNombres } from './nombres';

export interface DialogoFiltroAvanzado {
  cmd: 'advfilter';
  activa: string;
  hojas: readonly string[];
  /** Los datos que se proponen; '' si no se ha visto ninguno. */
  range: string;
}

export interface DialogoNombres {
  cmd: 'namesfrom';
  rango: string;
  /** Los bordes que parecen rótulos. */
  lados: LadosNombres;
}

export function FiltroAvanzado({
  d,
  onClose,
  onHacer,
}: Salidas & { d: DialogoFiltroAvanzado }): JSX.Element {
  const t = useT();
  const id = useId();
  const [range, setRange] = useState(d.range);
  const [criteria, setCriteria] = useState('');
  const [copyTo, setCopyTo] = useState('');
  const [unique, setUnique] = useState(false);
  const mal = (x: string): boolean =>
    x.trim() !== '' && rangoDeHoja(x, d.activa, [...d.hojas]) === null;
  const orden: OrdenFiltroAvanzado = {
    range,
    ...(criteria.trim() !== '' && { criteria }),
    ...(copyTo.trim() !== '' && { copyTo }),
    ...(unique && { unique }),
  };
  const campos: readonly [string, DocsKey, string, (x: string) => void, DocsKey?][] = [
    ['range', 'sheet.advFilter.range', range, setRange],
    ['criteria', 'sheet.advFilter.criteria', criteria, setCriteria, 'sheet.advFilter.criteriaHelp'],
    ['copy', 'sheet.advFilter.copyTo', copyTo, setCopyTo, 'sheet.advFilter.copyHelp'],
  ];
  return (
    <Cuadro
      titulo={t('sheet.advFilter')}
      size="md"
      apagado={range.trim() === '' || [range, criteria, copyTo].some(mal)}
      onClose={onClose}
      onAceptar={() => onHacer('advfilter', JSON.stringify(orden))}
    >
      {campos.map(([nombre, rotulo, valor, poner, ayuda]) => (
        <FieldGroup
          key={nombre}
          label={t(rotulo)}
          htmlFor={`${id}-${nombre}`}
          {...(ayuda && { help: t(ayuda) })}
          {...(mal(valor) && { error: t('sheet.consolidate.bad') })}
        >
          <Input
            id={`${id}-${nombre}`}
            value={valor}
            invalid={mal(valor)}
            onInput={(e) => poner(e.currentTarget.value)}
          />
        </FieldGroup>
      ))}
      <Checkbox
        label={t('sheet.advFilter.unique')}
        checked={unique}
        onChange={(e) => setUnique(e.currentTarget.checked)}
      />
    </Cuadro>
  );
}

const BORDES: readonly (keyof LadosNombres)[] = ['top', 'left', 'bottom', 'right'];

export function NombresDeSeleccion({
  d,
  onClose,
  onHacer,
}: Salidas & { d: DialogoNombres }): JSX.Element {
  const t = useT();
  const [lados, setLados] = useState(d.lados);
  return (
    <Cuadro
      titulo={t('names.fromSel')}
      apagado={!BORDES.some((x) => lados[x])}
      onClose={onClose}
      onAceptar={() => onHacer('namesfrom', JSON.stringify(lados))}
    >
      <p class="text-text-muted m-0 text-sm">{t('names.fromSel.hint', { range: d.rango })}</p>
      <div class="flex flex-col gap-1.5">
        {BORDES.map((x) => (
          <Checkbox
            key={x}
            label={t(`names.fromSel.${x}`)}
            checked={lados[x] === true}
            onChange={(e) => {
              const si = e.currentTarget.checked;
              setLados((a) => ({ ...a, [x]: si }));
            }}
          />
        ))}
      </div>
    </Cuadro>
  );
}
