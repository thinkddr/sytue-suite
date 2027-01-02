/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas que pintan: pintar, borrar, el bote y el pincel de ajuste. Qué deja cada gesto en
 * la receta lo dice `pintando.ts`; aquí está lo que hace la mano, que se ve a la vez que se mueve.
 */
import type { RefObject } from 'preact';
import { useMemo, useRef, useState } from 'preact/hooks';
import { usePointerDrag, useUltimo } from '@sytue/ui';
import { Captura, ESTABILIZADORES, type Pulso } from '../editor/captura.js';
import type { ConPincel, PincelConNombre } from '../editor/biblioteca.js';
import { mezclaDe, sitioDeMezcla, usoDe } from '../editor/catalogo-pintar.js';
import { DE_PARTIDA } from '../editor/catalogo-pinceles.js';
import type { Fuente } from '../editor/geometria.js';
import { muestraPintada } from '../editor/motor.js';
import { deUnaEnUna, LADO_DE_FORMA, recorteEnNucleo } from '../editor/nucleo.js';
import {
  ANTES,
  alCogerlo,
  canalesDe,
  comoEsta,
  DE_ENTRADA,
  DE_PINTAR,
  enSuMascara,
  enVuelta,
  esDeUnToque,
  estabilizadorDe,
  MIRA,
  obraDe,
  obraDeAjuste,
  pintado,
  PINTAR,
  type DePintar,
  type Obra,
  type Opciones,
  type Puesto,
} from '../editor/pintando.js';
import { alAlcance, redondeado, trazoDe, type Punto } from '../editor/pincelada.js';
import type { Canal, Punta } from '../editor/pintura.js';
import type { Plano } from '../editor/plano.js';
import {
  MAX_PUNTOS_PINCEL,
  puntosDePincel,
  sinCapas,
  validaReceta,
  type Paso,
  type Receta,
  type Trazo,
} from '../editor/receta.js';
import { comoMascara, type Seleccionado } from '../editor/seleccion.js';
import { aislada, conParte, conSuelta, hasta } from '../editor/sueltas.js';
import { aFoto, aMarco, type Transformacion } from '../editor/transformacion.js';
import { zonaParecida } from '../editor/varita.js';
import type { T } from '../i18n/index.js';
import { cajaEnMesa, enLaFoto } from '../lib/puntero.js';
import type { Color } from './Campos.js';
import type { Fijada, HistorialVivo } from './useHistorial.js';

export interface PincelPuesto {
  id: string;
  punta: Punta;
  con?: ConPincel | undefined;
}

/** Lo que se mueve la mano antes de saber si va de lado o de arriba abajo, en píxeles. */
const SIN_RUMBO = 4;
/** El lado de lo que mira un bote o un cuentagotas. */
const LADO_AL_MIRAR = 1024;
/** Lo que mide el pincel, en partes del lado largo. */
const RADIOS = [0.002, 0.2] as const;
/** Entre dos cifras seguidas de un mismo número, en ms. */
const SEGUIDAS = 900;

const entre = (v: number, [min, max]: readonly [number, number]): number =>
  Math.min(max, Math.max(min, v));

export interface Gesto {
  /** Qué hace: un trazo, rellenar donde se toca, coger un color o cambiar el pincel. */
  que: 'trazo' | 'toque' | 'color' | 'pincel';
  h: DePintar;
  clave: string;
  /** Lo que había al empezar, y la capa que estaba elegida. */
  antes: Receta;
  n: number | null;
  obra: Obra;
  /** Pinta en la máscara de la elegida, y no en una capa. */
  enMascara: boolean;
  captura: Captura;
  /** Dónde se pulsó y por dónde va, en fracciones del marco. */
  desde: Punto;
  ultimo: Punto;
  /** Se empezó con Mayús, que hace otra cosa que pulsarla después. */
  recta: boolean;
  eje: { de: Punto; cual: 0 | 1 | null } | null;
  /** Las recetas que ha dejado: si hay otra puesta, llega tarde. */
  suyas: Set<Receta>;
  /** Ya se ha soltado: ha quedado hecho. */
  soltado: boolean;
  lleno: boolean;
  radio: number;
  dureza: number;
}

/** Lo que cuenta un lápiz de sí mismo. Un ratón y un dedo no aprietan. */
function canalesDelPuntero(e: PointerEvent): Partial<Record<Canal, number>> {
  if (e.pointerType !== 'pen') return {};
  const [tx, ty] = [e.tiltX ?? 0, e.tiltY ?? 0].map((g) => Math.tan((g * Math.PI) / 180)) as [
    number,
    number,
  ];
  return {
    presion: e.pressure,
    inclinacion: Math.min(1, Math.atan(Math.hypot(tx, ty)) / (Math.PI / 2)),
    angulo: (Math.atan2(ty, tx) / (2 * Math.PI) + 1) % 1,
    rotacion: (e.twist ?? 0) / 360,
    rueda: ((e.tangentialPressure ?? 0) + 1) / 2,
  };
}

let gestos = 0;

export function usePintura({
  t,
  h: historial,
  caja,
  fuente,
  tx,
  n,
  parte,
  conSuMascara,
  ajuste,
  borrar,
  radio,
  dureza,
  setRadio,
  setDureza,
  color,
  setColor,
  seleccion,
  pegar,
  elegir,
  alAvisar,
}: {
  t: T;
  h: HistorialVivo;
  caja: RefObject<HTMLElement | null>;
  fuente: Fuente | null;
  tx: Transformacion | null;
  /** La capa elegida, y la parte de su máscara que se retoca. */
  n: number | null;
  parte: number;
  /** El pincel de ajuste sigue en la máscara de la elegida. */
  conSuMascara: boolean;
  /** La capa que estrena, si no. */
  ajuste: () => Paso;
  borrar: boolean;
  radio: number;
  dureza: number;
  setRadio: (v: number) => void;
  setDureza: (v: number) => void;
  color: Color;
  setColor: (c: Color) => void;
  seleccion: Seleccionado;
  /** Por dónde pasa el trazo, si se pega a algo. */
  pegar: (e: PointerEvent, p: Punto) => Punto;
  elegir: (n: number | null) => void;
  alAvisar: (mensaje: string) => void;
}) {
  const { receta, cambiar } = historial;
  const [todas, setTodas] = useState<Readonly<Record<DePintar, Opciones>>>(
    () => Object.fromEntries(DE_PINTAR.map((x) => [x, DE_ENTRADA])) as Record<DePintar, Opciones>,
  );
  const [cogidos, setCogidos] = useState<Readonly<Record<DePintar, PincelPuesto>>>(
    () =>
      Object.fromEntries(
        DE_PINTAR.map((x) => [x, { id: DE_PARTIDA.id, punta: DE_PARTIDA.punta }]),
      ) as Record<DePintar, PincelPuesto>,
  );
  /** El color de fondo. */
  const [otro, setOtro] = useState<Color>([1, 1, 1]);
  /** De la mano al pincel, en fracciones del marco: lo que tira de él. */
  const [cuerda, setCuerda] = useState<readonly [Punto, Punto] | null>(null);
  const enCurso = useRef<Gesto | null>(null);
  /** Dónde acabó el último trazo, en la foto, y con qué. */
  const acabado = useRef<{ h: DePintar; donde: Punto } | null>(null);
  const mirado = useRef<{ clave: readonly unknown[]; plano: Promise<Plano> } | null>(null);
  const viva = useUltimo(receta);
  const enCola = useMemo(deUnaEnUna, []);
  const cifras = useRef({ v: 0, cuando: 0, que: '' });

  const conOpciones = (h: DePintar, nuevas: Readonly<Record<string, number>>) =>
    setTodas((x) => ({ ...x, [h]: { ...x[h], ...nuevas } }));
  const con = (h: DePintar, nuevas: Readonly<Record<string, number>>) => {
    conOpciones(h, nuevas);
    if (nuevas.antes === ANTES.fijada && !historial.fijada) historial.fijar();
  };

  const puesto = (h: DePintar): Puesto => {
    const op = todas[h];
    return {
      punta: cogidos[h].punta,
      radio,
      dureza,
      color,
      otro,
      mezcla: mezclaDe(op),
      edicion:
        op.antes === ANTES.abierta
          ? historial.abierta.pasos
          : op.antes === ANTES.fijada
            ? (historial.fijada?.receta ?? receta).pasos
            : [],
    };
  };

  const enMarco = (e: { clientX: number; clientY: number }): Punto => enLaFoto(caja.current!, e);
  const enFoto = (p: Punto): Punto => aFoto(tx!, ...p);
  /** Los de la captura van en veces el lado largo de la foto. */
  const enLargos = ([x, y]: Punto): Punto => [(x * tx!.ow) / tx!.largo, (y * tx!.oh) / tx!.largo];
  const deLargos = ({ x, y }: Pulso): Punto => [(x * tx!.largo) / tx!.ow, (y * tx!.largo) / tx!.oh];

  /** Lo que se ve de una receta, para mirar en ello; el último se guarda. */
  const mirar = (r: Receta): Promise<Plano> => {
    const clave = [fuente, JSON.stringify(r)];
    if (!mirado.current?.clave.every((x, i) => x === clave[i])) {
      mirado.current = { clave, plano: muestraPintada(fuente!, r, LADO_AL_MIRAR) };
    }
    return mirado.current.plano;
  };
  const loQueMira = ({ antes, h, n: suya }: Gesto): Receta => {
    const { mira } = todas[h];
    if (mira === MIRA.todo) return antes;
    if (suya === null) return mira === MIRA.capa ? sinCapas(antes) : antes;
    return mira === MIRA.capa ? aislada(antes, suya) : hasta(antes, suya, true);
  };

  /** Deja ese trazo puesto, en lugar del que hubiera dejado el mismo gesto. */
  const poner = (g: Gesto, trazo: Trazo): void => {
    if (g.lleno) return;
    const { antes, n: suya, obra } = g;
    const falla = (que: 'editor.layerIsLocked' | 'editor.tooManyPoints') => {
      g.lleno = true;
      alAvisar(t(que));
    };
    let sale: readonly [Receta, number] | 'bloqueada' | 'llena';
    if (g.enMascara) {
      let falla: 'bloqueada' | 'llena' | null = null;
      const nueva = conSuelta(antes, suya!, (p) => {
        if (p.bloqueo) falla = 'bloqueada';
        return conParte(p, parte, (q) => {
          const con = enSuMascara(q, trazo, obra.punta);
          if (!con) falla ??= 'llena';
          return con ?? q;
        });
      });
      sale = falla ?? [nueva, suya!];
    } else sale = pintado(antes, suya, obra, trazo, seleccion);
    if (typeof sale === 'string') {
      falla(sale === 'bloqueada' ? 'editor.layerIsLocked' : 'editor.tooManyPoints');
      return;
    }
    const [nueva, cual] = sale;
    // Lo que no son puntos solo puede dejar de valer con lo primero que se deja.
    if (
      puntosDePincel(nueva) > MAX_PUNTOS_PINCEL ||
      (g.suyas.size === 1 && validaReceta(nueva) !== null)
    ) {
      falla('editor.tooManyPoints');
      return;
    }
    g.suyas.add(nueva);
    cambiar(() => nueva, g.clave);
    elegir(cual);
  };

  /** Lo capturado hasta ahora, ya en la receta. */
  const trazado = (g: Gesto): void => {
    const { obra, captura, enMascara } = g;
    const llano = !obra.punta && !obra.trazo.params && (enMascara || obra.capa.tipo !== 'pintura');
    poner(
      g,
      llano
        ? trazoDe(
            captura.puntos().map(deLargos),
            obra.trazo.radio,
            obra.trazo.dureza,
            obra.trazo.borrar ?? false,
          )
        : captura.enTrazo(obra.trazo, [tx!.ow, tx!.oh]),
    );
  };

  /** Lo que se parece a donde se tocó. */
  const rellenar = (g: Gesto, tolerancia: number): void =>
    enCola(async () => {
      const plano = await mirar(loQueMira(g)).catch(() => null);
      if (!plano || enCurso.current !== g || !g.suyas.has(viva.current)) return;
      const z = zonaParecida(plano, g.desde, tolerancia, todas[g.h].unido !== 0);
      alAvisar(z ? '' : t('editor.wandNothing'));
      if (!z) return;
      const puntos: number[] = [];
      for (let i = 0; i < z.puntos!.length; i += 2) {
        const [x, y] = enFoto([z.puntos![i]!, z.puntos![i + 1]!]);
        puntos.push(alAlcance(x), alAlcance(y));
      }
      poner(g, { ...g.obra.trazo, puntos });
    });

  /** El color que se ve ahí. */
  const tomar = ([x, y]: Punto): void =>
    enCola(async () => {
      const plano = await mirar(receta).catch(() => null);
      if (!plano) return;
      const { width: w, height: h, data } = plano;
      const [cx, cy] = [Math.floor(entre(x, [0, 1]) * w), Math.floor(entre(y, [0, 1]) * h)];
      const suma = [0, 0, 0, 0];
      for (let j = Math.max(0, cy - 1); j <= Math.min(h - 1, cy + 1); j += 1) {
        for (let i = Math.max(0, cx - 1); i <= Math.min(w - 1, cx + 1); i += 1) {
          const [o, a] = [4 * (j * w + i), data[4 * (j * w + i) + 3]!];
          for (let c = 0; c < 3; c += 1) suma[c]! += data[o + c]! * a;
          suma[3]! += a;
        }
      }
      const a = suma[3]!;
      if (a > 0) setColor(suma.slice(0, 3).map((v) => redondeado(v / a / 255)) as unknown as Color);
    });

  /** Con Mayús, de lado o de arriba abajo desde donde se pulsó. */
  const enSuEje = (g: Gesto, p: Punto, mayus: boolean): Punto | null => {
    if (!mayus) [g.recta, g.eje] = [false, null];
    if (!mayus || g.recta) return p;
    const eje = (g.eje ??= { de: g.ultimo, cual: null });
    if (eje.cual === null) {
      const { ancho, alto } = cajaEnMesa(caja.current!);
      const [dx, dy] = [Math.abs(p[0] - eje.de[0]) * ancho, Math.abs(p[1] - eje.de[1]) * alto];
      if (Math.max(dx, dy) < SIN_RUMBO) return null;
      eje.cual = dx > dy ? 0 : 1;
    }
    return eje.cual === 0 ? [p[0], eje.de[1]] : [eje.de[0], p[1]];
  };

  const mover = (g: Gesto, e: PointerEvent, p: Punto): void => {
    g.ultimo = p;
    const [x, y] = enLargos(enFoto(p));
    g.captura.mover({ x, y, t: e.timeStamp / 1000, canales: canalesDelPuntero(e) });
  };

  const arrastre = usePointerDrag<Gesto>({
    onMove: ({ data: g, dxRaw, dyRaw }, e) => {
      if (enCurso.current !== g || !tx) return;
      const p = enMarco(e);
      switch (g.que) {
        case 'color':
          tomar(p);
          return;
        case 'pincel':
          setRadio(redondeado(entre(g.radio * Math.exp(dxRaw / 150), RADIOS)));
          setDureza(redondeado(entre(g.dureza - dyRaw / 200, [0, 1])));
          return;
        case 'toque':
          if (Math.abs(dxRaw) > SIN_RUMBO) {
            const v = entre(todas[g.h].tolerancia! + dxRaw / 400, [0, 0.6]);
            rellenar(g, Math.round(100 * v) / 100);
          }
          return;
        default: {
          // Entre dos fotogramas la mano ha pasado por más sitios.
          const todos = e.getCoalescedEvents?.() ?? [];
          for (const uno of todos.length > 0 ? todos : [e]) {
            const donde = enSuEje(g, pegar(uno, enMarco(uno)), e.shiftKey);
            if (donde) mover(g, uno, donde);
          }
          trazado(g);
          if (todas[g.h].estabiliza === ESTABILIZADORES.cuerda) {
            setCuerda([p, aMarco(tx, ...deLargos(g.captura.quieto!))]);
          }
        }
      }
    },
    onEnd: (g) => {
      setCuerda(null);
      if (enCurso.current !== g) return;
      g.soltado = true;
      // Lo de un toque puede estar todavía mirándose.
      if (g.que !== 'toque') enCurso.current = null;
      if (g.que !== 'trazo') return;
      g.captura.acabar();
      trazado(g);
      const fin = g.captura.puntos().at(-1);
      if (fin) acabado.current = { h: g.h, donde: deLargos(fin) };
    },
    onCancel: () => void anular(),
  });

  /** Lo que hubiera empezado no cuenta. ¿Había algo? */
  const anular = (): boolean => {
    const g = enCurso.current;
    enCurso.current = null;
    setCuerda(null);
    if (!g || g.soltado) return false;
    if (g.suyas.size > 1) {
      cambiar(() => g.antes, g.clave);
      elegir(g.n);
    }
    return true;
  };

  const pulsar = (h: DePintar, e: PointerEvent, p: Punto): void => {
    // Sin una máscara en la que seguir, no hay nada que borrar.
    if (h === 'pincel' && borrar && !conSuMascara) return;
    const op = todas[h];
    const pixeles = h === 'pintar' && op.modo === PINTAR.pixeles;
    const toque = esDeUnToque(h, op);
    const conPunta = usoDe(h, op).punta;
    const que =
      e.altKey && (e.ctrlKey || e.metaKey) && conPunta
        ? 'pincel'
        : e.altKey && usoDe(h, op).color && !pixeles
          ? 'color'
          : toque
            ? 'toque'
            : 'trazo';
    const obra =
      h === 'pincel'
        ? obraDeAjuste(ajuste(), op, puesto(h), borrar)
        : obraDe(h, op, puesto(h), e.altKey);
    const desde = acabado.current;
    const recta = que === 'trazo' && e.shiftKey && desde?.h === h;
    const [modo, largo] = recta ? [ESTABILIZADORES.ninguno, 0] : estabilizadorDe(op);
    gestos += 1;
    const g: Gesto = {
      que,
      h,
      clave: `pintura${gestos}`,
      antes: receta,
      n,
      obra,
      enMascara: h === 'pincel' && conSuMascara,
      captura: new Captura(modo, largo, radio, canalesDe(obra.punta)),
      desde: p,
      ultimo: p,
      recta,
      eje: null,
      suyas: new Set([receta]),
      soltado: false,
      lleno: false,
      radio,
      dureza,
    };
    enCurso.current = g;
    if (que === 'trazo') {
      if (recta) {
        const [x, y] = enLargos(desde.donde);
        const canales = canalesDelPuntero(e);
        g.captura.mover({ x, y, t: e.timeStamp / 1000 - 0.25, canales });
      }
      mover(g, e, p);
      trazado(g);
    } else if (que === 'toque') rellenar(g, op.tolerancia!);
    else if (que === 'color') tomar(p);
    arrastre.iniciarArrastre(e, g);
  };

  /**
   * Una cifra es la opacidad de diez en diez, y dos seguidas, la justa; con Mayús, lo mismo del
   * flujo.
   */
  const cifra = (h: DePintar, c: number, mayus: boolean): boolean => {
    const que = mayus ? 'flujo' : 'opacidad';
    const suyos = usoDe(h, todas[h]).grupos.flatMap((g) => g.mandos);
    if (!suyos.some((m) => 'p' in m && m.p === que)) return false;
    con(h, { [que]: valorDeCifra(cifras.current, `${h}${que}`, c) });
    return true;
  };

  return {
    todas,
    con,
    cogidos,
    /** El que está puesto, como está: con el tamaño y lo demás que se le haya cambiado. */
    deAhora: (h: DePintar): Omit<PincelConNombre, 'nombre'> => ({
      radio,
      dureza,
      punta: comoEsta(cogidos[h].punta, todas[h]),
      mezcla: mezclaDe(todas[h]),
      con: cogidos[h].con,
    }),
    /** Pone un pincel, con el tamaño y lo demás que lleve. */
    coger: (h: DePintar, id: string, p: Omit<PincelConNombre, 'nombre'>) => {
      setCogidos((x) => ({ ...x, [h]: { id, punta: p.punta, con: p.con } }));
      setRadio(p.radio);
      setDureza(p.dureza);
      con(h, { ...alCogerlo(p.punta), mezcla: sitioDeMezcla(p.mezcla) });
    },
    /**
     * Lo seleccionado, como imagen: de la capa elegida o, sin ninguna, de lo que se ve. `null` si no
     * hay nada que coger.
     */
    deLoSeleccionado: async (): Promise<Plano | null> => {
      if (!fuente || !seleccion) return null;
      const de = n === null ? receta : aislada(receta, n);
      return recorteEnNucleo(fuente, de, comoMascara(seleccion), LADO_DE_FORMA);
    },
    otro,
    setOtro,
    alReves: () => {
      setColor(otro);
      setOtro(color);
    },
    /** A lo que vuelve el pincel de deshacer; sin decir cuál, a lo de ahora. */
    fijar: (cual?: Fijada) => {
      historial.fijar(cual);
      for (const h of DE_PINTAR) conOpciones(h, { antes: ANTES.fijada });
    },
    girar: (h: DePintar, grados: number) =>
      con(h, { giro: Math.round(enVuelta(todas[h].giro! + grados)) }),
    cifra,
    cuerda,
    pulsar,
    anular,
    gestos: arrastre,
  };
}
export type PinturaViva = ReturnType<typeof usePintura>;

/** Lo que vale lo escrito con las cifras, que se recuerda de una a otra. */
export function valorDeCifra(
  antes: { v: number; cuando: number; que: string },
  que: string,
  c: number,
  ahora = performance.now(),
): number {
  const sigue = antes.que === que && ahora - antes.cuando < SEGUIDAS;
  const v = sigue ? 10 * antes.v + c : c;
  // Con dos, lo que venga es otro número.
  Object.assign(antes, { v: c, cuando: sigue ? -Infinity : ahora, que });
  if (sigue) return v === 0 ? 0.01 : v / 100;
  return c === 0 ? 1 : c / 10;
}
