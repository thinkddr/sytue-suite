/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El diálogo de la TABLA DINÁMICA: el origen y el destino, y las cuatro zonas de
 * campos —Filtros, Columnas, Filas y Valores— con las opciones de cada campo
 * (agrupar fechas o números, orden, elementos calculados y los que se ven; y en los
 * valores, cómo se resume, cómo se muestra, su formato y su nombre), y debajo su diseño:
 * totales, forma y colores. No calcula nada: manda la definición con `pivot` y la hoja la
 * calcula y la escribe (sheets/pivot.ts).
 *
 * Sin arrastrar y soltar: cada zona tiene su «Añadir campo» y cada campo sus flechas.
 * Es lo mismo que el panel de campos de Excel o de Calc con teclado, y cabe igual en
 * un móvil.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, Checkbox, FieldGroup, Input, Modal, Select } from '@sytue/ui';
import { useT } from '../context';
import type { DocsKey } from '../../i18n';
import { EditorIcon } from '../icons';
import { dispatchSheetCommand, readSheetValues } from '../sheets/mando';
import { NUMFMT_PRESETS, formatCellValue, parseRangeRef } from '../sheets/format';
import {
  PIVOT_DATES,
  PIVOT_FNS,
  PIVOT_FNS_SIN_CALCULO,
  PIVOT_SHOWS,
  PIVOT_SHOWS_BASE,
  PIVOT_SHOWS_ITEM,
  PIVOT_WHERE_OPS,
  PIVOT_TEXT_OPS,
  PIVOT_WHEN_OPS,
  conValores,
  pivotItems,
  pivotValueName,
} from '../sheets/pivot';
import type {
  PivotBase,
  PivotCalcItem,
  PivotFieldRef,
  PivotGroup,
  PivotLayout,
  PivotShow,
  PivotTextOp,
  PivotValueRef,
  PivotWhen,
  PivotWhenOp,
  PivotWhere,
  PivotWhereOp,
  SheetPivot,
} from '../sheets/pivot';
import { calculoVale, nombreEnFormula } from '../sheets/pivot-calculo';
import { formulaDeRegla, reglaVista } from '../sheets/numfmt-mask';
import { PIVOT_FN_LABEL, pivotLabels } from '../sheets/pivot-hoja';
import { isoDeSerial, serialDeIso } from '../sheets/periodos';
import { TABLE_STYLES } from '../sheets/table';
import type { NumFmtId } from '../types';

type Zone = 'filters' | 'cols' | 'rows' | 'values';

/** Un cambio de un campo: `undefined` quita la opción (vuelve a la de por defecto). */
type Patch<T> = { [K in keyof T]?: T[K] | undefined };
const ZONES: { id: Zone; labelKey: DocsKey }[] = [
  { id: 'filters', labelKey: 'pivot.zone.filters' },
  { id: 'cols', labelKey: 'layout.columns' },
  { id: 'rows', labelKey: 'common.rows' },
  { id: 'values', labelKey: 'common.values' },
];

const SHOW_LABEL: Record<PivotShow, DocsKey> = {
  normal: 'pivot.show.normal',
  pctGrand: 'pivot.show.pctGrand',
  pctCol: 'pivot.show.pctCol',
  pctRow: 'pivot.show.pctRow',
  pctParent: 'pivot.show.pctParent',
  pctParentCol: 'pivot.show.pctParentCol',
  pctParentOf: 'pivot.show.pctParentOf',
  pctOf: 'pivot.show.pctOf',
  diff: 'pivot.show.diff',
  pctDiff: 'pivot.show.pctDiff',
  running: 'pivot.show.running',
  pctRunning: 'pivot.show.pctRunning',
  rankAsc: 'pivot.show.rankAsc',
  rankDesc: 'pivot.show.rankDesc',
  index: 'pivot.show.index',
};

const WHERE_LABEL: Record<PivotWhereOp, DocsKey> = {
  top: 'sheet.cond.topN',
  bottom: 'sheet.cond.bottomN',
  topPct: 'pivot.where.topPct',
  bottomPct: 'pivot.where.bottomPct',
  topSum: 'pivot.where.topSum',
  bottomSum: 'pivot.where.bottomSum',
  gt: 'filtro.op.gt',
  ge: 'filtro.op.ge',
  lt: 'filtro.op.lt',
  le: 'filtro.op.le',
  eq: 'filtro.op.eq',
  ne: 'filtro.op.ne',
  between: 'filtro.op.between',
  notBetween: 'filtro.op.notBetween',
};

const TEXT_LABEL: Record<PivotTextOp, DocsKey> = {
  is: 'filtro.op.eq',
  isNot: 'filtro.op.ne',
  begins: 'filtro.op.begins',
  notBegins: 'pivot.text.notBegins',
  ends: 'filtro.op.ends',
  notEnds: 'pivot.text.notEnds',
  contains: 'filtro.op.contains',
  notContains: 'filtro.op.notContains',
};

const whenLabel = (op: PivotWhenOp): DocsKey => {
  switch (op) {
    case 'on':
      return 'filtro.op.eq';
    case 'notOn':
      return 'filtro.op.ne';
    case 'between':
    case 'notBetween':
      return `filtro.op.${op}`;
    case 'before':
    case 'beforeOn':
    case 'after':
    case 'afterOn':
      return `pivot.when.${op}`;
    default:
      return `sheet.period.${op}`;
  }
};

/** Los días que pide un filtro de fechas: ninguno si se cuenta desde hoy. */
const dias = (op: PivotWhenOp): ('a' | 'b')[] =>
  whenLabel(op).startsWith('sheet.period.')
    ? []
    : op === 'between' || op === 'notBetween'
      ? ['a', 'b']
      : ['a'];

/** Un campo de filas o columnas contra el que se puede calcular un valor. */
interface CampoBase {
  ref: PivotFieldRef;
  name: string;
  items: { key: string; label: string }[];
}

/** La definición que se edita: la de la tabla, sin su rango escrito. */
export type PivotDraft = Omit<SheetPivot, 'range'>;

/** Una definición nueva para el origen dado: destino dos columnas a su derecha. */
export function newPivotDraft(source: string): PivotDraft {
  const rr = parseRangeRef(source);
  const c = rr ? Math.min(rr.c2 + 2, 25) : 7;
  return {
    name: '',
    source,
    anchor: `${String.fromCharCode(65 + c)}${(rr?.r1 ?? 0) + 1}`,
    rows: [],
    cols: [],
    values: [],
  };
}

export function PivotModal({
  open,
  initial,
  onClose,
}: {
  open: boolean;
  initial: PivotDraft;
  onClose: () => void;
}): JSX.Element {
  const t = useT();
  const [d, setD] = useState<PivotDraft>(initial);
  const [expanded, setExpanded] = useState<string | null>(null);
  useEffect(() => {
    if (open) {
      setD(initial);
      setExpanded(null);
    }
  }, [open, initial]);

  const grid = open ? (readSheetValues(d.source.trim(), d.sourceSheet) ?? []) : [];
  /** Los nombres de los campos en una fórmula; '' en el que no tiene encabezado. */
  const propios = (grid[0] ?? []).map((h) => formatCellValue(h).trim());
  const headers = propios.map((s, i) => (s !== '' ? s : t('common.columnN', { n: i + 1 })));
  const labels = pivotLabels(t);
  const editing = initial.name !== '';
  const enEjes = [...d.rows, ...d.cols];
  /** Los elementos que puede citar el calculado `i` del campo: los suyos y los de antes. */
  const citables = (ref: PivotFieldRef, i: number): string[] => [
    ...pivotItems(grid, { field: ref.field }, labels).map((it) => it.key),
    ...(ref.calc ?? []).slice(0, i).map((c) => c.name),
  ];
  // Excel tampoco deja promediar con elementos calculados: no se sabría de qué registros.
  const sinPromedio =
    enEjes.some((ref) => ref.calc) &&
    d.values.some((v) => v.formula === undefined && PIVOT_FNS_SIN_CALCULO.includes(v.fn));
  const valid =
    parseRangeRef(d.source) !== null &&
    parseRangeRef(d.anchor) !== null &&
    headers.length > 0 &&
    d.rows.length + d.cols.length + d.values.length > 0 &&
    d.values.every((v) => v.formula === undefined || calculoVale(v.formula, propios)) &&
    !sinPromedio &&
    enEjes.every((ref) =>
      (ref.calc ?? []).every((c, i) => calculoVale(c.formula, citables(ref, i))),
    );

  const fieldName = (f: number): string => headers[f] ?? t('common.columnN', { n: f + 1 });
  const valueNames = d.values.map((v) => pivotValueName(v, labels, fieldName));
  const itemsOf = (ref: PivotFieldRef): CampoBase['items'] =>
    pivotItems(grid, ref, { ...labels, show: (v) => formatCellValue(v) });
  const bases = (): CampoBase[] =>
    [...d.rows, ...d.cols].map((ref) => ({
      ref,
      name:
        ref.date || ref.groups
          ? `${fieldName(ref.field)} (${t(`pivot.group.${ref.date ?? 'items'}`)})`
          : fieldName(ref.field),
      items: itemsOf(ref),
    }));

  const zoneList = (z: Zone): (PivotFieldRef | PivotValueRef)[] =>
    z === 'filters' ? (d.filters ?? []) : d[z];
  const setZone = (z: Zone, list: (PivotFieldRef | PivotValueRef)[]): void =>
    setD({ ...d, [z]: list });
  const add = (z: Zone, field: number): void =>
    setZone(z, [...zoneList(z), z === 'values' ? { field, fn: 'sum' } : { field }]);
  /** Un campo calculado nuevo, ya abierto para escribir su fórmula. */
  const addCalc = (): void => {
    let n = 1;
    while (valueNames.includes(t('pivot.calc.name', { n }))) n++;
    const calc = { field: 0, fn: 'sum', formula: '=0', name: t('pivot.calc.name', { n }) } as const;
    setD({ ...d, values: [...d.values, calc] });
    setExpanded(`values:${d.values.length}`);
  };

  const submit = (): void => {
    if (!valid) return;
    const def: Record<string, unknown> = {
      ...d,
      source: d.source.trim().toUpperCase(),
      anchor: d.anchor.trim().toUpperCase(),
    };
    if (def['name'] === '') delete def['name'];
    dispatchSheetCommand('pivot', JSON.stringify(def));
    onClose();
  };

  // Actualizar y eliminar a la izquierda en escritorio (`md:mr-auto` en el último); en
  // el teléfono, una pareja encima de Cancelar | Crear (el pie del Modal).
  const footer = (
    <>
      {editing && (
        <>
          <Button
            variant="secondary"
            size="sm"
            onClick={() => {
              dispatchSheetCommand('pivotrefresh', initial.name);
              onClose();
            }}
          >
            <EditorIcon name="refresh" size="sm" />
            {t('pivot.refresh')}
          </Button>
          <Button
            variant="danger"
            size="sm"
            class="md:mr-auto"
            onClick={() => {
              dispatchSheetCommand('pivotdel', initial.name);
              onClose();
            }}
          >
            {t('pivot.delete')}
          </Button>
        </>
      )}
      <Button variant="secondary" size="sm" onClick={onClose}>
        {t('action.cancel')}
      </Button>
      <Button size="sm" disabled={!valid} onClick={submit}>
        {editing ? t('action.apply') : t('data.pivot.create')}
      </Button>
    </>
  );

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={editing ? t('pivot.edit') : t('data.pivot')}
      size="lg"
      footer={footer}
    >
      <div class="flex flex-col gap-3">
        {/* Una columna por debajo de `sm`, como las zonas de debajo: a 165 los rótulos
            («Origen (con fila de encabezado)») partían en dos líneas. */}
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <FieldGroup label={t('data.pivot.source')} htmlFor="pv-source">
            <Input
              id="pv-source"
              size="sm"
              value={d.source}
              onInput={(e) => setD({ ...d, source: e.currentTarget.value })}
            />
          </FieldGroup>
          <FieldGroup label={t('data.targetTopLeft')} htmlFor="pv-anchor">
            <Input
              id="pv-anchor"
              size="sm"
              value={d.anchor}
              onInput={(e) => setD({ ...d, anchor: e.currentTarget.value })}
            />
          </FieldGroup>
        </div>
        {headers.length === 0 ? (
          <p class="sytue-meta">{t('data.pivot.pickFields')}</p>
        ) : (
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            {ZONES.map((z) => (
              <section
                key={z.id}
                aria-label={t(z.labelKey)}
                class="border-border flex min-w-0 flex-col gap-1.5 rounded-md border p-2"
              >
                <h3 class="text-text text-xs font-medium">{t(z.labelKey)}</h3>
                {zoneList(z.id).map((ref, i, list) => {
                  const id = `${z.id}:${i}`;
                  const isValue = z.id === 'values';
                  /** Los campos de la zona en otro orden, o sin alguno, por su sitio de ahora. */
                  const reorder = (orden: number[]): void => {
                    if (isValue) setD(conValores(d, orden));
                    else
                      setZone(
                        z.id,
                        orden.map((k) => list[k]!),
                      );
                    setExpanded(null);
                  };
                  const sitios = list.map((_, k) => k);
                  const move = (dir: -1 | 1): void =>
                    reorder(sitios.map((k) => (k === i ? i + dir : k === i + dir ? i : k)));
                  const change = (patch: Patch<PivotFieldRef & PivotValueRef>): void =>
                    setZone(
                      z.id,
                      list.map((x, j) => (j === i ? ({ ...x, ...patch } as typeof x) : x)),
                    );
                  const shown = isValue ? valueNames[i]! : fieldName(ref.field);
                  return (
                    <div key={id} class="bg-bg-subtle flex flex-col gap-1.5 rounded-sm px-1.5 py-1">
                      <div class="flex items-center gap-1">
                        <button
                          type="button"
                          class="text-text sytue-focus-ring min-w-0 flex-1 truncate rounded-sm text-left text-xs"
                          aria-expanded={expanded === id}
                          aria-label={t('pivot.field.options', { field: shown })}
                          onClick={() => setExpanded(expanded === id ? null : id)}
                        >
                          {shown}
                        </button>
                        <IconBtn
                          icon="chevronUp"
                          label={t('pivot.field.up')}
                          disabled={i === 0}
                          onClick={() => move(-1)}
                        />
                        <IconBtn
                          icon="chevronDown"
                          label={t('pivot.field.down')}
                          disabled={i === list.length - 1}
                          onClick={() => move(1)}
                        />
                        <IconBtn
                          icon="close"
                          label={t('pivot.field.remove', { field: shown })}
                          onClick={() => reorder(sitios.filter((k) => k !== i))}
                        />
                      </div>
                      {expanded === id &&
                        (isValue ? (
                          <ValueOptions
                            value={ref as PivotValueRef}
                            fields={propios}
                            bases={bases()}
                            onChange={change}
                          />
                        ) : (
                          <FieldOptions
                            value={ref}
                            filter={z.id === 'filters'}
                            items={itemsOf(ref)}
                            sueltos={'groups' in ref ? itemsOf({ field: ref.field }) : []}
                            citables={(k) => citables(ref, k)}
                            valueNames={valueNames}
                            onChange={change}
                          />
                        ))}
                    </div>
                  );
                })}
                <Select
                  size="sm"
                  aria-label={`${t(z.labelKey)}: ${t('pivot.addField')}`}
                  value=""
                  onChange={(e) => {
                    const v = e.currentTarget.value;
                    if (v === 'calc') addCalc();
                    else if (v !== '') add(z.id, Number(v));
                    e.currentTarget.value = '';
                  }}
                >
                  <option value="">{t('pivot.addField')}</option>
                  {headers.map((h, i) => (
                    <option key={i} value={String(i)}>
                      {h}
                    </option>
                  ))}
                  {z.id === 'values' && <option value="calc">{t('pivot.calc.add')}</option>}
                </Select>
              </section>
            ))}
          </div>
        )}
        {headers.length > 0 && d.rows.length + d.cols.length + d.values.length === 0 && (
          <p class="sytue-meta">{t('pivot.empty')}</p>
        )}
        {sinPromedio && (
          <p role="alert" class="text-danger-text text-xs">
            {t('pivot.calcItem.fn')}
          </p>
        )}
        <Design d={d} onChange={setD} />
      </div>
    </Modal>
  );
}

/** El diseño de la tabla: su forma, dónde van los subtotales, sus totales y sus colores. */
function Design({
  d,
  onChange,
}: {
  d: PivotDraft;
  onChange: (d: PivotDraft) => void;
}): JSX.Element {
  const t = useT();
  /** Lo que está a su valor de por defecto no se guarda. */
  const cambia = (p: Patch<PivotDraft>): void => {
    const x = { ...d, ...p };
    for (const k in p) if (p[k as keyof PivotDraft] === undefined) delete x[k as keyof PivotDraft];
    onChange(x as PivotDraft);
  };
  const casilla = (
    k: 'repeat' | 'blank' | 'bandRows' | 'bandCols',
    label: DocsKey,
    disabled = false,
  ): JSX.Element => (
    <Checkbox
      class="text-xs"
      label={t(label)}
      checked={d[k] === true && !disabled}
      disabled={disabled}
      onChange={(e) => cambia({ [k]: e.currentTarget.checked || undefined })}
    />
  );
  return (
    <>
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <Lbl label={t('pivot.layout')}>
          <Select
            size="sm"
            value={d.layout ?? 'tabular'}
            onChange={(e) => {
              const v = e.currentTarget.value as PivotLayout | 'tabular';
              // Como en Excel: al dejar el tabular, los subtotales pasan a la fila que abre el grupo.
              const top = d.layout === undefined ? { subtotalsTop: true } : {};
              cambia(
                v === 'tabular'
                  ? { layout: undefined, subtotalsTop: undefined }
                  : { layout: v, ...top },
              );
            }}
          >
            {(['compact', 'outline', 'tabular'] as const).map((v) => (
              <option key={v} value={v}>
                {t(`pivot.layout.${v}`)}
              </option>
            ))}
          </Select>
        </Lbl>
        <Lbl label={t('pivot.subtotals')}>
          <Select
            size="sm"
            value={d.subtotals === false ? 'none' : d.subtotalsTop && d.layout ? 'top' : 'bottom'}
            onChange={(e) => {
              const v = e.currentTarget.value;
              cambia({
                subtotals: v === 'none' ? false : undefined,
                subtotalsTop: v === 'top' || undefined,
              });
            }}
          >
            <option value="none">{t('pivot.subtotals.none')}</option>
            <option value="bottom">{t('pivot.subtotals.bottom')}</option>
            {d.layout && <option value="top">{t('pivot.subtotals.top')}</option>}
          </Select>
        </Lbl>
        <Lbl label={t('data.table.style')}>
          <Select
            size="sm"
            value={d.style ?? ''}
            onChange={(e) => cambia({ style: e.currentTarget.value || undefined })}
          >
            <option value="">{t('pivot.style.none')}</option>
            {TABLE_STYLES.map((s) => (
              <option key={s.id} value={s.id}>
                {t(s.labelKey)}
              </option>
            ))}
          </Select>
        </Lbl>
      </div>
      <div class="flex flex-wrap gap-x-4 gap-y-1.5">
        <Checkbox
          class="text-xs"
          label={t('pivot.grandRows')}
          checked={d.grandRows !== false}
          onChange={(e) => cambia({ grandRows: e.currentTarget.checked })}
        />
        <Checkbox
          class="text-xs"
          label={t('pivot.grandCols')}
          checked={d.grandCols !== false}
          onChange={(e) => cambia({ grandCols: e.currentTarget.checked })}
        />
        {casilla('repeat', 'pivot.repeat', d.layout === 'compact')}
        {casilla('blank', 'pivot.blankRows')}
        {casilla('bandRows', 'pivot.bandRows')}
        {casilla('bandCols', 'pivot.bandCols')}
      </div>
    </>
  );
}

/** Rótulo pequeño encima de su control (`sytue-meta-dense`), como `PivotField`. */
function Lbl({ label, children }: { label: string; children: JSX.Element }): JSX.Element {
  return (
    <label class="flex min-w-0 flex-col gap-0.5">
      <span class="sytue-meta-dense">{label}</span>
      {children}
    </label>
  );
}

function IconBtn({
  icon,
  label,
  disabled,
  onClick,
}: {
  icon: 'chevronUp' | 'chevronDown' | 'close';
  label: string;
  disabled?: boolean;
  onClick: () => void;
}): JSX.Element {
  return (
    <button
      type="button"
      class="text-text-muted hover:bg-selected hover:text-text sytue-focus-ring inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-sm disabled:pointer-events-none disabled:opacity-40"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
    >
      <EditorIcon name={icon} size="sm" />
    </button>
  );
}

/** Opciones de un campo de filas, columnas o filtros. */
function FieldOptions({
  value,
  filter,
  items,
  sueltos,
  citables,
  valueNames,
  onChange,
}: {
  value: PivotFieldRef;
  filter: boolean;
  items: CampoBase['items'];
  /** Los elementos sin agrupar, si el campo lleva grupos hechos a mano. */
  sueltos: CampoBase['items'];
  /** Los elementos que puede citar cada elemento calculado, por su sitio. */
  citables: (i: number) => string[];
  valueNames: string[];
  onChange: (p: Patch<PivotFieldRef>) => void;
}): JSX.Element {
  const t = useT();
  const group = value.groups ? 'items' : value.bin ? 'range' : (value.date ?? 'none');
  const hidden = value.hidden ?? [];
  return (
    <div class="flex flex-col gap-1.5">
      <div class="grid grid-cols-2 gap-1.5">
        <Lbl label={t('pivot.group')}>
          <Select
            size="sm"
            value={group}
            onChange={(e) => {
              const g = e.currentTarget.value;
              onChange({
                date: PIVOT_DATES.includes(g as never) ? (g as PivotFieldRef['date']) : undefined,
                bin: g === 'range' ? { start: 0, end: 100, step: 10 } : undefined,
                groups: g === 'items' ? [] : undefined,
                hidden: undefined, // los de otra agrupación ya no están
                calc: undefined,
              });
            }}
          >
            {(['none', ...PIVOT_DATES, 'range', 'items'] as const).map((g) => (
              <option key={g} value={g}>
                {t(`pivot.group.${g}`)}
              </option>
            ))}
          </Select>
        </Lbl>
        {!filter && (
          <Lbl label={t('pivot.order')}>
            <Select
              size="sm"
              value={value.order ?? 'asc'}
              onChange={(e) =>
                onChange({ order: e.currentTarget.value === 'desc' ? 'desc' : undefined })
              }
            >
              <option value="asc">{t('pivot.order.asc')}</option>
              <option value="desc">{t('pivot.order.desc')}</option>
            </Select>
          </Lbl>
        )}
      </div>
      {value.bin && (
        <div class="grid grid-cols-3 gap-1.5">
          {(['start', 'end', 'step'] as const).map((k) => (
            <Lbl key={k} label={t(`pivot.bin.${k}`)}>
              <Input
                size="sm"
                type="number"
                value={String(value.bin![k])}
                onInput={(e) => {
                  const n = Number(e.currentTarget.value);
                  if (Number.isFinite(n) && (k !== 'step' || n > 0))
                    onChange({ bin: { ...value.bin!, [k]: n } });
                }}
              />
            </Lbl>
          ))}
        </div>
      )}
      {value.groups && <ByHand groups={value.groups} items={sueltos} onChange={onChange} />}
      {!filter && <ByText text={value.text} onChange={onChange} />}
      {!filter && <ByDate when={value.when} onChange={onChange} />}
      {!filter && valueNames.length > 0 && (
        <ByValue value={value} valueNames={valueNames} onChange={onChange} />
      )}
      {!filter && group === 'none' && (
        <CalcItems calc={value.calc ?? []} citables={citables} onChange={onChange} />
      )}
      <fieldset class="flex flex-col gap-0.5">
        <legend class="sytue-meta-dense mb-0.5">{t('pivot.items')}</legend>
        <div class="border-border bg-surface max-h-28 overflow-auto rounded-sm border px-1.5 py-1">
          {items.map((it) => (
            <Checkbox
              key={it.key}
              class="text-xs"
              label={it.label}
              checked={!hidden.includes(it.key)}
              onChange={(e) => {
                const next = e.currentTarget.checked
                  ? hidden.filter((k) => k !== it.key)
                  : [...hidden, it.key];
                onChange({ hidden: next.length > 0 ? next : undefined });
              }}
            />
          ))}
        </div>
      </fieldset>
    </div>
  );
}

/** Los grupos hechos a mano: en cuál está cada elemento, y el nombre de cada uno. */
function ByHand({
  groups,
  items,
  onChange,
}: {
  groups: PivotGroup[];
  items: CampoBase['items'];
  onChange: (p: Patch<PivotFieldRef>) => void;
}): JSX.Element {
  const t = useT();
  const mover = (key: string, a: string): void => {
    let n = 1;
    while (groups.some((g) => g.name === t('pivot.group.name', { n }))) n++;
    const destino = a === 'new' ? groups.length : a === '' ? -1 : Number(a);
    const todos =
      a === 'new' ? [...groups, { name: t('pivot.group.name', { n }), items: [] }] : groups;
    onChange({
      groups: todos
        .map((g, i) => {
          const sin = g.items.filter((k) => k !== key);
          return { ...g, items: i === destino ? [...sin, key] : sin };
        })
        .filter((g) => g.items.length > 0),
      hidden: undefined,
    });
  };
  return (
    <div class="border-border bg-surface flex max-h-40 flex-col gap-1 overflow-auto rounded-sm border px-1.5 py-1">
      {groups.map((g, i) => (
        <Input
          key={i}
          size="sm"
          aria-label={`${t('common.name')}: ${g.name}`}
          value={g.name}
          onChange={(e) => {
            const name = e.currentTarget.value.trim();
            // Dos grupos no se llaman igual, y sin nombre se queda el que tenía.
            if (name === '' || groups.some((x) => x !== g && x.name === name))
              e.currentTarget.value = g.name;
            else
              onChange({
                groups: groups.map((x) => (x === g ? { ...x, name } : x)),
                hidden: undefined,
              });
          }}
        />
      ))}
      {items.map((it) => {
        const suyo = groups.findIndex((g) => g.items.includes(it.key));
        return (
          <label key={it.key} class="grid grid-cols-2 items-center gap-1.5 text-xs">
            <span class="truncate">{it.label}</span>
            <Select
              size="sm"
              value={suyo < 0 ? '' : String(suyo)}
              onChange={(e) => mover(it.key, e.currentTarget.value)}
            >
              <option value="">—</option>
              {groups.map((g, i) => (
                <option key={i} value={String(i)}>
                  {g.name}
                </option>
              ))}
              <option value="new">{t('pivot.group.new')}</option>
            </Select>
          </label>
        );
      })}
    </div>
  );
}

/** El filtro de un campo por cómo se leen sus elementos. */
function ByText({
  text,
  onChange,
}: {
  text: PivotFieldRef['text'];
  onChange: (p: Patch<PivotFieldRef>) => void;
}): JSX.Element {
  const t = useT();
  return (
    <div class="grid grid-cols-2 gap-1.5">
      <Lbl label={t('pivot.text')}>
        <Select
          size="sm"
          value={text?.op ?? ''}
          onChange={(e) => {
            const op = e.currentTarget.value as PivotTextOp | '';
            onChange({ text: op === '' ? undefined : { op, v: text?.v ?? '' } });
          }}
        >
          <option value="">{t('pivot.where.none')}</option>
          {PIVOT_TEXT_OPS.map((op) => (
            <option key={op} value={op}>
              {t(TEXT_LABEL[op])}
            </option>
          ))}
        </Select>
      </Lbl>
      {text && (
        <Lbl label={t('common.value')}>
          <Input
            size="sm"
            value={text.v}
            onInput={(e) => onChange({ text: { ...text, v: e.currentTarget.value } })}
          />
        </Lbl>
      )}
    </div>
  );
}

/** El filtro de un campo por sus fechas: contra uno o dos días, o por un periodo desde hoy. */
function ByDate({
  when,
  onChange,
}: {
  when: PivotWhen | undefined;
  onChange: (p: Patch<PivotFieldRef>) => void;
}): JSX.Element {
  const t = useT();
  const hoy = pivotLabels(t).today;
  const pide = when ? dias(when.op) : [];
  return (
    <div class="grid grid-cols-2 gap-1.5">
      <Lbl label={t('pivot.when')}>
        <Select
          size="sm"
          value={when?.op ?? ''}
          onChange={(e) => {
            const op = e.currentTarget.value as PivotWhenOp | '';
            if (op === '') return onChange({ when: undefined });
            const w: PivotWhen = { op };
            for (const k of dias(op)) w[k] = when?.[k] ?? hoy;
            onChange({ when: w });
          }}
        >
          <option value="">{t('pivot.where.none')}</option>
          {PIVOT_WHEN_OPS.map((op) => (
            <option key={op} value={op}>
              {t(whenLabel(op))}
            </option>
          ))}
        </Select>
      </Lbl>
      {pide.map((k) => (
        <Lbl
          key={k}
          label={t(
            pide.length === 1 ? 'numfmt.date' : k === 'a' ? 'pivot.bin.start' : 'pivot.bin.end',
          )}
        >
          <Input
            size="sm"
            type="date"
            value={isoDeSerial(when![k] ?? hoy)}
            onInput={(e) => {
              const n = serialDeIso(e.currentTarget.value);
              if (n !== null) onChange({ when: { ...when!, [k]: n } });
            }}
          />
        </Lbl>
      ))}
    </div>
  );
}

/** Los elementos calculados de un campo: el nombre y la fórmula de cada uno, y el botón que
 *  añade otro. */
function CalcItems({
  calc,
  citables,
  onChange,
}: {
  calc: readonly PivotCalcItem[];
  citables: (i: number) => string[];
  onChange: (p: Patch<PivotFieldRef>) => void;
}): JSX.Element {
  const t = useT();
  const usados = [...citables(0), ...calc.map((c) => c.name)];
  const pon = (l: PivotCalcItem[]): void => onChange({ calc: l.length > 0 ? l : undefined });
  const cambia = (i: number, p: Partial<PivotCalcItem>): void =>
    pon(calc.map((c, k) => (k === i ? { ...c, ...p } : c)));
  return (
    <>
      {calc.map((c, i) => (
        <div key={i} class="border-border grid grid-cols-2 gap-1.5 rounded-sm border px-1.5 py-1">
          <Lbl label={t('common.name')}>
            <Input
              size="sm"
              value={c.name}
              onChange={(e) => {
                const name = e.currentTarget.value.trim();
                // Dos elementos no se llaman igual, y sin nombre se queda el que tenía.
                if (name === '' || (name !== c.name && usados.includes(name)))
                  e.currentTarget.value = c.name;
                else cambia(i, { name });
              }}
            />
          </Lbl>
          <div class="flex items-end justify-end">
            <IconBtn
              icon="close"
              label={t('pivot.field.remove', { field: c.name })}
              onClick={() => pon(calc.filter((_, k) => k !== i))}
            />
          </div>
          <CalcFormula
            formula={c.formula}
            fields={citables(i)}
            bad="pivot.calcItem.bad"
            onChange={(formula) => cambia(i, { formula })}
          />
        </div>
      ))}
      <Button
        variant="secondary"
        size="sm"
        class="self-start"
        onClick={() => {
          let n = 1;
          while (usados.includes(t('pivot.calcItem.name', { n }))) n++;
          pon([...calc, { name: t('pivot.calcItem.name', { n }), formula: '=0' }]);
        }}
      >
        {t('pivot.calcItem.add')}
      </Button>
    </>
  );
}

/** El orden y el filtro de un campo por lo que da uno de los valores de la tabla. */
function ByValue({
  value: { by, where },
  valueNames,
  onChange,
}: {
  value: PivotFieldRef;
  valueNames: string[];
  onChange: (p: Patch<PivotFieldRef>) => void;
}): JSX.Element {
  const t = useT();
  const entre = where?.op === 'between' || where?.op === 'notBetween';
  const names = valueNames.map((n, i) => (
    <option key={i} value={String(i)}>
      {n}
    </option>
  ));
  const numero = (k: 'n' | 'm', label: DocsKey, w: PivotWhere): JSX.Element => (
    <Lbl label={t(label)}>
      <Input
        size="sm"
        type="number"
        value={String(w[k] ?? '')}
        onInput={(e) => {
          const n = e.currentTarget.valueAsNumber;
          if (Number.isFinite(n)) onChange({ where: { ...w, [k]: n } });
        }}
      />
    </Lbl>
  );
  return (
    <>
      <div class="grid grid-cols-2 gap-1.5">
        <Lbl label={t('sheet.sort.by')}>
          <Select
            size="sm"
            value={String(by ?? '')}
            onChange={(e) => {
              const v = e.currentTarget.value;
              onChange({ by: v === '' ? undefined : Number(v) });
            }}
          >
            <option value="">{t('pivot.sortBy.item')}</option>
            {names}
          </Select>
        </Lbl>
        <Lbl label={t('pivot.where')}>
          <Select
            size="sm"
            value={where?.op ?? ''}
            onChange={(e) => {
              const op = e.currentTarget.value as PivotWhereOp | '';
              const n = where?.n ?? (op === 'top' || op === 'bottom' ? 10 : 100);
              const m = op === 'between' || op === 'notBetween' ? { m: where?.m ?? n } : {};
              onChange({ where: op === '' ? undefined : { by: where?.by ?? 0, op, n, ...m } });
            }}
          >
            <option value="">{t('pivot.where.none')}</option>
            {PIVOT_WHERE_OPS.map((op) => (
              <option key={op} value={op}>
                {t(WHERE_LABEL[op])}
              </option>
            ))}
          </Select>
        </Lbl>
      </div>
      {where && (
        <div class={entre ? 'grid grid-cols-3 gap-1.5' : 'grid grid-cols-2 gap-1.5'}>
          <Lbl label={t('common.values')}>
            <Select
              size="sm"
              value={String(where.by)}
              onChange={(e) => onChange({ where: { ...where, by: Number(e.currentTarget.value) } })}
            >
              {names}
            </Select>
          </Lbl>
          {numero(
            'n',
            entre
              ? 'pivot.bin.start'
              : where.op === 'top' || where.op === 'bottom'
                ? 'filtro.count'
                : where.op.endsWith('Pct')
                  ? 'filtro.percent'
                  : 'common.value',
            where,
          )}
          {entre && numero('m', 'pivot.bin.end', where)}
        </div>
      )}
    </>
  );
}

const baseDe = ({ field, date, groups }: PivotFieldRef): PivotBase => ({
  field,
  ...(date && { date }),
  ...(groups && { group: true }),
});

/** La fórmula de un campo o un elemento calculado, en el idioma de quien la escribe. */
function CalcFormula({
  formula,
  fields,
  bad,
  onChange,
}: {
  formula: string;
  /** Los nombres que puede llevar. */
  fields: readonly string[];
  /** Lo que se dice de la que no vale. */
  bad: DocsKey;
  onChange: (formula: string) => void;
}): JSX.Element {
  const t = useT();
  const [texto, setTexto] = useState(() => reglaVista(formula));
  const campo = useRef<HTMLInputElement>(null);
  const pon = (x: string): void => {
    setTexto(x);
    onChange(formulaDeRegla(x.trim().startsWith('=') ? x : `=${x}`));
  };
  const vale = calculoVale(formula, fields);
  return (
    <>
      <Lbl label={t('cf.formula')}>
        <Input
          ref={campo}
          size="sm"
          value={texto}
          aria-invalid={!vale}
          onInput={(e) => pon(e.currentTarget.value)}
        />
      </Lbl>
      <Lbl label={t('form.field.insert')}>
        <Select
          size="sm"
          value=""
          onChange={(e) => {
            const n = nombreEnFormula(fields[Number(e.currentTarget.value)]!);
            e.currentTarget.value = '';
            // Donde está el cursor; el «=0» con el que empieza se va.
            const base = texto === '=0' ? '=' : texto;
            const en = texto === '=0' ? 1 : (campo.current?.selectionStart ?? base.length);
            pon(`${base.slice(0, en)}${n}${base.slice(en)}`);
            campo.current?.focus();
          }}
        >
          <option value="">—</option>
          {fields.map((f, i) =>
            f === '' ? null : (
              <option key={i} value={String(i)}>
                {f}
              </option>
            ),
          )}
        </Select>
      </Lbl>
      {!vale && (
        <p role="alert" class="text-danger-text col-span-2 min-w-0 text-xs">
          {t(bad)}
        </p>
      )}
    </>
  );
}

/** El campo base de un valor y, si compara, su elemento: el de al lado o uno concreto. */
function BaseOptions({
  value,
  bases,
  onChange,
}: {
  value: PivotValueRef;
  bases: CampoBase[];
  onChange: (p: Patch<PivotValueRef>) => void;
}): JSX.Element {
  const t = useT();
  const b = value.base;
  const i = bases.findIndex(
    ({ ref }) => ref.field === b?.field && ref.date === b.date && !ref.groups === !b.group,
  );
  const conCampo = ({ ref }: CampoBase, resto: Partial<PivotBase> = {}): void =>
    onChange({ base: { ...baseDe(ref), ...resto } });
  return (
    <>
      <Lbl label={t('pivot.base.field')}>
        <Select
          size="sm"
          value={String(i)}
          onChange={(e) => {
            const campo = bases[Number(e.currentTarget.value)];
            if (campo) conCampo(campo);
          }}
        >
          {i < 0 && <option value="-1">—</option>}
          {bases.map((x, k) => (
            <option key={k} value={String(k)}>
              {x.name}
            </option>
          ))}
        </Select>
      </Lbl>
      {PIVOT_SHOWS_ITEM.includes(value.show ?? 'normal') && (
        <Lbl label={t('pivot.base.item')}>
          <Select
            size="sm"
            value={b?.item !== undefined ? `=${b.item}` : (b?.to ?? 'prev')}
            disabled={i < 0}
            onChange={(e) => {
              const v = e.currentTarget.value;
              conCampo(
                bases[i]!,
                v.startsWith('=') ? { item: v.slice(1) } : v === 'next' ? { to: v } : {},
              );
            }}
          >
            <option value="prev">{t('pivot.base.prev')}</option>
            <option value="next">{t('pivot.base.next')}</option>
            {bases[i]?.items.map((it) => (
              <option key={it.key} value={`=${it.key}`}>
                {it.label}
              </option>
            ))}
          </Select>
        </Lbl>
      )}
    </>
  );
}

/** Opciones de un campo de valores. */
function ValueOptions({
  value,
  fields,
  bases,
  onChange,
}: {
  value: PivotValueRef;
  fields: readonly string[];
  bases: CampoBase[];
  onChange: (p: Patch<PivotValueRef>) => void;
}): JSX.Element {
  const t = useT();
  const pideBase = (s: PivotShow): boolean => PIVOT_SHOWS_BASE.includes(s);
  return (
    <div class="grid grid-cols-2 gap-1.5">
      {value.formula === undefined ? (
        <Lbl label={t('pivot.fn')}>
          <Select
            size="sm"
            value={value.fn}
            onChange={(e) => onChange({ fn: e.currentTarget.value as PivotValueRef['fn'] })}
          >
            {PIVOT_FNS.map((f) => (
              <option key={f} value={f}>
                {t(PIVOT_FN_LABEL[f])}
              </option>
            ))}
          </Select>
        </Lbl>
      ) : (
        <CalcFormula
          formula={value.formula}
          fields={fields}
          bad="pivot.calc.bad"
          onChange={(formula) => onChange({ formula })}
        />
      )}
      <Lbl label={t('pivot.show')}>
        <Select
          size="sm"
          value={value.show ?? 'normal'}
          onChange={(e) => {
            const s = e.currentTarget.value as PivotShow;
            const campo = bases[0]?.ref;
            const base = value.base ?? (campo && baseDe(campo));
            onChange({
              show: s === 'normal' ? undefined : s,
              base: pideBase(s) ? base : undefined,
            });
          }}
        >
          {PIVOT_SHOWS.map((s) => (
            <option key={s} value={s}>
              {t(SHOW_LABEL[s])}
            </option>
          ))}
        </Select>
      </Lbl>
      {value.show && pideBase(value.show) && (
        <BaseOptions value={value} bases={bases} onChange={onChange} />
      )}
      <Lbl label={t('pivot.format')}>
        <Select
          size="sm"
          value={value.fmt?.id ?? 'general'}
          onChange={(e) => {
            const id = e.currentTarget.value as NumFmtId;
            onChange({ fmt: id === 'general' ? undefined : { id } });
          }}
        >
          {NUMFMT_PRESETS.map((p) => (
            <option key={p.value} value={p.value}>
              {t(p.labelKey)}
            </option>
          ))}
        </Select>
      </Lbl>
      <Lbl label={t('common.name')}>
        <Input
          size="sm"
          value={value.name ?? ''}
          onInput={(e) => {
            const n = e.currentTarget.value;
            onChange({ name: n.trim() === '' ? undefined : n });
          }}
        />
      </Lbl>
    </div>
  );
}
