/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cuadros de la hoja: pegado especial, ordenar por varias columnas, rellenar una serie,
 * consolidar, evaluar una fórmula, estadísticas de una columna, ir a especial, mostrar hojas
 * ocultas, configurar la impresión y escribir su encabezado. Los abre SheetCanvas cuando el comando llega sin valor —desde la cinta, el menú contextual o el teléfono, que
 * así dan el mismo cuadro— y devuelven el comando con él. Aquí solo hay formularios.
 */
import type { JSX } from 'preact';
import { useId, useState } from 'preact/hooks';
import type { CellRef, PasoDeFormula } from '@sytue/formula/motor';
import {
  Button,
  Checkbox,
  FieldGroup,
  IconButton,
  Input,
  Radio,
  Select,
  Textarea,
} from '@sytue/ui';
import type { DocsKey } from '../../i18n';
import { useT } from '../context';
import { EditorIcon } from '../icons';
import type { NumFmt, SheetHeaderFooter, SheetPaper, SheetPrint } from '../types';
import {
  FUNCIONES_CONSOLIDAR,
  MAX_RANGOS_CONSOLIDAR,
  rangoDeHoja,
  type FuncionConsolidar,
  type OrdenConsolidar,
} from './consolidar';
import { AnalisisRapido, type DialogoAnalisis } from './CuadroAnalisis';
import { Cuadro } from './CuadroHoja';
import { EncabezadoYPie } from './EncabezadoHoja';
import { CLASES_ESPECIAL, type ClaseEspecial } from './especial';
import type { EstadisticasColumna } from './estadisticas';
import { formatCellValue, parseEsDate, parseEsNumberStrict, sheetPrefix, verCelda } from './format';
import {
  areaDeImpresion,
  columnasDeTitulo,
  ESCALA_IMPRESION,
  filasDeTitulo,
  MARGENES_HOJA,
  margenesValidos,
  MAX_PAGINAS_AJUSTE,
  PAPELES_HOJA,
  type Margenes,
} from './impresion';
import type { SheetCommand } from './mando';
import { reglaVista } from './numfmt-mask';
import { Prevision, type DialogoPrevision } from './PrevisionHoja';
import {
  listaSugerida,
  MAX_CLAVES,
  type ClaveOrden,
  type ColorOrden,
  type LoQueHay,
} from './ordenar';
import {
  FiltroAvanzado,
  NombresDeSeleccion,
  type DialogoFiltroAvanzado,
  type DialogoNombres,
} from './CuadrosDatos';
import { MuestrasDeColor } from './MuestrasDeColor';
import { OPERACIONES, QUE_PEGAR, type Operacion, type QuePegar } from './pegado';
import { TIPOS_SERIE, esSerieDeFechas, type OrdenSerie, type TipoSerie } from './serie';

/** La fórmula de una celda, para verla paso a paso. */
export interface MarcoEvaluacion {
  hoja: string;
  ref: string;
  pasos: PasoDeFormula[];
}

/** Las columnas del rango (o sus filas) por las que se puede ordenar. */
export interface EjeOrden {
  /** La primera, y lo que pone en la primera celda de cada una. */
  desde: number;
  lista: { letra: string; titulo: string }[];
  /** Por la que se empieza y si la primera fila (o columna) parece de encabezados. */
  elegida: number;
  cabecera: boolean;
}

export type DialogoHoja =
  | { cmd: 'pastespecial' }
  | {
      cmd: 'sortmulti';
      columnas: EjeOrden;
      /** Para ordenar de izquierda a derecha; sin ninguna, no se ofrece. */
      filas: EjeOrden;
      /** Lo que hay en una columna (o en una fila), sin su encabezado si lo lleva. */
      hay: (across: boolean, col: number, cabecera: boolean) => LoQueHay;
      /** Los días y los meses del idioma, que ya tienen su orden. */
      listas: readonly (readonly string[])[];
    }
  | { cmd: 'series'; sugerida: OrdenSerie; suelta: boolean }
  | {
      cmd: 'colstats';
      letra: string;
      titulo: string;
      datos: EstadisticasColumna;
      fmt?: NumFmt | undefined;
    }
  | {
      cmd: 'consolidate';
      activa: string;
      hojas: string[];
      /** Los que se proponen: lo que hay en las demás hojas. */
      rangos: string[];
      /** Dónde se escribe la tabla. */
      en: string;
    }
  | {
      cmd: 'evalformula';
      marco: MarcoEvaluacion;
      /** La fórmula de la celda que lee un paso; null si no tiene. */
      entrar: (celda: CellRef, desde: string) => MarcoEvaluacion | null;
    }
  | DialogoAnalisis
  | DialogoPrevision
  | DialogoFiltroAvanzado
  | DialogoNombres
  | { cmd: 'gotospecial' }
  | { cmd: 'pagesetup'; antes: SheetPrint; seleccion: string }
  | { cmd: 'headerfooter'; antes: SheetHeaderFooter | undefined }
  | { cmd: 'showsheet'; hojas: readonly { index: number; name: string }[] };

export interface Salidas {
  onClose: () => void;
  onHacer: (cmd: SheetCommand, value: string) => void;
}

export const ROTULO_ESPECIAL: Record<ClaseEspecial, DocsKey> = {
  blank: 'sheet.special.blank',
  formula: 'sheet.special.formula',
  error: 'sheet.special.error',
  constant: 'sheet.special.constant',
  note: 'sheet.special.note',
  cond: 'sheet.special.cond',
  validation: 'sheet.special.validation',
  invalid: 'sheet.special.invalid',
  rowdiff: 'sheet.special.rowdiff',
  coldiff: 'sheet.special.coldiff',
  inconsistent: 'sheet.special.inconsistent',
  last: 'sheet.special.last',
};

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

/** Por qué ordena un nivel. */
type SegunOrden = 'values' | 'list' | ColorOrden;

const segunDe = (k: ClaveOrden): SegunOrden => k.by ?? (k.list ? 'list' : 'values');

/** Un nivel de «Ordenar por varias columnas»: la columna, según qué y en qué orden. */
function NivelOrden({
  k,
  nombre,
  columnas,
  hay,
  listas,
  cambiar,
  quitar,
}: {
  k: ClaveOrden;
  nombre: string;
  columnas: { col: number; rotulo: string }[];
  hay: LoQueHay;
  listas: readonly (readonly string[])[];
  cambiar: (k: ClaveOrden) => void;
  quitar: { rotulo: string; hacer: () => void } | null;
}): JSX.Element {
  const t = useT();
  const segun = segunDe(k);
  const lista = k.list ?? [];
  const conocida = listas.findIndex((l) => l.join('\n') === lista.join('\n'));
  const desc = k.desc ? { desc: true } : {};
  const ponSegun = (s: SegunOrden): void => {
    if (s === 'values') cambiar({ col: k.col, ...desc });
    else if (s === 'list')
      cambiar({ col: k.col, ...desc, list: listaSugerida(hay.valores, listas) });
    else cambiar({ col: k.col, ...desc, by: s, ...muestra(s, hay[s][0]!) });
  };
  const muestra = (s: ColorOrden, x: string): Partial<ClaveOrden> =>
    s === 'icon' ? { icon: x } : { color: x };
  const alPrincipio = k.by !== undefined;
  return (
    <li class="flex flex-col gap-1.5">
      <span class="text-text text-sm font-semibold">{nombre}</span>
      <div class="flex items-center gap-2">
        <Select
          class="min-w-0 flex-1"
          aria-label={`${nombre}: ${t('common.column')}`}
          value={String(k.col)}
          // Otra columna tiene otros valores y otros colores: se empieza por sus valores.
          onChange={(e) => cambiar({ col: Number(e.currentTarget.value), ...desc })}
        >
          {columnas.map((c) => (
            <option key={c.col} value={String(c.col)}>
              {c.rotulo}
            </option>
          ))}
        </Select>
        {quitar && (
          <IconButton size="md" label={quitar.rotulo} onClick={quitar.hacer}>
            <EditorIcon name="close" size="md" />
          </IconButton>
        )}
      </div>
      <div class="flex items-center gap-2">
        <Select
          class="min-w-0 flex-1"
          aria-label={`${nombre}: ${t('sheet.sort.on')}`}
          value={segun}
          onChange={(e) => ponSegun(e.currentTarget.value as SegunOrden)}
        >
          <option value="values">{t('common.values')}</option>
          {hay.fill.length > 0 && <option value="fill">{t('filtro.op.fill')}</option>}
          {hay.color.length > 0 && <option value="color">{t('filtro.op.fontColor')}</option>}
          {hay.icon.length > 0 && <option value="icon">{t('filtro.op.icon')}</option>}
          <option value="list">{t('sheet.sort.list')}</option>
        </Select>
        <Select
          class="w-32 shrink-0"
          aria-label={`${nombre}: ${t('pivot.order')}`}
          value={k.desc ? 'desc' : 'asc'}
          onChange={(e) => {
            const { desc: _d, ...resto } = k;
            cambiar(e.currentTarget.value === 'desc' ? { ...resto, desc: true } : resto);
          }}
        >
          <option value="asc">{t(alPrincipio ? 'sheet.sort.first' : 'query.sort.asc')}</option>
          <option value="desc">{t(alPrincipio ? 'sheet.sort.last' : 'query.sort.desc')}</option>
        </Select>
      </div>
      {k.by && (
        <MuestrasDeColor
          colores={hay[k.by]}
          actual={k.color ?? k.icon}
          rotulo={`${nombre}: ${t(k.by === 'icon' ? 'filtro.icon' : 'filtro.color')}`}
          alElegir={(x) => cambiar({ ...k, ...muestra(k.by!, x) })}
        />
      )}
      {segun === 'list' && (
        <>
          <Select
            aria-label={`${nombre}: ${t('sheet.sort.list')}`}
            value={String(conocida)}
            onChange={(e) =>
              cambiar({ ...k, list: [...(listas[Number(e.currentTarget.value)] ?? hay.valores)] })
            }
          >
            {listas.map((l, i) => (
              <option key={i} value={String(i)}>
                {`${l.slice(0, 3).join(', ')}…`}
              </option>
            ))}
            <option value="-1">{t('sheet.sort.list.other')}</option>
          </Select>
          {conocida < 0 && (
            <Textarea
              rows={4}
              aria-label={`${nombre}: ${t('sheet.sort.list.items')}`}
              placeholder={t('sheet.sort.list.items')}
              value={lista.join('\n')}
              onInput={(e) => cambiar({ ...k, list: e.currentTarget.value.split('\n') })}
            />
          )}
        </>
      )}
    </li>
  );
}

function OrdenarVarias({
  d,
  onClose,
  onHacer,
}: Salidas & { d: Extract<DialogoHoja, { cmd: 'sortmulti' }> }): JSX.Element {
  const t = useT();
  const [across, setAcross] = useState(false);
  const eje = across ? d.filas : d.columnas;
  const [cabecera, setCabecera] = useState(d.columnas.cabecera);
  const [claves, setClaves] = useState<ClaveOrden[]>([{ col: d.columnas.elegida }]);
  const rotulo = (i: number): string => {
    const x = eje.lista[i]!;
    const letra = across
      ? t('sheet.sort.row', { n: x.letra })
      : t('common.columnN', { n: x.letra });
    return cabecera && x.titulo !== '' ? `${x.titulo} (${letra})` : letra;
  };
  const todas = eje.lista.map((_, i) => ({ col: eje.desde + i, rotulo: rotulo(i) }));
  // Por los valores de una columna solo se ordena una vez; por colores, una por cada uno.
  const porValor = (k: ClaveOrden): boolean => k.by === undefined;
  const libres = todas.filter((c) => !claves.some((k) => porValor(k) && k.col === c.col));
  const girar = (si: boolean): void => {
    const otro = si ? d.filas : d.columnas;
    setAcross(si);
    setCabecera(otro.cabecera);
    setClaves([{ col: otro.elegida }]);
  };
  return (
    <Cuadro
      titulo={t('sheet.sortMulti')}
      aceptar={t('action.apply')}
      onClose={onClose}
      onAceptar={() =>
        onHacer(
          'sortmulti',
          JSON.stringify({ header: cabecera, ...(across ? { across } : {}), keys: claves }),
        )
      }
    >
      <div class="flex flex-col gap-2">
        {d.filas.lista.length > 0 && (
          <Checkbox
            label={t('sheet.sort.across')}
            checked={across}
            onChange={(e) => girar(e.currentTarget.checked)}
          />
        )}
        <Checkbox
          label={t(across ? 'sheet.sort.headerCol' : 'sheet.sort.header')}
          checked={cabecera}
          onChange={(e) => setCabecera(e.currentTarget.checked)}
        />
      </div>
      <ol class="m-0 flex list-none flex-col gap-3 p-0">
        {claves.map((k, i) => (
          <NivelOrden
            key={i}
            k={k}
            nombre={t(i === 0 ? 'sheet.sort.by' : 'sheet.sort.then')}
            columnas={
              porValor(k) ? todas.filter((c) => c.col === k.col || libres.includes(c)) : todas
            }
            hay={d.hay(across, k.col, cabecera)}
            listas={d.listas}
            cambiar={(x) => setClaves(claves.map((y, j) => (j === i ? x : y)))}
            quitar={
              claves.length > 1
                ? {
                    rotulo: t('sheet.sort.removeLevel', { n: i + 1 }),
                    hacer: () => setClaves(claves.filter((_, j) => j !== i)),
                  }
                : null
            }
          />
        ))}
      </ol>
      {libres.length > 0 && claves.length < MAX_CLAVES && (
        <Button
          variant="secondary"
          class="self-start"
          leadingIcon={<EditorIcon name="plus" size="md" />}
          onClick={() => setClaves([...claves, { col: libres[0]!.col }])}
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

const ROTULO_PAPEL: Record<SheetPaper, DocsKey | null> = {
  A3: null,
  A5: null,
  letter: 'layout.size.letter',
  legal: 'layout.size.legal',
};
const LADOS: readonly DocsKey[] = [
  'chart.legend.top',
  'image.align.right',
  'chart.legend.bottom',
  'image.align.left',
];
const TAMANOS = ['width', 'page', 'pages', 'scale'] as const;
type Tamano = (typeof TAMANOS)[number];

const tamanoDe = (p: SheetPrint): Tamano => {
  if (p.scale !== undefined) return 'scale';
  if (p.fitW === 1 && p.fitH === 1) return 'page';
  return (p.fitW ?? 1) === 1 && p.fitH === undefined ? 'width' : 'pages';
};

/** Vacío es 0 («las que hagan falta»); null si no es un entero de ese tramo. */
const enteroDe = (texto: string, min: number, max: number): number | null => {
  if (texto.trim() === '') return 0;
  const n = parseEsNumberStrict(texto);
  return n !== null && Number.isInteger(n) && n >= min && n <= max ? n : null;
};

/** Resumir en una tabla las de varios rangos. */
function Consolidar({
  d,
  onClose,
  onHacer,
}: Salidas & { d: Extract<DialogoHoja, { cmd: 'consolidate' }> }): JSX.Element {
  const t = useT();
  const id = useId();
  const [fn, setFn] = useState<FuncionConsolidar>('SUM');
  // Siempre queda una casilla en la que escribir.
  const [rangos, setRangos] = useState(() => (d.rangos.length > 0 ? d.rangos : ['']));
  const [top, setTop] = useState(true);
  const [left, setLeft] = useState(true);
  const [link, setLink] = useState(false);
  const mal = (x: string): boolean => x.trim() !== '' && rangoDeHoja(x, d.activa, d.hojas) === null;
  const escritos = rangos.map((x) => x.trim()).filter((x) => x !== '');
  const orden: OrdenConsolidar = {
    fn,
    ranges: escritos,
    ...(top ? { top } : {}),
    ...(left ? { left } : {}),
    ...(link ? { link } : {}),
  };
  return (
    <Cuadro
      titulo={t('sheet.consolidate')}
      apagado={escritos.length === 0 || rangos.some(mal)}
      onClose={onClose}
      onAceptar={() => onHacer('consolidate', JSON.stringify(orden))}
    >
      <p class="text-text-muted m-0 text-sm">{t('sheet.consolidate.at', { ref: d.en })}</p>
      <FieldGroup label={t('pivot.fn')} htmlFor={`${id}-fn`}>
        <Select
          id={`${id}-fn`}
          value={fn}
          onChange={(e) => setFn(e.currentTarget.value as FuncionConsolidar)}
        >
          {(Object.keys(FUNCIONES_CONSOLIDAR) as FuncionConsolidar[]).map((x) => (
            <option key={x} value={x}>
              {t(FUNCIONES_CONSOLIDAR[x])}
            </option>
          ))}
        </Select>
      </FieldGroup>
      <fieldset class="m-0 flex flex-col gap-2 border-0 p-0">
        <legend class="text-text mb-1.5 p-0 text-sm font-semibold">
          {t('sheet.consolidate.ranges')}
        </legend>
        {rangos.map((x, i) => (
          <div key={i} class="flex items-center gap-1">
            <Input
              class="min-w-0 flex-1"
              aria-label={t('sheet.consolidate.range', { n: i + 1 })}
              value={x}
              invalid={mal(x)}
              onInput={(e) => {
                const v = e.currentTarget.value;
                setRangos((a) => a.map((y, j) => (j === i ? v : y)));
              }}
            />
            <IconButton
              label={t('sheet.consolidate.remove', { n: i + 1 })}
              disabled={rangos.length === 1}
              onClick={() => setRangos((a) => a.filter((_, j) => j !== i))}
            >
              <EditorIcon name="close" size="md" />
            </IconButton>
          </div>
        ))}
        {rangos.some(mal) && (
          <p role="alert" class="text-danger-text m-0 text-sm">
            {t('sheet.consolidate.bad')}
          </p>
        )}
        <Button
          size="sm"
          variant="ghost"
          class="self-start"
          disabled={rangos.length >= MAX_RANGOS_CONSOLIDAR}
          onClick={() => setRangos((a) => [...a, ''])}
        >
          {t('sheet.consolidate.add')}
        </Button>
      </fieldset>
      <div class="flex flex-col gap-1.5">
        <Checkbox
          label={t('sheet.consolidate.top')}
          checked={top}
          onChange={(e) => setTop(e.currentTarget.checked)}
        />
        <Checkbox
          label={t('sheet.consolidate.left')}
          checked={left}
          onChange={(e) => setLeft(e.currentTarget.checked)}
        />
        <Checkbox
          label={t('sheet.consolidate.link')}
          checked={link}
          onChange={(e) => setLink(e.currentTarget.checked)}
        />
      </div>
    </Cuadro>
  );
}

/** La fórmula de la celda, calculada por partes: cada una se subraya antes de cambiarla por lo
 *  que da. Si la parte es una celda con otra fórmula, se puede entrar en ella. */
function EvaluarFormula({
  d,
  onClose,
}: Pick<Salidas, 'onClose'> & { d: Extract<DialogoHoja, { cmd: 'evalformula' }> }): JSX.Element {
  const t = useT();
  const inicio = [{ marco: d.marco, i: 0 }];
  const [pila, setPila] = useState(inicio);
  const actual = pila[pila.length - 1]!;
  const paso = actual.marco.pasos[actual.i];
  const dentro = paso?.celda ? d.entrar(paso.celda, actual.marco.hoja) : null;
  /** Calcula lo subrayado del último marco de `p`. */
  const avanzar = (p: typeof pila): typeof pila =>
    p.map((x, k) => (k === p.length - 1 ? { ...x, i: x.i + 1 } : x));
  return (
    <Cuadro titulo={t('sheet.evaluate')} accionDentro onClose={onClose}>
      {pila.map(({ marco, i }, k) => {
        const p = marco.pasos[i];
        const ultimo = marco.pasos[marco.pasos.length - 1]!;
        return (
          <div key={k} class="flex flex-col gap-1">
            <div class="text-text text-sm font-semibold">{sheetPrefix(marco.hoja) + marco.ref}</div>
            <output class="border-border bg-bg-subtle text-text rounded-control max-h-40 overflow-y-auto border px-3 py-2 font-mono text-sm break-words whitespace-pre-wrap">
              {p ? (
                <>
                  ={reglaVista(p.antes)}
                  <mark class="bg-bg text-text font-semibold underline decoration-2 underline-offset-4">
                    {reglaVista(p.parte)}
                  </mark>
                  {reglaVista(p.despues)}
                </>
              ) : (
                reglaVista(ultimo.valor)
              )}
            </output>
          </div>
        );
      })}
      <p class="text-text-muted m-0 text-sm">
        {t(paso ? 'sheet.evaluate.help' : 'sheet.evaluate.end')}
      </p>
      <div class="flex flex-wrap gap-2">
        {paso ? (
          <Button onClick={() => setPila(avanzar)}>{t('sheet.evaluate.step')}</Button>
        ) : pila.length === 1 ? (
          <Button onClick={() => setPila(inicio)}>{t('sheet.evaluate.restart')}</Button>
        ) : null}
        {dentro && (
          <Button
            variant="secondary"
            onClick={() => setPila((x) => [...x, { marco: dentro, i: 0 }])}
          >
            {t('sheet.evaluate.in')}
          </Button>
        )}
        {pila.length > 1 && (
          <Button
            variant={paso ? 'secondary' : 'primary'}
            onClick={() => setPila((x) => avanzar(x.slice(0, -1)))}
          >
            {t('sheet.evaluate.out')}
          </Button>
        )}
      </div>
    </Cuadro>
  );
}

/** Qué sale en papel de esta hoja y cómo. */
function ConfigurarImpresion({
  antes,
  seleccion,
  onClose,
  onHacer,
}: Salidas & Omit<Extract<DialogoHoja, { cmd: 'pagesetup' }>, 'cmd'>): JSX.Element {
  const t = useT();
  const id = useId();
  const [area, setArea] = useState((antes.area ?? '').replaceAll(',', ', '));
  const [filas, setFilas] = useState(antes.rows ?? '');
  const [cols, setCols] = useState(antes.cols ?? '');
  const [apaisado, setApaisado] = useState(antes.landscape === true);
  const [papel, setPapel] = useState<SheetPaper | ''>(antes.paper ?? '');
  const [margen, setMargen] = useState<keyof typeof MARGENES_HOJA | 'custom'>(() => {
    const m = antes.margins ?? MARGENES_HOJA.normal;
    const serie = (Object.keys(MARGENES_HOJA) as (keyof typeof MARGENES_HOJA)[]).find((k) =>
      MARGENES_HOJA[k].every((x, i) => x === m[i]),
    );
    return serie ?? 'custom';
  });
  const [lados, setLados] = useState(() =>
    (antes.margins ?? MARGENES_HOJA.normal).map((x) => formatCellValue(x)),
  );
  const [tamano, setTamano] = useState<Tamano>(() => tamanoDe(antes));
  const [ancho, setAncho] = useState(String(antes.fitW ?? ''));
  const [alto, setAlto] = useState(String(antes.fitH ?? ''));
  const [escala, setEscala] = useState(String(antes.scale ?? 100));

  const escrita = area.trim() !== '';
  const rArea = escrita ? areaDeImpresion(area) : '';
  const rFilas = filas.trim() !== '' ? filasDeTitulo(filas) : '';
  const rCols = cols.trim() !== '' ? columnasDeTitulo(cols) : '';
  const nLados = lados.map(parseEsNumberStrict);
  const malLados = margen === 'custom' && !margenesValidos(nLados);
  const nAncho = enteroDe(ancho, 1, MAX_PAGINAS_AJUSTE);
  const nAlto = enteroDe(alto, 1, MAX_PAGINAS_AJUSTE);
  const nEscala = enteroDe(escala, ESCALA_IMPRESION.min, ESCALA_IMPRESION.max);
  const malTamano =
    (tamano === 'pages' && (nAncho === null || nAlto === null || nAncho + nAlto === 0)) ||
    (tamano === 'scale' && !nEscala);

  const orden = (): SheetPrint => ({
    ...(rArea ? { area: rArea } : {}),
    ...(rFilas ? { rows: rFilas } : {}),
    ...(rCols ? { cols: rCols } : {}),
    ...(apaisado ? { landscape: true as const } : {}),
    ...(papel ? { paper: papel } : {}),
    ...(margen === 'normal'
      ? {}
      : { margins: margen === 'custom' ? (nLados as Margenes) : [...MARGENES_HOJA[margen]] }),
    ...(tamano === 'scale' && nEscala ? { scale: nEscala } : {}),
    ...(tamano === 'page' ? { fitW: 1, fitH: 1 } : {}),
    ...(tamano === 'pages' && nAncho ? { fitW: nAncho } : {}),
    ...(tamano === 'pages' && nAlto ? { fitH: nAlto } : {}),
    // Los saltos y el encabezado no se eligen aquí: siguen como estaban.
    ...(antes.rowBreaks ? { rowBreaks: antes.rowBreaks } : {}),
    ...(antes.colBreaks ? { colBreaks: antes.colBreaks } : {}),
    ...(antes.headerFooter ? { headerFooter: antes.headerFooter } : {}),
  });

  const texto = (
    clave: string,
    rotulo: DocsKey,
    valor: string,
    alEscribir: (v: string) => void,
    extra: { error?: string | undefined; help?: string; decimal?: boolean; mal?: boolean } = {},
  ): JSX.Element => (
    <FieldGroup
      label={t(rotulo)}
      htmlFor={`${id}-${clave}`}
      {...(extra.help ? { help: extra.help } : {})}
      {...(extra.error ? { error: extra.error } : {})}
    >
      <Input
        id={`${id}-${clave}`}
        value={valor}
        {...(extra.decimal ? { inputMode: 'decimal' as const } : {})}
        invalid={extra.error !== undefined || extra.mal === true}
        onInput={(e) => alEscribir(e.currentTarget.value)}
      />
    </FieldGroup>
  );

  return (
    <Cuadro
      titulo={t('sheet.print.setup')}
      aceptar={t('action.apply')}
      apagado={rArea === null || rFilas === null || rCols === null || malLados || malTamano}
      onClose={onClose}
      onAceptar={() => onHacer('pagesetup', JSON.stringify(orden()))}
    >
      <div class="flex flex-col items-start gap-1.5">
        <div class="w-full">
          {texto('area', 'sheet.print.area', area, setArea, {
            help: t('sheet.print.areaHelp'),
            error: rArea === null ? t('sheet.print.badArea') : undefined,
          })}
        </div>
        <Button size="sm" variant="ghost" onClick={() => setArea(seleccion)}>
          {t('sheet.print.useSelection')}
        </Button>
      </div>
      {texto('filas', 'sheet.print.rows', filas, setFilas, {
        error: rFilas === null ? t('sheet.print.badRows') : undefined,
      })}
      {texto('cols', 'sheet.print.cols', cols, setCols, {
        error: rCols === null ? t('sheet.print.badCols') : undefined,
      })}
      <div class="grid grid-cols-2 gap-3">
        <FieldGroup label={t('layout.size.label')} htmlFor={`${id}-papel`}>
          <Select
            id={`${id}-papel`}
            value={papel}
            onChange={(e) => setPapel(e.currentTarget.value as SheetPaper | '')}
          >
            <option value="">{t('layout.size.a4')}</option>
            {PAPELES_HOJA.map((x) => {
              const k = ROTULO_PAPEL[x];
              return (
                <option key={x} value={x}>
                  {k ? t(k) : x}
                </option>
              );
            })}
          </Select>
        </FieldGroup>
        <FieldGroup label={t('layout.orientation')} htmlFor={`${id}-giro`}>
          <Select
            id={`${id}-giro`}
            value={apaisado ? 'landscape' : 'portrait'}
            onChange={(e) => setApaisado(e.currentTarget.value === 'landscape')}
          >
            <option value="portrait">{t('layout.orientation.portrait')}</option>
            <option value="landscape">{t('layout.orientation.landscape')}</option>
          </Select>
        </FieldGroup>
      </div>
      <FieldGroup label={t('layout.margins.label')} htmlFor={`${id}-margen`}>
        <Select
          id={`${id}-margen`}
          value={margen}
          onChange={(e) => {
            const v = e.currentTarget.value as typeof margen;
            // A medida parte de los que había elegidos.
            if (v !== 'custom') setLados(MARGENES_HOJA[v].map((x) => formatCellValue(x)));
            setMargen(v);
          }}
        >
          {(['normal', 'narrow', 'wide'] as const).map((x) => (
            <option key={x} value={x}>
              {t(`layout.margins.${x}`)}
            </option>
          ))}
          <option value="custom">{t('pdf.tools.size.custom')}</option>
        </Select>
      </FieldGroup>
      {margen === 'custom' && (
        <div class="grid grid-cols-2 gap-3">
          {LADOS.map((k, i) => (
            <FieldGroup key={k} label={`${t(k)} (mm)`} htmlFor={`${id}-lado${i}`}>
              <Input
                id={`${id}-lado${i}`}
                inputMode="decimal"
                value={lados[i]}
                invalid={malLados}
                onInput={(e) => {
                  const v = e.currentTarget.value;
                  setLados((a) => a.map((x, j) => (j === i ? v : x)));
                }}
              />
            </FieldGroup>
          ))}
        </div>
      )}
      <FieldGroup label={t('sheet.print.fit')} htmlFor={`${id}-tamano`}>
        <Select
          id={`${id}-tamano`}
          value={tamano}
          onChange={(e) => setTamano(e.currentTarget.value as Tamano)}
        >
          {TAMANOS.map((x) => (
            <option key={x} value={x}>
              {t(`sheet.print.fit.${x}`)}
            </option>
          ))}
        </Select>
      </FieldGroup>
      {tamano === 'pages' && (
        <>
          <div class="grid grid-cols-2 gap-3">
            {texto('ancho', 'sheet.print.wide', ancho, setAncho, {
              decimal: true,
              mal: malTamano && nAncho === null,
            })}
            {texto('alto', 'sheet.print.tall', alto, setAlto, {
              decimal: true,
              mal: malTamano && nAlto === null,
            })}
          </div>
          <p class="text-text-muted m-0 text-sm">{t('sheet.print.autoHelp')}</p>
        </>
      )}
      {tamano === 'scale' &&
        texto('escala', 'sheet.print.percent', escala, setEscala, {
          decimal: true,
          error: malTamano
            ? t('sheet.print.badScale', { min: ESCALA_IMPRESION.min, max: ESCALA_IMPRESION.max })
            : undefined,
        })}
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
    case 'quickanalysis':
      return <AnalisisRapido d={d} {...salidas} />;
    case 'colstats':
      return <EstadisticasDeColumna d={d} onClose={salidas.onClose} />;
    case 'consolidate':
      return <Consolidar d={d} {...salidas} />;
    case 'forecast':
      return <Prevision d={d} {...salidas} />;
    case 'advfilter':
      return <FiltroAvanzado d={d} {...salidas} />;
    case 'namesfrom':
      return <NombresDeSeleccion d={d} {...salidas} />;
    case 'evalformula':
      return <EvaluarFormula d={d} onClose={salidas.onClose} />;
    case 'gotospecial':
      return <IrAEspecial {...salidas} />;
    case 'pagesetup':
      return <ConfigurarImpresion antes={d.antes} seleccion={d.seleccion} {...salidas} />;
    case 'headerfooter':
      return <EncabezadoYPie antes={d.antes} {...salidas} />;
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
