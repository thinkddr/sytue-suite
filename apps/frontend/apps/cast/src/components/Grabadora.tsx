/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Grabar la pantalla y la cámara sin emitir: se elige qué, se graba, se ve, se recortan
 * los extremos y se da a «Subir». Nada se abre ni se graba sin pulsar; mientras graba se
 * ve siempre; y nada se sube desde aquí: lo grabado va a «Antes de subir», donde lo sube
 * el botón de siempre.
 *
 * Cámara, micrófono y pantalla se sueltan al terminar, al descartar, al cerrar el diálogo
 * y si algo falla: los tiene `useFuentes`, y desmontar esto los suelta.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  FieldGroup,
  Modal,
  Spinner,
  formatBytes,
  useAvisoAlSalir,
  useConfirm,
} from '@sytue/ui';
import { grabarFlujo, type Cinta as CintaEnMarcha } from '@sytue/ui/browser/cinta';
import { formatDateTime, translate, type Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import { mezclar } from '../client/mezcla.js';
import { useFuentes } from '../client/useFuentes.js';
import { duracion } from '../lib/formato.js';
import { leerWebm, principioDe, recortar, type Cinta } from '../lib/webm.js';
import { Aparatos, BotonesDeFuentes, Previa } from './ControlesDeFuentes.js';

/** Media hora o un giga, lo que llegue antes: se guarda en la memoria del navegador. */
export const TOPE_MIN = 30;
export const TOPE_BYTES = 1024 ** 3;

/** VP8 el primero: es lo que menos cuesta codificar mientras se usa el equipo. */
const FORMATOS = ['video/webm;codecs=vp8,opus', 'video/webm', 'video/mp4'];

/** Un fotograma completo cada dos segundos: es la precisión del corte de delante. */
const COMPLETO_CADA_MS = 2000;

type Paso = 'antesala' | 'grabando' | 'procesando' | 'revisar';

interface Grabado {
  blob: Blob;
  url: string;
  /** Sus fotogramas; null si el navegador no graba en WebM y no se puede recortar. */
  cinta: Cinta | null;
}

export function Grabadora({
  t,
  locale,
  usar,
  cerrar,
}: {
  t: T;
  locale: Locale;
  usar: (f: File) => void;
  cerrar: () => void;
}): JSX.Element {
  const id = useId();
  const { confirmar, dialogo } = useConfirm();
  const [paso, setPaso] = useState<Paso>('antesala');
  const [error, setError] = useState(false);
  const [segundos, setSegundos] = useState(0);
  const [tope, setTope] = useState(false);
  const [grabado, setGrabado] = useState<Grabado | null>(null);
  const [desde, setDesde] = useState(0);
  const [hasta, setHasta] = useState(0);
  const cintaRef = useRef<{ cinta: CintaEnMarcha; cerrar: () => void } | null>(null);
  const conPantalla = useRef(false);
  const visor = useRef<HTMLVideoElement>(null);
  const fuentes = useFuentes({ medir: paso === 'antesala' });

  // Lo grabado solo está en la memoria de la pestaña: salir lo pierde.
  useAvisoAlSalir(paso !== 'antesala');
  // Al desmontar a media grabación: `useFuentes` suelta los aparatos y esto, la cinta.
  useEffect(
    () => () => {
      cintaRef.current?.cinta.descartar();
      cintaRef.current?.cerrar();
    },
    [],
  );
  const url = grabado?.url;
  useEffect(() => {
    if (!url) return undefined;
    return () => URL.revokeObjectURL(url);
  }, [url]);

  const parar = async (porTope = false): Promise<void> => {
    const en = cintaRef.current;
    if (!en) return;
    cintaRef.current = null;
    setTope(porTope);
    setPaso('procesando');
    try {
      const blob = await en.cinta.terminar();
      en.cerrar();
      fuentes.soltar();
      const cinta = blob.type.includes('webm')
        ? leerWebm(new Uint8Array(await blob.arrayBuffer()))
        : null;
      if (!blob.size) throw new Error('sin imagen');
      // Reescrito entero lleva la duración, y el visor puede moverse por él.
      const visto = cinta ? new Blob(recortar(cinta) as BlobPart[], { type: 'video/webm' }) : blob;
      setDesde(0);
      setHasta(cinta?.duracionMs ?? 0);
      setGrabado({ blob: visto, url: URL.createObjectURL(visto), cinta });
      setPaso('revisar');
    } catch {
      en.cerrar();
      fuentes.soltar();
      setError(true);
      setPaso('antesala');
    }
  };
  // Los avisos de la cinta y del reloj llegan fuera del render que los puso.
  const pararRef = useRef(parar);
  useEffect(() => {
    pararRef.current = parar;
  });

  const empezar = (): void => {
    setError(false);
    setSegundos(0);
    let desmontar = (): void => undefined;
    try {
      const m = mezclar(fuentes);
      desmontar = m.cerrar;
      const formato = FORMATOS.find((f) => MediaRecorder.isTypeSupported(f));
      const opciones: MediaRecorderOptions & { videoKeyFrameIntervalDuration: number } = {
        ...(formato ? { mimeType: formato } : {}),
        videoBitsPerSecond: 3_000_000,
        // Chrome; los demás lo ignoran y el corte es menos fino.
        videoKeyFrameIntervalDuration: COMPLETO_CADA_MS,
      };
      cintaRef.current = {
        cerrar: desmontar,
        cinta: grabarFlujo(m.flujo, {
          grabadora: opciones,
          cada: 1000,
          alCrecer: (b) => {
            if (b >= TOPE_BYTES) void pararRef.current(true);
          },
          alPararSola: () => void pararRef.current(),
        }),
      };
      conPantalla.current = Boolean(fuentes.pantalla);
      setPaso('grabando');
    } catch {
      desmontar();
      fuentes.soltar();
      setError(true);
    }
  };

  useEffect(() => {
    if (paso !== 'grabando') return undefined;
    const inicio = Date.now();
    const reloj = setInterval(() => {
      const s = Math.floor((Date.now() - inicio) / 1000);
      setSegundos(s);
      if (s >= TOPE_MIN * 60) void pararRef.current(true);
    }, 500);
    return () => clearInterval(reloj);
  }, [paso]);
  // Se dejó de compartir desde el navegador: es terminar, no seguir con la cara sola.
  const hayPantalla = Boolean(fuentes.pantalla);
  useEffect(() => {
    if (paso === 'grabando' && conPantalla.current && !hayPantalla) void pararRef.current();
  }, [paso, hayPantalla]);

  const seguro = async (): Promise<boolean> =>
    paso === 'antesala' ||
    (await confirmar({
      titulo: t('record.discardTitle'),
      mensaje: t('record.discardBody'),
      confirmLabel: t('upload.prepare.discard'),
      tone: 'danger',
    }));
  const salir = async (): Promise<void> => {
    if (await seguro()) cerrar();
  };
  const otraVez = async (): Promise<void> => {
    if (!(await seguro())) return;
    setGrabado(null);
    setPaso('antesala');
  };

  const entregar = (): void => {
    if (!grabado) return;
    const { cinta, blob } = grabado;
    const entera = !cinta || (desde === 0 && hasta >= cinta.duracionMs);
    const final = entera
      ? blob
      : new Blob(recortar(cinta, desde, hasta) as BlobPart[], { type: 'video/webm' });
    const tipo = final.type.split(';')[0]!;
    const cuando = formatDateTime(locale, new Date()).replace(/[/\\:]/g, '-');
    usar(
      new File(
        [final],
        `${t('record.fileName', { date: cuando })}.${tipo === 'video/mp4' ? 'mp4' : 'webm'}`,
        {
          type: tipo,
        },
      ),
    );
  };

  const principio = useMemo(
    () => (grabado?.cinta ? principioDe(grabado.cinta, desde) : 0),
    [grabado, desde],
  );
  const mover = (cual: 'desde' | 'hasta', ms: number): void => {
    // Al menos un segundo entre los dos: un corte vacío no se puede subir.
    const v =
      cual === 'desde' ? Math.max(0, Math.min(ms, hasta - 1000)) : Math.max(ms, desde + 1000);
    if (cual === 'desde') setDesde(v);
    else setHasta(v);
    if (visor.current) visor.current.currentTime = v / 1000;
  };

  const cancelar = translate(locale, 'ui.cancel');
  return (
    <Modal
      open
      onClose={() => void salir()}
      title={t('record.title')}
      size="lg"
      dismissable={false}
      footer={
        paso === 'antesala' ? (
          <>
            <Button variant="secondary" onClick={cerrar}>
              {cancelar}
            </Button>
            <Button
              variant="primary"
              disabled={!fuentes.camara && !fuentes.pantalla}
              onClick={empezar}
            >
              {t('record.start')}
            </Button>
          </>
        ) : paso === 'grabando' ? (
          <Button variant="danger" onClick={() => void parar()}>
            {t('record.stop')}
          </Button>
        ) : paso === 'revisar' ? (
          <>
            <Button variant="ghost" onClick={() => void otraVez()} class="sm:mr-auto">
              {t('record.again')}
            </Button>
            <Button variant="secondary" onClick={() => void salir()}>
              {t('upload.prepare.discard')}
            </Button>
            <Button variant="primary" onClick={entregar}>
              {t('record.use')}
            </Button>
          </>
        ) : null
      }
    >
      <div class="flex flex-col gap-4">
        {paso === 'antesala' || paso === 'grabando' ? (
          <>
            <Previa t={t} fuentes={fuentes}>
              {paso === 'grabando' ? (
                <span
                  data-grabando
                  class="bg-danger absolute top-3 left-3 inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 text-xs font-semibold text-white tabular-nums"
                >
                  <span
                    class="h-1.5 w-1.5 animate-pulse rounded-full bg-white motion-reduce:animate-none"
                    aria-hidden="true"
                  />
                  <span role="status">{t('record.recording')}</span>
                  <span role="timer">
                    {duracion(segundos * 1000)} / {duracion(TOPE_MIN * 60_000)}
                  </span>
                </span>
              ) : null}
            </Previa>
            {paso === 'antesala' ? (
              <>
                <BotonesDeFuentes t={t} fuentes={fuentes} />
                <Aparatos t={t} fuentes={fuentes} />
                <p class="text-text-muted text-xs">{t('record.hint', { count: TOPE_MIN })}</p>
              </>
            ) : null}
            {error ? (
              <p class="text-danger-text text-sm" role="alert">
                {t('record.error')}
              </p>
            ) : null}
          </>
        ) : null}
        {paso === 'procesando' ? (
          <div class="flex aspect-video items-center justify-center" role="status">
            <Spinner label={t('status.processing')} />
          </div>
        ) : null}
        {paso === 'revisar' && grabado ? (
          <>
            {/* oxlint-disable-next-line jsx-a11y/media-has-caption -- es lo que se acaba de grabar */}
            <video
              ref={visor}
              src={grabado.url}
              controls
              playsInline
              aria-label={t('studio.browser.preview')}
              class="aspect-video w-full rounded-md bg-black object-contain"
            />
            {tope ? (
              <p class="text-text-muted text-sm" role="status">
                {t('record.limitReached')}
              </p>
            ) : null}
            {grabado.cinta && grabado.cinta.duracionMs > 1000 ? (
              <div class="grid gap-4 sm:grid-cols-2">
                <Extremo
                  id={`${id}-desde`}
                  rotulo={t('record.trimStart')}
                  // El sitio de verdad del corte, no el pedido: ver `principioDe`.
                  valor={desde}
                  texto={duracion(principio)}
                  max={grabado.cinta.duracionMs}
                  alMover={(ms) => mover('desde', ms)}
                />
                <Extremo
                  id={`${id}-hasta`}
                  rotulo={t('record.trimEnd')}
                  valor={hasta}
                  texto={duracion(hasta)}
                  max={grabado.cinta.duracionMs}
                  alMover={(ms) => mover('hasta', ms)}
                />
              </div>
            ) : null}
            <p class="text-text-muted text-xs">
              {formatBytes(locale, grabado.blob.size)} · {t('record.hint', { count: TOPE_MIN })}
            </p>
          </>
        ) : null}
      </div>
      {dialogo}
    </Modal>
  );
}

function Extremo({
  id,
  rotulo,
  valor,
  texto,
  max,
  alMover,
}: {
  id: string;
  rotulo: string;
  valor: number;
  texto: string;
  max: number;
  alMover: (ms: number) => void;
}): JSX.Element {
  return (
    <FieldGroup label={`${rotulo} · ${texto}`} htmlFor={id}>
      <input
        id={id}
        type="range"
        min={0}
        max={max}
        step={100}
        value={valor}
        aria-valuetext={texto}
        onInput={(e) => alMover(Number(e.currentTarget.value))}
        class="sytue-focus-ring accent-primary w-full pointer-coarse:min-h-[max(44px,2.75rem)]"
      />
    </FieldGroup>
  );
}
