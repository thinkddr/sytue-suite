/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Medir en la foto: lo que hay de un punto a otro, lo que ocupa una capa y, con Alt, lo que la elegida se
 * separa de la que hay debajo del puntero. No deja nada en la receta, salvo cuánto mide de verdad.
 */
import { useEffect, useState } from 'preact/hooks';
import { usePointerDrag } from '@sytue/ui';
import { rumbosDe, type Rect, type Tramo } from '../editor/cuadriculas.js';
import { areaDe, entrePuntos, perimetroDe, recta, separacion } from '../editor/medir.js';
import { contiene } from '../editor/objetos.js';
import type { Punto } from '../editor/pincelada.js';
import type { AyudasVivas } from './useAyudas.js';

/** Un toque se nota a esta distancia de una línea, y uno que se mueve menos no la arrastra. */
const CERCA = 6;

const NADA: readonly Tramo[] = [];

export function useMedir({
  a,
  enMarco,
  elegida,
}: {
  a: AyudasVivas;
  enMarco: (e: PointerEvent) => Punto;
  elegida: number | null;
}) {
  const [modo, setModo] = useState<'linea' | 'area'>('linea');
  /** En partes del marco. */
  const [linea, setLinea] = useState<readonly [Punto, Punto] | null>(null);
  /** Se ha dado el primer toque, y falta el otro. */
  const [aMedias, setAMedias] = useState(false);
  const [cuales, setCuales] = useState<readonly number[]>([]);
  /** Hasta qué se dice lo que hay desde la elegida: otra capa, o los bordes de la foto. */
  const [hasta, setHasta] = useState<number | 'pagina' | null>(null);

  const llevar = (de: Punto, e: PointerEvent) => {
    const p = enMarco(e);
    const va = e.shiftKey
      ? a.enPartes(recta(a.enPx(de), a.enPx(p), rumbosDe(a.q, a.hoja)))
      : a.punto(e, p);
    setLinea([de, va]);
  };
  const arrastre = usePointerDrag<{ de: Punto; movido: boolean }>({
    onMove: ({ data, dxRaw, dyRaw }, e) => {
      data.movido ||= Math.hypot(dxRaw, dyRaw) >= CERCA;
      if (data.movido) llevar(data.de, e);
    },
    onEnd: ({ movido }) => setAMedias(!movido),
  });

  const objetos = a.sueltas.map(({ paso }) => (paso.oculto ? undefined : a.objeto(paso)));
  /** La de más arriba que haya ahí. */
  const debajo = (p: Punto, menos: readonly number[] = []): number =>
    objetos.findLastIndex(
      (o, i) => o && !menos.includes(i) && contiene(o, a.enPx(p), CERCA / a.escala()),
    );
  /** Una capa y todo lo que lleva dentro, o en lo que está. */
  const familia = (n: number): number[] => {
    const suya = a.sueltas[n]!.ruta;
    return a.sueltas.flatMap(({ ruta }, i) => {
      const corta = Math.min(ruta.length, suya.length);
      return ruta.slice(0, corta).every((x, k) => x === suya[k]) ? [i] : [];
    });
  };

  const mirando = hasta !== null;
  useEffect(() => {
    if (!mirando) return;
    const dejar = (e: Event) => {
      if (!(e instanceof KeyboardEvent) || e.key === 'Alt') setHasta(null);
    };
    window.addEventListener('keyup', dejar);
    window.addEventListener('blur', dejar);
    return () => {
      window.removeEventListener('keyup', dejar);
      window.removeEventListener('blur', dejar);
    };
  }, [mirando]);

  const suyos = cuales.map((i) => objetos[i]).filter((o) => o !== undefined);
  const [w, h] = a.hoja;
  const deLaElegida = elegida === null ? undefined : objetos[elegida]?.caja;
  const deLaOtra: Rect | undefined =
    hasta === 'pagina' ? [0, 0, w, h] : hasta === null ? undefined : objetos[hasta]?.caja;
  const enPixeles = linea && ([a.enPx(linea[0]), a.enPx(linea[1])] as const);
  return {
    modo,
    setModo: (nuevo: typeof modo) => {
      setModo(nuevo);
      setLinea(null);
      setAMedias(false);
      setCuales([]);
    },
    /** La línea, en píxeles del marco, y lo que mide. */
    linea: enPixeles && {
      tramo: enPixeles,
      ...entrePuntos(...enPixeles),
      ancho: Math.abs(enPixeles[1][0] - enPixeles[0][0]),
      alto: Math.abs(enPixeles[1][1] - enPixeles[0][1]),
    },
    /** Las capas que se miden, y lo que suman. */
    medidas: suyos,
    area: suyos.reduce((suma, o) => suma + areaDe(o.borde), 0),
    perimetro: suyos.reduce((suma, o) => suma + perimetroDe(o.borde, o.abierto), 0),
    /** Lo que hay de la elegida a la otra. */
    separa: deLaElegida && deLaOtra ? separacion(deLaElegida, deLaOtra) : NADA,
    pulsar: (e: PointerEvent, suelto: Punto) => {
      if (modo === 'area') {
        const i = debajo(suelto);
        if (i < 0) setCuales([]);
        else if (!e.shiftKey) setCuales([i]);
        else setCuales((x) => (x.includes(i) ? x.filter((y) => y !== i) : [...x, i]));
        return;
      }
      if (aMedias && linea) {
        llevar(linea[0], e);
        setAMedias(false);
        return;
      }
      const de = a.punto(e, suelto);
      setLinea([de, de]);
      arrastre.iniciarArrastre(e, { de, movido: false });
    },
    /** El puntero pasa por encima sin nada pulsado. */
    sobrevolar: (e: PointerEvent, midiendo: boolean) => {
      if (midiendo) {
        if (aMedias && linea && e.buttons === 0) llevar(linea[0], e);
        return;
      }
      if (!e.altKey || e.buttons !== 0 || elegida === null || !deLaElegida) {
        setHasta(null);
        return;
      }
      const i = debajo(enMarco(e), familia(elegida));
      setHasta(i < 0 ? 'pagina' : i);
    },
    /** Quita lo medido; `false` si no había nada. */
    soltar: (): boolean => {
      const hay = linea !== null || cuales.length > 0;
      setLinea(null);
      setAMedias(false);
      setCuales([]);
      return hay;
    },
    gestos: arrastre,
  };
}
export type MedirVivo = ReturnType<typeof useMedir>;
