/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las marcas con que se rellena a mano un formulario sin campos: un clic las pone y arrastrar
 * les da el tamaño, que se queda para la siguiente. Son comentarios corrientes, y se mueven y
 * se estiran como los demás. Fyne: `marcasrelleno.go`.
 */
import { aPDF, type AnotacionNueva, type Pagina } from './api';
import { rectEnPDF } from './comentarios';

export const MARCAS = ['visto', 'aspa', 'punto', 'aro', 'raya'] as const;
export type Marca = (typeof MARCAS)[number];

export const esMarca = (h: string): h is Marca => (MARCAS as readonly string[]).includes(h);

/** Se rellena como con bolígrafo: nacen negras, y su color no toca el de lo demás. */
export const COLOR_DE_MARCA = '#111827';

type Punto = [number, number];
type Medida = [ancho: number, alto: number];

/** De dónde a dónde, en el SVG de la página. */
export interface Gesto {
  x0: number;
  y0: number;
  x1: number;
  y1: number;
}

/** Lo que mide, en puntos, la primera que se pone de un clic. */
const DE_UN_CLIC: Record<Marca, Medida> = {
  visto: [12, 12],
  aspa: [12, 12],
  punto: [6, 6],
  aro: [14, 14],
  raya: [24, 0],
};

/** Las medidas a las que se han dejado. */
export type Medidas = Partial<Record<Marca, Medida>>;

/** Dónde va la de ese gesto; si le ha dado un tamaño, lo apunta en `medidas`. */
export function sitioDeMarca(marca: Marca, g: Gesto, medidas: Medidas): Gesto {
  const [dx, dy] = [g.x1 - g.x0, g.y1 - g.y0];
  const larga = marca === 'raya' && Math.hypot(dx, dy) > 4;
  if (larga || Math.min(Math.abs(dx), Math.abs(dy)) > 2) {
    medidas[marca] = [dx, dy];
    return g;
  }
  const [ancho, alto] = medidas[marca] ?? DE_UN_CLIC[marca];
  const [x0, y0] = [g.x0 - ancho / 2, g.y0 - alto / 2];
  return { x0, y0, x1: x0 + ancho, y1: y0 + alto };
}

const cajaDe = ({ x0, y0, x1, y1 }: Gesto) => ({
  x: Math.min(x0, x1),
  y: Math.min(y0, y1),
  ancho: Math.abs(x1 - x0),
  alto: Math.abs(y1 - y0),
});

/** Las que se dibujan a mano, de un trazo o de dos. */
function trazosDe(marca: 'visto' | 'aspa', g: Gesto): Punto[][] {
  const c = cajaDe(g);
  const en = (a: number, b: number): Punto => [c.x + a * c.ancho, c.y + b * c.alto];
  return marca === 'visto'
    ? [[en(0, 0.55), en(0.35, 1), en(1, 0)]]
    : [
        [en(0, 0), en(1, 1)],
        [en(1, 0), en(0, 1)],
      ];
}

/** El comentario que la pone. */
export function anotacionDeMarca(
  pagina: Pagina,
  marca: Marca,
  g: Gesto,
  color: [number, number, number],
  grosor: number,
): AnotacionNueva {
  const base = { pagina: pagina.numero - 1, color, opacidad: 1, grosor };
  const enPDF = ([x, y]: Punto): Punto => aPDF(pagina, x, y);
  switch (marca) {
    case 'raya': {
      const puntos = [enPDF([g.x0, g.y0]), enPDF([g.x1, g.y1])];
      return { ...base, tipo: 'linea', puntos };
    }
    case 'punto':
    case 'aro': {
      const rect = rectEnPDF(pagina, cajaDe(g));
      return { ...base, tipo: 'elipse', rect, ...(marca === 'punto' && { color_interior: color }) };
    }
    default:
      return { ...base, tipo: 'tinta', trazos: trazosDe(marca, g).map((t) => t.map(enPDF)) };
  }
}

/** Como va a quedar, mientras se arrastra. */
export function PreviaDeMarca({
  marca,
  gesto,
  color,
  grosor,
}: {
  marca: Marca;
  gesto: Gesto;
  color: string;
  grosor: number;
}) {
  const c = cajaDe(gesto);
  const trazos =
    marca === 'raya'
      ? [
          [
            [gesto.x0, gesto.y0],
            [gesto.x1, gesto.y1],
          ],
        ]
      : marca === 'visto' || marca === 'aspa'
        ? trazosDe(marca, gesto)
        : [];
  return (
    <g
      data-marca={marca}
      fill={marca === 'punto' ? color : 'none'}
      stroke={color}
      stroke-width={grosor}
      stroke-linecap="round"
      stroke-linejoin="round"
    >
      {trazos.map((t, i) => (
        <polyline key={i} points={t.map((q) => q.join()).join(' ')} />
      ))}
      {trazos.length === 0 && (
        <ellipse cx={c.x + c.ancho / 2} cy={c.y + c.alto / 2} rx={c.ancho / 2} ry={c.alto / 2} />
      )}
    </g>
  );
}
