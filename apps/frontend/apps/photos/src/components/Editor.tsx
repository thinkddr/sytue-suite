/**
 * El EDITOR de Sytue Photos: una foto, cuatro deslizadores, giro y espejo, y un
 * lienzo que responde al arrastre sin pedirle nada al servidor.
 *
 * Cómo se reparte el trabajo:
 *   1. La `previa` (2048 px) se baja UNA vez y se decodifica a `ImageBitmap`.
 *   2. La geometría de la receta se aplica en Canvas 2D → un canvas «fuente».
 *      Solo cambia cuando cambia un paso de geometría.
 *   3. El color se pinta con WebGL2 sobre la fuente en cada arrastre; sin WebGL,
 *      la CPU hace el mismo cálculo (más lento, mismo resultado).
 *   4. Guardar manda la receta ENTERA; el servidor devuelve la huella y con ella
 *      se nombran las derivadas nuevas. La galería la verá al recargar.
 *
 * Los mandos (`PanelDeAjustes`) son los del editor de una foto cifrada. Cada
 * deslizador es UN paso de su tipo en la receta (el último gana); giro y espejo
 * AÑADEN pasos, deshacer quita el último y rehacer lo devuelve.
 */
import type { JSX } from 'preact';
import { driveFolderUrl, orgActual } from '@sytue/config';
import { useCallback, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  atajoDelSistema,
  Button,
  cx,
  Icon,
  InlineHelp,
  FlechasTira,
  mascaraScrollX,
  Spinner,
  useAvisoAlSalir,
  useConfirm,
  useScrollRestante,
  useTablist,
} from '@sytue/ui';
import { intlTag, type Locale } from '@sytue/i18n';
import {
  ErrorDeFotos,
  foto as pedirFoto,
  guardarReceta,
  obtenerReceta,
  urlDeVarianteCon,
  type Foto,
} from '../client/photosApi.js';
import { conValor, DESLIZADORES } from '../editor/ajustes.js';
import type { AjustesIA, RecorteIA } from '../lib/edicionIA.js';
import {
  obtenerFondoLienzo,
  guardarFondoLienzo,
  estilosFondoLienzo,
  FONDOS_DISPONIBLES,
  type FondoLienzo,
} from '../lib/fondoLienzo.js';
import { MuestraFondo } from './MuestraFondo.js';

import {
  ETIQUETA,
  MandosDeHistorial,
  PanelDeAjustes,
  useAtajosDeEdicion,
  useHistorial,
} from './PanelDeAjustes.js';
import { Cortina, MandosDeComparar, useComparacion } from './Comparacion.js';
import { SobreElLienzo, useRecorte } from './MarcoDelRecorte.js';
import { rutaDeVueltaAlAlbum, rutaDeVueltaALaGaleria } from '../lib/ruta.js';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import { useT } from '../i18n/index.js';
import { conAvisos, FalloDeCarga } from './Fallo.js';
import { huella, recetaVacia, type Receta } from '../editor/receta.js';
import { MotorGL, aplicarColorCPU, aplicarGeometria, esDeGeometria } from '../editor/motor.js';

interface Props {
  locale: Locale;
  id: string;
  /** De quién son los filtros propios. */
  persona: string;
  /** Carpeta de Drive desde la que se abrió la foto, si vino de allí. */
  volverA?: string | undefined;
  /** Álbum del que se vino; si además se vino de Drive, manda Drive. */
  album?: string | undefined;
}

/** Preajustes rápidos de edición compleja atendidos por Sytue AI. */
const PREAJUSTES_IA = [
  { id: 'mejora-auto', labelKey: 'editor.aiPresetAuto' },
  { id: 'atardecer', labelKey: 'editor.aiPresetGolden' },
  { id: 'cinematografico', labelKey: 'editor.aiPresetCinematic' },
  { id: 'bn-dramatico', labelKey: 'editor.aiPresetBw' },
  { id: 'vivido', labelKey: 'editor.aiPresetVivid' },
  { id: 'vintage', labelKey: 'editor.aiPresetVintage' },
  { id: 'reencuadre', labelKey: 'editor.aiPresetCrop' },
  { id: 'noche', labelKey: 'editor.aiPresetNight' },
] as const;

/** Con avisos: quitar un filtro propio se deshace desde uno. */
export const Editor = conAvisos(EditorDeFoto);

const PESTANAS = ['ajustes', 'ia'] as const;

function EditorDeFoto({ locale, id, persona, volverA, album }: Props): JSX.Element {
  const t = useT(locale);
  const [foto, setFoto] = useState<Foto | null>(null);
  const h = useHistorial();
  const { receta, cambiar, abrir } = h;
  const [guardada, setGuardada] = useState<Receta>(recetaVacia());
  const [estado, setEstado] = useState<'cargando' | 'lista' | 'guardando'>('cargando');
  const [aviso, setAviso] = useState('');
  // La foto que no llegó a cargarse: ocupa el lienzo con su salida.
  const [fallo, setFallo] = useState<unknown>(null);
  const [vuelta, setVuelta] = useState(0);
  const bitmap = useRef<ImageBitmap | null>(null);
  const fuente = useRef<HTMLCanvasElement | null>(null);
  const lienzo = useRef<HTMLCanvasElement | null>(null);
  const gl = useRef<MotorGL | null>(null);
  const [motor, setMotor] = useState<'gpu' | 'cpu' | null>(null);
  // Mientras se endereza, el lienzo enseña una cuadrícula contra la que alinear.
  const [enderezando, setEnderezando] = useState(false);
  const [pestana, setPestana] = useState<(typeof PESTANAS)[number]>('ajustes');
  const pestanas = useTablist(PESTANAS, pestana, setPestana);
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  const [aiPrompt, setAiPrompt] = useState('');
  const [aiCargando, setAiCargando] = useState(false);
  const [aiError, setAiError] = useState('');
  const [aiResultado, setAiResultado] = useState<{
    explicacion: string;
    ajustes: AjustesIA;
    recorte?: RecorteIA;
  } | null>(null);
  // La cabecera es una fila que NO envuelve; en un teléfono estrecho se desplaza
  // de lado antes que quedarse sin el botón de guardar (ver scrollX.ts).
  const cabecera = useScrollRestante<HTMLElement>();
  // La fuente como estado, para lo que se pinta con ella (la cortina, el histograma).
  // Y su relación de aspecto, la del lienzo TRAS la geometría (recorte/giro incluidos).
  // Se necesita como CSS `aspect-ratio` del contenedor: sin ella, un lienzo
  // dentro de una caja centrada (`items-center`) que no lo estira no tiene
  // una altura DEFINIDA de la que `max-height:100%` pueda partir —el límite
  // se ignora (una altura en % contra una caja de altura automática no cuenta,
  // es la propia especificación de CSS) y el lienzo se pinta a su tamaño
  // natural aunque no quepa. Medido en un iPhone: el lienzo se salía casi
  // 150px por debajo de su propio contenedor y tapaba los controles.
  const [fuenteVista, setFuenteVista] = useState<HTMLCanvasElement | null>(null);
  const [fondo, setFondo] = useState<FondoLienzo>(obtenerFondoLienzo);
  const cambiarFondo = useCallback((f: FondoLienzo) => {
    setFondo(f);
    guardarFondoLienzo(f);
  }, []);
  const estiloFondo = useMemo(() => estilosFondoLienzo(fondo), [fondo]);

  const ejecutarEdicionIA = useCallback(
    async (accion?: string, instruccionTexto?: string) => {
      setAiCargando(true);
      setAiError('');
      try {
        const res = await fetch('./api/editar-ia', {
          method: 'POST',
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({
            id,
            accion: accion || undefined,
            instruccion: instruccionTexto || aiPrompt.trim() || undefined,
          }),
        });
        const data = (await res.json().catch(() => ({}))) as {
          ok?: boolean;
          explicacion?: string;
          ajustes?: AjustesIA;
          recorte?: RecorteIA;
        };
        if (!res.ok || !data.ok || !data.explicacion || !data.ajustes) {
          setAiError(t('editor.aiFailed'));
          return;
        }

        setAiResultado({
          explicacion: data.explicacion,
          ajustes: data.ajustes,
          ...(data.recorte ? { recorte: data.recorte } : {}),
        });

        // Aplicar los ajustes calculados por Sytue AI a la receta
        cambiar((prevReceta) => {
          let nueva = prevReceta;
          if (data.recorte) {
            nueva = {
              ...nueva,
              pasos: [
                ...nueva.pasos,
                {
                  tipo: 'recorte',
                  params: {
                    x: data.recorte.x,
                    y: data.recorte.y,
                    ancho: data.recorte.ancho,
                    alto: data.recorte.alto,
                  },
                },
              ],
            };
          }
          for (const tipo of DESLIZADORES) {
            if (data.ajustes && typeof data.ajustes[tipo] === 'number') {
              nueva = conValor(nueva, tipo, data.ajustes[tipo]);
            }
          }
          return nueva;
        });

        setAviso(t('editor.aiResultTitle'));
      } catch {
        setAiError(t('editor.aiFailed'));
      } finally {
        setAiCargando(false);
      }
    },
    [id, aiPrompt, cambiar, t],
  );

  // 1. Foto, receta guardada y previa, en paralelo.
  useEffect(() => {
    let viva = true;
    setFallo(null);
    (async () => {
      // LA PREVIA DEL ORIGINAL, y no la de la receta vigente.
      //
      // La derivada lleva la receta HORNEADA: el servidor se la aplicó al
      // generarla. Cargar esa y volver a aplicarle la receta aquí enseñaba
      // cada ajuste dos veces —una foto girada aparecía del revés, una subida
      // de exposición quemada— en cuanto se abría algo ya editado.
      //
      // El original se pide por el nombre que le corresponde: la huella de la
      // receta VACÍA, que se calcula aquí con el mismo algoritmo que Go.
      const original = await huella(recetaVacia());
      const [f, r, blob] = await Promise.all([
        pedirFoto(id),
        obtenerReceta(id),
        fetch(urlDeVarianteCon(id, 'previa', original), { credentials: 'include' }).then((res) => {
          if (!res.ok) throw new ErrorDeFotos(res.status);
          return res.blob();
        }),
      ]);
      const bm = await createImageBitmap(blob);
      if (!viva) return;
      bitmap.current = bm;
      setFoto(f);
      abrir(r.recipe);
      setGuardada(r.recipe);
      setEstado('lista');
    })().catch((e: unknown) => {
      // Decía «no se pudo guardar la edición» cuando lo que no había llegado era
      // la foto, y se quedaba girando para siempre.
      if (viva) setFallo(e);
    });
    return () => {
      viva = false;
      bitmap.current?.close();
    };
  }, [id, vuelta, abrir]);

  // 2. La fuente (geometría) se rehace solo cuando cambian los pasos de geometría.
  const claveGeometria = useMemo(
    () => JSON.stringify(receta.pasos.filter(esDeGeometria)),
    [receta],
  );
  useEffect(() => {
    const bm = bitmap.current;
    if (!bm || estado === 'cargando') return;
    fuente.current = aplicarGeometria(bm, bm.width, bm.height, receta);
    gl.current?.cargar(fuente.current);
    setFuenteVista(fuente.current);
    // `receta` entera queda fuera de las dependencias A PROPÓSITO: la clave ya
    // resume los pasos de GEOMETRÍA, que son los únicos que `aplicarGeometria`
    // mira. Añadirla haría rehacer la geometría —y recargar la textura— en cada
    // movimiento de un deslizador de color, que es justo lo que este efecto
    // existe para evitar. Si algún día la geometría pasa a depender de otro
    // paso, lo que hay que ampliar es `claveGeometria`, no esta lista.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [claveGeometria, estado]);

  const recorte = useRecorte(lienzo, fuenteVista, cambiar);
  const { recortando } = recorte;
  // Comparar no toca la receta: solo cambia lo que enseña el lienzo.
  const comparacion = useComparacion(receta, recortando);
  const original = comparacion.modo === 'original';
  // eslint-disable-next-line react-hooks/exhaustive-deps -- `vista` solo mira el modo
  const vista = useMemo(() => comparacion.vista(receta), [receta, original]);

  // 3. El color, en cada cambio de receta; WebGL si hay, CPU si no.
  useEffect(() => {
    const src = fuente.current;
    const c = lienzo.current;
    if (!src || !c || estado === 'cargando') return;
    if (motor === null) {
      // ponytail: un solo intento de WebGL por montaje; si falla, CPU para siempre.
      const m = MotorGL.crear(c);
      gl.current = m;
      setMotor(m ? 'gpu' : 'cpu');
      m?.cargar(src);
      return;
    }
    if (gl.current) {
      gl.current.pintar(vista, src.width, src.height);
    } else {
      c.width = src.width;
      c.height = src.height;
      const ctx = c.getContext('2d')!;
      ctx.drawImage(src, 0, 0);
      const img = ctx.getImageData(0, 0, c.width, c.height);
      aplicarColorCPU(img, vista);
      ctx.putImageData(img, 0, 0);
    }
  }, [vista, motor, claveGeometria, estado]);

  const conSigno = useMemo(
    () => new Intl.NumberFormat(intlTag(locale), { signDisplay: 'exceptZero' }),
    [locale],
  );
  const sucia = JSON.stringify(receta) !== JSON.stringify(guardada);

  const guardar = useCallback(async () => {
    setEstado('guardando');
    try {
      await guardarReceta(id, receta);
      setGuardada(receta);
      setAviso(t('editor.saved'));
    } catch (e) {
      // Un servicio sin actualizar no conoce el paso de enderezar y rechaza la receta
      // entera (400): se dice qué paso es, y la edición sigue aquí para guardarla sin él.
      const noEndereza =
        e instanceof ErrorDeFotos &&
        e.status === 400 &&
        receta.pasos.some((p) => p.tipo === 'enderezar');
      setAviso(t(noEndereza ? 'editor.straightenUnsupported' : 'editor.saveFailed'));
    } finally {
      setEstado('lista');
    }
  }, [id, receta, t]);

  useAtajosDeEdicion(h, recorte, {
    guardar: () => {
      if (sucia && estado === 'lista') void guardar();
    },
    comparar: () => comparacion.alternar('original'),
  });

  // La salida devuelve A DONDE SE ENTRÓ. Quien abre una foto desde su carpeta de Drive o
  // desde un álbum no venía de la galería, y mandarlo allí le obliga a rehacer a mano el
  // camino. Se calcula ya en el navegador: la org va en la URL (ADR 0056) y en SSR no la
  // hay; el enlace de antes de eso lo completa el middleware con un salto.
  const [rutaDeVuelta, setRutaDeVuelta] = useState(
    volverA || !album ? './' : rutaDeVueltaAlAlbum(album, id),
  );
  useEffect(() => {
    setRutaDeVuelta(
      volverA
        ? driveFolderUrl(volverA, orgActual(import.meta.env.BASE_URL))
        : album
          ? rutaDeVueltaAlAlbum(album, id)
          : rutaDeVueltaALaGaleria(document.referrer),
    );
  }, [volverA, album, id]);
  // Cambios sin guardar: se pregunta al salir, y el navegador al cerrar o recargar.
  const [saliendo, setSaliendo] = useState(false);
  useAvisoAlSalir(sucia && !saliendo);
  useEffect(() => {
    if (saliendo) window.location.assign(rutaDeVuelta);
  }, [saliendo, rutaDeVuelta]);
  const alVolver = (e: MouseEvent) => {
    // En otra pestaña no se pierde nada de esta.
    if (!sucia || e.ctrlKey || e.metaKey || e.shiftKey) return;
    e.preventDefault();
    void confirmar({
      mensaje: t('editor.leaveConfirm'),
      confirmLabel: t('editor.leave'),
      tone: 'danger',
    }).then((si) => {
      if (si) setSaliendo(true);
    });
  };

  return (
    <div class="sytue-safe-fullscreen bg-bg text-text flex h-dvh min-h-0 flex-col">
      {/* La fila nunca envuelve y lo fijo no se encoge: si no cabe —nombre largo
            y cinco mandos en un teléfono— se desplaza de lado, con la máscara
            avisando de que queda contenido. Sin scroll, «Guardar» se salía de la
            pantalla y no había forma de alcanzarlo. */}
      <div class="relative">
        <header
          data-scroll-x
          ref={cabecera.ref}
          class={cx(
            'border-border relative flex items-center gap-2 overflow-x-auto border-b px-3 py-2 [&>*]:shrink-0',
            mascaraScrollX(cabecera.antes, cabecera.queda),
          )}
        >
          {/* El `Button` de la casa y no un enlace de texto: medía 18 px de alto, por
            debajo de los 24 de WCAG 2.5.8 y de los 44 del dedo. */}
          <Button
            href={rutaDeVuelta}
            onClick={alVolver}
            variant="ghost"
            size="sm"
            leadingIcon={<Icon name="chevronLeft" />}
          >
            {/* En un teléfono, solo el galón, y el nombre es lo que encoge: entre los dos
              echaban «Guardar» fuera de la pantalla. */}
            <span class="max-md:sr-only">
              {volverA
                ? t('editor.backToDrive')
                : album
                  ? t('editor.backToAlbum')
                  : t('editor.back')}
            </span>
          </Button>
          <span class="min-w-0 shrink! truncate text-sm font-medium max-md:flex-1">
            {foto?.name ?? ''}
          </span>
          {/* Solo los pasos: «GPU»/«CPU» era un dato del motor, no de la foto, y en una
            cabecera de edición es ruido. Quien lo necesita lo tiene en el `title`. En un
            teléfono no se pintan: con los dos botones de comparar, «Guardar» no cabía. */}
          <span
            class="text-text-muted ml-auto text-xs tabular-nums max-md:sr-only"
            title={motor === 'gpu' ? 'WebGL2' : motor === 'cpu' ? 'ImageData' : undefined}
          >
            {t('editor.steps', { count: receta.pasos.length })}
          </span>
          <MandosDeComparar t={t} c={comparacion} />
          <MandosDeHistorial t={t} h={h} />
          <Button
            variant="primary"
            size="sm"
            onClick={() => void guardar()}
            loading={estado === 'guardando'}
            disabled={!sucia}
          >
            {t('editor.save')}
          </Button>
        </header>
        <FlechasTira
          tira={cabecera.ref}
          antes={cabecera.antes}
          queda={cabecera.queda}
          fondo="bg-bg"
        />
      </div>

      <div class="flex min-h-0 flex-1 flex-col md:flex-row">
        {/* El lienzo ocupa lo que quede; la imagen se ajusta dentro sin deformarse. */}
        <div class="bg-bg-subtle relative flex min-h-0 flex-1 items-center justify-center p-3 max-md:min-h-[40dvh]">
          {fallo !== null ? (
            <FalloDeCarga
              locale={locale}
              fallo={fallo}
              alReintentar={() => setVuelta((v) => v + 1)}
              class="flex-1 self-stretch"
            />
          ) : estado === 'cargando' ? (
            <Spinner label={t('editor.loading')} />
          ) : null}
          {/* El contenedor mide EXACTAMENTE lo que el lienzo (inline-block +
              relative), así la capa de recorte y el lienzo comparten geometría. */}
          <div
            class={`relative inline-block max-h-full max-w-full rounded-xs ${recortando ? 'cursor-crosshair touch-none select-none' : ''}`}
            style={{
              display: estado === 'cargando' ? 'none' : 'inline-block',
              // Sin esto, un `inline-block` que se centra (no se estira) no tiene
              // una altura DEFINIDA hasta saber la de su contenido —el lienzo—, y el
              // lienzo a su vez necesita la del contenedor para su `max-height:100%`:
              // circular, y CSS lo resuelve ignorando ese límite (ver el comentario
              // de `fuenteVista`). Fijar aquí la proporción real rompe el
              // círculo: el contenedor ya sabe su tamaño por el ancho disponible, sin
              // esperar al lienzo.
              ...(fuenteVista
                ? { aspectRatio: `${fuenteVista.width} / ${fuenteVista.height}` }
                : {}),
              ...estiloFondo.style,
            }}
            {...recorte.gestos}
          >
            <canvas
              ref={lienzo}
              class="block max-h-full max-w-full object-contain shadow-sm"
              style={estiloFondo.style}
            />
            <Cortina t={t} c={comparacion} fuente={fuenteVista} />
            <SobreElLienzo t={t} recorte={recorte} cuadricula={enderezando} />
          </div>
        </div>

        {/* Hasta que llega la foto, apagado: al llegar se abre su receta guardada, y lo que
            se hubiera tocado antes se perdía sin avisar. */}
        <aside
          inert={!recorte.hayFoto}
          class={cx(
            'border-border flex w-full flex-col gap-4 border-t p-4 max-md:shrink',
            'max-md:min-h-0 max-md:overflow-y-auto md:w-80 md:shrink-0 md:border-t-0 md:border-l',
            !recorte.hayFoto && 'opacity-50',
          )}
        >
          {/* Selector de pestañas: Ajustes manuales y Sytue AI */}
          {/* oxlint-disable-next-line jsx-a11y/interactive-supports-focus -- la parada de Tab es la pestaña activa, no la tira */}
          <div
            role="tablist"
            onKeyDown={pestanas.onKeyDown}
            class="border-border -mx-4 -mt-4 mb-1 flex border-b"
          >
            <button
              type="button"
              {...pestanas.tab('ajustes')}
              class={cx(
                CAMPO_TACTIL,
                'sytue-focus-ring flex-1 border-b-2 py-2.5 text-center text-xs font-medium transition-colors',
                pestana === 'ajustes'
                  ? 'border-primary text-text font-semibold'
                  : 'text-text-muted hover:bg-bg-subtle hover:text-text border-transparent',
              )}
            >
              {t('editor.tabAdjustments')}
            </button>
            <button
              type="button"
              {...pestanas.tab('ia')}
              class={cx(
                CAMPO_TACTIL,
                'sytue-focus-ring flex flex-1 items-center justify-center gap-1.5 border-b-2 py-2.5 text-center text-xs font-medium transition-colors',
                pestana === 'ia'
                  ? 'border-primary text-text font-semibold'
                  : 'text-text-muted hover:bg-bg-subtle hover:text-text border-transparent',
              )}
            >
              <Icon name="ai" size={12} />
              <span>{t('editor.tabAi')}</span>
            </button>
          </div>

          {pestana === 'ajustes' ? (
            <div {...pestanas.panel} class="flex flex-col gap-4">
              <PanelDeAjustes
                t={t}
                locale={locale}
                persona={persona}
                h={h}
                recorte={recorte}
                fuente={fuenteVista}
                vista={vista}
                alEnderezar={setEnderezando}
              />

              {/* Selector de fondo del lienzo */}
              <div class="border-border flex flex-col gap-1.5 border-t pt-3 text-xs font-medium">
                <span class="text-text-muted flex items-center gap-1">
                  <Icon name="grid" size={13} />
                  <span>{t('editor.canvasBackground')}</span>
                </span>
                <div
                  class="grid grid-cols-2 gap-1.5"
                  role="group"
                  aria-label={t('editor.canvasBackground')}
                >
                  {FONDOS_DISPONIBLES.map((opcion) => (
                    <button
                      key={opcion}
                      type="button"
                      aria-pressed={fondo === opcion}
                      onClick={() => cambiarFondo(opcion)}
                      class={cx(
                        CAMPO_TACTIL,
                        'sytue-focus-ring rounded-control flex items-center gap-2 border px-2.5 py-1.5 text-xs transition-colors',
                        fondo === opcion
                          ? 'border-primary bg-selected text-primary-text font-semibold'
                          : 'border-border text-text hover:bg-bg-subtle',
                      )}
                    >
                      <MuestraFondo fondo={opcion} tamanyo="md" />
                      <span class="truncate">{t(`editor.bg_${opcion}`)}</span>
                    </button>
                  ))}
                </div>
              </div>
            </div>
          ) : (
            <div {...pestanas.panel} class="flex flex-col gap-4">
              <div>
                <h3 class="text-text flex items-center gap-1.5 text-sm font-semibold">
                  <Icon name="ai" size={14} />
                  <span>{t('editor.aiTitle')}</span>
                </h3>
                <p class="text-text-muted mt-0.5 text-xs">{t('editor.aiDescription')}</p>
              </div>

              {/* Formulario de prompt libre */}
              <div class="flex flex-col gap-2">
                <textarea
                  value={aiPrompt}
                  onInput={(e) => setAiPrompt((e.target as HTMLTextAreaElement).value)}
                  placeholder={t('editor.aiPromptPlaceholder')}
                  rows={3}
                  disabled={aiCargando}
                  class="sytue-focus-ring border-border bg-surface text-text placeholder:text-text-muted w-full resize-none rounded-sm border p-2 text-xs"
                />
                <Button
                  variant="primary"
                  size="sm"
                  onClick={() => void ejecutarEdicionIA(undefined, aiPrompt)}
                  loading={aiCargando}
                  disabled={!aiPrompt.trim() || aiCargando}
                >
                  <Icon name="ai" size={12} />
                  <span>{t('editor.aiApply')}</span>
                </Button>
              </div>

              {/* Acciones y transformaciones sugeridas */}
              <div class="flex flex-col gap-1.5">
                <span class="text-text-muted text-xs font-medium">{t('editor.aiPresets')}</span>
                <div class="grid grid-cols-2 gap-1.5">
                  {PREAJUSTES_IA.map((p) => (
                    <button
                      key={p.id}
                      type="button"
                      disabled={aiCargando}
                      onClick={() => void ejecutarEdicionIA(p.id)}
                      class={cx(
                        CAMPO_TACTIL,
                        'sytue-focus-ring border-border bg-surface text-text flex items-center justify-start rounded-sm border px-2.5 py-2 text-left text-xs transition-colors',
                        'hover:bg-bg-subtle disabled:pointer-events-none disabled:opacity-40',
                      )}
                    >
                      <span class="truncate">{t(p.labelKey)}</span>
                    </button>
                  ))}
                </div>
              </div>

              {/* Spinner durante procesamiento */}
              {aiCargando ? (
                <div class="bg-bg-subtle text-text-muted flex items-center justify-center gap-2 rounded-sm p-3 text-xs">
                  <Spinner label={t('editor.aiProcessing')} />
                  <span>{t('editor.aiProcessing')}</span>
                </div>
              ) : null}

              {/* Mensaje de error si falla */}
              {aiError ? <InlineHelp tone="danger">{aiError}</InlineHelp> : null}

              {/* Tarjeta de resultado con explicación de la IA */}
              {aiResultado ? (
                <div class="bg-bg-subtle border-border flex flex-col gap-2 rounded-sm border p-3 text-xs">
                  <div class="text-text flex flex-wrap items-center gap-x-2 gap-y-1 font-medium">
                    <span class="flex items-center gap-1">
                      <Icon name="ai" size={12} />
                      <span>{t('editor.aiResultTitle')}</span>
                    </span>
                    <button
                      type="button"
                      onClick={() => setPestana('ajustes')}
                      class={cx(
                        CAMPO_TACTIL,
                        'sytue-focus-ring text-primary ml-auto hover:underline pointer-coarse:px-2',
                      )}
                    >
                      {t('editor.aiViewManual')} →
                    </button>
                  </div>
                  <p class="text-text-muted leading-relaxed italic">«{aiResultado.explicacion}»</p>
                  <div class="flex flex-wrap gap-1 pt-1">
                    {DESLIZADORES.map((d) => {
                      const v = aiResultado.ajustes[d];
                      return v ? (
                        <span
                          key={d}
                          class="bg-surface border-border rounded border px-1.5 py-0.5 text-[11px] tabular-nums"
                        >
                          {t(ETIQUETA[d])} {conSigno.format(v)}
                        </span>
                      ) : null;
                    })}
                    {aiResultado.recorte ? (
                      <span class="bg-surface border-border rounded border px-1.5 py-0.5 text-[11px]">
                        {t('editor.crop')}
                      </span>
                    ) : null}
                  </div>
                </div>
              ) : null}
            </div>
          )}

          <p role="status" aria-live="polite" class="text-text-muted min-h-5 text-xs">
            {aviso}
          </p>
          <p class="text-text-muted mt-auto text-xs">
            {atajoDelSistema(t('editor.shortcuts'))} · {atajoDelSistema('Ctrl+Y')}{' '}
            {t('editor.redo').toLocaleLowerCase(locale)}
          </p>
        </aside>
      </div>
      {dialogoConfirmar}
    </div>
  );
}
