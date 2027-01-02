/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Tocar los nudos de las curvas elegidas: cuáles lo están, lo que se arrastra y las órdenes al núcleo, que es
 * quien hace las cuentas (`trazado.Ordenar`). Las de un mismo gesto salen todas de cómo estaban las curvas al
 * empezar, así que de las que se juntan basta con la última.
 */
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { usePointerDrag, useUltimo } from '@sytue/ui';
import {
  curvaDe,
  cuantosNudos,
  cajaDeNudos,
  enElLazo,
  esCabo,
  esDeCurvas,
  NUDO,
  nudoDe,
  tocar,
  vistaDe,
  type Toque,
  type Vista,
} from '../editor/nudos.js';
import {
  ordenarEnNucleo,
  type GuiaDeNudos,
  type HechoConNudos,
  type ImanDeNudos,
  type OrdenDeNudos,
} from '../editor/nucleo.js';
import type { Punto } from '../editor/pincelada.js';
import { conNudosDeMas, type Paso, type Receta } from '../editor/receta.js';
import { repuestas, type Suelta } from '../editor/sueltas.js';
import type { AyudasVivas } from './useAyudas.js';

type Params = Record<string, number>;

/** Lo que ocupa un dedo o la punta del ratón al acertar, en píxeles de la pantalla. */
const ACIERTO = 9;
const ACIERTO_DEL_DEDO = 18;
/** Por menos que esto no se ha arrastrado: es un toque. */
export const CERCA = 4;
/** El botón derecho del ratón, de los que van pulsados. */
const DERECHO = 2;
/** Lo que hay que quedarse encima de otro nudo para copiar sus asas, en ms. */
const REPOSO = 600;

/** Lo que se hace de una vez, y se deshace de una vez. */
export interface GestoDeNudos {
  clave: string;
  /** Las capas al empezar y cuáles son; sin decirlas, las elegidas al hacer la primera orden. */
  de?: readonly Paso[];
  en?: readonly number[] | null;
  /** Las que se quedan elegidas con la que se estrene. */
  con?: readonly number[];
  /** La capa la ha estrenado el gesto. */
  nueva?: boolean;
  /** Lo que se toca es la curva entera, y al acabar sigue sin haber ninguno elegido. */
  enteras?: boolean;
  /** La última que se ha pedido, si aún no se ha hecho. */
  pide?: Pedido | undefined;
  /** Se avisa cada vez que se hace una; `false`, no se ha podido. */
  alSalir?: ((bien: boolean) => void) | undefined;
}
/** Una orden, o cómo sale de lo que haya cuando le toque; `null`, ya no hay nada que hacer. */
type Pedido = OrdenDeNudos | ((v: Vista) => OrdenDeNudos | null);

/** A qué se pegan los nudos, además de a lo que se pega lo demás. */
export type ImanDeCurvas = Omit<ImanDeNudos, 'cerca' | 'fuera'>;

export interface Arrastre {
  que: 'nudo' | 'asa' | 'tramo' | 'marco' | 'lazo';
  g: GestoDeNudos;
  /** Dónde se pulsó y dónde estaba lo que se ha cogido, en píxeles del marco. */
  desde: Punto;
  estaba: Punto;
  toque: Toque;
  /** Los elegidos con los que va, y los que había. */
  cuales: readonly number[];
  antes: readonly number[];
  /** Al soltar sin haberlo movido, solo queda elegido ese. */
  solo: boolean;
  /** Los que ya estaban, que lo rodeado se suma a ellos. */
  base: readonly number[];
  movido: boolean;
  vista: Vista;
  fijas: boolean;
  /** Con Ctrl las asas tampoco siguen al nudo, si Ctrl no es lo que ha traído hasta aquí. */
  conCtrl: boolean;
  /** El nudo del que copia las asas, y desde cuándo se está encima de él. */
  como?: number | undefined;
  encima?: { nudo: number; espera: ReturnType<typeof setTimeout> } | undefined;
  /** Por dónde va el puntero, y cuánto y hasta dónde ha llevado al nudo. */
  va?: readonly [PointerEvent, Punto, Punto];
  /** El otro cabo sobre el que se ha soltado. */
  cose: boolean;
}

/** Las órdenes que, sin ningún nudo elegido, son para la curva entera. */
const DE_LA_CURVA: ReadonlySet<OrdenDeNudos['que']> = new Set([
  'cerrar',
  'alisar',
  'unir',
  'revertir',
]);

let gestos = 0;
const NINGUNO: readonly number[] = [];
const SIN_GUIAS: readonly GuiaDeNudos[] = [];

const igual = (a: readonly (Paso | null)[], b: readonly Paso[]): boolean =>
  a.every((p, i) => p === b[i] || JSON.stringify(p) === JSON.stringify(b[i]));

/** La misma lista mientras lleve lo mismo, para no rehacer lo que sale de ella. */
function useLaMisma<X>(lista: readonly X[]): readonly X[] {
  const previa = useRef(lista);
  if (previa.current.length !== lista.length || previa.current.some((x, i) => x !== lista[i])) {
    previa.current = lista;
  }
  return previa.current;
}

export function useNudos({
  a,
  receta,
  sueltas,
  elegidas,
  activa,
  enMarco,
  cambiar,
  anyadir,
  quitar,
  elegirVarias,
  alFallar,
  alNoCaber,
}: {
  a: AyudasVivas;
  receta: Receta;
  sueltas: readonly Suelta[];
  /** Las capas elegidas. */
  elegidas: readonly number[];
  /** ¿Está puesta la herramienta de nudos, o la pluma? */
  activa: boolean;
  enMarco: (e: PointerEvent) => Punto;
  cambiar: (como: (r: Receta) => Receta, clave?: string) => void;
  /** Pone una capa nueva, la deja elegida y dice cuál es. */
  anyadir: (p: Paso, clave?: string) => number;
  quitar: (n: number, clave: string) => void;
  elegirVarias: (cuales: readonly number[]) => void;
  alFallar: () => void;
  /** Lo que sale tiene más nudos de los que se pueden guardar: se deja como estaba. */
  alNoCaber: () => void;
}) {
  const [elegidos, setElegidos] = useState({ de: '', cuales: NINGUNO });
  const [guias, setGuias] = useState(SIN_GUIAS);
  /** Lo que rodea el puntero, en píxeles del marco. */
  const [rodeando, setRodeando] = useState<readonly Punto[] | null>(null);
  const [iman, setIman] = useState<ImanDeCurvas>({
    nudos: true,
    trazo: false,
    todos: false,
    asas: false,
    obra: false,
  });
  /** Lo que hay debajo del puntero, que es lo que se tocaría. */
  const [sobre, setSobre] = useState<Toque | null>(null);
  /** Enseña hacia dónde va cada curva. */
  const [sentido, setSentido] = useState(false);
  /** Lo que se toca se suma a lo elegido, sin tener que pulsar Mayús. */
  const [varios, setVarios] = useState(false);
  /** Se alinean con la foto, y no con lo que ocupan ellos. */
  const [aLaFoto, setALaFoto] = useState(false);
  /** Los elegidos se manejan todos a la vez, con una caja como la de una forma. */
  const [enCaja, setEnCaja] = useState(false);
  /** Y la caja es la de lo que se ve de sus curvas, y no la de los nudos. */
  const [deCurvas, setDeCurvas] = useState(false);
  const [caja, setCaja] = useState<{ q: Params; capas: readonly Paso[] | null } | null>(null);

  const indices = useLaMisma(
    activa
      ? elegidas.filter(
          (n) => sueltas[n] && esDeCurvas(sueltas[n].paso) && !sueltas[n].paso.bloqueo,
        )
      : NINGUNO,
  );
  const capas = useLaMisma(indices.map((n) => sueltas[n]!.paso));
  const [w, h] = a.hoja;
  const vista = useMemo(() => vistaDe(capas, [w, h]), [capas, w, h]);
  const cuantos = cuantosNudos(vista);
  const de = indices.join();
  const cuales = useLaMisma(
    elegidos.de === de ? elegidos.cuales.filter((i) => i < cuantos) : NINGUNO,
  );
  const todos = Array.from({ length: cuantos }, (_, i) => i);
  const elegir = (nuevos: readonly number[], deEsas = de) => {
    setElegidos({ de: deEsas, cuales: nuevos });
    setCaja(null);
  };

  // ── Las órdenes ───────────────────────────────────────────────────────────

  const viva = useUltimo({ receta, indices, capas });
  const cola = useRef(Promise.resolve());

  /** A qué se pega una curva, si no son las que se están tocando. */
  const otras = (mias: readonly number[]): Paso[] =>
    a.prefs.iman.si && (iman.nudos || iman.trazo)
      ? sueltasVisibles(sueltas).flatMap((s, n) =>
          s && s.paso.tipo === 'trazado' && s.paso.figura !== 'qr' && !mias.includes(n)
            ? [s.paso]
            : [],
        )
      : [];

  const pedir = (g: GestoDeNudos, orden: Pedido) => {
    const yaVa = g.pide !== undefined;
    g.pide = orden;
    if (yaVa) return;
    cola.current = cola.current.then(async () => {
      const { pide } = g;
      g.pide = undefined;
      if (!pide) return; // se ha dejado como estaba
      const antes = viva.current;
      const deEstas = (g.de ??= antes.capas);
      if (g.en === undefined) g.en = antes.indices;
      const que = typeof pide === 'function' ? pide(vistaDe(deEstas, a.hoja)) : pide;
      if (deEstas.length === 0 || !que) return;
      try {
        const suyas = que.iman ? otras(g.en ?? []) : [];
        const sale = await ordenarEnNucleo(deEstas, a.hoja, que, suyas);
        if (g.en && conNudosDeMas(repuestas(antes.receta, g.en, sale.pasos)[0], antes.receta)) {
          g.alSalir?.(false);
          alNoCaber();
          return;
        }
        setGuias(sale.guias.length > 0 ? sale.guias : SIN_GUIAS);
        poner(g, sale);
        g.alSalir?.(true);
      } catch {
        g.alSalir?.(false);
        alFallar();
      }
    });
  };
  /** Deja las capas como han salido, y elegidos los nudos que dice. */
  const poner = (g: GestoDeNudos, sale: HechoConNudos) => {
    const ahora = viva.current;
    const deVerdad = (cuales: readonly number[], pasos: readonly Paso[], r = ahora.receta) => {
      viva.current = { receta: r, indices: cuales, capas: pasos };
      setElegidos({ de: cuales.join(), cuales: g.enteras ? NINGUNO : sale.cuales });
    };
    const { en } = g;
    if (!en) {
      const nueva = sale.pasos[0]!;
      const n = anyadir(nueva, g.clave);
      Object.assign(g, { en: [n], nueva: true });
      // Las de encima suben un puesto.
      const con = (g.con ?? []).map((i) => (i >= n ? i + 1 : i));
      if (con.length > 0) elegirVarias([n, ...con]);
      deVerdad([n, ...con], [nueva, ...(con.length > 0 ? ahora.capas : [])]);
      return;
    }
    const por = new Map(en.map((n, i) => [n, sale.pasos[i]!]));
    const salen = ahora.indices.map((n, i) => (por.has(n) ? por.get(n)! : ahora.capas[i]!));
    if (igual(salen, ahora.capas)) {
      deVerdad(ahora.indices, ahora.capas);
      return;
    }
    cambiar((r) => repuestas(r, en, sale.pasos)[0], g.clave);
    setCaja((c) => (c?.capas === null ? c : null));
    if (sale.pasos.every((p) => p !== null)) {
      deVerdad(ahora.indices, salen);
      return;
    }
    const [con, quedan] = repuestas(ahora.receta, ahora.indices, salen);
    g.en = quedan;
    elegirVarias(quedan);
    deVerdad(
      quedan,
      salen.filter((p) => p !== null),
      con,
    );
  };
  /** Deja las capas como estaban al empezar un gesto, detrás de lo que ya esté haciendo el núcleo. */
  const deshacer = (g: GestoDeNudos) => {
    g.pide = undefined;
    cola.current = cola.current.then(() => {
      const { de: estaban, en, nueva } = g;
      if (!estaban || !en) return;
      if (nueva) {
        quitar(en[0]!, g.clave);
        elegirVarias(g.con ?? []);
        return;
      }
      cambiar((r) => repuestas(r, en, estaban)[0], g.clave);
      viva.current = { ...viva.current, indices: en, capas: estaban };
    });
  };
  const gesto = (que = 'nudos'): GestoDeNudos => ({ clave: `${que}${(gestos += 1)}` });
  /** Una orden suelta sobre lo elegido: un botón o una tecla. */
  const ordenar = (orden: OrdenDeNudos, clave = gesto().clave) => {
    const enteras = cuales.length === 0 && DE_LA_CURVA.has(orden.que);
    pedir({ clave, enteras }, { cuales: enteras ? todos : cuales, ...orden });
  };

  // ── Lo que hay en un punto ────────────────────────────────────────────────

  /** Lo cerca que hay que estar de algo para tocarlo, en píxeles del marco. */
  const cercaDe = (e: { pointerType?: string }): number =>
    (e.pointerType === 'touch' ? ACIERTO_DEL_DEDO : ACIERTO) / a.escala();
  /** Lo mismo que se pide, pegado a lo demás que hay en la foto. Alt no lo suelta: aquí dice otra cosa. */
  const pegado = (e: PointerEvent, p: Punto, mias: readonly number[]): Punto => {
    const sinAlt = { altKey: false, shiftKey: e.shiftKey, ctrlKey: false } as PointerEvent;
    return a.enPx(a.punto(sinAlt, a.enPartes(p), { movidas: mias }));
  };
  const imanPara = (fuera?: Punto): { iman?: ImanDeNudos } =>
    a.prefs.iman.si
      ? { iman: { ...iman, cerca: a.prefs.iman.alcance / a.escala(), ...(fuera ? { fuera } : {}) } }
      : {};

  /** Dónde cae un punto que aún no es de nadie, con los nudos y las líneas de lo demás. */
  const pegar = (e: PointerEvent, p: Punto, alSaberlo: (p: Punto) => void) => {
    const { iman: suyo } = imanPara(pegado(e, p, []));
    if (!suyo) return;
    void ordenarEnNucleo([], a.hoja, { que: 'pegar', en: p, iman: suyo }, otras([])).then(
      ({ en }) => {
        if (en) alSaberlo(en);
      },
      alFallar,
    );
  };

  // ── El gesto ──────────────────────────────────────────────────────────────

  const vivo = useRef<Arrastre | null>(null);
  /** Lo que se rodea a golpes, con Alt: cada toque es una esquina. */
  const lazo = useRef<Arrastre | null>(null);

  const mover = (d: Arrastre, e: PointerEvent) => {
    const [x, y] = a.enPx(enMarco(e));
    const va: Punto = [x - d.desde[0], y - d.desde[1]];
    if (!d.movido) {
      if (Math.hypot(...va) * a.escala() < CERCA) return;
      d.movido = true;
    }
    const { nudo, asa } = d.toque;
    const hasta: Punto = [d.estaba[0] + va[0], d.estaba[1] + va[1]];
    if (d.que === 'marco') {
      setRodeando(rectangulo(d.desde, [x, y]));
    } else if (d.que === 'lazo') {
      lazo.current!.estaba = [x, y];
      setRodeando((r) => [...(r ?? []), [x, y]]);
    } else if (d.que === 'nudo') {
      d.va = [e, va, hasta];
      d.cose = pedirMover(d);
    } else if (d.que === 'asa') {
      const donde = iman.asas ? pegado(e, hasta, indices) : undefined;
      pedir(d.g, {
        que: 'asa',
        cuales: d.cuales,
        nudo,
        asa,
        en: hasta,
        recto: e.shiftKey,
        suelto: e.altKey,
        ...imanPara(donde),
      });
    } else {
      pedir(d.g, { que: 'tirar', cuales: d.cuales, nudo, en: d.desde, va });
    }
  };

  /** Lleva el nudo a donde vaya el puntero; `true`, está encima de otro cabo y al soltarlo se cosen. */
  const pedirMover = (d: Arrastre): boolean => {
    const { nudo } = d.toque;
    const [e, va, hasta] = d.va!;
    const cerca = cercaDe(e);
    const cabo = d.cuales.length === 1 && esCabo(d.vista, nudo);
    // Quedarse un momento encima de otro nudo copia sus asas.
    const sobre = tocar(d.vista, hasta, cerca);
    const otro =
      sobre.que === 'nudo' && !d.cuales.includes(sobre.nudo) && !esCabo(d.vista, sobre.nudo)
        ? sobre.nudo
        : null;
    if (d.encima && d.encima.nudo !== otro) {
      clearTimeout(d.encima.espera);
      d.encima = undefined;
    }
    if (otro !== null && !d.encima && d.cuales.length === 1) {
      const espera = setTimeout(() => {
        d.como = otro;
        if (vivo.current === d) pedirMover(d);
      }, REPOSO);
      d.encima = { nudo: otro, espera };
    }
    const fijas = d.fijas || (d.conCtrl && (e.ctrlKey || e.metaKey)) || (e.buttons & DERECHO) !== 0;
    const fuera = pegado(e, hasta, indices);
    pedir(d.g, {
      que: 'mover',
      cuales: d.cuales,
      nudo,
      va,
      recto: e.shiftKey,
      fijas,
      ...(cabo ? { cose: cerca } : {}),
      ...(d.como === undefined ? {} : { como: d.como + 1 }),
      ...imanPara([fuera[0] - d.estaba[0], fuera[1] - d.estaba[1]]),
    });
    return (
      cabo &&
      d.vista.some((c) =>
        c.nudos.some((n, i) => {
          const suyo = c.primero + i;
          const lejos = Math.hypot(n.p[0] - hasta[0], n.p[1] - hasta[1]);
          return suyo !== nudo && esCabo(d.vista, suyo) && lejos <= cerca;
        }),
      )
    );
  };

  const soltar = (d: Arrastre) => {
    if (d.encima) clearTimeout(d.encima.espera);
    vivo.current = null;
    setGuias(SIN_GUIAS);
  };
  const rodear = (d: Arrastre, puntos: readonly Punto[]) => {
    const dentro = enElLazo(d.vista, puntos);
    elegir([...new Set([...d.base, ...dentro])].toSorted((x, y) => x - y));
  };
  const cerrarLazo = (): boolean => {
    const d = lazo.current;
    if (!d) return false;
    lazo.current = null;
    if (rodeando && rodeando.length > 2) rodear(d, rodeando);
    setRodeando(null);
    return true;
  };
  const arrastre = usePointerDrag<Arrastre>({
    botones: [0, 2],
    onMove: ({ data }, e) => {
      if (vivo.current === data) mover(data, e);
    },
    onEnd: (d, e) => {
      if (vivo.current !== d) return;
      soltar(d);
      if (d.que === 'marco') {
        if (d.movido) rodear(d, rectangulo(d.desde, a.enPx(enMarco(e))));
        else if (!d.solo) elegir(d.base);
        else elegir(NINGUNO);
        setRodeando(null);
      } else if (d.que === 'lazo') {
        // A mano se cierra al soltar; a golpes, al soltar Alt o al volver al principio.
        if (d.movido && !e.altKey) cerrarLazo();
      } else if (!d.movido) {
        if (d.que === 'nudo' && d.solo) elegir([d.toque.nudo]);
        if (d.que === 'tramo') {
          pedir(d.g, { que: 'anyadir', nudo: d.toque.nudo, en: d.desde });
        }
      } else if (d.cose) pedir({ clave: d.g.clave }, { que: 'coser', cuales: d.cuales });
    },
    onCancel: () => anular(),
  });
  /** Deja lo que hubiera antes de empezar; `false`, no se estaba haciendo nada. */
  const anular = (): boolean => {
    const d = vivo.current;
    if (lazo.current) {
      lazo.current = null;
      vivo.current = null;
      setRodeando(null);
      return true;
    }
    if (!d) return false;
    soltar(d);
    setRodeando(null);
    deshacer(d.g);
    elegir(d.antes);
    return true;
  };

  /** `deLaPluma`: se ha venido desde ella con Ctrl. */
  const pulsar = (e: PointerEvent, p: Punto, deLaPluma = false) => {
    const px = a.enPx(p);
    const mayus = e.shiftKey || varios;
    const toque = tocar(vista, px, cercaDe(e), cuales);
    const { que, nudo } = toque;
    const empieza = (como: Partial<Arrastre> & { que: Arrastre['que'] }) => {
      const d: Arrastre = {
        g: gesto(),
        desde: px,
        estaba: px,
        toque,
        cuales,
        antes: cuales,
        solo: false,
        base: mayus ? cuales : NINGUNO,
        movido: false,
        vista,
        fijas: e.button === 2,
        conCtrl: !deLaPluma,
        cose: false,
        ...como,
      };
      vivo.current = d;
      arrastre.iniciarArrastre(e, d);
      return d;
    };
    if (lazo.current) {
      const primero = rodeando?.[0];
      const cierra =
        !e.altKey ||
        (rodeando!.length > 2 && Math.hypot(px[0] - primero![0], px[1] - primero![1]) < cercaDe(e));
      if (cierra) {
        cerrarLazo();
        return;
      }
      setRodeando((r) => [...(r ?? []), px]);
      empieza({ que: 'lazo', base: lazo.current.base });
      return;
    }
    if (que === 'nudo') {
      if (e.altKey) {
        ordenar({ que: 'clase', cuales: [nudo], clase: NUDO.pico });
        return;
      }
      const ya = cuales.includes(nudo);
      const nuevos = mayus
        ? ya
          ? cuales.filter((x) => x !== nudo)
          : [...cuales, nudo].toSorted((x, y) => x - y)
        : ya
          ? cuales
          : [nudo];
      if (nuevos !== cuales) elegir(nuevos);
      if (!nuevos.includes(nudo)) return;
      empieza({ que: 'nudo', cuales: nuevos, solo: !mayus, estaba: nudoDe(vista, nudo)!.p });
    } else if (que === 'asa') {
      const { antes, despues } = nudoDe(vista, nudo)!;
      empieza({ que: 'asa', estaba: toque.asa ? despues : antes });
    } else if (que === 'tramo') {
      if (e.altKey) ordenar({ que: e.shiftKey ? 'soltar' : 'recta', nudo });
      else if (mayus) {
        const [c, i] = curvaDe(vista, nudo)!;
        const otro = c.primero + ((i + 1) % c.nudos.length);
        elegir([...new Set([...cuales, nudo, otro])].toSorted((x, y) => x - y));
      } else empieza({ que: 'tramo' });
    } else if (e.altKey) {
      lazo.current = empieza({ que: 'lazo' });
      setRodeando([px]);
    } else empieza({ que: 'marco', solo: !mayus });
  };

  const sobrevolar = (e: PointerEvent) => {
    if (vivo.current || e.pointerType === 'touch') return;
    const suyo = cuantos === 0 ? null : tocar(vista, a.enPx(enMarco(e)), cercaDe(e), cuales);
    const nuevo = suyo?.que ? suyo : null;
    setSobre((x) =>
      x?.que === nuevo?.que && x?.nudo === nuevo?.nudo && x?.asa === nuevo?.asa ? x : nuevo,
    );
  };

  // Rodeando a golpes, soltar Alt lo cierra.
  const alSoltarAlt = useRef(cerrarLazo);
  alSoltarAlt.current = cerrarLazo;
  const conLazo = rodeando !== null;
  useEffect(() => {
    if (!conLazo) return;
    const suelta = (e: KeyboardEvent) => {
      if (e.key === 'Alt' && vivo.current === null) alSoltarAlt.current();
    };
    window.addEventListener('keyup', suelta, true);
    return () => window.removeEventListener('keyup', suelta, true);
  }, [conLazo]);

  // ── La caja de los elegidos ───────────────────────────────────────────────

  const suCaja = enCaja
    ? caja && (caja.capas === null || caja.capas === capas)
      ? caja.q
      : cajaDeNudos(vista, cuales, [w, h], deCurvas)
    : null;
  const conCaja = useRef<{ g: GestoDeNudos; de: Params; a: Params } | null>(null);
  const llevar = (como: (q: Params) => Params | null) => {
    if (!suCaja) return;
    conCaja.current ??= { g: gesto('caja'), de: suCaja, a: suCaja };
    const c = conCaja.current;
    const nueva = como(c.a);
    if (!nueva) {
      conCaja.current = null;
      ordenar({ que: 'quitar' });
      return;
    }
    c.a = nueva;
    setCaja({ q: nueva, capas: null });
    pedir(c.g, { que: 'llevar', cuales, de: c.de, a: nueva });
  };
  /** Se ha soltado: lo siguiente sale de cómo queda. */
  const soltarCaja = () => {
    const c = conCaja.current;
    conCaja.current = null;
    if (!c) return;
    // Detrás de lo que quede por hacer.
    cola.current = cola.current.then(() => {
      setCaja((x) => (x?.capas === null ? { q: x.q, capas: viva.current.capas } : x));
    });
  };

  /** De uno en uno, hacia delante o hacia atrás. */
  const alDeAlLado = (hacia: 1 | -1) => {
    if (cuantos === 0) return;
    const desde = hacia === 1 ? (cuales.at(-1) ?? -1) : (cuales[0] ?? cuantos);
    elegir([(desde + hacia + cuantos) % cuantos]);
  };
  const empujado = useRef(0);
  const FLECHAS: Partial<Record<string, Punto>> = {
    arrowleft: [-1, 0],
    arrowright: [1, 0],
    arrowup: [0, -1],
    arrowdown: [0, 1],
  };
  /** Las teclas de la herramienta; `false`, no es suya. */
  const tecla = (e: KeyboardEvent): boolean => {
    const cual = e.key.toLowerCase();
    const flecha = FLECHAS[cual];
    if (flecha) {
      if (cuales.length === 0) return false;
      const k = e.shiftKey ? 10 : 1;
      // Seguidas son un solo cambio.
      if (performance.now() - empujado.current > 1000) gestos += 1;
      empujado.current = performance.now();
      ordenar({ que: 'mover', va: [flecha[0] * k, flecha[1] * k] }, `empuja${gestos}`);
      return true;
    }
    if (cual === 'delete' || cual === 'backspace') {
      if (cuales.length === 0) return false;
      ordenar({ que: 'quitar', ajusta: e.shiftKey });
      return true;
    }
    if (cual === 'pageup' || cual === 'pagedown') {
      alDeAlLado(cual === 'pageup' ? -1 : 1);
      return true;
    }
    if (cual === 'enter') return cerrarLazo();
    return false;
  };

  return {
    /** Las curvas a las que se les tocan los nudos, y dónde está cada uno. */
    indices,
    capas,
    vista,
    cuantos,
    cuales,
    elegir,
    todos: () => elegir(todos),
    alDeAlLado,
    guias,
    rodeando,
    sobre,
    sobrevolar,
    iman,
    conIman: (mas: Partial<ImanDeCurvas>) => setIman((x) => ({ ...x, ...mas })),
    sentido,
    setSentido,
    varios,
    setVarios,
    aLaFoto,
    setALaFoto,
    enCaja,
    setEnCaja: (si: boolean) => {
      setEnCaja(si);
      setCaja(null);
    },
    deCurvas,
    setDeCurvas: (si: boolean) => {
      setDeCurvas(si);
      setCaja(null);
    },
    caja: suCaja,
    llevar,
    soltarCaja,
    gesto,
    pedir,
    deshacer,
    ordenar,
    cercaDe,
    pegado,
    imanPara,
    pegar,
    pulsar,
    tecla,
    anular,
    /** Escape: primero lo que se rodea, luego lo elegido. */
    soltar: (): boolean => {
      if (anular()) return true;
      if (cuales.length === 0) return false;
      elegir(NINGUNO);
      return true;
    },
    gestos: arrastre,
  };
}
export type NudosVivos = ReturnType<typeof useNudos>;

const rectangulo = ([x0, y0]: Punto, [x1, y1]: Punto): Punto[] => [
  [x0, y0],
  [x1, y0],
  [x1, y1],
  [x0, y1],
];

/** Las que se ven, en su puesto; las que no, `null`. Lo que hay en un grupo oculto tampoco se ve. */
function sueltasVisibles(sueltas: readonly Suelta[]): (Suelta | null)[] {
  const ocultas = sueltas.filter((s) => s.paso.oculto);
  return sueltas.map((s) =>
    ocultas.some((o) => o.ruta.every((x, i) => s.ruta[i] === x)) ? null : s,
  );
}
