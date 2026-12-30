/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Grabar la narración, sobre la presentación en marcha: se graba mientras se presenta y cada
 * diapositiva se queda con su voz. Al pasar a otra, la toma se guarda en la que se deja y
 * empieza la de la nueva, sin soltar el micrófono. Con la voz va cuándo se enseñó cada paso de
 * sus animaciones, para que al presentarla salgan solas en su momento. Volver a pasar por una la
 * graba otra vez; por las que se cruza en un instante no deja nada (narracion.ts, TOMA_MIN).
 *
 * El micrófono se pide al pulsar «Grabar», nunca antes, y se suelta al parar o al salir.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import { grabarFlujo, type Cinta } from '@sytue/ui/browser/cinta';
import { medirNivel } from '@sytue/ui/browser/nivelMicro';
import { useT } from '../context';
import { EditorIcon, type EditorIconName } from '../icons';
import type { Slide } from '../types';
import { anotarMomento, comoGrabar, narracionDe, puedeGrabar, TOMA_MIN } from './narracion';
import { alternarPausa, fmtElapsed, transcurrido, type Cronometro } from './presentar';
import type { Narracion } from './useNarracion';

/** Lo grabado en una diapositiva: la voz, lo que dura y cuándo se enseñó cada paso. */
export interface Toma {
  audio: Blob;
  ms: number;
  pasos: number[];
}

type Fase = 'parada' | 'pidiendo' | 'grabando' | 'pausada';

interface EnMarcha {
  slide: string;
  cinta: Cinta;
  crono: Cronometro;
  pasos: number[];
}

/** ¿Sale algo grabando así? Lo que tarda en saberse son décimas. */
async function graba(flujo: MediaStream, grabadora: MediaRecorderOptions): Promise<boolean> {
  let decidir: (sale: boolean) => void = () => undefined;
  const sale = new Promise<boolean>((r) => (decidir = r));
  const cinta = grabarFlujo(flujo, {
    grabadora,
    cada: 100,
    alCrecer: (bytes) => bytes > 0 && decidir(true),
    alPararSola: () => decidir(false),
  });
  const reloj = window.setTimeout(() => decidir(false), 1500);
  const ok = await sale;
  window.clearTimeout(reloj);
  cinta.descartar();
  return ok;
}

/**
 * El primer formato que graba DE VERDAD. Que el navegador diga saber uno no basta: el AAC de
 * Chrome lo pone el sistema y, recién arrancado, ha llegado a devolver una grabación vacía sin
 * dar error. Se comprueba antes de decir «grabando», y no al acabar, con la voz ya perdida. Por
 * eso el preferido se prueba dos veces.
 */
async function formatoQueGraba(flujo: MediaStream): Promise<MediaRecorderOptions | undefined> {
  const [primero, ...demas] = comoGrabar((m) => MediaRecorder.isTypeSupported(m));
  for (const o of [primero!, primero!, ...demas])
    if (await graba(flujo.clone(), o).catch(() => false)) return o;
  return undefined;
}

function Boton(props: {
  icon: EditorIconName;
  label: string;
  disabled?: boolean;
  pressed?: boolean;
  onPress: () => void;
}): JSX.Element {
  return (
    <button
      type="button"
      class="rounded-control sytue-focus-ring inline-flex min-h-11 items-center gap-1.5 px-2.5 text-sm disabled:opacity-40"
      style={{
        color: 'white',
        background: props.pressed ? 'color-mix(in srgb, white 24%, transparent)' : 'transparent',
      }}
      disabled={props.disabled}
      aria-pressed={props.pressed}
      onClick={props.onPress}
    >
      <EditorIcon name={props.icon} size="md" />
      <span class="max-md:sr-only">{props.label}</span>
    </button>
  );
}

export function NarracionBarra(props: {
  slide: Slide;
  /** El paso de sus animaciones que se está enseñando. */
  paso: number;
  /** Protegida para quien graba: se pasa por ella sin grabarla. */
  bloqueada: boolean;
  /** La voz que ya tiene la diapositiva, para oírla antes de decidir si se repite. */
  voz: Narracion;
  /** Hay un micrófono abierto grabando: mientras, no suena ninguna voz. */
  alGrabar: (grabando: boolean) => void;
  onToma: (slideId: string, t: Toma) => void;
  onBorrar: (slideId: string) => void;
  /** Vuelve al principio de la diapositiva, con sus animaciones por enseñar. */
  onDesdeElPrincipio: () => void;
}): JSX.Element {
  const t = useT();
  const { slide, paso, bloqueada, voz } = props;
  const [fase, setFase] = useState<Fase>('parada');
  const [fallo, setFallo] = useState<'permiso' | 'micro' | null>(() =>
    puedeGrabar() ? null : 'micro',
  );
  const [nivel, setNivel] = useState(0);
  const [ms, setMs] = useState(0);
  const cajaRef = useRef<HTMLDivElement>(null);
  const flujoRef = useRef<MediaStream | null>(null);
  const formatoRef = useRef<MediaRecorderOptions>({});
  const tomaRef = useRef<EnMarcha | null>(null);
  const onToma = useUltimo(props.onToma);
  const alGrabar = useUltimo(props.alGrabar);

  /** Cierra la toma en marcha y, si es de verdad, la entrega a su diapositiva. */
  const cerrar = useCallback(
    (tirar = false): void => {
      const toma = tomaRef.current;
      tomaRef.current = null;
      if (!toma) return;
      const dura = transcurrido(toma.crono, Date.now());
      if (tirar || dura < TOMA_MIN) return toma.cinta.descartar();
      const { pasos } = toma;
      void toma.cinta
        .terminar()
        .then((audio) => onToma.current(toma.slide, { audio, ms: dura, pasos }));
    },
    [onToma],
  );
  /** Suelta el micrófono. Lo grabado hasta ahora se guarda, salvo que se tire. */
  const parar = useCallback(
    (tirar = false): void => {
      cerrar(tirar);
      flujoRef.current?.getTracks().forEach((p) => p.stop());
      flujoRef.current = null;
      setFase('parada');
      setNivel(0);
      alGrabar.current(false);
    },
    [cerrar, alGrabar],
  );
  /** Empieza la toma de una diapositiva. Cada una lleva su copia del flujo, porque la cinta
   *  suelta el suyo al terminar y el micrófono sigue para la siguiente. */
  const empezar = useCallback(
    (id: string, enPausa = false): void => {
      const flujo = flujoRef.current;
      if (!flujo) return;
      try {
        const cinta = grabarFlujo(flujo.clone(), {
          grabadora: formatoRef.current,
          alPararSola: () => parar(), // se ha desenchufado el micrófono: lo grabado vale
        });
        const ahora = Date.now();
        if (enPausa) cinta.pausar();
        tomaRef.current = {
          slide: id,
          cinta,
          crono: { inicio: ahora, pausa: enPausa ? ahora : null },
          pasos: [],
        };
        setMs(0);
      } catch {
        setFallo('micro');
        parar(true);
      }
    },
    [parar],
  );

  const grabar = async (): Promise<void> => {
    setFallo(null);
    setFase('pidiendo');
    let flujo: MediaStream;
    try {
      flujo = await navigator.mediaDevices.getUserMedia({
        audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true },
      });
    } catch (e) {
      const nombre = (e as { name?: string } | null)?.name;
      setFallo(nombre === 'NotAllowedError' || nombre === 'SecurityError' ? 'permiso' : 'micro');
      setFase('parada');
      return;
    }
    const formato = await formatoQueGraba(flujo);
    if (!cajaRef.current || !formato) {
      // Se ha salido mientras el navegador preguntaba, o no hay manera de grabar.
      flujo.getTracks().forEach((p) => p.stop());
      setFallo('micro');
      setFase('parada');
      return;
    }
    flujoRef.current = flujo;
    formatoRef.current = formato;
    alGrabar.current(true);
    setFase('grabando');
    props.onDesdeElPrincipio();
    if (!bloqueada) empezar(slide.id);
  };
  const pausar = (): void => {
    const toma = tomaRef.current;
    if (toma) {
      if (fase === 'grabando') toma.cinta.pausar();
      else toma.cinta.seguir();
      toma.crono = alternarPausa(toma.crono, Date.now());
    }
    setFase(fase === 'grabando' ? 'pausada' : 'grabando');
  };
  const repetir = (): void => {
    cerrar(true);
    props.onDesdeElPrincipio();
    if (fase === 'parada' || fase === 'pidiendo') void grabar();
    else {
      setFase('grabando');
      if (!bloqueada) empezar(slide.id);
    }
  };

  // Otra diapositiva: su toma se cierra y empieza la de la nueva, en pausa si se estaba en pausa.
  const faseRef = useUltimo(fase);
  const antesRef = useRef(slide.id);
  useEffect(() => {
    if (antesRef.current === slide.id) return;
    antesRef.current = slide.id;
    cerrar();
    setMs(0);
    if (faseRef.current === 'grabando' || faseRef.current === 'pausada') {
      if (!bloqueada) empezar(slide.id, faseRef.current === 'pausada');
    }
  }, [slide.id, bloqueada, cerrar, empezar, faseRef]);

  // Después del de arriba: llegando a otra diapositiva, el paso ya es de la toma nueva.
  useEffect(() => {
    const toma = tomaRef.current;
    if (toma?.slide === slide.id)
      toma.pasos = anotarMomento(toma.pasos, paso, transcurrido(toma.crono, Date.now()));
  }, [paso, slide.id]);

  // Salir de la presentación, por donde sea: lo grabado se guarda y el micrófono se suelta.
  useEffect(() => () => parar(), [parar]);

  const enMarcha = fase === 'grabando' || fase === 'pausada';
  useEffect(() => {
    if (!enMarcha || !flujoRef.current) return;
    const soltar = medirNivel(flujoRef.current, setNivel);
    const reloj = window.setInterval(() => {
      const toma = tomaRef.current;
      if (toma) setMs(transcurrido(toma.crono, Date.now()));
    }, 250);
    return () => {
      soltar();
      window.clearInterval(reloj);
    };
  }, [enMarcha]);

  const suya = narracionDe(slide);
  const dice = bloqueada
    ? t('slides.narration.locked')
    : fallo === 'permiso'
      ? t('slides.narration.denied')
      : fallo === 'micro'
        ? t('slides.narration.noMic')
        : fase === 'grabando'
          ? t('slides.narration.recording')
          : fase === 'pausada'
            ? t('slides.narration.paused')
            : suya
              ? t('slides.narration.has')
              : t('slides.narration.none');
  const dura = enMarcha && !bloqueada ? ms : (suya?.ms ?? 0);

  return (
    // Usar la barra no pasa de diapositiva ni le quita el teclado al visor.
    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions
    <div
      ref={cajaRef}
      role="group"
      aria-label={t('slides.narration.record')}
      class="fixed top-[max(0.75rem,var(--sytue-safe-top,0px))] left-1/2 flex max-w-[calc(100vw-1.5rem)] -translate-x-1/2 flex-wrap items-center justify-center gap-x-1 rounded-md px-2 py-1"
      style={{ background: 'color-mix(in srgb, black 78%, transparent)', color: 'white' }}
      onClick={(e) => e.stopPropagation()}
    >
      {!enMarcha ? (
        <Boton
          icon="record"
          label={t('slides.narration.start')}
          disabled={fase === 'pidiendo' || bloqueada || !puedeGrabar()}
          onPress={() => void grabar()}
        />
      ) : (
        <>
          <Boton icon="stopRec" label={t('macros.stop')} onPress={() => parar()} />
          <Boton
            icon={fase === 'pausada' ? 'record' : 'pause'}
            label={t(fase === 'pausada' ? 'slides.presenter.resume' : 'slides.presenter.pause')}
            onPress={pausar}
          />
        </>
      )}
      {(enMarcha || suya) && (
        <Boton
          icon="refresh"
          label={t('slides.narration.redo')}
          disabled={bloqueada || fase === 'pidiendo'}
          onPress={repetir}
        />
      )}
      {!enMarcha && suya && (
        <Boton
          icon={voz.estado === 'sonando' ? 'pause' : 'play'}
          label={t(voz.estado === 'sonando' ? 'slides.narration.quiet' : 'slides.narration.listen')}
          onPress={voz.alternar}
        />
      )}
      {(enMarcha || suya) && (
        <Boton
          icon="trash"
          label={t('slides.narration.remove')}
          disabled={bloqueada}
          onPress={() => {
            // Grabando, se tira también lo que se lleva; si no, volvería al cambiar.
            if (enMarcha) parar(true);
            if (suya) props.onBorrar(slide.id);
          }}
        />
      )}
      <span class="flex items-center gap-2 px-2 text-sm">
        {enMarcha && (
          // El nivel, para ver que el micrófono oye; quien no lo ve tiene el estado en texto.
          <span
            aria-hidden="true"
            class="block h-1.5 w-14 overflow-hidden rounded-full"
            style={{ background: 'color-mix(in srgb, white 25%, transparent)' }}
          >
            <span
              class="block h-full rounded-full"
              style={{
                width: `${fase === 'grabando' ? Math.round(nivel * 100) : 0}%`,
                background: 'white',
              }}
            />
          </span>
        )}
        <span role="status">{dice}</span>
        {dura > 0 && <span class="tabular-nums">{fmtElapsed(dura)}</span>}
      </span>
    </div>
  );
}
