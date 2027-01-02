/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los campos del editor de fotos: el deslizador, la opción de un grupo, el color y la lista.
 * Son los mismos en los ajustes, en las capas y en las herramientas.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import { formatNumber, type Locale } from '@sytue/i18n';
import { cx, Icon, IconButton, Input, Select } from '@sytue/ui';
import type { Formato } from '../editor/catalogo.js';

/** Un valor escrito como en el idioma. */
export function escribir(locale: Locale, v: number, formato: Formato): string {
  const n = (x: number, d: number) =>
    formatNumber(locale, x, { minimumFractionDigits: d, maximumFractionDigits: d });
  switch (formato) {
    case 'porciento':
      // Un radio del 0,2 % y uno del 0,3 % se notan distintos; un 40 y un 40,1 no.
      return `${n(v * 100, Math.abs(v) < 0.0995 && v !== 0 ? 1 : 0)} %`;
    case 'grados':
      return `${n(v, Number.isInteger(v) ? 0 : 1)}°`;
    case 'entero':
      return n(v, 0);
    default:
      return n(v, 2);
  }
}

/** Un deslizador con su rótulo y su valor; doble clic lo devuelve a donde empezó. */
export function Deslizador({
  id,
  rotulo,
  valor,
  limites: [min, max],
  paso = (max - min) / 200,
  escrito,
  neutro = min < 0 ? 0 : min,
  alCambiar,
  alSoltar,
}: {
  id: string;
  rotulo: string;
  valor: number;
  limites: readonly [number, number];
  paso?: number;
  escrito: string;
  /** De dónde sale el tramo lleno, y a dónde devuelve el doble clic. */
  neutro?: number;
  alCambiar: (v: number) => void;
  alSoltar?: () => void;
}): JSX.Element {
  // Bipolar: el tramo lleno va del 0 al valor. Con el relleno desde la izquierda de un
  // `range` nativo, a 0 la barra salía medio llena y no decía hacia qué lado iba.
  const en = (v: number) => ((v - min) / (max - min)) * 100;
  const cero = en(neutro);
  const aqui = Math.min(100, Math.max(0, en(valor)));
  return (
    // El rótulo va con `htmlFor` y no envolviendo al deslizador: con el texto dos niveles
    // por debajo, el linter (y algún lector de pantalla) no lo asociaba al control.
    <div class="flex flex-col gap-1 text-sm">
      <span class="flex justify-between gap-2">
        <label htmlFor={id} class="min-w-0">
          {rotulo}
        </label>
        <output class="text-text-muted shrink-0 tabular-nums">
          {min < 0 && valor > 0 ? '+' : ''}
          {escrito}
        </output>
      </span>
      <input
        id={id}
        type="range"
        min={min}
        max={max}
        step={paso}
        value={valor}
        aria-valuetext={escrito}
        onInput={(e) => alCambiar(Number((e.target as HTMLInputElement).value))}
        onDblClick={() => alCambiar(neutro)}
        onPointerUp={alSoltar}
        onBlur={alSoltar}
        class="deslizador-ajuste w-full"
        style={{
          '--desde': `${Math.min(cero, aqui)}%`,
          '--hasta': `${Math.max(cero, aqui)}%`,
        }}
      />
    </div>
  );
}

/** Un número escrito: positivo, o desde `min`. Mientras se escribe no se corrige: vale en cuanto se admite. */
export function CampoDeNumero({
  rotulo,
  valor,
  min = Number.MIN_VALUE,
  max = Infinity,
  oculto = false,
  apagado = false,
  alCambiar,
}: {
  rotulo: string;
  valor: number;
  min?: number;
  max?: number;
  /** El rótulo, solo para quien no ve: lo de alrededor ya lo dice. */
  oculto?: boolean;
  apagado?: boolean;
  alCambiar: (v: number) => void;
}): JSX.Element {
  const id = useId();
  const [escrito, setEscrito] = useState<string | null>(null);
  return (
    <div class="flex min-w-0 flex-col gap-1 text-sm">
      <label htmlFor={id} class={oculto ? 'sr-only' : 'truncate'}>
        {rotulo}
      </label>
      <Input
        id={id}
        type="number"
        size="sm"
        step="any"
        inputMode="decimal"
        disabled={apagado}
        class="tabular-nums"
        value={escrito ?? valor}
        onFocus={(e) => e.currentTarget.select()}
        onInput={(e) => {
          setEscrito(e.currentTarget.value);
          const v = e.currentTarget.valueAsNumber;
          if (Number.isFinite(v) && v >= min && v <= max) alCambiar(v);
        }}
        onBlur={() => setEscrito(null)}
      />
    </div>
  );
}

/** Una opción de un grupo (proporción, filtro, pincel): pulsada o no. */
export function Opcion({
  puesta,
  alPulsar,
  children,
}: {
  puesta: boolean;
  alPulsar: () => void;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <button
      type="button"
      aria-pressed={puesta}
      onClick={alPulsar}
      class={cx(
        'sytue-focus-ring max-w-full truncate rounded-sm border px-2 py-0.5 text-xs transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-3',
        puesta
          ? 'border-primary bg-selected text-primary-text'
          : 'border-border text-text-muted hover:bg-bg-subtle',
      )}
    >
      {children}
    </button>
  );
}

/** Una de varias, con su rótulo al lado. */
export function Lista({
  rotulo,
  valor,
  ancha = false,
  opciones,
  alCambiar,
}: {
  rotulo: string;
  valor: string;
  /** Lo que se elige tiene nombres largos. */
  ancha?: boolean;
  opciones: readonly { valor: string; rotulo: string }[];
  alCambiar: (valor: string) => void;
}): JSX.Element {
  const id = useId();
  return (
    <div class="flex items-center justify-between gap-2 text-sm">
      <label htmlFor={id} class="min-w-0">
        {rotulo}
      </label>
      <Select
        id={id}
        size="sm"
        class={cx('shrink-0', ancha ? 'w-50' : 'w-36')}
        value={valor}
        onChange={(e) => alCambiar(e.currentTarget.value)}
      >
        {opciones.map((o) => (
          <option key={o.valor} value={o.valor}>
            {o.rotulo}
          </option>
        ))}
      </Select>
    </div>
  );
}

export type Color = readonly [number, number, number];

export const aHex = (c: Color): string =>
  `#${c
    .map((v) =>
      Math.round(v * 255)
        .toString(16)
        .padStart(2, '0'),
    )
    .join('')}`;
export const deHex = (hex: string): Color => {
  const n = Number.parseInt(hex.slice(1), 16);
  const canal = (d: number) => Math.round((((n >> d) & 255) / 255) * 1e4) / 1e4;
  return [canal(16), canal(8), canal(0)];
};

/** Un color cualquiera: el de la foto no sale de una paleta. */
export function CampoDeColor({
  rotulo,
  valor,
  alCambiar,
}: {
  rotulo: string;
  valor: Color;
  alCambiar: (c: Color) => void;
}): JSX.Element {
  const id = useId();
  return (
    <div class="flex items-center justify-between gap-2 text-sm">
      <label htmlFor={id} class="min-w-0">
        {rotulo}
      </label>
      <input
        id={id}
        type="color"
        value={aHex(valor)}
        onInput={(e) => alCambiar(deHex(e.currentTarget.value))}
        class="sytue-focus-ring border-border h-7 w-14 shrink-0 cursor-pointer rounded-sm border bg-transparent p-0.5 pointer-coarse:min-h-[max(44px,2.75rem)]"
      />
    </div>
  );
}

/** Una de una lista de cosas iguales, con sus mandos plegados debajo. */
export function Fila({
  nombre,
  abierta,
  alAbrir,
  antes,
  tenue = false,
  quitar,
  alQuitar,
  children,
}: {
  nombre: string;
  abierta: boolean;
  alAbrir: () => void;
  antes?: ComponentChildren;
  tenue?: boolean;
  /** El rótulo de quitarla; sin él, no se puede. */
  quitar?: string | undefined;
  alQuitar: () => void;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <div class="border-border-subtle rounded-sm border">
      <div class="flex items-center gap-1 px-1">
        {antes}
        <button
          type="button"
          aria-expanded={abierta}
          class={cx(
            'sytue-focus-ring flex min-w-0 flex-1 items-center gap-1 rounded-sm py-1.5 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]',
            !antes && 'pl-1',
            tenue && 'opacity-60',
          )}
          onClick={alAbrir}
        >
          <span class="min-w-0 flex-1 truncate">{nombre}</span>
          <Icon name={abierta ? 'chevronUp' : 'chevronDown'} size={16} />
        </button>
        {quitar ? (
          <IconButton size="sm" label={quitar} onClick={alQuitar}>
            <Icon name="trash" size={16} />
          </IconButton>
        ) : null}
      </div>
      {abierta ? <div class="flex flex-col gap-3 p-2 pt-1">{children}</div> : null}
    </div>
  );
}

/** Un grupo de mandos que se pliega. */
export function Grupo({
  rotulo,
  dicho,
  abierto = false,
  children,
}: {
  rotulo: string;
  /** Lo que hay puesto dentro, para saberlo sin abrirlo. */
  dicho?: string | undefined;
  abierto?: boolean;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <details open={abierto} class="border-border-subtle group border-t pt-1">
      <summary class="sytue-focus-ring text-text flex cursor-pointer list-none items-center justify-between rounded-sm py-1.5 text-sm font-semibold pointer-coarse:min-h-[max(44px,2.75rem)] [&::-webkit-details-marker]:hidden">
        {rotulo}
        {dicho ? (
          <span class="text-text-muted ml-auto min-w-0 truncate px-2 font-normal">{dicho}</span>
        ) : null}
        <Icon
          name="chevronDown"
          size={16}
          class="text-text-muted transition-transform duration-150 group-open:rotate-180"
        />
      </summary>
      <div class="flex flex-col gap-3 pt-1 pb-3">{children}</div>
    </details>
  );
}
