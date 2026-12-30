/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dibujar curvas nudo a nudo. El primero solo está aquí: con el segundo ya hay curva, y desde ahí cada nudo es
 * un cambio más de su capa, que se deshace de uno en uno. Lo que no es dibujar —tocar un nudo, un asa o un
 * tramo de lo que ya hay— se lo deja a `useNudos`.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { usePointerDrag } from '@sytue/ui';
import { recta } from '../editor/medir.js';
import type { ModoDePluma } from '../editor/catalogo-nudos.js';
import { curvaDe, esCabo, NUDO, nudoDe, tocar, type Vista } from '../editor/nudos.js';
import type { OrdenDeNudos } from '../editor/nucleo.js';
import type { Punto } from '../editor/pincelada.js';
import type { Paso } from '../editor/receta.js';
import type { AyudasVivas } from './useAyudas.js';
import { CERCA, type GestoDeNudos, type NudosVivos } from './useNudos.js';

const EN_OCTAVOS = [0, 45, 90, 135];

/** Uno que se está poniendo, en píxeles del marco. */
export interface NudoNuevo {
  p: Punto;
  /** Por dónde sale su asa, desde él. */
  sale: Punto;
  clase: number;
}
/** La curva que se está dibujando: su primer nudo o, cuando ya la hay, cuál es y por qué cabo sigue. */
interface Dibujo {
  primero: NudoNuevo | null;
  curva: number;
  alPrincipio: boolean;
  /** La capa en la que está y cuántas hay: si dejan de ser esas, ya no se está dibujando. */
  capa: number;
  capas: number;
}

export interface Arrastre {
  g: GestoDeNudos | null;
  desde: Punto;
  puntero: Punto;
  nudo: NudoNuevo;
  /** Con Alt el asa de llegada se queda como estaba. */
  llega: Punto | null;
  movido: boolean;
  /** Lo que se le pide al núcleo con el nudo como va; `null`, todavía nada. */
  pide: ((v: Vista, d: Arrastre, e: PointerEvent) => OrdenDeNudos | null) | null;
  antes: Dibujo | null;
  /** Al soltar se acaba la curva. */
  acaba: boolean;
  /** Al soltar se cose a la otra a la que ha llegado. */
  cose: ((v: Vista) => OrdenDeNudos | null) | null;
  /** Es el asa del último nudo la que se lleva, y no uno nuevo. */
  suAsa: boolean;
}

export function usePluma({
  a,
  nudos,
  sueltas,
  patron,
  recordar,
  enMarco,
  elegir,
}: {
  a: AyudasVivas;
  nudos: NudosVivos;
  /** Cuántas capas hay. */
  sueltas: number;
  /** Con qué empieza una nueva, con una curva de muestra. */
  patron: (relleno: boolean, conLinea: boolean) => Paso;
  /** Lo que se le cambia a la muestra vale para las que vengan. */
  recordar: (p: Paso) => void;
  enMarco: (e: PointerEvent) => Punto;
  elegir: (n: number | null) => void;
}) {
  const [modo, setModo] = useState<ModoDePluma>('pluma');
  /** La siguiente curva va en la capa elegida. */
  const [aLaElegida, setALaElegida] = useState(false);
  /** Las que ya se han dibujado siguen elegidas: sus nudos se ven, y se siguen pudiendo tocar. */
  const [conservar, setConservar] = useState(false);
  /** Se ve por dónde iría el tramo siguiente. */
  const [goma, setGoma] = useState(true);
  /** Con qué se pinta: al menos con una de las dos. */
  const [tintas, setTintas] = useState({ relleno: false, linea: true });
  const [dibujo, setDibujo] = useState<Dibujo | null>(null);
  /** El de ahora mismo: los toques llegan más deprisa de lo que se vuelve a pintar. */
  const ahora = useRef<Dibujo | null>(null);
  const dibujar = (d: Dibujo | null) => {
    ahora.current = d;
    setDibujo(d);
  };
  /** Lo que se está haciendo aún no ha llegado a la receta. */
  const porSalir = useRef(0);
  const vivo = useRef<Arrastre | null>(null);
  const mueve = useRef(false);
  const trazoDeGoma = useRef<SVGPathElement>(null);

  /** El cabo por el que sigue lo que se dibuja. */
  const caboDe = (v: Vista, d: Dibujo | null): number | null => {
    const c = d && !d.primero ? v[d.curva] : undefined;
    if (!c || c.capa !== 0 || c.cerrada) return null;
    return d!.alPrincipio ? c.primero : c.primero + c.nudos.length - 1;
  };
  // Deshacer se la puede llevar, y elegir otra capa la deja.
  const perdida =
    dibujo !== null &&
    !dibujo.primero &&
    porSalir.current === 0 &&
    (dibujo.capa !== nudos.indices[0] ||
      dibujo.capas !== sueltas ||
      caboDe(nudos.vista, dibujo) === null);
  const cabo = perdida ? null : caboDe(nudos.vista, dibujo);
  const enMarcha = dibujo !== null && (dibujo.primero !== null || cabo !== null);

  const terminar = (): boolean => {
    if (!ahora.current) return false;
    const seguia = enMarcha;
    dibujar(null);
    trazoDeGoma.current?.removeAttribute('d');
    return seguia;
  };

  const claseNueva = modo === 'listo' ? NUDO.listo : NUDO.pico;
  /** Con su asa, que solo la pluma saca arrastrando. */
  const imanDeUno = (e: PointerEvent, p: Punto) =>
    nudos.imanPara(nudos.pegado(e, p, nudos.indices));

  // ── El gesto ──────────────────────────────────────────────────────────────

  const [arrastrando, setArrastrando] = useState(false);
  useEffect(() => {
    if (!arrastrando) return;
    const suelta = (e: KeyboardEvent) => {
      if (e.code === 'Space') mueve.current = false;
    };
    window.addEventListener('keyup', suelta, true);
    return () => {
      mueve.current = false;
      window.removeEventListener('keyup', suelta, true);
    };
  }, [arrastrando]);

  const pedir = (d: Arrastre, e: PointerEvent) => {
    const { g, pide } = d;
    if (!g || !pide) return;
    // Lo que se sabe del ratón es de ahora; lo de la curva, de cuando le toque.
    const como = { ...d, nudo: { ...d.nudo } };
    const { shiftKey, altKey, pointerType } = e;
    const tal = { shiftKey, altKey, pointerType } as PointerEvent;
    nudos.pedir(g, (v) => pide(v, como, tal));
  };

  const mover = (d: Arrastre, e: PointerEvent) => {
    const p = a.enPx(enMarco(e));
    const va: Punto = [p[0] - d.puntero[0], p[1] - d.puntero[1]];
    if (!d.movido) {
      if (Math.hypot(p[0] - d.desde[0], p[1] - d.desde[1]) * a.escala() < CERCA) return;
      d.movido = true;
      if (!d.suAsa) alEmpezarAArrastrar(d);
    }
    d.puntero = p;
    const { nudo } = d;
    if (mueve.current) nudo.p = [nudo.p[0] + va[0], nudo.p[1] + va[1]];
    else if (modo === 'pluma' || d.suAsa) {
      const hasta = e.shiftKey ? recta(nudo.p, p, EN_OCTAVOS) : p;
      if (e.altKey) d.llega ??= [-nudo.sale[0], -nudo.sale[1]];
      else d.llega = null;
      nudo.sale = [hasta[0] - nudo.p[0], hasta[1] - nudo.p[1]];
      nudo.clase = e.altKey ? NUDO.pico : NUDO.suave;
    } else nudo.p = d.g ? p : nudos.pegado(e, p, []);
    if (d.g) pedir(d, e);
    else dibujar({ ...ahora.current!, primero: { ...nudo } });
  };

  /** Una línea se puede hacer de un tirón: el segundo nudo sale de donde se pulsó. */
  const alEmpezarAArrastrar = (d: Arrastre) => {
    if (modo !== 'linea' || d.g) return;
    const { primero } = ahora.current!;
    d.nudo = { ...d.nudo, p: d.puntero };
    empezarCurva(d, primero!);
  };

  /** Lo que se pide de un gesto que hace una curva desde ese primer nudo. */
  const empezarCurva = (d: Arrastre, primero: NudoNuevo) => {
    const enEsa = aLaElegida && nudos.indices.length > 0;
    const suyas = enEsa ? nudos.vista.filter((c) => c.capa === 0).length : 0;
    d.g = {
      ...nudos.gesto('pluma'),
      ...(enEsa
        ? { de: [nudos.capas[0]!], en: [nudos.indices[0]!] }
        : {
            de: [patron(tintas.relleno, tintas.linea)],
            en: null,
            con: conservar ? nudos.indices : [],
          }),
    };
    d.acaba = modo === 'linea';
    d.pide = (_, { nudo, llega }, e) => {
      const asa = llega ?? [-nudo.sale[0], -nudo.sale[1]];
      return {
        que: 'otra',
        sola: !enEsa,
        recto: e.shiftKey && modo !== 'pluma',
        ...imanDeUno(e, nudo.p),
        curva: {
          nudos: [
            primero.clase,
            ...primero.p,
            -primero.sale[0],
            -primero.sale[1],
            ...primero.sale,
            nudo.clase,
            ...nudo.p,
            ...asa,
            ...nudo.sale,
          ],
        },
      };
    };
    const g = d.g;
    porSalir.current += 1;
    dibujar({ primero: null, curva: suyas, alPrincipio: false, capa: -1, capas: -1 });
    g.alSalir = (bien) => {
      g.alSalir = undefined;
      porSalir.current -= 1;
      if (!bien || !ahora.current) dibujar(null);
      else dibujar({ ...ahora.current, capa: g.en![0]!, capas: sueltas + (enEsa ? 0 : 1) });
    };
  };

  const arrastre = usePointerDrag<Arrastre>({
    onMove: ({ data }, e) => {
      if (vivo.current === data) mover(data, e);
    },
    onEnd: (d) => {
      if (vivo.current !== d) return;
      vivo.current = null;
      setArrastrando(false);
      if (d.cose) nudos.pedir({ clave: d.g!.clave }, d.cose);
      if (d.acaba) dibujar(null);
    },
    onCancel: () => anular(),
  });
  /** Deja lo que hubiera antes de poner el nudo; `false`, no se estaba poniendo ninguno. */
  const anular = (): boolean => {
    const d = vivo.current;
    if (!d) return false;
    vivo.current = null;
    setArrastrando(false);
    if (d.g) nudos.deshacer(d.g);
    dibujar(d.antes);
    return true;
  };

  const pulsar = (e: PointerEvent, p: Punto) => {
    if (e.ctrlKey || e.metaKey) {
      nudos.pulsar(e, p, true);
      return;
    }
    const px = a.enPx(p);
    const cerca = nudos.cercaDe(e);
    const d: Arrastre = {
      g: null,
      desde: px,
      puntero: px,
      nudo: { p: px, sale: [0, 0], clase: claseNueva },
      llega: null,
      movido: false,
      pide: null,
      antes: enMarcha ? ahora.current : null,
      acaba: false,
      cose: null,
      suAsa: false,
    };
    const empieza = () => {
      vivo.current = d;
      setArrastrando(true);
      arrastre.iniciarArrastre(e, d);
      pedir(d, e);
    };
    const sigue = ahora.current;
    const vaPorDelante = porSalir.current > 0;
    if (sigue && !sigue.primero && (enMarcha || vaPorDelante)) {
      const toque = vaPorDelante ? null : tocar(nudos.vista, px, cerca);
      const otro = toque?.que === 'nudo' ? toque.nudo : null;
      const suyo = otro !== null && cabo !== null && otro === cabo;
      const [suCurva] = cabo === null ? [] : curvaDe(nudos.vista, cabo)!;
      const punta =
        otro !== null && !suyo && esCabo(nudos.vista, otro) ? nudoDe(nudos.vista, otro)! : null;
      const cierra =
        !!punta && suCurva!.nudos.length > 2 && curvaDe(nudos.vista, otro!)![0] === suCurva;
      d.g = nudos.gesto('pluma');
      if (suyo) {
        // En el último: se queda sin el asa por la que salía o, arrastrando, con otra.
        d.suAsa = true;
        d.nudo = { ...d.nudo, p: nudoDe(nudos.vista, cabo)!.p };
        d.pide = (v, { nudo }) => {
          const n = caboDe(v, sigue);
          if (n === null) return null;
          const en: Punto = [nudo.p[0] + nudo.sale[0], nudo.p[1] + nudo.sale[1]];
          return {
            que: 'asa',
            cuales: [n],
            nudo: n,
            asa: sigue.alPrincipio ? 0 : 1,
            en,
            suelto: true,
          };
        };
      } else {
        if (punta) d.nudo.p = punta.p;
        d.acaba = punta !== null;
        d.pide = (v, { nudo, llega }, suceso) => {
          const n = caboDe(v, sigue);
          if (n === null) return null;
          return {
            que: 'seguir',
            nudo: n,
            en: nudo.p,
            va: nudo.sale,
            clase: nudo.clase,
            recto: suceso.shiftKey && modo !== 'pluma',
            ...(llega ? { llega } : {}),
            ...(cierra ? { cose: cerca } : {}),
            ...(punta ? {} : imanDeUno(suceso, nudo.p)),
          };
        };
        // Si llega al cabo de otra, son una sola.
        if (punta && !cierra) {
          d.cose = (v) => {
            const n = caboDe(v, sigue);
            return n === null ? null : { que: 'coser', cuales: [n] };
          };
        }
      }
      empieza();
      return;
    }
    if (sigue?.primero) {
      empezarCurva(d, sigue.primero);
      empieza();
      return;
    }
    const toque = tocar(nudos.vista, px, cerca, nudos.cuales);
    if (toque.que === 'nudo' && esCabo(nudos.vista, toque.nudo) && !e.altKey) {
      const [c, i] = curvaDe(nudos.vista, toque.nudo)!;
      if (c.capa === 0) {
        nudos.elegir([toque.nudo]);
        dibujar({
          primero: null,
          curva: nudos.vista.indexOf(c),
          alPrincipio: i === 0,
          capa: nudos.indices[0]!,
          capas: sueltas,
        });
        return;
      }
    }
    if (toque.que) {
      nudos.pulsar(e, p);
      return;
    }
    if (!aLaElegida && !conservar) elegir(null);
    const solo = { curva: 0, alPrincipio: false, capa: -1, capas: -1 };
    const primero = { ...d.nudo, p: nudos.pegado(e, px, []) };
    dibujar({ primero, ...solo });
    d.nudo = { ...primero };
    empieza();
    // Y a los nudos de lo demás, que eso lo sabe el núcleo.
    nudos.pegar(e, px, (p) => {
      if (ahora.current?.primero !== primero) return;
      d.nudo.p = p;
      dibujar({ primero: { ...primero, p }, ...solo });
    });
  };

  /** Por dónde iría el tramo siguiente si se pulsara ahí. */
  const sobrevolar = (e: PointerEvent) => {
    const camino = trazoDeGoma.current;
    if (!camino) return;
    const ultimo = dibujo?.primero ?? (cabo === null ? null : nudoDe(nudos.vista, cabo));
    if (!ultimo || vivo.current) {
      camino.removeAttribute('d');
      return;
    }
    const sale: Punto =
      'sale' in ultimo
        ? [ultimo.p[0] + ultimo.sale[0], ultimo.p[1] + ultimo.sale[1]]
        : dibujo!.alPrincipio
          ? ultimo.antes
          : ultimo.despues;
    const px = a.enPx(enMarco(e));
    const p = e.shiftKey && modo !== 'pluma' ? recta(ultimo.p, px, EN_OCTAVOS) : px;
    camino.setAttribute('d', `M${ultimo.p.join(' ')}C${[...sale, ...p, ...p].join(' ')}`);
  };

  return {
    modo,
    setModo: (x: ModoDePluma) => {
      setModo(x);
      terminar();
    },
    aLaElegida,
    setALaElegida,
    conservar,
    setConservar,
    ...tintas,
    setRelleno: (relleno: boolean) =>
      setTintas((x) => ({ relleno, linea: relleno ? x.linea : true })),
    setLinea: (linea: boolean) => setTintas((x) => ({ linea, relleno: linea ? x.relleno : true })),
    /** Cómo será la siguiente, con una curva de muestra. */
    patron: () => patron(tintas.relleno, tintas.linea),
    conPatron: (como: (p: Paso) => Paso) => {
      const nuevo = como(patron(tintas.relleno, tintas.linea));
      const { tinta = 0, lineatinta = 0 } = nuevo.params ?? {};
      recordar(nuevo);
      setTintas({ relleno: tinta > 0, linea: lineatinta > 0 || tinta === 0 });
    },
    goma,
    setGoma,
    /** El primer nudo, mientras no hay más. */
    primero: dibujo?.primero ?? null,
    /** Se está a mitad de una curva. */
    enMarcha,
    trazoDeGoma,
    pulsar,
    sobrevolar,
    terminar,
    anular,
    /** Mientras se pone un nudo, Espacio lo lleva a otro sitio: `true`, es suya y de nadie más. */
    espacio: (e: KeyboardEvent): boolean => {
      if (!vivo.current || e.code !== 'Space') return false;
      mueve.current = true;
      e.preventDefault();
      e.stopPropagation();
      return true;
    },
    /** Una tecla mientras se dibuja; `false`, no es suya. */
    tecla: (e: KeyboardEvent): boolean => {
      if (!enMarcha) return false;
      const cual = e.key.toLowerCase();
      if (cual === 'enter') return terminar();
      if (cual !== 'backspace' && cual !== 'delete') return false;
      const c = cabo === null ? null : curvaDe(nudos.vista, cabo)![0];
      if (!c) {
        dibujar(null);
        return true;
      }
      if (c.nudos.length > 2) nudos.ordenar({ que: 'quitar', cuales: [cabo!] });
      else {
        // De dos queda uno, que no es una curva: se vuelve a empezar por él.
        const { p, antes, despues, clase } = c.nudos[dibujo.alPrincipio ? 1 : 0]!;
        const asa = dibujo.alPrincipio ? antes : despues;
        nudos.ordenar({ que: 'quitar', cuales: [cabo!] });
        const primero = { p, sale: [asa[0] - p[0], asa[1] - p[1]] as Punto, clase };
        dibujar({ primero, curva: 0, alPrincipio: false, capa: -1, capas: -1 });
      }
      return true;
    },
    gestos: arrastre,
  };
}
export type PlumaViva = ReturnType<typeof usePluma>;
