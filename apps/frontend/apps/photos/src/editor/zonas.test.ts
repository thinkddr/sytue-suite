/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La varita, el lazo, el punto gris, la lente y el catálogo de capas. Los casos de
 * `varita.json` son también los de Go. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import varita from '../../../../../nucleo/photos/zona/testdata/varita.json';
import { conLente, conValor, lenteDe, neutralizado, valorDe } from './ajustes.js';
import { pintarCapas } from './capas.js';
import {
  CAPAS_NUEVAS,
  capaNueva,
  EFECTOS_DE_ELEMENTO,
  ICONO,
  mandosDe,
  ROTULO,
} from './catalogo.js';
import { conTrazo, figuraEntre, origenesPara, zonaDe } from './pincelada.js';
import { planoDe } from './plano.js';
import {
  esCapa,
  EFECTOS,
  esZona,
  RANGOS,
  recetaVacia,
  validaReceta,
  type Paso,
  type Receta,
  type TipoPaso,
} from './receta.js';
import { sueltasDe } from './sueltas.js';
import { zonaParecida } from './varita.js';

const con = (...pasos: Paso[]): Receta => ({ version: 1, pasos });

for (const c of varita.casos)
  test(`varita: ${c.nombre}`, () => {
    // Cada letra, un cuadro de cuatro por cuatro de su color.
    const foto = planoDe(4 * c.filas[0]!.length, 4 * c.filas.length);
    const colores = varita.colores as Record<string, number[]>;
    for (let i = 0; i < foto.width * foto.height; i += 1) {
      const fila = c.filas[Math.floor(i / foto.width / 4)]!;
      const [r = 0, g = 0, b = 0, a = 255] = colores[fila[Math.floor((i % foto.width) / 4)]!]!;
      foto.data.set([r, g, b, a], 4 * i);
    }
    const zona = zonaParecida(foto, [c.x, c.y], c.tolerancia, c.unida);
    expect(zona?.puntos ?? null).toEqual(c.puntos);
    if (!zona) return;
    expect(esZona(zona)).toBe(true);
    expect(validaReceta(con(conTrazo(capaNueva('exposicion'), zona)))).toBeNull();
  });

test('el lazo: lo rodeado cierra una zona, y una raya no encierra nada', () => {
  const vuelta = Array.from({ length: 200 }, (_, i) => {
    const a = (i / 200) * 2 * Math.PI;
    return [0.5 + 0.3 * Math.cos(a), 0.5 + 0.2 * Math.sin(a)] as const;
  });
  const zona = zonaDe(vuelta, false)!;
  expect(zona.puntos!.length).toBeLessThan(120);
  expect(zona).toMatchObject({ radio: 0 });
  expect(zonaDe(figuraEntre([0.1, 0.1], [0.4, 0.3], false), true)).toEqual({
    radio: 0,
    dureza: 0,
    borrar: true,
    puntos: [0.1, 0.1, 0.4, 0.1, 0.4, 0.3, 0.1, 0.3],
  });
  expect(zonaDe(vuelta.slice(0, 1), false)).toBeNull();
  // Lo que se sale de la foto se queda en lo que admite una receta.
  const fuera = zonaDe(figuraEntre([-3, -3], [4, 4], true), false)!;
  expect(validaReceta(con(conTrazo(capaNueva('exposicion'), fuera)))).toBeNull();
});

test('pintar más no pierde el difuminado de la máscara', () => {
  const zona = zonaDe(figuraEntre([0.1, 0.1], [0.4, 0.3], false), false)!;
  const p = conTrazo(capaNueva('exposicion'), zona);
  const suave = { ...p, mascara: { ...p.mascara!, params: { difuminado: 0.3 }, invertida: true } };
  const otra = conTrazo(suave, zona);
  expect(otra.mascara).toMatchObject({ params: { difuminado: 0.3 }, invertida: true });
  expect(otra.mascara!.trazos).toHaveLength(2);
});

test('para tapar una zona no se copia de la propia zona', () => {
  const foto = planoDe(200, 100);
  foto.data.fill(200);
  // Un cuadrado de 40 en el centro.
  const zona = zonaDe(figuraEntre([0.4, 0.3], [0.6, 0.7], false), false)!;
  const origenes = origenesPara(foto, zona);
  expect(origenes.length).toBeGreaterThan(3);
  for (const [dx, dy] of origenes) {
    const [x, y] = [(0.4 + dx) * 200, (0.3 + dy) * 100];
    expect(x > 81 && x < 119 && y > 31 && y < 69).toBe(false);
  }
});

test('el punto gris deja sin color lo que se toca', () => {
  for (const c of [
    [0.6, 0.5, 0.42],
    [0.4, 0.45, 0.5],
    [0.5, 0.56, 0.5],
  ] as const) {
    const r = neutralizado(recetaVacia(), c)!;
    expect(validaReceta(r)).toBeNull();
    const foto = planoDe(1, 1);
    foto.data.set([...c.map((v) => Math.round(v * 255)), 255]);
    const [rojo, verde, azul] = pintarCapas(foto, r, 1, 1).data;
    // Lo que da el tope de los deslizadores, y un par de niveles de redondeo.
    if (Math.abs(valorDe(r, 'temperatura')) < 1 && Math.abs(valorDe(r, 'tinte')) < 1) {
      expect(Math.abs(rojo! - azul!)).toBeLessThanOrEqual(3);
      expect(Math.abs(rojo! - verde!)).toBeLessThanOrEqual(3);
    } else {
      const antes = Math.abs(c[0] - c[2]) + Math.abs(c[0] - c[1]);
      expect(Math.abs(rojo! - azul!) + Math.abs(rojo! - verde!)).toBeLessThan(antes * 255);
    }
  }
  expect(neutralizado(recetaVacia(), [0.01, 0.01, 0])).toBeNull();
});

test('la lente es un paso solo, no sale entre las capas y a cero se quita', () => {
  const r = conLente(
    conLente(conValor(recetaVacia(), 'exposicion', 1), 'distorsion', 0.3),
    'esquinas',
    -0.2,
  );
  expect(r.pasos.filter((p) => p.tipo === 'lente')).toHaveLength(1);
  expect([lenteDe(r, 'distorsion'), lenteDe(r, 'esquinas'), lenteDe(r, 'rojocian')]).toEqual([
    0.3, -0.2, 0,
  ]);
  expect(sueltasDe(r)).toEqual([]);
  expect(validaReceta(r)).toBeNull();
  expect(conLente(conLente(r, 'distorsion', 0), 'esquinas', 0).pasos).toHaveLength(1);
});

/** Los que no son un mando suelto: los cambian los botones de la capa. */
const EN_SU_PANEL: Partial<Record<TipoPaso, string[]>> = {
  texto: ['fuente'],
  malla: ['columnas', 'filas'],
  planos: ['caras'],
  trazado: ['x', 'y', 'ancho'],
};

test('todas las capas que se pueden añadir valen, tienen rótulo y todos sus mandos', () => {
  const tabla = btoa('\0'.repeat(17 ** 3 * 3));
  const tipos = CAPAS_NUEVAS.flatMap((g) => g.tipos);
  const todas = (Object.keys(RANGOS) as TipoPaso[]).filter((x) => esCapa({ tipo: x }));
  // Estos son solo deslizadores: con máscara, para eso está el pincel. Una copia sale siempre de lo
  // seleccionado, y las que llevan trazos, de pintarlos. Una forma ya es un trazado.
  expect(todas.filter((x) => !tipos.includes(x)).sort()).toEqual([
    'antes',
    'blancos',
    'copia',
    'forma',
    'luces',
    'negros',
    'pintura',
    'sombras',
    'textura',
    'tinte',
  ]);
  for (const tipo of tipos) {
    const p = capaNueva(tipo, {
      ...(tipo === 'texto' ? { texto: 'a' } : {}),
      ...(tipo === 'lut' ? { tabla } : {}),
      ...(tipo === 'imagen' ? { foto: 'f1' } : {}),
    });
    expect([tipo, validaReceta(con(p))]).toEqual([tipo, null]);
    expect(ROTULO[tipo]).toBeDefined();
    const mandos = mandosDe(tipo);
    for (const m of mandos) if (m.que === 'lista') expect(m.opciones.length).toBeGreaterThan(1);
    const suyos = mandos.flatMap((m) => ('p' in m ? m.p : []));
    // Los colores de un degradado van todos en su mando.
    const enSuMando = mandos.some((m) => m.que === 'degradado') ? /^[rgbo]\d$/ : /^$/;
    const faltan = Object.keys(RANGOS[tipo]).filter(
      (x) => !suyos.includes(x) && !enSuMando.test(x),
    );
    expect([tipo, faltan]).toEqual([tipo, EN_SU_PANEL[tipo] ?? []]);
  }
  const deEfectos = EFECTOS_DE_ELEMENTO.flatMap((g) =>
    g.mandos.flatMap((m) => ('p' in m ? m.p : [])),
  );
  expect([...deEfectos].sort()).toEqual(Object.keys(EFECTOS).sort());
  expect(ICONO.licuar).toBe('licuar');
});
