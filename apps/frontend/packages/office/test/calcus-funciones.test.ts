/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las funciones de Calcus que comparten reglas con la app nativa, contra los VECTORES
 * COMPARTIDOS (`vectores/calcus-funciones.json`, que Go recorre en
 * `apps/fyne/calcus/funciones_test.go`).
 *   cd apps/frontend && bun test packages/office/test/calcus-funciones.test.ts
 */
import { describe, expect, test } from 'bun:test';
import { Engine, FormulaError, type CellValue } from '@sytue/formula/motor';
import v from './vectores/calcus-funciones.json';
import { chartView, discontinuo } from '../src/editor/sheets/Chart';
import { celdasEspeciales, vecinaEspecial } from '../src/editor/sheets/especial';
import { estadisticasDeColumna } from '../src/editor/sheets/estadisticas';
import {
  altoGirado,
  conEstiloDeCelda,
  esEstiloCelda,
  fundirBorde,
  saneaBorde,
} from '../src/editor/sheets/formatoHoja';
import {
  A1,
  buildCondDecor,
  parseRangeRef,
  rawText,
  sanitizeChartSpec,
  sanitizeCondRule,
  sanitizeDataValidation,
  transposeRefs,
  type RangeRect,
} from '../src/editor/sheets/format';
import {
  alternarCasillas,
  conCasillas,
  formatoDe,
  moverFilas,
  pegarBloque,
  pegarEspecial,
  pintarFormato,
  rellenarArrastrando,
  rellenarSerie,
} from '../src/editor/sheets/operaciones';
import { moverRango } from '../src/editor/sheets/mover-rango';
import { conForma } from '../src/editor/sheets/forma';
import { filasOrdenadas, pareceCabecera, saneaOrden } from '../src/editor/sheets/ordenar';
import { operarCelda, saneaPegado, type Operacion } from '../src/editor/sheets/pegado';
import { esPeriodo, tramoDePeriodo } from '../src/editor/sheets/periodos';
import { conHojaOculta, conHojaVisible } from '../src/editor/sheets/pestana';
import { dependientes, precedentes } from '../src/editor/sheets/rastreo';
import { sinCola } from '../src/editor/sheets/rejilla';
import {
  saneaSerie,
  serieSugerida,
  textosDeSerie,
  valoresDeSerie,
} from '../src/editor/sheets/serie';
import { tendencia } from '../src/editor/sheets/tendencia';
import type {
  CellBorder,
  CellStyle,
  ChartTrend,
  DataValidation,
  SheetData,
  SheetModel,
} from '../src/editor/types';
import type { ClaseEspecial } from '../src/editor/sheets/especial';

const rango = (s: string): RangeRect => parseRangeRef(s)!;
const celda = (s: string): { c: number; r: number } => ({ c: rango(s).c1, r: rango(s).r1 });
const comoRef = (x: RangeRect): string =>
  x.c1 === x.c2 && x.r1 === x.r2 ? A1(x.c1, x.r1) : `${A1(x.c1, x.r1)}:${A1(x.c2, x.r2)}`;
const valorDe = (x: unknown): CellValue =>
  typeof x === 'object' && x !== null
    ? new FormulaError((x as { error: '#DIV/0!' }).error)
    : (x as CellValue);

type HojaVector = {
  cells: Record<string, string>;
  styles: Record<string, CellStyle>;
  formats: NonNullable<SheetData['formats']>;
  merges?: string[];
};
const hojaDe = (h: unknown): SheetData => ({ name: 'H', ...(h as HojaVector) });
/** Lo que se compara de una hoja: sus tres mapas, vacíos si no están. */
const mapas = (s: SheetData) => ({
  cells: s.cells,
  styles: s.styles ?? {},
  formats: s.formats ?? {},
});
const motorDe = (s: SheetData) => {
  const e = new Engine();
  for (const [ref, html] of Object.entries(s.cells)) e.setCell('H', ref, rawText(html));
  return (c: number, r: number): CellValue => e.getValue('H', A1(c, r));
};
const ocultas = (xs: readonly number[]) => (r: number) => xs.includes(r);

describe('vectores compartidos con la app nativa', () => {
  test('periodos de fechas', () => {
    for (const x of v.periodos) {
      if (!esPeriodo(x.p)) throw new Error(x.p);
      expect(tramoDePeriodo(x.p, x.hoy)).toEqual(x.sale as [number, number]);
    }
  });

  test('series', () => {
    for (const x of v.series)
      expect(valoresDeSerie(x.inicio, saneaSerie(x.orden)!, x.n)).toEqual(x.sale);
    for (const x of v.textos)
      expect(textosDeSerie(x.inicio, x.paso, x.n, v.listas)).toEqual(x.sale);
    for (const x of v.sugeridas)
      expect(serieSugerida(x.a, x.b, x.fecha) as unknown).toEqual(x.sale);
  });

  test('ordenar por varias columnas y si hay cabecera', () => {
    for (const x of v.ordenes) {
      const claves = saneaOrden({ keys: x.claves }, { c1: 0, r1: 0, c2: 1, r2: 9 })!.keys;
      const filas = x.filas as CellValue[][];
      expect(
        filasOrdenadas(
          filas.map((_, i) => i),
          claves,
          (c, r) => filas[r]![c]!,
        ),
      ).toEqual(x.sale);
    }
    for (const x of v.cabeceras) {
      const filas = x.filas as CellValue[][];
      const rc = { c1: 0, r1: 0, c2: filas[0]!.length - 1, r2: filas.length - 1 };
      expect(pareceCabecera(rc, (c, r) => filas[r]![c]!)).toBe(x.sale);
    }
  });

  test('la orden de ordenar se sanea: claves de dentro y sin repetir', () => {
    const rc = { c1: 0, r1: 0, c2: 2, r2: 9 };
    const keys = [{ col: 1 }, { col: 1, desc: true }, { col: 7 }, { col: 0, desc: true }];
    expect(saneaOrden({ keys }, rc)).toEqual({
      header: false,
      keys: [{ col: 1 }, { col: 0, desc: true }],
    });
    expect(saneaOrden({ header: true, keys: [{ col: 9 }] }, rc)).toBeNull();
  });

  test('una columna entera no arrastra un millón de celdas vacías', () => {
    for (const x of v.colas) {
      const u = celda(x.ultima);
      expect(sinCola(rango(x.rango), u.c, u.r)).toEqual(rango(x.sale));
    }
  });

  test('ir a especial', () => {
    const h = v.especialesHoja;
    for (const x of v.especiales) {
      const sale = celdasEspeciales(
        h.cells,
        rango(h.rango),
        x.clase as ClaseEspecial,
        (c, r) => h.errores.includes(A1(c, r)),
        (c, r) => (x.saltar as string[]).includes(A1(c, r)),
      );
      expect(sale.map((p) => A1(p.c, p.r))).toEqual(x.sale);
    }
    for (const x of v.vecinas)
      expect(vecinaEspecial(x.celdas.map(celda), celda(x.desde), x.dir as 1 | -1)).toBe(x.sale);
  });

  test('operar al pegar y transponer una fórmula', () => {
    for (const x of v.operar) expect(operarCelda(x.hay, x.copiado, x.op as Operacion)).toBe(x.sale);
    for (const x of v.transpuestas)
      expect(transposeRefs(x.formula, celda(x.de), celda(x.a))).toBe(x.sale);
  });

  test('estadísticas de columna', () => {
    for (const x of v.estadisticas)
      expect(estadisticasDeColumna(x.valores.map(valorDe)) as unknown).toEqual(x.sale);
  });

  test('línea de tendencia', () => {
    for (const x of v.tendencias) {
      const sale = tendencia(x.xs, x.ys, x.tipo as ChartTrend, x.periodo, x.en);
      if (x.sale === null) expect(sale).toBeNull();
      else {
        expect(sale).toHaveLength(x.sale.length);
        x.sale.forEach((n, i) => {
          if (n === null) expect(sale![i]).toBeNull();
          else expect(sale![i]).toBeCloseTo(n, 8);
        });
      }
    }
    for (const x of v.discontinuos)
      expect(discontinuo(x.pts.map((p) => ({ x: p[0]!, y: p[1]! })))).toBe(x.sale);
  });

  test('la tendencia pintada en cada tipo de gráfico', () => {
    for (const x of v.graficos) {
      const get = motorDe(hojaDe({ cells: x.cells }));
      const vista = chartView(sanitizeChartSpec(x.spec)!, get, 'Otros', (n) => `T ${n}`);
      const trazos = vista.scene.marks.flatMap((m) =>
        m.k === 'path'
          ? [
              {
                stroke: m.stroke,
                sw: m.sw,
                discontinuo: m.d.lastIndexOf('M') > 0,
                ...(m.title ? { title: m.title } : {}),
              },
            ]
          : [],
      );
      expect(trazos as unknown).toEqual(x.trazos);
    }
  });

  test('bordes por lado y estilos de celda', () => {
    const rc = { c1: 1, r1: 1, c2: 3, r2: 3 };
    for (const x of v.bordes)
      expect(
        fundirBorde(x.previo as CellBorder | undefined, saneaBorde(x.orden)!, x.c, x.r, rc),
      ).toEqual(x.sale as CellBorder | null);
    for (const x of v.estilos) {
      if (!esEstiloCelda(x.estilo)) throw new Error(x.estilo);
      expect(conEstiloDeCelda(x.previo as CellStyle | undefined, x.estilo)).toEqual(
        x.sale as CellStyle | null,
      );
    }
    for (const x of v.girados) expect(altoGirado(x.ancho, x.alto, x.grados)).toBe(x.sale);
  });

  test('rastrear precedentes y dependientes', () => {
    const { hojas, nombres, casos } = v.rastreo;
    const libro = { hojas: hojas.map((h) => h.name), activa: 0, nombres };
    for (const x of casos) {
      const de = celda(x.de);
      const cells = hojas[0]!.cells as Record<string, string>;
      const sale =
        x.tipo === 'prec'
          ? precedentes(cells[x.de]!, de, libro)
          : dependientes(
              hojas as unknown as { cells: Record<string, string> }[],
              de,
              libro,
              (h, ref) => h === 0 && (x.ocultas as string[]).includes(ref),
            );
      expect({ aqui: sale.aqui.map(comoRef), fuera: sale.fuera }).toEqual({
        aqui: x.aqui,
        fuera: x.fuera,
      });
    }
  });

  test('formato condicional por la media y por fechas, con su marca', () => {
    for (const x of v.condicionales) {
      const celdas = x.celdas as unknown as Record<string, CellValue>;
      const reglas = x.reglas.map((r) => sanitizeCondRule(r)!);
      const sale = buildCondDecor(
        reglas,
        (c, r) => celdas[A1(c, r)] ?? '',
        () => false,
        46378,
      );
      expect(Object.fromEntries(sale) as unknown).toEqual(x.sale);
    }
  });
});

describe('los cambios de la hoja, enteros', () => {
  test('copiar formato', () => {
    for (const x of v.pintar) {
      const s = hojaDe(x.hoja);
      const o = formatoDe(s, rango(x.origen));
      const sale = pintarFormato(s, o, rango(x.elegido), ocultas(x.filasOcultas));
      expect(mapas(sale.hoja) as unknown).toEqual(x.sale);
      expect(comoRef(sale.rect)).toBe(x.rect);
    }
  });

  test('pegado especial', () => {
    for (const x of v.pegar) {
      const s = hojaDe(x.hoja);
      const valor = motorDe(s);
      const de = rango(x.origen);
      const copiado = Array.from({ length: de.r2 - de.r1 + 1 }, (_, i) =>
        Array.from({ length: de.c2 - de.c1 + 1 }, (_, j) => {
          const ref = A1(de.c1 + j, de.r1 + i);
          const val = valor(de.c1 + j, de.r1 + i);
          return {
            raw: s.cells[ref] ?? '',
            valor: String(val),
            num: typeof val === 'number' ? val : null,
            fmt: s.formats?.[ref] ?? null,
            style: s.styles?.[ref] ?? null,
          };
        }),
      );
      const sale = pegarEspecial(
        s,
        copiado,
        { c: de.c1, r: de.r1 },
        celda(x.ancla),
        saneaPegado(x.orden)!,
        valor,
        ocultas(x.filasOcultas),
      );
      if ('error' in sale) expect(sale.error as string).toBe(x.error!);
      else {
        expect(mapas(sale.hoja) as unknown).toEqual(x.sale);
        expect(comoRef(sale.rect)).toBe(x.rect!);
        expect(sale.saltadas).toBe(x.saltadas!);
      }
    }
  });

  test('cortar y pegar es mover', () => {
    for (const x of v.cortes) {
      const libro = { active: 0, ...x.libro } as unknown as SheetModel;
      const { c, r } = celda(x.ancla);
      const sale = moverRango(libro, x.de, rango(x.rango), { hoja: x.a, c, r });
      expect(sale as unknown, x.nota).toEqual(x.sale && { active: 0, ...x.sale });
    }
  });

  test('pegar un bloque en lo elegido', () => {
    for (const x of v.bloques) {
      const s = { ...hojaDe(x.hoja), ...(x.hoja.merges ? { merges: x.hoja.merges } : {}) };
      const de = rango(x.copiado);
      const tapada = ocultas(x.filasOcultas ?? []);
      const filas = Array.from({ length: de.r2 - de.r1 + 1 }, (_, i) => de.r1 + i).filter(
        (r) => !tapada(r),
      );
      const celdas = filas.map((r) =>
        Array.from({ length: de.c2 - de.c1 + 1 }, (_, j) => {
          const ref = A1(de.c1 + j, r);
          return {
            raw: s.cells[ref] ?? '',
            valor: '',
            num: null,
            fmt: s.formats?.[ref] ?? null,
            style: s.styles?.[ref] ?? null,
          };
        }),
      );
      const merges = (x.hoja.merges ?? []).filter((m) => {
        const f = rango(m);
        return f.c1 >= de.c1 && f.r1 >= de.r1 && f.c2 <= de.c2 && f.r2 <= de.r2;
      });
      const sale = pegarBloque(s, { c0: de.c1, filas, celdas, merges }, rango(x.elegido), x.todo);
      const { cells, styles, formats, merges: quedan } = sale.hoja;
      expect(
        { cells, styles, formats, ...(quedan ? { merges: quedan } : {}) } as unknown,
        x.nota,
      ).toEqual(x.sale);
      expect(comoRef(sale.rect), x.nota).toBe(x.rango);
    }
  });

  test('rellenar arrastrando', () => {
    for (const x of v.arrastres) {
      const s = hojaDe(x.hoja as HojaVector);
      const destino = rango(x.destino);
      const sale = rellenarArrastrando(
        s,
        rango(x.origen),
        destino,
        x.serie,
        motorDe(s),
        v.listas,
        ocultas(x.filasOcultas ?? []),
      );
      const suyas = Object.entries(sale.cells).filter(([ref]) => {
        const { c, r } = celda(ref);
        return c >= destino.c1 && c <= destino.c2 && r >= destino.r1 && r <= destino.r2;
      });
      expect(Object.fromEntries(suyas) as unknown, x.nota).toEqual(x.sale);
    }
  });

  test('rellenar una serie', () => {
    for (const x of v.rellenar) {
      const s = hojaDe(x.hoja);
      const sale = rellenarSerie(
        s,
        rango(x.rango),
        saneaSerie(x.orden)!,
        motorDe(s),
        v.listas,
        ocultas(x.filasOcultas),
      );
      if ('error' in sale) expect(sale.error as string).toBe(x.error!);
      else {
        expect(mapas(sale.hoja) as unknown).toEqual(x.sale);
        expect(comoRef(sale.rect)).toBe(x.rect!);
      }
    }
  });

  test('la marca de forma: solo donde hay un campo que una nativa sin actualizar borraría', () => {
    const anterior = new Set(v.formas.nativaAnterior);
    for (const x of v.formas.casos) {
      const m = { active: 0, sheets: [{ name: 'H', ...x.hoja } as unknown as SheetData] };
      const sale = conForma(m);
      expect([x.nota, sale.sheets[0]!.forma ?? 0]).toEqual([x.nota, x.sale]);
      // Es una clave que aquella no conoce, y sin nada nuevo no hay ninguna.
      const ajenas = Object.keys(sale.sheets[0]!).filter((k) => !anterior.has(k));
      expect([x.nota, ajenas.length > 0]).toEqual([x.nota, x.sale > 0]);
      if (x.sale === 0) expect(JSON.stringify(sale)).toBe(JSON.stringify(m));
    }
  });

  test('mover las filas ordenadas, las casillas y las hojas ocultas', () => {
    for (const x of v.mover)
      expect(
        mapas(moverFilas(hojaDe(x.hoja), rango(x.rango), x.orden, x.destinos)) as unknown,
      ).toEqual(x.sale);
    for (const x of v.casillas) {
      const validations = x.validaciones.map((d) => sanitizeDataValidation(d)!);
      const s: SheetData = { name: 'H', cells: {}, validations };
      expect(conCasillas(s, rango(x.rango), x.tenia).validations).toEqual(
        x.sale as DataValidation[],
      );
    }
    for (const x of v.alternar)
      expect(
        alternarCasillas({ name: 'H', cells: x.cells }, x.celdas.map(celda)) as unknown,
      ).toEqual(x.sale);
    for (const x of v.hojas) {
      const m = {
        active: x.activa,
        sheets: Array.from({ length: x.n }, (_, i) => ({
          name: `H${i}`,
          cells: {},
          ...((x.ocultas as number[]).includes(i) ? { hidden: true as const } : {}),
        })),
      };
      const sale = (x.op === 'ocultar' ? conHojaOculta : conHojaVisible)(m, x.i);
      expect({
        ocultas: sale.sheets.flatMap((s, i) => (s.hidden ? [i] : [])),
        activa: sale.active,
      }).toEqual(x.sale);
    }
  });
});
