/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { expect, test } from 'bun:test';
import type { Accion, Medida } from './catalogo.js';
import type { Forma, Pareja } from './catalogo-formas.js';
import type { Asa } from './marcoDeImagen.js';
import type { Punto } from './pincelada.js';
import type { Paso } from './receta.js';
import { valeElAsa, type AsaDeFigura } from './trazado.js';
import {
  accionPuesta,
  apartadas,
  arrastrada,
  asasDeTinta,
  cajaDeForma,
  conAccion,
  conAsaDeTinta,
  conCabo,
  conFigura,
  conLoSuyo,
  conMedidas,
  emparejados,
  enElSitio,
  enLaFigura,
  estiloDe,
  estirada,
  formaNueva,
  giroDe,
  haciaDe,
  medidasDe,
  medido,
  medir,
  suyosDe,
  tendida,
  type Medidas,
} from './trazando.js';

type Params = Record<string, number>;
interface Valor {
  de: string;
  por: number;
  mas: number;
}
interface Caso {
  que: string;
  paso?: Paso;
  marco?: Punto;
  p?: string;
  medida?: Medida;
  v?: number;
  nuevos?: Params;
  accion?: { pone: Record<string, Valor>; figura: string; invierte: string };
  parejas?: Valor[][];
  puntos?: Punto[];
  grados?: number;
  asa?: AsaDeFigura;
  asas?: AsaDeFigura[];
  lado?: Asa;
  cual?: number;
  l?: '' | 'l';
  forma?: Forma;
  medidas?: Medidas;
  opcion: [boolean, boolean];
  sale: Record<string, unknown>;
}

const casos = JSON.parse(
  readFileSync(
    fileURLToPath(
      new URL('../../../../../nucleo/photos/trazado/testdata/mandos.json', import.meta.url),
    ),
    'utf8',
  ),
) as Caso[];

const suelto = ({ de, por, mas }: Valor) => [de, por, mas] as const;

function hacer(c: Caso): Record<string, unknown> {
  const [p, hoja, puntos] = [c.paso!, c.marco!, c.puntos!];
  const q = p?.params ?? {};
  const { v = 0, grados = 0 } = c;
  const [igual, centro] = c.opcion;
  const deUn = ({ params, figura, paradas, paradaslinea }: Paso) =>
    Object.fromEntries(
      Object.entries({ params, figura, paradas, paradaslinea }).filter(([, x]) => x !== undefined),
    );
  switch (c.que) {
    case 'nueva':
      return { paso: formaNueva(c.forma!, estiloDe(p), c.nuevos) };
    case 'figura':
      return { paso: conFigura(p, c.forma!) };
    case 'suyos':
      return { params: suyosDe(p) };
    case 'medidas':
      return {
        son: medidasDe(q, hoja, c.lado!),
        params: conMedidas(q, hoja, c.lado!, c.medidas!),
      };
    case 'medir':
      return { v: medir(q, c.p!, c.medida) };
    case 'medido':
      return { params: medido(q, c.p!, c.medida, v) };
    case 'con':
      return deUn(conLoSuyo(p, c.nuevos!));
    case 'accion': {
      const { pone, figura, invierte } = c.accion!;
      const accion = {
        rotulo: 'editor.rotate',
        pone: Object.fromEntries(Object.entries(pone).map(([n, x]) => [n, suelto(x)])),
        ...(figura ? { figura } : {}),
        ...(invierte ? { invierte } : {}),
      } as Accion;
      return { ...deUn(conAccion(p, accion)), puesta: accionPuesta(p, accion) };
    }
    case 'parejas':
      return {
        params: emparejados(
          q,
          c.parejas!.map((x): Pareja => x.map(suelto)),
          c.p!,
          v,
        ),
      };
    case 'apartadas':
      return { puntos: apartadas(q, hoja, v, c.asas!) };
    case 'asa':
      return { v: valeElAsa(c.asa!, puntos[0]!) };
    case 'hacia':
      return { punto: haciaDe(puntos[0]!, puntos[1]!, grados) };
    case 'giro':
      return { v: giroDe(puntos[0]!, puntos[1]!, puntos[2]!, igual) };
    case 'arrastrada':
      return { params: arrastrada(hoja, puntos[0]!, puntos[1]!, grados, { igual, centro }) };
    case 'tendida':
      return { params: tendida(hoja, puntos[0]!, puntos[1]!, { igual, centro }) };
    case 'cabo':
      return { params: conCabo(q, hoja, (c.cual ?? 0) as 0 | 1, puntos[0]!, igual) };
    case 'estirada':
      return { params: estirada(q, hoja, c.lado!, puntos[0]!, igual) };
    case 'dentro': {
      const caja = cajaDeForma(q, hoja);
      return {
        punto: enLaFigura(caja, q, puntos[0]!),
        vuelta: enElSitio(caja, q, puntos[0]!),
      };
    }
    case 'tinta':
      return {
        params: conAsaDeTinta(q, c.l ?? '', hoja, c.cual ?? 0, puntos[0]!),
        puntos: asasDeTinta(q, c.l ?? '', hoja),
      };
    default:
      throw new Error(c.que);
  }
}

/** Iguales, con lo que se va en redondear. */
function parecidos(a: unknown, b: unknown): boolean {
  if (typeof a === 'number' && typeof b === 'number') {
    return Math.abs(a - b) < 2e-6 * Math.max(1, Math.abs(a));
  }
  if (typeof a !== 'object' || typeof b !== 'object' || !a || !b) return a === b;
  const [x, y] = [Object.entries(a), Object.entries(b)];
  return (
    x.length === y.length && x.every(([k, v]) => parecidos(v, (b as Record<string, unknown>)[k]))
  );
}

test('los mandos de una forma hacen lo mismo que en el núcleo', () => {
  expect(new Set(casos.map((c) => c.que)).size).toBe(19);
  for (const [i, c] of casos.entries()) {
    const sale = hacer(c);
    if (!parecidos(sale, c.sale))
      expect({ i, que: c.que, ...sale }).toEqual({ i, que: c.que, ...c.sale });
  }
});
