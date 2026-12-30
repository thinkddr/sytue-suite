/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dibujar formas y ponerles un degradado arrastrando. Las cuentas son de `editor/trazando.ts`; aquí está el
 * gesto, y con qué se empieza la siguiente: con las tintas y la línea de la última que se ha tocado.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { usePointerDrag } from '@sytue/ui';
import { ESTILO_DE_FORMA, LINEAL, type Forma } from '../editor/catalogo-formas.js';
import { rumbosDe } from '../editor/cuadriculas.js';
import { recta } from '../editor/medir.js';
import { preciso, type Punto } from '../editor/pincelada.js';
import type { Paso } from '../editor/receta.js';
import { conParams } from '../editor/sueltas.js';
import { esRecta, limiteDeTrazado } from '../editor/trazado.js';
import {
  arrastrada,
  cajaDeForma,
  conAsaDeTinta,
  conLoSuyo,
  cualEs,
  enLaFigura,
  estiloDe,
  formaNueva,
  giroDe,
  haciaDe,
  suyosDe,
  tendida,
  type Estilo,
} from '../editor/trazando.js';
import type { AyudasVivas } from './useAyudas.js';

type Params = Record<string, number>;
export type Dibujan = 'forma' | 'degradado';

/** Por menos que esto, en píxeles de la pantalla, no se ha arrastrado: es un toque. */
const CERCA = 4;
/** El botón derecho del ratón, de los que van pulsados. */
const DERECHO = 2;
const LISA = 1;

export interface GestoDeFigura {
  que: Dibujan;
  clave: string;
  /** Dónde empieza y dónde va el puntero, en píxeles del marco. */
  desde: Punto;
  puntero: Punto;
  /** De la esquina fija a la otra, en los ejes de la forma, que puede estar girada. */
  va: Punto;
  grados: number;
  igual: boolean;
  /** La capa que se dibuja, cuando ya la hay. */
  n: number | null;
  /** Lo que había, para volver. */
  antes: { n: number | null; paso: Paso | null };
}

let gestos = 0;

export function useFiguras({
  a,
  n,
  capa,
  enMarco,
  anyadir,
  cambiar,
  quitar,
  recortado,
  elegir,
}: {
  a: AyudasVivas;
  n: number | null;
  capa: Paso | null;
  enMarco: (e: PointerEvent) => Punto;
  /** Pone una capa nueva, la deja elegida y dice cuál es. */
  anyadir: (p: Paso, clave?: string) => number;
  cambiar: (n: number, como: (p: Paso) => Paso, clave?: string) => void;
  /** Deja de estar la que se estaba dibujando. */
  quitar: (n: number, clave: string) => void;
  /** Solo donde esté seleccionado. */
  recortado: (p: Paso) => Paso;
  elegir: (n: number | null) => void;
}) {
  const [forma, setForma] = useState<Forma>('rectangulo');
  /** Al soltar, la recién dibujada se queda elegida. */
  const [conservar, setConservar] = useState(true);
  /** El degradado es del relleno o de la línea. */
  const [linea, setLinea] = useState<'' | 'l'>('');
  /** Se está escribiendo lo que mide: la elegida, o una nueva con esos parámetros. */
  const [midiendo, setMidiendo] = useState<{
    params: Params;
    n: number | null;
    cuadrada: boolean;
    sinAlto: boolean;
  } | null>(null);
  const [, setVuelta] = useState(0);
  const [dibujando, setDibujando] = useState(false);
  const recuerdo = useRef<{ estilo: Estilo; suyos: Partial<Record<Forma, Params>>; de?: Paso }>({
    estilo: { params: ESTILO_DE_FORMA },
    suyos: {},
  });
  const recordar = (p: Paso, cual = cualEs(p)) => {
    const { suyos } = recuerdo.current;
    recuerdo.current = {
      estilo: estiloDe(p),
      suyos: cual ? { ...suyos, [cual]: suyosDe(p) } : suyos,
      de: p,
    };
  };
  if (capa?.tipo === 'trazado' && capa !== recuerdo.current.de) recordar(capa);
  const suya = capa?.tipo === 'trazado' && !capa.bloqueo ? capa : null;
  /** De una línea no hay más que su línea. */
  const enLinea = suya && esRecta(suya) ? 'l' : linea;

  /** La de una curva: con su línea, con relleno o con los dos. */
  const curvaNueva = (relleno: boolean, conLinea: boolean): Paso => {
    const p = formaNueva('linea', recuerdo.current.estilo);
    const { tinta = 0, lineatinta = 0 } = p.params;
    return conLoSuyo(p, {
      // El núcleo no toma una capa sin sitio, aunque luego ponga el suyo.
      x: 0.5,
      y: 0.5,
      ancho: 0.4,
      tinta: relleno ? tinta || LISA : 0,
      lineatinta: conLinea ? lineatinta : 0,
    });
  };
  /** La que se va a dibujar, todavía sin sitio. */
  const patron = () => formaNueva(forma, recuerdo.current.estilo, recuerdo.current.suyos[forma]);

  // ── El gesto ──────────────────────────────────────────────────────────────

  const vivo = useRef<GestoDeFigura | null>(null);
  /** Las teclas que se mantienen mientras se arrastra: Espacio la mueve, y R la gira. */
  const teclas = useRef({ mueve: false, gira: false });
  useEffect(() => {
    if (!dibujando) return;
    const suelta = (e: KeyboardEvent) => {
      if (e.code === 'Space') teclas.current.mueve = false;
      if (e.code === 'KeyR') teclas.current.gira = false;
    };
    // El botón derecho gira: que no abra el menú del navegador encima.
    const sinMenu = (e: Event) => e.preventDefault();
    window.addEventListener('keyup', suelta, true);
    window.addEventListener('contextmenu', sinMenu, true);
    return () => {
      teclas.current = { mueve: false, gira: false };
      window.removeEventListener('keyup', suelta, true);
      // El de soltar el botón llega después.
      setTimeout(() => window.removeEventListener('contextmenu', sinMenu, true));
    };
  }, [dibujando]);

  /** Dónde cae el puntero, en píxeles, con lo que lo atraiga. */
  const pegado = (e: PointerEvent, g: GestoDeFigura, tallas: boolean): Punto => {
    const fijo = a.enPartes(g.desde);
    const [x, y] = enMarco(e);
    return a.enPx(
      a.punto(e, [x, y], {
        movidas: g.n === null ? [] : [g.n],
        ...(tallas
          ? { tallas: { fijo, hacia: [Math.sign(x - fijo[0]), Math.sign(y - fijo[1])] } }
          : {}),
      }),
    );
  };

  const dibujar = (g: GestoDeFigura, e: PointerEvent) => {
    const p = a.enPx(enMarco(e));
    const lineal = forma === 'linea';
    if (teclas.current.mueve) {
      g.desde = [g.desde[0] + p[0] - g.puntero[0], g.desde[1] + p[1] - g.puntero[1]];
    } else if (!lineal && g.n !== null && (teclas.current.gira || e.buttons & DERECHO)) {
      g.grados = giroDe(g.desde, p, g.va, e.shiftKey);
    } else {
      g.va = haciaDe(g.desde, pegado(e, g, !lineal && g.grados === 0), g.grados);
      g.igual = e.shiftKey || forma === 'qr';
    }
    g.puntero = p;
    if (g.n === null && Math.hypot(...g.va) * a.escala() < CERCA) return;
    const como = { igual: g.igual, centro: e.ctrlKey || e.metaKey };
    const params = lineal
      ? tendida(a.hoja, g.desde, [g.desde[0] + g.va[0], g.desde[1] + g.va[1]], como)
      : arrastrada(a.hoja, g.desde, g.va, g.grados, como);
    if (g.n === null) g.n = anyadir(conParams(patron(), params), g.clave);
    else cambiar(g.n, (x) => conParams(x, params), g.clave);
  };

  /** Todo el marco, para un degradado que no es de ninguna forma. */
  const fondo = (): Paso => {
    const [w, h] = a.hoja;
    const largo = Math.max(w, h);
    const { lineatinta: _, ...estilo } = recuerdo.current.estilo.params ?? {};
    return conParams(formaNueva('rectangulo', { ...recuerdo.current.estilo, params: estilo }), {
      x: 0.5,
      y: 0.5,
      ancho: w / largo,
      estirar: h / w,
    });
  };
  /** El degradado de un punto a otro del marco. */
  const conDegradado = (p: Paso, desde: Punto, hasta: Punto, l: '' | 'l'): Paso => {
    const tinta = `${l && 'linea'}tinta`;
    const ya = (p.params?.[tinta] ?? 0) >= LINEAL;
    const con = ya ? p : conLoSuyo(p, { [tinta]: LINEAL });
    const c = cajaDeForma(con.params!, a.hoja);
    const params = [desde, hasta].reduce<Params>(
      (q, en, i) => conAsaDeTinta(q, l, [c.w, c.h], i, enLaFigura(c, q, en)),
      con.params!,
    );
    return { ...con, params };
  };
  const tenyir = (g: GestoDeFigura, e: PointerEvent) => {
    const p = a.enPx(enMarco(e));
    const hasta = e.shiftKey ? recta(g.desde, p, rumbosDe(a.q, a.hoja)) : pegado(e, g, false);
    if (!g.igual && Math.hypot(p[0] - g.desde[0], p[1] - g.desde[1]) * a.escala() < CERCA) return;
    g.igual = true; // ya se ha arrastrado
    const { paso } = g.antes;
    if (g.n === null) {
      g.n = anyadir(recortado(conDegradado(fondo(), g.desde, hasta, '')), g.clave);
    } else if (paso) cambiar(g.n, () => conDegradado(paso, g.desde, hasta, enLinea), g.clave);
    else cambiar(g.n, (x) => conDegradado(x, g.desde, hasta, ''), g.clave);
  };

  const terminar = () => {
    vivo.current = null;
    setDibujando(false);
  };
  const arrastre = usePointerDrag<GestoDeFigura>({
    onMove: ({ data: g }, e) => {
      if (vivo.current === g) (g.que === 'forma' ? dibujar : tenyir)(g, e);
    },
    onEnd: (g, e) => {
      if (vivo.current !== g) return;
      terminar();
      if (g.que !== 'forma') return;
      if (g.n !== null) {
        if (!conservar) elegir(null);
      } else if (e.ctrlKey || e.metaKey) medir(null, g.desde);
      // Un toque suelta la que hubiera: los mandos vuelven a ser los de la siguiente.
      else elegir(null);
    },
    onCancel: () => anular(),
  });
  /** Deja lo que hubiera antes de empezar; `false`, no se estaba dibujando. */
  const anular = (): boolean => {
    const g = vivo.current;
    if (!g) return false;
    terminar();
    const { n: antes, paso } = g.antes;
    if (g.n !== null && paso) cambiar(g.n, () => paso, g.clave);
    else if (g.n !== null) quitar(g.n, g.clave);
    elegir(antes);
    return true;
  };

  /** Abre lo que mide la elegida, o el de una nueva: en ese punto o, sin decirlo, en medio. */
  const medir = (cual: Paso | null, en?: Punto) => {
    const [w, h] = a.hoja;
    const lado = Math.min(w, h) / (en ? 4 : 8);
    const { estirar = 1 } = patron().params;
    const nueva = arrastrada(a.hoja, en ?? [w / 2, h / 2], [lado, lado * estirar], 0, {
      centro: !en,
    });
    const de = cual ?? patron();
    setMidiendo({
      params: cual ? cual.params! : nueva,
      n: cual && n,
      cuadrada: de.figura === 'qr',
      sinAlto: esRecta(de),
    });
  };

  return {
    forma,
    setForma: (f: Forma) => {
      setForma(f);
      // Los mandos son ahora los de la que se va a dibujar.
      elegir(null);
    },
    conservar,
    setConservar,
    linea: enLinea,
    setLinea,
    /** ¿Se puede elegir entre su relleno y su línea? */
    conRelleno: suya !== null && !esRecta(suya),
    /** La forma elegida, si se puede tocar. */
    suya,
    patron,
    curvaNueva,
    /** La siguiente empieza con las tintas y la línea de esa. */
    recordar: (p: Paso) => {
      recordar(p, null);
      setVuelta((v) => v + 1);
    },
    /** La línea, más gorda o más fina: la de la elegida o la de la siguiente. */
    engordar: (k: number) => {
      const como = (p: Paso): Paso => {
        const { grosor = 0 } = p.params ?? {};
        const [min, max] = limiteDeTrazado(p.figura, 'grosor');
        const nuevo = Math.min(max, Math.max(min, preciso((grosor || 0.002) * k)));
        return conParams(p, { grosor: nuevo });
      };
      if (n !== null && suya) cambiar(n, como, `grosor${n}`);
      else if (capa === null) {
        recordar(como({ tipo: 'trazado', ...recuerdo.current.estilo }), null);
        setVuelta((v) => v + 1);
      }
    },
    conPatron: (como: (p: Paso) => Paso) => {
      const nuevo = como(patron());
      const cual = nuevo.figura === patron().figura ? forma : (cualEs(nuevo) ?? forma);
      recordar(nuevo, cual);
      setForma(cual);
      setVuelta((v) => v + 1);
    },
    dibujando,
    midiendo,
    medir,
    dejarDeMedir: () => setMidiendo(null),
    /** Con las medidas escritas: la elegida cambia, y si no había, hay una. */
    medida: (params: Params) => {
      if (midiendo?.n != null) cambiar(midiendo.n, (p) => ({ ...p, params }));
      else anyadir(conParams(patron(), params));
    },
    pulsar: (que: Dibujan, e: PointerEvent, p: Punto) => {
      gestos += 1;
      const de = a.enPx(a.punto(e, p));
      const conSuya = que === 'degradado' && suya !== null;
      const g: GestoDeFigura = {
        que,
        clave: `${que}${gestos}`,
        desde: de,
        puntero: a.enPx(p),
        va: [0, 0],
        grados: 0,
        igual: false,
        n: conSuya ? n : null,
        antes: { n, paso: conSuya ? suya : null },
      };
      vivo.current = g;
      setDibujando(true);
      arrastre.iniciarArrastre(e, g);
    },
    /** Una tecla mientras se arrastra: `true`, es del gesto y de nadie más. */
    tecla: (e: KeyboardEvent): boolean => {
      if (vivo.current?.que !== 'forma') return false;
      if (e.code === 'Space') teclas.current.mueve = true;
      else if (e.code === 'KeyR') teclas.current.gira = true;
      else return false;
      e.preventDefault();
      e.stopPropagation();
      return true;
    },
    anular,
    gestos: arrastre,
  };
}
export type FigurasVivas = ReturnType<typeof useFiguras>;
