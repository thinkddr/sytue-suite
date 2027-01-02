/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La voz de la presentación al enseñarla: suena la de cada diapositiva al llegar a ella y se
 * calla al irse. Se baja entera antes de sonar —son audios cortos— y la de la siguiente se va
 * bajando mientras, para que no haya un silencio al pasar.
 */
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import { bajarMedio } from '../../lib/medios';
import type { Slide } from '../types';
import { hiddenMask, nextShown } from './anim';
import { narracionDe } from './narracion';

export interface Narracion {
  /** `nada`: esta diapositiva no tiene voz, o ya ha acabado. `fallo`: tiene y no suena. */
  estado: 'nada' | 'sonando' | 'pausada' | 'fallo';
  /** Pausa, sigue o, si ya acabó, vuelve a empezar. */
  alternar: () => void;
  /** ¿Queda voz por oír? Se mira al ir a pasar de diapositiva sola. */
  quedaVoz: () => boolean;
  /** Lo que lleva dicho (ms), o null si no hay voz por oír. */
  posicion: () => number | null;
}

export function useNarracion(o: {
  docId: string;
  slides: Slide[];
  cur: number;
  /** No suena nada: se está ensayando o grabando. */
  apagada: boolean;
  /** No empieza sola: se oye cuando se pide. Es lo que se quiere al grabar. */
  aMano: boolean;
  /** Se calla mientras dure, y sigue donde iba: la pantalla en negro, la lista de teclas. */
  parada: boolean;
  /** Ha acabado la voz de la diapositiva. */
  alAcabar: () => void;
}): Narracion {
  const { docId, slides, cur, apagada, aMano, parada } = o;
  const [estado, setEstado] = useState<Narracion['estado']>('nada');
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const bajadas = useRef(new Map<string, Promise<string>>());
  /** Está callada a la fuerza y tiene que seguir cuando acabe lo que la calla. */
  const sonabaRef = useRef(false);
  /** Hay voz por oír en esta diapositiva, y si ya es ella lo que tiene puesto el reproductor. */
  const vozRef = useRef<'nada' | 'bajando' | 'puesta'>('nada');
  const alAcabar = useUltimo(o.alAcabar);
  const paradaRef = useUltimo(parada);
  const suya = apagada ? undefined : narracionDe(slides[cur] ?? {})?.media;
  const sig = nextShown(hiddenMask(slides), cur, 1);
  const despues =
    apagada || sig === null || sig === undefined
      ? undefined
      : narracionDe(slides[sig] ?? {})?.media;

  const bajar = useCallback(
    (id: string): Promise<string> => {
      const ya = bajadas.current.get(id);
      if (ya) return ya;
      const p = bajarMedio(docId, id).then((b) => URL.createObjectURL(b));
      p.catch(() => bajadas.current.delete(id)); // que se pueda volver a intentar
      bajadas.current.set(id, p);
      return p;
    },
    [docId],
  );
  const soltar = useCallback((menos: readonly (string | undefined)[]): void => {
    for (const [id, p] of bajadas.current) {
      if (menos.includes(id)) continue;
      bajadas.current.delete(id);
      void p.then((url) => URL.revokeObjectURL(url)).catch(() => undefined);
    }
  }, []);

  /** Suena; un navegador que no deja sonar sin un gesto lo deja en pausa, con su botón. */
  const sonar = useCallback((): void => {
    const a = audioRef.current;
    if (!a) return;
    a.play().then(
      () => setEstado('sonando'),
      (e: unknown) => {
        const nombre = (e as { name?: string } | null)?.name;
        if (nombre === 'AbortError') return; // se ha pausado o se ha ido antes de empezar
        setEstado(nombre === 'NotAllowedError' ? 'pausada' : 'fallo');
      },
    );
  }, []);

  useEffect(() => {
    setEstado('nada');
    sonabaRef.current = false;
    vozRef.current = suya === undefined ? 'nada' : 'bajando';
    if (suya === undefined) return;
    let vivo = true;
    // Uno solo para toda la presentación: el permiso para sonar sin gesto es del elemento.
    const a = (audioRef.current ??= new Audio());
    const acaba = (): void => {
      vozRef.current = 'nada';
      setEstado('nada');
      alAcabar.current();
    };
    a.addEventListener('ended', acaba);
    setEstado('pausada');
    bajar(suya).then(
      (url) => {
        if (!vivo) return;
        a.src = url;
        vozRef.current = 'puesta';
        if (aMano) return;
        if (paradaRef.current) sonabaRef.current = true;
        else sonar();
      },
      () => {
        if (!vivo) return;
        vozRef.current = 'nada';
        setEstado('fallo');
      },
    );
    return () => {
      vivo = false;
      a.removeEventListener('ended', acaba);
      a.pause();
    };
  }, [suya, cur, aMano, bajar, sonar, alAcabar, paradaRef]);

  useEffect(() => {
    soltar([suya, despues]);
    if (despues !== undefined) void bajar(despues).catch(() => undefined);
  }, [suya, despues, bajar, soltar]);
  useEffect(() => () => soltar([]), [soltar]);

  // Lo que la calla un rato: solo sigue si sonaba cuando se calló.
  const estadoRef = useUltimo(estado);
  useEffect(() => {
    if (parada) {
      sonabaRef.current = estadoRef.current === 'sonando';
      if (!sonabaRef.current) return;
      audioRef.current?.pause();
      setEstado('pausada');
    } else if (sonabaRef.current) {
      sonabaRef.current = false;
      sonar();
    }
  }, [parada, sonar, estadoRef]);

  return {
    estado,
    alternar: () => {
      if (estado === 'sonando') {
        audioRef.current?.pause();
        setEstado('pausada');
      } else sonar(); // acabado, `play()` vuelve a empezar solo
    },
    quedaVoz: () => estadoRef.current === 'sonando' || estadoRef.current === 'pausada',
    posicion: () => {
      if (vozRef.current === 'nada' || estadoRef.current === 'fallo') return null;
      return vozRef.current === 'puesta' ? (audioRef.current?.currentTime ?? 0) * 1000 : 0;
    },
  };
}
