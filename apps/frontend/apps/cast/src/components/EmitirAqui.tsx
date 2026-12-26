/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Emitir desde el navegador: cámara, pantalla y micrófono con previsualización, y
 * al pulsar «Emitir ahora» se publican en el room del directo con el token de
 * EMISOR que da el servicio (`POST /lives` con source=webrtc, o
 * `GET /lives/{id}/publish` si ya estaba programado). El patrón es el de la sala de
 * Rooms: pistas locales primero (la previsualización no necesita el SFU), conexión
 * después.
 *
 * Las pistas se pueden encender y apagar en directo; al terminar se avisa al
 * servicio (`/lives/{id}/end`), que para la grabación y la convierte en vídeo.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, Icon, useConfirm } from '@sytue/ui';
import type { Room } from 'livekit-client';
import type { T } from '../i18n/index.js';
import { useFuentes, type Fuente } from '../client/useFuentes.js';
import type { ConexionDirecto } from '../lib/tipos.js';
import { Aparatos, BotonesDeFuentes, Previa } from './ControlesDeFuentes.js';

type Estado = 'preparando' | 'conectando' | 'emitiendo' | 'error';

export interface EmitirAquiProps {
  t: T;
  /** Consigue la conexión de emisor y el id del directo (programándolo si hace falta). */
  empezar: () => Promise<{ videoId: string; conexion: ConexionDirecto } | null>;
  /** Avisa al servicio de que termina (para el egress y encola la grabación). */
  terminar: (videoId: string) => Promise<void>;
  /** Hay título: sin él no se puede programar. */
  listo: boolean;
}

export function EmitirAqui({ t, empezar, terminar, listo }: EmitirAquiProps): JSX.Element {
  const [estado, setEstado] = useState<Estado>('preparando');
  const sala = useRef<Room | null>(null);
  // Conectada de verdad (no solo creada): no se mandan pistas a una sala que aún está
  // entrando; `irEnDirecto` publica lo que haya al terminar.
  const conectada = useRef(false);
  const directo = useRef<string | null>(null);
  const { confirmar, dialogo } = useConfirm();

  const publicar = async (pista: MediaStreamTrack, fuente: Fuente): Promise<void> => {
    if (!conectada.current || !sala.current) return;
    const { Track } = await import('livekit-client');
    const source = {
      camara: Track.Source.Camera,
      micro: Track.Source.Microphone,
      pantalla: Track.Source.ScreenShare,
      sonido: Track.Source.ScreenShareAudio,
    }[fuente];
    await sala.current.localParticipant.publishTrack(pista, { source });
  };
  // Los aparatos los abre y los SUELTA `useFuentes`, también al salir de la página.
  const fuentes = useFuentes({
    medir: estado === 'preparando',
    alAbrir: publicar,
    async alCerrar(pista) {
      await sala.current?.localParticipant.unpublishTrack(pista);
    },
  });
  const { camara, micro, pantalla, sonido } = fuentes;
  useEffect(() => () => void sala.current?.disconnect(), []);

  const hayVideo = Boolean(camara || pantalla);

  const irEnDirecto = async (): Promise<void> => {
    setEstado('conectando');
    try {
      const inicio = await empezar();
      if (!inicio) {
        setEstado('preparando');
        return;
      }
      directo.current = inicio.videoId;
      const lk = await import('livekit-client');
      const room = new lk.Room({ dynacast: true, adaptiveStream: false });
      sala.current = room;
      room.on(lk.RoomEvent.Disconnected, () => setEstado((e) => (e === 'emitiendo' ? 'error' : e)));
      await room.connect(inicio.conexion.server_url, inicio.conexion.token);
      conectada.current = true;
      for (const [f, p] of Object.entries({ camara, micro, pantalla, sonido })) {
        if (p) await publicar(p, f as Fuente);
      }
      setEstado('emitiendo');
    } catch {
      setEstado('error');
    }
  };

  const acabar = async (): Promise<void> => {
    const ok = await confirmar({
      titulo: t('studio.browser.stopTitle'),
      mensaje: t('studio.browser.stopDescription'),
      confirmLabel: t('studio.browser.stop'),
      tone: 'danger',
    });
    if (!ok) return;
    const id = directo.current;
    conectada.current = false;
    await sala.current?.disconnect();
    sala.current = null;
    if (id) await terminar(id).catch(() => undefined);
    directo.current = null;
    setEstado('preparando');
  };

  return (
    <div class="flex flex-col gap-3">
      <Previa t={t} fuentes={fuentes}>
        {estado === 'emitiendo' ? (
          <span class="bg-danger absolute top-3 left-3 inline-flex items-center gap-1.5 rounded-sm px-2 py-0.5 text-xs font-semibold text-white">
            <span
              class="h-1.5 w-1.5 animate-pulse rounded-full bg-white motion-reduce:animate-none"
              aria-hidden="true"
            />
            {t('studio.browser.live')}
          </span>
        ) : null}
      </Previa>
      {estado === 'emitiendo' ? null : <Aparatos t={t} fuentes={fuentes} />}
      {estado === 'error' ? (
        <p class="text-danger-text text-xs" role="alert">
          {t('studio.browser.error')}
        </p>
      ) : null}
      <div class="flex flex-wrap items-center justify-between gap-3">
        <BotonesDeFuentes t={t} fuentes={fuentes} />
        {estado === 'emitiendo' ? (
          <Button variant="danger" onClick={() => void acabar()}>
            {t('studio.browser.stop')}
          </Button>
        ) : (
          <Button
            variant="primary"
            loading={estado === 'conectando'}
            disabled={!hayVideo || !listo}
            leadingIcon={<Icon name="emitir" size={16} />}
            onClick={() => void irEnDirecto()}
          >
            {estado === 'conectando' ? t('studio.browser.connecting') : t('studio.browser.start')}
          </Button>
        )}
      </div>
      {dialogo}
    </div>
  );
}
