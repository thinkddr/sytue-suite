/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de editar una foto: filtros, deslizadores, enderezar, recorte, giro y espejo,
 * con su deshacer y rehacer. Los comparten el editor de la galería (`Editor`) y el de una
 * foto cifrada (`EditorCifrado`): la receta es la misma, solo cambia quién la aplica.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { formatNumber, type Locale } from '@sytue/i18n';
import { Button, cx, DURACION_DESHACER, Icon, IconButton, usePrompt, useToast } from '@sytue/ui';
import {
  conFiltro,
  conGrados,
  conValor,
  conValores,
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
  tieneValores,
  valorDe,
  type Deslizador,
  type Historial,
} from '../editor/ajustes.js';
import { ajusteAutomatico, histograma } from '../editor/histograma.js';
import { muestraDe } from '../editor/motor.js';
import { PROPORCIONES } from '../editor/proporcion.js';
import { RANGOS, recetaVacia, type Paso, type Receta } from '../editor/receta.js';
import { leerFiltros, MAX_FILTROS, useApunte, type FiltroPropio } from '../lib/personal.js';
import type { T } from '../i18n/index.js';
import { Histograma } from './Histograma.js';
import { ID_AYUDA_DEL_MARCO, type RecorteVivo } from './MarcoDelRecorte.js';

/** Rótulo de cada proporción; el texto es el mismo en todos los idiomas. */
const ETIQUETA_PROPORCION: Record<string, string> = {
  '1': '1:1',
  [String(4 / 3)]: '4:3',
  [String(3 / 2)]: '3:2',
  [String(16 / 9)]: '16:9',
  [String(3 / 4)]: '3:4',
  [String(2 / 3)]: '2:3',
  [String(9 / 16)]: '9:16',
};
export const ETIQUETA = {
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

const DIALOGO = '[role="dialog"], [role="alertdialog"]';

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
    // Una pregunta abierta encima se queda con su teclado, Escape incluido. El editor de una
    // foto cifrada también vive en un diálogo, y el suyo sí cuenta.
    const dialogo = donde?.closest(DIALOGO);
    if (dialogo && dialogo !== recorte.lienzo.current?.closest(DIALOGO)) return;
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
    } else if (!mod && tecla === 'r') {
      if (recorte.hayFoto) h.cambiar(girada);
    } else if (!mod && tecla === 'c') recorte.alternar();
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
        'sytue-focus-ring max-w-full truncate rounded-sm border px-2 py-0.5 text-xs transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-3',
        puesta
          ? 'border-primary bg-selected text-primary-text'
          : 'border-border text-text-muted hover:bg-bg-subtle',
      )}
    >
      {children}
    </button>
  );
}

/** Los filtros de quien edita: guardar los ajustes de ahora con un nombre, y quitarlos. */
function useMisFiltros(t: T, persona: string, { receta, cambiar }: HistorialVivo) {
  const [propios, cambiarPropios] = useApunte('filtros', persona, leerFiltros);
  const { preguntar, dialogo } = usePrompt();
  const toast = useToast();
  const puesto = propios.find((f) => tieneValores(receta, f));
  const guardar = async () => {
    const valores = Object.fromEntries(DESLIZADORES.map((d) => [d, valorDe(receta, d)])) as Record<
      Deslizador,
      number
    >;
    const cabe = (lista: readonly FiltroPropio[], nombre: string) =>
      lista.length < MAX_FILTROS || lista.some((f) => f.nombre === nombre);
    const escrito = await preguntar({
      titulo: t('editor.saveFilter'),
      mensaje: t('editor.saveFilterPrompt'),
      confirmLabel: t('editor.save'),
      validar: (x) =>
        cabe(propios, corto(x)) ? null : t('editor.filterLimit', { count: MAX_FILTROS }),
    });
    const nombre = corto(escrito ?? '');
    if (!nombre) return;
    const nuevo: FiltroPropio = { nombre, ...valores };
    cambiarPropios((antes) => {
      if (!cabe(antes, nombre)) return antes;
      // Con el nombre de otro lo sustituye, en su sitio.
      return antes.some((f) => f.nombre === nombre)
        ? antes.map((f) => (f.nombre === nombre ? nuevo : f))
        : [...antes, nuevo];
    });
    toast.notify({ tone: 'success', title: t('editor.filterSaved') });
  };
  const quitar = (f: FiltroPropio) => {
    const donde = propios.indexOf(f);
    cambiarPropios((antes) => antes.filter((x) => x.nombre !== f.nombre));
    toast.notify({
      tone: 'success',
      title: t('editor.removeFilter', { name: f.nombre }),
      duration: DURACION_DESHACER,
      action: {
        label: t('gallery.undo'),
        onClick: () =>
          cambiarPropios((antes) =>
            antes.length >= MAX_FILTROS || antes.some((x) => x.nombre === f.nombre)
              ? antes
              : antes.toSpliced(donde, 0, f),
          ),
      },
    });
  };
  return {
    propios,
    puesto,
    guardar,
    quitar,
    poner: (f: FiltroPropio) => cambiar((r) => conValores(r, f)),
    dialogo,
  };
}

/** El nombre de un filtro cabe en su botón: 30 caracteres como mucho. */
const corto = (nombre: string): string => Array.from(nombre.trim()).slice(0, 30).join('').trim();

export function PanelDeAjustes({
  t,
  locale,
  persona,
  h,
  recorte,
  fuente,
  vista,
  alEnderezar,
}: {
  t: T;
  locale: Locale;
  /** De quién son los filtros propios. */
  persona: string;
  h: HistorialVivo;
  recorte: RecorteVivo;
  /** La foto con su geometría y sin color; `null` mientras carga. */
  fuente: HTMLCanvasElement | null;
  /** La receta que enseña el lienzo, que comparando no es la que se edita. */
  vista: Receta;
  /** Se está moviendo el deslizador de enderezar: el lienzo enseña su cuadrícula. */
  alEnderezar: (moviendo: boolean) => void;
}): JSX.Element {
  const { receta, cambiar } = h;
  const anyadir = (p: Paso) => cambiar((r) => ({ ...r, pasos: [...r.pasos, p] }));
  const puesto = filtroDe(receta);
  const grados = gradosDe(receta);
  const numero = (n: number, d: number) =>
    formatNumber(locale, n, { minimumFractionDigits: d, maximumFractionDigits: d });
  const { recortando, proporcion } = recorte;
  const mios = useMisFiltros(t, persona, h);
  const [conHistograma, setConHistograma] = useState(false);
  // La receta que ya estaba equilibrada: en cuanto cambia, deja de decirse.
  const [equilibrada, setEquilibrada] = useState<Receta | null>(null);
  const automatico = () => {
    const pixeles = fuente && muestraDe(fuente);
    if (!pixeles) return;
    const a = ajusteAutomatico(histograma(pixeles).barras);
    if (!a) {
      setEquilibrada(receta);
      return;
    }
    cambiar((r) => conValor(conValor(r, 'exposicion', a.exposicion), 'contraste', a.contraste));
  };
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
          {mios.propios.map((f) => (
            <Opcion key={f.nombre} puesta={mios.puesto === f} alPulsar={() => mios.poner(f)}>
              {f.nombre}
            </Opcion>
          ))}
        </div>
        <div class="flex flex-wrap items-center gap-1">
          <Button
            variant="ghost"
            size="sm"
            disabled={DESLIZADORES.every((d) => valorDe(receta, d) === 0)}
            onClick={() => void mios.guardar()}
          >
            {t('editor.saveFilter')}
          </Button>
          {mios.puesto ? (
            <Button
              variant="ghost"
              size="sm"
              class="max-w-full"
              onClick={() => mios.puesto && mios.quitar(mios.puesto)}
            >
              <span class="truncate">{t('editor.removeFilter', { name: mios.puesto.nombre })}</span>
            </Button>
          ) : null}
          <Opcion puesta={conHistograma} alPulsar={() => setConHistograma((v) => !v)}>
            {t('editor.histogram')}
          </Opcion>
        </div>
        {conHistograma ? <Histograma t={t} fuente={fuente} receta={vista} /> : null}
        {mios.dialogo}
      </div>
      <div class="flex flex-col gap-1">
        <Button variant="secondary" size="sm" disabled={!fuente} onClick={automatico}>
          {t('editor.auto')}
        </Button>
        <p role="status" class="text-text-muted text-xs empty:hidden">
          {equilibrada === receta ? t('editor.autoNothing') : null}
        </p>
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
            escrito={numero(v, 2)}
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
        escrito={`${numero(grados, 1)}°`}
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
          <p id={ID_AYUDA_DEL_MARCO} class="text-text-muted text-xs">
            {t('editor.cropKeys')}
          </p>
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
              disabled={!recorte.aplicable}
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
          disabled={!fuente}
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
