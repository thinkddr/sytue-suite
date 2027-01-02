/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El dibujo de una forma y el de una imagen, en una caja de w × h px. Es el de Diapos y el
 * de las figuras de una hoja de Calcus: aquí no hay lienzo ni selección.
 */
import {
  bordesSuaves,
  defsDegradado,
  estiloReflejo,
  filtroDentro,
  filtroSuave,
  leerReflejo,
  pinturaDe,
} from '@sytue/escena';
import type { ComponentChildren, CSSProperties, JSX } from 'preact';
import { useState } from 'preact/hooks';
import type { ImageCrop } from '../images';
import { CONTENT_PALETTE } from '../ribbon/primitives';
import type { SlideBox } from '../types';
import { encuadre, grosorDe, grosorDeSerie, margenDeTrazo, rayasDe, recorteDe } from './estilo';
import {
  cylinderBodyPath,
  cylinderDims,
  cylinderSeamPath,
  polygonAttr,
  polygonPoints,
  trazadoDeForma,
} from './shapes';
import { altDe } from './textoAlt';

/** Relleno/borde por defecto de las formas (slate y tinta de CONTENT_PALETTE:
 * sobrios y con contraste AA sobre el folio blanco). */
export const SHAPE_FILL = CONTENT_PALETTE[1];
export const SHAPE_STROKE = CONTENT_PALETTE[0];
/** Paleta de relleno: la de contenido con «sin relleno» en vez de blanco puro. */
export const SHAPE_FILL_PALETTE = CONTENT_PALETTE.map((c) => (c === '#FFFFFF' ? 'transparent' : c));

/** Lo que hace falta de la caja: las figuras de una hoja llevan los mismos campos. */
type Aspecto = Pick<
  SlideBox,
  | 'src'
  | 'alt'
  | 'decorative'
  | 'crop'
  | 'shape'
  | 'fill'
  | 'stroke'
  | 'strokeWidth'
  | 'dash'
  | 'soft'
  | 'inner'
  | 'bevel'
  | 'startArrow'
>;

/** Lo que mide cada imagen ya cargada: para recortarla hay que saberlo, y una imagen
 *  incrustada se pinta en varios sitios (escenario, miniatura, presentación). */
const medidasDeImagen = new Map<string, { w: number; h: number }>();
const MEDIDAS_MAX = 60;

function recordarMedidas(src: string, w: number, h: number): void {
  if (medidasDeImagen.size >= MEDIDAS_MAX) medidasDeImagen.clear();
  medidasDeImagen.set(src, { w, h });
}

/** Una imagen con recorte: una ventana del tamaño de lo que se ve y, dentro, la imagen
 *  entera desplazada. El original no se toca. */
function ImagenRecortada({
  box,
  crop,
  w: ancho,
  h: alto,
  style,
}: {
  box: Aspecto;
  crop: ImageCrop;
  w: number;
  h: number;
  style: CSSProperties;
}): JSX.Element {
  const src = box.src ?? '';
  const [nat, setNat] = useState(() => medidasDeImagen.get(src) ?? null);
  const e = encuadre(nat ?? { w: 1, h: 1 }, { w: ancho, h: alto }, crop);
  return (
    <div class="pointer-events-none relative h-full w-full" style={style}>
      <div
        class="absolute overflow-hidden"
        style={{
          left: `${e.ventana.x}px`,
          top: `${e.ventana.y}px`,
          width: `${e.ventana.w}px`,
          height: `${e.ventana.h}px`,
          // Hasta saber cuánto mide no se pinta: saldría un instante deformada.
          ...(nat ? {} : { visibility: 'hidden' }),
        }}
      >
        <img
          src={src}
          alt={altDe(box)}
          draggable={false}
          class="absolute max-w-none select-none"
          style={{
            left: `${e.imagen.x}px`,
            top: `${e.imagen.y}px`,
            width: `${e.imagen.w}px`,
            height: `${e.imagen.h}px`,
          }}
          onLoad={(ev) => {
            const { naturalWidth: w, naturalHeight: h } = ev.currentTarget;
            if (w <= 0 || h <= 0) return;
            recordarMedidas(src, w, h);
            setNat({ w, h });
          }}
        />
      </div>
    </div>
  );
}

/** Los filtros de los bordes suaves, la sombra interior y el bisel, donde se usan. */
function Filtros({ b }: { b: Aspecto }): JSX.Element | null {
  const r = bordesSuaves(b.soft);
  const filtros = filtroDentro(b.inner, b.bevel) + (r === undefined ? '' : filtroSuave(r));
  if (filtros === '') return null;
  return (
    <svg
      aria-hidden="true"
      class="absolute h-0 w-0"
      dangerouslySetInnerHTML={{ __html: filtros }}
    />
  );
}

/** El reflejo de una imagen o de una forma, debajo de ella: lo que se le pase para pintarla otra vez. */
export function Reflejo({ v, children }: { v: unknown; children: ComponentChildren }): JSX.Element {
  const r = leerReflejo(v);
  if (!r) return <></>;
  return (
    <div
      aria-hidden="true"
      data-reflejo=""
      class="pointer-events-none absolute left-0 h-full w-full"
      style={estiloReflejo(r)}
    >
      {children}
    </div>
  );
}

/** La caja tal y como se ve en su reflejo: sin la sombra, sin el resplandor y sin el suyo. */
export function sinHalos(b: SlideBox): SlideBox {
  const { shadow: _s, glow: _g, reflect: _r, ...resto } = b;
  return resto;
}

/** Una imagen con su recorte, si lo lleva: entera y centrada en la caja. */
export function ImagenCaja(props: {
  box: Aspecto;
  w: number;
  h: number;
  style: CSSProperties;
}): JSX.Element {
  const { box, style } = props;
  const crop = recorteDe(box);
  // La clave por origen rehace la imagen al reemplazarla: sus medidas son otras.
  const suave = <Filtros b={box} />;
  if (crop)
    return (
      <>
        {suave}
        <ImagenRecortada key={box.src} {...props} crop={crop} />
      </>
    );
  return (
    <>
      {suave}
      <img
        src={box.src ?? ''}
        alt={altDe(box)}
        draggable={false}
        class="pointer-events-none h-full w-full object-contain select-none"
        style={style}
      />
    </>
  );
}

/** Una forma como SVG en px (el viewBox iguala el tamaño real de la caja a
 *  escala 1): trazos uniformes sin distorsión. Un relleno degradado lleva delante su definición. Un borde más grueso
 *  que el de serie mete el dibujo hacia dentro para no salirse de la caja. */
export function FormaSvg({
  b,
  w,
  h,
  style,
}: {
  b: Aspecto;
  w: number;
  h: number;
  style: CSSProperties;
}): JSX.Element {
  const grosor = grosorDe(b.strokeWidth, grosorDeSerie(b.shape));
  const e = margenDeTrazo(grosor);
  const trazo = {
    stroke: b.stroke ?? SHAPE_STROKE,
    'stroke-width': grosor,
    'stroke-dasharray': rayasDe(b.dash, grosor),
  };
  const fill = pinturaDe(b.fill ?? SHAPE_FILL);
  const defs = defsDegradado(b.fill);
  const dibujo = (): JSX.Element => {
    if (b.shape === 'line' || b.shape === 'arrow') {
      const x0 = Math.max(2, grosor / 2);
      // Un extremo redondeado se comería los huecos de un trazo discontinuo.
      const cabo = b.dash ? 'butt' : 'round';
      const k = Math.max(1, grosor / 3);
      /** Una punta: su vértice en `x`, abierta hacia `dir`. */
      const punta = (x: number, dir: 1 | -1): JSX.Element => (
        <path
          d={`M${x + dir * 12 * k} ${h / 2 - 7 * k} L${x} ${h / 2} L${x + dir * 12 * k} ${h / 2 + 7 * k}`}
          fill="none"
          stroke={trazo.stroke}
          stroke-width={grosor}
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      );
      return (
        <>
          <line x1={x0} y1={h / 2} x2={w - x0} y2={h / 2} {...trazo} stroke-linecap={cabo} />
          {b.shape === 'arrow' && punta(w - x0, -1)}
          {b.startArrow === true && punta(x0, 1)}
        </>
      );
    }
    const iw = Math.max(1, w - 2 * e);
    const ih = Math.max(1, h - 2 * e);
    if (b.shape === 'ellipse')
      return (
        <ellipse
          cx={w / 2}
          cy={h / 2}
          rx={Math.max(1, iw / 2 - 1)}
          ry={Math.max(1, ih / 2 - 1)}
          fill={fill}
          {...trazo}
        />
      );
    const cyl = cylinderDims(iw, ih);
    const trazados =
      b.shape === 'cylinder'
        ? { cuerpo: cylinderBodyPath(cyl), lineas: cylinderSeamPath(cyl) }
        : trazadoDeForma(b.shape ?? 'rect', iw, ih);
    if (trazados)
      return (
        <g transform={e > 0 ? `translate(${e} ${e})` : undefined}>
          {trazados.cuerpo !== '' && (
            <path d={trazados.cuerpo} fill={fill} {...trazo} stroke-linejoin="round" />
          )}
          {trazados.lineas !== '' && (
            <path
              d={trazados.lineas}
              fill="none"
              {...trazo}
              stroke-linejoin="round"
              stroke-linecap={b.dash ? 'butt' : 'round'}
            />
          )}
        </g>
      );
    // Triángulo, rombo, pentágono, hexágono, estrella y bocadillo: sus vértices.
    const poly = polygonPoints(b.shape ?? 'rect', iw, ih).map(([x, y]): [number, number] => [
      x + e,
      y + e,
    ]);
    if (poly.length > 0)
      return <polygon points={polygonAttr(poly)} fill={fill} {...trazo} stroke-linejoin="round" />;
    return (
      <rect
        x={1 + e}
        y={1 + e}
        width={Math.max(1, iw - 2)}
        height={Math.max(1, ih - 2)}
        fill={fill}
        {...trazo}
      />
    );
  };
  // Sin describir es un adorno: su texto, si lo lleva, va aparte.
  const alt = altDe(b);
  return (
    <>
      <Filtros b={b} />
      <svg
        class="pointer-events-none h-full w-full"
        viewBox={`0 0 ${w} ${h}`}
        preserveAspectRatio="none"
        {...(alt === '' ? { 'aria-hidden': 'true' as const } : { role: 'img', 'aria-label': alt })}
        style={style}
      >
        {defs !== '' && <g dangerouslySetInnerHTML={{ __html: defs }} />}
        {dibujo()}
      </svg>
    </>
  );
}
