/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ver después» en una página: la cola del dispositivo (lib/despues.ts) y el botón que
 * mete o saca un vídeo, en su tarjeta y en su página.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useState } from 'preact/hooks';
import { Button, Icon, IconButton, cx, useToast } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { MAX_DESPUES, alternar, guardarCola, leerCola } from '../lib/despues.js';
import type { Video } from '../lib/tipos.js';

/** `storage` solo avisa a las OTRAS pestañas; esto, a las demás piezas de esta. */
const CAMBIO = 'sytue:cast-despues';

/** La cola de esa persona y cómo cambiarla; vacía sin persona. */
export function useDespues(persona: string | null): [string[], (cola: string[]) => void] {
  const [cola, setCola] = useState<string[]>([]);
  useEffect(() => {
    const leer = (): void => setCola(leerCola(persona));
    leer();
    window.addEventListener('storage', leer);
    window.addEventListener(CAMBIO, leer);
    return () => {
      window.removeEventListener('storage', leer);
      window.removeEventListener(CAMBIO, leer);
    };
  }, [persona]);
  const poner = useCallback(
    (nueva: string[]): void => {
      guardarCola(persona, nueva);
      window.dispatchEvent(new Event(CAMBIO));
    },
    [persona],
  );
  return [cola, poner];
}

export function BotonDespues({
  t,
  persona,
  video,
  enTarjeta = false,
}: {
  t: T;
  persona: string;
  video: Pick<Video, 'id' | 'title'>;
  /** Solo el icono, sobre el póster. */
  enTarjeta?: boolean;
}): JSX.Element {
  const toast = useToast();
  const [cola, poner] = useDespues(persona);
  const dentro = cola.includes(video.id);
  const pulsar = (): void => {
    if (!dentro && cola.length >= MAX_DESPUES) {
      toast.notify({ tone: 'warning', title: t('later.full') });
      return;
    }
    poner(alternar(cola, video.id));
    toast.notify({ tone: 'success', title: t(dentro ? 'later.removed' : 'later.added') });
  };
  const nombre = t(dentro ? 'later.remove' : 'later.add', { title: video.title });
  if (!enTarjeta) {
    return (
      <Button
        variant="secondary"
        aria-pressed={dentro}
        leadingIcon={<Icon name={dentro ? 'check' : 'clock'} size={16} />}
        onClick={pulsar}
      >
        {t('later.title')}
      </Button>
    );
  }
  return (
    <IconButton
      label={nombre}
      tone="media"
      onClick={pulsar}
      // Con ratón sale al pasar por la tarjeta (o al llegar con el teclado); con el dedo
      // no hay por dónde pasar, y si ya está en la cola se ve siempre.
      class={cx(
        'absolute top-2 right-2',
        !dentro &&
          'opacity-0 group-hover/tarjeta:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100',
      )}
    >
      <Icon name={dentro ? 'check' : 'clock'} size={18} />
    </IconButton>
  );
}
