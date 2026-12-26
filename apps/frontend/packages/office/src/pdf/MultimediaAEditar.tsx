/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Poner un vídeo o un sonido en una página, moverlo, estirarlo, ponerle una portada y
 * quitarlo, con su herramienta: arrastrando fuera de los que hay se pone otro. Go:
 * apps/fyne/apps/certipdf/multimediaponer.go.
 */
import { cx } from '@sytue/ui';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { docsT } from '../i18n';
import { leerBase64 } from '../lib/base64';
import { rectEnSVG, type Contenido, type Multimedia, type Pagina } from './api';
import {
  BOTON_EN_PAGINA,
  esquinasDe,
  JuntoALaCaja,
  Tiradores,
  useCajaMovil,
  type Arrastre,
} from './cajaMovil';
import { estirar, mover, rectEnPDF, type Caja } from './comentarios';
import { TIPOS_DE_IMAGEN } from './objetosDePagina';
import { MAX_ADJUNTO_BYTES } from './Paneles';

type T = ReturnType<typeof docsT>;
type Rect = [number, number, number, number];

const TECLAS = 'pdf-multimedia-teclas';

export interface EdicionDeMultimedia {
  elegido: string | null;
  elegir: (id: string | null) => void;
  /** Pide el fichero y lo pone en esa caja de esa página (desde 0). */
  poner: (pagina: number, rect: Rect) => void;
  /** Sin decir dónde, para quien no puede dibujar: en el centro de la página que se mira. */
  ponerEnElCentro: () => void;
  mover: (id: string, rect: Rect) => Promise<boolean>;
  /** Pide la imagen de portada. */
  pedirPortada: (id: string) => void;
  quitar: (id: string) => void;
  /** Por donde se eligen los ficheros: quien monta la herramienta los pone en su sitio. */
  entradas: {
    fichero: { current: HTMLInputElement | null };
    portada: { current: HTMLInputElement | null };
  };
  onFichero: (f: File) => void;
  onPortada: (f: File) => void;
}

export function useEdicionDeMultimedia(p: {
  contenido: Contenido | null;
  paginaActual: number;
  aplicar: (cuerpo: Record<string, unknown>, mensaje: string) => Promise<boolean>;
  onError: (mensaje: string) => void;
  t: T;
}): EdicionDeMultimedia {
  const { contenido, aplicar, onError, t } = p;
  const [elegido, elegir] = useState<string | null>(null);
  const fichero = useRef<HTMLInputElement | null>(null);
  const portada = useRef<HTMLInputElement | null>(null);
  // Dónde va el que se está eligiendo: el fichero llega después, en su `onChange`.
  const donde = useRef<{ pagina: number; rect: Rect } | null>(null);
  const deQuien = useRef('');

  // El recién puesto queda elegido: es el último de su página.
  const recienPuesto = useRef<number | null>(null);
  useEffect(() => {
    const pagina = recienPuesto.current;
    recienPuesto.current = null;
    if (pagina === null) return;
    elegir((contenido?.multimedia ?? []).findLast((m) => m.pagina === pagina)?.id ?? null);
  }, [contenido]);

  const poner = (pagina: number, rect: Rect): void => {
    donde.current = { pagina, rect };
    fichero.current?.click();
  };
  const leer = async (f: File): Promise<string | null> => {
    try {
      return await leerBase64(f);
    } catch {
      onError(t('pdf.error.apply'));
      return null;
    }
  };
  return {
    elegido,
    elegir,
    poner,
    ponerEnElCentro: () => {
      const pag = contenido?.paginas[p.paginaActual - 1];
      if (!pag) return;
      const caja = { x: pag.ancho / 4, y: pag.alto / 3, ancho: pag.ancho / 2, alto: pag.alto / 3 };
      poner(pag.numero - 1, rectEnPDF(pag, caja));
    },
    mover: (id, rect) =>
      aplicar(
        { op: 'cambiar-multimedia', datos: rect, campos: { multimedia: id } },
        t('pdf.saved.objectChanged'),
      ),
    pedirPortada: (id) => {
      deQuien.current = id;
      portada.current?.click();
    },
    quitar: (id) =>
      void aplicar(
        { op: 'quitar-multimedia', campos: { multimedia: id } },
        t('pdf.saved.objectRemoved'),
      ).then((ok) => ok && elegir(null)),
    entradas: { fichero, portada },
    onFichero: (f) => {
      const en = donde.current;
      if (!en) return;
      if (f.size > MAX_ADJUNTO_BYTES) {
        onError(t('pdf.attachments.tooLarge', { name: f.name }));
        return;
      }
      void leer(f).then(async (adjunto) => {
        if (adjunto === null) return;
        recienPuesto.current = en.pagina;
        const hecho = await aplicar(
          {
            op: 'poner-multimedia',
            datos: en.rect,
            campos: { pagina: en.pagina + 1, nombre: f.name },
            adjunto,
          },
          t('pdf.saved.mediaAdded'),
        );
        if (!hecho) recienPuesto.current = null;
      });
    },
    onPortada: (f) =>
      void leer(f).then(async (b64) => {
        if (b64 === null) return;
        await aplicar(
          {
            op: 'cambiar-multimedia',
            campos: { multimedia: deQuien.current },
            imagen: `data:${f.type || 'image/x'};base64,${b64}`,
          },
          t('pdf.saved.objectChanged'),
        );
      }),
  };
}

/** Lo que dice qué se hace con la herramienta puesta, y deja añadir uno sin dibujar. */
export function FranjaDeMultimedia({
  edicion,
  trabajando,
  t,
}: {
  edicion: EdicionDeMultimedia;
  trabajando: boolean;
  t: T;
}) {
  const entrada = (
    ref: { current: HTMLInputElement | null },
    accept: string,
    alElegir: (f: File) => void,
  ) => (
    <input
      ref={ref}
      type="file"
      accept={accept}
      hidden
      tabIndex={-1}
      onChange={(e) => {
        const f = e.currentTarget.files?.[0];
        e.currentTarget.value = ''; // volver a elegir el MISMO fichero
        if (f) alElegir(f);
      }}
    />
  );
  return (
    <div
      role="status"
      class="sytue-no-print bg-bg-subtle text-text flex flex-wrap items-center justify-between gap-3 px-4 py-2 text-sm"
    >
      <span>{t('pdf.media.hint')}</span>
      <button
        type="button"
        disabled={trabajando}
        class="bg-primary sytue-focus-ring rounded-control px-3 py-1 text-xs font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
        onClick={edicion.ponerEnElCentro}
      >
        {t('insert.media')}…
      </button>
      {entrada(edicion.entradas.fichero, 'video/*,audio/*', edicion.onFichero)}
      {entrada(edicion.entradas.portada, TIPOS_DE_IMAGEN, edicion.onPortada)}
    </div>
  );
}

interface Props {
  pagina: Pagina;
  zoom: number;
  medios: Multimedia[];
  edicion: EdicionDeMultimedia;
  trabajando: boolean;
  t: T;
}

export function MultimediaAEditar(p: Props) {
  const { pagina, edicion, trabajando, t } = p;
  // Lo que pone un enlace o un botón no se cambia por su cuenta.
  const suyos = p.medios.filter((m) => !m.fijo);
  const visto = suyos.find((m) => m.id === edicion.elegido);
  return (
    <>
      <svg
        class="pointer-events-none absolute inset-0 z-10 h-full w-full"
        viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
        data-multimedia-a-editar
      >
        {suyos.map((m) => (
          <Medio key={m.id} {...p} medio={m} />
        ))}
      </svg>
      {visto && (
        <JuntoALaCaja
          pagina={pagina}
          zoom={p.zoom}
          caja={rectEnSVG(pagina, visto.rect)}
          barra={visto.nombre}
        >
          <p id={TECLAS} class="sr-only">
            {t('pdf.comment.keys')}
          </p>
          <button
            type="button"
            disabled={trabajando}
            class={BOTON_EN_PAGINA}
            onClick={() => edicion.pedirPortada(visto.id)}
          >
            {t('pdf.media.poster')}
          </button>
          <button
            type="button"
            disabled={trabajando}
            class={cx(BOTON_EN_PAGINA, 'text-danger-text')}
            onClick={() => edicion.quitar(visto.id)}
          >
            {t('pdf.attachments.remove')}
          </button>
        </JuntoALaCaja>
      )}
    </>
  );
}

function Medio(p: Props & { medio: Multimedia }) {
  const { pagina, zoom, medio, edicion, trabajando } = p;
  const elegido = edicion.elegido === medio.id;
  const caja = rectEnSVG(pagina, medio.rect);
  const marco = useRef<SVGGElement>(null);
  // Recién puesto, o vuelto a cargar: el teclado sigue en él.
  useEffect(() => {
    if (elegido) marco.current?.focus({ preventScroll: true });
  }, [elegido]);
  const con = (x: Arrastre | null): Caja =>
    !x
      ? caja
      : x.tirador >= 0
        ? estirar(caja, x.tirador, x.dx, x.dy)
        : mover(pagina, caja, x.dx, x.dy);
  const { arrastre, agarre, conFlechas } = useCajaMovil({
    zoom,
    elegido,
    quieto: trabajando,
    seEstira: true,
    seAjusta: { pagina: pagina.numero, entero: esquinasDe(caja), tiradores: esquinasDe(caja) },
    onElegir: () => edicion.elegir(medio.id),
    onSoltar: (x) => edicion.mover(medio.id, rectEnPDF(pagina, con(x))),
  });
  const alPulsar = (e: KeyboardEvent): void => {
    if (conFlechas(e)) {
      // Ya se ha movido.
    } else if ((e.key === 'Enter' || e.key === ' ') && !elegido) {
      edicion.elegir(medio.id);
    } else if ((e.key === 'Delete' || e.key === 'Backspace') && elegido && !trabajando) {
      edicion.quitar(medio.id);
    } else if (e.key === 'Escape' && elegido) {
      edicion.elegir(null);
    } else return;
    e.preventDefault();
    e.stopPropagation(); // las flechas pasarían de página
  };
  const q = con(arrastre);
  return (
    <g
      ref={marco}
      role="button"
      // En minúsculas: en un SVG el atributo se escribe tal cual, y `tabIndex` no existe.
      tabindex={0}
      aria-label={medio.texto ?? medio.nombre}
      aria-pressed={elegido}
      aria-describedby={elegido ? TECLAS : undefined}
      class="sytue-focus-ring-inner outline-none"
      onKeyDown={alPulsar}
      data-medio-puesto={medio.id}
      data-se-elige
    >
      <title>{medio.nombre}</title>
      <rect
        x={q.x}
        y={q.y}
        width={q.ancho}
        height={q.alto}
        fill="var(--color-accent)"
        fill-opacity={elegido ? 0 : 0.08}
        stroke="var(--color-accent)"
        stroke-width={(elegido ? 1.6 : 0.8) / zoom}
        stroke-dasharray={elegido ? `${4 / zoom} ${3 / zoom}` : undefined}
        pointer-events="all"
        {...agarre(-1)}
        style={{ cursor: elegido ? 'move' : 'pointer', touchAction: elegido ? 'none' : undefined }}
      />
      {elegido && !trabajando && (
        <Tiradores puntos={esquinasDe(q)} zoom={zoom} esquinas agarre={agarre} />
      )}
    </g>
  );
}
