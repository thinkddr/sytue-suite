/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Estilos propios» de Docus: crear uno de párrafo o de carácter con el formato de lo elegido,
 * cambiarlo —y con él todo lo que lo usa—, basarlo en otro y borrarlo. También cambia los de siempre
 * (Normal, Título 1…) en este documento, o los deja como venían. Ponerlos es cosa de la galería de
 * Inicio. El gemelo de Fyne es `dialogoEstilos` (docus/estilospropios.go).
 */
import type { JSX } from 'preact';
import { useMemo, useState } from 'preact/hooks';
import { Button, FieldGroup, Input, Modal, SegmentedControl, Select } from '@sytue/ui';
import { formatNumber } from '@sytue/i18n';
import type { DocsKey } from '../../i18n';
import {
  borrarEstilo,
  estiloDeParrafoDelCursor,
  estiloDeTextoDelCursor,
  formatoParaEstilo,
  guardarEstilo,
} from '../canvas/estilos';
import { getEditorRoot } from '../canvas/exec';
import {
  ESTILOS_BASE,
  conValor,
  deFabrica,
  declaracionesDe,
  esEstiloBase,
  estiloPorId,
  estilosDe,
  frenteA,
  loSuyo,
  nombreDeEstilo,
  nuevoId,
  valeDeBase,
  valorDeEstilo,
  type EstiloBase,
  type EstiloPropio,
  type TipoDeEstilo,
} from '../estilosPropios';
import { RibbonButton, RibbonColorSwatch, RibbonSelect, RibbonTalla } from '../ribbon/primitives';
import { FUENTES, INTERLINEADOS } from '../valores';
import type { EditorContext } from '../types';

const NOMBRES: Readonly<Record<EstiloBase, DocsKey>> = {
  p: 'style.normal',
  title: 'slides.layout.title',
  subtitle: 'style.subtitle',
  h1: 'style.h1',
  h2: 'style.h2',
  h3: 'style.h3',
  h4: 'style.h4',
  h5: 'style.h5',
  h6: 'style.h6',
  blockquote: 'style.quote',
};

/** Lo que se edita. `es` es una copia de los estilos con el que se edita dentro: así se sabe en cada
 *  momento lo que hereda. `tomado` es que su formato es el de lo elegido. */
interface Edicion {
  es: EstiloPropio[];
  id: string;
  nombre: string;
  nuevo: boolean;
  tomado: boolean;
}

/** Los puntos de una medida, con un decimal; null si va en em o con nombre. */
function puntos(v: string): number | null {
  const m = /^(-?[\d.]+)(pt|px|cm)$/.exec(v === '0' ? '0pt' : v);
  if (!m) return null;
  const pt = Number(m[1]) * { pt: 1, px: 0.75, cm: 72 / 2.54 }[m[2] as 'pt' | 'px' | 'cm'];
  return Math.round(pt * 10) / 10;
}

const familia = (v: string): string =>
  v
    .split(',')[0]!
    .trim()
    .replace(/^["']+|["']+$/g, '');

/** Uno nuevo de ese tipo, basado en el del cursor y con el formato de lo elegido. */
function nuevoDe(tipo: TipoDeEstilo, nombre: string): Edicion {
  const es = estilosDe(getEditorRoot()!);
  const id = nuevoId(es, '');
  const based = tipo === 'p' ? estiloDeParrafoDelCursor() : '';
  const css = frenteA(es, formatoParaEstilo(tipo), based);
  return {
    es: [...es, { id, name: id, type: tipo, based, next: '', css }],
    id,
    nombre,
    nuevo: true,
    tomado: true,
  };
}

function editar(id: string): Edicion {
  let es = estilosDe(getEditorRoot()!);
  if (esEstiloBase(id) && !estiloPorId(es, id)) es = [...es, deFabrica(es, id)];
  return { es, id, nombre: estiloPorId(es, id)!.name, nuevo: false, tomado: false };
}

/** De entrada, el del cursor; si no lleva ninguno propio, uno nuevo. */
function alAbrir(): Edicion {
  const es = estilosDe(getEditorRoot()!);
  const id = [estiloDeTextoDelCursor(), estiloDeParrafoDelCursor()].find((x) => estiloPorId(es, x));
  return id === undefined ? nuevoDe('p', '') : editar(id);
}

/** Un margen en puntos: se aplica según se escribe y, vacío, es el de la base. */
function Margen(props: {
  ctx: EditorContext;
  id: string;
  label: string;
  valor: string;
  poner: (v: string) => void;
}): JSX.Element {
  const [borrador, setBorrador] = useState<string | null>(null);
  const pt = puntos(props.valor);
  return (
    <FieldGroup htmlFor={props.id} label={props.label} class="flex-1">
      <Input
        id={props.id}
        inputMode="decimal"
        autocomplete="off"
        value={borrador ?? (pt === null ? '' : formatNumber(props.ctx.locale, pt))}
        onInput={(e) => {
          const v = e.currentTarget.value;
          setBorrador(v);
          const n = Number(v.trim().replace(',', '.'));
          if (v.trim() === '') props.poner('');
          else if (n >= 0 && n <= 96) props.poner(`${Math.round(n * 10) / 10}pt`);
        }}
        onBlur={() => setBorrador(null)}
      />
    </FieldGroup>
  );
}

export function EstilosDialog({
  ctx,
  onClose,
}: {
  ctx: EditorContext;
  onClose: () => void;
}): JSX.Element {
  const t = ctx.t;
  const [ed, setEd] = useState<Edicion>(alAbrir);
  const propios = useMemo(() => estilosDe(getEditorRoot()!), []);
  const s = estiloPorId(ed.es, ed.id)!;
  /** Uno de los que trae el editor: su nombre, su base y su sitio no se cambian. */
  const fabrica = esEstiloBase(s.id) ? s.id : null;
  const v = (prop: string): string => valorDeEstilo(ed.es, ed.id, prop);
  const cambiar = (c: Partial<EstiloPropio>): void =>
    setEd({ ...ed, es: ed.es.map((e) => (e === s ? { ...s, ...c } : e)) });
  const poner = (prop: string, valor: string): void =>
    cambiar({ css: conValor(ed.es, s, prop, valor) });
  const alternar = (prop: string, puesto: boolean, si: string, no: string): void =>
    poner(prop, puesto ? no : si);

  const nombre = nombreDeEstilo(ed.nombre);
  const repetido =
    !fabrica && ed.es.some((e) => e !== s && e.name.toLowerCase() === nombre.toLowerCase());
  const negrita = /^(?:bold|[6-9]00)$/.test(v('font-weight'));
  const cursiva = v('font-style') === 'italic';
  const subrayado = v('text-decoration').includes('underline');
  const letra = familia(v('font-family'));
  const interlineado = v('line-height');

  const delTipo = ed.es.filter((e) => e !== s && e.type === s.type && !esEstiloBase(e.id));
  const deSiempre = s.type === 'p' ? ESTILOS_BASE.map((id) => ({ id, name: t(NOMBRES[id]) })) : [];
  const bases = [
    ...(s.type === 'c' ? [{ id: '', name: t('style.normal') }] : deSiempre),
    ...delTipo.filter((e) => valeDeBase(ed.es, { ...s, based: e.id })),
  ];
  const opciones = (es: readonly { id: string; name: string }[]): JSX.Element[] =>
    es.map((e) => (
      <option key={e.id} value={e.id}>
        {e.name}
      </option>
    ));

  const guardar = (): void => {
    if (!nombre || repetido) return;
    onClose();
    if (fabrica && !s.css) {
      borrarEstilo(s.id); // no cambia nada del que trae el editor
      return;
    }
    guardarEstilo(
      { ...s, name: nombre, id: ed.nuevo ? nuevoId(propios, nombre) : s.id },
      { estrenar: ed.nuevo, tomado: ed.tomado },
    );
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={t('style.custom')}
      size="md"
      footer={
        <>
          <Button
            variant="ghost"
            class="mr-auto"
            disabled={ed.nuevo || (fabrica !== null && !estiloPorId(propios, s.id))}
            onClick={() => {
              onClose();
              borrarEstilo(s.id);
            }}
          >
            {t(fabrica ? 'pdf.fields.reset' : 'tile.delete')}
          </Button>
          <Button variant="ghost" onClick={onClose}>
            {t('action.cancel')}
          </Button>
          <Button disabled={!nombre || repetido} onClick={guardar}>
            {t('action.save')}
          </Button>
        </>
      }
    >
      <form
        class="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          guardar();
        }}
      >
        <FieldGroup
          htmlFor="sytue-estilo-cual"
          label={t('group.styles')}
          help={t('style.custom.hint')}
        >
          <Select
            id="sytue-estilo-cual"
            value={ed.nuevo ? '' : s.id}
            onChange={(e) =>
              setEd(e.currentTarget.value ? editar(e.currentTarget.value) : nuevoDe('p', ''))
            }
          >
            <option value="">{t('style.new')}</option>
            {opciones(propios.filter((e) => !esEstiloBase(e.id)))}
            {opciones(ESTILOS_BASE.map((id) => ({ id, name: t(NOMBRES[id]) })))}
          </Select>
        </FieldGroup>
        {!fabrica && (
          <FieldGroup
            htmlFor="sytue-estilo-nombre"
            label={t('common.name')}
            required
            {...(repetido && { error: t('sheet.msg.nameTaken') })}
          >
            <Input
              id="sytue-estilo-nombre"
              autocomplete="off"
              required
              maxLength={80}
              invalid={repetido}
              value={ed.nombre}
              onInput={(e) => setEd({ ...ed, nombre: e.currentTarget.value })}
            />
          </FieldGroup>
        )}
        {ed.nuevo && (
          <div class="flex flex-col gap-1.5">
            <span id="sytue-estilo-tipo" class="text-sm font-semibold">
              {t('activity.kind')}
            </span>
            <SegmentedControl<TipoDeEstilo>
              etiquetadoPor="sytue-estilo-tipo"
              valor={s.type}
              onChange={(tipo) => setEd(nuevoDe(tipo, ed.nombre))}
              opciones={[
                { valor: 'p', rotulo: t('group.paragraph') },
                { valor: 'c', rotulo: t('style.character') },
              ]}
            />
          </div>
        )}
        {!fabrica && (
          <FieldGroup htmlFor="sytue-estilo-base" label={t('style.basedOn')}>
            <Select
              id="sytue-estilo-base"
              value={s.based}
              onChange={(e) => cambiar({ based: e.currentTarget.value })}
            >
              {opciones(bases)}
            </Select>
          </FieldGroup>
        )}
        {s.type === 'p' && !fabrica && (
          <FieldGroup htmlFor="sytue-estilo-siguiente" label={t('style.next')}>
            <Select
              id="sytue-estilo-siguiente"
              value={s.next}
              onChange={(e) => cambiar({ next: e.currentTarget.value })}
            >
              {opciones([{ id: '', name: t('style.next.same') }, ...deSiempre, ...delTipo])}
            </Select>
          </FieldGroup>
        )}
        <div class="flex flex-wrap items-center gap-1">
          <RibbonSelect
            label={t('font.family')}
            value={letra}
            width={128}
            options={[
              { value: '', label: t('style.fromBase') },
              ...FUENTES.map((f) => ({ value: f, label: f })),
              ...(letra && !FUENTES.includes(letra) ? [{ value: letra, label: letra }] : []),
            ]}
            onSelect={(f) => poner('font-family', f && `'${f}'`)}
          />
          <RibbonTalla
            label={t('font.size')}
            value={puntos(v('font-size'))}
            locale={ctx.locale}
            onSelect={(pt) => poner('font-size', `${pt}pt`)}
          />
          <RibbonButton
            label={t('format.bold')}
            icon="bold"
            active={negrita}
            onAction={() => alternar('font-weight', negrita, '700', '400')}
          />
          <RibbonButton
            label={t('format.italic')}
            icon="italic"
            active={cursiva}
            onAction={() => alternar('font-style', cursiva, 'italic', 'normal')}
          />
          <RibbonButton
            label={t('format.underline')}
            icon="underline"
            active={subrayado}
            onAction={() => alternar('text-decoration', subrayado, 'underline', 'none')}
          />
          <RibbonColorSwatch
            label={t('format.textColor')}
            icon="textColor"
            color={v('color') || '#0A0A0A'}
            onPick={(c) => poner('color', c)}
          />
        </div>
        {s.type === 'p' && (
          <>
            <div class="flex flex-wrap items-center gap-1">
              {(
                [
                  ['left', 'alignLeft', 'align.left'],
                  ['center', 'alignCenter', 'align.center'],
                  ['right', 'alignRight', 'align.right'],
                  ['justify', 'alignJustify', 'align.justify'],
                ] as const
              ).map(([valor, icono, clave]) => (
                <RibbonButton
                  key={valor}
                  label={t(clave)}
                  icon={icono}
                  active={v('text-align') === valor}
                  onAction={() => poner('text-align', valor)}
                />
              ))}
              <RibbonSelect
                label={t('paragraph.lineHeight')}
                value={interlineado}
                width={64}
                options={[
                  ...INTERLINEADOS.map((n) => ({
                    value: n,
                    label: formatNumber(ctx.locale, Number(n)),
                  })),
                  ...(INTERLINEADOS.includes(interlineado)
                    ? []
                    : [{ value: interlineado, label: interlineado }]),
                ]}
                onSelect={(n) => poner('line-height', n)}
              />
            </div>
            <div class="flex gap-3">
              <Margen
                key={`antes-${s.id}`}
                ctx={ctx}
                id="sytue-estilo-antes"
                label={t('settings.spacing.before')}
                valor={v('margin-top')}
                poner={(x) => poner('margin-top', x)}
              />
              <Margen
                key={`despues-${s.id}`}
                ctx={ctx}
                id="sytue-estilo-despues"
                label={t('settings.spacing.after')}
                valor={v('margin-bottom')}
                poner={(x) => poner('margin-bottom', x)}
              />
            </div>
          </>
        )}
        <div>
          <Button
            type="button"
            variant="secondary"
            size="sm"
            onClick={() =>
              setEd({
                ...ed,
                tomado: true,
                es: ed.es.map((e) =>
                  e === s ? { ...s, css: loSuyo(ed.es, formatoParaEstilo(s.type), s) } : e,
                ),
              })
            }
          >
            {t('style.takeFormat')}
          </Button>
        </div>
        <div class="flex flex-col gap-1.5">
          <span class="text-sm font-semibold">{t('sheet.preview')}</span>
          {/* El papel es blanco también en el tema oscuro. */}
          <div
            aria-hidden="true"
            class="border-border flex h-14 items-center overflow-hidden rounded-sm border px-3"
            style={{ backgroundColor: '#ffffff', color: '#0a0a0a' }}
          >
            <span class="truncate leading-tight" style={vistaPrevia(ed)}>
              {fabrica ? t(NOMBRES[fabrica]) : nombre || 'AaBbCc'}
            </span>
          </div>
        </div>
      </form>
    </Modal>
  );
}

/** La letra del estilo, con el tamaño ceñido a lo que cabe en la muestra. */
function vistaPrevia({ es, id }: Edicion): Record<string, string> {
  const letra = Object.fromEntries(
    declaracionesDe(es, id).filter(
      ([k]) => !/^(?:margin|padding|border|text-align|text-indent|line-height|font-size)/.test(k),
    ),
  );
  const pt = puntos(valorDeEstilo(es, id, 'font-size')) ?? 12;
  return {
    ...letra,
    'font-weight': valorDeEstilo(es, id, 'font-weight'),
    'font-style': valorDeEstilo(es, id, 'font-style'),
    'font-size': `${Math.min(Math.max(pt, 6), 24)}pt`,
  };
}
