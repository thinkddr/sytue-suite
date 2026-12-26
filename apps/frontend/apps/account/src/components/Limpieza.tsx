/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Quitar de una vez lo que lleva 90 días olvidado: contraseñas de aplicación y
 * dispositivos. La tanda va en fila (`enSerie`) y después se RELEE la lista, que es quien
 * dice qué se ha hecho: lo que ya no está, hecho; lo que sigue, sin hacer. Si la relectura
 * tampoco llega no se afirma ninguna de las dos cosas y se ofrece volver a mirar.
 *
 * Si el servicio pide esperar (429), se para, se dice cuántas quedan y cuánto falta, y el
 * botón no vuelve a estar disponible hasta entonces: insistir alargaría la espera.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, InlineHelp } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { enSerie } from '../lib/enSerie.js';
import { VolverAEntrar } from '@sytue/shell';

type Resultado =
  | { clase: 'hecho'; hechas: number }
  | { clase: 'parcial'; hechas: number; quedan: number }
  | { clase: 'limite'; hechas: number; quedan: number; segundos: number }
  | { clase: 'sesion' }
  | { clase: 'duda' };

export interface Limpieza {
  /** Hay una tanda en marcha, o el servicio ha pedido esperar. */
  ocupada: boolean;
  avance: { hechas: number; total: number } | null;
  resultado: Resultado | null;
  limpiar: (ids: readonly string[]) => Promise<void>;
  /** Tras una duda: vuelve a mirar la lista. */
  comprobar: () => Promise<void>;
}

export function useLimpieza(
  borrar: (id: string) => Promise<Response>,
  releer: () => Promise<readonly { id: string }[] | null>,
): Limpieza {
  const [avance, setAvance] = useState<Limpieza['avance']>(null);
  const [resultado, setResultado] = useState<Resultado | null>(null);
  const [esperando, setEsperando] = useState(false);
  const relojRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const pedidasRef = useRef<readonly string[]>([]);
  useEffect(
    () => () => {
      if (relojRef.current) clearTimeout(relojRef.current);
    },
    [],
  );

  async function contar(esperaMs: number): Promise<void> {
    const lista = await releer();
    if (!lista) {
      setResultado({ clase: 'duda' });
      return;
    }
    const siguen = new Set(lista.map((x) => x.id));
    const total = pedidasRef.current.length;
    const quedan = pedidasRef.current.filter((id) => siguen.has(id)).length;
    const hechas = total - quedan;
    if (quedan === 0) setResultado({ clase: 'hecho', hechas });
    else if (esperaMs > 0)
      setResultado({ clase: 'limite', hechas, quedan, segundos: Math.ceil(esperaMs / 1000) });
    else setResultado({ clase: 'parcial', hechas, quedan });
  }

  async function limpiar(ids: readonly string[]): Promise<void> {
    pedidasRef.current = ids;
    setResultado(null);
    setAvance({ hechas: 0, total: ids.length });
    const { fin, esperaMs } = await enSerie(ids, borrar, (hechas) =>
      setAvance({ hechas, total: ids.length }),
    );
    if (fin === 'limite') {
      setEsperando(true);
      relojRef.current = setTimeout(() => setEsperando(false), esperaMs);
    }
    if (fin === 'sesion') setResultado({ clase: 'sesion' });
    else await contar(esperaMs);
    setAvance(null);
  }

  return {
    ocupada: avance !== null || esperando,
    avance,
    resultado,
    limpiar,
    comprobar: () => contar(0),
  };
}

/** Cómo va y cómo ha quedado la tanda. Siempre montado, para que se anuncie. */
export function AvisoDeLimpieza({ t, limpieza }: { t: T; limpieza: Limpieza }): JSX.Element {
  const { avance, resultado: r } = limpieza;
  return (
    <div role="status" class="text-sm empty:hidden">
      {avance ? (
        <p class="text-text-muted">
          {t('cleanup.working', { done: avance.hechas, total: avance.total })}
        </p>
      ) : r?.clase === 'hecho' ? (
        <p class="text-success-text">{t('cleanup.done', { done: r.hechas })}</p>
      ) : r?.clase === 'parcial' ? (
        <p class="text-warning-text">{t('cleanup.partial', { done: r.hechas, left: r.quedan })}</p>
      ) : r?.clase === 'limite' ? (
        <p class="text-warning-text">
          {t('cleanup.partial', { done: r.hechas, left: r.quedan })}{' '}
          {t('cleanup.wait', { seconds: r.segundos })}
        </p>
      ) : r?.clase === 'sesion' ? (
        <VolverAEntrar motivo={t('security.session_expired')} reautenticar={false} />
      ) : r?.clase === 'duda' ? (
        <SinSaber t={t} onMirar={() => void limpieza.comprobar()} />
      ) : null}
    </div>
  );
}

/** «No se sabe si se ha hecho», con el botón que lo aclara. */
export function SinSaber({ t, onMirar }: { t: T; onMirar: () => void }): JSX.Element {
  return (
    <InlineHelp
      tone="warning"
      live="off"
      action={
        <Button variant="secondary" size="sm" onClick={onMirar}>
          {t('cleanup.check')}
        </Button>
      }
    >
      {t('cleanup.unknown')}
    </InlineHelp>
  );
}
