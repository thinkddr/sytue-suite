/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas que se usan SOBRE la foto: las de retocar, texto, formas y el punto gris.
 * Traducen lo que hace el puntero a un paso de la receta; lo que se pinta va en coordenadas de la
 * foto, así que recortar después no lo mueve de sitio. Las de seleccionar van en `useSeleccion`;
 * las de pintar, en `usePintura`, y de dónde copian las de retocar, en `useRetoque`.
 */
import type { RefObject } from 'preact';
import { useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import { usePointerDrag, useUltimo } from '@sytue/ui';
import { neutralizado } from '../editor/ajustes.js';
import { capaDePincel, capaNueva, type Pincel } from '../editor/catalogo.js';
import {
  dentroDe,
  desdeDonde,
  enElParche,
  mismoRetoque,
  parcheDe,
  parcheLlevado,
  type Copiando,
  type OpcionesDeRetoque,
} from '../editor/catalogo-retoque.js';
import { usoDe } from '../editor/catalogo-pintar.js';
import { colorEn, type Fuente } from '../editor/geometria.js';
import { tocar } from '../editor/nudos.js';
import { juntarEnNucleo, type Junta } from '../editor/nucleo.js';
import { DE_PINTAR, type DePintar } from '../editor/pintando.js';
import {
  centroDe,
  conTrazo,
  origenesPara,
  redondeado,
  trazoDe,
  zonaDe,
  type Punto,
} from '../editor/pincelada.js';
import { costeDeTrazo } from '../editor/pintura.js';
import type { Plano } from '../editor/plano.js';
import {
  conNudosDeMas,
  esCapa,
  esDeRetoque,
  MAX_PUNTOS_PINCEL,
  puntosDePincel,
  validaReceta,
  type Mascara,
  type Paso,
  type Receta,
  type Trazo,
} from '../editor/receta.js';
import { conPincel, LICUAR, MAX_RADIO_DEDO, pinceladasDe } from '../editor/retoques.js';
import {
  comoMascara,
  conSeleccion,
  esToda,
  junta as conJunta,
  sinMover,
} from '../editor/seleccion.js';
import {
  agrupadas,
  anyadida,
  capaDeRetoque,
  conDetras,
  conParams,
  conParte,
  conSuelta,
  desagrupada,
  duplicada,
  esDesagrupable,
  sitioDe,
  sueltasDe,
  sustituidas,
  tandaDeLicuar,
  vecinaDe,
} from '../editor/sueltas.js';
import { esCompuesta } from '../editor/trazado.js';
import { aFoto, transformacionDe } from '../editor/transformacion.js';
import type { T } from '../i18n/index.js';
import { enLaFoto } from '../lib/puntero.js';
import type { Color } from './Campos.js';
import type { HistorialVivo } from './useHistorial.js';
import type { AyudasVivas } from './useAyudas.js';
import { useFiguras } from './useFiguras.js';
import { useForma } from './useForma.js';
import { useMedir } from './useMedir.js';
import { useNudos } from './useNudos.js';
import { usePieza } from './usePieza.js';
import { usePluma } from './usePluma.js';
import { usePintura, valorDeCifra } from './usePintura.js';
import { useRetoque } from './useRetoque.js';
import { SELECCIONAN, useSeleccion, type DeSeleccionar } from './useSeleccion.js';

export const HERRAMIENTAS = [
  'mover',
  ...SELECCIONAN,
  'pintar',
  'borrar',
  'bote',
  'pincel',
  'clonar',
  'corregir',
  'dedo',
  'licuar',
  'ojosrojos',
  'grises',
  'texto',
  'pluma',
  'nodos',
  'forma',
  'degradado',
  'medir',
  'ampliar',
] as const;
export type Herramienta = (typeof HERRAMIENTAS)[number];

/** Las que retocan por donde pasa el puntero, con su tamaño y su dureza. */
const REPASAN: readonly Herramienta[] = ['clonar', 'corregir', 'dedo', 'licuar'];
/** Las que no hacen nada en la foto: mover lleva lo que se coja, y la lupa es de la mesa. */
const SIN_GESTO: readonly Herramienta[] = ['mover', 'ampliar'];
const RETOCAN: readonly Herramienta[] = ['clonar', 'corregir', 'dedo', 'licuar', 'ojosrojos'];

export const selecciona = (h: Herramienta): h is DeSeleccionar =>
  (SELECCIONAN as readonly Herramienta[]).includes(h);
export const pinta = (h: Herramienta): h is DePintar =>
  (DE_PINTAR as readonly Herramienta[]).includes(h);

/**
 * Lo que no se recorta por la selección: lo que se pone encima de la foto, lo que ya sale de ella y
 * lo que todavía no lleva nada.
 */
const ELEMENTOS: readonly Paso['tipo'][] = [
  'texto',
  'forma',
  'trazado',
  'imagen',
  'grupo',
  'copia',
  'retoque',
];
/** Las que hacen formas y curvas, o tocan las que hay. */
export const DIBUJAN: readonly Herramienta[] = ['pluma', 'nodos', 'forma', 'degradado'];
/** Las que van por los nudos de una curva. */
export const conNudos = (h: Herramienta): h is 'pluma' | 'nodos' => h === 'pluma' || h === 'nodos';

interface Gesto {
  /** Dónde se pulsó, en fracciones del marco. */
  desde: Punto;
  puntos: Punto[];
  /** La capa que cambia el gesto: la que estrena, o en la que sigue. */
  n: number;
  /** Aún no la ha estrenado. */
  nueva: boolean;
  clave: string;
  /** Licuando: el paso al que se suma lo que se va arrastrando, tal como estaba. */
  base?: Paso;
  /** De dónde copia, si lo ha dicho quien edita. */
  copiando: Copiando | null;
  /** El parche que se está llevando, tal como estaba, y dónde se cogió. */
  parche?: { paso: Paso; de: Punto };
}

/** Una mancha arrastrada menos que esto, en radios, no dice de dónde copiar. */
const SIN_ARRASTRAR = 0.5;

let gestos = 0;

/** Los modos de licuar que no hacen nada hasta que el pincel se mueve. */
const EMPUJAN: readonly number[] = [LICUAR.empujar, LICUAR.izquierda, LICUAR.derecha];

export function useHerramientas({
  t,
  persona,
  h,
  caja,
  fuente,
  entera,
  foto,
  ayudas,
  alAvisar,
  alLicuar,
}: {
  t: T;
  /** De quién son los pinceles propios. */
  persona: string;
  h: HistorialVivo;
  /** Lo que mide lo que la foto en la pantalla. */
  caja: RefObject<HTMLElement | null>;
  fuente: Fuente | null;
  /** La foto retocada, sin girar ni recortar. */
  entera: Fuente | null;
  /** La foto de partida, reducida. */
  foto: () => Plano | null;
  /** A qué se pega lo que se mueve. */
  ayudas: AyudasVivas;
  alAvisar: (mensaje: string) => void;
  /** Se está licuando: la foto se rehace en cada movimiento, y hace falta que sea deprisa. */
  alLicuar: (moviendo: boolean) => void;
}) {
  const { receta, cambiar } = h;
  const [herramienta, setHerramienta] = useState<Herramienta>('mover');
  const [elegida, setElegida] = useState<number | null>(null);
  /** Las que van con la elegida cuando hay varias. */
  const [demas, setDemas] = useState<readonly number[]>([]);
  /** La parte de una máscara compuesta que se retoca. */
  const [parte, setParte] = useState(0);
  /** La que tiene los mandos abiertos, de las que lleva la elegida: un punto, una luz. */
  const [ficha, setFicha] = useState<number | null>(0);
  const [aislando, setAislando] = useState(false);
  const [radio, setRadio] = useState(0.03);
  const [dureza, setDureza] = useState(0.4);
  const [borrar, setBorrar] = useState(false);
  const [pincel, setPincel] = useState<Pincel>('aclarar');
  const [color, setColor] = useState<Color>([0.85, 0.2, 0.2]);
  const [verMascara, setVerMascara] = useState(false);
  /** Se ha venido a pintar la máscara de la elegida, y no a estrenar otra capa. */
  const [suMascara, setSuMascara] = useState(false);
  const [modo, setModo] = useState(0);
  const [fuerza, setFuerza] = useState(0.8);
  const [verMalla, setVerMalla] = useState(false);
  const retoque = useRetoque({ foto, radio });
  const { op } = retoque;
  /** El trazo que se está pintando, en fracciones de la foto de partida. */
  const [trazo, setTrazo] = useState<readonly Punto[] | null>(null);
  /** De una mancha que se arrastra: de dónde copiar. */
  const [senyalado, setSenyalado] = useState<Punto | null>(null);
  const anulado = useRef(false);
  /** Lo que había al empezar a licuar, que se ve antes de soltar. */
  const licuando = useRef<{ antes: Receta; n: number | null; clave: string } | null>(null);

  const tx = useMemo(
    () => (fuente ? transformacionDe(...fuente.origen, receta) : null),
    [fuente, receta],
  );
  const s = useSeleccion({ t, h, caja, tx, fuente, foto, radio, dureza, ayudas, alAvisar });
  ayudas.cogido.current = s.cobertura;
  const sueltas = sueltasDe(receta);
  // Deshacer puede llevarse la capa elegida.
  const n = elegida !== null && elegida < sueltas.length ? elegida : null;
  const capa = n === null ? null : sueltas[n]!.paso;
  const { tocar: alTocar } = ayudas;
  useLayoutEffect(() => alTocar(n), [alTocar, n]);
  const partes = capa?.mascara?.partes;
  const suParte = partes?.[Math.min(parte, partes.length - 1)];
  /** La elegida, con la parte de su máscara que se retoca. */
  const activa = capa && suParte && esCapa(capa) ? { ...capa, mascara: suParte } : capa;
  const pieza = usePieza(entera, capa);
  const elegir = (cual: number | null) => {
    setElegida(cual);
    setDemas([]);
    if (cual === n) return;
    setParte(0);
    setFicha(0);
  };

  /** `conLaElegida`: quien la pone acaba de darle a la capa lo que la herramienta retoca. */
  const usar = (nueva: Herramienta, conLaElegida = false) => {
    setHerramienta(nueva);
    setTrazo(null);
    retoque.olvidar();
    medir.soltar();
    pluma.terminar();
    nudos.anular();
    setSuMascara(conLaElegida);
    s.soltarLazo();
    // Con otra herramienta, las asas de mover la selección estorban.
    if (nueva !== 'mover') s.setMoviendo(false);
    if (nueva !== 'pincel') setBorrar(false);
    // La capa se queda elegida si la herramienta va a trabajar en ella; si no, se suelta.
    const suya =
      conLaElegida ||
      nueva === 'mover' ||
      nueva === 'medir' ||
      nueva === 'ampliar' ||
      selecciona(nueva) ||
      (pinta(nueva) && nueva !== 'pincel') ||
      (nueva === 'pincel' && activa?.mascara?.tipo === 'pincel') ||
      (DIBUJAN.includes(nueva) && capa?.tipo === 'trazado') ||
      (RETOCAN.includes(nueva) && capaDeRetoque(receta, n) !== null);
    if (!suya) elegir(null);
  };

  /** Cambia la capa elegida. Los cambios seguidos del mismo mando se deshacen juntos. */
  const conCapa = (como: (p: Paso) => Paso | null, clave?: string) => {
    if (n === null) return;
    if (capa!.bloqueo) alAvisar(t('editor.layerIsLocked'));
    else cambiar((r) => conSuelta(r, n, como), clave && `capa${n}:${clave}`);
  };
  const forma = useForma({
    n,
    capa,
    conCapa,
    caja,
    alFallar: () => alAvisar(t('editor.engineFailed')),
  });
  /** Lo mismo, con la parte de su máscara que se retoca. */
  const conActiva: typeof conCapa = (como, clave) =>
    conCapa(
      (p) => conParte(p, Math.min(parte, (p.mascara?.partes?.length ?? 1) - 1), como),
      clave && partes ? `${clave}-${parte}` : clave,
    );
  /** Dónde cae una capa nueva: encima de la elegida, y el retoque, al final. */
  const sitioDeNueva = (paso: Paso): number => sitioDe(anyadida(receta, paso, n), paso)!;
  /** Solo donde esté seleccionado, si es de lo que se recorta. */
  const recortado = (p: Paso): Paso => {
    const { seleccion: k, cobertura } = s;
    if (!k || ELEMENTOS.includes(p.tipo)) return p;
    if (!esDeRetoque(p)) return conSeleccion(p, k);
    const trazos = pinceladasDe(p.mascara);
    // Lo licuado se va estirando: que se saliera a mitad de camino le cambiaría la malla.
    if (p.tipo !== 'licuar' && cobertura && trazos.every((x) => dentroDe(cobertura, tx!, x))) {
      return p;
    }
    return conPincel(p) || p.tipo === 'rellenar' ? conSeleccion(p, k) : p;
  };
  /** El retoque, dentro de una capa si se ha pedido y no hay ya una elegida. */
  const envuelto = (p: Paso): Paso =>
    esDeRetoque(p) && op.aparte && !capaDeRetoque(receta, n) ? { tipo: 'retoque', pasos: [p] } : p;
  /** Añade un paso y lo deja elegido, o a uno de los que lleva dentro. */
  const poner = (paso: Paso, suya = paso) => {
    const puesto = envuelto(paso);
    const con = anyadida(receta, puesto, n);
    if (puntosDePincel(con) > MAX_PUNTOS_PINCEL) {
      alAvisar(t('editor.tooManyPoints'));
      return;
    }
    cambiar((r) => anyadida(r, puesto, n));
    elegir(sitioDe(con, suya));
  };
  const estrenar = (nuevo: Paso, suya?: Paso) => {
    const paso = recortado(nuevo);
    poner(paso, suya ?? paso);
  };
  /** Un retoque más: en el paso elegido, si es de lo mismo, o en uno nuevo. */
  const retocar = (nuevo: Paso) => {
    if (capa && nuevo.tipo !== 'rellenar' && sigueEn(capa, nuevo)) {
      conCapa((p) => conTrazo(p, nuevo.mascara!.trazos![0]!));
    } else estrenar(nuevo);
  };
  const sigueEn = (p: Paso, nuevo: Paso): boolean =>
    mismoRetoque(p, recortado(nuevo)) ||
    (!!s.seleccion && mismoRetoque(p, conSeleccion(nuevo, s.seleccion)));

  const enMarco = (e: { clientX: number; clientY: number }): Punto => enLaFoto(caja.current!, e);
  const enFoto = (p: Punto): Punto => aFoto(tx!, ...p);

  /**
   * ¿La capa se recortó con lo que está seleccionado ahora? Si no, lo que se pinte caería fuera de
   * su recorte.
   */
  const conLaDeAhora = (k: Mascara): boolean => {
    const ultima = k.partes?.at(-1);
    const { op: _, ...corte } = ultima?.op === 'cortar' ? ultima : { op: undefined };
    const ahora = s.seleccion && !esToda(s.seleccion) ? comoMascara(s.seleccion) : {};
    return JSON.stringify(corte) === JSON.stringify(ahora);
  };
  /** La capa del pincel: la elegida, si se pintó, o una nueva. */
  const pintada =
    activa &&
    esCapa(activa) &&
    activa.mascara?.tipo === 'pincel' &&
    (suMascara || conLaDeAhora(capa!.mascara!))
      ? activa
      : null;

  /** Los trazos, solo si se ha pedido. */
  const alPintar = (e: PointerEvent, p: Punto): Punto =>
    ayudas.prefs.iman.trazos ? ayudas.punto(e, p) : p;
  const pintura = usePintura({
    t,
    h,
    caja,
    fuente,
    tx,
    n,
    parte: Math.min(parte, (partes?.length ?? 1) - 1),
    conSuMascara: pintada !== null,
    ajuste: () => capaDePincel(pincel, op.tonos, op.conserva),
    borrar,
    radio,
    dureza,
    setRadio,
    setDureza,
    color,
    setColor,
    seleccion: s.seleccion,
    pegar: alPintar,
    elegir,
    alAvisar,
  });

  const cabe = (nuevo: Trazo): boolean => {
    const si = puntosDePincel(receta) + costeDeTrazo(nuevo) <= MAX_PUNTOS_PINCEL;
    if (!si) alAvisar(t('editor.tooManyPoints'));
    return si;
  };

  /** Tapa lo seleccionado con lo que haya al lado. */
  const corregirSeleccion = () =>
    s.pidiendo(async () => {
      const k = s.seleccion!;
      const zona = k.tipo === 'pincel' && !k.invertida ? k : await s.aplanada(k);
      const trazos = zona?.trazos ?? [];
      const primero = trazos.find((x) => !x.borrar);
      if (!primero) return;
      const paso = retoque.copia('corregir', primero, null);
      poner({ ...paso, mascara: { tipo: 'pincel', trazos } });
    });
  /** Lo tapa con trozos de lo de alrededor, elegidos por lo que se parecen. */
  const rellenarSeleccion = () => {
    const k = s.seleccion;
    if (k && !esToda(k)) poner({ tipo: 'rellenar', mascara: comoMascara(k) });
  };
  /** Lo seleccionado, en una capa. `hueco`: lo que queda donde estaba. */
  const copiarSeleccion = (hueco: 0 | 1 | 2) => {
    const k = s.seleccion;
    if (!k || !tx) return;
    usar('mover');
    const params = { opacidad: 1, ...sinMover(tx.ow, tx.oh), hueco };
    poner({ tipo: 'copia', params, mascara: comoMascara(k) });
  };

  const esParche = herramienta === 'corregir' && op.corrector === 'parche';
  const esMancha = herramienta === 'corregir' && op.corrector === 'mancha';
  /** Copia de donde se le diga, y no de lo que más se parezca. */
  const deUnSitio =
    herramienta === 'clonar' ||
    (herramienta === 'corregir' && op.corrector === 'pincel' && op.aMano);
  /** Con qué radio pinta: el dedo se lleva consigo lo que tapa, y no puede con más. */
  const suRadio = herramienta === 'dedo' ? Math.min(radio, MAX_RADIO_DEDO) : radio;

  const terminar = ({ puntos, copiando }: Gesto) => {
    if (puntos.length === 0) return;
    if (esParche) {
      const zona = zonaDe(puntos, false);
      if (!zona) elegir(null);
      else if (cabe(zona)) {
        // Copiando, todavía no se ha llevado a ningún sitio: se queda encima de sí mismo.
        const quieto: Copiando = { desfase: [0, 0], pivote: centroDe([zona]) };
        estrenar(retoque.copia('corregir', zona, op.parche === 'copiar' ? quieto : null));
      }
      return;
    }
    const nuevo = trazoDe(esMancha ? puntos.slice(0, 1) : puntos, suRadio, dureza, false);
    if (!cabe(nuevo)) return;
    const mascara: Mascara = { tipo: 'pincel', trazos: [nuevo] };
    if (herramienta === 'dedo') retocar({ tipo: 'dedo', params: { fuerza }, mascara });
    else if (herramienta === 'corregir' && op.corrector === 'rellenar') {
      retocar({ tipo: 'rellenar', mascara });
    } else retocar(retoque.copia(herramienta as 'clonar' | 'corregir', nuevo, copiando));
  };

  const arrastre = usePointerDrag<Gesto>({
    onMove: ({ data }, e) => {
      if (anulado.current || !tx) return;
      const p = enMarco(e);
      const donde = enFoto(p);
      if (data.parche) {
        const { paso, de } = data.parche;
        const d: Punto = [donde[0] - de[0], donde[1] - de[1]];
        conCapa(() => parcheLlevado(paso, d, op.parche), data.clave);
        return;
      }
      if (esMancha) {
        data.copiando = arrastrada(data.puntos[0]!, donde);
        setSenyalado(data.copiando && donde);
        return;
      }
      data.puntos.push(donde);
      if (data.base) {
        licuado(data);
        return;
      }
      setTrazo([...data.puntos]);
    },
    onEnd: (data) => {
      setTrazo(null);
      setSenyalado(null);
      dejarDeLicuar();
      if (anulado.current || data.base || data.parche) return;
      if (REPASAN.includes(herramienta)) terminar(data);
    },
    onCancel: () => {
      setTrazo(null);
      setSenyalado(null);
      dejarDeLicuar();
    },
  });
  const dejarDeLicuar = () => {
    if (!licuando.current) return;
    licuando.current = null;
    alLicuar(false);
  };

  /** De dónde copia una mancha que se ha arrastrado hasta ahí. */
  const arrastrada = (de: Punto, a: Punto): Copiando | null => {
    const lejos = Math.hypot((a[0] - de[0]) * tx!.ow, (a[1] - de[1]) * tx!.oh) / tx!.largo;
    return lejos < radio * SIN_ARRASTRAR ? null : desdeDonde(a, de);
  };

  /** Lo arrastrado hasta ahora, ya en la receta: licuando se ve a la vez que se mueve. */
  const licuado = ({ puntos, base, n: suya, clave, nueva }: Gesto) => {
    const { antes, n: elegidaAntes } = licuando.current!;
    const trazos = conTrazo(base!, trazoDe(puntos, radio, dureza, false));
    const paso = nueva ? recortado(trazos) : trazos;
    const con = nueva
      ? anyadida(antes, envuelto(paso), elegidaAntes)
      : conSuelta(antes, suya, () => paso);
    if (puntosDePincel(con) > MAX_PUNTOS_PINCEL) return;
    cambiar(() => con, clave);
    elegir(sitioDe(con, paso));
  };

  // Licuando, lo que se hace a toda la malla: la de los pasos seguidos.
  const tanda = tandaDeLicuar(receta, n);
  const ultimoLicuado = tanda.length > 0 ? sueltas[tanda.at(-1)!]!.paso : null;
  /** Congelar todo o cambiar lo congelado por lo suelto. */
  const alHielo = (como: typeof LICUAR.congelarTodo | typeof LICUAR.invertirHielo) => {
    const paso: Paso = { tipo: 'licuar', params: { modo: como, fuerza: 1 } };
    if (tanda.length === 0) {
      estrenar(paso);
      return;
    }
    const con = conDetras(receta, tanda.at(-1)!, paso);
    cambiar(() => con);
    elegir(sitioDe(con, paso));
  };
  /** Cuánto se queda de toda la malla. */
  const conMalla = (malla: number) => {
    if (!ultimoLicuado) return;
    const suya = tanda.at(-1)!;
    const yaEs = ultimoLicuado.params?.modo === LICUAR.malla;
    const paso: Paso = yaEs
      ? conParams(ultimoLicuado, { malla })
      : { tipo: 'licuar', params: { modo: LICUAR.malla, fuerza: 1, malla } };
    const con = yaEs ? conSuelta(receta, suya, () => paso) : conDetras(receta, suya, paso);
    // La primera vez estrena el paso, y lo que siga moviéndose es del mismo gesto.
    cambiar(() => con, `malla${yaEs ? suya : suya + 1}`);
    elegir(sitioDe(con, paso));
  };

  const medir = useMedir({ a: ayudas, enMarco, elegida: herramienta === 'mover' ? n : null });
  /** Pone una capa nueva, la deja elegida y dice cuál es. */
  const anyadir = (paso: Paso, clave?: string): number => {
    const suya = sitioDeNueva(paso);
    cambiar((r) => anyadida(r, paso, n), clave);
    elegir(suya);
    return suya;
  };
  const quitar = (cual: number, clave: string) =>
    cambiar((r) => conSuelta(r, cual, () => null), clave);
  const elegidas = n === null ? [] : [n, ...demas.filter((x) => x !== n && x < sueltas.length)];
  const elegirVarias = (cuales: readonly number[]) => {
    elegir(cuales[0] ?? null);
    setDemas(cuales.slice(1));
  };
  const figuras = useFiguras({
    a: ayudas,
    n,
    capa,
    enMarco,
    anyadir,
    cambiar: (cual, como, clave) => cambiar((r) => conSuelta(r, cual, como), clave),
    quitar,
    recortado: (p) => (s.seleccion ? conSeleccion(p, s.seleccion) : p),
    elegir,
  });
  const nudos = useNudos({
    a: ayudas,
    receta,
    sueltas,
    elegidas,
    activa: conNudos(herramienta),
    enMarco,
    cambiar,
    anyadir,
    quitar,
    elegirVarias,
    alFallar: () => alAvisar(t('editor.engineFailed')),
    alNoCaber: () => alAvisar(t('editor.geoTooMuch')),
  });
  const pluma = usePluma({
    a: ayudas,
    nudos,
    sueltas: sueltas.length,
    patron: figuras.curvaNueva,
    recordar: figuras.recordar,
    enMarco,
    elegir,
  });

  /** Las formas elegidas, de abajo arriba. */
  const formas = elegidas
    .toSorted((x, y) => x - y)
    .flatMap((i) => {
      const { paso } = sueltas[i]!;
      return paso.tipo === 'trazado' && !paso.bloqueo ? [{ n: i, paso }] : [];
    });
  const ahora = useUltimo(receta);
  /** Hace una operación con las formas elegidas, y deja elegidas las que salen. */
  const juntar = async (junta: Junta) => {
    const cuales = formas.map((x) => x.n);
    try {
      const salen = await juntarEnNucleo(
        formas.map((x) => x.paso),
        ayudas.hoja,
        junta,
      );
      if (typeof salen === 'string') {
        alAvisar(t(salen === 'nada' ? 'editor.geoNothing' : 'editor.geoTooMuch'));
        return;
      }
      // Lo que se haya cambiado mientras tanto ya no es de lo que ha salido esto.
      if (ahora.current !== receta) return;
      const [con, quedan] = sustituidas(receta, cuales, salen);
      if (quedan.length === 0 || conNudosDeMas(con, receta)) {
        alAvisar(t('editor.geoTooMuch'));
        return;
      }
      alAvisar('');
      cambiar(() => con);
      elegirVarias(quedan);
    } catch {
      alAvisar(t('editor.engineFailed'));
    }
  };
  /** Lo que se hace con la forma elegida para que deje de serlo. */
  const deForma = () => {
    if (n === null || capa?.tipo !== 'trazado' || capa.bloqueo) return null;
    const { mascara: _, ...sola } = capa;
    const silueta: Mascara = { tipo: 'silueta', params: { luz: 0 }, pasos: [sola] };
    const debajo = vecinaDe(receta, n, -1);
    const suya = debajo === null ? null : sueltas[debajo]!.paso;
    const tapable = suya && esCapa(suya) && !suya.bloqueo;
    return {
      aCurvas: () => void juntar({ que: 'curvas' }),
      /** La máscara de la capa de debajo; `null`, no hay a quién ponérsela. */
      aMascara: tapable
        ? () => {
            const mascara = conJunta(suya.mascara, silueta, suya.mascara ? 'cortar' : 'nueva')!;
            const con = conSuelta(receta, debajo!, (p) => ({ ...p, mascara }));
            const sin = conSuelta(con, n, () => null);
            if (validaReceta(sin) !== null) {
              alAvisar(t('editor.tooManyPoints'));
              return;
            }
            cambiar(() => sin);
            elegir(debajo);
          }
        : null,
      aSeleccion: () => {
        s.poner(silueta);
        cambiar((r) => conSuelta(r, n, () => null));
        elegir(null);
      },
    };
  };

  const alPulsar = (e: PointerEvent) => {
    if (!tx || SIN_GESTO.includes(herramienta)) return;
    const p = enMarco(e);
    if (conNudos(herramienta) && !(e.pointerType === 'mouse' && e.button === 1)) {
      // Una curva puede salirse de la foto. Y las flechas son ahora de sus nudos, y no de la barra.
      e.preventDefault();
      anulado.current = false;
      const { activeElement: foco } = document;
      if (foco instanceof HTMLElement && foco.closest('[role="toolbar"]')) foco.blur();
      if (herramienta === 'nodos') nudos.pulsar(e, p);
      else if (e.button !== 2) pluma.pulsar(e, p);
      return;
    }
    if (e.pointerType === 'mouse' && e.button !== 0) return;
    if (p[0] < 0 || p[1] < 0 || p[0] > 1 || p[1] > 1) return;
    // Sin esto el `mousedown` que viene detrás se lleva el foco del campo que se acaba de abrir.
    e.preventDefault();
    anulado.current = false;
    if (herramienta === 'medir') {
      medir.pulsar(e, p);
      return;
    }
    if (herramienta === 'forma' || herramienta === 'degradado') {
      figuras.pulsar(herramienta, e, p);
      return;
    }
    const donde = enFoto(p);
    const [x, y] = [redondeado(donde[0]), redondeado(donde[1])];
    if (herramienta === 'ojosrojos') {
      const dentro = (v: number) => Math.min(1, Math.max(0, v));
      estrenar({ tipo: 'ojosrojos', params: { x: dentro(x), y: dentro(y), radio } });
      return;
    }
    if (selecciona(herramienta)) {
      s.pulsar(herramienta, e, p);
      return;
    }
    if (pinta(herramienta)) {
      pintura.pulsar(herramienta, e, alPintar(e, p));
      return;
    }
    if (herramienta === 'grises') {
      const c = colorEn(fuente!, p);
      const con = neutralizado(receta, c);
      if (con) cambiar(() => con);
      else alAvisar(t('editor.whiteDark'));
      return;
    }
    if (herramienta === 'texto') {
      const [r, g, b] = capa?.tipo === 'texto' ? colorDe(capa) : ([1, 1, 1] as const);
      estrenar(
        capaNueva('texto', {
          params: { x: redondeado(p[0]), y: redondeado(p[1]), r, g, b },
          texto: t('editor.text'),
        }),
      );
      // Con el texto puesto, lo que sigue es escribirlo y moverlo, no poner otro.
      setHerramienta('mover');
      return;
    }
    // Con Alt, el corrector también copia de donde se le diga.
    const conAlt = e.altKey && herramienta === 'corregir' && op.corrector === 'pincel';
    if (conAlt) retoque.con({ aMano: true });
    if (conAlt || (deUnSitio && (!retoque.origen || e.altKey))) {
      retoque.ponerOrigen([x, y]);
      return;
    }
    gestos += 1;
    const puntos = REPASAN.includes(herramienta) ? [donde] : [];
    const gesto: Gesto = {
      desde: p,
      puntos,
      // El retoque nuevo va al final; de los demás se sabe al estrenarlos.
      n: sueltas.length,
      nueva: true,
      clave: `gesto${gestos}`,
      copiando: deUnSitio ? retoque.empezar(donde) : null,
    };
    if (herramienta === 'licuar') {
      if (modo === LICUAR.clonar && (!retoque.origen || e.altKey)) {
        retoque.ponerOrigen([x, y]);
        return;
      }
      const paso = deLicuar(modo === LICUAR.clonar ? retoque.empezar(donde) : null);
      // Con los mismos mandos se sigue en el mismo paso; cambiarlos estrena otro.
      const sigue = !!capa && sigueEn(capa, conTrazo(paso, trazoDe(puntos, radio, dureza, false)));
      gesto.base = sigue ? capa : paso;
      if (sigue) Object.assign(gesto, { n, nueva: false });
      licuando.current = { antes: receta, n, clave: gesto.clave };
      alLicuar(true);
      // Inflar y girar ya hacen algo donde se pulsa; empujar, al moverse.
      if (!EMPUJAN.includes(modo)) licuado(gesto);
    } else if (esParche && capa && !capa.bloqueo && enElParche(capa, donde)) {
      gesto.parche = { paso: capa, de: donde };
    } else if (puntos.length > 0) setTrazo(puntos);
    arrastre.iniciarArrastre(e, gesto);
  };

  /** El paso de licuar que hacen los mandos de ahora, todavía sin trazos. */
  const deLicuar = (de: Copiando | null): Paso => ({
    tipo: 'licuar',
    params: {
      modo,
      fuerza,
      ...(op.perfil > 0 ? { perfil: op.perfil } : {}),
      ...(de ? { dx: de.desfase[0], dy: de.desfase[1] } : {}),
    },
  });

  const suOpacidad = useRef({ v: 0, cuando: 0, que: '' });
  /** Una cifra del teclado: la opacidad de lo que se pinta o, moviendo, la de la capa elegida. */
  const cifra = (c: number, mayus: boolean): boolean => {
    if (pinta(herramienta)) return pintura.cifra(herramienta, c, mayus);
    if (herramienta !== 'mover' || mayus || capa?.params?.opacidad === undefined) return false;
    const opacidad = valorDeCifra(suOpacidad.current, `capa${n}`, c);
    conCapa((p) => conParams(p, { opacidad }), 'opacidad');
    return true;
  };

  return {
    herramienta,
    cifra,
    usar,
    capa,
    activa,
    conActiva,
    parte: Math.min(parte, (partes?.length ?? 1) - 1),
    setParte,
    ficha,
    setFicha,
    fuente,
    elegida: n,
    elegir,
    /** Todas las elegidas; la primera es la de los mandos. */
    elegidas,
    elegirVarias,
    aislando: aislando && n !== null,
    setAislando,
    conCapa,
    /** Lo que se le hace a la elegida si cambia la foto de forma. */
    forma,
    estrenar,
    sueltas,
    caja,
    tx,
    ayudas,
    radio,
    setRadio,
    dureza,
    setDureza,
    borrar,
    setBorrar,
    pincel,
    setPincel: (p: Pincel) => {
      setPincel(p);
      elegir(null);
      setBorrar(false);
    },
    pintada,
    pintura,
    medir,
    figuras,
    nudos,
    pluma,
    formas,
    /** La elegida es una de las que lleva dentro una forma compuesta. */
    enCompuesta:
      n !== null &&
      sueltas.some(
        ({ paso, ruta }) =>
          esCompuesta(paso) &&
          ruta.length === sueltas[n]!.ruta.length - 1 &&
          ruta.every((x, i) => x === sueltas[n]!.ruta[i]),
      ),
    juntar: (junta: Junta) => void juntar(junta),
    /** Convertir la forma elegida en otra cosa; `null`, no hay ninguna. */
    deForma: deForma(),
    /** Un doble clic va de mover una forma a tocar sus nudos, y fuera de ellos vuelve; `null`, ahí no hace nada. */
    alDoblePulsar: (e: MouseEvent): Herramienta | null => {
      // Con una tecla son dos toques de los de elegir nudos, o dos esquinas de un lazo.
      if (capa?.tipo !== 'trazado' || capa.bloqueo || e.altKey || e.shiftKey) return null;
      if (herramienta === 'mover') return 'nodos';
      if (herramienta !== 'nodos') return null;
      const { que } = tocar(nudos.vista, ayudas.enPx(enMarco(e)), nudos.cercaDe({}), nudos.cuales);
      return que ? null : 'mover';
    },
    persona,
    seleccion: s,
    corregirSeleccion,
    rellenarSeleccion,
    copiarSeleccion,
    /** Lo que ocupa en la foto lo que lleva la copia elegida. */
    pieza,
    /** Otra capa igual, o lo seleccionado en una. */
    duplicar: () => {
      if (s.seleccion) copiarSeleccion(0);
      else if (n !== null) {
        const [con, copia] = duplicada(receta, n);
        cambiar(() => con);
        elegir(copia && sitioDe(con, copia));
      }
    },
    /** Mete las capas elegidas en un grupo. */
    agrupar: () => {
      const [con, grupo] = agrupadas(receta, elegidas);
      if (!grupo) return;
      cambiar(() => con);
      elegir(sitioDe(con, grupo));
    },
    /** Deja donde estaban las del grupo elegido. */
    desagrupar: () => {
      if (n === null || !capa || !esDesagrupable(capa)) return;
      if (capa.bloqueo) {
        alAvisar(t('editor.layerIsLocked'));
        return;
      }
      cambiar((r) => desagrupada(r, n));
      elegir(null);
    },
    retoque: {
      op,
      con: (nuevas: Partial<OpcionesDeRetoque>) => {
        retoque.con(nuevas);
        // Con otra manera de corregir, lo elegido era de la de antes.
        if (nuevas.corrector && !capaDeRetoque(receta, n)) elegir(null);
      },
      origen: retoque.origen,
      olvidarOrigen: retoque.olvidar,
      deUnSitio: deUnSitio || (herramienta === 'licuar' && modo === LICUAR.clonar),
      /** El parche elegido, que se puede llevar a otro sitio. */
      parche: esParche ? parcheDe(capa) : null,
      /** Lo que se está rodeando para hacer otro. */
      rodeando: esParche ? trazo : null,
    },
    malla: {
      /** Los pasos que la hacen. */
      pasos: tanda.map((i) => sueltas[i]!.paso),
      cuanta: ultimoLicuado?.params?.modo === LICUAR.malla ? ultimoLicuado.params.malla! : 1,
      con: conMalla,
      congelarTodo: () => alHielo(LICUAR.congelarTodo),
      invertirHielo: () => alHielo(LICUAR.invertirHielo),
      seVe: verMalla && herramienta === 'licuar',
      setVer: setVerMalla,
      /** Otra guardada, encima de lo que haya. */
      poner: (pasos: readonly Paso[]) => {
        const con = pasos.reduce((r, p) => anyadida(r, p, n), receta);
        if (puntosDePincel(con) > MAX_PUNTOS_PINCEL) alAvisar(t('editor.tooManyPoints'));
        else cambiar(() => con);
      },
    },
    /** Lo que mide el pincel, en partes del lado largo; `null` si no se pinta con él. */
    brocha:
      (REPASAN.includes(herramienta) && !esParche) ||
      (pinta(herramienta) && usoDe(herramienta, pintura.todas[herramienta]).punta) ||
      herramienta === 'ojosrojos' ||
      herramienta === 'brocha'
        ? suRadio
        : null,
    modo,
    setModo,
    fuerza,
    setFuerza,
    color,
    setColor,
    verMascara,
    setVerMascara,
    trazo: esParche ? null : trazo,
    /** De dónde sale lo que se está pintando ahora, o de dónde saldrá. */
    marca:
      senyalado ??
      (retoque.copiando && trazo
        ? retoque.sitioDe(trazo.at(-1)!, retoque.copiando, tx!)
        : retoque.origen),
    enMarco,
    /** Otro sitio del que copiar para lo corregido o lo rellenado que está elegido. */
    otroOrigen: () => {
      if (capa?.tipo === 'rellenar') {
        conCapa((p) => conParams(p, { semilla: ((p.params?.semilla ?? 0) + 1) % 1000 }));
        return;
      }
      const base = foto();
      const suyo = capa?.tipo === 'corregir' ? pinceladasDe(capa.mascara)[0] : undefined;
      if (!base || !suyo) return;
      const lista = origenesPara(base, suyo).slice(0, 8);
      const i = lista.findIndex(([dx, dy]) => dx === capa?.params?.dx && dy === capa.params.dy);
      const [dx, dy] = lista[(i + 1) % Math.max(1, lista.length)] ?? [];
      if (dx !== undefined && dy !== undefined) conCapa((p) => conParams(p, { dx, dy }), 'origen');
    },
    /** Dos dedos amplían: lo que hubiera empezado el primero no cuenta. */
    anular: () => {
      anulado.current = true;
      setTrazo(null);
      setSenyalado(null);
      s.anular();
      pintura.anular();
      figuras.anular();
      pluma.anular();
      nudos.anular();
      const l = licuando.current;
      if (!l) return;
      licuando.current = null;
      cambiar(() => l.antes, l.clave);
      elegir(l.n);
      alLicuar(false);
    },
    gestos: {
      onPointerDown: alPulsar,
      // El de cada una se queda quieto si no fue ella la que empezó.
      onPointerMove: (e: PointerEvent) => {
        arrastre.onPointerMove(e);
        s.gestos.onPointerMove(e);
        pintura.gestos.onPointerMove(e);
        medir.gestos.onPointerMove(e);
        figuras.gestos.onPointerMove(e);
        pluma.gestos.onPointerMove(e);
        nudos.gestos.onPointerMove(e);
      },
      onPointerUp: (e: PointerEvent) => {
        arrastre.onPointerUp(e);
        s.gestos.onPointerUp(e);
        pintura.gestos.onPointerUp(e);
        medir.gestos.onPointerUp(e);
        figuras.gestos.onPointerUp(e);
        pluma.gestos.onPointerUp(e);
        nudos.gestos.onPointerUp(e);
      },
      onPointerCancel: (e: PointerEvent) => {
        arrastre.onPointerCancel(e);
        s.gestos.onPointerCancel(e);
        pintura.gestos.onPointerCancel(e);
        medir.gestos.onPointerCancel(e);
        figuras.gestos.onPointerCancel(e);
        pluma.gestos.onPointerCancel(e);
        nudos.gestos.onPointerCancel(e);
      },
      onLostPointerCapture: (e: PointerEvent) => {
        arrastre.onLostPointerCapture(e);
        s.gestos.onLostPointerCapture(e);
        pintura.gestos.onLostPointerCapture(e);
        medir.gestos.onLostPointerCapture(e);
        figuras.gestos.onLostPointerCapture(e);
        pluma.gestos.onLostPointerCapture(e);
        nudos.gestos.onLostPointerCapture(e);
      },
      // El botón derecho mueve un nudo sin sus asas: que no abra encima el menú del navegador.
      onContextMenu: (e: Event) => {
        if (herramienta === 'nodos') e.preventDefault();
      },
    },
  };
}
export type HerramientasVivas = ReturnType<typeof useHerramientas>;

export const colorDe = (p: Paso): Color => [p.params?.r ?? 0, p.params?.g ?? 0, p.params?.b ?? 0];
