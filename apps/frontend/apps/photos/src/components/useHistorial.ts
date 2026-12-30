/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La receta que se edita, con lo que se ha ido haciendo y sus capturas (`editor/historial.ts`).
 */
import { useCallback, useMemo, useRef, useState } from 'preact/hooks';
import type { Captura } from '../editor/archivo.js';
import {
  alEmpezar,
  conCaptura,
  conCapturas,
  corregir,
  deshacer,
  editar,
  enmarcar,
  historialDe,
  irA,
  MAX_BYTES_DE_HISTORIA,
  otroFuturo,
  paraGuardar,
  rehacer,
  restablecer,
  restaurada,
  seleccionar,
  sePuedeDeshacer,
  sePuedeRehacer,
  sinCaptura,
  type Historial,
} from '../editor/historial.js';
import { conLoDeDentro } from '../editor/nudos.js';
import type { Punto } from '../editor/pincelada.js';
import { canonica, recetaVacia, type Mascara, type Receta } from '../editor/receta.js';

/** A lo que vuelve el pincel de deshacer. */
export interface Fijada {
  /** De qué momento o de qué captura es (`deMomento`, `deCaptura`). */
  de: string;
  receta: Receta;
}
export const deMomento = (id: number): string => `m${id}`;
export const deCaptura = ({ cuando }: Captura): string => `c${cuando}`;

/** La que se guarda, como texto: dos iguales no tienen nada que guardar entre ellas. */
const escrita = (r: Receta): string => canonica(r) + JSON.stringify(r.capturas ?? []);

export function useHistorial() {
  const [h, setH] = useState<Historial>(() => historialDe(recetaVacia()));
  const [abierta, setAbierta] = useState<Receta>(recetaVacia);
  const [fijada, setFijada] = useState<Fijada | null>(null);
  const [conHistoria, setConHistoria] = useState(false);
  /** Lo que mide el marco, que lo sabe quien enseña la foto. */
  const hoja = useRef<Punto>([1, 1]);
  const completa = useMemo(() => conCapturas(h), [h]);
  const [guardada, setGuardada] = useState({ receta: completa, conHistoria: false });
  const sucia = useMemo(
    () =>
      conHistoria !== guardada.conHistoria ||
      (completa !== guardada.receta && escrita(completa) !== escrita(guardada.receta)),
    [completa, conHistoria, guardada],
  );
  return {
    /** Lo que se edita es una vista de otra foto: sin marco propio y sin nada que guardar con ella. */
    deFrente: false,
    receta: h.receta,
    /** Lo seleccionado, que no se guarda con la foto. */
    seleccion: h.seleccion,
    /** Los momentos y las capturas. */
    historial: h,
    deshacible: sePuedeDeshacer(h),
    rehacible: sePuedeRehacer(h),
    /** Empieza de nuevo con una receta (la guardada). */
    abrir: useCallback((r: Receta) => {
      const nuevo = historialDe(r);
      setAbierta(nuevo.receta);
      setFijada(null);
      setH(nuevo);
      setConHistoria(!!r.historia);
      setGuardada({ receta: conCapturas(nuevo), conHistoria: !!r.historia });
    }, []),
    /** Con la que se empezó. */
    abierta,
    /** A la que vuelve el pincel de deshacer, si se ha dicho cuál. */
    fijada,
    fijar: (cual: Fijada = { de: deMomento(h.ahora), receta: h.receta }) => setFijada(cual),
    hoja,
    /**
     * Los cambios seguidos con la misma `clave` se deshacen de una vez. Lo que lleva dentro una forma
     * compuesta va a donde vaya ella.
     */
    cambiar: useCallback(
      (como: (r: Receta) => Receta, clave?: string) =>
        setH((x) => {
          const r = como(x.receta);
          const pasos = conLoDeDentro(
            alEmpezar(x, clave).pasos,
            x.receta.pasos,
            r.pasos,
            hoja.current,
          );
          return editar(x, pasos === r.pasos ? r : { ...r, pasos }, clave);
        }),
      [],
    ),
    /** Lo que el núcleo termina después de un cambio. */
    corregir: useCallback((de: Receta, receta: Receta) => setH((x) => corregir(x, de, receta)), []),
    seleccionar: useCallback(
      (cual: Mascara | undefined, clave?: string) => setH((x) => seleccionar(x, cual, clave)),
      [],
    ),
    /** Otro marco, y lo seleccionado donde estaba: un cambio de los dos a la vez. */
    enmarcar: useCallback(
      (r: Receta, cual: Mascara | undefined) => setH((x) => enmarcar(x, r, cual)),
      [],
    ),
    deshacer: useCallback(() => setH(deshacer), []),
    rehacer: useCallback(() => setH(rehacer), []),
    restablecer: useCallback(() => setH(restablecer), []),
    irA: useCallback((id: number) => setH((x) => irA(x, id)), []),
    otroFuturo: useCallback((id: number) => setH((x) => otroFuturo(x, id)), []),

    capturar: useCallback((nombre: string) => setH((x) => conCaptura(x, nombre)), []),
    quitarCaptura: useCallback((cuando: number) => setH((x) => sinCaptura(x, cuando)), []),
    /** Las deja como estaban: deshacer haber quitado una. */
    ponerCapturas: useCallback(
      (capturas: readonly Captura[]) => setH((x) => ({ ...x, capturas })),
      [],
    ),
    restaurar: useCallback(
      (c: Captura, rotulo: string) => setH((x) => restaurada(x, c, rotulo)),
      [],
    ),

    /** Si se guarda también lo que se ha ido haciendo. */
    conHistoria,
    setConHistoria,
    /** Si hay algo que no se ha guardado. */
    sucia,
    /** La receta con lo que va con ella. */
    paraGuardar: () => paraGuardar(h, conHistoria ? MAX_BYTES_DE_HISTORIA : 0),
    /** Lo de ahora queda guardado. */
    darPorGuardada: () => setGuardada({ receta: completa, conHistoria }),
  };
}
export type HistorialVivo = ReturnType<typeof useHistorial>;
