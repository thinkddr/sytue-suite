/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las CAPAS de la receta: luz, color, efectos, filtros y lo que se pone encima.
 *
 * LAS FÓRMULAS SON EL CONTRATO. Están dos veces, aquí y en `render/capas.go`, que es lo que
 * exporta el original: lo que cambie en una cambia en la otra, y los casos de
 * `apps/nucleo/photos/render/testdata/pixeles.json` lo comprueban píxel a píxel. Todo en
 * 0..1 y se recorta al final, no entre pasos: recortar entre pasos destruye lo que el
 * siguiente todavía podía recuperar.
 */
import {
  a8,
  aLuminancia,
  aTSL,
  clamp01,
  deTSL,
  distanciaDeTono,
  escalar,
  luminancia,
  matiz,
  mezclaDe,
  recortar,
  ruidoEn,
  saturar,
  suave,
  sumarA,
  type RGB,
} from './color.js';
import { encimaDe } from './encima.js';
import {
  contornos,
  deformar,
  enfocarLejos,
  girarOAcercar,
  rampaDe,
  repujar,
  tablaDeColor,
  tintaDe,
} from './filtros.js';
import { mascaraDe, type Alfa } from './mascaras.js';
import { arrastrar, copiaDe, desenfocar, pixelar, type Plano } from './plano.js';
import { esCapa, opacidadDe, type Paso, type Receta } from './receta.js';
import { enTamanyo, transformacionDe, type Transformacion } from './transformacion.js';

/**
 * Cambia un píxel en su sitio. `b` es el mismo píxel de la foto de alrededor (desenfocada,
 * pixelada), si el paso la mira.
 */
type Operacion = (c: RGB, b: RGB, x: number, y: number) => void;

interface Capa {
  hacer: Operacion;
  /**
   * La foto que mira, si mira alguna. Con ella empieza una pasada nueva: los pasos de antes
   * tienen que estar ya hechos en TODOS los píxeles.
   */
  alrededor: ((p: Plano) => Plano) | null;
  donde: Alfa | null;
  mezcla: ((a: RGB, b: RGB) => void) | null;
}

/**
 * Pinta las capas sobre `marco`, que es la foto ya retocada, recortada y girada, y puede ser
 * una copia reducida; `ow` y `oh`, el tamaño de la foto de partida. Sin capas que pintar
 * devuelve el mismo marco.
 */
export function pintarCapas(marco: Plano, r: Receta, ow: number, oh: number): Plano {
  const pasos = r.pasos.filter((p) => esCapa(p) && !p.oculto && opacidadDe(p) > 0);
  if (pasos.length === 0) return marco;
  const t = enTamanyo(transformacionDe(ow, oh, r), marco.width);
  let capas = pasos.map((p) => capaDe(p, t, marco.width, marco.height));
  const dst = copiaDe(marco);
  while (capas.length > 0) {
    const siguiente = capas.findIndex((k, i) => i > 0 && k.alrededor);
    const estas = siguiente < 0 ? capas : capas.slice(0, siguiente);
    pasada(dst, estas[0]!.alrededor?.(dst) ?? null, estas);
    capas = siguiente < 0 ? [] : capas.slice(siguiente);
  }
  return dst;
}

function pasada({ width: w, height: h, data }: Plano, cerca: Plano | null, capas: Capa[]): void {
  const c: RGB = [0, 0, 0];
  const b: RGB = [0, 0, 0];
  const n: RGB = [0, 0, 0];
  let o = 0;
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1, o += 4) {
      c[0] = data[o]! / 255;
      c[1] = data[o + 1]! / 255;
      c[2] = data[o + 2]! / 255;
      if (cerca) {
        b[0] = cerca.data[o]! / 255;
        b[1] = cerca.data[o + 1]! / 255;
        b[2] = cerca.data[o + 2]! / 255;
      }
      for (const k of capas) {
        const a = k.donde ? k.donde(c, x, y) : 1;
        if (a <= 0) continue;
        if (a >= 1 && !k.mezcla) {
          k.hacer(c, b, x, y);
          continue;
        }
        n[0] = c[0];
        n[1] = c[1];
        n[2] = c[2];
        k.hacer(n, b, x, y);
        if (k.mezcla) {
          recortar(c);
          recortar(n);
          k.mezcla(c, n);
        }
        c[0] += (n[0] - c[0]) * a;
        c[1] += (n[1] - c[1]) * a;
        c[2] += (n[2] - c[2]) * a;
      }
      data[o] = a8(c[0]);
      data[o + 1] = a8(c[1]);
      data[o + 2] = a8(c[2]);
    }
  }
}

function capaDe(p: Paso, t: Transformacion, w: number, h: number): Capa {
  const [hacer, alrededor] = operacionDe(p, t, w, h);
  const op = opacidadDe(p);
  const mascara = p.mascara ? mascaraDe(p.mascara, t) : null;
  const encima = coberturaDe(p, w, h);
  const cobertura = encima?.donde;
  const una = mascara ?? cobertura;
  let donde: Alfa | null = null;
  if (mascara && cobertura) donde = (c, x, y) => mascara(c, x, y) * cobertura(c, x, y) * op;
  else if (una) donde = (c, x, y) => una(c, x, y) * op;
  else if (op !== 1) donde = () => op;
  return {
    hacer: encima?.pinta ?? hacer,
    alrededor: alrededor ?? null,
    donde,
    mezcla: mezclaDe(p.mezcla),
  };
}

/** Lo que ocupa una capa que se pone encima, y su color si no es uno solo. */
function coberturaDe(p: Paso, w: number, h: number): { donde: Alfa; pinta?: Operacion } | null {
  if (p.tipo === 'forma' || p.tipo === 'texto') return encimaDe(p, w, h);
  if (p.tipo !== 'rampa') return null;
  const q = p.params!;
  const en = rampaDe(q, w, h);
  return { donde: (_, x, y) => q.o0! + (q.o1! - q.o0!) * en(x, y) };
}

/** Los que miran alrededor sin radio propio, en fracción del lado largo. */
const RADIO = {
  claridad: 0.02,
  textura: 0.003,
  neblina: 0.02,
  ruido: 0.0012,
  halos: 0.003,
} as const;

/** LA TABLA de fórmulas. */
function operacionDe(
  p: Paso,
  t: Transformacion,
  w: number,
  h: number,
): [Operacion, ((m: Plano) => Plano)?] {
  const q = p.params ?? {};
  const v = q.valor ?? 0;
  const largo = t.largo * t.escalaMarco;
  const gauss = (sigma: number) => (m: Plano) => desenfocar(m, sigma);
  switch (p.tipo) {
    case 'exposicion': {
      const k = 2 ** v;
      return [(c) => escalar(c, k)];
    }
    case 'contraste':
      return [
        (c) => {
          c[0] = (c[0] - 0.5) * (1 + v) + 0.5;
          c[1] = (c[1] - 0.5) * (1 + v) + 0.5;
          c[2] = (c[2] - 0.5) * (1 + v) + 0.5;
        },
      ];
    case 'saturacion':
      return [(c) => saturar(c, 1 + v)];
    case 'temperatura':
      return [
        (c) => {
          c[0] *= 1 + 0.15 * v;
          c[2] *= 1 - 0.15 * v;
        },
      ];
    case 'tinte':
      return [
        (c) => {
          c[0] *= 1 + 0.075 * v;
          c[1] *= 1 - 0.15 * v;
          c[2] *= 1 + 0.075 * v;
        },
      ];
    case 'intensidad':
      return [
        (c) => {
          const s = clamp01(Math.max(c[0], c[1], c[2]) - Math.min(c[0], c[1], c[2]));
          saturar(c, 1 + v * (1 - s));
        },
      ];
    case 'sombras': {
      const g = 2 ** -v;
      return [
        (c) => {
          const l = clamp01(luminancia(c));
          aLuminancia(c, l, l + (l ** g - l) * (1 - l));
        },
      ];
    }
    case 'luces': {
      const g = 2 ** v;
      return [
        (c) => {
          const l = clamp01(luminancia(c));
          aLuminancia(c, l, l - ((1 - l) ** g - (1 - l)) * l);
        },
      ];
    }
    case 'blancos': {
      const k = 1 / (1 - 0.25 * v);
      return [(c) => escalar(c, k)];
    }
    case 'negros':
      return [
        (c) => {
          sumarA(c, 0.15 * v);
          escalar(c, 1 / (1 + 0.15 * v));
        },
      ];

    case 'niveles': {
      const rango = Math.max(q.blanco! - q.negro!, 1e-4);
      const g = 1 / q.gamma!;
      const salida = q.salidablanco! - q.salidanegro!;
      const f = (x: number) => q.salidanegro! + clamp01((x - q.negro!) / rango) ** g * salida;
      return [porCanal(q.canal!, f)];
    }
    case 'curvas': {
      const tabla = tablaDeCurva(p.puntos ?? [0, 0, 1, 1]);
      const n = tabla.length - 1;
      return [
        porCanal(q.canal!, (x) => {
          const z = clamp01(x) * n;
          const k = Math.min(Math.floor(z), n - 1);
          return tabla[k]! + (tabla[k + 1]! - tabla[k]!) * (z - k);
        }),
      ];
    }
    case 'tsl':
      return [
        (c) => {
          recortar(c);
          const x = aTSL(c[0], c[1], c[2]);
          const k =
            q.banda! > 0
              ? Math.max(0, 1 - distanciaDeTono(x.h, (q.banda! - 1) * 60) / 60) *
                Math.min(1, x.croma * 5)
              : 1;
          if (k <= 0) return;
          const lum = q.luminosidad! * k;
          const l = lum < 0 ? x.l * (1 + lum) : x.l + (1 - x.l) * lum;
          deTSL(c, x.h + q.tono! * k, clamp01(x.s * (1 + q.saturacion! * k)), l);
        },
      ];
    case 'equilibrio':
      return [
        (c) => {
          const l = luminancia(c);
          const z = clamp01(l);
          const k =
            (q.rango === 0 ? (1 - z) * (1 - z) : q.rango === 2 ? z * z : 4 * z * (1 - z)) * 0.3;
          c[0] += q.rojo! * k;
          c[1] += q.verde! * k;
          c[2] += q.azul! * k;
          sumarA(c, l - luminancia(c));
        },
      ];
    case 'byn':
      return [
        (c) => {
          c[0] = q.rojo! * c[0] + q.verde! * c[1] + q.azul! * c[2];
          c[1] = c[0];
          c[2] = c[0];
        },
      ];
    case 'mezclador': {
      const canal = (q.canal! - 1) as 0 | 1 | 2;
      return [
        (c) => {
          c[canal] = q.rojo! * c[0] + q.verde! * c[1] + q.azul! * c[2] + q.constante!;
        },
      ];
    }
    case 'degradado': {
      const d = [
        [q.r0!, q.g0!, q.b0!],
        [q.r1!, q.g1!, q.b1!],
        [q.r2!, q.g2!, q.b2!],
      ] as const;
      return [
        (c) => {
          const l = clamp01(luminancia(c)) * 2;
          const i = l > 1 ? 1 : 0;
          const [a, b] = [d[i], d[i + 1]!];
          c[0] = a[0] + (b[0] - a[0]) * (l - i);
          c[1] = a[1] + (b[1] - a[1]) * (l - i);
          c[2] = a[2] + (b[2] - a[2]) * (l - i);
        },
      ];
    }
    case 'virado': {
      const pivote = 0.5 - 0.4 * q.balance!;
      const sombras = matiz(q.tonosombras!, q.satsombras! * 0.35);
      const luces = matiz(q.tonoluces!, q.satluces! * 0.35);
      return [
        (c) => {
          const l = clamp01(luminancia(c));
          const m = l < pivote ? sombras : luces;
          const k = l < pivote ? 1 - l / pivote : (l - pivote) / (1 - pivote);
          c[0] += m[0] * k;
          c[1] += m[1] * k;
          c[2] += m[2] * k;
        },
      ];
    }
    case 'filtro':
      return [
        (c) => {
          const l = luminancia(c);
          c[0] *= 1 + (q.r! - 1) * q.densidad!;
          c[1] *= 1 + (q.g! - 1) * q.densidad!;
          c[2] *= 1 + (q.b! - 1) * q.densidad!;
          sumarA(c, l - luminancia(c));
        },
      ];
    case 'invertir':
      return [porCanal(0, (x) => 1 - x)];
    case 'posterizar':
      return [
        porCanal(
          0,
          (x) => Math.min(Math.floor(clamp01(x) * q.niveles!), q.niveles! - 1) / (q.niveles! - 1),
        ),
      ];
    case 'umbral':
      return [
        (c) => {
          c[0] = luminancia(c) >= v ? 1 : 0;
          c[1] = c[0];
          c[2] = c[0];
        },
      ];
    case 'vineta':
      return [
        (c, _, x, y) => {
          const dx = ((x + 0.5) / w) * 2 - 1;
          const dy = ((y + 0.5) / h) * 2 - 1;
          const d = Math.sqrt((dx * dx + dy * dy) / 2);
          const k = suave((d - q.radio!) / (q.suavidad! + 0.001)) * v;
          if (k < 0) {
            escalar(c, 1 + k);
            return;
          }
          c[0] += (1 - c[0]) * k;
          c[1] += (1 - c[1]) * k;
          c[2] += (1 - c[2]) * k;
        },
      ];
    case 'grano': {
      const celda = Math.max((largo / 1600) * q.tamanyo!, 1e-6);
      return [
        (c, _, x, y) => {
          const l = clamp01(luminancia(c));
          sumarA(
            c,
            ruidoEn((x + 0.5) / celda, (y + 0.5) / celda) *
              v *
              0.25 *
              (0.3 + 0.7 * 4 * l * (1 - l)),
          );
        },
      ];
    }

    case 'claridad':
      return [
        (c, b) => {
          const l = luminancia(c);
          const z = clamp01(l);
          sumarA(c, v * 0.8 * 4 * z * (1 - z) * (l - luminancia(b)));
        },
        gauss(RADIO.claridad * largo),
      ];
    case 'textura':
      return [
        (c, b) => sumarA(c, v * (luminancia(c) - luminancia(b))),
        gauss(RADIO.textura * largo),
      ];
    case 'neblina':
      return [
        (c, b) => {
          const aire = 0.95;
          const k =
            v > 0
              ? 1 / Math.max(1 - (0.8 * v * Math.min(b[0], b[1], b[2])) / aire, 0.15)
              : 1 + 0.8 * v;
          c[0] = aire + (c[0] - aire) * k;
          c[1] = aire + (c[1] - aire) * k;
          c[2] = aire + (c[2] - aire) * k;
        },
        gauss(RADIO.neblina * largo),
      ];
    case 'ruido':
      return [
        (c, b) => {
          const e =
            Math.max(Math.abs(b[0] - c[0]), Math.abs(b[1] - c[1]), Math.abs(b[2] - c[2])) / 0.12;
          const k = v * Math.exp(-e * e);
          c[0] += (b[0] - c[0]) * k;
          c[1] += (b[1] - c[1]) * k;
          c[2] += (b[2] - c[2]) * k;
        },
        gauss(RADIO.ruido * largo),
      ];
    case 'nitidez':
      return [
        (c, b) => {
          const d = luminancia(c) - luminancia(b);
          sumarA(c, d * q.cantidad! * suave(Math.abs(d) / (q.umbral! * 0.2 + 1e-6)));
        },
        gauss((q.radio! / 2) * largo),
      ];
    case 'desenfoque':
      return [poner, gauss((q.radio! / 2) * largo)];
    case 'movimiento':
      return [poner, (m) => arrastrar(m, q.radio! * 2 * largo, q.angulo!)];
    case 'pasoalto':
      return [
        (c, b) => {
          c[0] += 0.5 - b[0];
          c[1] += 0.5 - b[1];
          c[2] += 0.5 - b[2];
        },
        gauss((q.radio! / 2) * largo),
      ];
    case 'resplandor':
      return [
        (c, b) => {
          const k = suave((luminancia(b) - q.umbral!) / (1 - q.umbral! + 1e-6)) * q.cantidad!;
          c[0] = 1 - (1 - clamp01(c[0])) * (1 - b[0] * k);
          c[1] = 1 - (1 - clamp01(c[1])) * (1 - b[1] * k);
          c[2] = 1 - (1 - clamp01(c[2])) * (1 - b[2] * k);
        },
        gauss((q.radio! / 2) * largo),
      ];
    case 'pixelar':
      return [poner, (m) => pixelar(m, q.tamanyo! * largo)];

    case 'colorselectivo': {
      const tinta = [q.cian!, q.magenta!, q.amarillo!] as const;
      return [
        (c) => {
          recortar(c);
          const k = tintaDe(c, q.gama!);
          if (k <= 0) return;
          for (let i = 0; i < 3; i += 1) {
            // Más tinta es menos luz de su color, y el negro, menos de los tres.
            const d = (-1 - tinta[i]!) * q.negro! - tinta[i]!;
            c[i]! += Math.min(1 - c[i]!, Math.max(-c[i]!, d)) * k;
          }
        },
      ];
    }
    case 'lut':
      return [tablaDeColor(p)];
    case 'semitono': {
      const celda = Math.max(q.tamanyo! * largo, 1e-6);
      const sen = Math.sin((q.angulo! * Math.PI) / 180);
      const cos = Math.cos((q.angulo! * Math.PI) / 180);
      const borde = Math.max(q.suavidad!, 1.6 / celda);
      return [
        (c, _, x, y) => {
          const px = (x + 0.5) / celda;
          const py = (y + 0.5) / celda;
          const punto =
            0.5 +
            0.25 *
              (Math.cos(2 * Math.PI * (px * cos + py * sen)) +
                Math.cos(2 * Math.PI * (py * cos - px * sen)));
          const l = suave((clamp01(luminancia(c)) - punto) / borde + 0.5);
          c[0] = l;
          c[1] = l;
          c[2] = l;
        },
      ];
    }
    case 'desenfoquelente':
      return [poner, (m) => enfocarLejos(m, q.radio! * largo, q.brillo!)];
    case 'desenfoqueradial':
      return [poner, (m) => girarOAcercar(m, q.modo!, q.cantidad!, q.x!, q.y!)];
    case 'relieve':
      return [poner, (m) => repujar(m, q.radio! * largo, q.angulo!, q.cantidad!)];
    case 'bordes':
      return [poner, (m) => contornos(m, q.radio! * largo, q.cantidad!)];
    case 'deformar':
      return [poner, (m) => deformar(m, q.modo!, q.x!, q.y!, q.radio! * largo, q.cantidad!)];
    case 'halos':
      return [
        (c, b) => {
          const x = aTSL(clamp01(c[0]), clamp01(c[1]), clamp01(c[2]));
          const l = luminancia(c);
          const k =
            q.cantidad! *
            (1 - suave((distanciaDeTono(x.h, q.tono!) - q.amplitud!) / 20)) *
            Math.min(1, x.croma * 4) *
            suave(Math.abs(l - luminancia(b)) * 12);
          saturar(c, 1 - k);
        },
        gauss(RADIO.halos * largo),
      ];

    case 'rampa': {
      const en = rampaDe(q, w, h);
      return [
        (c, _, x, y) => {
          const t = en(x, y);
          c[0] = q.r0! + (q.r1! - q.r0!) * t;
          c[1] = q.g0! + (q.g1! - q.g0!) * t;
          c[2] = q.b0! + (q.b1! - q.b0!) * t;
        },
      ];
    }
    case 'relleno':
    case 'forma':
    case 'texto':
      return [
        (c) => {
          c[0] = q.r!;
          c[1] = q.g!;
          c[2] = q.b!;
        },
      ];
    default:
      return [() => undefined];
  }
}

const poner: Operacion = (c, b) => {
  c[0] = b[0];
  c[1] = b[1];
  c[2] = b[2];
};

/** La misma cuenta en los tres canales (0) o en uno (1..3). */
const porCanal =
  (canal: number, f: (x: number) => number): Operacion =>
  (c) => {
    if (canal === 0 || canal === 1) c[0] = f(c[0]);
    if (canal === 0 || canal === 2) c[1] = f(c[1]);
    if (canal === 0 || canal === 3) c[2] = f(c[2]);
  };

/**
 * Los puntos de una curva en una tabla de 1025 valores: una cúbica que pasa por todos y no
 * hace ondas entre ellos (Fritsch-Carlson), y plana por fuera.
 */
export function tablaDeCurva(p: readonly number[]): Float64Array {
  const n = p.length / 2;
  const x = (i: number) => p[2 * i]!;
  const y = (i: number) => p[2 * i + 1]!;
  const d = Array.from({ length: n - 1 }, (_, i) => (y(i + 1) - y(i)) / (x(i + 1) - x(i)));
  const m = Array.from({ length: n }, (_, i) => {
    if (i === 0) return d[0]!;
    if (i === n - 1) return d[n - 2]!;
    const [a, b] = [d[i - 1]!, d[i]!];
    return a * b > 0 ? (2 * a * b) / (a + b) : 0;
  });
  let k = 0;
  return Float64Array.from({ length: 1025 }, (_, i) => {
    const z = i / 1024;
    if (z <= x(0)) return y(0);
    if (z >= x(n - 1)) return y(n - 1);
    while (z > x(k + 1)) k += 1;
    const h = x(k + 1) - x(k);
    const t = (z - x(k)) / h;
    const [y0, y1, m0, m1] = [y(k), y(k + 1), m[k]!, m[k + 1]!];
    return clamp01(
      y0 +
        t *
          (h * m0 + t * (3 * (y1 - y0) - h * (2 * m0 + m1) + t * (2 * (y0 - y1) + h * (m0 + m1)))),
    );
  });
}
