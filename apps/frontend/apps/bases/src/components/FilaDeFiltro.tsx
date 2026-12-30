/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una condición de filtro escrita en un formulario: la de una vista y la de un informe.
 */
import type { JSX } from 'preact';
import { Button, Icon, IconButton, Input, Select } from '@sytue/ui';
import type { BasesField } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import {
  MAX_DIAS,
  OPS_CON_DIAS,
  OPS_SIN_VALOR,
  filtroDe,
  operadoresDe,
  type FiltroBorrador,
} from '../lib/vistas.js';

/** «Condición 2»: con varias filas iguales, el lector de pantalla tiene que distinguirlas. */
export const conNumero = (texto: string, i: number): string =>
  i === 0 ? texto : `${texto} ${i + 1}`;

export function BotonAnadir(p: { texto: string; onClick: () => void }): JSX.Element {
  return (
    <div>
      <Button
        variant="secondary"
        size="sm"
        leadingIcon={<Icon name="plus" size={14} />}
        onClick={p.onClick}
      >
        {p.texto}
      </Button>
    </div>
  );
}

/** Una condición: el campo, qué se le pide y, si hace falta, con qué se compara. */
export function FilaDeFiltro(p: {
  t: T;
  n: number;
  campos: BasesField[];
  filtro: FiltroBorrador;
  onCambiar: (f: FiltroBorrador) => void;
  onQuitar: () => void;
}): JSX.Element {
  const { t, filtro: f } = p;
  const campo = p.campos.find((c) => c.id === f.campo);
  const rotulo = (clave: Parameters<T>[0]): string => conNumero(t(clave), p.n - 1);
  const poner = (valor: string): void => p.onCambiar({ ...f, valor });
  return (
    <div class="border-border-subtle flex items-start gap-2 rounded-md border p-2">
      <div class="grid min-w-0 flex-1 gap-2 sm:grid-cols-2">
        <Select
          aria-label={rotulo('view.filterField')}
          class="min-w-0 sm:col-span-2"
          value={f.campo}
          onChange={(e) => {
            const c = p.campos.find((x) => x.id === e.currentTarget.value);
            if (c) p.onCambiar(filtroDe(c));
          }}
        >
          {p.campos.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </Select>
        {campo ? (
          <Select
            aria-label={rotulo('view.filterOp')}
            value={f.op}
            onChange={(e) => {
              const op = e.currentTarget.value;
              // Pasar a «últimos N días» desde una fecha deja un valor que no es un
              // número: se propone 7 en vez de dejar el filtro sin guardar.
              const dias = OPS_CON_DIAS.includes(op) && !OPS_CON_DIAS.includes(f.op);
              p.onCambiar({ ...f, op, ...(dias ? { valor: '7' } : {}) });
            }}
          >
            {operadoresDe(campo).map((op) => (
              <option key={op} value={op}>
                {t(`view.op.${op}`)}
              </option>
            ))}
          </Select>
        ) : null}
        {!campo || OPS_SIN_VALOR.includes(f.op) ? null : OPS_CON_DIAS.includes(f.op) ? (
          <Input
            aria-label={rotulo('view.days')}
            type="number"
            inputMode="numeric"
            min={1}
            max={MAX_DIAS}
            value={f.valor}
            onInput={(e) => poner(e.currentTarget.value)}
          />
        ) : campo.kind === 'select' || campo.kind === 'multiselect' ? (
          <Select
            aria-label={rotulo('view.filterValue')}
            value={f.valor}
            onChange={(e) => poner(e.currentTarget.value)}
          >
            <option value="" />
            {(campo.choices ?? []).map((o) => (
              <option key={o} value={o}>
                {o}
              </option>
            ))}
          </Select>
        ) : campo.kind === 'checkbox' ? (
          <Select
            aria-label={rotulo('view.filterValue')}
            value={f.valor || 'true'}
            onChange={(e) => poner(e.currentTarget.value)}
          >
            <option value="true">{t('view.checked')}</option>
            <option value="false">{t('view.unchecked')}</option>
          </Select>
        ) : (
          <Input
            aria-label={rotulo('view.filterValue')}
            type={campo.kind === 'date' ? 'date' : 'text'}
            value={f.valor}
            onInput={(e) => poner(e.currentTarget.value)}
          />
        )}
      </div>
      <IconButton size="sm" label={rotulo('view.removeFilter')} onClick={p.onQuitar}>
        <Icon name="close" size={14} />
      </IconButton>
    </div>
  );
}
