/* SPDX-License-Identifier: Apache-2.0 */
/**
 * GrabadoraDeVoz — graba, deja escuchar lo grabado y lo entrega como un fichero más, que el
 * compositor sube y envía como cualquier adjunto. Montarla ES empezar a grabar: solo lo hace
 * su botón. Al desmontarse (cambiar de canal, cerrar) suelta el micrófono y tira lo grabado.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, Icon, Spinner } from '@sytue/ui';
import { empezarAGrabar, type Grabacion } from '../client/grabadora.js';
import { medirNivel } from '@sytue/ui/browser/nivelMicro';
import { relojDeLlamada } from '../lib/enLlamada.js';
import { TOPE_VOZ_S } from '../lib/voz.js';
import type { T } from '../i18n/index.js';

type Fase =
  | { es: 'espera' }
  | { es: 'graba' }
  | { es: 'lista'; fichero: File; url: string; tope: boolean }
  | { es: 'fallo'; permiso: boolean };

export function GrabadoraDeVoz({
  onLista,
  onCerrar,
  sinRed,
  t,
  empezar = empezarAGrabar,
}: {
  onLista: (f: File) => void;
  onCerrar: () => void;
  /** Sin red no se puede subir: lo grabado se queda aquí esperando. */
  sinRed: boolean;
  t: T;
  /** Sustituible en pruebas. */
  empezar?: () => Promise<Grabacion>;
}): JSX.Element {
  const [fase, setFase] = useState<Fase>({ es: 'espera' });
  const [segundos, setSegundos] = useState(0);
  const [nivel, setNivel] = useState(0);
  const pararRef = useRef<(tope: boolean) => void>(() => undefined);
  const cajaRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let vivo = true;
    let grabacion: Grabacion | null = null;
    let url = '';
    let soltarNivel = (): void => undefined;
    let reloj = 0;
    const callar = (): void => {
      window.clearInterval(reloj);
      soltarNivel();
      soltarNivel = () => undefined;
    };
    empezar()
      .then((g) => {
        if (!vivo) {
          g.descartar();
          return;
        }
        grabacion = g;
        setFase({ es: 'graba' });
        const desde = Date.now();
        soltarNivel = medirNivel(g.flujo, setNivel);
        reloj = window.setInterval(() => {
          const s = Math.floor((Date.now() - desde) / 1000);
          setSegundos(s);
          if (s >= TOPE_VOZ_S) pararRef.current(true);
        }, 250);
        pararRef.current = (tope) => {
          if (!grabacion) return;
          grabacion = null;
          callar();
          setFase({ es: 'espera' });
          g.terminar()
            .then((fichero) => {
              if (!vivo) return;
              url = URL.createObjectURL(fichero);
              setFase({ es: 'lista', fichero, url, tope });
            })
            .catch(() => {
              if (vivo) setFase({ es: 'fallo', permiso: false });
            });
        };
      })
      .catch((error: unknown) => {
        const permiso = error instanceof DOMException && error.name === 'NotAllowedError';
        if (vivo) setFase({ es: 'fallo', permiso });
      });
    return () => {
      vivo = false;
      callar();
      grabacion?.descartar();
      if (url) URL.revokeObjectURL(url);
    };
  }, [empezar]);

  // El mando de cada fase (parar, añadir) recibe el foco: el anterior se ha ido.
  useEffect(() => {
    cajaRef.current?.querySelector<HTMLElement>('[data-mando]')?.focus();
  }, [fase.es]);

  return (
    <div
      ref={cajaRef}
      role="group"
      aria-label={t('voice.message')}
      class="border-border bg-bg mb-2 flex flex-wrap items-center gap-2 rounded-md border px-2.5 py-2 text-sm"
    >
      {fase.es === 'espera' ? <Spinner size={16} /> : null}
      {fase.es === 'graba' ? (
        <>
          <span class="bg-danger h-2.5 w-2.5 shrink-0 rounded-full motion-safe:animate-pulse" />
          <span role="status" class="text-text font-medium">
            {t('voice.recording')}
          </span>
          <span class="text-text-muted tabular-nums">{relojDeLlamada(segundos)}</span>
          <span
            class="bg-bg-subtle h-1.5 min-w-12 flex-1 overflow-hidden rounded-full"
            aria-hidden="true"
          >
            <span
              class="bg-primary block h-full rounded-full"
              style={{ width: `${Math.round(nivel * 100)}%` }}
            />
          </span>
          <Button data-mando="" size="sm" onClick={() => pararRef.current(false)}>
            {t('voice.stop')}
          </Button>
        </>
      ) : null}
      {fase.es === 'lista' ? (
        <>
          {/* Es lo que se acaba de decir: no hay subtítulos que ofrecer. */}
          {/* eslint-disable-next-line jsx-a11y/media-has-caption */}
          <audio
            src={fase.url}
            controls
            aria-label={t('voice.message')}
            class="h-10 w-full min-w-0 sm:w-auto sm:flex-1"
          />
          <Button
            data-mando=""
            size="sm"
            disabled={sinRed}
            onClick={() => {
              onLista(fase.fichero);
              onCerrar();
            }}
          >
            {t('voice.attach')}
          </Button>
        </>
      ) : null}
      {fase.es === 'fallo' ? (
        <p role="alert" class="text-danger-text flex min-w-0 flex-1 items-center gap-1.5">
          <Icon name="warning" size={14} class="shrink-0" />
          {t(fase.permiso ? 'voice.denied' : 'voice.failed')}
        </p>
      ) : null}
      <Button size="sm" variant="ghost" onClick={onCerrar}>
        {t(fase.es === 'fallo' ? 'action.close' : 'voice.discard')}
      </Button>
      {fase.es === 'lista' && fase.tope ? (
        <p role="status" class="sytue-meta w-full">
          {t('voice.limit', { count: TOPE_VOZ_S / 60 })}
        </p>
      ) : null}
    </div>
  );
}
