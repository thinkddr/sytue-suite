/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las reglas de la portada con los MISMOS casos que `TestPortada…` de apps/fyne/apps/hub.
 */
import { afterAll, beforeAll, beforeEach, expect, test } from 'bun:test';
import { intlTag, LOCALES } from '@sytue/i18n';
import { filtrarActividad } from './activity.js';
import { agruparRepetidos, casaConTodo, sinLeerPorProducto } from './bandeja.js';
import {
  agendaPorDias,
  cuentaAtras,
  enlaceDeReunion,
  esDeEsosDias,
  rangoDe,
  rotuloDeHost,
  SEMANA_EN_DOMINGO,
  type Alcance,
} from './hoy.js';
import {
  alternarFijado,
  ciudadDe,
  componerRecientes,
  conBusqueda,
  desfaseDeDia,
  devolverReciente,
  guardarBusquedas,
  guardarRecientes,
  leerBusquedas,
  leerOrden,
  leerRecientes,
  leerRelojes,
  MAX_FIJADOS,
  moverApp,
  olvidarBusquedas,
  ordenarApps,
  quitarReciente,
  type Fijado,
} from './personal.js';
import { desdeDe, filtrosPedidos, periodoPedido, type Periodo } from './search.js';

const V = await Bun.file(
  new URL('../../../../../fyne/apps/hub/testdata/portada.json', import.meta.url),
).json();

const zonaDeAntes = process.env.TZ;
const almacen = new Map<string, string>();
beforeAll(() => {
  // Un `localStorage` de mentira con lo justo, incluido que sus claves se enumeren.
  globalThis.localStorage ??= new Proxy({} as Storage, {
    get: (_, k) =>
      k === 'getItem'
        ? (c: string) => almacen.get(c) ?? null
        : k === 'setItem'
          ? (c: string, v: string) => void almacen.set(c, v)
          : k === 'removeItem'
            ? (c: string) => void almacen.delete(c)
            : undefined,
    ownKeys: () => [...almacen.keys()],
    getOwnPropertyDescriptor: () => ({ enumerable: true, configurable: true }),
  });
});
beforeEach(() => almacen.clear());
afterAll(() => {
  if (zonaDeAntes === undefined) delete process.env.TZ;
  else process.env.TZ = zonaDeAntes;
});

test('unirse: solo https, sin usuario delante del host ni nada raro detrás', () => {
  for (const [crudo, host] of V.reuniones) {
    expect([crudo, enlaceDeReunion(crudo)?.host ?? null]).toEqual([crudo, host]);
  }
  expect(enlaceDeReunion(`https://a.example/${'x'.repeat(600)}`)).toBeNull();
  for (const [host, rotulo] of V.hosts) expect(rotuloDeHost(host)).toBe(rotulo);
});

test('hoy, mañana y esta semana, en la zona de la persona y con cambio de hora', () => {
  for (const [zona, ahora, idioma, alcance, from, to, dia, hasta] of V.rangos) {
    process.env.TZ = zona;
    const r = rangoDe(alcance as Alcance, new Date(ahora), idioma);
    expect([zona, ahora, alcance, r]).toEqual([
      zona,
      ahora,
      alcance,
      {
        from: new Date(from).toISOString(),
        to: new Date(to).toISOString(),
        dias: [dia, hasta],
      },
    ]);
  }
});

test('la semana empieza donde dice CLDR en los 26 idiomas', () => {
  for (const l of LOCALES) {
    const locale = new Intl.Locale(intlTag(l)) as Intl.Locale & {
      getWeekInfo?: () => { firstDay: number };
    };
    const primero = locale.getWeekInfo?.().firstDay;
    if (primero) expect([l, primero]).toEqual([l, SEMANA_EN_DOMINGO.includes(l) ? 7 : 1]);
  }
});

test('lo de todo el día es de los días que dice, no de los que pisa en UTC', () => {
  for (const [start, end, desde, hasta, quiero] of V.deEsosDias) {
    const e = { id: 'x', summary: 'x', start, ...(end ? { end } : {}), allDay: true };
    expect([start, end, esDeEsosDias(e, [desde, hasta])]).toEqual([start, end, quiero]);
  }
});

test('la semana se corta por días y lo que empezó antes va en el primero', () => {
  process.env.TZ = V.porDias.zona;
  const eventos = V.porDias.eventos.map((e: { id: string; start: string; allDay?: boolean }) => ({
    summary: e.id,
    allDay: false,
    ...e,
  }));
  expect(
    agendaPorDias(eventos, V.porDias.desde).map((d) => [d.dia, d.eventos.map((x) => x.id)]),
  ).toEqual(V.porDias.dias);
  // iCalendar escribe el día sin guiones.
  const compacto = { id: 'x', summary: 'x', start: '20261223', allDay: true };
  expect(agendaPorDias([compacto], V.porDias.desde)[0]?.dia).toBe('2026-12-23');
});

test('la cuenta atrás', () => {
  for (const [inicio, ahora, valor, unidad] of V.cuentas) {
    expect([inicio, cuentaAtras(inicio, new Date(ahora))]).toEqual([
      inicio,
      unidad ? { valor, unidad } : null,
    ]);
  }
});

test('el orden de las apps no esconde una nueva ni resucita una retirada', () => {
  for (const [hay, orden, quiero] of V.ordenes) expect(ordenarApps(hay, orden)).toEqual(quiero);
  for (const [lista, k, paso, quiero] of V.mover) expect(moverApp(lista, k, paso)).toEqual(quiero);
});

test('los avisos repetidos se juntan por elemento, tipo y organización', () => {
  expect(
    agruparRepetidos(V.repetidos.avisos as { id: string; source: 'docs'; title: string }[]).map(
      (g) => g.avisos.map((n) => n.id),
    ),
  ).toEqual(V.repetidos.grupos);
});

test('las insignias cuentan solo lo sin leer', () => {
  expect(
    sinLeerPorProducto([
      { source: 'mail', read: false },
      { source: 'mail', read: false },
      { source: 'mail', read: true },
      { source: 'docs', read: true },
    ]),
  ).toEqual({ mail: 2 });
});

test('buscar en lo cargado: todas las palabras, sin acentos ni mayúsculas', () => {
  for (const [q, texto, quiero] of V.textos) {
    expect([q, casaConTodo(q, texto)]).toEqual([q, quiero]);
  }
});

test('la actividad se acota por texto y periodo; sin fecha no se sabe si es de esos días', () => {
  const ahora = new Date('2026-12-22T10:00:00Z');
  const items = [
    { title: 'Acta', timestamp: Date.parse('2026-12-22T09:00:00Z') },
    { title: 'Acta vieja', timestamp: Date.parse('2026-10-01T09:00:00Z') },
    { title: 'Acta sin fecha' },
    { title: 'Otra', snippet: 'el acta', timestamp: Date.parse('2026-12-21T09:00:00Z') },
  ];
  const nombres = (f: Parameters<typeof filtrarActividad>[1]) =>
    filtrarActividad(items, f, ahora).map((x) => x.title);
  expect(nombres({})).toHaveLength(4);
  expect(nombres({ q: 'ACTA', periodo: 'semana' })).toEqual(['Acta', 'Otra']);
});

test('los periodos y los filtros de la URL son datos no confiables', () => {
  for (const [p, ahora, quiero] of V.periodos) {
    expect(desdeDe(p as Periodo, new Date(ahora))).toEqual(new Date(quiero));
  }
  for (const malo of [null, '', 'siglo', 'constructor', '__proto__']) {
    expect(periodoPedido(malo)).toBeUndefined();
  }
  expect(filtrosPedidos(new URLSearchParams('app=mail&periodo=mes'))).toEqual({
    app: 'mail',
    periodo: 'mes',
  });
  expect(filtrosPedidos(new URLSearchParams('app=inventada')).app).toBeUndefined();
});

test('las búsquedas recientes', () => {
  for (const [lista, q, quiero] of V.busquedas) expect(conBusqueda(lista, q)).toEqual(quiero);
  expect(conBusqueda(['a1'], 'x'.repeat(121))).toEqual(['a1']);
});

test('las búsquedas de otra persona no se quedan para quien entra después', () => {
  const ana = { sujeto: 'ana', org: 'acme' };
  const luis = { sujeto: 'luis', org: 'acme' };
  guardarBusquedas(ana, ['nómina']);
  guardarRecientes(ana, { fijados: [], quitados: ['mail:1'] });
  guardarBusquedas(luis, ['acta']);
  olvidarBusquedas(luis);
  expect([leerBusquedas(ana), leerBusquedas(luis)]).toEqual([[], ['acta']]);
  // Al cerrar sesión se van las de todos, y solo ellas.
  olvidarBusquedas(null);
  expect(leerBusquedas(luis)).toEqual([]);
  expect(leerRecientes(ana).quitados).toEqual(['mail:1']);
  // Y no se mezclan entre organizaciones de la misma persona.
  guardarBusquedas(ana, ['nómina']);
  expect(leerBusquedas({ sujeto: 'ana', org: 'otra' })).toEqual([]);
});

test('los relojes: ciudad, desfase y una zona que no existe', () => {
  for (const [aqui, ahora, zona, quiero] of V.relojes) {
    process.env.TZ = aqui;
    expect([zona, desfaseDeDia(zona, new Date(ahora))]).toEqual([zona, quiero]);
  }
  for (const [zona, ciudad] of V.ciudades) expect(ciudadDe(zona)).toBe(ciudad);
});

test('fijar y quitar de Reciente', () => {
  const de = (clave: string): Fijado => {
    const [source, id] = clave.split(':') as [Fijado['source'], string];
    return { source, id, title: clave, url: `/${id}` };
  };
  const { llegan, fijados, quitados, salenFijados, salenDetras, quitadosDeEstos } = V.recientes;
  const r = componerRecientes(llegan.map(de), { fijados: fijados.map(de), quitados });
  const claves = (l: { source: string; id: string }[]) => l.map((x) => `${x.source}:${x.id}`);
  expect(claves(r.fijados)).toEqual(salenFijados);
  expect(claves(r.resto)).toEqual(salenDetras);
  expect(r.quitados).toBe(quitadosDeEstos);

  // Fijar uno quitado lo devuelve; quitar uno fijado lo suelta; repetir lo deja como estaba.
  let v = quitarReciente({ fijados: [], quitados: [] }, de('docs:1'));
  v = alternarFijado(v, de('docs:1'));
  expect(v).toEqual({ fijados: [de('docs:1')], quitados: [] });
  expect(quitarReciente(v, de('docs:1'))).toEqual({ fijados: [], quitados: ['docs:1'] });
  expect(alternarFijado(v, de('docs:1')).fijados).toEqual([]);
  // «Deshacer» lo devuelve como estaba, sin llevarse lo que se haya quitado después.
  const despues = quitarReciente(quitarReciente(v, de('docs:1')), de('mail:9'));
  expect(devolverReciente(despues, de('docs:1'), true)).toEqual({
    fijados: [de('docs:1')],
    quitados: ['mail:9'],
  });
  expect(devolverReciente(despues, de('docs:1'), false)).toEqual({
    fijados: [],
    quitados: ['mail:9'],
  });
  for (let i = 0; i < 20; i++) v = alternarFijado(v, de(`mail:${i}`));
  expect(v.fijados).toHaveLength(MAX_FIJADOS);
});

test('lo guardado a medias o cambiado por otro no rompe ni se abre', () => {
  const de = { sujeto: 'ana', org: 'acme' };
  almacen.set('sytue-one:portada:apps:ana:acme', '{"orden":["mail",3,null],"ocultas":"x"}');
  expect(leerOrden(de)).toEqual({ orden: ['mail'], ocultas: [] });
  almacen.set('sytue-one:portada:relojes:ana:acme', '["Asia/Tokyo","Nada/De_Nada"]');
  expect(leerRelojes(de)).toEqual(['Asia/Tokyo']);
  almacen.set('sytue-one:portada:busquedas:ana:acme', '{rota');
  expect(leerBusquedas(de)).toEqual([]);
  const f = (url: string) => ({ id: url, source: 'docs', title: 'x', url });
  almacen.set(
    'sytue-one:portada:reciente:ana:acme',
    JSON.stringify({ fijados: [f('javascript:alert(1)'), f('//malo.example'), f('/d/1'), 7] }),
  );
  expect(leerRecientes(de).fijados.map((x) => x.url)).toEqual(['/d/1']);
});
