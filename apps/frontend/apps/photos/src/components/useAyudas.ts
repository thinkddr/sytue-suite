/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ayudas de la foto que se edita —guías, columnas, márgenes, cuadrícula y reglas—, lo que cada
 * persona tiene a la vista de ellas, y el imán: a qué se pega lo que se mueve. Las herramientas le dan
 * por dónde va el puntero y siguen por donde él diga.
 */
import type { RefObject } from 'preact';
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { Ayudas } from '../editor/ayudas.js';
import {
  compasDe,
  familiasDe,
  fina,
  type Compas,
  type Familia,
  type Rect,
} from '../editor/cuadriculas.js';
import { medidaDelTexto } from '../editor/encima.js';
import {
  conTallas,
  cuadrar,
  dianasDe,
  elegirCandidatas,
  pegar,
  pegarEnRecta,
  piezaDePunto,
  piezaEntera,
  siguen,
  type Pegada,
  type Senyal,
} from '../editor/iman.js';
import { piezaDe } from '../editor/marcoDeImagen.js';
import { pixelesDeRegla, PPP_DE_OFICIO } from '../editor/medidas.js';
import type { Cobertura } from '../editor/nucleo.js';
import { objetoDe, type Objeto } from '../editor/objetos.js';
import { preciso, type Punto } from '../editor/pincelada.js';
import type { Paso, Receta } from '../editor/receta.js';
import { sueltasDe } from '../editor/sueltas.js';
import type { AyudaALaVista } from '../editor/catalogo-ayudas.js';
import { alternada, leerAyudas, VER, type TarjetaDeAbajo } from '../lib/ayudas.js';
import { useApunte } from '../lib/personal.js';
import { cajaEnMesa } from '../lib/puntero.js';
import { medidaDe } from './OtrasFotos.js';
import type { HistorialVivo } from './useHistorial.js';

type Eje = 0 | 1;

/** Lo menos que hay entre dos líneas cualesquiera, en píxeles de la pantalla. */
const MINIMO = 4;

/** Cómo se lleva un punto, además de por donde vaya el puntero. */
export interface ComoVa {
  /** Las capas que se mueven con él: a esas no se pega. */
  movidas?: readonly number[];
  /** En qué ejes cuenta; sin decirlo, en los dos. */
  ejes?: readonly [boolean, boolean];
  /** De dónde sale la recta por la que tiene que ir. */
  recta?: Punto | undefined;
  /** Al estirar algo: lo que no se mueve, y hacia dónde crece. */
  tallas?: { fijo: Punto; hacia: readonly [number, number] };
  /** Es una guía: a las otras no se pega. */
  sinGuias?: boolean;
  /** Es el cero de las reglas, y la cuadrícula que sale de él va con él. */
  sinCero?: boolean;
  /** Es la selección: a sí misma no se pega. */
  sinCogido?: boolean;
}

/** Lo que se enseña mientras algo está pegado: por dónde, y a qué se podría pegar. */
export interface Pegado {
  senyales: readonly Senyal[];
  candidatas: readonly Objeto[];
}
const NINGUNA = Object.fromEntries(
  Object.keys(VER).map((k) => [k, false]),
) as unknown as typeof VER;
const SUELTO: Pegado = { senyales: [], candidatas: [] };

/** Cambia las ayudas de una receta; las que quedan vacías no van. */
export function conAyudas(receta: Receta, como: (a: Ayudas) => Ayudas): Receta {
  const { ayudas: antes = {}, ...r } = receta;
  const nuevas = como(antes);
  if (nuevas === antes) return receta;
  const quedan = Object.entries(nuevas).filter(([, v]) => Object.keys(v as object).length > 0);
  return quedan.length > 0 ? { ...r, ayudas: Object.fromEntries(quedan) } : r;
}

export function useAyudas({
  persona,
  h,
  caja,
  hoja,
  ppp,
}: {
  persona: string;
  h: HistorialVivo;
  /** Lo que ocupa la foto en la pantalla. */
  caja: RefObject<HTMLElement | null>;
  /** Lo que mide de verdad, en píxeles. */
  hoja: Punto;
  /** Los puntos por pulgada que dice; cero, ninguno. */
  ppp: number;
}) {
  const [prefs, cambiarPrefs] = useApunte('ayudas', persona, leerAyudas);
  const { receta, cambiar } = h;
  const ayudas = receta.ayudas ?? {};
  const q = ayudas.params ?? {};
  const { iman } = prefs;
  /** De frente no hay ayudas: las de la foto son de la foto. */
  const ver = h.deFrente ? NINGUNA : prefs.ver;
  const [pegado, setPegado] = useState(SUELTO);
  /** Lo seleccionado, que lo saben las herramientas. */
  const cogido = useRef<Cobertura | null>(null);

  // Las últimas capas que se han tocado, de la más nueva a la más vieja.
  const recientes = useRef<number[]>([]);
  const sueltas = sueltasDe(receta);
  const deAntes = useRef(sueltas);
  useLayoutEffect(() => {
    const pasos = (s: typeof sueltas) => s.map((x) => x.paso);
    recientes.current = siguen(recientes.current, pasos(deAntes.current), pasos(sueltas));
    deAntes.current = sueltas;
    // eslint-disable-next-line react-hooks/exhaustive-deps -- las sueltas salen de los pasos
  }, [receta.pasos]);
  const tocar = useCallback((n: number | null) => {
    if (n !== null) recientes.current = [n, ...recientes.current.filter((x) => x !== n)];
  }, []);

  // Se suelte donde se suelte, lo pegado deja de enseñarse.
  const hayPegado = pegado !== SUELTO;
  useEffect(() => {
    if (!hayPegado) return;
    const soltar = () => setPegado(SUELTO);
    window.addEventListener('pointerup', soltar);
    window.addEventListener('pointercancel', soltar);
    return () => {
      window.removeEventListener('pointerup', soltar);
      window.removeEventListener('pointercancel', soltar);
    };
  }, [hayPegado]);

  const [w, alto] = hoja;
  /** Los píxeles que hay en una unidad de la regla de ese eje. */
  const unidadEn = (eje: Eje): number =>
    pixelesDeRegla(prefs.unidad, q, hoja, eje, ppp || PPP_DE_OFICIO);
  /** Cada cuántas de las suyas va una marca; `escala`, los píxeles de la pantalla que ocupa uno. */
  const compasEn = (eje: Eje, escala: number): Compas =>
    compasDe(unidadEn(eje), escala, prefs.unidad === 'px');
  const familias = (escala: number): readonly Familia[] => {
    const enPixeles = (eje: Eje): Compas => {
      const c = compasEn(eje, escala);
      return { ...c, cada: c.cada * unidadEn(eje) };
    };
    return familiasDe(q, hoja, [enPixeles(0), enPixeles(1)]).map((f) => fina(f, MINIMO / escala));
  };

  // Una capa no cambia por dentro: con el mismo marco, su forma es la de antes.
  // eslint-disable-next-line react-hooks/exhaustive-deps -- con otro marco, se empieza de nuevo
  const formas = useMemo(() => new WeakMap<Paso, Objeto>(), [w, alto]);
  /** La forma de una capa, en píxeles del marco. */
  const objeto = (p: Paso): Objeto | undefined => {
    const ya = formas.get(p);
    if (ya) return ya;
    const suya = objetoDe(p, hoja, (x) => {
      if (x.tipo !== 'texto') return medidaDe(x) ?? undefined;
      const m = medidaDelTexto(x, alto);
      return [m.ancho, m.alto];
    });
    // La de un grupo depende de fotos que pueden no haber llegado.
    if (suya && p.tipo !== 'grupo') formas.set(p, suya);
    return suya;
  };

  /** Los píxeles de la pantalla que ocupa uno de la foto. */
  const escala = (): number => (caja.current ? cajaEnMesa(caja.current).ancho : 0) / w || 1;
  const enPx = ([x, y]: Punto): Punto => [x * w, y * alto];
  const enPartes = ([x, y]: Punto): Punto => [preciso(x / w), preciso(y / alto)];
  const loCogido = (): Rect | undefined => {
    const p = cogido.current && piezaDe(cogido.current, w, alto);
    return p ? [p.cx - p.w / 2, p.cy - p.h / 2, p.cx + p.w / 2, p.cy + p.h / 2] : undefined;
  };
  /** Todo a lo que se puede pegar algo, y a cuántos píxeles se nota. Lo que no se ve no cuenta. */
  const alrededor = ({ movidas = [], sinGuias, sinCero, sinCogido }: ComoVa) => {
    const suEscala = escala();
    const ramas = sueltas.map(({ paso, ruta }) => ({
      ruta,
      oculta: !!paso.oculto,
      siniman: !!paso.siniman,
    }));
    const objetos = iman.si
      ? elegirCandidatas(iman, ramas, movidas, recientes.current)
          .map((i) => objeto(sueltas[i]!.paso))
          .filter((o) => o !== undefined)
      : [];
    const { columnas: _, filas: _f, ...sinColumnas } = q;
    const seVen: Ayudas = {
      ...(ver.guias && !sinGuias ? ayudas : {}),
      params: ver.columnas ? q : sinColumnas,
    };
    return {
      objetos,
      alcance: iman.alcance / suEscala,
      dianas: dianasDe(
        { ...iman, margenes: iman.margenes && ver.margenes },
        seVen,
        hoja,
        objetos,
        sinCogido ? undefined : loCogido(),
        ver.cuadricula && !(sinCero && !q.rejilla) ? familias(suEscala) : [],
      ),
    };
  };
  const ensenyar = ({ senyales }: Pegada, objetos: readonly Objeto[]) => {
    const candidatas = iman.ensenyar ? objetos : [];
    setPegado(senyales.length + candidatas.length > 0 ? { senyales, candidatas } : SUELTO);
  };
  /** Con Alt, el imán no cuenta. */
  const suelto = ({ altKey }: { altKey: boolean }): boolean => {
    if (altKey) setPegado(SUELTO);
    return altKey;
  };

  return {
    prefs,
    cambiarPrefs,
    ver,
    /** De frente solo queda el imán: guías y cuadrícula son de la foto. */
    deFrente: h.deFrente,
    ayudas,
    q,
    hoja,
    alternar: (cual: AyudaALaVista) => {
      if (!h.deFrente) cambiarPrefs((p) => ({ ...p, ver: { ...p.ver, [cual]: !p.ver[cual] } }));
    },
    alternarTarjeta: (cual: TarjetaDeAbajo, mesa: number) => {
      cambiarPrefs((p) => ({ ...p, ...alternada(p, cual, mesa) }));
    },
    alternarIman: () => {
      cambiarPrefs((p) => ({ ...p, iman: { ...p.iman, si: !p.iman.si } }));
    },
    /** Cambia lo que va con la foto. */
    con: (como: (a: Ayudas) => Ayudas, clave?: string) =>
      cambiar((r) => conAyudas(r, como), clave && `ayudas:${clave}`),
    conParams: (params: Record<string, number | undefined>, clave?: string) =>
      cambiar(
        (r) =>
          conAyudas(r, (a) => ({
            ...a,
            params: Object.fromEntries(
              Object.entries({ ...a.params, ...params }).filter(
                (x): x is [string, number] => x[1] !== undefined,
              ),
            ),
          })),
        clave && `ayudas:${clave}`,
      ),
    unidadEn,
    compasEn,
    familias,
    objeto,
    sueltas,
    cogido,
    tocar,
    pegado,
    escala,
    enPx,
    enPartes,
    /** Un punto que se lleva, en partes del marco. */
    punto: (e: { altKey: boolean }, p: Punto, como: ComoVa = {}): Punto => {
      if (suelto(e)) return p;
      const { ejes = [true, true], recta, tallas } = como;
      const { objetos, alcance, dianas } = alrededor(como);
      const px = enPx(p);
      const d = tallas ? conTallas(dianas, enPx(tallas.fijo), tallas.hacia) : dianas;
      const pegada = recta
        ? pegarEnRecta(d, enPx(recta), px, alcance)
        : pegar(d, piezaDePunto(px, ejes), alcance);
      ensenyar(pegada, objetos);
      const va = recta ? pegada.d : cuadrar(iman, px, pegada.d);
      return enPartes([px[0] + va[0], px[1] + va[1]]);
    },
    /** Algo que se lleva entero: cuánto se mueve, en partes del marco. */
    entero: (
      e: { altKey: boolean },
      o: Pick<Objeto, 'caja' | 'claves'>,
      d: Punto,
      como: ComoVa = {},
    ): Punto => {
      if (suelto(e)) return d;
      const { objetos, alcance, dianas } = alrededor(como);
      const [x, y] = enPx(d);
      const ahora = piezaEntera(
        [o.caja[0] + x, o.caja[1] + y, o.caja[2] + x, o.caja[3] + y],
        o.claves.map((p): Punto => [p[0] + x, p[1] + y]),
      );
      const pegada = pegar(dianas, ahora, alcance);
      ensenyar(pegada, objetos);
      return enPartes(cuadrar(iman, [o.caja[0], o.caja[1]], [x + pegada.d[0], y + pegada.d[1]]));
    },
  };
}
export type AyudasVivas = ReturnType<typeof useAyudas>;
