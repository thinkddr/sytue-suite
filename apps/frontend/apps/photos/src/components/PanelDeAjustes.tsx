/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de editar una foto: filtros, deslizadores, enderezar, recorte, giro y espejo,
 * con su deshacer y rehacer. Los comparten el editor de la galería (`Editor`) y el de una
 * foto cifrada (`EditorCifrado`): la receta es la misma, solo cambia quién la aplica.
 */
import type { ComponentChildren, JSX, RefObject } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { Button, cx, Icon, IconButton, usePointerDrag } from '@sytue/ui';
import {
  conFiltro,
  conGrados,
  conValor,
  deshacer,
  DESLIZADORES,
  editar,
  FILTROS,
  filtroDe,
  girada,
  gradosDe,
  historialDe,
  rehacer,
  restablecer,
  valorDe,
  type Historial,
} from '../editor/ajustes.js';
import { conProporcion, PROPORCIONES } from '../editor/proporcion.js';
import { RANGOS, recetaVacia, type Paso, type Receta } from '../editor/receta.js';
import type { useT } from '../i18n/index.js';

type T = ReturnType<typeof useT>;

/** Rótulo de cada proporción; el texto es el mismo en todos los idiomas. */
const ETIQUETA_PROPORCION: Record<string, string> = {
  '1': '1:1',
  [String(4 / 3)]: '4:3',
  [String(3 / 2)]: '3:2',
  [String(16 / 9)]: '16:9',
};
const ETIQUETA = {
  exposicion: 'editor.exposure',
  contraste: 'editor.contrast',
  saturacion: 'editor.saturation',
  temperatura: 'editor.temperature',
} as const;

/** La receta que se edita, con su deshacer y su rehacer. */
export function useHistorial() {
  const [h, setH] = useState<Historial>(() => historialDe(recetaVacia()));
  return {
    receta: h.receta,
    rehacible: h.deshechos.length > 0,
    /** Empieza de nuevo con una receta (la guardada). */
    abrir: useCallback((r: Receta) => setH(historialDe(r)), []),
    cambiar: useCallback(
      (como: (r: Receta) => Receta) => setH((x) => editar(x, como(x.receta))),
      [],
    ),
    deshacer: useCallback(() => setH(deshacer), []),
    rehacer: useCallback(() => setH(rehacer), []),
    restablecer: useCallback(() => setH(restablecer), []),
  };
}
export type HistorialVivo = ReturnType<typeof useHistorial>;

/**
 * Los atajos de siempre, sin robar nada a los campos de texto. Un deslizador también es un
 * `<input>`, pero no escribe: con él enfocado Ctrl+Z sigue siendo deshacer.
 */
export function useAtajosDeEdicion(
  h: HistorialVivo,
  recorte: RecorteVivo,
  otros: { guardar: () => void; comparar?: () => void },
): void {
  const alPulsar = useRef<(e: KeyboardEvent) => void>(() => undefined);
  alPulsar.current = (e) => {
    const donde = e.target instanceof Element ? e.target : null;
    if (donde?.closest('input:not([type="range"]), textarea, select')) return;
    const mod = e.ctrlKey || e.metaKey;
    const tecla = e.key.toLowerCase();
    if (mod && tecla === 'z') {
      e.preventDefault();
      if (e.shiftKey) h.rehacer();
      else h.deshacer();
    } else if (mod && tecla === 'y') {
      e.preventDefault();
      h.rehacer();
    } else if (mod && tecla === 's') {
      e.preventDefault();
      otros.guardar();
    } else if (!mod && tecla === 'r') h.cambiar(girada);
    else if (!mod && tecla === 'c') recorte.alternar();
    else if (!mod && tecla === '\\') otros.comparar?.();
    else if (tecla === 'escape' && recorte.recortando) {
      // En un diálogo, Escape lo cerraría con la edición dentro: primero suelta el recorte.
      e.preventDefault();
      e.stopPropagation();
      recorte.cancelar();
    }
  };
  useEffect(() => {
    const oir = (e: KeyboardEvent) => alPulsar.current(e);
    // En captura: antes que el Escape del diálogo que lo contenga.
    window.addEventListener('keydown', oir, true);
    return () => window.removeEventListener('keydown', oir, true);
  }, []);
}

interface MarcoRecorte {
  x: number;
  y: number;
  w: number;
  h: number;
}

/**
 * El recorte por arrastre sobre `lienzo`. El marco se guarda en FRACCIONES del lienzo
 * (0..1), que es lo que la receta espera y lo que sobrevive a cualquier tamaño de pantalla.
 */
export function useRecorte(
  lienzo: RefObject<HTMLElement | null>,
  cambiar: (como: (r: Receta) => Receta) => void,
) {
  const [recortando, setRecortando] = useState(false);
  const [marco, setMarco] = useState<MarcoRecorte | null>(null);
  // Proporción fija del recorte (null = libre). Se conserva entre recortes.
  const [proporcion, setProporcion] = useState<number | null>(null);
  const origen = useRef<{ x: number; y: number } | null>(null);
  const medidas = useRef<{ ancho: number; alto: number }>({ ancho: 0, alto: 0 });
  const fraccion = (e: PointerEvent) => {
    const r = lienzo.current!.getBoundingClientRect();
    medidas.current = { ancho: r.width, alto: r.height };
    return {
      x: Math.min(1, Math.max(0, (e.clientX - r.left) / r.width)),
      y: Math.min(1, Math.max(0, (e.clientY - r.top) / r.height)),
    };
  };
  const mover = (e: PointerEvent) => {
    if (!recortando || !origen.current) return;
    const p = fraccion(e);
    const bruto = {
      x: Math.min(origen.current.x, p.x),
      y: Math.min(origen.current.y, p.y),
      w: Math.abs(p.x - origen.current.x),
      h: Math.abs(p.y - origen.current.y),
    };
    setMarco(
      proporcion === null
        ? bruto
        : conProporcion(bruto, proporcion, medidas.current, origen.current),
    );
  };
  const gesto = usePointerDrag<typeof marco>({
    onMove: (_, e) => mover(e),
    onEnd: () => {
      origen.current = null;
    },
    onCancel: (anterior) => {
      origen.current = null;
      setMarco(anterior);
    },
  });
  const cancelar = () => {
    setMarco(null);
    setRecortando(false);
  };
  return {
    recortando,
    marco,
    proporcion,
    alternar: () => {
      setRecortando((v) => !v);
      setMarco(null);
    },
    cancelar,
    elegirProporcion: (p: number | null) => {
      setProporcion(p);
      if (p !== null && marco && origen.current === null)
        setMarco(conProporcion(marco, p, medidas.current, { x: marco.x, y: marco.y }));
    },
    aplicar: () => {
      if (marco && marco.w > 0.01 && marco.h > 0.01) {
        const params = { x: marco.x, y: marco.y, ancho: marco.w, alto: marco.h };
        cambiar((r) => ({ ...r, pasos: [...r.pasos, { tipo: 'recorte', params }] }));
      }
      cancelar();
    },
    /** Los manejadores de lo que envuelve al lienzo. */
    gestos: {
      onPointerDown: (e: PointerEvent) => {
        if (!recortando || !gesto.iniciarArrastre(e, marco)) return;
        origen.current = fraccion(e);
        setMarco({ ...origen.current, w: 0, h: 0 });
      },
      onPointerMove: gesto.onPointerMove,
      onPointerUp: gesto.onPointerUp,
      onPointerCancel: gesto.onPointerCancel,
      onLostPointerCapture: gesto.onLostPointerCapture,
    },
  };
}
export type RecorteVivo = ReturnType<typeof useRecorte>;

/** Lo que va encima del lienzo: el marco del recorte o la cuadrícula de enderezar. */
export function SobreElLienzo({
  recorte: { recortando, marco },
  cuadricula,
}: {
  recorte: RecorteVivo;
  cuadricula: boolean;
}): JSX.Element | null {
  if (recortando && marco)
    return (
      <div
        aria-hidden="true"
        class="pointer-events-none absolute border-2 border-white shadow-[0_0_0_9999px_rgba(0,0,0,0.55)]"
        style={{
          left: `${marco.x * 100}%`,
          top: `${marco.y * 100}%`,
          width: `${marco.w * 100}%`,
          height: `${marco.h * 100}%`,
        }}
      />
    );
  if (!cuadricula) return null;
  // Blanca con sombra negra: se ve sobre una foto clara y sobre una oscura.
  return (
    <div
      aria-hidden="true"
      data-cuadricula=""
      class="pointer-events-none absolute inset-0 grid grid-cols-6 grid-rows-6 overflow-hidden"
    >
      {Array.from({ length: 36 }, (_, i) => (
        <span
          key={i}
          class="border-r border-b border-white/60 shadow-[1px_1px_0_rgba(0,0,0,0.35)]"
        />
      ))}
    </div>
  );
}

/** Un deslizador bipolar con su rótulo y su valor; doble clic lo devuelve a cero. */
function Ajuste({
  id,
  rotulo,
  valor,
  limites: [min, max],
  paso,
  escrito,
  alCambiar,
  alSoltar,
}: {
  id: string;
  rotulo: string;
  valor: number;
  limites: readonly [number, number];
  paso: number;
  escrito: string;
  alCambiar: (v: number) => void;
  alSoltar?: () => void;
}): JSX.Element {
  // Bipolar: el tramo lleno va del 0 al valor. Con el relleno desde la izquierda de un
  // `range` nativo, a 0 la barra salía medio llena y no decía hacia qué lado iba.
  const cero = ((0 - min) / (max - min)) * 100;
  const aqui = ((valor - min) / (max - min)) * 100;
  return (
    // El rótulo va con `htmlFor` y no envolviendo al deslizador: con el texto dos niveles
    // por debajo, el linter (y algún lector de pantalla) no lo asociaba al control.
    <div class="flex flex-col gap-1 text-sm">
      <span class="flex justify-between">
        <label htmlFor={id}>{rotulo}</label>
        <output class="text-text-muted tabular-nums">
          {valor > 0 ? '+' : ''}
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
        onDblClick={() => alCambiar(0)}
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

/** Una opción de un grupo (proporción, filtro): pulsada o no. */
function Opcion({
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
        'sytue-focus-ring rounded-sm border px-2 py-0.5 text-xs transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-3',
        puesta
          ? 'border-primary bg-selected text-primary-text'
          : 'border-border text-text-muted hover:bg-bg-subtle',
      )}
    >
      {children}
    </button>
  );
}

export function PanelDeAjustes({
  t,
  h,
  recorte,
  alEnderezar,
}: {
  t: T;
  h: HistorialVivo;
  recorte: RecorteVivo;
  /** Se está moviendo el deslizador de enderezar: el lienzo enseña su cuadrícula. */
  alEnderezar: (moviendo: boolean) => void;
}): JSX.Element {
  const { receta, cambiar } = h;
  const anyadir = (p: Paso) => cambiar((r) => ({ ...r, pasos: [...r.pasos, p] }));
  const puesto = filtroDe(receta);
  const grados = gradosDe(receta);
  const { recortando, marco, proporcion } = recorte;
  return (
    <>
      <div class="flex flex-col gap-1.5 text-sm">
        <span id="editor-filtros">{t('editor.filters')}</span>
        <div class="flex flex-wrap gap-1" role="group" aria-labelledby="editor-filtros">
          {FILTROS.map(({ id }) => (
            <Opcion
              key={id}
              puesta={puesto === id}
              alPulsar={() => cambiar((r) => conFiltro(r, id))}
            >
              {t(`editor.filter_${id}`)}
            </Opcion>
          ))}
        </div>
      </div>
      {DESLIZADORES.map((tipo) => {
        const v = valorDe(receta, tipo);
        return (
          <Ajuste
            key={tipo}
            id={`ajuste-${tipo}`}
            rotulo={t(ETIQUETA[tipo])}
            valor={v}
            limites={RANGOS[tipo].valor!}
            paso={0.01}
            escrito={v.toFixed(2)}
            alCambiar={(x) => cambiar((r) => conValor(r, tipo, x))}
          />
        );
      })}
      <Ajuste
        id="ajuste-enderezar"
        rotulo={t('editor.straighten')}
        valor={grados}
        limites={RANGOS.enderezar.grados!}
        paso={0.5}
        escrito={`${grados.toFixed(1)}°`}
        alCambiar={(x) => {
          alEnderezar(true);
          cambiar((r) => conGrados(r, x));
        }}
        alSoltar={() => alEnderezar(false)}
      />

      {recortando ? (
        <div
          class="bg-bg-subtle flex flex-col gap-2 rounded-sm p-2 text-sm"
          role="group"
          aria-label={t('editor.crop')}
        >
          <p class="text-text-muted text-xs">{t('editor.cropHint')}</p>
          {/* Proporciones fijas: lo que pide un avatar (1:1) o una portada (16:9). El
              cálculo va en píxeles, no en fracciones del lienzo. */}
          <div class="flex flex-wrap gap-1" role="group" aria-label={t('editor.cropRatio')}>
            {PROPORCIONES.map((p) => (
              <Opcion
                key={String(p)}
                puesta={proporcion === p}
                alPulsar={() => recorte.elegirProporcion(p)}
              >
                {p === null ? t('editor.cropFree') : ETIQUETA_PROPORCION[String(p)]}
              </Opcion>
            ))}
          </div>
          <div class="flex gap-2">
            <Button
              variant="primary"
              size="sm"
              onClick={recorte.aplicar}
              disabled={!marco || marco.w < 0.01}
            >
              {t('editor.cropApply')}
            </Button>
            <Button variant="ghost" size="sm" onClick={recorte.cancelar}>
              {t('editor.cropCancel')}
            </Button>
          </div>
        </div>
      ) : null}

      <div class="flex flex-wrap gap-2">
        <IconButton
          label={t('editor.crop')}
          onClick={recorte.alternar}
          aria-pressed={recortando}
          class={recortando ? 'bg-bg-subtle ring-primary ring-2' : undefined}
        >
          <Icon name="recorte" />
        </IconButton>
        <IconButton label={t('editor.rotate')} onClick={() => cambiar(girada)}>
          <Icon name="rotate" />
        </IconButton>
        <IconButton label={t('editor.flipH')} onClick={() => anyadir({ tipo: 'espejo', eje: 'h' })}>
          <Icon name="flipH" />
        </IconButton>
        <IconButton label={t('editor.flipV')} onClick={() => anyadir({ tipo: 'espejo', eje: 'v' })}>
          <Icon name="flipV" />
        </IconButton>
        <Button
          variant="ghost"
          size="sm"
          onClick={h.restablecer}
          disabled={receta.pasos.length === 0}
        >
          {t('editor.reset')}
        </Button>
      </div>
    </>
  );
}

/** Deshacer y rehacer, siempre juntos. */
export function MandosDeHistorial({ t, h }: { t: T; h: HistorialVivo }): JSX.Element {
  return (
    <>
      <IconButton
        label={t('editor.undo')}
        onClick={h.deshacer}
        disabled={h.receta.pasos.length === 0}
      >
        <Icon name="undo" />
      </IconButton>
      <IconButton label={t('editor.redo')} onClick={h.rehacer} disabled={!h.rehacible}>
        <Icon name="redo" />
      </IconButton>
    </>
  );
}
