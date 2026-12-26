/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cámara, el micrófono y la pantalla de esta página: emitir desde aquí y grabar sin
 * emitir. Nada se abre sin pulsar su botón, y TODO lo abierto se suelta al apagarlo, al
 * llamar a `soltar` y al desmontar: por eso las pistas viven en un ref y no solo en el
 * estado, que un efecto de salida leería como estaba en el primer render.
 */
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { medirNivel } from '@sytue/ui/browser/nivelMicro';

/** Qué es cada pista; `sonido` es el de la pantalla compartida. */
export type Fuente = 'camara' | 'micro' | 'pantalla' | 'sonido';

export interface Abiertas {
  camara: MediaStreamTrack | null;
  micro: MediaStreamTrack | null;
  pantalla: MediaStreamTrack | null;
  sonido: MediaStreamTrack | null;
}

const NINGUNA: Abiertas = { camara: null, micro: null, pantalla: null, sonido: null };

export interface Fuentes extends Abiertas {
  camaras: MediaDeviceInfo[];
  micros: MediaDeviceInfo[];
  /** El elegido; '' es el que ponga el sistema. */
  idCamara: string;
  idMicro: string;
  /** De 0 a 1 mientras se mide; 0 si no. */
  nivel: number;
  denegado: boolean;
  alternarCamara: () => Promise<void>;
  alternarMicro: () => Promise<void>;
  alternarPantalla: () => Promise<void>;
  elegirCamara: (id: string) => Promise<void>;
  elegirMicro: (id: string) => Promise<void>;
  soltar: () => void;
}

export function useFuentes({
  medir,
  alAbrir,
  alCerrar,
}: {
  /** Medir el nivel del micrófono: solo en la antesala, no mientras se emite. */
  medir: boolean;
  /** Se abrió una pista: publicarla, si ya se está emitiendo. */
  alAbrir?: (pista: MediaStreamTrack, fuente: Fuente) => Promise<void>;
  /** Se va a soltar: retirarla antes. */
  alCerrar?: (pista: MediaStreamTrack) => Promise<void>;
}): Fuentes {
  const [abiertas, setAbiertas] = useState<Abiertas>(NINGUNA);
  const vivas = useRef<Abiertas>(NINGUNA);
  const fuera = useRef(false);
  const [camaras, setCamaras] = useState<MediaDeviceInfo[]>([]);
  const [micros, setMicros] = useState<MediaDeviceInfo[]>([]);
  const [idCamara, setIdCamara] = useState('');
  const [idMicro, setIdMicro] = useState('');
  const [nivel, setNivel] = useState(0);
  const [denegado, setDenegado] = useState(false);

  const poner = useCallback((cambio: Partial<Abiertas>): void => {
    vivas.current = { ...vivas.current, ...cambio };
    if (!fuera.current) setAbiertas(vivas.current);
  }, []);

  const soltar = useCallback((): void => {
    for (const p of Object.values(vivas.current)) (p as MediaStreamTrack | null)?.stop();
    poner(NINGUNA);
  }, [poner]);

  useEffect(() => {
    fuera.current = false;
    return () => {
      fuera.current = true;
      soltar();
    };
  }, [soltar]);

  // Los nombres de los aparatos solo se saben después de conceder permiso una vez.
  const listar = useCallback(async (): Promise<void> => {
    const todos = await navigator.mediaDevices.enumerateDevices().catch(() => []);
    if (fuera.current) return;
    setCamaras(todos.filter((d) => d.kind === 'videoinput'));
    setMicros(todos.filter((d) => d.kind === 'audioinput'));
  }, []);
  useEffect(() => {
    const md = navigator.mediaDevices as MediaDevices | undefined;
    if (!md?.addEventListener) return undefined;
    const alCambiar = (): void => void listar();
    md.addEventListener('devicechange', alCambiar);
    return () => md.removeEventListener('devicechange', alCambiar);
  }, [listar]);

  const quitar = async (...fuentes: Fuente[]): Promise<void> => {
    for (const f of fuentes) {
      const p = vivas.current[f];
      if (!p) continue;
      poner({ [f]: null });
      // Soltarla antes que retirarla: si retirarla falla, la luz se apaga igual.
      p.stop();
      await alCerrar?.(p).catch(() => undefined);
    }
  };

  /** Las abre; si mientras se pedía permiso se cerró la página, las suelta. */
  const abrir = async (
    pedir: () => Promise<MediaStream>,
    comoFuente: (p: MediaStreamTrack) => Fuente,
  ): Promise<MediaStreamTrack[]> => {
    const pistas = (await pedir()).getTracks();
    if (fuera.current) {
      pistas.forEach((p) => p.stop());
      return [];
    }
    setDenegado(false);
    for (const p of pistas) {
      const f = comoFuente(p);
      vivas.current[f]?.stop();
      poner({ [f]: p });
      // Desenchufada, o se dejó de compartir desde el propio navegador.
      p.addEventListener('ended', () => {
        if (vivas.current[f] === p)
          void quitar(f, ...(f === 'pantalla' ? ['sonido' as const] : []));
      });
    }
    for (const p of pistas) await alAbrir?.(p, comoFuente(p));
    return pistas;
  };

  const abrirCamara = async (id: string): Promise<void> => {
    try {
      await abrir(
        () =>
          navigator.mediaDevices.getUserMedia({
            video: {
              width: { ideal: 1280 },
              height: { ideal: 720 },
              ...(id ? { deviceId: { exact: id } } : {}),
            },
          }),
        () => 'camara',
      );
    } catch {
      setDenegado(true);
    }
    await listar();
  };
  const abrirMicro = async (id: string): Promise<void> => {
    try {
      await abrir(
        () =>
          navigator.mediaDevices.getUserMedia({
            audio: {
              echoCancellation: true,
              noiseSuppression: true,
              ...(id ? { deviceId: { exact: id } } : {}),
            },
          }),
        () => 'micro',
      );
    } catch {
      setDenegado(true);
    }
    await listar();
  };

  const micro = abiertas.micro;
  useEffect(() => {
    if (!medir || !micro) return undefined;
    const parar = medirNivel(new MediaStream([micro]), setNivel);
    return () => {
      parar();
      setNivel(0);
    };
  }, [medir, micro]);

  return {
    ...abiertas,
    camaras,
    micros,
    idCamara,
    idMicro,
    nivel,
    denegado,
    alternarCamara: () => (vivas.current.camara ? quitar('camara') : abrirCamara(idCamara)),
    alternarMicro: () => (vivas.current.micro ? quitar('micro') : abrirMicro(idMicro)),
    async alternarPantalla() {
      if (vivas.current.pantalla) {
        await quitar('pantalla', 'sonido');
        return;
      }
      try {
        await abrir(
          () => navigator.mediaDevices.getDisplayMedia({ video: true, audio: true }),
          (p) => (p.kind === 'video' ? 'pantalla' : 'sonido'),
        );
      } catch {
        // Cancelar el selector de pantalla no es un error que enseñar.
      }
    },
    // Con ella apagada solo se apunta: elegir en la lista no enciende nada.
    async elegirCamara(id) {
      setIdCamara(id);
      if (!vivas.current.camara) return;
      await quitar('camara');
      await abrirCamara(id);
    },
    async elegirMicro(id) {
      setIdMicro(id);
      if (!vivas.current.micro) return;
      await quitar('micro');
      await abrirMicro(id);
    },
    soltar,
  };
}
