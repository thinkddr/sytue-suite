/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de editar una foto entera: filtros, deslizadores, giro, espejo y perspectiva,
 * con su deshacer y rehacer; las capas van en `PanelDeCapas`. Los comparten el editor de la galería (`Editor`) y el de una
 * foto cifrada (`EditorCifrado`): la receta es la misma, solo cambia quién la aplica.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { Button, cx, DURACION_DESHACER, Icon, IconButton, usePrompt, useToast } from '@sytue/ui';
import {
  conFiltro,
  conGrados,
  conLente,
  conPerspectiva,
  conValor,
  conValores,
  DE_LENTE,
  DESLIZADORES,
  FILTROS,
  filtroDe,
  gradosDe,
  lenteDe,
  perspectivaDe,
  tieneValores,
  valorDe,
  type Deslizador,
} from '../editor/ajustes.js';
import { GRUPOS_DE_AJUSTES, limitesDeAjuste, ROTULO, rotuloDe } from '../editor/catalogo.js';
import type { Fuente } from '../editor/geometria.js';
import { ajusteAutomatico, contar, histograma } from '../editor/histograma.js';
import { muestraDe } from '../editor/motor.js';
import { GUIAS, type Guia } from '../editor/guias.js';
import type { Cobertura } from '../editor/nucleo.js';
import { PROPORCIONES } from '../editor/proporcion.js';
import { RANGOS, type Receta } from '../editor/receta.js';
import { leerFiltros, MAX_FILTROS, useApunte, type FiltroPropio } from '../lib/personal.js';
import type { T } from '../i18n/index.js';
import { CampoDeNumero, Deslizador as Mando, escribir, Grupo, Lista, Opcion } from './Campos.js';
import { Histograma, type EstadoDeVisores } from './Histograma.js';
import { ID_AYUDA_DEL_MARCO, type NivelVivo, type RecorteVivo } from './MarcoDelRecorte.js';
import { DialogoDeLienzo, DialogoDeTamanyo, Lados, NoCabe, Unidades } from './Tamanyos.js';
import type { HistorialVivo } from './useHistorial.js';
import type { MarcoVivo } from './useMarco.js';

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

const DIALOGO = '[role="dialog"], [role="alertdialog"]';

/**
 * Los atajos de siempre, sin robar nada a los campos de texto. Un deslizador también es un
 * `<input>`, pero no escribe: con él enfocado Ctrl+Z sigue siendo deshacer.
 */
export function useAtajosDeEdicion(
  h: HistorialVivo,
  recorte: RecorteVivo,
  otros: {
    guardar: () => void;
    /** Las teclas de lo que se está arrastrando, que son suyas antes que de nadie. */
    antes?: (e: KeyboardEvent) => boolean;
    comparar?: () => void;
    /** Escape sin recorte: ¿había alguna herramienta que soltar? */
    soltar?: () => boolean;
    /** Gira la foto entera; sin ella, nada. */
    girar?: (grados: number) => void;
    /** Las herramientas, por su tecla. Con `false`, la tecla sigue su camino. */
    teclas?: Readonly<Record<string, (e: KeyboardEvent) => void | boolean>>;
    /** Las que van con Ctrl o Cmd. */
    ordenes?: Readonly<Record<string, () => void>>;
  },
): void {
  const alPulsar = useRef<(e: KeyboardEvent) => void>(() => undefined);
  alPulsar.current = (e) => {
    if (otros.antes?.(e)) return;
    const donde = e.target instanceof Element ? e.target : null;
    if (donde?.closest('input:not([type="range"]), textarea, select')) return;
    // Una pregunta abierta encima se queda con su teclado, Escape incluido. El editor de una
    // foto cifrada también vive en un diálogo, y el suyo sí cuenta.
    const dialogo = donde?.closest(DIALOGO);
    if (dialogo && dialogo !== recorte.lienzo.current?.closest(DIALOGO)) return;
    const mod = e.ctrlKey || e.metaKey;
    const tecla = e.key.toLowerCase();
    // Un número es la tecla en la que está, que con Mayús o con Alt escribe otra cosa.
    const cifra = /^(?:Digit|Numpad)(\d)$/.exec(e.code)?.[1];
    const conAlt = cifra === undefined ? '' : `alt+${cifra}`;
    const orden =
      mod && otros.ordenes?.[e.altKey ? conAlt : e.shiftKey ? `mayus+${tecla}` : (cifra ?? tecla)];
    if (orden) {
      e.preventDefault();
      orden();
    } else if (mod && tecla === 'z') {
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
      if (recorte.hayFoto) otros.girar?.(e.shiftKey ? -90 : 90);
    } else if (!mod && tecla === 'c') recorte.alternar();
    else if (!mod && tecla === 'o' && recorte.recortando) recorte.otraGuia();
    else if (!mod && tecla === '\\') otros.comparar?.();
    else if (tecla === 'escape') {
      // Lo que hay abierto encima (un menú, una ayuda) se cierra con su propio Escape.
      if (document.querySelector('[role="menu"]')) return;
      if (!recorte.recortando && !otros.soltar?.()) return;
      // En un diálogo, Escape lo cerraría con la edición dentro: primero suelta lo que haya.
      e.preventDefault();
      e.stopPropagation();
      recorte.cancelar();
    } else if (!mod && !e.altKey) {
      const suya = otros.teclas?.[cifra ?? tecla];
      // Intro también pulsaría el botón que tiene el foco, que es el de la herramienta.
      if (suya && suya(e) !== false && tecla.length > 1) e.preventDefault();
    }
  };
  useEffect(() => {
    const oir = (e: KeyboardEvent) => alPulsar.current(e);
    // En captura: antes que el Escape del diálogo que lo contenga.
    window.addEventListener('keydown', oir, true);
    return () => window.removeEventListener('keydown', oir, true);
  }, []);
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
  marco,
  nivel,
  fuente,
  vista,
  visores,
  alEnderezar,
  alSeleccionar,
}: {
  t: T;
  locale: Locale;
  /** De quién son los filtros propios. */
  persona: string;
  h: HistorialVivo;
  marco: MarcoVivo;
  nivel: NivelVivo;
  /** La foto con su geometría y sin color; `null` mientras carga. */
  fuente: Fuente | null;
  /** La receta que enseña el lienzo, que comparando no es la que se edita. */
  vista: Receta;
  /** Lo que se mira de su luz, y la capa elegida sola y lo seleccionado, si hay. */
  visores: {
    estado: EstadoDeVisores;
    alCambiar: (e: EstadoDeVisores) => void;
    capa: Receta | null;
    cobertura: Cobertura | null;
  };
  /** Se está moviendo el deslizador de enderezar: el lienzo enseña su cuadrícula. */
  alEnderezar: (moviendo: boolean) => void;
  /** A los mandos de lo seleccionado. */
  alSeleccionar: () => void;
}): JSX.Element {
  const { receta, cambiar } = h;
  const puesto = filtroDe(receta);
  const grados = gradosDe(receta);
  const mios = useMisFiltros(t, persona, h);
  const [dialogo, setDialogo] = useState<'tamanyo' | 'lienzo' | null>(null);
  // La receta que ya estaba equilibrada: en cuanto cambia, deja de decirse.
  const [equilibrada, setEquilibrada] = useState<Receta | null>(null);
  const automatico = () => {
    const pixeles = fuente && muestraDe(fuente);
    if (!pixeles) return;
    const a = ajusteAutomatico(histograma(contar(pixeles)).barras);
    if (!a) {
      setEquilibrada(receta);
      return;
    }
    cambiar((r) => conValor(conValor(r, 'exposicion', a.exposicion), 'contraste', a.contraste));
  };
  return (
    <>
      {h.seleccion ? (
        <div class="bg-bg-subtle flex flex-col items-start gap-1 rounded-md p-3">
          <p class="text-text-muted text-xs">{t('editor.selAdjustHint')}</p>
          <Button variant="ghost" size="sm" onClick={alSeleccionar}>
            {t('editor.tabSelection')}
          </Button>
        </div>
      ) : null}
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
          <Opcion
            puesta={visores.estado.abierto}
            alPulsar={() =>
              visores.alCambiar({ ...visores.estado, abierto: !visores.estado.abierto })
            }
          >
            {t('editor.histogram')}
          </Opcion>
        </div>
        {visores.estado.abierto ? (
          <Histograma {...{ t, locale, fuente }} receta={vista} {...visores} />
        ) : null}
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
      <div>
        {GRUPOS_DE_AJUSTES.map(({ rotulo, ajustes }, i) => (
          <Grupo key={rotulo} rotulo={t(rotulo)} abierto={i < 2}>
            {ajustes.map((tipo) => {
              const v = valorDe(receta, tipo);
              return (
                <Mando
                  key={tipo}
                  id={`ajuste-${tipo}`}
                  rotulo={t(ROTULO[tipo])}
                  valor={v}
                  limites={limitesDeAjuste(tipo)}
                  paso={0.01}
                  escrito={escribir(locale, v, 'suelto')}
                  alCambiar={(x) => cambiar((r) => conValor(r, tipo, x))}
                />
              );
            })}
          </Grupo>
        ))}
        {h.deFrente ? null : (
          <Grupo rotulo={t('editor.lens')}>
            {DE_LENTE.map((que) => {
              const v = lenteDe(receta, que);
              return (
                <Mando
                  key={que}
                  id={`ajuste-${que}`}
                  rotulo={t(rotuloDe(que))}
                  valor={v}
                  limites={[-1, 1]}
                  paso={0.01}
                  escrito={escribir(locale, v, 'suelto')}
                  alCambiar={(x) => {
                    // La cuadrícula solo dice algo de las rectas.
                    if (que === 'distorsion') alEnderezar(true);
                    cambiar((r) => conLente(r, que, x));
                  }}
                  alSoltar={() => alEnderezar(false)}
                />
              );
            })}
          </Grupo>
        )}
        {h.deFrente ? null : (
          <Grupo rotulo={t('editor.groupGeometry')} abierto>
            <div class="flex flex-wrap gap-2">
              <IconButton label={t('editor.rotateLeft')} onClick={() => marco.girar(-90)}>
                <Icon name="rotateLeft" />
              </IconButton>
              <IconButton label={t('editor.rotate')} onClick={() => marco.girar(90)}>
                <Icon name="rotate" />
              </IconButton>
              <IconButton label={t('editor.flipH')} onClick={() => marco.espejar('h')}>
                <Icon name="flipH" />
              </IconButton>
              <IconButton label={t('editor.flipV')} onClick={() => marco.espejar('v')}>
                <Icon name="flipV" />
              </IconButton>
              <IconButton
                label={t('editor.straightenLine')}
                pressed={nivel.trazando}
                disabled={!fuente}
                onClick={nivel.alternar}
              >
                <Icon name="nivel" />
              </IconButton>
            </div>
            {nivel.trazando ? (
              <p role="status" class="text-text-muted text-xs">
                {t('editor.straightenHint')}
              </p>
            ) : null}
            <Mando
              id="ajuste-enderezar"
              rotulo={t('editor.straighten')}
              valor={grados}
              limites={RANGOS.enderezar.grados!}
              paso={0.5}
              escrito={escribir(locale, grados, 'grados')}
              alCambiar={(x) => {
                alEnderezar(true);
                cambiar((r) => conGrados(r, x));
              }}
              alSoltar={() => alEnderezar(false)}
            />
            {(['vertical', 'horizontal'] as const).map((eje) => {
              const v = perspectivaDe(receta, eje);
              return (
                <Mando
                  key={eje}
                  id={`ajuste-${eje}`}
                  rotulo={t(eje === 'vertical' ? 'editor.perspectiveV' : 'editor.perspectiveH')}
                  valor={v}
                  limites={[-1, 1]}
                  paso={0.01}
                  escrito={escribir(locale, v, 'suelto')}
                  alCambiar={(x) => {
                    alEnderezar(true);
                    cambiar((r) => conPerspectiva(r, eje, x));
                  }}
                  alSoltar={() => alEnderezar(false)}
                />
              );
            })}
            <div class="flex flex-col items-start gap-1">
              <Button
                variant="ghost"
                size="sm"
                disabled={!fuente}
                onClick={() => setDialogo('tamanyo')}
              >
                {t('editor.imageSize')}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                disabled={!fuente}
                onClick={() => setDialogo('lienzo')}
              >
                {t('editor.canvasSize')}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                disabled={!marco.revelar || marco.ocupado}
                onClick={() => marco.revelar?.()}
              >
                {t('editor.revealAll')}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                disabled={!fuente || marco.ocupado}
                onClick={() => void marco.cenyir()}
              >
                {t('editor.trimCanvas')}
              </Button>
            </div>
          </Grupo>
        )}
      </div>
      {dialogo === 'tamanyo' ? (
        <DialogoDeTamanyo {...{ t, locale, marco }} alCerrar={() => setDialogo(null)} />
      ) : dialogo === 'lienzo' ? (
        <DialogoDeLienzo {...{ t, locale, marco }} alCerrar={() => setDialogo(null)} />
      ) : null}
    </>
  );
}

/** El botón de recortar, que va con las herramientas. */
export function BotonDeRecorte({ t, recorte }: { t: T; recorte: RecorteVivo }): JSX.Element {
  return (
    <IconButton
      label={t('editor.crop')}
      onClick={recorte.alternar}
      disabled={!recorte.hayFoto}
      pressed={recorte.recortando}
      aria-keyshortcuts="C"
    >
      <Icon name="recorte" />
    </IconButton>
  );
}

export const ROTULO_GUIA = {
  tercios: 'editor.guideThirds',
  aurea: 'editor.guideGolden',
  espiral: 'editor.guideSpiral',
  diagonales: 'editor.guideDiagonals',
  cuadricula: 'editor.guideGrid',
  ninguna: 'editor.guideNone',
} as const satisfies Record<Guia, string>;

/** Mientras se recorta: cómo se maneja, qué forma y qué medida tiene, y aplicarlo o dejarlo. */
export function OpcionesDeRecorte({
  t,
  locale,
  recorte,
  cobertura,
}: {
  t: T;
  locale: Locale;
  recorte: RecorteVivo;
  /** Lo que coge lo seleccionado, si hay algo. */
  cobertura?: Cobertura | null;
}): JSX.Element | null {
  if (!recorte.recortando) return null;
  const { dentro, medida, unidad, ppp } = recorte;
  const [ancho, alto] = medida
    ? ([medida.ancho, medida.alto] as const)
    : ([dentro!.ancho, dentro!.alto] as const);
  return (
    <div
      class="bg-bg-subtle flex flex-col gap-3 rounded-sm p-2 text-sm"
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
            puesta={!medida && recorte.elegida === p}
            alPulsar={() => recorte.elegirProporcion(p)}
          >
            {p === null ? t('editor.cropFree') : ETIQUETA_PROPORCION[String(p)]}
          </Opcion>
        )).toSpliced(
          1,
          0,
          <Opcion
            key="original"
            puesta={recorte.elegida === 'original'}
            alPulsar={() => recorte.elegirProporcion('original')}
          >
            {t('editor.cropOriginal')}
          </Opcion>,
        )}
        <Opcion puesta={false} alPulsar={recorte.tumbar}>
          {t('editor.cropSwap')}
        </Opcion>
      </div>
      <Propia t={t} recorte={recorte} />
      <div class="flex flex-col gap-2" role="group" aria-label={t('editor.cropSize')}>
        <Lados
          t={t}
          mide={[ancho, alto]}
          todo={recorte.mide}
          unidad={unidad}
          ppp={ppp}
          alCambiar={(lado, px) => {
            const v = Math.max(1, Math.round(px));
            if (medida) recorte.ponerMedida({ ...medida, [lado === 'w' ? 'ancho' : 'alto']: v });
            else recorte.ponerLado(lado, v);
          }}
        />
        <Unidades t={t} valor={unidad} alCambiar={recorte.setUnidad} />
        <div>
          <Opcion
            puesta={!!medida}
            alPulsar={() => recorte.ponerMedida(medida ? null : { ancho, alto })}
          >
            {t('editor.cropResample')}
          </Opcion>
        </div>
        {recorte.cabe ? null : <NoCabe t={t} locale={locale} />}
      </div>
      <Lista
        rotulo={t('editor.cropGuides')}
        valor={recorte.guia}
        opciones={GUIAS.map((g) => ({ valor: g, rotulo: t(ROTULO_GUIA[g]) }))}
        alCambiar={(g) => recorte.setGuia(g as Guia)}
      />
      <div class="flex flex-wrap gap-1">
        <Opcion puesta={recorte.fuera} alPulsar={() => recorte.dejarFuera(!recorte.fuera)}>
          {t('editor.cropOutside')}
        </Opcion>
        {cobertura ? (
          <Opcion puesta={false} alPulsar={() => recorte.aLoSeleccionado(cobertura)}>
            {t('editor.cropToSelection')}
          </Opcion>
        ) : null}
      </div>
      <div class="flex gap-2">
        <Button variant="primary" size="sm" onClick={recorte.aplicar} disabled={!recorte.aplicable}>
          {t('editor.cropApply')}
        </Button>
        <Button variant="ghost" size="sm" onClick={recorte.cancelar}>
          {t('editor.cropCancel')}
        </Button>
      </div>
    </div>
  );
}

/** Una proporción que no es de las de siempre. */
function Propia({ t, recorte }: { t: T; recorte: RecorteVivo }): JSX.Element {
  const [[w, h], setLados] = useState([5, 4]);
  const poner = (a: number, b: number) => {
    setLados([a, b]);
    recorte.elegirProporcion(a / b);
  };
  return (
    <div class="flex items-center gap-2" role="group" aria-labelledby="editor-proporcion-propia">
      <span id="editor-proporcion-propia" class="min-w-0 flex-1">
        {t('editor.cropCustom')}
      </span>
      <div class="w-16">
        <CampoDeNumero
          rotulo={t('editor.width')}
          oculto
          valor={w}
          max={1000}
          alCambiar={(v) => poner(v, h)}
        />
      </div>
      <span aria-hidden="true">:</span>
      <div class="w-16">
        <CampoDeNumero
          rotulo={t('editor.height')}
          oculto
          valor={h}
          max={1000}
          alCambiar={(v) => poner(w, v)}
        />
      </div>
    </div>
  );
}

/** Deshacer y rehacer, siempre juntos, y todo lo hecho. */
export function MandosDeHistorial({
  t,
  h,
  abierto,
  alAbrir,
  enElMenu = false,
}: {
  t: T;
  h: HistorialVivo;
  abierto: boolean;
  alAbrir: () => void;
  /** En un teléfono, el panel se abre desde el menú. */
  enElMenu?: boolean;
}): JSX.Element {
  return (
    <>
      <IconButton label={t('editor.undo')} onClick={h.deshacer} disabled={!h.deshacible}>
        <Icon name="undo" />
      </IconButton>
      <IconButton label={t('editor.redo')} onClick={h.rehacer} disabled={!h.rehacible}>
        <Icon name="redo" />
      </IconButton>
      <IconButton
        label={t('editor.history')}
        pressed={abierto}
        onClick={alAbrir}
        class={cx(enElMenu && 'max-md:hidden')}
      >
        <Icon name="clock" />
      </IconButton>
    </>
  );
}
