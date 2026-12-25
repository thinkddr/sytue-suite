/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se mueve y se estira sobre la página, con la mano o con las flechas: un comentario,
 * un campo de formulario, una imagen o una forma. Quien lo usa dice cómo queda y lo guarda al
 * soltarlo.
 */
import {
  cx,
  FILA_UNICA_EN_MOVIL,
  mascaraScrollX,
  usePointerDrag,
  useScrollRestante,
} from '@sytue/ui';
import type { ComponentChildren } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { Pagina } from './api';
import type { Caja } from './comentarios';
import type { DocsT } from '../i18n';
import { useVista } from './vista';

/** Lo que se está arrastrando: -1, el objeto entero; si no, ese tirador. */
export interface Arrastre {
  tirador: number;
  dx: number;
  dy: number;
}

const FLECHAS: Record<string, [number, number]> = {
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
};

/** Dónde está cada tirador; nulo, el que no se puede coger. */
type Puntos = ([number, number] | null)[];

export function useCajaMovil(p: {
  zoom: number;
  elegido: boolean;
  /** No se deja mover, ni con la mano ni con el teclado. */
  quieto: boolean;
  /** Se estira por las esquinas. */
  seEstira: boolean;
  /** Los puntos que caen en las guías y en la cuadrícula al arrastrarlo: los suyos si va
   * entero y, si no, el del tirador. */
  seAjusta?: { pagina: number; entero: [number, number][]; tiradores: Puntos };
  onElegir: () => void;
  /** Guardar lo arrastrado; hasta que termina se ve donde se soltó. */
  onSoltar: (x: Arrastre) => Promise<unknown>;
  /** Se ha soltado sin moverlo. */
  onClic?: () => void;
}) {
  const vista = useVista();
  const [arrastre, setArrastre] = useState<Arrastre | null>(null);
  const ultimo = useRef<Arrastre | null>(null);
  const reloj = useRef<ReturnType<typeof setTimeout> | null>(null);
  const teclado = useRef(false);
  const llevar = (x: Arrastre | null) => {
    ultimo.current = x;
    setArrastre(x);
  };
  const guardar = () => {
    if (reloj.current) clearTimeout(reloj.current);
    reloj.current = null;
    const x = ultimo.current;
    // Un clic mueve algún punto sin querer: por debajo de dos no es arrastrar.
    if (!x || (Math.abs(x.dx) < 2 && Math.abs(x.dy) < 2 && !teclado.current)) {
      llevar(null);
      p.onClic?.();
      return;
    }
    teclado.current = false;
    void p.onSoltar(x).then(() => llevar(null));
  };
  const guardarRef = useRef(guardar);
  guardarRef.current = guardar;
  // Lo movido con las flechas y aún sin guardar no se pierde al elegir otro.
  useEffect(
    () => () => {
      if (reloj.current) guardarRef.current();
    },
    [],
  );

  const conIman = (tirador: number, dx: number, dy: number): Arrastre => {
    const { pagina = 0, entero = [], tiradores = [] } = p.seAjusta ?? {};
    const puntos = tirador < 0 ? entero : [tiradores[tirador]].filter((q) => !!q);
    const [ix, iy] = vista?.iman(
      pagina,
      p.zoom,
      puntos.map(([x, y]) => [x + dx, y + dy]),
    ) ?? [0, 0];
    return { tirador, dx: dx + ix, dy: dy + iy };
  };
  const gesto = usePointerDrag<number>({
    escala: p.zoom,
    onMove: (m) => llevar(conIman(m.data, m.dxRaw, m.dyRaw)),
    onEnd: guardar,
    onCancel: () => llevar(null),
  });
  const coger = (tirador: number) => (ev: PointerEvent) => {
    ev.stopPropagation();
    if (!p.elegido) p.onElegir();
    // Con el dedo, el primer toque lo elige: arrastrar desplaza el documento.
    if (p.quieto || (!p.elegido && ev.pointerType === 'touch')) return;
    gesto.iniciarArrastre(ev, tirador);
  };
  return {
    arrastre,
    /** Lo lleva desde ya, aunque no esté elegido todavía. */
    llevarDesde: (ev: PointerEvent) => gesto.iniciarArrastre(ev, -1),
    /** Los gestos de lo que se coge: `-1`, el objeto entero; si no, ese tirador. */
    agarre: (tirador: number) => ({
      onPointerDown: coger(tirador),
      onPointerMove: gesto.onPointerMove,
      onPointerUp: gesto.onPointerUp,
      onPointerCancel: gesto.onPointerCancel,
      onLostPointerCapture: gesto.onLostPointerCapture,
      // Lo mismo que `touch-action: none`, que Chromium no mira en lo de dentro de un SVG: con
      // el dedo se desplazaba el documento en lugar de moverse lo elegido.
      onTouchMove: (ev: TouchEvent) => {
        if (gesto.estaArrastrando()) ev.preventDefault();
      },
    }),
    /** Mueve o estira con una flecha; falso si la tecla no es para esto. */
    conFlechas: (e: KeyboardEvent): boolean => {
      const flecha = FLECHAS[e.key];
      if (!flecha || !p.elegido || p.quieto) return false;
      // Con Ctrl se estira desde la esquina de abajo a la derecha, y con Mayús va de diez.
      const tirador = (e.ctrlKey || e.metaKey) && p.seEstira ? 2 : -1;
      const paso = e.shiftKey ? 10 : 1;
      const x = ultimo.current?.tirador === tirador ? ultimo.current : { dx: 0, dy: 0 };
      teclado.current = true;
      llevar({ tirador, dx: x.dx + flecha[0] * paso, dy: x.dy + flecha[1] * paso });
      if (reloj.current) clearTimeout(reloj.current);
      reloj.current = setTimeout(() => guardarRef.current(), 700);
      return true;
    },
    /** Guarda ya lo movido con las flechas; falso si no había nada. */
    guardarYa: (): boolean => {
      if (!reloj.current) return false;
      guardarRef.current();
      return true;
    },
  };
}

/** Las esquinas de una caja, en el orden de `estirar`. */
export const esquinasDe = (c: Caja): [number, number][] => [
  [c.x, c.y],
  [c.x + c.ancho, c.y],
  [c.x + c.ancho, c.y + c.alto],
  [c.x, c.y + c.alto],
];

/** Los medios de los lados, detrás de las esquinas; donde no caben, ninguno. */
export const ladosDe = (c: Caja, zoom: number): [number, number][] => {
  if (Math.min(c.ancho, c.alto) * zoom < 36) return [];
  const [mx, my] = [c.x + c.ancho / 2, c.y + c.alto / 2];
  return [
    [mx, c.y],
    [c.x + c.ancho, my],
    [mx, c.y + c.alto],
    [c.x, my],
  ];
};

/** Tan fina que sus esquinas de un lado y del otro caen en el mismo sitio. */
export const esRaya = (c: Caja, zoom: number): boolean =>
  Math.min(c.ancho, c.alto) * zoom < 12 && Math.max(c.ancho, c.alto) * zoom >= 36;

/** De dónde se tira de una caja: las esquinas y, si caben, los lados; de una raya, las puntas. */
export const tiradoresDeCaja = (c: Caja, zoom: number): Puntos => {
  if (!esRaya(c, zoom)) return [...esquinasDe(c), ...ladosDe(c, zoom)];
  const [mx, my] = [c.x + c.ancho / 2, c.y + c.alto / 2];
  return c.ancho > c.alto
    ? [null, null, null, null, null, [c.x + c.ancho, my], null, [c.x, my]]
    : [null, null, null, null, [mx, c.y], null, [mx, c.y + c.alto]];
};

const CURSORES = [
  'nwse-resize',
  'nesw-resize',
  'nwse-resize',
  'nesw-resize',
  'ns-resize',
  'ew-resize',
];

/** De dónde se tira. */
export function Tiradores(p: {
  /** Cada uno en su puesto; donde no hay, nulo. */
  puntos: Puntos;
  zoom: number;
  /** Son las esquinas de una caja (y sus lados), y no los puntos de una línea. */
  esquinas: boolean;
  /** El cursor sobre los que no lo son. */
  cursor?: string;
  /** Lo que los rodea, que con el dedo no se acierta en ellos. Van debajo de lo que se pulsa. */
  alrededor?: boolean;
  agarre: ReturnType<typeof useCajaMovil>['agarre'];
}) {
  return (
    <>
      {p.puntos.map((punto, i) =>
        !punto ? null : p.alrededor ? (
          <circle
            key={i}
            cx={punto[0]}
            cy={punto[1]}
            r={22 / p.zoom}
            class="hidden pointer-coarse:inline"
            fill="none"
            pointer-events="all"
            {...p.agarre(i)}
            style={{ touchAction: 'none' }}
          />
        ) : (
          <circle
            key={i}
            cx={punto[0]}
            cy={punto[1]}
            r={5 / p.zoom}
            fill="var(--color-surface)"
            stroke="var(--color-accent)"
            stroke-width={1.5 / p.zoom}
            pointer-events="all"
            data-tirador={i}
            {...p.agarre(i)}
            style={{
              cursor: p.esquinas ? CURSORES[i < 6 ? i : i - 2] : (p.cursor ?? 'crosshair'),
              touchAction: 'none',
            }}
          />
        ),
      )}
    </>
  );
}

/**
 * Lo que se le puede hacer a lo elegido, junto a ello: encima o, si no cabe, debajo. De algo
 * alto ese extremo puede no verse, así que se queda a la vista mientras se vea lo elegido.
 * Con «Elegir varios» va al pie de lo que se ve: ahí junto taparía los siguientes.
 */
export function JuntoALaCaja(p: {
  pagina: Pagina;
  zoom: number;
  caja: Caja;
  /** El nombre de la barra; sin él no lo es (dentro se está escribiendo). */
  barra?: string | undefined;
  /** Es alto: va siempre debajo, que hacia arriba se saldría de lo que se puede desplazar. */
  debajo?: boolean;
  /** Tiene muchos botones: en el móvil van en una sola fila que se desplaza de lado. */
  enFila?: boolean;
  children: ComponentChildren;
}) {
  const c = p.caja;
  const alPie = useVista()?.varios === true && p.barra !== undefined;
  const { ref: barra, queda, antes } = useScrollRestante<HTMLDivElement>();
  const [mide, setMide] = useState(36);
  useLayoutEffect(() => setMide(barra.current?.offsetHeight || 36), [p.children, barra]);
  const abajo = p.debajo || c.y * p.zoom < mide + 8;
  const alto = !p.debajo && c.alto * p.zoom > 3 * mide;
  const pegada = alto || alPie;
  const hueco = (mide + 8) / p.zoom;
  const desde = abajo ? c.y : c.y - hueco;
  const hasta = abajo ? Math.min(c.y + c.alto + hueco, p.pagina.alto) : c.y + c.alto;
  const tanto = (v: number) => `${(v / p.pagina.alto) * 100}%`;
  return (
    // El hueco de la izquierda encoge si la barra no cabe a su derecha: nunca se sale de la
    // página, que obligaría a desplazarla de lado para llegar a los últimos botones.
    <div
      class={cx(
        'pointer-events-none absolute inset-x-0 z-20 flex',
        pegada && (abajo || alPie ? 'items-end' : 'items-start'),
      )}
      style={
        alPie
          ? // Al final de la página baja de ella, que también ahí hay cosas.
            { top: 0, height: `calc(100% + ${mide + 8}px)` }
          : alto
            ? { top: tanto(desde), height: tanto(hasta - desde) }
            : {
                top: tanto(abajo ? c.y + c.alto : c.y),
                transform: abajo ? 'translateY(8px)' : 'translateY(calc(-100% - 8px))',
              }
      }
    >
      <span
        class="min-w-0"
        style={{ flex: alPie ? '0 0 0' : `0 1 ${(Math.max(0, c.x) / p.pagina.ancho) * 100}%` }}
        aria-hidden="true"
      />
      <div
        ref={barra}
        role={p.barra === undefined ? undefined : 'toolbar'}
        aria-label={p.barra}
        data-opciones-en-pagina
        data-scroll-x={p.enFila}
        class={cx(
          'border-border bg-surface pointer-events-auto flex w-max shrink-0 flex-wrap items-center gap-1 rounded-lg border p-1 shadow-lg',
          p.enFila && [FILA_UNICA_EN_MOVIL, mascaraScrollX(antes, queda)],
          pegada && 'sticky inset-y-2',
          // Al pie, tampoco se va por un lado con la página ampliada.
          alPie ? 'inset-x-2 max-w-[min(100%,calc(100vw-1rem))]' : 'max-w-full',
        )}
        onPointerDown={(e) => e.stopPropagation()}
      >
        {p.children}
      </div>
    </div>
  );
}

/** Un botón de esa barra. */
export const BOTON_EN_PAGINA =
  'sytue-focus-ring rounded px-2 py-1 text-xs hover:bg-bg-subtle disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]';

/** Con el dedo no hay Mayús: puesto, cada toque suma o quita. Con ratón no se ve. */
export function ElegirVarios({ t }: { t: DocsT }) {
  const vista = useVista();
  const puesto = vista?.varios === true;
  return (
    <button
      type="button"
      aria-pressed={puesto}
      class={cx(
        BOTON_EN_PAGINA,
        'hidden shrink-0 pointer-coarse:inline-block',
        puesto && 'bg-selected',
      )}
      onClick={() => vista?.setVarios(!puesto)}
    >
      {t('pdf.select.many')}
    </button>
  );
}

/** Una casilla de esa barra. */
export const CAMPO_EN_PAGINA =
  'border-border bg-surface text-text sytue-focus-ring rounded border px-1 py-0.5 text-xs disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]';

/** Un número de lo elegido, que se guarda al salir de su casilla o con Intro. */
export function NumeroEnPagina(p: {
  /** Vacío si no es el mismo en todo. */
  valor: string;
  rotulo: string;
  min: number;
  max: number;
  /** Lo que suben y bajan sus flechas; sin decirlo, de uno en uno. */
  paso?: number;
  quieto: boolean;
  onNumero: (v: number) => void;
  onEscape?: () => void;
}) {
  // Lo que se lleva escrito: la capa se repinta al mover el puntero y volvería a poner el de antes.
  const [escrito, setEscrito] = useState<string | null>(null);
  return (
    <input
      type="number"
      min={p.min}
      max={p.max}
      step={p.paso ?? 'any'}
      // Desactivada perdería el foco cada vez que se guarda.
      readOnly={p.quieto}
      aria-disabled={p.quieto}
      value={escrito ?? p.valor}
      title={p.rotulo}
      aria-label={p.rotulo}
      class={cx(CAMPO_EN_PAGINA, 'w-14 shrink-0 tabular-nums aria-disabled:opacity-40')}
      onInput={(e) => setEscrito(e.currentTarget.value)}
      onChange={(e) => {
        const v = Number(e.currentTarget.value);
        setEscrito(null);
        if (v >= p.min && v <= p.max) p.onNumero(v);
      }}
      onKeyDown={(e) => {
        if (e.key === 'Escape') p.onEscape?.();
      }}
      data-sin-guardar={escrito === null ? undefined : ''}
    />
  );
}

/**
 * Lo escrito en una casilla se perdería al elegir otra cosa, porque se va con su barra: el
 * clic que lo haría lo guarda y nada más, como con lo movido con las flechas.
 */
export function guardarCasilla(e: PointerEvent) {
  const campo = document.activeElement;
  if (
    !(campo instanceof HTMLInputElement) ||
    campo.dataset.sinGuardar === undefined ||
    campo.closest('[data-opciones-en-pagina]')?.contains(e.target as Node)
  )
    return;
  e.preventDefault();
  e.stopPropagation();
  campo.blur();
}

/** El color de lo elegido. Si no es uno, no se enseña ninguno. */
export function ColorEnPagina(p: {
  /** `#rrggbb`; `no` si no lleva, y sin definir si no es el mismo en todo. */
  color: string | undefined;
  rotulo: string;
  /** Lo que se dice en lugar del color cuando no hay uno. */
  sinUno: string;
  quieto: boolean;
  onColor: (color: string) => void;
}) {
  const uno = p.color?.startsWith('#') ? p.color : null;
  const nombre = uno ? p.rotulo : `${p.rotulo}: ${p.sinUno}`;
  return (
    <span class="relative inline-flex shrink-0">
      <input
        type="color"
        disabled={p.quieto}
        // Un `input` de color siempre tiene uno, y elegir el que ya tiene no avisa: sin
        // ninguno que enseñar, uno que nadie va a elegir.
        value={uno ?? '#fffffe'}
        title={nombre}
        aria-label={nombre}
        class="sytue-focus-ring border-border h-7 w-9 cursor-pointer rounded-md border bg-transparent p-0.5 disabled:opacity-40 pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]"
        // Al soltarlo: cada color por el que se pasa sería un guardado.
        onChange={(e) => p.onColor(e.currentTarget.value)}
      />
      {!uno && (
        <svg
          class="text-text-muted bg-surface pointer-events-none absolute inset-1 h-[calc(100%-0.5rem)] w-[calc(100%-0.5rem)]"
          viewBox="0 0 20 12"
          preserveAspectRatio="none"
          aria-hidden="true"
          data-sin-color={p.color ?? 'varios'}
        >
          <path
            d={p.color === 'no' ? 'M0 12 20 0' : 'M4 6h12'}
            stroke="currentColor"
            stroke-width="1.5"
            vector-effect="non-scaling-stroke"
          />
        </svg>
      )}
    </span>
  );
}
