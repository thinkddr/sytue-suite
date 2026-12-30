/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde se guardan los pinceles de cada persona: en este navegador, en su propia base (ADR 0113). En
 * `localStorage` no caben, que un pincel de una imagen ocupa miles de bytes. Fyne guarda el MISMO JSON
 * en un fichero (`apps/fyne/apps/photos/pinceles.go`).
 */
import { useCallback, useLayoutEffect, useRef, useState } from 'preact/hooks';
import { useUltimo } from '@sytue/ui';
import { leerBiblioteca, type Biblioteca } from '../editor/biblioteca.js';

const BASE = 'sytue-fotos-pinceles';
const ALMACEN = 'bibliotecas';

const pedido = <V>(p: IDBRequest<V>): Promise<V> =>
  new Promise((si, no) => {
    p.onsuccess = () => si(p.result);
    p.onerror = () => no(p.error ?? new Error('sin almacenamiento'));
  });

/** Una transacción sobre la base, que se crea la primera vez. */
async function con<V>(
  modo: IDBTransactionMode,
  hacer: (s: IDBObjectStore) => Promise<V>,
): Promise<V> {
  const abrir = indexedDB.open(BASE, 1);
  abrir.onupgradeneeded = () => abrir.result.createObjectStore(ALMACEN);
  const base = await pedido(abrir);
  try {
    const tx = base.transaction(ALMACEN, modo);
    const acabada = new Promise<void>((si, no) => {
      tx.oncomplete = () => si();
      tx.onabort = () => no(tx.error ?? new Error('sin almacenamiento'));
    });
    const [sale] = await Promise.all([hacer(tx.objectStore(ALMACEN)), acabada]);
    return sale;
  } finally {
    base.close();
  }
}

export const biblioteca = (persona: string): Promise<Biblioteca> =>
  con('readonly', async (s) => leerBiblioteca(await pedido(s.get(persona))));

/**
 * La cambia y devuelve cómo queda. Se lee y se escribe en la misma transacción: dos pestañas pueden
 * estar haciéndolo a la vez, y una no pisa lo de la otra.
 */
export const cambiarBiblioteca = (
  persona: string,
  como: (b: Biblioteca) => Biblioteca,
): Promise<Biblioteca> =>
  con('readwrite', async (s) => {
    const b = como(leerBiblioteca(await pedido(s.get(persona))));
    await pedido(s.put(b, persona));
    return b;
  });

type Cambio = (b: Biblioteca) => Biblioteca;

/**
 * Los pinceles de alguien, y cómo cambiarlos: devuelve lo que queda. Lo que no se ha podido guardar
 * vale igual hasta que se cierre la página, y se avisa.
 */
export function useBiblioteca(
  persona: string,
  alNoGuardar: () => void,
): readonly [Biblioteca, (como: Cambio) => Promise<Biblioteca>] {
  const [b, setB] = useState<Biblioteca>([]);
  const ahora = useRef(b);
  const avisar = useUltimo(alNoGuardar);
  const poner = (nueva: Biblioteca) => {
    ahora.current = nueva;
    setB(nueva);
  };
  useLayoutEffect(() => {
    let vivo = true;
    biblioteca(persona).then(
      (x) => vivo && poner(x),
      // Sin almacenamiento, los que se hagan duran lo que la página.
      () => undefined,
    );
    return () => {
      vivo = false;
    };
  }, [persona]);
  const cambiar = useCallback(
    async (como: Cambio) => {
      let queda: Biblioteca;
      try {
        queda = await cambiarBiblioteca(persona, como);
      } catch {
        queda = como(ahora.current);
        avisar.current();
      }
      poner(queda);
      return queda;
    },
    [persona, avisar],
  );
  return [b, cambiar];
}
