/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/seleccion/testdata/seleccion.json' with { type: 'json' };
import {
  deshacer,
  editar,
  historialDe,
  rehacer,
  seleccionar,
  sePuedeRehacer,
} from './historial.js';
import { recetaVacia, type Mascara, type Operacion, type Paso, type Receta } from './receta.js';
import {
  cabeSeleccion,
  conGuardada,
  conMandos,
  conSeleccion,
  deFichero,
  enFichero,
  invertida,
  junta,
  movida,
  renombrada,
  retocada,
  sinGuardada,
  type ModoDeSeleccion,
} from './seleccion.js';

interface Caso {
  que: string;
  hacer: string;
  de: Mascara | null;
  otra?: Mascara;
  modo?: string;
  params?: Record<string, number>;
  d?: [number, number];
  foto?: [number, number];
  capa?: Paso;
  sale?: Mascara | null;
  saleCapa?: Paso;
  si?: boolean;
  nombre?: string;
  a?: string;
  texto?: string;
  receta?: Receta;
  saleReceta?: Receta;
}

// VISTO EN ROJO (2026-12-28), cambiando cada rama de sitio.
test('los mismos casos que las nativas', () => {
  for (const c of casos as unknown as Caso[]) {
    const de = c.de ?? undefined;
    const antes = JSON.stringify([de, c.receta]);
    const quiero = c.sale ?? undefined;
    if (c.hacer === 'junta') {
      expect(junta(de, c.otra!, c.modo as ModoDeSeleccion), c.que).toEqual(quiero);
    } else if (c.hacer === 'retocada') {
      expect(retocada(de, c.otra!, c.modo as Operacion), c.que).toEqual(quiero);
    } else if (c.hacer === 'invertida') expect(invertida(de), c.que).toEqual(quiero);
    else if (c.hacer === 'conMandos') expect(conMandos(de!, c.params!), c.que).toEqual(quiero!);
    else if (c.hacer === 'movida') expect(movida(de!, c.d!, c.foto!), c.que).toEqual(quiero!);
    else if (c.hacer === 'conSeleccion') {
      expect(conSeleccion(c.capa!, de), c.que).toEqual(c.saleCapa!);
    } else if (c.hacer === 'guardada') {
      expect(conGuardada(c.receta!, c.nombre!, c.otra!), c.que).toEqual(c.saleReceta!);
    } else if (c.hacer === 'renombrada') {
      expect(renombrada(c.receta!, c.nombre!, c.a!), c.que).toEqual(c.saleReceta!);
    } else if (c.hacer === 'sinGuardada') {
      expect(sinGuardada(c.receta!, c.nombre!), c.que).toEqual(c.saleReceta!);
    } else if (c.hacer === 'fichero') {
      expect(deFichero(enFichero(c.nombre!, de!)), c.que).toEqual(c.sale!);
    } else if (c.hacer === 'deFichero') {
      expect(deFichero(c.texto!), c.que).toEqual(c.sale ?? null);
    } else expect(cabeSeleccion(de), c.que).toBe(c.si!);
    expect(JSON.stringify([de, c.receta]), c.que).toBe(antes);
  }
});

const uno: Mascara = { tipo: 'pincel', trazos: [] };
const dos: Mascara = { tipo: 'luces', params: { min: 0, max: 1, suavidad: 0 } };

// VISTO EN ROJO (2026-12-28): sin mirar cuál es la seleccionada, deshacer dos veces se quedaba en
// el mismo sitio para siempre.
test('la selección se deshace en su orden con lo demás', () => {
  const luz: Paso = { tipo: 'exposicion', params: { valor: 1 } };
  let h = historialDe(recetaVacia());
  h = editar(h, { ...h.receta, pasos: [luz] });
  h = seleccionar(h, uno);
  h = seleccionar(h, dos);
  h = editar(h, { ...h.receta, pasos: [luz, { tipo: 'invertir' }] });
  const como = () => [h.receta.pasos.length, h.seleccion];
  const visto = [como()];
  for (let i = 0; i < 4; i += 1) {
    h = deshacer(h);
    visto.push(como());
  }
  expect(visto).toEqual([
    [2, dos],
    [1, dos],
    [1, uno],
    [1, undefined],
    [0, undefined],
  ]);
  for (let i = 0; i < 4; i += 1) h = rehacer(h);
  expect(como()).toEqual([2, dos]);
  expect(sePuedeRehacer(h)).toBe(false);
});

// VISTO EN ROJO (2026-12-28): sin seguir la clave, deshacer volvía a mitad del arrastre.
test('arrastrar un mando de la selección se deshace de una vez', () => {
  let h = seleccionar(historialDe(recetaVacia()), uno);
  h = seleccionar(h, conMandos(uno, { crecer: 0.1 }), 'crecer');
  h = seleccionar(h, conMandos(uno, { crecer: 0.2 }), 'crecer');
  h = deshacer(h);
  expect(h.seleccion).toBe(uno);
  expect(deshacer(h).seleccion).toBeUndefined();
});
