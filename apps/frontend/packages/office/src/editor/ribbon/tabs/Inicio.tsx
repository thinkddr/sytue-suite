/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pestaña «Inicio» del ribbon (BLUEPRINT.md §6.3). Cuatro grupos:
 * Portapapeles (deshacer/rehacer) · Fuente · Párrafo · Estilos (galería con
 * mini-previsualizaciones tipográficas). Todo cableado a ctx.exec() y
 * reflejando ctx.fmt (getFormatState) vía aria-pressed / value.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { formatNumber, type Locale } from '@sytue/i18n';
import type { DocsKey } from '../../../i18n';
import type { EditorContext } from '../../types';
import { useT } from '../../context';
import { EditorIcon } from '../../icons';
import { alternarBrocha, brochaArmada, desarmarBrocha, oirBrocha } from '../../brocha';
import { MODOS_MAYUSCULAS, type ModoMayusculas } from '../../mayusculas';
import {
  esEstiloBase,
  estiloPorId,
  leerEstilos,
  valorDeEstilo,
  type EstiloPropio,
} from '../../estilosPropios';
import { useDesborda } from '../banda';
import { FUENTES, puntosDeTalla } from '../../valores';
import { RibbonPopover } from '../emergente';
import { AspectoDeTexto, ListaCuerpo } from '../docus/cuerpos';
import { EfectosButton } from '../EfectosDeTexto';
import {
  CONTENT_PALETTE,
  HIGHLIGHT_PALETTE,
  POPOVER_SHELL,
  RibbonButton,
  RibbonColorSwatch,
  RibbonGroup,
  RibbonSelect,
  RibbonTalla,
  RibbonSeparator,
  useBloqueado,
  usePopover,
} from '../primitives';

/* Misma receta de foco visible que primitives.tsx (regla de oro §0.6). */
// El anillo canónico vive en `@sytue/ui/styles.css` (.sytue-focus-ring): una sola
// definición para toda la suite, en vez de la copia que cada fichero perdía a su manera.
const FOCUS_RING = 'sytue-focus-ring';

/* ---------- Ordenar párrafos (exec 'sortParagraphs') ---------- */

const ORDEN_PARRAFOS: { value: 'asc' | 'desc'; labelKey: DocsKey; icon: 'sortAsc' | 'sortDesc' }[] =
  [
    { value: 'asc', labelKey: 'data.sortAsc', icon: 'sortAsc' },
    { value: 'desc', labelKey: 'data.sortDesc', icon: 'sortDesc' },
  ];

/** «Ordenar párrafos» de Word: de la A a la Z o al revés, los párrafos elegidos. */
function OrdenarParrafosMenu({ ctx }: { ctx: EditorContext }): JSX.Element {
  const t = useT();
  const bloqueado = useBloqueado('sortParagraphs');
  const { open, setOpen, rootRef } = usePopover();
  return (
    <div ref={rootRef} class="relative">
      <button
        type="button"
        class={
          'disabled:pointer-events-none disabled:opacity-40 ' +
          'text-text-muted inline-flex h-7 w-7 items-center justify-center rounded-sm ' +
          'hover:bg-bg-subtle hover:text-text aria-expanded:bg-selected aria-expanded:text-text ' +
          FOCUS_RING
        }
        aria-label={t('paragraph.sort')}
        title={t('paragraph.sort')}
        aria-haspopup="true"
        aria-expanded={open}
        disabled={bloqueado}
        // Sin robar el foco al folio: la selección es lo que se ordena.
        onMouseDown={(e) => e.preventDefault()}
        onClick={() => setOpen(!open)}
      >
        <EditorIcon name="sortAsc" />
      </button>
      {open && (
        <div
          role="group"
          aria-label={t('paragraph.sort')}
          class={`${POPOVER_SHELL} left-0 w-48 p-1`}
        >
          {ORDEN_PARRAFOS.map((o) => (
            <button
              key={o.value}
              type="button"
              class={
                'text-text hover:bg-bg-subtle flex h-8 w-full items-center gap-2 rounded-sm px-2 text-left text-sm ' +
                'pointer-coarse:h-auto pointer-coarse:min-h-[max(44px,2.75rem)] ' +
                FOCUS_RING
              }
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => {
                setOpen(false);
                ctx.exec('sortParagraphs', o.value);
              }}
            >
              <EditorIcon name={o.icon} />
              {t(o.labelKey)}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

/* ---------- Opciones de los selects ---------- */

/** Familias ofrecidas (las 6 de §6.3, en su orden; «Times» se declara como
 *  «Times New Roman» para coincidir con queryCommandValue('fontName')). */
const FONT_OPTIONS = FUENTES.map((f) => ({ value: f, label: f }));

/** Interlineados admitidos por exec('lineHeight') (§2). El separador decimal lo
 *  pone el locale (coma en es/fr/de/it, punto en en), no una etiqueta fija. */
const LINE_HEIGHTS = [1, 1.15, 1.5, 2];

const lineHeightOptions = (locale: Locale): { value: string; label: string }[] =>
  LINE_HEIGHTS.map((v) => ({ value: String(v), label: formatNumber(locale, v) }));

/* ---------- Galería de estilos ---------- */

interface StyleItem {
  /** Valor para exec('heading', v); coincide con FormatState.heading. */
  value: string;
  /** Clave del catálogo con el nombre del estilo. */
  nameKey: DocsKey;
  /** Tipografía de la mini-previsualización («AaBb»). */
  previewClass: string;
}

const STYLE_ITEMS: StyleItem[] = [
  { value: 'p', nameKey: 'style.normal', previewClass: 'text-xs text-text' },
  { value: 'h1', nameKey: 'style.h1', previewClass: 'text-base font-bold text-text' },
  { value: 'h2', nameKey: 'style.h2', previewClass: 'text-sm font-semibold text-text' },
  { value: 'h3', nameKey: 'style.h3', previewClass: 'text-xs font-semibold text-text' },
  { value: 'blockquote', nameKey: 'style.quote', previewClass: 'text-xs italic text-text-muted' },
];

/** Los del documento: con Título, Subtítulo y los seis niveles, en el orden de Word. */
const STYLE_ITEMS_DOC: StyleItem[] = [
  { value: 'p', nameKey: 'style.normal', previewClass: 'text-xs text-text' },
  { value: 'title', nameKey: 'slides.layout.title', previewClass: 'text-lg font-bold text-text' },
  { value: 'subtitle', nameKey: 'style.subtitle', previewClass: 'text-sm text-text-muted' },
  ...STYLE_ITEMS.slice(1, 4),
  { value: 'h4', nameKey: 'style.h4', previewClass: 'text-xs font-semibold text-text' },
  { value: 'h5', nameKey: 'style.h5', previewClass: 'text-xs font-medium text-text' },
  { value: 'h6', nameKey: 'style.h6', previewClass: 'text-xs font-medium text-text-muted' },
  ...STYLE_ITEMS.slice(4),
];

/** La letra de la muestra de un estilo propio. Si dice su color va sobre papel, que es blanco
 *  también en el tema oscuro. */
function letraDeMuestra(es: readonly EstiloPropio[], id: string): Record<string, string> {
  const v = (prop: string): string => valorDeEstilo(es, id, prop);
  return {
    fontWeight: v('font-weight'),
    fontStyle: v('font-style'),
    textDecoration: v('text-decoration'),
    ...(v('color') ? { color: v('color'), backgroundColor: '#ffffff' } : {}),
  };
}

/** Ficha de la galería: previsualización tipográfica + nombre del estilo. */
function StyleChip(props: {
  item: Pick<StyleItem, 'value' | 'previewClass'> & { letra?: Record<string, string> };
  name: string;
  ctx: EditorContext;
  active: boolean;
  onApply: (value: string) => void;
}): JSX.Element {
  const { item, name } = props;
  const bloqueado = useBloqueado('heading');
  return (
    <div class="relative w-[72px] shrink-0 snap-start">
      <button
        type="button"
        class={
          'border-border flex h-11 w-full flex-col items-center justify-end rounded-sm border pb-1.5 ' +
          // La elegida se SEÑALA con borde de acción además del relleno: antes perdía el borde
          // (`border-transparent`) y quedaba como una mancha tenue entre cuatro fichas enmarcadas.
          'hover:bg-bg-subtle aria-pressed:bg-selected aria-pressed:border-primary transition-colors duration-150 ' +
          'disabled:pointer-events-none disabled:opacity-40 ' +
          FOCUS_RING
        }
        aria-label={props.ctx.t('style.apply', { name })}
        title={props.ctx.t('style.apply', { name })}
        aria-pressed={props.active}
        disabled={bloqueado}
        onMouseDown={(e) => e.preventDefault()} // no robar la selección del lienzo (§5)
        onClick={() => props.onApply(item.value)}
      >
        {/* El nombre del estilo puede desbordar la ficha de 72 px en alemán
          («Überschrift 1»): se trunca con puntos suspensivos y el título
          completo sigue en el aria-label/title del botón. */}
        <span class="sytue-meta w-full truncate px-1 text-center leading-none">{name}</span>
      </button>
      {/* La muestra tipográfica es decorativa; el control se identifica por
          el nombre del estilo, también al usar reconocimiento de voz. */}
      <span
        aria-hidden="true"
        class={
          'pointer-events-none absolute inset-x-0 top-2 text-center leading-none select-none [-webkit-user-select:none] ' +
          item.previewClass +
          (bloqueado ? ' opacity-40' : '')
        }
      >
        {item.letra ? (
          <span class="rounded-sm px-1 py-0.5" style={item.letra}>
            AaBb
          </span>
        ) : (
          'AaBb'
        )}
      </span>
    </div>
  );
}

/* ---------- Copiar formato y Cambiar mayúsculas (grupo Fuente) ---------- */

/** La brocha (brocha.ts): pulsada mientras está armada, con el rótulo que dice qué hacer. */
function BrochaButton(): JSX.Element {
  const t = useT();
  const [armada, setArmada] = useState(brochaArmada);
  useEffect(() => oirBrocha(() => setArmada(brochaArmada())), []);
  // Al cerrar el documento (o dejar de pintarse la cinta de Inicio) no queda armada a
  // escondidas sobre un folio que ya no enseña su botón.
  useEffect(() => desarmarBrocha, []);
  return (
    <RibbonButton
      commandId="formatPainter"
      icon="formatPainter"
      label={t(armada ? 'format.painterOn' : 'format.painter')}
      active={armada}
      onAction={alternarBrocha}
    />
  );
}

const ROTULO_MAYUSCULAS: Record<ModoMayusculas, DocsKey> = {
  sentence: 'format.case.sentence',
  lower: 'format.case.lower',
  upper: 'format.case.upper',
  title: 'format.case.title',
};

const MENU_ITEM =
  'text-text hover:bg-bg-subtle flex h-8 w-full items-center rounded-sm px-2 text-left text-sm ' +
  'pointer-coarse:h-auto pointer-coarse:min-h-[max(44px,2.75rem)] ' +
  FOCUS_RING;

/** «Cambiar mayúsculas y minúsculas»: el botón «Aa» y sus cuatro transformaciones. Cada
 *  opción se escribe como queda («MAYÚSCULAS», «minúsculas»…), como en Word: el rótulo
 *  ES la muestra. */
function CambiarMayusculasMenu({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const bloqueado = useBloqueado('changeCase');
  const { open, setOpen, rootRef } = usePopover();
  const label = t('format.changeCase');
  return (
    <div ref={rootRef} class="relative">
      <button
        type="button"
        class={
          'text-text-muted inline-flex h-7 w-7 items-center justify-center rounded-sm ' +
          'hover:bg-bg-subtle hover:text-text aria-expanded:bg-selected aria-expanded:text-text ' +
          'disabled:pointer-events-none disabled:opacity-40 ' +
          FOCUS_RING
        }
        aria-label={label}
        title={label}
        aria-haspopup="true"
        aria-expanded={open}
        disabled={bloqueado}
        onMouseDown={(e) => e.preventDefault()} // no robar la selección del lienzo (§5)
        onClick={() => setOpen((v) => !v)}
      >
        <EditorIcon name="changeCase" />
      </button>
      {open && (
        // Grupo de botones y no `role="menu"`, como los demás popovers de la cinta: un menú
        // ARIA promete flechas y foco itinerante, y aquí se recorre con Tab.
        <div role="group" aria-label={label} class={`${POPOVER_SHELL} left-0 w-72 p-1`}>
          {MODOS_MAYUSCULAS.map((modo) => (
            <button
              key={modo}
              type="button"
              class={MENU_ITEM}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => {
                setOpen(false);
                ctx.exec('changeCase', modo);
              }}
            >
              {t(ROTULO_MAYUSCULAS[modo])}
            </button>
          ))}
          {ctx.kind === 'document' && (
            <div class="border-border mt-1 border-t pt-1">
              <AspectoDeTexto ctx={ctx} />
            </div>
          )}
        </div>
      )}
    </div>
  );
}

/* ---------- Pestaña ---------- */

export function InicioTab({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { fmt, exec, t } = ctx;

  /* FormatState no expone color/resaltado/interlineado: la barrita del swatch y
   * el select reflejan lo último aplicado (comportamiento clásico de suite ofimática). */
  const [textColor, setTextColor] = useState<string>(CONTENT_PALETTE[0]);
  const [highlightColor, setHighlightColor] = useState<string>(HIGHLIGHT_PALETTE[0]);
  const [lineHeight, setLineHeight] = useState('1.5'); // por defecto de .sytue-page (editor.css)
  const galeriaRef = useRef<HTMLDivElement>(null);
  const galeriaDesborda = useDesborda(galeriaRef);
  // La ficha del estilo del cursor, siempre a la vista. Se mueve solo la galería:
  // `scrollIntoView` movería también la banda entera.
  useEffect(() => {
    const g = galeriaRef.current;
    const ficha = g?.querySelector<HTMLElement>('[aria-pressed="true"]')?.parentElement;
    if (!g || !ficha) return;
    const x = ficha.offsetLeft - g.offsetLeft;
    if (x < g.scrollLeft || x + ficha.offsetWidth > g.scrollLeft + g.clientWidth) g.scrollLeft = x;
  }, [fmt.heading, fmt.textStyle, fmt.styles]);
  const propios = useMemo(() => leerEstilos(fmt.styles), [fmt.styles]);

  /* Los selects reflejan fmt si hay coincidencia; si es indeterminado, el valor por defecto. */
  const fontValue = FONT_OPTIONS.some((o) => o.value === fmt.font) ? fmt.font : 'Inter';

  return (
    <>
      {/* Solo deshacer/rehacer: el rótulo dice «Historial», no «Portapapeles»;
          cortar/copiar/pegar los hace el sistema y no viven aquí. */}
      <RibbonGroup label={t('group.clipboard')}>
        <RibbonButton
          commandId="undo"
          icon="undo"
          disabled={!fmt.canUndo}
          onAction={() => exec('undo')}
        />
        <RibbonButton
          commandId="redo"
          icon="redo"
          disabled={!fmt.canRedo}
          onAction={() => exec('redo')}
        />
      </RibbonGroup>

      <RibbonSeparator />

      <RibbonGroup label={t('group.font')}>
        <RibbonSelect
          commandId="font"
          value={fontValue}
          options={FONT_OPTIONS}
          width={128}
          onSelect={(v) => exec('font', v)}
        />
        <RibbonTalla
          commandId="size"
          value={puntosDeTalla(fmt.size)}
          locale={ctx.locale}
          onSelect={(pt) => exec('size', `${pt}pt`)}
        />
        <RibbonButton
          commandId="bold"
          icon="bold"
          active={fmt.bold}
          onAction={() => exec('bold')}
        />
        <RibbonButton
          commandId="italic"
          icon="italic"
          active={fmt.italic}
          onAction={() => exec('italic')}
        />
        <RibbonButton
          commandId="underline"
          icon="underline"
          active={fmt.underline}
          onAction={() => exec('underline')}
        />
        <RibbonButton
          commandId="strike"
          icon="strike"
          active={fmt.strike}
          onAction={() => exec('strike')}
        />
        {/* Sub/superíndice: toggles de execCommand (<sub>/<sup>). Sin reflejo de
            estado activo: FormatState/sameFmt (EditorApp, otra zona) no los sigue,
            así que un aria-pressed quedaría obsoleto; el botón alterna igual. */}
        <RibbonButton
          commandId="superscript"
          icon="superscript"
          onAction={() => exec('superscript')}
        />
        <RibbonButton commandId="subscript" icon="subscript" onAction={() => exec('subscript')} />
        {/* Un peldaño más o menos de letra (Ctrl+Mayús+. y Ctrl+Mayús+,), como la «A▲»
            y la «A▼» de Word: con siete tallas, el selector obliga a mirar cuál sigue. */}
        {ctx.kind === 'document' && (
          <>
            <RibbonButton commandId="fontGrow" icon="fontGrow" onAction={() => exec('fontGrow')} />
            <RibbonButton
              commandId="fontShrink"
              icon="fontShrink"
              onAction={() => exec('fontShrink')}
            />
          </>
        )}
        <RibbonColorSwatch
          commandId="color"
          icon="textColor"
          color={textColor}
          onPick={(c) => {
            setTextColor(c);
            exec('color', c);
          }}
        />
        <RibbonColorSwatch
          commandId="highlight"
          icon="highlight"
          color={highlightColor}
          palette={HIGHLIGHT_PALETTE}
          onPick={(c) => {
            setHighlightColor(c);
            exec('highlight', c);
          }}
        />
        <RibbonButton
          commandId="clearFormat"
          icon="clearFormat"
          onAction={() => exec('clearFormat')}
        />
        {/* Copiar formato y Cambiar mayúsculas: solo en el documento (el registro los da
            por suyos); la caja de Diapos tiene su propia pestaña de Inicio. */}
        {ctx.kind === 'document' && (
          <>
            <BrochaButton />
            <CambiarMayusculasMenu ctx={ctx} />
            <EfectosButton ctx={ctx} />
          </>
        )}
      </RibbonGroup>

      <RibbonSeparator />

      <RibbonGroup label={t('group.paragraph')}>
        <RibbonButton
          commandId="alignLeft"
          icon="alignLeft"
          active={fmt.align === 'left'}
          onAction={() => exec('alignLeft')}
        />
        <RibbonButton
          commandId="alignCenter"
          icon="alignCenter"
          active={fmt.align === 'center'}
          onAction={() => exec('alignCenter')}
        />
        <RibbonButton
          commandId="alignRight"
          icon="alignRight"
          active={fmt.align === 'right'}
          onAction={() => exec('alignRight')}
        />
        <RibbonButton
          commandId="alignJustify"
          icon="alignJustify"
          active={fmt.align === 'justify'}
          onAction={() => exec('alignJustify')}
        />
        <RibbonButton
          commandId="listBullet"
          icon="listBullet"
          active={fmt.bullet}
          onAction={() => exec('listBullet')}
        />
        <RibbonButton
          commandId="listNumber"
          icon="listNumber"
          active={fmt.number}
          onAction={() => exec('listNumber')}
        />
        {ctx.kind === 'document' && (
          <RibbonPopover
            commandId="listStyle"
            icon="chevronDown"
            label={t('list.style')}
            clase="w-60"
            render={({ close }) => <ListaCuerpo ctx={ctx} close={close} />}
          />
        )}
        {ctx.kind === 'document' && (
          <RibbonButton
            commandId="listCheck"
            icon="listCheck"
            active={fmt.checklist}
            onAction={() => exec('listCheck')}
          />
        )}
        <RibbonButton commandId="outdent" icon="outdent" onAction={() => exec('outdent')} />
        <RibbonButton commandId="indent" icon="indent" onAction={() => exec('indent')} />
        {ctx.kind === 'document' && <OrdenarParrafosMenu ctx={ctx} />}
        <RibbonSelect
          commandId="lineHeight"
          value={lineHeight}
          options={lineHeightOptions(ctx.locale)}
          width={64}
          onSelect={(v) => {
            setLineHeight(v);
            exec('lineHeight', v);
          }}
        />
      </RibbonGroup>

      {/* Estilos: sin sentido en hoja de cálculo (§6.3.4). */}
      {ctx.kind !== 'spreadsheet' && (
        <>
          <RibbonSeparator />
          <RibbonGroup label={t('group.styles')}>
            {/* La galería se lleva 380 px de los 1280 de una pantalla mínima, y
             *  con ella la cinta de Inicio no cabe: medido a 1280 px deja el
             *  «Asistente de IA» y el estilo «Cita» fuera de la pantalla, y en
             *  los cinco idiomas —esto no lo trajeron las traducciones—. Se
             *  ciñe y se desplaza, como la galería de estilos de Word. Es
             *  seguro darle scroll a este grupo y no a la fila entera: los
             *  chips son botones sin popover, así que el `overflow-y:auto` que
             *  el navegador computa de propina no recorta nada. */}
            {/* data-scroll-x: este desplazamiento es deliberado, para que la
                auditoría de móvil no lo cuente como desbordamiento cada día
                (test/e2e/mobile-audit.mjs). */}
            {/* SIN `max-w-60`. Ese tope fijaba la galería en 240 px SIEMPRE,
                mientras las cinco fichas miden ~368 px: en una pantalla ancha
                sobraba sitio y aun así se cortaba «Cita» por la mitad, que es
                exactamente lo que se ve mal. `min-w-0` deja que el contenedor se
                encoja cuando de verdad no hay espacio —sin él, un elemento flex
                no baja de su contenido y desborda al vecino— y que ocupe lo que
                haya cuando lo hay.

                `snap-x snap-mandatory` + `snap-start` en cada ficha es lo que
                evita el corte feo: cuando el ancho no da para todas, el
                desplazamiento se detiene en fichas COMPLETAS en vez de dejar
                media a la vista. `scroll-px-0.5` alinea esa parada con el gap. */}
            {/* Con el ancho de una pantalla de móvil el grupo se ciñe a ella y la galería
                se desplaza: una región con scroll tiene que poder recibir el foco para que
                el teclado llegue a lo que queda fuera (WCAG 2.1.1). Solo entonces: con
                sitio de sobra no hay nada que desplazar y no suma una parada de Tab. */}
            <div
              ref={galeriaRef}
              data-scroll-x
              data-toolbar-skip
              role={galeriaDesborda ? 'group' : undefined}
              aria-label={galeriaDesborda ? t('group.styles') : undefined}
              tabIndex={galeriaDesborda ? 0 : undefined}
              // En el documento son diez fichas: se ven cinco, como siempre, y el resto se desplaza.
              class="sytue-focus-ring flex max-w-[23rem] min-w-0 snap-x snap-mandatory scroll-px-0.5 items-center gap-0.5 overflow-x-auto"
            >
              {(ctx.kind === 'document' ? STYLE_ITEMS_DOC : STYLE_ITEMS).map((item) => (
                <StyleChip
                  key={item.value}
                  item={
                    estiloPorId(propios, item.value)
                      ? { ...item, letra: letraDeMuestra(propios, item.value) }
                      : item
                  }
                  name={t(item.nameKey)}
                  ctx={ctx}
                  active={fmt.heading === item.value}
                  onApply={(v) =>
                    exec(v === 'title' || v === 'subtitle' ? 'paragraphStyle' : 'heading', v)
                  }
                />
              ))}
              {propios
                .filter((s) => !esEstiloBase(s.id))
                .map((s) => (
                  <StyleChip
                    key={s.id}
                    item={{
                      value: s.id,
                      previewClass: 'text-sm text-text',
                      letra: letraDeMuestra(propios, s.id),
                    }}
                    name={s.name}
                    ctx={ctx}
                    active={fmt.heading === s.id || fmt.textStyle === s.id}
                    onApply={(v) => exec('paragraphStyle', v)}
                  />
                ))}
            </div>
            {ctx.kind === 'document' && (
              <RibbonButton
                commandId="customStyles"
                icon="customStyles"
                onAction={() => ctx.setUi({ estilos: true })}
              />
            )}
          </RibbonGroup>
        </>
      )}

      {/* Abre el panel lateral del asistente de IA (también en el carril izquierdo).
          Solo si HAY servicio detrás: sin SYTUE_AI_URL el BFF responde 503 y el
          botón sería un simulacro. */}
      {ctx.aiEnabled ? (
        <>
          <RibbonSeparator />
          <RibbonGroup label={t('group.assistant')}>
            <RibbonButton
              commandId="aiPanel"
              icon="sparkles"
              label={t(ctx.ui.panel === 'ia' ? 'ai.hide' : 'ai.open')}
              active={ctx.ui.panel === 'ia'}
              onAction={() => ctx.setUi({ panel: ctx.ui.panel === 'ia' ? null : 'ia' })}
            />
          </RibbonGroup>
        </>
      ) : null}
    </>
  );
}
