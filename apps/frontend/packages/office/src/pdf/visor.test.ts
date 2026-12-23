/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los casos de `testdata/visor.json`, los mismos que pasa la nativa
 * (`apps/fyne/apps/certipdf/visorlogica_test.go`).
 */
import { expect, test } from 'bun:test';
import {
  camposDeCapa,
  camposDeCartas,
  cartasCambiadas,
  cartasDe,
  comoRangos,
  duplicarCartas,
  enPapel,
  frasesDe,
  girarCartas,
  guardarSello,
  imagenesDelSvg,
  leerSitios,
  margenesDe,
  moverCartas,
  hojasDePoster,
  PAGINAS_POR_HOJA,
  PAPELES,
  paginasEscritas,
  posicionesDeCapa,
  primerHallazgo,
  quitarCartas,
  recordarSitio,
  saltar,
  seguirRastro,
  SIN_RASTRO,
  sufijoDeTrozo,
  textoDeSello,
  TOPE_SIN_MARGENES,
  trozosCada,
  trozosEscritos,
  type Capa,
  type ModoDeLectura,
  VELOCIDADES_DE_BAJADA,
  VELOCIDADES_DE_VOZ,
  type Rastro,
  type Sitio,
} from './visor';

type Cuatro = [number, number, number, number];
interface Paso {
  mover?: number[];
  hasta?: number;
  duplicar?: number[];
  quitar?: number[];
  girar?: number[];
  grados?: number;
}
const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/certipdf/testdata/visor.json', import.meta.url),
).json()) as {
  paginas: { escritas: string; total: number; son: number[] | null }[];
  rangos: { paginas: number[]; son: string }[];
  cada: { n: number; total: number; son: string[] | null }[];
  trozos: { escritos: string; total: number; son: string[] | null }[];
  cartas: {
    que: string;
    mostradas: number;
    total: number;
    pasos: Paso[];
    cambia: boolean;
    campos: Record<string, string>;
  }[];
  rastro: { que: string; pagina: number; pasos: string[]; van: (number | null)[] }[];
  sitios: { que: string; lista: Sitio[]; nuevo: Sitio; quedan: string[] }[];
  frases: { texto: string; son: string[] }[];
  sellos: { lista: string[]; nuevo: string; quedan: string[] }[];
  textoDeSello: { partes: string[]; es: string }[];
  margenes: { caja: Cuatro; zona: Cuatro; son: string }[];
  constantes: { bajada: number[]; voz: number[]; porHoja: number[]; papeles: number[][] };
  poster: {
    pagina: [number, number];
    papel: [number, number];
    escala: number;
    solape: number;
    hojas: number;
  }[];
  capas: {
    op: Capa;
    fichero?: boolean;
    posiciones: string[];
    campos: Record<string, string>;
    van: Record<string, string>;
  }[];
  imagenes: { que: string; svg: string; son: string[] }[];
  sufijos: { n: number; total: number; titulo: string; es: string }[];
  hallazgos: { paginas: number[]; desde: number; primero: number }[];
  tintas: { papel: ModoDeLectura; color: string; es: string }[];
};

test('las páginas escritas, los rangos y los trozos son los de la nativa', () => {
  for (const c of casos.paginas) expect(paginasEscritas(c.escritas, c.total)).toEqual(c.son);
  for (const c of casos.rangos) expect(comoRangos(c.paginas)).toBe(c.son);
  for (const c of casos.cada) expect(trozosCada(c.n, c.total)).toEqual(c.son);
  for (const c of casos.trozos) expect(trozosEscritos(c.escritos, c.total)).toEqual(c.son);
});

test('cada capa manda solo lo suyo', () => {
  for (const c of casos.capas) {
    expect(posicionesDeCapa(c.op, c.fichero)).toEqual(c.posiciones);
    expect(camposDeCapa(c.op, c.campos, c.fichero)).toEqual(c.van);
  }
});

test('el organizador pide lo que se ve en la cuadrícula', () => {
  for (const c of casos.cartas) {
    let cartas = cartasDe(c.mostradas);
    for (const p of c.pasos) {
      if (p.mover) cartas = moverCartas(cartas, new Set(p.mover), p.hasta!);
      if (p.duplicar) cartas = duplicarCartas(cartas, new Set(p.duplicar));
      if (p.quitar) cartas = quitarCartas(cartas, new Set(p.quitar));
      if (p.girar) cartas = girarCartas(cartas, new Set(p.girar), p.grados!);
    }
    expect({ que: c.que, campos: camposDeCartas(cartas, c.mostradas, c.total) }).toEqual({
      que: c.que,
      campos: c.campos,
    });
    expect(cartasCambiadas(cartas, c.mostradas)).toBe(c.cambia);
  }
});

test('el rastro vuelve y avanza', () => {
  for (const c of casos.rastro) {
    let rastro: Rastro = SIN_RASTRO;
    let pagina = c.pagina;
    const van = c.pasos.map((paso) => {
      if (paso.startsWith('ir ')) {
        const hacia = Number(paso.slice(3));
        rastro = saltar(rastro, pagina, hacia);
        pagina = hacia;
        return pagina;
      }
      const r = seguirRastro(rastro, pagina, paso === 'atras');
      if (!r) return null;
      ({ rastro, pagina } = r);
      return pagina;
    });
    expect({ que: c.que, van }).toEqual({ que: c.que, van: c.van });
  }
});

test('los sitios, las frases, los sellos y los márgenes', () => {
  for (const c of casos.sitios)
    expect(recordarSitio(c.lista, c.nuevo).map((s) => `${s.documento} ${s.pagina}`)).toEqual(
      c.quedan,
    );
  for (const c of casos.frases) expect(frasesDe(c.texto)).toEqual(c.son);
  for (const c of casos.sellos) expect(guardarSello(c.lista, c.nuevo)).toEqual(c.quedan);
  for (const c of casos.textoDeSello) expect(textoDeSello(...c.partes)).toBe(c.es);
  for (const c of casos.margenes) expect(margenesDe(c.caja, c.zona)).toBe(c.son);
  for (const c of casos.tintas) expect(enPapel(c.color, c.papel)).toBe(c.es);
  for (const c of casos.hallazgos)
    expect(
      primerHallazgo(
        c.paginas.map((pagina) => ({ pagina })),
        c.desde,
      ),
    ).toBe(c.primero);
});

test('las imágenes de una página, los nombres de los trozos y las velocidades', () => {
  for (const c of casos.imagenes)
    expect({ que: c.que, son: imagenesDelSvg(c.svg).map((i) => `${i.tipo} ${i.datos}`) }).toEqual({
      que: c.que,
      son: c.son,
    });
  for (const c of casos.sufijos) expect(sufijoDeTrozo(c.n, c.total, c.titulo)).toBe(c.es);
  expect<readonly number[]>(VELOCIDADES_DE_BAJADA).toEqual(casos.constantes.bajada);
  expect<readonly number[]>(VELOCIDADES_DE_VOZ).toEqual(casos.constantes.voz);
  expect<readonly number[]>(PAGINAS_POR_HOJA).toEqual(casos.constantes.porHoja);
  expect<readonly (readonly number[])[]>(Object.values(PAPELES)).toEqual(casos.constantes.papeles);
  for (const c of casos.poster)
    expect(hojasDePoster(...c.pagina, c.escala, c.papel, c.solape)).toBe(c.hojas);
  expect(hojasDePoster(50, 50, 1, [50, 50], 20)).toBe(Infinity);
});

test('lo que se guarda no crece sin fin, y lo que no se entiende no se lee', () => {
  const muchos = Array.from({ length: 150 }, (_, i) => ({
    documento: `/${i}.pdf`,
    pagina: 2,
    ajuste: 'ancho' as const,
    zoom: 1,
  }));
  expect(recordarSitio(muchos, muchos[149]!)).toHaveLength(100);
  expect(guardarSello(Array.from({ length: 30 }, String), 'x')).toHaveLength(12);
  expect([...guardarSello([], 'ñ'.repeat(500))[0]!]).toHaveLength(60);
  expect(leerSitios('nada')).toEqual([]);
  expect(leerSitios([null, 3, { documento: '/a.pdf' }, { ...muchos[0], zoom: 1e9 }])).toEqual([]);
  expect(leerSitios(muchos.slice(0, 1))).toEqual(muchos.slice(0, 1));
});

test('lo que se avisa antes de quitar los márgenes blancos es lo que admite el motor', async () => {
  const go = await Bun.file(
    new URL('../../../../../nucleo/pdf/pdfrecorte.go', import.meta.url),
  ).text();
  expect(go).toContain(`const MaxPaginasSinMargenes = ${TOPE_SIN_MARGENES}\n`);
});
