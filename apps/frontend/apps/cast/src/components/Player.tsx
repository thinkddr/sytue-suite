/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Player — el reproductor de vídeo bajo demanda.
 *
 * HLS con calidad automática: nativo donde el navegador lo reproduce solo (Safari,
 * que además lo hace mejor que cualquier biblioteca), y hls.js en el resto, cargado
 * a demanda para que una página sin vídeo no pague sus ~400 KB. Si no hay HLS pero
 * sí WebM (la derivada de la app nativa), se reproduce el WebM tal cual.
 *
 * Controles propios sobre el `<video>` (los nativos cambian en cada navegador y no
 * se pueden traducir): reproducir, posición, volumen, velocidad, calidad, imagen dentro
 * de imagen y pantalla completa. Teclado dentro del reproductor, como en cualquiera:
 * espacio o K reproduce y pausa, ←/→ mueven 5 s y J/L 10 s, Inicio y Fin van al
 * principio y al final, 0–9 al 0 %–90 % (lib/marcas.ts), < y > bajan y suben la
 * velocidad, «,» y «.» van fotograma a fotograma en pausa, F pantalla completa, M
 * silencio, P imagen dentro de imagen, T modo cine. En la página de un vídeo
 * (`teclasDePagina`) las que no mueven la página valen también con el foco fuera, salvo
 * escribiendo. Las cuenta la hoja de «?» (lib/atajos.ts).
 *
 * «Repetir», en el menú de la velocidad, vuelve a empezar al acabar (el `loop` del
 * `<video>`). Y `inicio` (el «?t=» de un enlace compartido) manda sobre lo recordado.
 *
 * La velocidad (0,5× a 2×, lib/velocidad.ts) vale para cualquier fuente —hls.js, HLS
 * nativo o WebM—, porque es del `<video>` y no del flujo. Solo existe aquí: el directo
 * (LivePlayer) va en vivo y no tiene a qué adelantarse. Cada cambio se anuncia en una
 * región viva, que con la tecla no hay menú que lo enseñe.
 *
 * La calidad, con hls.js: «Automática» (la de hls.js, que no pasa del tamaño del
 * reproductor y baja si la red no llega) o una fija de las que trae el master, que son
 * las que el vídeo tiene generadas. Con HLS nativo (Safari) el navegador decide solo y
 * no hay menú, como tampoco con el WebM de respaldo. El escritorio ofrece lo mismo con
 * sus WebM (apps/fyne/apps/cast/calidad_ver.go).
 *
 * Con `reanudar`, el vídeo sigue donde esa persona lo dejó en este navegador
 * (lib/reanudar.ts): al cargar salta allí, lo dice en la región viva y ofrece «Empezar
 * desde el principio». La posición se guarda cada 5 s mientras suena, al pausar, al
 * acabar (que la olvida) y al salir de la página.
 *
 * Con persona, la velocidad, el volumen y la calidad son los del último vídeo
 * (lib/gustos.ts). «Más opciones» guarda o copia el fotograma, repite un tramo A–B, pone
 * unos subtítulos del dispositivo —texto pintado encima, nunca HTML— y para el vídeo a
 * una hora o al acabar.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { Button, Icon, Spinner, cx, esAtajoDeApp, useMobileBack } from '@sytue/ui';
import { formatNumber } from '@sytue/i18n';
import { useI18n } from '@sytue/i18n/preact';
import type { T } from '../i18n/index.js';
import { duracion } from '../lib/formato.js';
import { etiqueta } from '../lib/calidades.js';
import { VELOCIDADES, siguiente } from '../lib/velocidad.js';
import { CADA_MS, desde, leer, recordar } from '../lib/reanudar.js';
import { capituloEn, capituloVecino, destinoDeTecla, type Capitulo } from '../lib/marcas.js';
import { anotarGusto, calidadPara, leerGustos } from '../lib/gustos.js';
import { SIN_TRAMO, marcarTramo, vueltaDeTramo, type Tramo } from '../lib/tramo.js';
import {
  MAX_SUBTITULOS,
  decodificar,
  fraseEn,
  leerSubtitulos,
  type Frase,
} from '../lib/subtitulos.js';
import { MINUTOS, guardarApagado, leerApagado, type Apagado } from '../lib/apagado.js';
import {
  FotogramaBloqueado,
  copiarFotograma,
  guardarFotograma,
  puedeCopiarImagen,
} from '../client/fotograma.js';
import { MenuDelPlayer, Opcion, SeparadorDelMenu } from './MenuDelPlayer.js';

/** Lo mínimo de hls.js que usa el menú de calidad. */
interface NivelesHls {
  levels: { height: number }[];
  currentLevel: number;
}

export interface PlayerProps {
  t: T;
  /** URL del master HLS (ya por el proxy de la app). */
  hls: string | null;
  /** WebM de respaldo si no hay HLS. */
  webm?: string | null;
  poster?: string | null;
  /** La duración que ya se sabe por la ficha, hasta que el vídeo cargue la suya. */
  duracionMs?: number | null;
  titulo: string;
  autoplay?: boolean;
  /**
   * Seguir donde lo dejó esta persona y recordar dónde lo deja. Sin él (sin sesión, la
   * gestión del póster, la inserción) siempre empieza de cero y no se guarda nada.
   */
  reanudar?: { persona: string; video: string } | null;
  /** El segundo en que empezar (el «?t=» de un enlace): manda sobre `reanudar`. */
  inicio?: number | null;
  /** Los capítulos de la descripción: marcas en la barra, y anterior y siguiente. */
  capitulos?: readonly Capitulo[];
  /** Repetir desde el principio, y sin sonido (el reproductor insertado que arranca solo). */
  bucle?: boolean;
  mudo?: boolean;
  /** Las teclas responden también con el foco en la página, fuera del reproductor. */
  teclasDePagina?: boolean;
  /** El modo cine de la página; sin él no se ofrece. */
  cine?: { activo: boolean; alternar: () => void } | null;
  /** Ha acabado y no se repite: la página puede seguir con otro. */
  alAcabar?: (() => void) | undefined;
  /** El temporizador de apagado ha saltado. */
  alApagar?: (() => void) | undefined;
  /** Lo que la página pinta encima («A continuación…»), también a pantalla completa. */
  encima?: ComponentChildren;
  /** Para quien necesita el `<video>` (el póster de un fotograma). */
  alVideo?: (v: HTMLVideoElement | null) => void;
  class?: string;
}

const PASO_S = 5;
const OCULTAR_MS = 2500;
/** Lo que se ve un aviso corto encima del vídeo. */
const AVISO_MS = 3500;
/** Las teclas que valen con el foco en la página: las que no la desplazan ni pulsan nada. */
const DE_PAGINA = /^(?:[0-9jklmfpt,.<>]|Arrow(?:Left|Right))$/i;
/** El paso de un fotograma mientras no se ha medido: 30 por segundo. */
const PASO_FOTOGRAMA_S = 1 / 30;

export function Player({
  t,
  hls,
  webm,
  poster,
  duracionMs = null,
  titulo,
  autoplay = false,
  reanudar = null,
  inicio = null,
  capitulos = [],
  bucle = false,
  mudo = false,
  teclasDePagina = false,
  cine = null,
  alAcabar,
  alApagar,
  encima,
  alVideo,
  class: cls,
}: PlayerProps): JSX.Element {
  const marco = useRef<HTMLDivElement>(null);
  const video = useRef<HTMLVideoElement>(null);
  const [error, setError] = useState(false);
  const [cargando, setCargando] = useState(true);
  const [reproduciendo, setReproduciendo] = useState(false);
  const [tiempo, setTiempo] = useState(0);
  const [total, setTotal] = useState(0);
  const [cargado, setCargado] = useState(0);
  const [volumen, setVolumen] = useState(1);
  const [silencio, setSilencio] = useState(mudo);
  const [completa, setCompleta] = useState(false);
  const [visibles, setVisibles] = useState(true);
  // Calidad: las alturas del master (de mayor a menor, con su índice en hls.js), la
  // elegida (-1, Automática), la que suena, y si el menú está abierto.
  const [niveles, setNiveles] = useState<{ altura: number; indice: number }[]>([]);
  const [nivel, setNivel] = useState(-1);
  const [sonando, setSonando] = useState(0);
  const [menuCalidad, setMenuCalidad] = useState(false);
  // Velocidad: la del `<video>` (se lee de vuelta en `ratechange`), si el menú está
  // abierto y lo último que se anunció (null hasta el primer cambio: al cargar no se
  // dice nada).
  const [velocidad, setVelocidad] = useState(1);
  const [menuVelocidad, setMenuVelocidad] = useState(false);
  const [repetir, setRepetir] = useState(bucle);
  const [anuncio, setAnuncio] = useState<string | null>(null);
  // Lo de «Más opciones»: el tramo A–B, los subtítulos abiertos, el temporizador y el
  // aviso corto que se ve encima (en pantalla completa un aviso de la página no se vería).
  const [menuMas, setMenuMas] = useState(false);
  const [tramo, setTramo] = useState<Tramo>(SIN_TRAMO);
  const [subtitulos, setSubtitulos] = useState<{ nombre: string; frases: Frase[] } | null>(null);
  const [apagado, setApagado] = useState<Apagado | null>(null);
  const [aviso, setAviso] = useState<string | null>(null);
  const esperaAviso = useRef<ReturnType<typeof setTimeout> | null>(null);
  const ficheroRef = useRef<HTMLInputElement>(null);
  const botonMasRef = useRef<HTMLButtonElement>(null);
  const pasoFotograma = useRef(Number.POSITIVE_INFINITY);
  // La altura que esta persona eligió en otro vídeo; se busca al llegar el master.
  const calidadGusto = useRef(0);
  // Reanudar: el segundo al que saltar cuando cargue (se gasta al saltar), el que se
  // ofrece deshacer con «Empezar desde el principio», si ya sonó alguna vez (el botón
  // grande de reproducir sigue mientras no) y lo último que se vio, para guardarlo al
  // salir aunque el `<video>` ya no tenga fuente.
  const pendiente = useRef<number | null>(null);
  const [retomado, setRetomado] = useState<number | null>(null);
  const [yaSono, setYaSono] = useState(false);
  const visto = useRef<{ s: number; t: number; guardado: number } | null>(null);
  const persona = reanudar?.persona ?? null;
  const idVideo = reanudar?.video ?? null;
  const { locale } = useI18n();
  const hlsRef = useRef<NivelesHls | null>(null);
  // Los botones que abren cada menú: al elegir o con Escape el foco vuelve a ellos, que
  // la opción enfocada desaparece con el menú y el foco caería al `body`, fuera del
  // reproductor (sus teclas dejarían de funcionar).
  const botonVelocidadRef = useRef<HTMLButtonElement>(null);
  const botonCalidadRef = useRef<HTMLButtonElement>(null);
  const temporizador = useRef<ReturnType<typeof setTimeout> | null>(null);
  const hayPip = typeof document !== 'undefined' && 'pictureInPictureEnabled' in document;

  useMobileBack(menuCalidad && niveles.length > 1, () => setMenuCalidad(false));
  useMobileBack(menuVelocidad, () => setMenuVelocidad(false));
  useMobileBack(menuMas, () => setMenuMas(false));

  /** Lo dice en la región viva y lo enseña un momento encima del vídeo. */
  const avisar = useCallback((texto: string) => {
    setAnuncio(texto);
    setAviso(texto);
    if (esperaAviso.current) clearTimeout(esperaAviso.current);
    esperaAviso.current = setTimeout(() => setAviso(null), AVISO_MS);
  }, []);
  useEffect(
    () => () => {
      if (esperaAviso.current) clearTimeout(esperaAviso.current);
    },
    [],
  );

  useEffect(() => {
    alVideo?.(video.current);
    return () => alVideo?.(null);
    // Solo al montar: el `<video>` es el mismo toda la vida del componente.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Dónde se quedó: se lee antes de poner la fuente, que es al cargarla cuando se salta.
  useEffect(() => {
    pendiente.current =
      inicio ?? (persona && idVideo ? desde(leer(persona), idVideo, Date.now()) : null);
    visto.current = null;
    setRetomado(null);
  }, [persona, idVideo, inicio]);

  /** Guarda lo último que se vio, si hay algo que guardar. */
  const guardarYa = useCallback(() => {
    const u = visto.current;
    if (!persona || !idVideo || !u) return;
    u.guardado = Date.now();
    recordar(persona, idVideo, u.s, u.t);
  }, [persona, idVideo]);

  // Al salir de la página (cerrar la pestaña, ir a otra) y al desmontar.
  useEffect(() => {
    if (!persona || !idVideo) return undefined;
    window.addEventListener('pagehide', guardarYa);
    return () => {
      window.removeEventListener('pagehide', guardarYa);
      guardarYa();
    };
  }, [guardarYa, persona, idVideo]);

  // Como lo dejó en el último vídeo. Antes de poner la fuente: `load()` vuelve a la
  // velocidad por defecto, y la calidad se busca al llegar el master.
  useEffect(() => {
    const v = video.current;
    if (!v) return;
    if (mudo) v.muted = true;
    if (!persona) return;
    const g = leerGustos(persona);
    v.volume = g.volumen;
    v.muted = g.silencio;
    v.defaultPlaybackRate = g.velocidad;
    v.playbackRate = g.velocidad;
    setVolumen(g.volumen);
    setSilencio(g.silencio);
    setVelocidad(g.velocidad);
    calidadGusto.current = g.calidad;
    setApagado(leerApagado(Date.now()));
  }, [persona, mudo]);

  // El temporizador: a su hora para el vídeo, esté la pestaña delante o no.
  useEffect(() => {
    if (!apagado || apagado === 'final') return undefined;
    const id = setTimeout(
      () => {
        video.current?.pause();
        setApagado(null);
        guardarApagado(null);
        avisar(t('player.timerDone'));
        alApagar?.();
      },
      Math.max(0, apagado.hasta - Date.now()),
    );
    return () => clearTimeout(id);
    // Solo al cambiar la hora: `t` y `alApagar` se rehacen en cada render.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [apagado]);

  // Lo que dura un fotograma de ESTE vídeo, para «,» y «.»: nadie lo dice, así que se mide
  // con los primeros que se pintan (el hueco más corto; los demás son fotogramas perdidos).
  useEffect(() => {
    const v = video.current;
    if (!v || typeof v.requestVideoFrameCallback !== 'function') return undefined;
    let antes: number | null = null;
    let quedan = 40;
    const medir = (_: number, m: { mediaTime: number }): void => {
      const hueco = antes === null ? 0 : m.mediaTime - antes;
      antes = m.mediaTime;
      if (hueco > 0.005) pasoFotograma.current = Math.min(pasoFotograma.current, hueco);
      if (--quedan > 0) id = v.requestVideoFrameCallback(medir);
    };
    let id = v.requestVideoFrameCallback(medir);
    return () => v.cancelVideoFrameCallback(id);
  }, [hls, webm]);

  // La fuente: nativo, hls.js o WebM.
  useEffect(() => {
    const v = video.current;
    if (!v) return undefined;
    setError(false);
    setCargando(true);
    let destruir: (() => void) | undefined;
    let vivo = true;
    if (hls && v.canPlayType('application/vnd.apple.mpegurl')) {
      v.src = hls;
    } else if (hls) {
      void import('hls.js')
        .then(({ default: Hls }) => {
          if (!vivo) return;
          if (!Hls.isSupported()) {
            if (webm) v.src = webm;
            else setError(true);
            return;
          }
          // `capLevelToPlayerSize`: no bajar 1080p para un reproductor de 360 px
          // de ancho. El resto de la escalera la decide el ABR de hls.js.
          const h = new Hls({ capLevelToPlayerSize: true, startLevel: -1 });
          h.on(Hls.Events.ERROR, (_e, datos) => {
            if (!datos.fatal) return;
            if (datos.type === Hls.ErrorTypes.MEDIA_ERROR) h.recoverMediaError();
            else setError(true);
          });
          h.on(Hls.Events.MANIFEST_PARSED, () => {
            const hay = h.levels
              .map((l, indice) => ({ altura: l.height, indice }))
              .filter((l) => l.altura > 0)
              .sort((a, b) => b.altura - a.altura);
            setNiveles(hay);
            const altura = calidadPara(
              calidadGusto.current,
              hay.map((l) => l.altura),
            );
            const elegido = hay.find((l) => l.altura === altura);
            if (!elegido || hay.length < 2) return;
            h.currentLevel = elegido.indice;
            setNivel(elegido.indice);
          });
          h.on(Hls.Events.LEVEL_SWITCHED, (_e, datos) => {
            setSonando(h.levels[datos.level]?.height ?? 0);
          });
          h.loadSource(hls);
          h.attachMedia(v);
          hlsRef.current = h;
          destruir = () => {
            hlsRef.current = null;
            h.destroy();
          };
        })
        .catch(() => setError(true));
    } else if (webm) {
      v.src = webm;
    } else {
      setError(true);
    }
    return () => {
      vivo = false;
      setNiveles([]);
      setNivel(-1);
      destruir?.();
      v.removeAttribute('src');
      v.load();
    };
  }, [hls, webm]);

  // Pantalla completa: el estado lo da el documento (Esc también sale).
  useEffect(() => {
    const act = (): void => setCompleta(document.fullscreenElement === marco.current);
    document.addEventListener('fullscreenchange', act);
    return () => document.removeEventListener('fullscreenchange', act);
  }, []);

  const mostrar = useCallback(() => {
    setVisibles(true);
    if (temporizador.current) clearTimeout(temporizador.current);
    temporizador.current = setTimeout(() => {
      if (!video.current?.paused) setVisibles(false);
    }, OCULTAR_MS);
  }, []);
  useEffect(
    () => () => {
      if (temporizador.current) clearTimeout(temporizador.current);
    },
    [],
  );

  const alternar = (): void => {
    const v = video.current;
    if (!v) return;
    if (v.paused) void v.play().catch(() => undefined);
    else v.pause();
  };
  const mover = (s: number): void => {
    const v = video.current;
    if (!v || !Number.isFinite(v.duration)) return;
    v.currentTime = Math.min(Math.max(v.currentTime + s, 0), v.duration);
  };
  const alternarSilencio = (): void => {
    const v = video.current;
    if (v) v.muted = !v.muted;
  };
  const alternarCompleta = (): void => {
    if (document.fullscreenElement) void document.exitFullscreen();
    else void marco.current?.requestFullscreen?.();
  };
  /** «1,5×» en el idioma de la página; la normal, con su nombre. */
  const textoVelocidad = (r: number): string =>
    r === 1 ? t('player.speedNormal') : `${formatNumber(locale, r)}×`;
  /**
   * Fija la velocidad y la anuncia. También la por defecto del `<video>`: `load()`
   * (cambiar de fuente, recuperarse de un error) devuelve `playbackRate` a ella, y
   * quien eligió 1,5× no espera volver a 1× por eso.
   */
  const elegirVelocidad = (r: number): void => {
    setMenuVelocidad(false);
    const v = video.current;
    if (!v) return;
    v.defaultPlaybackRate = r;
    v.playbackRate = r;
    setVelocidad(r);
    anotarGusto(persona, { velocidad: r });
    setAnuncio(t('player.speedNow', { rate: `${formatNumber(locale, r)}×` }));
  };
  /** Una calidad fija (su índice en hls.js) o -1 para «Automática». Cambia ya. */
  const elegirNivel = (indice: number): void => {
    const h = hlsRef.current;
    setMenuCalidad(false);
    if (!h) return;
    h.currentLevel = indice;
    setNivel(indice);
    anotarGusto(persona, { calidad: niveles.find((n) => n.indice === indice)?.altura ?? 0 });
  };
  const pip = (): void => {
    const v = video.current;
    if (!v) return;
    if (document.pictureInPictureElement) void document.exitPictureInPicture();
    else void v.requestPictureInPicture?.().catch(() => undefined);
  };

  const irACapitulo = (sentido: 1 | -1): void => {
    const v = video.current;
    const s = v ? capituloVecino(capitulos, v.currentTime, sentido) : null;
    if (!v || s === null) return;
    v.currentTime = s;
    setAnuncio(capitulos[capituloEn(capitulos, s)]!.titulo);
  };
  const minuto = (s: number): string => duracion(s * 1000);
  /** A, B y fuera: lo que toca según cómo esté el tramo. */
  const alternarTramo = (): void => {
    const v = video.current;
    setMenuMas(false);
    if (!v) return;
    const nuevo = marcarTramo(tramo, v.currentTime);
    setTramo(nuevo);
    if (nuevo.a === null) avisar(t('player.loopOff'));
    else if (nuevo.b === null) avisar(`${t('player.loopStart')}: ${minuto(nuevo.a)}`);
    else avisar(`${t('player.loop')}: ${minuto(nuevo.a)}–${minuto(nuevo.b)}`);
  };
  const elegirApagado = (nuevo: Apagado | null): void => {
    setMenuMas(false);
    setApagado(nuevo);
    guardarApagado(nuevo);
    if (nuevo === null) avisar(t('player.timerOff'));
    else if (nuevo === 'final') avisar(`${t('player.timer')}: ${t('player.timerEnd')}`);
    else {
      avisar(`${t('player.timer')}: ${t('player.timerMinutes', { count: nuevo.minutos })}`);
    }
  };
  /** Saltó «al acabar el vídeo»: se para y se quita. */
  const apagarAlFinal = (): void => {
    video.current?.pause();
    setApagado(null);
    guardarApagado(null);
    avisar(t('player.timerDone'));
  };
  const abrirSubtitulos = async (f: File): Promise<void> => {
    if (f.size > MAX_SUBTITULOS) {
      avisar(t('player.captionsTooBig'));
      return;
    }
    const frases = await f
      .arrayBuffer()
      .then((b) => leerSubtitulos(decodificar(new Uint8Array(b))))
      .catch(() => null);
    // Uno que no vale no quita los que ya hubiera puestos.
    if (!frases) {
      avisar(t('player.captionsBad'));
      return;
    }
    setSubtitulos({ nombre: f.name, frases });
    avisar(`${t('player.captions')}: ${f.name}`);
  };
  const conFotograma = (que: Promise<void>, hecho: string): void => {
    setMenuMas(false);
    que.then(
      () => avisar(hecho),
      (e: unknown) =>
        avisar(e instanceof FotogramaBloqueado ? t('player.frameBlocked') : t('player.frameError')),
    );
  };

  const alPulsar = (e: KeyboardEvent): void => {
    // Dentro de un control propio (la barra de posición o el volumen) las
    // flechas son de ese control.
    const enRango = (e.target as HTMLElement).tagName === 'INPUT';
    switch (e.key) {
      case ' ':
      case 'k':
      case 'K':
        if ((e.target as HTMLElement).tagName === 'BUTTON' && e.key === ' ') return;
        e.preventDefault();
        alternar();
        break;
      case 'ArrowLeft':
        if (enRango) return;
        e.preventDefault();
        mover(-PASO_S);
        break;
      case 'ArrowRight':
        if (enRango) return;
        e.preventDefault();
        mover(PASO_S);
        break;
      case 'f':
      case 'F':
        e.preventDefault();
        alternarCompleta();
        break;
      case 'm':
      case 'M':
        e.preventDefault();
        alternarSilencio();
        break;
      case 'p':
      case 'P':
        if (!hayPip) return;
        e.preventDefault();
        pip();
        break;
      case '<':
      case '>':
        e.preventDefault();
        elegirVelocidad(
          siguiente(video.current?.playbackRate ?? velocidad, e.key === '>' ? 1 : -1),
        );
        break;
      case ',':
      case '.': {
        // Solo en pausa: sonando, un fotograma no se ve.
        const v = video.current;
        if (!v || !v.paused || enRango || e.ctrlKey || e.metaKey || e.altKey) return;
        e.preventDefault();
        const paso = Number.isFinite(pasoFotograma.current)
          ? pasoFotograma.current
          : PASO_FOTOGRAMA_S;
        mover(e.key === '.' ? paso : -paso);
        break;
      }
      case 't':
      case 'T':
        if (!cine || e.ctrlKey || e.metaKey || e.altKey) return;
        e.preventDefault();
        cine.alternar();
        break;
      case 'Escape':
        if (!menuCalidad && !menuVelocidad && !menuMas) return;
        e.preventDefault();
        (menuMas
          ? botonMasRef
          : menuVelocidad
            ? botonVelocidadRef
            : botonCalidadRef
        ).current?.focus();
        setMenuCalidad(false);
        setMenuVelocidad(false);
        setMenuMas(false);
        break;
      default: {
        // J/L, Inicio/Fin y 0–9: con un modificador son del navegador (Ctrl+1 cambia
        // de pestaña), y dentro de la barra de posición, de la barra.
        const v = video.current;
        if (!v || enRango || e.ctrlKey || e.metaKey || e.altKey) return;
        const destino = destinoDeTecla(e.key, v.currentTime, v.duration);
        if (destino === null) return;
        e.preventDefault();
        v.currentTime = destino;
      }
    }
    mostrar();
  };

  // Con el foco en la página. El oyente lee la función de cada render por la ref: así no
  // se quita y se pone en cada uno.
  const teclaRef = useRef(alPulsar);
  useEffect(() => {
    teclaRef.current = alPulsar;
  });
  useEffect(() => {
    if (!teclasDePagina) return undefined;
    const oir = (e: KeyboardEvent): void => {
      if (e.defaultPrevented || !DE_PAGINA.test(e.key) || !esAtajoDeApp(e)) return;
      if (e.target instanceof Node && marco.current?.contains(e.target)) return;
      teclaRef.current(e);
    };
    window.addEventListener('keydown', oir);
    return () => window.removeEventListener('keydown', oir);
  }, [teclasDePagina]);

  // Con un menú abierto la barra no se esconde: el menú va dentro y, en móvil (sin
  // `pointermove`), desaparecería a los pocos segundos con el botón atrás aún armado.
  const controlesVisibles = visibles || !reproduciendo || menuCalidad || menuVelocidad || menuMas;
  const frase = subtitulos ? fraseEn(subtitulos.frases, tiempo) : '';
  const capitulo = capitulos[capituloEn(capitulos, tiempo)];
  const boton =
    'sytue-focus-ring inline-flex h-9 w-9 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)] shrink-0 items-center justify-center rounded-control text-white hover:bg-white/15';

  return (
    // El reproductor es una región con su propio teclado, como el de cualquier
    // plataforma de vídeo: el foco entra en ella (Tab) y desde ahí responden
    // espacio, flechas, F y M. Los botones de dentro siguen siendo botones.
    // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions
    <div
      ref={marco}
      role="region"
      aria-label={`${t('player.region')}: ${titulo}`}
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex
      tabIndex={0}
      onKeyDown={alPulsar}
      onPointerMove={mostrar}
      class={cx(
        'group sytue-focus-ring @container relative aspect-video w-full overflow-hidden bg-black',
        completa ? 'rounded-none' : 'rounded-card',
        !controlesVisibles && 'cursor-none',
        cls,
      )}
    >
      {/* oxlint-disable-next-line jsx-a11y/media-has-caption -- el servicio no guarda subtítulos; los del dispositivo se pintan encima */}
      <video
        ref={video}
        class="h-full w-full"
        poster={poster ?? undefined}
        playsInline
        preload="metadata"
        // Con el temporizador «al acabar» no se repite, o no acabaría nunca.
        loop={repetir && apagado !== 'final'}
        autoplay={autoplay}
        onClick={alternar}
        onPlay={() => {
          setReproduciendo(true);
          setYaSono(true);
          mostrar();
        }}
        onPause={() => {
          setReproduciendo(false);
          setVisibles(true);
          guardarYa();
        }}
        onEnded={(e) => {
          if (apagado === 'final') apagarAlFinal();
          else if (tramo.a !== null && tramo.b !== null) {
            // Un tramo que llega hasta el final.
            e.currentTarget.currentTime = tramo.a;
            void e.currentTarget.play().catch(() => undefined);
            return;
          } else alAcabar?.();
          // Visto entero: se olvida, y la próxima vez empieza de cero.
          visto.current = { s: e.currentTarget.duration, t: e.currentTarget.duration, guardado: 0 };
          guardarYa();
        }}
        onWaiting={() => setCargando(true)}
        onCanPlay={() => setCargando(false)}
        onPlaying={() => setCargando(false)}
        onLoadedMetadata={(e) => {
          const el = e.currentTarget;
          setTotal(el.duration);
          setCargando(false);
          const s = pendiente.current;
          pendiente.current = null;
          if (s !== null && Number.isFinite(el.duration) && s < el.duration) {
            el.currentTime = s;
            setTiempo(s);
            setRetomado(s);
            setAnuncio(t('player.resumedAt', { time: duracion(s * 1000) }));
          }
        }}
        onDurationChange={(e) => setTotal(e.currentTarget.duration)}
        onTimeUpdate={(e) => {
          const el = e.currentTarget;
          const vuelta = vueltaDeTramo(tramo, el.currentTime);
          if (vuelta !== null) {
            if (apagado === 'final') apagarAlFinal();
            else el.currentTime = vuelta;
          }
          setTiempo(el.currentTime);
          // Sin metadatos (al quitar la fuente vuelve a 0) no hay nada que recordar.
          if (!idVideo || el.readyState < 1 || !Number.isFinite(el.duration)) return;
          const antes = visto.current?.guardado ?? 0;
          visto.current = { s: el.currentTime, t: el.duration, guardado: antes };
          if (!el.paused && Date.now() - antes >= CADA_MS) guardarYa();
          // El ofrecimiento de volver al principio sobra cuando ya se lleva un rato.
          if (retomado !== null && el.currentTime > retomado + 15) setRetomado(null);
        }}
        onProgress={(e) => {
          const b = e.currentTarget.buffered;
          if (b.length) setCargado(b.end(b.length - 1));
        }}
        onRateChange={(e) => setVelocidad(e.currentTarget.playbackRate)}
        onVolumeChange={(e) => {
          const { volume, muted } = e.currentTarget;
          setVolumen(volume);
          setSilencio(muted);
          anotarGusto(persona, { volumen: volume, silencio: muted });
        }}
        onError={() => setError(true)}
      />

      {error ? (
        <div class="absolute inset-0 flex flex-col items-center justify-center gap-2 bg-black/80 px-6 text-center text-white">
          <Icon name="warning" size={28} />
          <p class="text-sm">{t('player.error')}</p>
        </div>
      ) : null}

      {!error && cargando && reproduciendo ? (
        <div class="pointer-events-none absolute inset-0 flex items-center justify-center">
          <Spinner label={t('player.loading')} />
        </div>
      ) : null}

      {!error && !reproduciendo && (tiempo === 0 || !yaSono) ? (
        <button
          type="button"
          onClick={alternar}
          aria-label={t('player.play')}
          class="sytue-focus-ring rounded-control absolute top-1/2 left-1/2 inline-flex h-16 w-16 -translate-x-1/2 -translate-y-1/2 items-center justify-center border border-white/25 bg-black/70 text-white shadow-[var(--shadow-md)] transition-[background-color,transform] duration-150 hover:scale-105 hover:bg-black/85 motion-reduce:transition-none"
        >
          <Icon name="play" size={28} />
        </button>
      ) : null}

      {!error && retomado !== null ? (
        <Button
          variant="secondary"
          size="sm"
          leadingIcon={<Icon name="rotate" size={16} />}
          onClick={() => {
            const v = video.current;
            setRetomado(null);
            if (!v) return;
            v.currentTime = 0;
            setTiempo(0);
            // Volver al principio es olvidar dónde se estaba.
            visto.current = { s: 0, t: v.duration, guardado: 0 };
            guardarYa();
            void v.play().catch(() => undefined);
          }}
          // En el teléfono, un objetivo de 44 px.
          class="absolute top-3 left-3 max-sm:h-11"
        >
          {t('player.restart')}
        </Button>
      ) : null}

      <p class="sr-only" role="status" aria-live="polite">
        {anuncio}
      </p>
      {aviso ? (
        <p
          aria-hidden="true"
          class="pointer-events-none absolute top-3 left-1/2 max-w-[calc(100%-1.5rem)] -translate-x-1/2 rounded-md bg-black/80 px-3 py-1.5 text-center text-sm break-words text-white"
        >
          {aviso}
        </p>
      ) : null}

      {frase ? (
        <p
          data-subtitulos
          dir="auto"
          class={cx(
            'pointer-events-none absolute inset-x-3 text-center text-sm leading-snug font-medium break-words whitespace-pre-line text-white @lg:text-lg @4xl:text-2xl',
            controlesVisibles ? 'bottom-20 pointer-coarse:bottom-28' : 'bottom-4',
          )}
        >
          <span class="rounded-sm bg-black/75 box-decoration-clone px-1.5 py-0.5">{frase}</span>
        </p>
      ) : null}
      <input
        ref={ficheroRef}
        type="file"
        hidden
        accept=".srt,.vtt,text/vtt,application/x-subrip"
        aria-label={t('player.captionsOpen')}
        onChange={(e) => {
          const f = e.currentTarget.files?.[0];
          // Vaciado, para que elegir otra vez el mismo (ya corregido) vuelva a avisar.
          e.currentTarget.value = '';
          if (f) void abrirSubtitulos(f);
        }}
      />

      {error ? null : (
        <div
          class={cx(
            'absolute inset-x-0 bottom-0 flex flex-col gap-1 border-t border-white/10 bg-black/75 px-2 pt-1 pb-1.5 transition-opacity duration-150 motion-reduce:transition-none',
            controlesVisibles ? 'opacity-100' : 'pointer-events-none opacity-0',
          )}
        >
          <Posicion
            t={t}
            tiempo={tiempo}
            total={total}
            cargado={cargado}
            capitulos={capitulos}
            tramo={tramo}
            alMover={(s) => {
              if (video.current) video.current.currentTime = s;
            }}
          />
          <div class="flex items-center @md:gap-1">
            <button
              type="button"
              class={boton}
              onClick={alternar}
              aria-label={reproduciendo ? t('player.pause') : t('player.play')}
            >
              <Icon name={reproduciendo ? 'pause' : 'play'} size={18} />
            </button>
            {capitulos.length
              ? ([-1, 1] as const).map((sentido) => (
                  <button
                    key={sentido}
                    type="button"
                    // En el teléfono no caben: allí están los capítulos de la descripción.
                    class={cx(boton, 'hidden @lg:inline-flex')}
                    onClick={() => irACapitulo(sentido)}
                    disabled={capituloVecino(capitulos, tiempo, sentido) === null}
                    aria-label={t(sentido < 0 ? 'player.previousChapter' : 'player.nextChapter')}
                    title={t(sentido < 0 ? 'player.previousChapter' : 'player.nextChapter')}
                  >
                    <Icon name={sentido < 0 ? 'chevronLeft' : 'chevronRight'} size={18} />
                  </button>
                ))
              : null}
            <button
              type="button"
              class={boton}
              onClick={alternarSilencio}
              aria-label={silencio || volumen === 0 ? t('player.unmute') : t('player.mute')}
              aria-pressed={silencio}
            >
              <Icon name={silencio || volumen === 0 ? 'vozOff' : 'voz'} size={18} />
            </button>
            <input
              type="range"
              min={0}
              max={1}
              step={0.05}
              value={silencio ? 0 : volumen}
              aria-label={t('player.volume')}
              onInput={(e) => {
                const v = video.current;
                if (!v) return;
                v.volume = Number(e.currentTarget.value);
                v.muted = v.volume === 0;
              }}
              class="accent-primary hidden w-20 @lg:block"
            />
            <span class="ml-2 hidden shrink-0 text-xs text-white tabular-nums @xs:inline">
              {duracion(tiempo * 1000)}
              {/* Con siete botones, a 360 px no cabe el total: lo dice la barra. */}
              <span class="hidden @sm:inline">
                {' / '}
                {duracion(total > 0 ? total * 1000 : duracionMs)}
              </span>
            </span>
            <span class="ml-2 min-w-0 flex-1 truncate text-xs text-white/80">
              {capitulo ? <span class="hidden @lg:inline">{capitulo.titulo}</span> : null}
            </span>
            <div class="relative">
              <button
                ref={botonVelocidadRef}
                type="button"
                class={cx(boton, 'w-auto min-w-9 px-1.5 text-xs font-semibold tabular-nums')}
                onClick={() => {
                  setMenuCalidad(false);
                  setMenuMas(false);
                  setMenuVelocidad((x) => !x);
                }}
                // El nombre accesible contiene el texto visible («1×»), para quien maneja
                // el navegador por voz (WCAG 2.5.3).
                aria-label={`${t('player.speed')}: ${formatNumber(locale, velocidad)}×`}
                aria-haspopup="menu"
                aria-expanded={menuVelocidad}
              >
                {`${formatNumber(locale, velocidad)}×`}
              </button>
              {menuVelocidad ? (
                <MenuDelPlayer rotulo={t('player.speed')}>
                  {VELOCIDADES.map((r) => (
                    <Opcion
                      key={r}
                      tipo="radio"
                      marcada={velocidad === r}
                      alElegir={() => {
                        elegirVelocidad(r);
                        botonVelocidadRef.current?.focus();
                      }}
                    >
                      {textoVelocidad(r)}
                    </Opcion>
                  ))}
                  <SeparadorDelMenu />
                  <Opcion
                    tipo="casilla"
                    marcada={repetir}
                    alElegir={() => {
                      setRepetir(!repetir);
                      setMenuVelocidad(false);
                      botonVelocidadRef.current?.focus();
                    }}
                  >
                    {t('player.loop')}
                  </Opcion>
                </MenuDelPlayer>
              ) : null}
            </div>
            {niveles.length > 1 ? (
              <div class="relative">
                <button
                  ref={botonCalidadRef}
                  type="button"
                  class={boton}
                  onClick={() => {
                    setMenuVelocidad(false);
                    setMenuMas(false);
                    setMenuCalidad((x) => !x);
                  }}
                  aria-label={t('player.quality')}
                  aria-haspopup="menu"
                  aria-expanded={menuCalidad}
                >
                  <Icon name="settings" size={18} />
                </button>
                {menuCalidad ? (
                  <MenuDelPlayer rotulo={t('player.quality')}>
                    {[{ altura: 0, indice: -1 }, ...niveles].map((n) => (
                      <Opcion
                        key={n.indice}
                        tipo="radio"
                        marcada={nivel === n.indice}
                        alElegir={() => {
                          elegirNivel(n.indice);
                          botonCalidadRef.current?.focus();
                        }}
                      >
                        {n.indice === -1
                          ? sonando && nivel === -1
                            ? t('player.qualityAutoNow', { quality: etiqueta(sonando) })
                            : t('player.qualityAuto')
                          : etiqueta(n.altura)}
                      </Opcion>
                    ))}
                  </MenuDelPlayer>
                ) : null}
              </div>
            ) : null}
            <div class="relative">
              <button
                ref={botonMasRef}
                type="button"
                class={cx(boton, (tramo.a !== null || apagado !== null) && 'bg-white/15')}
                onClick={() => {
                  setMenuCalidad(false);
                  setMenuVelocidad(false);
                  setMenuMas((x) => !x);
                }}
                aria-label={t('player.more')}
                aria-haspopup="menu"
                aria-expanded={menuMas}
              >
                <Icon name="ellipsis" size={18} />
              </button>
              {menuMas ? (
                <MenuDelPlayer rotulo={t('player.more')}>
                  <Opcion
                    alElegir={() => {
                      botonMasRef.current?.focus();
                      const v = video.current;
                      if (v) conFotograma(guardarFotograma(v, titulo), t('player.frameSaved'));
                    }}
                  >
                    {t('player.saveFrame')}
                  </Opcion>
                  {puedeCopiarImagen() ? (
                    <Opcion
                      alElegir={() => {
                        botonMasRef.current?.focus();
                        const v = video.current;
                        if (v) conFotograma(copiarFotograma(v), t('player.frameCopied'));
                      }}
                    >
                      {t('player.copyFrame')}
                    </Opcion>
                  ) : null}
                  <Opcion
                    alElegir={() => {
                      alternarTramo();
                      botonMasRef.current?.focus();
                    }}
                  >
                    {tramo.a === null
                      ? t('player.loopStart')
                      : tramo.b === null
                        ? t('player.loopEnd')
                        : t('player.loopClear', { from: minuto(tramo.a), to: minuto(tramo.b) })}
                  </Opcion>
                  <SeparadorDelMenu titulo={t('player.captions')} />
                  <Opcion
                    alElegir={() => {
                      setMenuMas(false);
                      botonMasRef.current?.focus();
                      ficheroRef.current?.click();
                    }}
                  >
                    {t('player.captionsOpen')}
                  </Opcion>
                  {subtitulos ? (
                    <Opcion
                      alElegir={() => {
                        setMenuMas(false);
                        setSubtitulos(null);
                        botonMasRef.current?.focus();
                      }}
                    >
                      {t('player.captionsOff', { name: subtitulos.nombre })}
                    </Opcion>
                  ) : null}
                  <SeparadorDelMenu titulo={t('player.timer')} />
                  {([null, ...MINUTOS, 'final'] as const).map((m) => (
                    <Opcion
                      key={m}
                      tipo="radio"
                      marcada={
                        m === null || m === 'final'
                          ? apagado === m
                          : apagado !== null && apagado !== 'final' && apagado.minutos === m
                      }
                      alElegir={() => {
                        elegirApagado(
                          typeof m === 'number'
                            ? { minutos: m, hasta: Date.now() + m * 60_000 }
                            : m,
                        );
                        botonMasRef.current?.focus();
                      }}
                    >
                      {m === null
                        ? t('player.timerOff')
                        : m === 'final'
                          ? t('player.timerEnd')
                          : t('player.timerMinutes', { count: m })}
                    </Opcion>
                  ))}
                </MenuDelPlayer>
              ) : null}
            </div>
            {cine ? (
              <button
                type="button"
                class={cx(boton, 'hidden lg:inline-flex')}
                onClick={cine.alternar}
                aria-label={cine.activo ? t('player.exitCinema') : t('player.cinema')}
                title={cine.activo ? t('player.exitCinema') : t('player.cinema')}
              >
                <Icon name="fitWidth" size={18} />
              </button>
            ) : null}
            {hayPip ? (
              <button
                type="button"
                class={cx(boton, 'hidden @sm:inline-flex')}
                onClick={pip}
                aria-label={t('player.pip')}
              >
                <Icon name="pip" size={18} />
              </button>
            ) : null}
            <button
              type="button"
              class={boton}
              onClick={alternarCompleta}
              aria-label={completa ? t('player.exitFullscreen') : t('player.fullscreen')}
            >
              <Icon name={completa ? 'minimizar' : 'maximizar'} size={18} />
            </button>
          </div>
        </div>
      )}
      {encima}
    </div>
  );
}

/**
 * La barra de posición: un `range` nativo (teclado y lector de pantalla gratis). Con
 * capítulos lleva una muesca en cada uno, y al pasar por encima dice el minuto y el título
 * de lo que hay ahí; el tramo que se repite va resaltado.
 */
function Posicion({
  t,
  tiempo,
  total,
  cargado,
  capitulos,
  tramo,
  alMover,
}: {
  t: T;
  tiempo: number;
  total: number;
  cargado: number;
  capitulos: readonly Capitulo[];
  tramo: Tramo;
  alMover: (s: number) => void;
}): JSX.Element {
  const [encima, setEncima] = useState<number | null>(null);
  const max = Number.isFinite(total) && total > 0 ? total : 0;
  const pct = (s: number): number => (max ? Math.min(100, Math.max(0, (s / max) * 100)) : 0);
  const titulo = capitulos[capituloEn(capitulos, tiempo)]?.titulo;
  return (
    <div
      class="group/seek relative flex h-5 items-center pointer-coarse:min-h-[max(44px,2.75rem)]"
      onPointerMove={(e) => {
        const caja = e.currentTarget.getBoundingClientRect();
        if (max && caja.width) {
          setEncima(Math.min(1, Math.max(0, (e.clientX - caja.left) / caja.width)));
        }
      }}
      onPointerLeave={() => setEncima(null)}
    >
      <div class="pointer-events-none absolute inset-x-0 h-1 rounded-full bg-white/25 transition-[height] duration-150 group-hover/seek:h-1.5 motion-reduce:transition-none">
        <div class="h-full rounded-full bg-white/40" style={{ width: `${pct(cargado)}%` }} />
      </div>
      <input
        type="range"
        min={0}
        max={max || 1}
        step={0.1}
        value={Math.min(tiempo, max || 1)}
        disabled={!max}
        aria-label={t('player.seek')}
        aria-valuetext={`${duracion(tiempo * 1000)} / ${duracion(max * 1000)}${titulo ? `, ${titulo}` : ''}`}
        onInput={(e) => alMover(Number(e.currentTarget.value))}
        class="accent-primary relative h-full w-full cursor-pointer"
      />
      {tramo.a !== null ? (
        <span
          data-tramo
          aria-hidden="true"
          class="pointer-events-none absolute h-1.5 rounded-full border-x-2 border-white bg-white/50"
          style={{ left: `${pct(tramo.a)}%`, width: `${pct(tramo.b ?? tramo.a) - pct(tramo.a)}%` }}
        />
      ) : null}
      {max
        ? capitulos
            .slice(1)
            .map((c) =>
              c.segundos < max ? (
                <span
                  key={c.segundos}
                  data-capitulo
                  aria-hidden="true"
                  class="pointer-events-none absolute h-2.5 w-0.5 bg-white"
                  style={{ left: `${pct(c.segundos)}%` }}
                />
              ) : null,
            )
        : null}
      {encima === null ? null : (
        <span
          aria-hidden="true"
          // Pegado al borde de su lado: centrado se saldría del reproductor en los extremos.
          class="pointer-events-none absolute bottom-full mb-1 max-w-[60%] truncate rounded-sm bg-black/90 px-2 py-1 text-xs text-white tabular-nums"
          style={encima < 0.5 ? { left: `${encima * 100}%` } : { right: `${(1 - encima) * 100}%` }}
        >
          {duracion(encima * max * 1000)}
          {capitulos.length
            ? ` · ${capitulos[capituloEn(capitulos, encima * max)]?.titulo ?? ''}`
            : ''}
        </span>
      )}
    </div>
  );
}
