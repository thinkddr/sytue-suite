/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Repasar el OCR: qué se manda, y que la lista siga valiendo cuando el documento cambia.
 */
import { describe, expect, test } from 'bun:test';
import type { Pagina } from './api';
import type { Zona } from './censurarBusqueda';
import {
  alReleer,
  alrededorDe,
  correcciones,
  decir,
  palabrasDe,
  siguienteSinMirar,
  sinMirar,
  yaGuardadas,
  type Palabra,
} from './repaso';

const palabra = (n: number, texto: string, pagina = 0) => ({
  n,
  texto,
  rect: [n * 10, pagina, n * 10 + 8, pagina + 5] as Zona,
});
const leidas = () =>
  palabrasDe({
    paginas: [
      { pagina: 0, palabras: [palabra(3, 'Zaragqza,'), palabra(7, '~'), palabra(9, 'cl')] },
      { pagina: 2, palabras: [palabra(7, 'nnoble', 2)] },
    ],
    siguiente: -1,
  });
const dichas = (lista: Palabra[], ...que: (string | undefined)[]) =>
  lista.map((p, i) => (que[i] === undefined ? p : decir(p, que[i]!)));

describe('lo que se manda', () => {
  test('solo lo que se ha dicho, con lo que ponía; darla por buena repite el texto', () => {
    expect(correcciones(dichas(leidas(), 'Zaragoza,', '', undefined, 'nnoble'))).toEqual([
      { pagina: 0, n: 3, era: 'Zaragqza,', texto: 'Zaragoza,' },
      { pagina: 0, n: 7, era: '~', texto: '' },
      { pagina: 2, n: 7, era: 'nnoble', texto: 'nnoble' },
    ]);
  });

  test('lo guardado no se manda otra vez, salvo que se cambie de idea', () => {
    const lista = dichas(leidas(), 'Zaragoza,');
    const [z] = yaGuardadas(lista, correcciones(lista));
    expect(correcciones([z!])).toEqual([]);
    expect(correcciones([decir(z!, 'Zaragoza,')])).toEqual([]);
    expect(correcciones([decir(z!, 'Zaragoza')])).toEqual([
      { pagina: 0, n: 3, era: 'Zaragoza,', texto: 'Zaragoza' },
    ]);
  });
});

describe('la lista después de guardar', () => {
  test('las quitadas se van, y las de detrás en su página corren un puesto', () => {
    const lista = dichas(leidas(), undefined, '');
    expect(yaGuardadas(lista, correcciones(lista)).map((p) => [p.pagina, p.n, p.texto])).toEqual([
      [0, 3, 'Zaragqza,'],
      [0, 8, 'cl'],
      [2, 7, 'nnoble'],
    ]);
  });

  test('lo que se dijo mientras se guardaba queda por guardar', () => {
    const antes = dichas(leidas(), 'Zaragosa,');
    const luego = dichas(antes, 'Zaragoza,', undefined, 'el');
    expect(correcciones(yaGuardadas(luego, correcciones(antes)))).toEqual([
      { pagina: 0, n: 3, era: 'Zaragosa,', texto: 'Zaragoza,' },
      { pagina: 0, n: 9, era: 'cl', texto: 'el' },
    ]);
  });

  test('al volver a leer se conserva lo dicho sin guardar, aunque la palabra sea otra en la cuenta', () => {
    const antes = dichas(leidas(), 'Zaragoza,', undefined, 'el');
    const ahora = leidas()
      .slice(1)
      .map((p) => ({ ...p, n: p.n - 1 }));
    expect(correcciones(alReleer(antes, ahora))).toEqual([
      { pagina: 0, n: 8, era: 'cl', texto: 'el' },
    ]);
  });
});

test('la siguiente sin mirar da la vuelta al llegar al final', () => {
  const lista = dichas(leidas(), undefined, 'x', 'el', 'noble');
  expect(siguienteSinMirar(lista, 2)?.texto).toBe('Zaragqza,');
  expect(siguienteSinMirar(leidas(), 1)?.texto).toBe('~');
  expect(siguienteSinMirar(dichas(leidas(), '', '', '', ''), 0)).toBeUndefined();
  expect(leidas().filter(sinMirar)).toHaveLength(4);
});

describe('el trozo de página', () => {
  const hoja = { ancho: 600, alto: 800, rotacion: 0, caja: [0, 0, 600, 800] } as unknown as Pagina;

  test('la palabra queda en medio y entera, por larga que sea', () => {
    const { palabra: c, zona } = alrededorDe(hoja, [250, 400, 350, 412], 2.4);
    expect(zona.x + zona.ancho / 2).toBeCloseTo(c.x + c.ancho / 2);
    expect(zona.y + zona.alto / 2).toBeCloseTo(c.y + c.alto / 2);
    expect(zona.ancho / zona.alto).toBeCloseTo(2.4);
    const larga = alrededorDe(hoja, [100, 400, 500, 412], 2.4);
    expect(larga.zona.ancho).toBeGreaterThan(400);
  });

  test('junto al borde no enseña lo de fuera, y si no cabe se centra la hoja', () => {
    const { zona } = alrededorDe(hoja, [2, 780, 30, 795], 2.4);
    expect([zona.x, zona.y]).toEqual([0, 0]);
    const ancha = alrededorDe(hoja, [0, 400, 600, 412], 2.4);
    expect(ancha.zona.x + ancha.zona.ancho / 2).toBeCloseTo(300);
  });
});
