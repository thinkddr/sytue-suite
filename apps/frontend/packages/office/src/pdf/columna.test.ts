/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las cuentas de «Leer en una columna». Los casos de `testdata/refluido.json` son los mismos para
 * la nativa.
 */
import { expect, test } from 'bun:test';
import type { Pagina } from './api';
import {
  acotarLetra,
  altoEstimado,
  aparicion,
  esEscaneo,
  franjaDe,
  juntarLaPalabra,
  lasQueFaltan,
  marcasDe,
  paginaDibujada,
  pedazosDe,
  piezaEnLaFranja,
  piezasDe,
  sentidoDe,
  sitioDe,
  tamDe,
  type BloqueRefluido,
  type Caja,
} from './columna';

const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/certipdf/testdata/refluido.json', import.meta.url),
).json()) as {
  letra: { pide: number; es: number }[];
  tamanos: { tam: number; es: number }[];
  apariciones: { en: string; que: string; cual: number; es: [number, number] | null }[];
  escaneos: { que: string; tipos: string[]; caja: Caja; es: boolean }[];
};

const pagina = { numero: 1, ancho: 600, alto: 800, rotacion: 0, caja: [0, 0, 600, 800] } as Pagina;
const NINGUN_SITIO: Caja = [0, 0, 0, 0];
const p = (texto: string, caja: Caja = [0, 0, 10, 10], mas: Partial<BloqueRefluido> = {}) =>
  ({ tipo: 'P', caja, trozos: [{ texto }], ...mas }) as BloqueRefluido;

test('los casos que comparte con la nativa', () => {
  for (const x of casos.letra) expect(acotarLetra(x.pide)).toBe(x.es);
  for (const x of casos.tamanos) expect(tamDe({ tam: x.tam })).toBe(x.es);
  for (const x of casos.apariciones) expect(aparicion(x.en, x.que, x.cual)).toEqual(x.es);
  for (const x of casos.escaneos) {
    const bloques = x.tipos.map((tipo) => ({ tipo, caja: x.caja }));
    expect([x.que, esEscaneo(pagina, { pagina: 0, bloques })]).toEqual([x.que, x.es]);
  }
});

test('la página que no se ha podido leer no es un escaneo', () => {
  const dibujada = paginaDibujada(pagina);
  expect(dibujada).toEqual({ pagina: 0, bloques: [{ tipo: 'Figure', caja: [0, 0, 600, 800] }] });
  expect(esEscaneo(pagina, { ...dibujada, fallida: true })).toBe(false);
});

test('son piezas lo que tiene texto y lo que se dibuja, en el orden en que se leen', () => {
  const bloques: BloqueRefluido[] = [
    { ...p('con una figura'), bloques: [{ tipo: 'Figure', caja: [0, 0, 5, 5] }] },
    { tipo: 'L', caja: [0, 0, 9, 9], bloques: [p('uno'), { tipo: 'LI', caja: [0, 0, 1, 1] }] },
    { tipo: 'Figure', caja: NINGUN_SITIO },
    { tipo: 'Inventado', caja: [0, 0, 5, 5] },
    { tipo: 'TD', caja: [0, 0, 5, 5] },
  ];
  expect(piezasDe(bloques).map((x) => x.ruta)).toEqual(['0', '0.0', '1.0', '3']);
  expect(piezasDe(null)).toEqual([]);
});

test('el sentido de cada párrafo', () => {
  expect(sentidoDe('hola', false)).toBe('auto');
  expect(sentidoDe('مرحبا', true)).toBe('rtl');
  expect(sentidoDe('Sytue مرحبا', true)).toBe('rtl');
  expect(sentidoDe('Sytue ID', true)).toBe('ltr');
  expect(sentidoDe('12.', true)).toBe('rtl');
});

test('se piden primero las que se ven, y las de alrededor cuando van quedando pocas', () => {
  const con =
    (...hay: number[]) =>
    (n: number) =>
      hay.includes(n);
  expect(lasQueFaltan(3, 4, 100, con())).toEqual([3, 4, 5]);
  expect(lasQueFaltan(3, 3, 100, con(3))).toEqual([1, 2, 4, 5, 6, 7, 8]);
  expect(lasQueFaltan(3, 3, 100, con(1, 2, 3, 4, 5))).toEqual([]);
  expect(lasQueFaltan(3, 3, 100, con(1, 2, 3, 4))).toEqual([5, 6, 7, 8]);
  expect(lasQueFaltan(1, 1, 1, con(1))).toEqual([]);
  expect(lasQueFaltan(1, 90, 100, con())).toHaveLength(50);
});

test('lo que se cuenta que mide una página sin ver', () => {
  expect(altoEstimado([], 500)).toBe(700);
  expect(altoEstimado([100, 300], 500)).toBe(200);
});

test('de la página a la columna: lo primero que se lee de lo que asoma', () => {
  // Dos columnas de la hoja, con la primera entera antes que la segunda.
  const piezas = piezasDe([
    p('a', [50, 700, 250, 780]),
    p('b', [50, 300, 250, 690]),
    p('c', [300, 300, 550, 780]),
    p('sin sitio', NINGUN_SITIO),
  ]);
  const en = (desde: number, hasta: number) => {
    const x = piezaEnLaFranja(pagina, piezas, { desde, hasta });
    return x && [x.pieza.ruta, x.parte];
  };
  expect(en(0, 500)).toEqual(['0', 0]);
  expect(en(305, 700)).toEqual(['1', 0.5]);
  // Dos renglones seguidos se pisan un poco: asoma, pero no es por donde se iba.
  expect(en(97, 500)).toEqual(['1', 0]);
  expect(en(520, 700)).toBeNull();
  // Y al revés da la misma franja.
  expect(franjaDe(pagina, [50, 300, 250, 690], 0.5)).toEqual({ desde: 305, hasta: 500 });
});

test('de la columna a la página: el sitio de lo que se lee', () => {
  const piezas = piezasDe([p('a', [0, 90, 10, 100]), p('b', NINGUN_SITIO), p('c', [0, 0, 10, 80])]);
  expect(sitioDe(piezas, '0', 0.5, 0)).toEqual({ caja: [0, 90, 10, 100], parte: 0.5 });
  // Se ve su principio: es el de la página.
  expect(sitioDe(piezas, '0', 0, 8)).toBeUndefined();
  // Sin sitio, lo que va detrás.
  expect(sitioDe(piezas, '1', 0.5, 0)).toEqual({ caja: [0, 0, 10, 80], parte: 0 });
  expect(sitioDe(piezas, '9', 0, 0)).toBeUndefined();
  expect(sitioDe(piezas.slice(0, 2), '1', 0, 0)).toBeUndefined();
});

test('lo buscado, dentro de su pieza', () => {
  const leida = {
    pagina: 3,
    bloques: [p('un plazo y otro plazo', [0, 100, 100, 200]), p('sin sitio, plazo', NINGUN_SITIO)],
  };
  const h = (y: number, enPagina = 3) => ({
    pagina: enPagina,
    texto: 'plazo',
    zonas: [[10, y, 30, y + 10]] as Caja[],
  });
  const lista = [h(110, 2), h(180), h(120), h(900)];
  const marcas = marcasDe(leida, { lista, cual: 2 });
  expect([...marcas]).toEqual([
    [
      '0',
      [
        { desde: 3, hasta: 8, actual: false },
        { desde: 16, hasta: 21, actual: true },
      ],
    ],
  ]);
  expect(
    pedazosDe('zo y otro plazo', 6, marcas.get('0')!).map((x) => [x.texto, !!x.marca]),
  ).toEqual([
    ['zo', true],
    [' y otro ', false],
    ['plazo', true],
  ]);
  expect(pedazosDe('nada', 0, [])).toEqual([{ texto: 'nada' }]);
  // Lo que dice un comentario no se busca en la pieza que tiene debajo.
  expect(marcasDe(leida, { lista: [{ ...h(120), comentario: 0 }], cual: 0 }).size).toBe(0);
});

// Los mismos casos que `pdfrefluidounir_test.go`.
test('una palabra que empieza en una página y acaba en la siguiente se lee entera en la primera', () => {
  const bloque = (tipo: string): BloqueRefluido => ({ tipo, caja: NINGUN_SITIO });
  const p = (...textos: string[]): BloqueRefluido => ({
    ...bloque('P'),
    trozos: textos.map((texto, i) => ({ texto, ...(i % 2 === 1 ? { negrita: true } : {}) })),
  });
  const de = (tipo: string, ...bloques: BloqueRefluido[]) => ({ ...bloque(tipo), bloques });
  const nota = (b: BloqueRefluido) => ({ ...b, tipo: 'Note' });
  const pequena = (b: BloqueRefluido) => ({ ...b, tam: 0.8 });
  const punto = (rotulo: string, b: BloqueRefluido) => ({ ...b, tipo: 'LI', rotulo });
  const dice = (bloques: readonly BloqueRefluido[] | null): string =>
    (bloques ?? [])
      .map(
        (b) =>
          dice(b.bloques ?? null) +
          (b.trozos ?? []).map((x) => (x.negrita ? `*${x.texto}*` : x.texto)).join(''),
      )
      .join('|');
  const casos: [string, BloqueRefluido[] | null, BloqueRefluido[], string][] = [
    [
      'con guion',
      [p('Uno.'), p('La informa-')],
      [p('ción, dicha.'), p('Dos.')],
      'Uno.|La información,//dicha.|Dos.',
    ],
    [
      'con el guion que no se ve',
      [p('La informa\u00ad')],
      [p('ción dicha')],
      'La información//dicha',
    ],
    ['acaba el párrafo', [p('La informa-')], [p('ción.'), p('Dos.')], 'La información.//|Dos.'],
    [
      'la letra cambia a la mitad',
      [p('La ', 'informa-')],
      [p('ci', 'ón', ' dicha')],
      'La *informa*ci*ón*//dicha',
    ],
    [
      'con notas y figuras en medio',
      [p('La informa-'), pequena(p('La nota aca-')), nota(p('Otra no-'))],
      [de('Figure'), pequena(p('ba aquí')), p('ción dicha')],
      'La información|La nota aca-|Otra no-//|ba aquí|dicha',
    ],
    [
      'en una sección y en un punto',
      [de('Sect', de('L', punto('1.', p('Uno')), punto('2.', p('La informa-'))))],
      [de('Sect', de('L', punto('', p('ción dicha'))))],
      'Uno|La información//dicha',
    ],
    [
      'otro punto de la lista',
      [p('La informa-')],
      [de('L', punto('•', p('ción'))), p('ción')],
      'La informa-//ción|ción',
    ],
    [
      'un título',
      [p('La informa-')],
      [{ ...p('ción'), tipo: 'H1' }, p('ción')],
      'La informa-//ción|ción',
    ],
    ['tras una tabla', [p('La informa-'), de('Table')], [p('ción')], 'La informa-|//ción'],
    ['una raya', [p('Fin -')], [p('y sigue')], 'Fin -//y sigue'],
    ['con mayúscula', [p('Madrid-')], [p('Barcelona')], 'Madrid-//Barcelona'],
    ['sin nada que juntar', null, [p('ción')], '//ción'],
  ];
  for (const [nombre, una, otra, quedan] of casos) {
    const paginas = [
      { pagina: 0, bloques: una },
      { pagina: 1, bloques: otra },
    ] as const;
    const antes = `${dice(una)}//${dice(otra)}`;
    const juntas = juntarLaPalabra(...paginas);
    const [a, b] = juntas ?? paginas;
    expect(`${nombre}: ${dice(a.bloques)}//${dice(b.bloques)}`).toBe(`${nombre}: ${quedan}`);
    expect(juntas !== null).toBe(antes !== quedan);
    expect(juntarLaPalabra(a, b)).toBeNull();
    // Lo que se leyó se queda como estaba: quien ya lo pintó tiene que ver que ha cambiado.
    expect(`${dice(una)}//${dice(otra)}`).toBe(antes);
  }
});
