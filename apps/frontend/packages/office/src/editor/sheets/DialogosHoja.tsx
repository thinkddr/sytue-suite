/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cuadros de la hoja: pegado especial, ordenar por varias columnas, rellenar una serie,
 * estadísticas de una columna, ir a especial y mostrar hojas ocultas. Los abre SheetCanvas
 * cuando el comando llega sin valor —desde la cinta, el menú contextual o el teléfono, que
 * así dan el mismo cuadro— y devuelven el comando con él. Aquí solo hay formularios.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import { Button, Checkbox, FieldGroup, IconButton, Input, Modal, Radio, Select } from '@sytue/ui';
import type { DocsKey } from '../../i18n';
import { useT } from '../context';
import { EditorIcon } from '../icons';
import type { NumFmt } from '../types';
import { CLASES_ESPECIAL, type ClaseEspecial } from './especial';
import type { EstadisticasColumna } from './estadisticas';
import { formatCellValue, verCelda, parseEsDate, parseEsNumberStrict } from './format';
import type { SheetCommand } from './mando';
import { MAX_CLAVES, type ClaveOrden } from './ordenar';
import { OPERACIONES, QUE_PEGAR, type Operacion, type QuePegar } from './pegado';
import { TIPOS_SERIE, esSerieDeFechas, type OrdenSerie, type TipoSerie } from './serie';

export type DialogoHoja =
  | { cmd: 'pastespecial' }
  | {
      cmd: 'sortmulti';
      /** Primera columna del rango y lo que pone en la primera fila de cada una. */
      c1: number;
      columnas: { letra: string; titulo: string }[];
      /** La columna por la que se empieza y si la primera fila parece de encabezados. */
      col: number;
      cabecera: boolean;
    }
  | { cmd: 'series'; sugerida: OrdenSerie; suelta: boolean }
  | {
      cmd: 'colstats';
      letra: string;
      titulo: string;
      datos: EstadisticasColumna;
      fmt?: NumFmt | undefined;
    }
  | { cmd: 'gotospecial' }
  | { cmd: 'showsheet'; hojas: readonly { index: number; name: string }[] };

interface Salidas {
  onClose: () => void;
  onHacer: (cmd: SheetCommand, value: string) => void;
}

export const ROTULO_ESPECIAL: Record<ClaseEspecial, DocsKey> = {
  blank: 'sheet.special.blank',
  formula: 'sheet.special.formula',
  error: 'sheet.special.error',
  constant: 'sheet.special.constant',
};

/** El armazón: título, formulario y sus dos salidas. */
function Cuadro(p: {
  titulo: string;
  aceptar?: string;
  apagado?: boolean;
  onClose: () => void;
  /** Sin él es solo de mirar: el pie lleva Cerrar. */
  onAceptar?: () => void;
  children: ComponentChildren;
}): JSX.Element {
  const t = useT();
  const id = useId();
  return (
    <Modal
      open
      onClose={p.onClose}
      title={p.titulo}
      size="sm"
      footer={
        p.onAceptar ? (
          <>
            <Button variant="ghost" onClick={p.onClose}>
              {t('action.cancel')}
            </Button>
            <Button type="submit" form={id} disabled={p.apagado === true}>
              {p.aceptar ?? t('action.ok')}
            </Button>
          </>
        ) : (
          <Button onClick={p.onClose}>{t('action.close')}</Button>
        )
      }
    >
      <form
        id={id}
        class="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (!p.apagado) p.onAceptar?.();
        }}
      >
        {p.children}
      </form>
    </Modal>
  );
}

/** Un grupo de opciones con su leyenda. */
function Opciones<T extends string>(p: {
  leyenda: string;
  valor: T;
  opciones: readonly { valor: T; rotulo: string }[];
  alElegir: (v: T) => void;
}): JSX.Element {
  const nombre = useId();
  return (
    <fieldset class="m-0 flex flex-col gap-1.5 border-0 p-0">
      <legend class="text-text mb-1.5 p-0 text-sm font-semibold">{p.leyenda}</legend>
      {p.opciones.map((o) => (
        <Radio
          key={o.valor}
          name={nombre}
          label={o.rotulo}
          checked={p.valor === o.valor}
          onChange={() => p.alElegir(o.valor)}
        />
      ))}
    </fieldset>
  );
}

function PegadoEspecial({ onClose, onHacer }: Salidas): JSX.Element {
  const t = useT();
  const id = useId();
  const [que, setQue] = useState<QuePegar>('all');
  const [op, setOp] = useState<Operacion | ''>('');
  const [transponer, setTransponer] = useState(false);
  return (
    <Cuadro
      titulo={t('sheet.pasteSpecial')}
      aceptar={t('cmd.paste')}
      onClose={onClose}
      onAceptar={() =>
        onHacer(
          'pastespecial',
          JSON.stringify({
            what: que,
            ...(op !== '' && que !== 'formats' ? { op } : {}),
            ...(transponer ? { transpose: true } : {}),
          }),
        )
      }
    >
      <Opciones
        leyenda={t('sheet.paste.what')}
        valor={que}
        opciones={QUE_PEGAR.map((v) => ({ valor: v, rotulo: t(`sheet.paste.${v}`) }))}
        alElegir={setQue}
      />
      <FieldGroup label={t('sheet.paste.op')} htmlFor={id}>
        <Select
          id={id}
          value={que === 'formats' ? '' : op}
          // El formato no se suma con nada.
          disabled={que === 'formats'}
          onChange={(e) => setOp(e.currentTarget.value as Operacion | '')}
        >
          <option value="">{t('sheet.paste.op.none')}</option>
          {OPERACIONES.map((o) => (
            <option key={o} value={o}>
              {t(`sheet.paste.op.${o}`)}
            </option>
          ))}
        </Select>
      </FieldGroup>
      <Checkbox
        label={t('sheet.paste.transpose')}
        checked={transponer}
        onChange={(e) => setTransponer(e.currentTarget.checked)}
      />
    </Cuadro>
  );
}

function OrdenarVarias({
  d,
  onClose,
  onHacer,
}: Salidas & { d: Extract<DialogoHoja, { cmd: 'sortmulti' }> }): JSX.Element {
  const t = useT();
  const [cabecera, setCabecera] = useState(d.cabecera);
  const [claves, setClaves] = useState<ClaveOrden[]>([{ col: d.col }]);
  const rotulo = (i: number): string => {
    const x = d.columnas[i]!;
    const letra = t('common.columnN', { n: x.letra });
    return cabecera && x.titulo !== '' ? `${x.titulo} (${letra})` : letra;
  };
  const libres = d.columnas.map((_, i) => d.c1 + i).filter((c) => !claves.some((k) => k.col === c));
  const cambiar = (i: number, k: ClaveOrden): void =>
    setClaves(claves.map((x, j) => (j === i ? k : x)));
  return (
    <Cuadro
      titulo={t('sheet.sortMulti')}
      aceptar={t('action.apply')}
      onClose={onClose}
      onAceptar={() => onHacer('sortmulti', JSON.stringify({ header: cabecera, keys: claves }))}
    >
      <Checkbox
        label={t('sheet.sort.header')}
        checked={cabecera}
        onChange={(e) => setCabecera(e.currentTarget.checked)}
      />
      <ol class="m-0 flex list-none flex-col gap-3 p-0">
        {claves.map((k, i) => {
          const nombre = t(i === 0 ? 'sheet.sort.by' : 'sheet.sort.then');
          return (
            <li key={k.col} class="flex flex-col gap-1.5">
              <span class="text-text text-sm font-semibold">{nombre}</span>
              <div class="flex items-center gap-2">
                <Select
                  class="min-w-0 flex-1"
                  aria-label={`${nombre}: ${t('common.column')}`}
                  value={String(k.col)}
                  onChange={(e) => cambiar(i, { ...k, col: Number(e.currentTarget.value) })}
                >
                  {d.columnas.map((_, j) => {
                    const col = d.c1 + j;
                    // Una columna no se repite: por ella ya está ordenado.
                    if (col !== k.col && !libres.includes(col)) return null;
                    return (
                      <option key={col} value={String(col)}>
                        {rotulo(j)}
                      </option>
                    );
                  })}
                </Select>
                <Select
                  class="w-32 shrink-0"
                  aria-label={`${nombre}: ${t('pivot.order')}`}
                  value={k.desc ? 'desc' : 'asc'}
                  onChange={(e) =>
                    cambiar(
                      i,
                      e.currentTarget.value === 'desc'
                        ? { col: k.col, desc: true }
                        : { col: k.col },
                    )
                  }
                >
                  <option value="asc">{t('query.sort.asc')}</option>
                  <option value="desc">{t('query.sort.desc')}</option>
                </Select>
                {claves.length > 1 && (
                  <IconButton
                    size="md"
                    label={t('sheet.sort.removeLevel', { n: i + 1 })}
                    onClick={() => setClaves(claves.filter((_, j) => j !== i))}
                  >
                    <EditorIcon name="close" size="md" />
                  </IconButton>
                )}
              </div>
            </li>
          );
        })}
      </ol>
      {libres.length > 0 && claves.length < MAX_CLAVES && (
        <Button
          variant="secondary"
          class="self-start"
          leadingIcon={<EditorIcon name="plus" size="md" />}
          onClick={() => setClaves([...claves, { col: libres[0]! }])}
        >
          {t('query.addLevel')}
        </Button>
      )}
    </Cuadro>
  );
}

function RellenarSerie({
  d,
  onClose,
  onHacer,
}: Salidas & { d: Extract<DialogoHoja, { cmd: 'series' }> }): JSX.Element {
  const t = useT();
  const id = useId();
  const [tipo, setTipo] = useState<TipoSerie>(d.sugerida.type);
  const [paso, setPaso] = useState(formatCellValue(d.sugerida.step));
  const [hasta, setHasta] = useState('');
  const nPaso = parseEsNumberStrict(paso);
  const fechas = esSerieDeFechas(tipo);
  const nHasta = fechas ? parseEsDate(hasta) : parseEsNumberStrict(hasta);
  // De texto no hay valor final: se para donde acaba la selección.
  const conHasta = tipo !== 'text';
  const errorPaso = nPaso === null ? t('sheet.series.badNumber') : undefined;
  const errorHasta =
    !conHasta || nHasta !== null
      ? undefined
      : hasta.trim() !== ''
        ? t(fechas ? 'sheet.series.badDate' : 'sheet.series.badNumber')
        : undefined;
  const falta = d.suelta && (!conHasta || hasta.trim() === '');
  return (
    <Cuadro
      titulo={t('sheet.series')}
      aceptar={t('action.apply')}
      apagado={errorPaso !== undefined || errorHasta !== undefined || falta}
      onClose={onClose}
      onAceptar={() =>
        onHacer(
          'series',
          JSON.stringify({
            type: tipo,
            step: nPaso,
            ...(conHasta && nHasta !== null ? { stop: nHasta } : {}),
          }),
        )
      }
    >
      <FieldGroup label={t('chart.field.type')} htmlFor={`${id}-tipo`}>
        <Select
          id={`${id}-tipo`}
          value={tipo}
          onChange={(e) => setTipo(e.currentTarget.value as TipoSerie)}
        >
          {TIPOS_SERIE.map((x) => (
            <option key={x} value={x}>
              {t(`sheet.series.${x}`)}
            </option>
          ))}
        </Select>
      </FieldGroup>
      <FieldGroup
        label={t('sheet.series.step')}
        htmlFor={`${id}-paso`}
        {...(errorPaso ? { error: errorPaso } : {})}
      >
        <Input
          id={`${id}-paso`}
          inputMode="decimal"
          value={paso}
          invalid={errorPaso !== undefined}
          onInput={(e) => setPaso(e.currentTarget.value)}
        />
      </FieldGroup>
      {conHasta && (
        <FieldGroup
          label={t('sheet.series.stop')}
          htmlFor={`${id}-hasta`}
          help={t(d.suelta ? 'sheet.series.stopNeeded' : 'sheet.series.stopHelp')}
          {...(errorHasta ? { error: errorHasta } : {})}
        >
          <Input
            id={`${id}-hasta`}
            value={hasta}
            invalid={errorHasta !== undefined}
            onInput={(e) => setHasta(e.currentTarget.value)}
          />
        </FieldGroup>
      )}
      {d.suelta && !conHasta && (
        <p class="text-text-muted m-0 text-sm">{t('sheet.series.selectMore')}</p>
      )}
    </Cuadro>
  );
}

function EstadisticasDeColumna({
  d,
  onClose,
}: Pick<Salidas, 'onClose'> & { d: Extract<DialogoHoja, { cmd: 'colstats' }> }): JSX.Element {
  const t = useT();
  const e = d.datos;
  // Sin formato de número, la media de unos enteros salía con catorce cifras.
  const corto = (v: number): number =>
    Math.abs(v) >= 1 ? Math.round(v * 100) / 100 : Number(v.toPrecision(3));
  const n = (v: number): string => verCelda(d.fmt ? v : corto(v), d.fmt);
  const filas: [string, string][] = [
    [t('group.cells'), String(e.total)],
    [t('sheet.special.blank'), String(e.vacias)],
    [t('sheet.cond.unique'), String(e.unicos)],
    [t('sheet.colStats.numbers'), String(e.numeros)],
    [t('sheet.colStats.texts'), String(e.textos)],
    [t('sheet.special.error'), String(e.errores)],
  ];
  if (e.suma !== undefined) filas.push([t('query.agg.sum'), n(e.suma)]);
  if (e.media !== undefined) filas.push([t('query.agg.avg'), n(e.media)]);
  if (e.mediana !== undefined) filas.push([t('sheet.colStats.median'), n(e.mediana)]);
  if (e.min !== undefined) filas.push([t('query.agg.min'), n(e.min)]);
  if (e.max !== undefined) filas.push([t('query.agg.max'), n(e.max)]);
  const mayor = Math.max(1, ...e.reparto.map((x) => x.n));
  const letra = t('common.columnN', { n: d.letra });
  return (
    <Cuadro titulo={t('sheet.colStats')} onClose={onClose}>
      <p class="text-text m-0 text-sm font-semibold">
        {d.titulo ? `${d.titulo} (${letra})` : letra}
      </p>
      <dl class="m-0 grid grid-cols-2 gap-x-4 gap-y-1 text-sm">
        {filas.map(([rotulo, valor]) => (
          <div key={rotulo} class="border-border flex justify-between gap-2 border-b py-1">
            <dt class="text-text-muted">{rotulo}</dt>
            <dd class="text-text m-0 text-right font-medium break-all tabular-nums">{valor}</dd>
          </div>
        ))}
      </dl>
      {e.reparto.length > 0 && (
        <section class="flex flex-col gap-2">
          <h3 class="text-text m-0 text-sm font-semibold">
            {t(e.porTramos ? 'sheet.colStats.distribution' : 'sheet.colStats.frequent')}
          </h3>
          <ul class="m-0 flex list-none flex-col gap-2 p-0 text-sm">
            {e.reparto.map((x, i) => (
              <li key={i} class="flex flex-col gap-1">
                <span class="flex justify-between gap-2">
                  <span class="text-text min-w-0 truncate" title={x.texto}>
                    {x.texto ??
                      t('sheet.colStats.span', { from: n(x.desde ?? 0), to: n(x.hasta ?? 0) })}
                  </span>
                  <span class="text-text shrink-0 font-medium tabular-nums">{x.n}</span>
                </span>
                {/* La cifra ya está escrita: la barra solo la dibuja. */}
                <span
                  aria-hidden="true"
                  class="bg-bg-subtle block h-1.5 overflow-hidden rounded-full"
                >
                  <span
                    class="bg-primary block h-full rounded-full"
                    style={{ width: `${(x.n / mayor) * 100}%` }}
                  />
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </Cuadro>
  );
}

function IrAEspecial({ onClose, onHacer }: Salidas): JSX.Element {
  const t = useT();
  const [clase, setClase] = useState<ClaseEspecial>('blank');
  return (
    <Cuadro
      titulo={t('sheet.goToSpecial')}
      onClose={onClose}
      onAceptar={() => onHacer('gotospecial', clase)}
    >
      <Opciones
        leyenda={t('sheet.special.which')}
        valor={clase}
        opciones={CLASES_ESPECIAL.map((v) => ({ valor: v, rotulo: t(ROTULO_ESPECIAL[v]) }))}
        alElegir={setClase}
      />
    </Cuadro>
  );
}

function MostrarHojas({
  d,
  onClose,
  onHacer,
}: Salidas & { d: Extract<DialogoHoja, { cmd: 'showsheet' }> }): JSX.Element {
  const t = useT();
  const [i, setI] = useState(String(d.hojas[0]?.index ?? 0));
  return (
    <Cuadro
      titulo={t('sheet.show')}
      aceptar={t('group.show')}
      onClose={onClose}
      onAceptar={() => onHacer('showsheet', i)}
    >
      <Opciones
        leyenda={t('sheet.show.which')}
        valor={i}
        opciones={d.hojas.map((h) => ({ valor: String(h.index), rotulo: h.name }))}
        alElegir={setI}
      />
    </Cuadro>
  );
}

export function DialogosHoja({
  d,
  ...salidas
}: Salidas & { d: DialogoHoja | null }): JSX.Element | null {
  switch (d?.cmd) {
    case 'pastespecial':
      return <PegadoEspecial {...salidas} />;
    case 'sortmulti':
      return <OrdenarVarias d={d} {...salidas} />;
    case 'series':
      return <RellenarSerie d={d} {...salidas} />;
    case 'colstats':
      return <EstadisticasDeColumna d={d} onClose={salidas.onClose} />;
    case 'gotospecial':
      return <IrAEspecial {...salidas} />;
    case 'showsheet':
      return <MostrarHojas d={d} {...salidas} />;
    case undefined:
      return null;
  }
}

/** El pie de «Ir a especial»: por cuál se va, y pasar a la siguiente o a la anterior. */
export function BarraEspecial(p: {
  clase: ClaseEspecial;
  i: number;
  n: number;
  onIr: (dir: 1 | -1) => void;
  onCerrar: () => void;
}): JSX.Element {
  const t = useT();
  return (
    <div class="border-border bg-surface flex h-9 shrink-0 items-center gap-1 border-t px-2 text-sm pointer-coarse:h-auto pointer-coarse:min-h-[max(44px,2.75rem)]">
      <output class="text-text min-w-0 flex-1 truncate">
        {t(ROTULO_ESPECIAL[p.clase])}: {t('find.position', { index: p.i + 1, total: p.n })}
      </output>
      <IconButton size="md" label={t('find.previous')} onClick={() => p.onIr(-1)}>
        <EditorIcon name="chevronUp" size="md" />
      </IconButton>
      <IconButton size="md" label={t('find.next')} onClick={() => p.onIr(1)}>
        <EditorIcon name="chevronDown" size="md" />
      </IconButton>
      <IconButton size="md" label={t('action.close')} onClick={p.onCerrar}>
        <EditorIcon name="close" size="md" />
      </IconButton>
    </div>
  );
}
