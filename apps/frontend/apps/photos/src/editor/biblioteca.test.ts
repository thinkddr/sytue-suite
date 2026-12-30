/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/puntas/testdata/biblioteca.json';
import {
  cambiado,
  conClase,
  conPincel,
  conPinceles,
  deFichero,
  devuelta,
  enFichero,
  enOrden,
  leerBiblioteca,
  llevado,
  MAX_CLASES,
  MAX_PINCELES,
  NUEVOS,
  renombrada,
  sinClase,
  sinPincel,
  type Biblioteca,
  type FicheroDePinceles,
  type PincelConNombre,
  type PincelPropio,
} from './biblioteca.js';

/** Los ids, por orden, para que se pueda decir cuáles tocan. */
const numerados = () => {
  let n = 0;
  return () => `n${(n += 1)}`;
};

interface Orden {
  que: string;
  orden: string;
  id?: string;
  nombre?: string;
  clase?: string;
  tras?: string;
  copia?: string;
  pincel?: PincelConNombre;
  fichero?: FicheroDePinceles;
  queda: Biblioteca;
}

function hecha(b: Biblioteca, o: Orden): Biblioteca {
  const id = numerados();
  switch (o.orden) {
    case 'conClase':
      return conClase(b, { id: 'c9', nombre: o.nombre!, creada: 900, pinceles: [] }, o.tras);
    case 'renombrada':
      return renombrada(b, o.clase!, o.nombre!);
    case 'devuelta':
      return devuelta(renombrada(sinPincel(sinClase(b, 'c2'), 'b'), 'c3', 'Cielo'), b);
    case 'sinClase':
      return sinClase(b, o.clase!);
    case 'porNombre':
      return enOrden(b, 'nombre');
    case 'porFecha':
      return enOrden(b, 'fecha');
    case 'conPinceles':
      return conPinceles(
        b,
        o.clase!,
        [1, 2].map(() => ({ ...o.pincel!, id: id() })),
        o.tras,
      );
    case 'conPincel':
    case 'enNinguna': {
      const nueva = { id: 'c9', nombre: 'Mis pinceles', creada: 900, pinceles: [] };
      const partida = o.orden === 'enNinguna' ? [] : b;
      return conPincel(partida, { ...o.pincel!, id: id() }, o.clase ?? '', nueva, o.tras);
    }
    case 'cambiado': {
      const { mezcla, con, ...suyo } = o.pincel!;
      return cambiado(b, o.id!, { mezcla, con, ...suyo } as PincelConNombre);
    }
    case 'sinPincel':
      return sinPincel(b, o.id!);
    case 'llevado':
      return llevado(b, o.id!, o.clase!, o.copia);
    case 'deFichero':
      return conPinceles(b, o.clase!, deFichero(o.fichero!, 'Pincel', id));
    default:
      throw new Error(o.orden);
  }
}

/** Los mismos que pasa `apps/nucleo/photos/puntas/clases_test.go`. */
test('la biblioteca se mueve igual que en la app', () => {
  for (const { que, guardada, queda } of casos.leidas) {
    expect({ que, queda: leerBiblioteca(guardada) }).toEqual({ que, queda: queda as Biblioteca });
  }
  const nuevos = Object.entries(NUEVOS).map(([n, p]) => [n, { nombre: '', ...p }]);
  expect(Object.fromEntries(nuevos)).toEqual(casos.nuevos);
  const partida = casos.partida as unknown as Biblioteca;
  const antes = JSON.stringify(partida);
  for (const o of casos.ordenes as unknown as Orden[]) {
    expect({ que: o.que, queda: hecha(partida, o) }).toEqual({ que: o.que, queda: o.queda });
    expect(JSON.stringify(partida)).toBe(antes);
  }
});

test('los topes de una biblioteca', () => {
  const id = numerados();
  let b: Biblioteca = [];
  for (let i = 0; i < MAX_CLASES + 3; i += 1) {
    b = conClase(b, { id: id(), nombre: 'Uno', creada: 0, pinceles: [] });
  }
  expect(b).toHaveLength(MAX_CLASES);
  expect(b.at(-1)!.nombre).toBe(`Uno ${MAX_CLASES}`);
  const muchos = Array.from({ length: MAX_PINCELES + 20 }, (): PincelPropio => ({
    id: id(),
    nombre: 'p',
    radio: 0.1,
    dureza: 1,
    punta: {},
  }));
  b = conPinceles(conPinceles(b, b[0]!.id, muchos.slice(0, 10)), b[0]!.id, muchos.slice(10));
  expect(b[0]!.pinceles).toHaveLength(MAX_PINCELES);
  b = conPinceles(b, b[1]!.id, [{ ...muchos[0]!, id: 'otro' }]);
  // Llevarlo a donde no cabe no lo pierde.
  expect(llevado(b, 'otro', b[0]!.id)[1]!.pinceles).toHaveLength(1);
  expect(leerBiblioteca(JSON.parse(JSON.stringify(b)))).toEqual(b);
});

test('una clase en un fichero, sin los ids de esta biblioteca', () => {
  const clase = (casos.partida as unknown as Biblioteca)[0]!;
  const f = JSON.parse(enFichero(clase)) as FicheroDePinceles;
  expect(f.pinceles.some((p) => 'id' in p)).toBe(false);
  expect(f.nombre).toBe(clase.nombre);
  let n = 0;
  expect(deFichero(f, 'Pincel', () => clase.pinceles[n++]!.id)).toEqual([...clase.pinceles]);
});
