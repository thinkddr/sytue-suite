/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una figura de la hoja —imagen, forma o cuadro de texto— y su panel de formato. Se arrastra
 * para moverla y, elegida, enseña las asas de tamaño y de giro; con el foco, las flechas la
 * mueven, con Mayús la agrandan, Intro escribe en ella y Supr la quita. Las reglas están en
 * `figuras.ts`; el dibujo y casi todo el panel son los de Diapos.
 */
import type { CSSProperties, HTMLAttributes, JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../../i18n';
import { useT } from '../context';
import { abrirEnlace } from '../enlace-seguro';
import { EditorIcon } from '../icons';
import type { ImageCrop } from '../images';
import { FormaSvg, ImagenCaja, Reflejo, SHAPE_FILL, SHAPE_STROKE, sinHalos } from '../slides/caja';
import { CampoAlt } from '../slides/CampoAlt';
import { estiloContenido, recortarCaja } from '../slides/estilo';
import {
  PASO_GIRO,
  anguloDelPuntero,
  estiloGiro,
  giroDe,
  redimensionarGirada,
} from '../slides/girar';
import { formaDe } from '../formas';
import { CambiarForma } from '../GaleriaFormas';
import { TiradoresForma } from '../TiradoresForma';
import { BTN, CAMPO, Campo, ObjetoPanel, Opciones } from '../slides/ObjetoPanel';
import { CONTENT_PALETTE, RibbonColorSwatch } from '../ribbon/primitives';
import { ColorField } from '../slides/TemaPanel';
import type { SheetFigure, SlideBox } from '../types';
import {
  AIRE_FIGURA,
  FIGURA_MIN,
  LETRAS_FIGURA,
  LETRA_FIGURA,
  MAX_TEXTO_FIGURA,
  PASO_FIGURA,
  esLinea,
  ladoFigura,
  posicionFigura,
  tintaDe,
} from './figuras';
import type { CambioFigura } from './figuras';

/** La de contenido y, al final, sin color. */
const PALETA = [...CONTENT_PALETTE, 'transparent'];

const ACCENT = 'var(--sytue-primary-600)';
const VERTICAL = { top: 'flex-start', center: 'center', bottom: 'flex-end' } as const;

/** La figura como la caja de Diapos que entienden el dibujo y el panel. */
const comoCaja = ({ valign: _v, ...f }: SheetFigure): SlideBox => ({ ...f, html: '' });

export function rotuloFigura(t: DocsT, f: SheetFigure): string {
  const forma = formaDe(f.shape);
  const clase = f.kind === 'image' || !forma ? t('slides.box.image') : t(forma.labelKey);
  const dice = f.alt ?? f.text?.replace(/\s+/g, ' ').trim().slice(0, 60);
  return dice ? `${clase}: ${dice}` : clase;
}

interface Gesto {
  modo: 'mover' | 'tamano' | 'girar';
  x0: number;
  y0: number;
  centro: { x: number; y: number };
  ang0: number;
}

export interface FiguraProps {
  fig: SheetFigure;
  zoom: number;
  elegida: boolean;
  /** Ni se mueve ni se escribe: solo lectura, o la hoja protege sus objetos. */
  fija: boolean;
  onElegir: () => void;
  onCambiar: (cambio: CambioFigura) => void;
  onQuitar: () => void;
  onDuplicar: () => void;
  onDeshacer: (rehacer: boolean) => void;
  /** Escape: la selección vuelve a la rejilla. */
  onSalir: () => void;
}

export function FiguraDeHoja(props: FiguraProps): JSX.Element {
  const { fig, zoom, elegida, fija, onCambiar } = props;
  const t = useT();
  const ref = useRef<HTMLDivElement>(null);
  const gestoRef = useRef<Gesto | null>(null);
  /** Lo que cambia mientras se arrastra: se guarda al soltar, de una vez. */
  const [vivo, setVivo] = useState<Partial<SheetFigure> | null>(null);
  const [escribe, setEscribe] = useState(false);
  const f: SheetFigure = vivo ? { ...fig, ...vivo } : fig;
  const conTexto = fig.kind === 'shape' && !esLinea(fig);

  const empezar = (e: PointerEvent, modo: Gesto['modo']): void => {
    e.preventDefault();
    e.stopPropagation();
    ref.current?.focus({ preventScroll: true });
    props.onElegir();
    if (e.button !== 0) return;
    if ((e.ctrlKey || e.metaKey) && fig.link) {
      abrirEnlace(fig.link); // como en una celda: el clic solo, la elige
      return;
    }
    if (fija) return;
    const r = ref.current!.getBoundingClientRect();
    const centro = { x: r.left + r.width / 2, y: r.top + r.height / 2 };
    const ang0 = anguloDelPuntero(centro, { x: e.clientX, y: e.clientY });
    gestoRef.current = { modo, x0: e.clientX, y0: e.clientY, centro, ang0 };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };
  const seguir = (e: PointerEvent): void => {
    const g = gestoRef.current;
    if (!g) return;
    const dx = (e.clientX - g.x0) / zoom;
    const dy = (e.clientY - g.y0) / zoom;
    if (g.modo === 'mover')
      return setVivo({ x: posicionFigura(fig.x + dx), y: posicionFigura(fig.y + dy) });
    if (g.modo === 'girar') {
      const ang = anguloDelPuntero(g.centro, { x: e.clientX, y: e.clientY });
      const rot = giroDe(fig) + ang - g.ang0;
      return setVivo({ rot: e.shiftKey ? Math.round(rot / PASO_GIRO) * PASO_GIRO : rot });
    }
    // Una imagen guarda la proporción y una forma no; con Mayús, al revés, como en Excel.
    const guarda = (fig.kind === 'image') !== e.shiftKey;
    // En un lienzo de 100 × 100, el % de Diapos es el px de la hoja.
    const r = redimensionarGirada(
      fig,
      dx,
      dy,
      100,
      100,
      FIGURA_MIN,
      guarda ? fig.h / fig.w : undefined,
    );
    setVivo({
      x: posicionFigura(r.x),
      y: posicionFigura(r.y),
      w: ladoFigura(r.w),
      h: ladoFigura(r.h),
    });
  };
  const soltar = (guarda: boolean): void => {
    if (!gestoRef.current) return; // el asa ya lo guardó: el gesto sube también al marco
    gestoRef.current = null;
    setVivo(null);
    if (guarda && vivo) onCambiar(vivo);
  };
  const asa = (modo: Gesto['modo']): HTMLAttributes<HTMLDivElement> => ({
    onPointerDown: (e) => empezar(e, modo),
    onPointerMove: seguir,
    onPointerUp: () => soltar(true),
    onPointerCancel: () => soltar(false),
  });

  const onKeyDown = (e: KeyboardEvent): void => {
    if (escribe) return;
    const mando = e.ctrlKey || e.metaKey;
    const tecla = e.key.toLowerCase();
    const hecho = (f: () => void): void => {
      e.preventDefault();
      e.stopPropagation();
      f();
    };
    if (e.key === 'Escape') return hecho(props.onSalir);
    if (e.key === 'Enter' && e.altKey && !mando && fig.link)
      return hecho(() => abrirEnlace(fig.link!));
    if (fija) return;
    if (mando && (tecla === 'z' || tecla === 'y'))
      return hecho(() => props.onDeshacer(tecla === 'y' || e.shiftKey));
    if (mando && tecla === 'd') return hecho(props.onDuplicar);
    if (mando || e.altKey) return;
    if (e.key === 'Delete' || e.key === 'Backspace') return hecho(props.onQuitar);
    if (conTexto && (e.key === 'Enter' || e.key === 'F2')) return hecho(() => setEscribe(true));
    const paso = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[
      e.key
    ];
    if (!paso) return;
    const [dx, dy] = [paso[0]! * PASO_FIGURA, paso[1]! * PASO_FIGURA];
    hecho(() =>
      onCambiar(
        e.shiftKey
          ? { w: ladoFigura(fig.w + dx), h: ladoFigura(fig.h + dy) }
          : { x: posicionFigura(fig.x + dx), y: posicionFigura(fig.y + dy) },
      ),
    );
  };

  const caja = comoCaja(f);
  const dibujo = (b: SlideBox): JSX.Element =>
    f.kind === 'image' ? (
      <ImagenCaja box={b} w={f.w} h={f.h} style={estiloContenido(b)} />
    ) : (
      <FormaSvg b={b} w={f.w} h={f.h} style={estiloContenido(b)} />
    );
  const letra: CSSProperties = {
    fontSize: `${f.size ?? LETRA_FIGURA}px`,
    fontWeight: f.bold ? 700 : 400,
    lineHeight: 1.3,
    color: tintaDe(f),
    textAlign: f.align ?? 'center',
    whiteSpace: 'pre-wrap',
    overflowWrap: 'anywhere',
  };
  const conSuCaja = (dentro: JSX.Element): JSX.Element => (
    <div
      class="absolute inset-0 flex flex-col overflow-hidden"
      style={{ padding: `${AIRE_FIGURA}px`, justifyContent: VERTICAL[f.valign ?? 'center'] }}
    >
      {dentro}
    </div>
  );
  const letrero = conTexto && f.text !== undefined && f.text !== '' && (
    <span class="pointer-events-none" style={{ ...letra, opacity: estiloContenido(caja).opacity }}>
      {f.text}
    </span>
  );

  return (
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- se mueve con las flechas
    <div
      ref={ref}
      role="group"
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- es lo que se elige y se mueve
      tabIndex={0}
      aria-label={rotuloFigura(t, fig)}
      data-figura={fig.id}
      class={`sytue-focus-ring absolute z-10 select-none ${fija ? '' : 'cursor-move'}`}
      style={{
        left: `${f.x}px`,
        top: `${f.y}px`,
        width: `${f.w}px`,
        height: `${f.h}px`,
        touchAction: elegida ? 'none' : undefined,
        outline: elegida ? `1px solid ${ACCENT}` : undefined,
        ...estiloGiro(f),
      }}
      onFocus={() => {
        if (!elegida) props.onElegir();
      }}
      onKeyDown={onKeyDown}
      onDblClick={() => {
        if (conTexto && !fija) setEscribe(true);
      }}
      {...(escribe ? {} : asa('mover'))}
    >
      {dibujo(caja)}
      <Reflejo v={f.reflect}>
        {dibujo(sinHalos(caja))}
        {letrero && conSuCaja(letrero)}
      </Reflejo>
      {escribe && conTexto
        ? conSuCaja(
            <Escribir
              texto={fig.text ?? ''}
              rotulo={t('drawing.prop.text')}
              estilo={letra}
              onHecho={(text) => {
                setEscribe(false);
                if (text !== (fig.text ?? '')) onCambiar({ text });
              }}
              onSalir={() => ref.current?.focus({ preventScroll: true })}
            />,
          )
        : letrero && conSuCaja(letrero)}
      {elegida && !fija && !escribe && (
        <>
          <div
            class="sytue-slide-handle absolute -right-[5px] -bottom-[5px] h-2.5 w-2.5 cursor-nwse-resize rounded-[2px]"
            style={{ background: 'var(--editor-page-bg)', border: `1.5px solid ${ACCENT}` }}
            title={t('slides.box.resize')}
            data-asa-tamano=""
            {...asa('tamano')}
          />
          <div
            aria-hidden="true"
            class="pointer-events-none absolute -top-4 left-1/2 h-4 w-px -translate-x-1/2"
            style={{ background: ACCENT }}
          />
          <div
            class="sytue-slide-handle absolute -top-6 left-1/2 h-2.5 w-2.5 -translate-x-1/2 cursor-grab rounded-full"
            style={{ background: 'var(--editor-page-bg)', border: `1.5px solid ${ACCENT}` }}
            title={t('slides.box.rotate')}
            data-asa-giro=""
            {...asa('girar')}
          />
          {f.kind === 'shape' && (
            <TiradoresForma
              b={comoCaja(f)}
              w={f.w}
              h={f.h}
              escala={zoom}
              onCambiar={(shape, fin) => {
                setVivo(fin ? null : { shape });
                if (fin) onCambiar({ shape });
              }}
            />
          )}
        </>
      )}
    </div>
  );
}

/** El texto de la forma mientras se escribe; Escape o salir de él lo guarda. */
function Escribir(props: {
  texto: string;
  rotulo: string;
  estilo: CSSProperties;
  onHecho: (texto: string) => void;
  onSalir: () => void;
}): JSX.Element {
  const ref = useRef<HTMLTextAreaElement>(null);
  const alto = (): void => {
    const el = ref.current;
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = `${el.scrollHeight}px`;
  };
  useEffect(() => {
    alto();
    ref.current?.focus();
    ref.current?.select();
  }, []);
  return (
    <textarea
      ref={ref}
      rows={1}
      aria-label={props.rotulo}
      class="max-h-full w-full shrink-0 resize-none border-0 bg-transparent p-0 outline-none"
      style={props.estilo}
      defaultValue={props.texto}
      maxLength={MAX_TEXTO_FIGURA}
      onInput={alto}
      onPointerDown={(e) => e.stopPropagation()}
      onBlur={(e) => props.onHecho(e.currentTarget.value)}
      onKeyDown={(e) => {
        e.stopPropagation(); // las flechas mueven el cursor, no la figura
        if (e.key === 'Escape') props.onSalir();
      }}
    />
  );
}

/** «Formato del objeto» de la figura elegida: el panel de Diapos, con los colores, el texto y
 *  el orden, que en Diapos están en otra barra. */
export function FiguraPanel(props: {
  fig: SheetFigure;
  onCambiar: (cambio: CambioFigura) => void;
  onOrden: (op: 'front' | 'back') => void;
  onQuitar: () => void;
  onReemplazar: (fichero: File) => void;
}): JSX.Element {
  const { fig, onCambiar } = props;
  const t = useT();
  const recortar = (crop: ImageCrop): void => {
    const img = new Image();
    img.onload = () => {
      const nat = { w: img.naturalWidth, h: img.naturalHeight };
      const { x, y, w, h, crop: c } = recortarCaja(comoCaja(fig), nat, crop, 100, 100);
      onCambiar({ x, y, w, h, crop: c });
    };
    img.src = fig.src ?? '';
  };
  const alinear = (['left', 'center', 'right'] as const).map(
    (a) =>
      ({
        a,
        icono: a === 'left' ? 'alignLeft' : a === 'right' ? 'alignRight' : 'alignCenter',
        rotulo: a === 'left' ? 'align.left' : a === 'right' ? 'align.right' : 'align.center',
      }) as const,
  );
  return (
    <ObjetoPanel
      box={comoCaja(fig)}
      conn={null}
      conEnlace
      // El texto de una forma tiene su propia alineación, aquí abajo.
      onChange={({ valign: _v, ...c }) => onCambiar(c)}
      onFlip={(eje) =>
        onCambiar(
          eje === 'h' ? { flipH: !fig.flipH || undefined } : { flipV: !fig.flipV || undefined },
        )
      }
      onCrop={recortar}
      onReplace={props.onReemplazar}
    >
      <span class="flex items-center gap-1">
        <button type="button" class={BTN} onClick={() => props.onOrden('front')}>
          {t('slides.order.front')}
        </button>
        <button type="button" class={BTN} onClick={() => props.onOrden('back')}>
          {t('slides.order.back')}
        </button>
        <button type="button" class={BTN} onClick={props.onQuitar}>
          <EditorIcon name="trash" size="md" /> {t('tile.delete')}
        </button>
      </span>
      {fig.kind === 'image' && (
        <CampoAlt
          box={comoCaja(fig)}
          onAlt={(_id, alt, guarda) => {
            if (guarda) onCambiar({ alt });
          }}
        />
      )}
      {fig.kind === 'shape' && (
        <>
          {!esLinea(fig) && (
            <>
              <CambiarForma forma={fig.shape} onCambiar={(shape) => onCambiar({ shape })} />
              <RibbonColorSwatch
                icon="rect"
                label={t('shape.fill')}
                color={fig.fill ?? SHAPE_FILL}
                palette={PALETA}
                onPick={(fill) => onCambiar({ fill })}
                degradados
              />
            </>
          )}
          <RibbonColorSwatch
            icon="line"
            label={t('shape.outline')}
            color={fig.stroke ?? SHAPE_STROKE}
            palette={PALETA}
            onPick={(stroke) => onCambiar({ stroke })}
          />
        </>
      )}
      {fig.kind === 'shape' && !esLinea(fig) && (
        <>
          <ColorField
            label={t('format.textColor')}
            value={tintaDe(fig)}
            onChange={(color) => onCambiar({ color })}
          />
          <Campo label={t('font.size')}>
            <Opciones
              valor={fig.size ?? LETRA_FIGURA}
              valores={LETRAS_FIGURA}
              rotulo={(v) => `${v} px`}
              onChange={(size) => onCambiar({ size })}
            />
          </Campo>
          <span class="flex items-center gap-1">
            <button
              type="button"
              class={BTN}
              aria-label={t('format.bold')}
              title={t('format.bold')}
              aria-pressed={fig.bold === true}
              onClick={() => onCambiar({ bold: fig.bold ? undefined : true })}
            >
              <EditorIcon name="bold" size="md" />
            </button>
            {alinear.map(({ a, icono, rotulo }) => (
              <button
                key={a}
                type="button"
                class={BTN}
                aria-label={t(rotulo)}
                title={t(rotulo)}
                aria-pressed={(fig.align ?? 'center') === a}
                onClick={() => onCambiar({ align: a === 'center' ? undefined : a })}
              >
                <EditorIcon name={icono} size="md" />
              </button>
            ))}
          </span>
          <Campo label={t('sheet.valign')}>
            <select
              class={CAMPO}
              value={fig.valign ?? 'middle'}
              onChange={(e) => {
                const v = e.currentTarget.value;
                onCambiar({ valign: v === 'top' || v === 'bottom' ? v : undefined });
              }}
            >
              <option value="top">{t('sheet.valign.top')}</option>
              <option value="middle">{t('sheet.valign.middle')}</option>
              <option value="bottom">{t('sheet.valign.bottom')}</option>
            </select>
          </Campo>
        </>
      )}
    </ObjetoPanel>
  );
}
