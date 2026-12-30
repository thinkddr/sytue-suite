/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las capas de la receta, su deshacer y los trazos del pincel. Ejecutar: `bun test`.
 */
import { expect, test } from 'bun:test';
import { conPerspectiva, conValor, pegarAjustes, valorDe } from './ajustes.js';
import { deshacer, editar, historialDe, rehacer, sePuedeDeshacer } from './historial.js';
import { origenesPara, simplificada, trazoDe } from './pincelada.js';
import { planoDe } from './plano.js';
import { canonica, recetaVacia, validaReceta, type Paso, type Receta } from './receta.js';
import type { Estado } from './compuestas.js';
import {
  agrupadas,
  aislada,
  anyadida,
  aplicado,
  capaDeRetoque,
  conDetras,
  conEstado,
  conParams,
  conParte,
  conSuelta,
  conSueltas,
  desagrupada,
  desenlazada,
  duplicada,
  enlazadas,
  hasta,
  llevada,
  movida,
  repuestas,
  sacada,
  sinEstado,
  sitioDe,
  sueltasDe,
  sustituidas,
  tandaDeLicuar,
  type Donde,
} from './sueltas.js';
import { JUNTA } from './trazado.js';
import casos from '../../../../../nucleo/photos/arbol/testdata/arbol.json' with { type: 'json' };

const capa = (tipo: Paso['tipo'], mas: Partial<Paso> = {}): Paso => ({
  tipo,
  ...mas,
  params: { opacidad: 1, ...mas.params },
});
const con = (...pasos: Paso[]): Receta => ({ version: 1, pasos });
const tipos = (r: Receta) => r.pasos.map((p) => p.tipo);

test('un deslizador queda por debajo de las capas, y no es la capa de su mismo tipo', () => {
  const r = conValor(con(capa('exposicion', { params: { valor: 2 } })), 'exposicion', 0.5);
  expect(r.pasos.map((p) => p.params)).toEqual([{ valor: 0.5 }, { opacidad: 1, valor: 2 }]);
  expect(valorDe(r, 'exposicion')).toBe(0.5);
  expect(sueltasDe(r)).toHaveLength(1);
  expect(sueltasDe(conValor(r, 'nitidez', 1))).toHaveLength(1);
  expect(validaReceta(conValor(conValor(r, 'nitidez', 1), 'vineta', -0.5))).toBeNull();
});

test('subir y bajar capas: el retoque se queda debajo', () => {
  const r = con(capa('invertir'), { tipo: 'clonar' }, capa('grano'), capa('umbral'));
  expect(tipos(movida(r, 0, 1))).toEqual(['grano', 'clonar', 'invertir', 'umbral']);
  expect(movida(r, 1, 1)).toBe(r);
  expect(movida(r, 3, 1)).toBe(r);
  expect(tipos(duplicada(r, 2)[0])).toEqual(['invertir', 'clonar', 'grano', 'grano', 'umbral']);
});

test('arrastrar un mando de una capa se deshace de una vez, y borrarla también', () => {
  let h = editar(historialDe(recetaVacia()), con(capa('invertir')));
  h = editar(h, anyadida(h.receta, capa('grano', { params: { valor: 0 } })));
  const antes = h.receta;
  for (const valor of [0.1, 0.2, 0.3]) {
    h = editar(
      h,
      conSuelta(h.receta, 1, (p) => conParams(p, { valor })),
      'capa:valor',
    );
  }
  h = editar(
    h,
    conSuelta(h.receta, 0, () => null),
  );
  expect(tipos(h.receta)).toEqual(['grano']);
  h = deshacer(h);
  expect(tipos(h.receta)).toEqual(['invertir', 'grano']);
  h = deshacer(h);
  expect(h.receta).toBe(antes);
  h = rehacer(rehacer(h));
  expect(tipos(h.receta)).toEqual(['grano']);
});

test('sin pasos todavía se puede deshacer haber quitado el último', () => {
  const h = editar(historialDe(con(capa('invertir'))), recetaVacia());
  expect(sePuedeDeshacer(h)).toBe(true);
  expect(tipos(deshacer(h).receta)).toEqual(['invertir']);
  expect(sePuedeDeshacer(historialDe(recetaVacia()))).toBe(false);
});

test('la perspectiva es un paso que cambia en su sitio y se va al volver a cero', () => {
  const r = conPerspectiva(con({ tipo: 'espejo', eje: 'h' }), 'vertical', 0.3);
  const dos = conPerspectiva(r, 'horizontal', -0.2);
  expect(dos.pasos[1]?.params).toEqual({ vertical: 0.3, horizontal: -0.2 });
  expect(tipos(conPerspectiva(conPerspectiva(dos, 'vertical', 0), 'horizontal', 0))).toEqual([
    'espejo',
  ]);
});

test('pegar en otra foto no se lleva lo pintado en un sitio de esta', () => {
  const pintada = capa('invertir', { mascara: { tipo: 'pincel', trazos: [] } });
  const luces = capa('grano', { mascara: { tipo: 'luces' } });
  const r = pegarAjustes(
    con({ tipo: 'clonar' }, capa('umbral')),
    con(pintada, luces, capa('texto')),
  );
  expect(tipos(r)).toEqual(['clonar', 'grano', 'texto']);
});

test('un trazo recto son dos puntos; una esquina se queda', () => {
  const recta = Array.from({ length: 50 }, (_, i) => [i / 100, 0.5] as const);
  expect(trazoDe(recta, 0.02, 0.5, false).puntos).toEqual([0, 0.5, 0.49, 0.5]);
  const esquina = [...recta, ...recta.map(([x]) => [0.49, 0.5 + x] as const)];
  expect(simplificada(esquina, 0.001)).toHaveLength(3);
});

test('para tapar algo se copia de donde el borde se parece', () => {
  // Mitad izquierda roja, mitad derecha azul: en la roja se copia de la roja.
  const foto = planoDe(200, 100);
  for (let i = 0; i < 200 * 100; i += 1) {
    foto.data.set(i % 200 < 100 ? [200, 40, 40, 255] : [40, 40, 200, 255], 4 * i);
  }
  const mejores = origenesPara(foto, trazoDe([[0.4, 0.5]], 0.03, 0.5, false));
  expect(mejores.length).toBeGreaterThan(5);
  expect(0.4 + mejores[0]![0]).toBeLessThan(0.5);
});

// Los casos son los de `apps/nucleo/photos/arbol`. En los de sitios las capas van por su nombre:
// `g[a b]` es un grupo, `+t[-r]` una capa de retoque, `%s[a]` una separación,
// `^p[a]` una proyección, `*c[@a !b]` una forma compuesta, `@a` una forma, `!b` una que resta, `-r` un
// retoque, `~l` uno de licuar y `.` un deslizador.
const SUELTAS: Partial<Record<string, Paso>> = {
  '-': { tipo: 'clonar' },
  '~': { tipo: 'licuar' },
  '@': { tipo: 'trazado', figura: 'elipse' },
  '!': { tipo: 'trazado', figura: 'elipse', params: { op: JUNTA.resta } },
};
const llamada = (nombre: string): Paso =>
  nombre === '.'
    ? { tipo: 'exposicion', params: { valor: 1 } }
    : nombre[0]! in SUELTAS
      ? { ...SUELTAS[nombre[0]!]!, nombre: nombre.slice(1) }
      : { tipo: 'invertir', nombre };

function leida(escrito: string): Paso[] {
  const fuera: Paso[][] = [[]];
  for (const trozo of escrito.replaceAll(/[[\]]/g, ' $& ').split(' ').filter(Boolean)) {
    if (trozo === '[') fuera.push([]);
    else if (trozo === ']') {
      const pasos = fuera.pop()!;
      const { nombre } = fuera.at(-1)!.pop()!;
      const que: Partial<Record<string, Paso>> = {
        '+': { tipo: 'retoque' },
        '%': { tipo: 'separacion' },
        '^': { tipo: 'proyeccion' },
        '*': { tipo: 'trazado', figura: 'compuesta' },
      };
      fuera.at(-1)!.push({ ...(que[nombre![0]!] ?? { tipo: 'grupo' }), nombre: nombre!, pasos });
    } else fuera.at(-1)!.push(llamada(trozo));
  }
  return fuera[0]!;
}

const escrita = (pasos: readonly Paso[]): string =>
  pasos
    .map(({ tipo, nombre = '', pasos: suyos, params }) => {
      if (suyos || tipo === 'grupo') return `${nombre}[${escrita(suyos ?? [])}]`;
      if (tipo === 'exposicion') return '.';
      const marca = Object.entries(SUELTAS).find(
        ([, p]) => p!.tipo === tipo && p!.params?.op === params?.op,
      );
      return (marca?.[0] ?? '') + nombre;
    })
    .join(' ');

function hecho(r: Receta, [que, ...con]: readonly unknown[]): Receta {
  const [n, m] = con as number[];
  const cuales = con as number[];
  switch (que) {
    case 'mover':
      return movida(r, n!, m as 1 | -1);
    case 'llevar':
      return llevada(r, n!, m!, con[2] as Donde);
    case 'sacar':
      return sacada(r, n!);
    case 'agrupar':
      return agrupadas(r, cuales)[0];
    case 'desagrupar':
      return desagrupada(r, n!);
    case 'duplicar':
      return duplicada(r, n!)[0];
    case 'anyadir':
      return anyadida(r, llamada(con[0] as string), m! < 0 ? null : m!);
    case 'detras':
      return conDetras(r, n!, llamada(con[1] as string));
    case 'quitar':
      return conSueltas(r, cuales, () => null);
    case 'enlazar':
      return enlazadas(r, cuales);
    case 'desenlazar':
      return desenlazada(r, n!);
    case 'aislar':
      return aislada(r, n!);
    case 'hasta':
      return hasta(r, n!);
    case 'hastaella':
      return hasta(r, n!, true);
    case 'conEstado':
      return conEstado(r, con[0] as string);
    case 'sinEstado':
      return sinEstado(r, con[0] as string);
    case 'aplicar':
      return aplicado(r, con[0] as string, (p) => p.nombre ?? '');
    case 'cambiar':
      return conSuelta(r, n!, (p) => ({ ...p, ...(con[1] as Partial<Paso>) }));
    default:
      throw new Error(`no sé hacer ${String(que)}`);
  }
}

test.each(
  casos.sitios as unknown as {
    antes: string;
    hace: unknown[];
    queda: string;
    puestos?: number[];
  }[],
)('las capas en su sitio: $antes, $hace', ({ antes, hace, queda, puestos }) => {
  const r = con(...leida(antes));
  let sale: Receta;
  if (puestos) {
    const [que, por, ...cuales] = hace as [string, string, ...number[]];
    const nuevas = leida(por).map((p) => (p.nombre === '_' ? null : p));
    const [hecha, salen] =
      que === 'reponer'
        ? repuestas(r, cuales, nuevas)
        : sustituidas(
            r,
            cuales,
            nuevas.filter((p) => p !== null),
          );
    sale = hecha;
    expect(salen).toEqual(puestos);
  } else sale = hecho(r, hace);
  expect(escrita(sale.pasos)).toBe(queda);
  expect(escrita(r.pasos)).toBe(antes);
  // La que se mueve sigue siendo la elegida.
  if (['mover', 'llevar', 'sacar'].includes(hace[0] as string)) {
    const { paso } = sueltasDe(r)[hace[1] as number]!;
    expect(sueltasDe(sale)[sitioDe(sale, paso)!]!.paso.nombre).toBe(paso.nombre!);
  }
});

test.each(casos.retoques)('la malla y la capa de retoque: $receta, desde $n', (c) => {
  const r = con(...leida(c.receta));
  const n = c.n < 0 ? null : c.n;
  expect(tandaDeLicuar(r, n)).toEqual(c.tanda);
  expect(capaDeRetoque(r, n) !== null).toBe(c.enretoque);
});

test.each(casos.recetas as unknown as CasoDeReceta[])(
  '$nombre',
  ({ receta, estados, hace, queda, quedan }) => {
    const sale = hecho({ version: 1, pasos: receta, ...(estados ? { estados } : {}) }, hace);
    expect(canonica(sale)).toBe(
      canonica({ version: 1, pasos: queda, ...(quedan ? { estados: quedan } : {}) }),
    );
  },
);
interface CasoDeReceta {
  nombre: string;
  receta: Paso[];
  estados?: Estado[];
  hace: unknown[];
  queda: Paso[];
  quedan?: Estado[];
}

test('un pincel sobre una parte de la máscara compuesta solo la cambia a ella', () => {
  const p = capa('invertir', {
    mascara: {
      tipo: 'compuesta',
      invertida: true,
      partes: [{ tipo: 'luces' }, { tipo: 'pincel', op: 'restar', trazos: [] }],
    },
  });
  const trazo = trazoDe([[0.5, 0.5]], 0.1, 0.5, false);
  const pintada = conParte(p, 1, (x) => ({
    ...x,
    mascara: { ...x.mascara!, trazos: [...x.mascara!.trazos!, trazo] },
  }));
  expect(pintada?.mascara).toEqual({
    tipo: 'compuesta',
    invertida: true,
    partes: [{ tipo: 'luces' }, { tipo: 'pincel', op: 'restar', trazos: [trazo] }],
  });
  expect(conParte(p, 1, () => null)).toBeNull();
});
