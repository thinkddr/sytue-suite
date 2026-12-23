/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los casos que la web y la app nativa cumplen igual: están en el `testdata/` de Fyne y su
 * espejo es `apps/fyne/apps/bases/compartidos_test.go`. Si uno cambia aquí, cambia allí.
 */
import { expect, test } from 'bun:test';
import type {
  BasesBase,
  BasesField,
  BasesRecord,
  BasesValue,
  BasesViewConfig,
} from '@sytue/api-clients/bases';
import { useT } from '../i18n/index.js';
import { ordenarBases } from './actividad.js';
import { copiaDeRegistro, ordenDeCreacion, reasignarConfig, reasignarFormula } from './copiar.js';
import { emparejar, leerCsv, registrosDeCsv } from './csv.js';
import { barrasDe } from './grafico.js';
import { plantilla, PLANTILLAS } from './plantillas.js';
import { celdasDe, planDeRelleno, planDeVaciado, rangoEntre, type CambioDeFila } from './rango.js';
import { baseDe, generalesDe, tablaDe, type OrdenBases } from './recuerdos.js';
import { calculosDe } from './resumen.js';
import { datosDeNombre } from './valores.js';

type Datos = Record<string, BasesValue>;
type Par = [number, number];
interface Lectura {
  que: string;
  crudo: string | null;
  queda: unknown;
}
interface Relleno {
  que: string;
  desde: Par;
  hasta: Par;
  cambios: Record<string, Datos>;
}

const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/bases/testdata/mejoras.json', import.meta.url),
).json()) as {
  campos: BasesField[];
  registros: BasesRecord[];
  generales: Lectura[];
  bases: Lectura[];
  tablas: Lectura[];
  csv: { que: string; texto: string; cabecera: string[] | null; filas: string[][] | null }[];
  emparejar: { que: string; cabecera: string[]; parejas: Record<string, number> }[];
  registros_csv: {
    parejas: Record<string, number>;
    filas: string[][];
    nuevos: Datos[];
    saltados: number;
  };
  ids: Record<string, string>;
  formulas: { de: string; a: string }[];
  config: { de: BasesViewConfig; a: BasesViewConfig };
  creacion: { que: string; campos: { id: string; formula?: string }[]; orden: string[] }[];
  copias: ({ registro: string } & ReturnType<typeof copiaDeRegistro>)[];
  barras: { reparto: string; suma: string; barras: [string, number][] }[];
  rangos: { que: string; a: Par; b: Par; desde: Par; hasta: Par; celdas: number }[];
  relleno: Relleno[];
  vaciado: Relleno[];
  calculos: { kind: BasesField['kind']; hay: string[] }[];
  orden_bases: {
    bases: BasesBase[];
    casos: { favoritas: string[]; orden: OrdenBases; quedan: string[] }[];
  };
  nombre: { que: string; campos: string[]; nombre: string; datos: Datos | null }[];
  plantillas: Record<string, { tabla: string; campos: [string, string][]; vistas: string[] }[]>;
};

const campo = (id: string): BasesField => casos.campos.find((c) => c.id === id)!;
const ids = new Map(Object.entries(casos.ids));
const celda = ([fila, col]: Par) => ({ fila, col });
const porRegistro = (cambios: CambioDeFila[]): Record<string, Datos> =>
  Object.fromEntries(cambios.map((c) => [c.registro.id, c.datos]));

test('lo que recuerda el dispositivo se lee igual en las dos', () => {
  for (const c of casos.generales) expect(generalesDe(c.crudo), c.que).toEqual(c.queda as never);
  for (const c of casos.bases) expect(baseDe(c.crudo), c.que).toEqual(c.queda as never);
  for (const c of casos.tablas) expect(tablaDe(c.crudo), c.que).toEqual(c.queda as never);
});

test('un CSV se lee, se empareja y se convierte igual en las dos', () => {
  for (const c of casos.csv) {
    const csv = leerCsv(c.texto);
    expect(csv?.cabecera ?? null, c.que).toEqual(c.cabecera);
    expect(csv?.filas ?? null, c.que).toEqual(c.filas);
  }
  for (const c of casos.emparejar)
    expect(emparejar(casos.campos, c.cabecera), c.que).toEqual(c.parejas);
  const { parejas, filas, nuevos, saltados } = casos.registros_csv;
  expect(registrosDeCsv(casos.campos, parejas, filas)).toEqual({ nuevos, saltados });
});

test('copiar una tabla reasigna los ids de sus fórmulas y sus vistas', () => {
  for (const c of casos.formulas) expect(reasignarFormula(c.de, ids)).toBe(c.a);
  expect(reasignarConfig(casos.config.de, ids)).toEqual(casos.config.a);
  for (const c of casos.creacion) {
    const campos = c.campos.map(
      (x) => ({ ...x, kind: x.formula ? 'formula' : 'text' }) as BasesField,
    );
    expect(
      ordenDeCreacion(campos).map((x) => x.id),
      c.que,
    ).toEqual(c.orden);
  }
  for (const { registro, ...queda } of casos.copias) {
    const r = casos.registros.find((x) => x.id === registro)!;
    expect(copiaDeRegistro(casos.campos, r, ids), registro).toEqual(queda);
  }
});

test('el gráfico reparte y suma igual en las dos', () => {
  for (const c of casos.barras)
    expect(
      barrasDe(campo(c.reparto), c.suma ? campo(c.suma) : null, casos.registros).map((b) => [
        b.valor,
        b.n,
      ]),
      `${c.reparto} ${c.suma}`,
    ).toEqual(c.barras);
});

test('un rango abarca, rellena y vacía lo mismo en las dos', () => {
  for (const c of casos.rangos) {
    const r = rangoEntre(celda(c.a), celda(c.b));
    expect(r, c.que).toEqual({ desde: celda(c.desde), hasta: celda(c.hasta) });
    expect(celdasDe(r), c.que).toBe(c.celdas);
  }
  const plan = (c: Relleno, f: typeof planDeRelleno) =>
    porRegistro(f(casos.campos, casos.registros, { desde: celda(c.desde), hasta: celda(c.hasta) }));
  for (const c of casos.relleno) expect(plan(c, planDeRelleno), c.que).toEqual(c.cambios);
  for (const c of casos.vaciado) expect(plan(c, planDeVaciado), c.que).toEqual(c.cambios);
});

test('el pie ofrece los mismos cálculos en las dos', () => {
  for (const c of casos.calculos)
    expect(calculosDe({ ...campo('nom'), kind: c.kind }) as string[], c.kind).toEqual(c.hay);
});

test('las favoritas van delante y el resto, en el orden elegido', () => {
  for (const c of casos.orden_bases.casos)
    expect(
      ordenarBases(casos.orden_bases.bases, c.favoritas, c.orden).map((b) => b.id),
      JSON.stringify(c),
    ).toEqual(c.quedan);
});

test('el registro que se crea al enlazar lleva el nombre donde se verá', () => {
  for (const c of casos.nombre) {
    // El campo numérico va solo o delante; el de texto acepta cualquier cosa.
    expect(datosDeNombre(c.campos.map(campo), c.nombre), c.que).toEqual(c.datos);
  }
});

test('las plantillas crean las mismas tablas, campos y vistas en las dos', () => {
  const t = useT('es');
  for (const cual of PLANTILLAS)
    expect(
      plantilla(cual, t).map((x) => ({
        tabla: x.tabla.name,
        campos: x.tabla.fields.map((c) => [c.name, c.kind]),
        vistas: x.vistas.map((v) => v.kind),
      })),
      cual,
    ).toEqual(casos.plantillas[cual] as never);
});
