/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la web y la app nativa calculan igual, con los casos del `testdata/` de Fyne
 * (`apps/fyne/apps/erp/compartido_test.go`): vistas y columnas, calendario, ventas aparcadas
 * y los CSV del libro.
 */
import { afterAll, beforeAll, describe, expect, test } from 'bun:test';
import type { Asiento, Mayor, Modelo, Registro, SaldoCuenta } from '../components/tipos.js';
import {
  revisarAparcada,
  sumarCantidades,
  type AvisoAparcada,
  type LineaAparcada,
} from './aparcadas.js';
import { diaDe, diasDelMes, repartirEnDias, sumarMeses } from './calendario.js';
import { csvDelBalance, csvDelDiario, csvDelMayor, diarioEntero } from './libro-csv.js';
import {
  claveRecuerdo,
  columnasGuardadas,
  columnasVisibles,
  conVista,
  MAX_VISTAS,
  SIN_FILTRO,
  vistaAplicable,
  vistasDe,
  type Vista,
} from './vistas.js';

const casos = async <T>(nombre: string): Promise<T> =>
  (await Bun.file(
    new URL(`../../../../../fyne/apps/erp/testdata/${nombre}.json`, import.meta.url),
  ).json()) as T;

function registro(id: string, data: Registro['data'], mas: Partial<Registro> = {}): Registro {
  return { id, modelo: 'x', etiqueta: '', data, creado_en: '', editado_en: '', ...mas };
}

describe('vistas guardadas y columnas', async () => {
  const c = await casos<{
    modelo: Omit<Modelo, 'estados'> & { estados: string[] };
    vistas: { nombre: string; crudo: string; vistas: Vista[] }[];
    aplicables: { nombre: string; vista: Vista; queda: Vista }[];
    columnas: { nombre: string; crudo: string; visibles: string[] }[];
  }>('recuerdos');
  const modelo = {
    ...c.modelo,
    estados: c.modelo.estados.map((valor) => ({ valor, etiqueta: valor })),
  } as Modelo;
  for (const v of c.vistas)
    test(`vistas: ${v.nombre}`, () => expect(vistasDe(v.crudo || null)).toEqual(v.vistas));
  for (const a of c.aplicables)
    test(`aplicar: ${a.nombre}`, () => expect(vistaAplicable(a.vista, modelo)).toEqual(a.queda));
  for (const k of c.columnas)
    test(`columnas: ${k.nombre}`, () =>
      expect(columnasVisibles(modelo, columnasGuardadas(k.crudo || null))).toEqual(k.visibles));

  test('guardar con un nombre que ya está la sustituye en su sitio, y hay un tope', () => {
    const v = (nombre: string, q = ''): Vista => ({
      nombre,
      q,
      estado: '',
      orden: '',
      asc: false,
      filtro: SIN_FILTRO,
    });
    expect(conVista([v('a'), v('b')], v('a', 'x')).map((o) => o.nombre + o.q)).toEqual(['ax', 'b']);
    let muchas: Vista[] = [];
    for (let i = 0; i <= MAX_VISTAS; i++) muchas = conVista(muchas, v(`v${i}`));
    expect([muchas.length, muchas[0]!.nombre]).toEqual([MAX_VISTAS, 'v1']);
  });

  test('son de la persona, de su organización y del modelo', () => {
    const claves = new Set(
      [
        ['vistas', { id: 'ana', tenant: 'acme' }, 'gasto'],
        ['vistas', { id: 'ana', tenant: 'otra' }, 'gasto'],
        ['vistas', { id: 'luis', tenant: 'acme' }, 'gasto'],
        ['vistas', { id: 'ana', tenant: 'acme' }, 'nomina'],
        ['columnas', { id: 'ana', tenant: 'acme' }, 'gasto'],
      ].map(([q, u, m]) =>
        claveRecuerdo(q as 'vistas', u as { id: string; tenant: string }, m as string),
      ),
    );
    expect(claves.size).toBe(5);
  });
});

describe('calendario', async () => {
  const c = await casos<{
    zona: string;
    dias: { valor: string; dia: string }[];
    meses: { mes: string; suma: number; es: string }[];
    rejillas: { mes: string; dias: number; primero: string; ultimo: string }[];
    reparto: {
      mes: string;
      registros: { id: string; fecha_inicio: string; fecha_fin: string }[];
      por_dia: Record<string, string[]>;
      sin_fecha: number;
    };
  }>('calendario');
  const antes = process.env.TZ;
  beforeAll(() => void (process.env.TZ = c.zona));
  afterAll(() => {
    if (antes === undefined) delete process.env.TZ;
    else process.env.TZ = antes;
  });

  test('el día de cada fecha es el del huso de quien mira', () => {
    for (const d of c.dias) expect([d.valor, diaDe(d.valor)]).toEqual([d.valor, d.dia]);
  });
  test('meses y rejillas de lunes a domingo', () => {
    for (const m of c.meses) expect(sumarMeses(m.mes, m.suma)).toBe(m.es);
    for (const r of c.rejillas) {
      const dias = diasDelMes(r.mes);
      expect([dias.length, dias[0], dias.at(-1)]).toEqual([r.dias, r.primero, r.ultimo]);
    }
  });
  test('un registro sale en todos los días que ocupa', () => {
    const { porDia, sinFecha } = repartirEnDias(
      c.reparto.registros.map(({ id, ...data }) => registro(id, data)),
      diasDelMes(c.reparto.mes),
    );
    const llenos = Object.fromEntries(
      [...porDia].filter(([, rs]) => rs.length > 0).map(([d, rs]) => [d, rs.map((r) => r.id)]),
    );
    expect(llenos).toEqual(c.reparto.por_dia);
    expect(sinFecha).toBe(c.reparto.sin_fecha);
  });
});

describe('ventas aparcadas', async () => {
  const c = await casos<{
    cantidades: { suma: string[]; es: string }[];
    revisiones: {
      nombre: string;
      lineas: LineaAparcada[];
      productos: {
        id: string;
        etiqueta: string;
        estado: string;
        precio_con_iva: number;
        tipo_iva: string;
      }[];
      existencias: Record<string, string>;
      quedan: { producto: string; cantidad: number }[];
      avisos: AvisoAparcada[];
    }[];
  }>('aparcadas');
  test('sumar existencias no pierde decimales', () => {
    for (const s of c.cantidades) expect(sumarCantidades(s.suma)).toBe(s.es);
  });
  for (const r of c.revisiones)
    test(r.nombre, () => {
      const { lineas, avisos } = revisarAparcada(
        { id: 'v', cuando: '', cliente: '', nombreCliente: '', lineas: r.lineas },
        new Map(
          r.productos.map(({ id, etiqueta, estado, ...data }) => [
            id,
            registro(id, data, { etiqueta, estado }),
          ]),
        ),
        new Map(Object.entries(r.existencias)),
      );
      expect(lineas.map((l) => ({ producto: l.producto.id, cantidad: l.cantidad }))).toEqual(
        r.quedan,
      );
      expect(avisos).toEqual(r.avisos);
    });
});

describe('CSV del libro', async () => {
  const c = await casos<{
    diario: { cabecera: string[]; asientos: Asiento[]; csv: string };
    balance: { cabecera: string[]; cuentas: SaldoCuenta[]; csv: string };
    mayor: { cabecera: string[]; apuntes: Mayor['apuntes']; csv: string };
  }>('libro_csv');
  test('neutraliza las fórmulas y deja sumables los importes negativos', () => {
    expect(csvDelDiario(c.diario.cabecera, c.diario.asientos)).toBe(c.diario.csv);
    expect(
      csvDelBalance(c.balance.cabecera, {
        cuentas: c.balance.cuentas,
        total_debe: 0,
        total_haber: 0,
      }),
    ).toBe(c.balance.csv);
    expect(csvDelMayor(c.mayor.cabecera, { apuntes: c.mayor.apuntes } as Mayor)).toBe(c.mayor.csv);
  });

  /** Un servicio de mentira con `n` asientos el MISMO día, de `pagina` en `pagina`. */
  function servicio(n: number, pagina: number, ignoraTras = false): { pedidas: string[] } {
    const pedidas: string[] = [];
    globalThis.fetch = ((url: string) => {
      pedidas.push(url);
      const q = new URL(url, 'https://erp.example').searchParams;
      const tras = ignoraTras ? '' : (q.get('tras') ?? '');
      const desde = tras ? Number(tras) + 1 : 0;
      const asientos = Array.from({ length: Math.min(pagina, n - desde) }, (_, i) => ({
        id: String(desde + i),
      }));
      return Promise.resolve(Response.json({ asientos: asientos.length ? asientos : null }));
    }) as unknown as typeof fetch;
    return { pedidas };
  }
  const original = globalThis.fetch;
  afterAll(() => void (globalThis.fetch = original));

  test('un día con 450 asientos sale entero, sin huecos ni repetidos', async () => {
    const { pedidas } = servicio(450, 200);
    const todos = await diarioEntero({ desde: '2026-11-01', hasta: '2026-11-30' });
    expect(todos.map((a) => a.id)).toEqual(Array.from({ length: 450 }, (_, i) => String(i)));
    expect(pedidas).toHaveLength(4);
    expect(pedidas[1]).toContain('tras=199');
    expect(pedidas[1]).toContain('desde=2026-11-01');
  });

  test('un servicio que repite página se nota: no se entrega un libro mal', async () => {
    servicio(450, 200, true);
    await expect(diarioEntero({})).rejects.toThrow('repetido');
  });
});
