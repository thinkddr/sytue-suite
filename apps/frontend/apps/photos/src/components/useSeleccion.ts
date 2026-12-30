/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las herramientas de seleccionar: marco, lazo, varita, pincel y objeto. Traducen el puntero a
 * una máscara, y se la dan al historial; qué es una selección se cuenta en `editor/seleccion.ts`.
 *
 * Al pulsar, Mayús suma, Alt resta y las dos se quedan con lo que cogen ambas. Ya arrastrando,
 * Mayús hace el marco cuadrado y Alt lo abre desde su centro.
 */
import type { RefObject } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { usePointerDrag, useUltimo } from '@sytue/ui';
import type { Brocha, FormaDeMarco, Lazo, VistaDeSeleccion } from '../editor/catalogo-seleccion.js';
import type { Fuente } from '../editor/geometria.js';
import { colorEn } from '../editor/geometria.js';
import { coberturaDe } from '../editor/motor.js';
import {
  contornoEnNucleo,
  deUnaEnUna,
  imanEnNucleo,
  objetoEnNucleo,
  pasadaEnNucleo,
  sujetoEnNucleo,
  type Cobertura,
} from '../editor/nucleo.js';
import { figuraEntre, redondeado, trazoDe, zonaDe, type Punto } from '../editor/pincelada.js';
import type { Plano } from '../editor/plano.js';
import type { Mascara, Receta, Trazo } from '../editor/receta.js';
import {
  cabeSeleccion,
  esToda,
  junta,
  movida,
  retocada,
  type ModoDeSeleccion,
  type Seleccionado,
} from '../editor/seleccion.js';
import { aFoto, aMarco, largoEnElMarco, type Transformacion } from '../editor/transformacion.js';
import { zonaParecida } from '../editor/varita.js';
import type { T } from '../i18n/index.js';
import { cajaEnMesa, enLaFoto } from '../lib/puntero.js';
import type { HistorialVivo } from './useHistorial.js';
import type { AyudasVivas } from './useAyudas.js';

export const SELECCIONAN = ['marco', 'lazo', 'varita', 'brocha', 'objeto'] as const;
export type DeSeleccionar = (typeof SELECCIONAN)[number];

const DE_PARTIDA = {
  modo: 'nueva' as ModoDeSeleccion,
  forma: 'rectangulo' as FormaDeMarco,
  cuadrada: false,
  centrada: false,
  lazo: 'libre' as Lazo,
  brocha: 'seleccionar' as Brocha,
  /** El pincel se para en los bordes de lo que hay en la foto. */
  bordes: true,
  tolerancia: 0.12,
  /** La varita coge solo lo que está junto. */
  unida: true,
  modelo: 0,
  /** Lo que se difumina el borde de lo que se selecciona. */
  difuminado: 0,
};
export type OpcionesDeSeleccion = typeof DE_PARTIDA;

interface Gesto {
  que: DeSeleccionar | 'mover';
  /** Dónde se pulsó, en fracciones del marco. */
  desde: Punto;
  /** En fracciones de la foto de partida. */
  puntos: Punto[];
  modo: ModoDeSeleccion;
  /** Las teclas que ya estaban pulsadas: dicen cómo se junta, y no la forma. */
  mayus: boolean;
  alt: boolean;
  antes: Seleccionado;
  clave: string;
  movido: boolean;
}

/** Un lazo que se hace a golpes, todavía sin cerrar. Los puntos, en fracciones de la foto. */
export interface LazoAbierto {
  camino: readonly Punto[];
  /** Cuánto medía el camino en cada golpe, para poder quitar el último. */
  golpes: readonly number[];
  /** Por donde iría hasta el puntero. */
  hasta: readonly Punto[];
  modo: ModoDeSeleccion;
}

/** Lo que mide el lado largo de lo que se mira para saber qué coge. */
const LADO = 1024;
/** Un toque así de cerca del primero cierra el lazo, y uno así de cerca del último también. */
const CERCA = 9;

const parejas = (v: readonly number[]): Punto[] =>
  Array.from({ length: v.length / 2 }, (_, i) => [v[2 * i]!, v[2 * i + 1]!]);

let gestos = 0;

export function useSeleccion({
  t,
  h,
  caja,
  tx,
  fuente,
  foto,
  radio,
  dureza,
  ayudas,
  alAvisar,
}: {
  t: T;
  h: HistorialVivo;
  caja: RefObject<HTMLElement | null>;
  tx: Transformacion | null;
  fuente: Fuente | null;
  /** La foto de partida, reducida. */
  foto: () => Plano | null;
  radio: number;
  dureza: number;
  /** A qué se pega el marco. */
  ayudas: AyudasVivas;
  alAvisar: (mensaje: string) => void;
}) {
  const { receta, seleccion, seleccionar } = h;
  const [op, setOp] = useState(DE_PARTIDA);
  const [vista, setVista] = useState<VistaDeSeleccion>('hormigas');
  /** Se está llevando a otro sitio, con sus asas. */
  const [moviendo, setMoviendo] = useState(false);
  /** Lo que se está rodeando o pintando, en fracciones de la foto. */
  const [trazo, setTrazo] = useState<readonly Punto[] | null>(null);
  const [abierto, verAbierto] = useState<LazoAbierto | null>(null);
  // De los golpes se encarga una cola: el siguiente parte de lo que dejó el anterior, y no de lo
  // último que se pintó.
  const lazo = useRef<LazoAbierto | null>(null);
  const conLazo = (como: (l: LazoAbierto | null) => LazoAbierto | null) => {
    lazo.current = como(lazo.current);
    verAbierto(lazo.current);
  };
  const [ocupada, setOcupada] = useState(false);
  const [cobertura, setCobertura] = useState<Cobertura | null>(null);
  const [enCola] = useState(deUnaEnUna);
  const [porElBorde] = useState(deUnaEnUna);
  const vivo = useUltimo(seleccion);
  const enCurso = useRef<Gesto | null>(null);
  const ultima = useRef<Seleccionado>(undefined);
  if (seleccion) ultima.current = seleccion;
  const anulado = useRef(false);
  const golpes = useRef(Promise.resolve());

  const enMarco = (e: { clientX: number; clientY: number }): Punto => enLaFoto(caja.current!, e);
  const enFoto = (p: Punto): Punto => aFoto(tx!, ...p);
  /** A cuántos píxeles de la pantalla están dos puntos de la foto. */
  const separados = (a: Punto, b: Punto): number => {
    const { ancho, alto } = cajaEnMesa(caja.current!);
    const [p, q] = [aMarco(tx!, ...a), aMarco(tx!, ...b)];
    return Math.hypot((p[0] - q[0]) * ancho, (p[1] - q[1]) * alto);
  };

  // Lo que coge, para enseñarlo y para saber si se pulsa dentro.
  useEffect(() => {
    if (!fuente || !seleccion) {
      setCobertura(null);
      return;
    }
    if (esToda(seleccion)) {
      const { width, height } = fuente;
      setCobertura({ width, height, data: new Uint8Array(width * height).fill(255) });
      return;
    }
    let sigue = true;
    const turno = requestAnimationFrame(() =>
      enCola(async () => {
        const coge = await coberturaDe(fuente, receta, seleccion, LADO).catch(() => {
          alAvisar(t('editor.selFailed'));
          return null;
        });
        if (sigue) setCobertura(coge);
      }),
    );
    return () => {
      sigue = false;
      cancelAnimationFrame(turno);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- de la receta solo cuenta la geometría, y va en la fuente
  }, [fuente, seleccion]);

  const zona = (x: Trazo): Mascara => ({ tipo: 'pincel', trazos: [x] });
  /** Con el borde difuminado, si se ha pedido. */
  const suave = (k: Mascara): Mascara =>
    op.difuminado > 0
      ? {
          ...k,
          params: {
            ...k.params,
            [k.tipo === 'pincel' ? 'difuminado' : 'suavizado']: op.difuminado,
          },
        }
      : k;
  /** La línea que da el núcleo, que va en fracciones del marco. */
  const deLinea = (linea: readonly number[]): Mascara | null => {
    const puntos = parejas(linea).flatMap((p) =>
      enFoto(p).map((v) => redondeado(Math.min(1.5, Math.max(-0.5, v)))),
    );
    return puntos.length < 6 ? null : zona({ radio: 0, dureza: 0, puntos });
  };
  /** Rodeada por su contorno: pierde lo que cogía a medias, y a cambio cabe en cualquier sitio. */
  const aplanada = async (k: Mascara): Promise<Mascara | null> =>
    deLinea(await contornoEnNucleo(fuente!, receta, k));

  /** Lo que pide algo al núcleo: mientras, ocupada, y si falla se dice. */
  const pidiendo = async (que: () => Promise<void>): Promise<void> => {
    setOcupada(true);
    alAvisar(t('editor.selWorking'));
    try {
      await que();
      alAvisar('');
    } catch {
      alAvisar(t('editor.selFailed'));
    } finally {
      setOcupada(false);
    }
  };
  /** La deja seleccionada, por su contorno si ya no cabe de otra manera. */
  const dejar = (k: Seleccionado, clave?: string): void => {
    if (cabeSeleccion(k)) seleccionar(k, clave);
    else
      void pidiendo(async () => {
        seleccionar((await aplanada(k!)) ?? undefined, clave);
      });
  };
  const poner = (nueva: Mascara, modo: ModoDeSeleccion = op.modo) =>
    dejar(junta(vivo.current, nueva, modo));
  /** Lo que el núcleo rodee en la foto. */
  const rodear = (
    que: (f: Fuente, r: Receta) => Promise<number[]>,
    modo: ModoDeSeleccion = op.modo,
  ): void => {
    if (!fuente) return;
    const antes = vivo.current;
    let nada = false;
    void pidiendo(async () => {
      const k = deLinea(await que(fuente, receta));
      nada = !k;
      // Si mientras tanto se ha seleccionado otra cosa, llega tarde para ponerse en su lugar.
      if (k && (modo !== 'nueva' || vivo.current === antes)) poner(suave(k), modo);
    }).then(() => {
      if (nada) alAvisar(t('editor.wandNothing'));
    });
  };

  const terminarLazo = async (): Promise<void> => {
    await golpes.current;
    const l = lazo.current;
    if (!l) return;
    conLazo(() => null);
    let camino = l.camino;
    if (op.lazo === 'magnetico' && camino.length > 1) {
      camino = [...camino, ...(await porBorde(camino.at(-1)!, camino[0]!))];
    }
    const z = zonaDe(camino, false, op.lazo === 'poligonal' ? 0.0001 : 0.0015);
    if (z) poner(suave(zona(z)), l.modo);
  };
  /** El camino por los bordes entre dos puntos; recto, si no se puede. */
  const porBorde = async (de: Punto, a: Punto): Promise<Punto[]> => {
    const camino = [...aMarco(tx!, ...de), ...aMarco(tx!, ...a)];
    const va = await imanEnNucleo(fuente!, receta, camino).catch(() => {
      alAvisar(t('editor.selFailed'));
      return [];
    });
    return va.length > 0 ? parejas(va).map(enFoto) : [a];
  };
  const golpe = (p: Punto, modo: ModoDeSeleccion): void => {
    const l = lazo.current;
    if (!l) {
      conLazo(() => ({ camino: [p], golpes: [1], hasta: [], modo }));
      return;
    }
    const [primero, ultimo] = [l.camino[0]!, l.camino.at(-1)!];
    if (separados(p, ultimo) < CERCA || (l.golpes.length > 2 && separados(p, primero) < CERCA)) {
      void terminarLazo();
      return;
    }
    golpes.current = golpes.current.then(async () => {
      const de = lazo.current?.camino.at(-1) ?? ultimo;
      const va = op.lazo === 'magnetico' ? await porBorde(de, p) : [p];
      conLazo((x) => {
        if (!x) return x;
        const camino = [...x.camino, ...va];
        return { ...x, camino, golpes: [...x.golpes, camino.length], hasta: [] };
      });
    });
  };
  /** Por dónde iría el lazo hasta el puntero. */
  const alPasar = (e: PointerEvent): void => {
    if (!abierto || !tx || e.pointerType === 'touch') return;
    const p = enFoto(enMarco(e));
    if (op.lazo === 'magnetico') {
      const de = abierto.camino.at(-1)!;
      porElBorde(async () => {
        const va = await porBorde(de, p);
        conLazo((x) => (x?.camino.at(-1) === de ? { ...x, hasta: va } : x));
      });
    } else conLazo((x) => x && { ...x, hasta: [p] });
  };

  /** Lo que se parece a donde se pulsó. */
  const probar = ({ desde, antes, modo, clave }: Gesto, tolerancia: number): void => {
    const base = foto();
    if (!base || !fuente) return;
    let k: Mascara | null;
    if (op.unida) {
      const z = zonaParecida(base, enFoto(desde), tolerancia, true);
      k = z && zona(z);
    } else {
      const [r, g, b] = colorEn(fuente, desde).map(redondeado) as [number, number, number];
      k = { tipo: 'muestra', params: { r, g, b, modelo: op.modelo, tolerancia, suavidad: 0 } };
    }
    alAvisar(k ? '' : t('editor.wandNothing'));
    if (k) dejar(junta(antes, suave(k), modo), clave);
  };

  const marcoEntre = ([x0, y0]: Punto, [x, y]: Punto, cuadrada: boolean, centrada: boolean) => {
    let [dx, dy] = [x - x0, y - y0];
    /** De lado a lado, y al menos de un píxel de grueso. */
    const banda = (v: number, d: number, n: number): Punto => {
      const [a, b] = [Math.floor(Math.min(v, v + d) * n), Math.ceil(Math.max(v, v + d) * n)];
      return [a / n, Math.max(a + 1, b) / n];
    };
    if (op.forma === 'fila') {
      const [a, b] = banda(y0, dy, tx!.h);
      return figuraEntre([0, a], [1, b], false);
    }
    if (op.forma === 'columna') {
      const [a, b] = banda(x0, dx, tx!.w);
      return figuraEntre([a, 0], [b, 1], false);
    }
    if (cuadrada) {
      const lado = Math.max(Math.abs(dx) * tx!.w, Math.abs(dy) * tx!.h);
      [dx, dy] = [((dx < 0 ? -1 : 1) * lado) / tx!.w, ((dy < 0 ? -1 : 1) * lado) / tx!.h];
    }
    return figuraEntre(
      centrada ? [x0 - dx, y0 - dy] : [x0, y0],
      [x0 + dx, y0 + dy],
      op.forma === 'elipse',
    );
  };

  const arrastre = usePointerDrag<Gesto>({
    onMove: ({ data, dxRaw, dyRaw }, e) => {
      if (anulado.current || !tx) return;
      data.movido ||= Math.hypot(dxRaw, dyRaw) > 2;
      if (!data.movido) return;
      const p = enMarco(e);
      const donde = enFoto(p);
      switch (data.que) {
        case 'mover': {
          const de = enFoto(data.desde);
          const d: Punto = [donde[0] - de[0], donde[1] - de[1]];
          seleccionar(movida(data.antes!, d, [tx.ow, tx.oh]), data.clave);
          return;
        }
        case 'varita': {
          const tolerancia = Math.round(
            100 * Math.min(0.6, Math.max(0.01, op.tolerancia + dxRaw / 400)),
          );
          probar(data, tolerancia / 100);
          return;
        }
        case 'marco':
          data.puntos = marcoEntre(
            data.desde,
            ayudas.punto({ altKey: e.altKey && !data.alt }, p),
            op.cuadrada || (e.shiftKey && !data.mayus),
            op.centrada || (e.altKey && !data.alt),
          ).map(enFoto);
          break;
        case 'objeto':
          data.puntos = figuraEntre(data.desde, p, false).map(enFoto);
          break;
        default:
          data.puntos.push(donde);
      }
      setTrazo([...data.puntos]);
    },
    onEnd: (data) => {
      setTrazo(null);
      enCurso.current = null;
      if (anulado.current) return;
      const { que, modo, puntos } = data;
      if (que === 'brocha') pintada(data);
      else if (que === 'varita') return;
      // Un toque sin arrastrar es soltar lo que había.
      else if (!data.movido) {
        if (modo === 'nueva') seleccionar(undefined);
      } else if (que === 'objeto') {
        const caja_ = [puntos[0]!, puntos[2]!].flatMap((p) => aMarco(tx!, ...p));
        rodear((f, r) => objetoEnNucleo(f, r, caja_), modo);
      } else if (que !== 'mover') {
        const z = zonaDe(puntos, false, que === 'marco' ? 0.0001 : undefined);
        if (z) poner(suave(zona(z)), modo);
      }
    },
    onCancel: () => setTrazo(null),
  });

  /** Una pasada del pincel: coge lo que hay debajo, hasta donde cambia, o repasa el borde. */
  const pintada = ({ puntos, modo, antes }: Gesto): void => {
    const de = zona(trazoDe(puntos, radio, dureza, false));
    if (op.brocha !== 'seleccionar') {
      dejar(retocada(antes, de, op.brocha));
      return;
    }
    // Cada pasada suma: pintar en dos veces no es empezar otra vez.
    const como = modo === 'nueva' ? 'sumar' : modo;
    if (!op.bordes) {
      poner(suave(de), como);
      return;
    }
    const camino = de.trazos![0]!.puntos!;
    const enElMarco = parejas(camino).flatMap((p) => aMarco(tx!, ...p));
    const radioAhi = radio * Math.min(...largoEnElMarco(tx!));
    rodear((f, r) => pasadaEnNucleo(f, r, enElMarco, radioAhi), como);
  };

  /** ¿Se pulsa dentro de lo que ya está cogido? */
  const dentro = ([x, y]: Punto): boolean => {
    if (!cobertura) return false;
    const { width: w, height: alto, data } = cobertura;
    return (
      data[Math.min(alto - 1, Math.floor(y * alto)) * w + Math.min(w - 1, Math.floor(x * w))]! > 127
    );
  };

  const pulsar = (que: DeSeleccionar, e: PointerEvent, p: Punto): void => {
    anulado.current = false;
    const modo: ModoDeSeleccion =
      e.shiftKey && e.altKey ? 'cortar' : e.shiftKey ? 'sumar' : e.altKey ? 'restar' : op.modo;
    const donde = enFoto(p);
    if (que === 'lazo' && op.lazo !== 'libre') {
      golpe(donde, modo);
      return;
    }
    gestos += 1;
    const gesto: Gesto = {
      que:
        (que === 'marco' || que === 'lazo') && modo === 'nueva' && seleccion && dentro(p)
          ? 'mover'
          : que,
      desde: p,
      puntos: [donde],
      modo,
      mayus: e.shiftKey,
      alt: e.altKey,
      antes: seleccion,
      clave: `seleccion${gestos}`,
      movido: false,
    };
    if (gesto.que === 'marco') gesto.desde = ayudas.punto({ altKey: false }, p);
    enCurso.current = gesto;
    if (que === 'varita') probar(gesto, op.tolerancia);
    if (que === 'brocha') setTrazo([donde]);
    arrastre.iniciarArrastre(e, gesto);
  };

  return {
    seleccion,
    op,
    con: (nuevas: Partial<OpcionesDeSeleccion>) => {
      conLazo(() => null);
      setOp((x) => ({ ...x, ...nuevas }));
    },
    vista,
    setVista,
    moviendo: moviendo && !!seleccion,
    setMoviendo,
    trazo,
    abierto,
    ocupada,
    cobertura,
    poner,
    dejar,
    aplanada,
    pidiendo,
    alSujeto: () => rodear(sujetoEnNucleo),
    sePuedeVolver: !seleccion && !!ultima.current,
    /** La última que hubo. */
    volver: () => {
      if (!seleccion && ultima.current) seleccionar(ultima.current);
    },
    pulsar,
    /** Suelta el lazo a medias; `false` si no lo había. */
    soltarLazo: (): boolean => {
      conLazo(() => null);
      return abierto !== null;
    },
    terminarLazo: (): boolean => {
      if (abierto) void terminarLazo();
      return abierto !== null;
    },
    quitarGolpe: (): boolean => {
      conLazo((x) => {
        if (!x || x.golpes.length < 2) return null;
        const quedan = x.golpes.slice(0, -1);
        return { ...x, golpes: quedan, camino: x.camino.slice(0, quedan.at(-1)), hasta: [] };
      });
      return abierto !== null;
    },
    anular: () => {
      anulado.current = true;
      setTrazo(null);
      const g = enCurso.current;
      if (g?.movido || g?.que === 'varita') seleccionar(g.antes, g.clave);
    },
    gestos: {
      onPointerMove: (e: PointerEvent) => {
        alPasar(e);
        arrastre.onPointerMove(e);
      },
      onPointerUp: arrastre.onPointerUp,
      onPointerCancel: arrastre.onPointerCancel,
      onLostPointerCapture: arrastre.onLostPointerCapture,
    },
  };
}
export type SeleccionViva = ReturnType<typeof useSeleccion>;
