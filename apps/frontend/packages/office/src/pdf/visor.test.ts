/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los casos de `testdata/visor.json`, los mismos que pasa la nativa
 * (`apps/fyne/apps/certipdf/visorlogica_test.go`).
 */
import { expect, test } from 'bun:test';
import type { Marcador } from './api';
import {
  NIVELES,
  anadirMarcador,
  losQueSeVen,
  marcadorDeLaPagina,
  moverMarcador,
  quitarMarcador,
  sangrarMarcador,
  soltarMarcador,
  type ParteDeFila,
} from './arbolDelIndice';
import {
  camposDeCapa,
  camposDeCartas,
  cartasCambiadas,
  cartasDe,
  comoRangos,
  duplicarCartas,
  enPapel,
  girarCartas,
  invertirCartas,
  guardarSello,
  huecosDeSello,
  imagenesDelSvg,
  leerSitios,
  margenesDe,
  moverCartas,
  hojasDePoster,
  PAGINAS_POR_HOJA,
  PAPELES,
  paginasEscritas,
  paginasPedidas,
  posicionesDeCapa,
  primerHallazgo,
  quitarCartas,
  recordarSitio,
  recuadroEntre,
  saltar,
  seguirRastro,
  SIN_RASTRO,
  sufijoDeTrozo,
  sellosGuardados,
  type SelloPropio,
  textoDeSello,
  TOPE_SIN_MARGENES,
  trozosCada,
  trozosEscritos,
  type Capa,
  type ModoDeLectura,
  VELOCIDADES_DE_BAJADA,
  zoomDeRecuadro,
  type Rastro,
  type Sitio,
  acotarZoom,
  PASO_DE_ZOOM,
  porCiento,
  zoomDe,
  ZOOMS,
} from './visor';
import { trozosDe, VELOCIDADES_DE_VOZ } from '../voz/frases';
import { aLoAncho } from './anclaZoom';

type Cuatro = [number, number, number, number];
interface Paso {
  mover?: number[];
  hasta?: number;
  duplicar?: number[];
  invertir?: number[];
  quitar?: number[];
  girar?: number[];
  grados?: number;
}
const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/certipdf/testdata/visor.json', import.meta.url),
).json()) as {
  paginas: { escritas: string; total: number; son: number[] | null }[];
  pedidas: { texto: string; total: number; sinHojas?: boolean; son: number[] | null }[];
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
  sellosGuardados: { de: unknown; son: SelloPropio[] }[];
  sellos: { lista: string[]; nuevo: string; quedan: string[] }[];
  textoDeSello: {
    texto: string;
    pregunta?: string[];
    datos?: Record<string, string>;
    debajo?: string[];
    es: string;
  }[];
  margenes: { caja: Cuatro; rotacion?: number; zona: Cuatro; son: string }[];
  recuadros: {
    zoom: number;
    de: [number, number];
    a: [number, number];
    es: Cuatro;
    queda: number;
  }[];
  constantes: {
    bajada: number[];
    voz: number[];
    porHoja: number[];
    papeles: number[][];
    zooms: number[];
    paso: number;
  };
  anchos: { caja: Cuatro; pagina: [number, number]; giro: number; va: [number, number] }[];
  zooms: { porCiento: number; zoom: number; acotado: number }[];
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
  indice: {
    cambios: { hacer: string; lista: string; i?: number; queda: string | null; va?: number }[];
    soltar: {
      lista: string;
      i: number;
      en: number;
      parte: ParteDeFila;
      nivel: number;
      queda: string | null;
      va?: number;
    }[];
    seVen: { lista: string; son: number[] }[];
    pagina: { lista: string; pagina: number; es: number }[];
  };
};

test('las páginas escritas, los rangos y los trozos son los de la nativa', () => {
  for (const c of casos.paginas) expect(paginasEscritas(c.escritas, c.total)).toEqual(c.son);
  // La segunda y la tercera están apaisadas, y la última es cuadrada.
  const hojas = [1, 2, 2, 1, 1].map((ancho, i) => ({ ancho, alto: i === 0 || i === 3 ? 2 : 1 }));
  for (const c of casos.pedidas)
    expect(paginasPedidas(c.texto, c.total, c.sinHojas ? undefined : hojas)).toEqual(c.son);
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
      if (p.invertir) cartas = invertirCartas(cartas, new Set(p.invertir));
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
  for (const c of casos.frases) expect(trozosDe(c.texto).map((x) => x.texto)).toEqual(c.son);
  for (const c of casos.sellosGuardados) expect(sellosGuardados(c.de)).toEqual(c.son);
  for (const c of casos.sellos) {
    const lista = c.lista.map((texto) => ({ texto, hora: true }));
    const quedan = guardarSello(lista, { texto: c.nuevo, fecha: true });
    expect(quedan.map((s) => s.texto)).toEqual(c.quedan);
    if (c.quedan.length > 0 && c.nuevo.trim() !== '') expect(quedan[0]!.fecha).toBe(true);
  }
  for (const c of casos.textoDeSello) {
    expect(huecosDeSello(c.texto)).toEqual(c.pregunta ?? []);
    expect(textoDeSello(c.texto, new Map(Object.entries(c.datos ?? {})), ...(c.debajo ?? []))).toBe(
      c.es,
    );
  }
  for (const { caja, rotacion = 0, zona, son } of casos.margenes) {
    const [ancho, alto] = [caja[2] - caja[0], caja[3] - caja[1]];
    const mide = rotacion % 180 === 0 ? { ancho, alto } : { ancho: alto, alto: ancho };
    expect(margenesDe({ numero: 1, caja, rotacion, ...mide }, zona)).toBe(son);
  }
  for (const { zoom, de, a, es, queda } of casos.recuadros) {
    const ventana = { ancho: 800, alto: 600 };
    expect(recuadroEntre(ventana, de, a)).toEqual(es);
    expect(zoomDeRecuadro(zoom, ventana, es)).toBeCloseTo(queda, 9);
  }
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

test('lo que ocupa a lo ancho una página girada, y el tanto por ciento de un zoom', () => {
  for (const { caja, pagina, giro, va } of casos.anchos) {
    const [x, y, ancho, alto] = caja;
    expect(aLoAncho({ x, y, ancho, alto }, { ancho: pagina[0], alto: pagina[1] }, giro)).toEqual(
      va,
    );
  }
  for (const c of casos.zooms) {
    expect(zoomDe(c.porCiento)).toBeCloseTo(c.zoom, 6);
    expect(porCiento(c.zoom)).toBe(c.porCiento);
    expect(acotarZoom(c.zoom)).toBeCloseTo(c.acotado, 6);
  }
  expect<readonly number[]>(ZOOMS).toEqual(casos.constantes.zooms);
  expect(PASO_DE_ZOOM).toBeCloseTo(zoomDe(casos.constantes.paso), 9);
});

test('lo que se guarda no crece sin fin, y lo que no se entiende no se lee', () => {
  const muchos = Array.from({ length: 150 }, (_, i) => ({
    documento: `/${i}.pdf`,
    pagina: 2,
    ajuste: 'ancho' as const,
    zoom: 1,
  }));
  expect(recordarSitio(muchos, muchos[149]!)).toHaveLength(100);
  const treinta = Array.from({ length: 30 }, (_, i) => ({ texto: String(i) }));
  expect(guardarSello(treinta, { texto: 'x' })).toHaveLength(12);
  expect([...guardarSello([], { texto: 'ñ'.repeat(500) })[0]!.texto]).toHaveLength(160);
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

/** «.a+@3»: un punto por nivel, el nombre, + si está desplegado y @ con su página. */
const comoIndice = (lista: string): Marcador[] =>
  lista
    .split(' ')
    .filter(Boolean)
    .map((x) => {
      const [, puntos, titulo, mas, , pagina] = /^(\.*)(\w+)(\+?)(@(\d+))?$/.exec(x)!;
      return {
        titulo: titulo!,
        nivel: puntos!.length,
        abierto: mas === '+',
        pagina: Number(pagina ?? 1) - 1,
      };
    });
const comoLista = (ms: Marcador[], conPagina: boolean): string =>
  ms
    .map(
      (m) =>
        '.'.repeat(m.nivel) +
        m.titulo +
        (m.abierto ? '+' : '') +
        (conPagina ? `@${m.pagina + 1}` : ''),
    )
    .join(' ');

test('el índice, como en la nativa: mover, sangrar, quitar y añadir', () => {
  const hacer = (que: string, ms: Marcador[], i: number) => {
    if (que === 'subir') return moverMarcador(ms, i, -1);
    if (que === 'bajar') return moverMarcador(ms, i, 1);
    if (que === 'quitar') return { marcadores: quitarMarcador(ms, i), i };
    if (que.startsWith('anadir')) {
      const pagina = Number(que.slice('anadir '.length)) - 1;
      return anadirMarcador(ms, { titulo: 'N', nivel: 0, pagina, abierto: false });
    }
    const marcadores = sangrarMarcador(ms, i, que === 'sangrar' ? 1 : -1);
    return marcadores && { marcadores, i };
  };
  for (const c of casos.indice.cambios) {
    const antes = comoIndice(c.lista);
    const copia = structuredClone(antes);
    const r = hacer(c.hacer, antes, c.i ?? -1);
    const que = `${c.hacer} ${c.i ?? ''} en «${c.lista}»`;
    const queda = r && comoLista(r.marcadores, c.hacer.startsWith('anadir'));
    expect(`${que}: ${queda} ${r?.i}`).toBe(`${que}: ${c.queda} ${c.va}`);
    expect(antes).toEqual(copia);
  }
  for (const { queda, va, ...c } of casos.indice.soltar) {
    const antes = comoIndice(c.lista);
    const copia = structuredClone(antes);
    const r = soltarMarcador(antes, c.i, c.en, c.parte, c.nivel);
    expect([c, r && comoLista(r.marcadores, false), r?.i]).toEqual([c, queda, va]);
    expect(antes).toEqual(copia);
  }
  for (const c of casos.indice.seVen) {
    const ms = comoIndice(c.lista);
    expect(losQueSeVen(ms, (i) => ms[i]!.abierto === true)).toEqual(c.son);
  }
  for (const c of casos.indice.pagina)
    expect([c, marcadorDeLaPagina(comoIndice(c.lista), c.pagina - 1)]).toEqual([c, c.es]);
  // El motor no admite más.
  const hondo = Array.from({ length: NIVELES }, (_, nivel) => ({ nivel }));
  expect(sangrarMarcador([...hondo, { nivel: 1 }, { nivel: 1 }], NIVELES + 1, 1)).not.toBeNull();
  expect(sangrarMarcador([...hondo, { nivel: NIVELES - 1 }], NIVELES, 1)).toBeNull();
  const conUno = [...hondo, { nivel: 0 }];
  expect(soltarMarcador(conUno, NIVELES, NIVELES - 1, 'dentro', 0)).toBeNull();
  expect(soltarMarcador(conUno, NIVELES, NIVELES - 1, 'antes', 0)).not.toBeNull();
});
