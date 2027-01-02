/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se le hace a una lista y a una ficha con un servicio de mentira: aquí no sale
 * ningún correo ni se registra ninguna factura. Se mira lo que se PIDE al servicio, que es
 * donde está el daño posible: mandar dos veces un recordatorio, crear una rectificativa sin
 * preguntar o dejar una tarjeta donde el servicio no la ha puesto.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render, type JSX } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import { useT as traducir } from '../i18n/index.js';
import { SIN_FILTRO, type FiltroCampo } from '../lib/vistas.js';
import { AltasContext } from './AltasContext.js';
import { AvisoDuplicado } from './AvisoDuplicado.js';
import { CalendarioRegistros } from './CalendarioRegistros.js';
import { AntiguedadCartera, PrevisionCobros } from './Cartera.js';
import { Ficha, Lista } from './ErpApp.js';
import { RecordatoriosLote } from './RecordatoriosLote.js';
import { Relacionados } from './Relacionados.js';
import { hoyISO } from './Seguimiento.js';
import { TableroEtapas } from './TableroEtapas.js';
import type { Modelo, Registro } from './tipos.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
const t = traducir('es');
const original = globalThis.fetch;
let host: HTMLDivElement;

interface Pedida {
  metodo: string;
  ruta: string;
  consulta: URLSearchParams;
  cuerpo: unknown;
}
let pedidas: Pedida[] = [];
/** Lo que contesta el servicio: un cuerpo, un código con su error, o un corte de red. */
type Respuesta = object | { http: number; codigo: string } | Error;
let contestar: (p: Pedida) => Respuesta | undefined = () => undefined;

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  localStorage.clear();
  pedidas = [];
  contestar = () => undefined;
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), 'https://erp.example.test');
    const p: Pedida = {
      metodo: init?.method ?? 'GET',
      ruta: url.pathname.replace('/api/', ''),
      consulta: url.searchParams,
      cuerpo: typeof init?.body === 'string' ? JSON.parse(init.body) : null,
    };
    pedidas.push(p);
    const r = contestar(p) ?? { registros: [], por_estado: {}, total: 0 };
    if (r instanceof Error) throw r;
    if ('http' in r && 'codigo' in r)
      return new Response(JSON.stringify({ error: { code: r.codigo, message: 'x' } }), {
        status: r.http as number,
      });
    return new Response(JSON.stringify(r), { status: 200 });
  }) as typeof fetch;
});
afterEach(async () => {
  await act(async () => render(null, host));
  host.remove();
  document.body.innerHTML = '';
  globalThis.fetch = original;
});

const pintar = (que: JSX.Element): Promise<void> =>
  act(async () => render(<ToastProvider>{que}</ToastProvider>, host));
const reposo = (): Promise<void> =>
  act(async () => {
    for (let i = 0; i < 12; i++) await new Promise((r) => setTimeout(r, 0));
  });
function boton(rotulo: string): HTMLButtonElement {
  const b = [...document.querySelectorAll<HTMLButtonElement>('button')].findLast(
    (x) => x.textContent?.trim() === rotulo || x.getAttribute('aria-label') === rotulo,
  );
  if (!b) throw new Error(`No está el botón «${rotulo}»`);
  return b;
}
const pulsar = async (rotulo: string): Promise<void> => {
  await act(async () => boton(rotulo).click());
  await reposo();
};
const escribir = (sel: string, valor: string): Promise<void> =>
  act(async () => {
    const el = document.querySelector<HTMLInputElement | HTMLSelectElement>(sel);
    if (!el) throw new Error(`No está ${sel}`);
    el.value = valor;
    el.dispatchEvent(
      new Event(el instanceof HTMLSelectElement ? 'change' : 'input', { bubbles: true }),
    );
  });
// Por el evento y no por el botón: happy-dom da por malo el `step` de 121,50.
const enviarDialogo = (): Promise<void> =>
  act(async () => {
    document
      .querySelector('[role="dialog"] form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
  });
const enviadas = (ruta: RegExp): Pedida[] =>
  pedidas.filter((p) => p.metodo === 'POST' && ruta.test(p.ruta));

const facturas: Modelo = {
  clave: 'factura_venta',
  modulo: 'facturacion',
  etiqueta: 'Facturas de venta',
  numerado: true,
  contable: false,
  campos: [
    { clave: 'cliente', tipo: 'relacion', etiqueta: 'Cliente', modelo: 'contacto' },
    { clave: 'total', tipo: 'dinero', etiqueta: 'Total' },
    { clave: 'vencimiento', tipo: 'fecha', etiqueta: 'Vencimiento' },
  ],
  lista: ['ref', 'cliente', 'total', 'estado'],
  estados: ['borrador', 'confirmado', 'pagado', 'anulado'].map((valor) => ({
    valor,
    etiqueta: valor,
  })),
};
function registro(modelo: string, id: string, data: Registro['data'], estado?: string): Registro {
  return {
    id,
    modelo,
    ref: id.toUpperCase(),
    etiqueta: `Nombre de ${id}`,
    data,
    ...(estado ? { estado } : {}),
    creado_en: '2026-11-01T00:00:00Z',
    editado_en: '2026-11-01T00:00:00Z',
  };
}
const factura = (id: string, vencimiento: string, total = 12_100, estado = 'confirmado') =>
  registro('factura_venta', id, { total, vencimiento, cliente: `c-${id}` }, estado);

// --- Recordatorios -----------------------------------------------------------

/** Un servicio que apunta en el historial lo que envía, como el de verdad. */
function correoDeMentira(correos: Record<string, string>): Record<string, object[]> {
  const historial: Record<string, object[]> = {};
  contestar = (p) => {
    const [, id = '', que] = p.ruta.split('/');
    if (que === 'historial') return { historial: historial[id] ?? [] };
    if (que === 'enviar' && p.metodo === 'GET')
      return { para: correos[id] ?? '', enviable: true, disponible: true };
    if (que === 'enviar') {
      (historial[id] ??= []).push({
        id: `n${historial[id].length + 1}`,
        tipo: 'nota',
        texto: `Enviado a ${correos[id]}`,
        creado_en: new Date().toISOString(),
      });
      return { enviada: true };
    }
    return undefined;
  };
  return historial;
}
const lote = (marcadas: Registro[]): Promise<void> =>
  pintar(
    <RecordatoriosLote marcadas={marcadas} etiquetas={{}} locale="es" t={t} onCerrar={() => {}} />,
  );

test('el lote solo escribe a las vencidas con saldo y con correo, y antes las enseña', async () => {
  const historial = correoDeMentira({ f1: 'ana@example.test', f5: 'eva@example.test' });
  historial['f5'] = [
    {
      id: 'n0',
      tipo: 'nota',
      texto: 'Enviado a eva@example.test',
      creado_en: new Date().toISOString(),
    },
  ];
  await lote([
    factura('f1', '2020-01-01'),
    factura('f2', '2020-01-01'), // sin correo
    factura('f3', '2999-01-01'), // no ha vencido
    factura('f4', '2020-01-01', 12_100, 'pagado'), // ya no debe nada
    factura('f5', '2020-01-01'), // ya se le escribió hoy
  ]);
  await reposo();
  const texto = document.body.textContent ?? '';
  expect(texto).toContain('ana@example.test');
  expect(texto).toContain(t('remind.withoutEmail', { count: 1 }));
  expect(texto).toContain(t('remind.skipped', { count: 2 }));
  expect(texto).toContain(t('remind.today'));
  // Abrir la lista no manda nada.
  expect(enviadas(/./)).toEqual([]);

  await pulsar(t('remind.batchSend', { count: 1 }));
  expect(enviadas(/enviar$/).map((p) => p.ruta)).toEqual(['factura_venta/f1/enviar']);
  expect(enviadas(/enviar$/)[0]?.cuerpo).toMatchObject({
    para: 'ana@example.test',
    recordatorio: true,
  });
  expect(document.body.textContent).toContain(t('remind.result', { sent: 1, failed: 0 }));
});

test('tras un corte no se escribe dos veces a quien ya lo recibió', async () => {
  const historial = correoDeMentira({ f1: 'ana@example.test', f2: 'eva@example.test' });
  const servicio = contestar;
  let cortar = true;
  contestar = (p) => {
    if (p.metodo === 'POST' && cortar) {
      // Al de f1 le llega y se pierde la respuesta; el de f2 no sale.
      if (p.ruta.includes('f1')) servicio(p);
      return new TypeError('Failed to fetch');
    }
    // Recién cortada la red, tampoco se puede mirar el historial.
    if (cortar && p.ruta.endsWith('historial') && enviadas(/./).length > 0)
      return new TypeError('Failed to fetch');
    return servicio(p);
  };
  await lote([factura('f1', '2020-01-01'), factura('f2', '2020-01-01')]);
  await reposo();
  await pulsar(t('remind.batchSend', { count: 2 }));
  expect(document.body.textContent).toContain(t('remind.result', { sent: 0, failed: 2 }));
  expect(document.body.textContent).toContain(t('remind.unknown'));

  cortar = false;
  await pulsar(t('action.retry'));
  expect(enviadas(/f1\/enviar$/)).toHaveLength(1);
  expect(enviadas(/f2\/enviar$/)).toHaveLength(2);
  expect(historial['f1']).toHaveLength(1);
  expect(document.body.textContent).toContain(t('remind.result', { sent: 2, failed: 0 }));
});

test('un 502 sin el código del servicio no dice que no saliera', async () => {
  correoDeMentira({ f1: 'ana@example.test', f2: 'eva@example.test' });
  const servicio = contestar;
  // El de f1 lo corta lo que hay por medio; el de f2 lo rechaza el servidor de correo.
  contestar = (p) =>
    p.metodo === 'POST'
      ? { http: 502, codigo: p.ruta.includes('f1') ? '' : 'correo_no_enviado' }
      : servicio(p);
  await lote([factura('f1', '2020-01-01'), factura('f2', '2020-01-01')]);
  await reposo();
  await pulsar(t('remind.batchSend', { count: 2 }));
  const motivos = [...document.querySelectorAll('[data-recordatorio="fallo"]')].map(
    (f) => f.textContent ?? '',
  );
  expect(motivos[0]).toContain(t('remind.unknown'));
  expect(motivos[1]).toContain(t('send.failed'));
});

// --- Rectificativa -----------------------------------------------------------

const nada = (): void => {};
function ficha(r: Registro, extra: Partial<Parameters<typeof Ficha>[0]> = {}): JSX.Element {
  return (
    <AltasContext.Provider value={{ puedeCrear: () => true, crear: nada }}>
      <Ficha
        modelo={facturas}
        registro={r}
        semilla={null}
        etiquetas={{}}
        locale="es"
        enPapelera={false}
        facturae={false}
        requisitos={null}
        soloLectura={false}
        onTareas={nada}
        onCerrar={nada}
        onDuplicar={nada}
        onConvertido={nada}
        onGuardado={nada}
        onInvalidar={nada}
        t={t}
        {...extra}
      />
    </AltasContext.Provider>
  );
}

test('la rectificativa se pregunta, avisa de la que ya hay y se enseña como borrador', async () => {
  const borrador = factura('r2', '', -12_100, 'borrador');
  contestar = (p) => {
    if (p.ruta === 'factura_venta' && p.consulta.get('campo') === 'rectifica')
      return { registros: [factura('r1', '', -12_100, 'borrador')] };
    if (p.ruta === 'factura_venta/f1/rectificar') return borrador;
    return undefined;
  };
  const abiertas: Registro[] = [];
  await pintar(ficha(factura('f1', '2020-01-01'), { onConvertido: (r) => abiertas.push(r) }));
  await pulsar(t('rectify.action'));
  expect(document.body.textContent).toContain(t('rectify.already', { list: 'R1' }));
  expect(enviadas(/rectificar/)).toEqual([]);
  await pulsar(t('rectify.create'));
  expect(enviadas(/./).map((p) => [p.ruta, p.cuerpo])).toEqual([
    ['factura_venta/f1/rectificar', { fecha: hoyISO() }],
  ]);
  expect(abiertas).toEqual([borrador]);
});

test('un borrador, una anulada y quien solo lee no tienen rectificativa que crear', async () => {
  const hay = (): boolean =>
    [...host.querySelectorAll('button')].some((b) => b.textContent === t('rectify.action'));
  await pintar(ficha(factura('f1', '', 12_100, 'pagado')));
  expect(hay()).toBe(true);
  for (const estado of ['borrador', 'anulado']) {
    await act(async () => render(null, host));
    await pintar(ficha(factura('f1', '', 12_100, estado)));
    expect(hay()).toBe(false);
  }
  await act(async () => render(null, host));
  await pintar(ficha(factura('f1', '', 12_100, 'pagado'), { soloLectura: true }));
  expect(hay()).toBe(false);
});

test('Alt+↓ y Alt+↑ van a la fila de al lado, también con el cursor en un campo', async () => {
  const pasos: string[] = [];
  await pintar(
    ficha(factura('f1', ''), { onAnterior: null, onSiguiente: () => pasos.push('siguiente') }),
  );
  expect(boton(t('form.previous')).disabled).toBe(true);
  const tecla = (key: string): Promise<void> =>
    act(async () => {
      host
        .querySelector('input')!
        .dispatchEvent(new KeyboardEvent('keydown', { key, altKey: true, bubbles: true }));
    });
  await tecla('ArrowDown');
  await tecla('ArrowUp');
  expect(pasos).toEqual(['siguiente']);
});

// --- Tablero y calendario ----------------------------------------------------

const tickets: Modelo = {
  ...facturas,
  clave: 'ticket',
  modulo: 'soporte',
  etiqueta: 'Tickets',
  campos: [{ clave: 'asunto', tipo: 'texto', etiqueta: 'Asunto' }],
  lista: ['ref', 'asunto', 'estado'],
  estados: [
    { valor: 'nuevo', etiqueta: 'Nuevo' },
    { valor: 'hecho', etiqueta: 'Hecho' },
  ],
};
const enColumna = (estado: string): string[] =>
  [...host.querySelectorAll(`[data-etapa="${estado}"] [data-tarjeta]`)].map(
    (e) => e.getAttribute('data-tarjeta') ?? '',
  );

test('la tarjeta que el servicio rechaza vuelve a su etapa y se dice por qué', async () => {
  let rechaza = true;
  contestar = (p) => {
    if (p.metodo === 'POST' && rechaza) return { http: 403, codigo: 'sin_verbo_aprobar' };
    if (p.metodo === 'POST') return registro('ticket', 't1', {}, 'hecho');
    return p.consulta.get('estado') === 'nuevo'
      ? { registros: [registro('ticket', 't1', { asunto: 'Impresora' }, 'nuevo')], siguiente: 'c' }
      : { registros: [] };
  };
  let movidas = 0;
  await pintar(
    <TableroEtapas
      modelo={tickets}
      acotado={{ q: 'impre' }}
      porEstado={{ nuevo: 7 }}
      columnas={tickets.lista}
      soloLectura={false}
      revision={0}
      locale="es"
      t={t}
      onAbrir={nada}
      onMovido={() => movidas++}
    />,
  );
  await reposo();
  expect(enColumna('nuevo')).toEqual(['t1']);
  // Lo que no se ha traído también está en esa etapa.
  expect(host.querySelector('[data-etapa="nuevo"]')?.textContent).toContain('1 / 7');

  const mover = async (): Promise<void> => {
    await pulsar(t('board.moveCard', { name: 'Nombre de t1' }));
    expect(document.body.querySelector('[role="menu"]')).not.toBeNull();
    await pulsar(t('form.moveTo', { state: 'Hecho' }));
    expect(document.body.querySelector('[role="menu"]')).toBeNull();
  };
  await mover();
  expect(enColumna('nuevo')).toEqual(['t1']);
  expect(enColumna('hecho')).toEqual([]);
  expect(host.textContent).toContain(t('error.code.actionNotAllowed'));
  expect(movidas).toBe(0);

  rechaza = false;
  await mover();
  expect(enColumna('hecho')).toEqual(['t1']);
  expect(movidas).toBe(1);
  expect(enviadas(/estado$/).map((p) => p.cuerpo)).toEqual([
    { estado: 'hecho' },
    { estado: 'hecho' },
  ]);
});

test('el calendario que no ha podido leerlo todo lo dice', async () => {
  const eventos: Modelo = {
    ...tickets,
    clave: 'evento',
    campos: [{ clave: 'fecha_inicio', tipo: 'fechahora', etiqueta: 'Empieza' }],
  };
  let hayMas = true;
  contestar = () => ({
    registros: [
      registro('evento', 'e1', { fecha_inicio: `${hoyISO()}T10:00:00Z` }),
      registro('evento', 'e2', {}),
    ],
    ...(hayMas ? { siguiente: 'otra' } : {}),
  });
  const calendario = (revision: number): Promise<void> =>
    pintar(
      <CalendarioRegistros
        modelo={eventos}
        acotado={{}}
        revision={revision}
        locale="es"
        t={t}
        onAbrir={nada}
      />,
    );
  await calendario(0);
  await reposo();
  await reposo();
  await reposo();
  expect(host.textContent).toContain(t('data.partial', { n: 2 }));
  expect(host.textContent).toContain(t('calendar.undated', { count: 1 }));
  expect(host.querySelector(`[data-dia="${hoyISO()}"]`)?.textContent).toContain('Nombre de e1');
  hayMas = false;
  await calendario(1);
  await reposo();
  expect(host.textContent).not.toContain(t('data.partial', { n: 2 }));
});

// --- Filtro, vistas y columnas -----------------------------------------------

function lista(filtro: FiltroCampo, onFiltro: (f: FiltroCampo) => void): JSX.Element {
  return (
    <Lista
      modelo={facturas}
      pagina={{ registros: [factura('f1', '2999-01-01')] }}
      cargando={false}
      masCargando={false}
      busqueda="ana"
      estado="confirmado"
      orden={null}
      papelera={false}
      filtro={filtro}
      onFiltro={onFiltro}
      persona={{ id: 'p1', tenant: 'o1' }}
      locale="es"
      onBuscar={nada}
      onEstado={nada}
      onOrden={nada}
      onPapelera={nada}
      onAbrir={nada}
      onNueva={nada}
      onMas={nada}
      onInvalidar={nada}
      puedeAccion={() => true}
      soloLectura={false}
      revision={0}
      t={t}
    />
  );
}

test('el filtro por importe viaja en céntimos, y acota el recuento y la exportación', async () => {
  const puestos: FiltroCampo[] = [];
  await pintar(lista(SIN_FILTRO, (f) => puestos.push(f)));
  await pulsar(t('list.filterByField'));
  await escribir('[role="dialog"] select', 'total');
  await escribir('#filtro-total', 'mucho');
  await enviarDialogo();
  expect(document.body.textContent).toContain(t('list.filterInvalid'));
  expect(puestos).toEqual([]);
  await escribir('#filtro-total', '121.50');
  await enviarDialogo();
  expect(puestos).toHaveLength(1);
  expect(puestos[0]).toMatchObject({ campo: 'total', valor: '12150' });

  pedidas = [];
  await pintar(lista(puestos[0]!, (f) => puestos.push(f)));
  const cuenta = pedidas.find((p) => p.ruta === 'factura_venta/estadisticas');
  expect(cuenta?.consulta.get('campo')).toBe('total');
  expect(cuenta?.consulta.get('valor')).toBe('12150');
  const href = host.querySelector<HTMLAnchorElement>('a[href*="/export"]')!.getAttribute('href')!;
  expect(new URL(href, 'https://x.test').searchParams.get('valor')).toBe('12150');
  // El aspa quita el filtro, y solo el filtro.
  await act(async () =>
    host.querySelector<HTMLButtonElement>('button[aria-label*="Quitar el filtro"]')!.click(),
  );
  expect(puestos.at(-1)).toEqual(SIN_FILTRO);
});

test('las vistas y las columnas se guardan por persona, organización y modelo', async () => {
  const cabeceras = (): string =>
    [...host.querySelectorAll('thead th')].map((th) => th.textContent?.trim()).join('|');
  await pintar(lista(SIN_FILTRO, nada));
  expect(cabeceras()).toContain('Total');
  await pulsar(t('columns.title'));
  await act(async () =>
    [...document.querySelectorAll<HTMLLabelElement>('[role="dialog"] label')]
      .find((l) => l.textContent?.trim() === 'Total')!
      .querySelector('input')!
      .click(),
  );
  await pulsar(t('action.close'));
  expect(cabeceras()).not.toContain('Total');

  await pulsar(t('views.title'));
  await escribir('[role="dialog"] input', 'Lo de Ana');
  await enviarDialogo();
  expect(Object.keys(localStorage).sort()).toEqual([
    'sytue.erp.columnas:p1:o1:factura_venta',
    'sytue.erp.vistas:p1:o1:factura_venta',
  ]);
  expect(JSON.parse(localStorage.getItem('sytue.erp.vistas:p1:o1:factura_venta')!)).toEqual([
    {
      nombre: 'Lo de Ana',
      q: 'ana',
      estado: 'confirmado',
      orden: '',
      asc: false,
      filtro: SIN_FILTRO,
    },
  ]);
});

// --- Relacionados y duplicados -------------------------------------------------

test('lo relacionado sale del catálogo, y un módulo sin permiso no estropea el resto', async () => {
  const gastos: Modelo = { ...facturas, clave: 'gasto', etiqueta: 'Gastos' };
  contestar = (p) =>
    p.ruta === 'gasto'
      ? { http: 403, codigo: 'sin_permiso' }
      : { registros: [factura('f1', '')], siguiente: 'mas' };
  const vistas: [string, FiltroCampo][] = [];
  await pintar(
    <Relacionados
      registro={registro('contacto', 'ana', {})}
      modelos={[facturas, gastos, tickets]}
      t={t}
      onAbrir={nada}
      onVerTodos={(m, f) => vistas.push([m.clave, f])}
    />,
  );
  // Plegado no pide nada: serían tantas consultas como modelos por cada ficha que se abre.
  expect(pedidas).toEqual([]);
  await act(async () => {
    const d = host.querySelector('details')!;
    d.open = true;
    d.dispatchEvent(new Event('toggle'));
  });
  await reposo();
  expect(pedidas.map((p) => [p.ruta, p.consulta.get('campo'), p.consulta.get('valor')])).toEqual([
    ['factura_venta', 'cliente', 'ana'],
    ['gasto', 'cliente', 'ana'],
  ]);
  expect(host.querySelectorAll('[data-relacion]')).toHaveLength(1);
  await pulsar(t('related.all', { name: 'Facturas de venta' }));
  expect(vistas).toEqual([
    ['factura_venta', { campo: 'cliente', valor: 'ana', texto: 'Nombre de ana' }],
  ]);
});

test('el contacto repetido se avisa con el NIF escrito de cualquier manera', async () => {
  contestar = (p) =>
    p.consulta.get('campo') === 'nif' && p.consulta.get('valor') === 'B12345674'
      ? { registros: [registro('contacto', 'ana', {})] }
      : { registros: [] };
  await pintar(
    <AvisoDuplicado
      nif=" b-12345674 "
      correo=""
      pais="ES"
      t={t}
      accion="action.open"
      onElegir={nada}
    />,
  );
  await act(async () => {
    await new Promise((r) => setTimeout(r, 450));
  });
  await reposo();
  expect(host.textContent).toContain(t('dup.nif', { name: 'Nombre de ana' }));
});

// --- Cartera -------------------------------------------------------------------

test('un tramo se abre en sus facturas, y a medias no se enseña ningún total', async () => {
  let hayMas = false;
  contestar = (p) => {
    if (p.ruta.includes('antiguedad'))
      return {
        tipo: 'cobros',
        total_centimos: 30_000,
        tramos: [
          { tramo: 'corriente', centimos: 10_000 },
          { tramo: 'mas_90', centimos: 20_000 },
        ],
      };
    if (p.ruta === 'factura_venta' && p.consulta.get('estado') === 'confirmado')
      return {
        registros: [factura('vieja', '2020-01-01', 20_000), factura('nueva', '2999-01-01', 10_000)],
        ...(hayMas ? { siguiente: 'c' } : {}),
      };
    return { registros: [] };
  };
  const tarjeta = (
    <AntiguedadCartera locale="es" t={t} conPagos={false} modelos={[facturas]} onAbrir={nada} />
  );
  await pintar(tarjeta);
  await reposo();
  const viejo = [...host.querySelectorAll<HTMLButtonElement>('[data-tramo] button')].at(-1)!;
  await act(async () => viejo.click());
  await reposo();
  const dialogo = (): string => document.querySelector('[role="dialog"]')?.textContent ?? '';
  expect(dialogo()).toContain('VIEJA');
  expect(dialogo()).not.toContain('NUEVA');
  expect(dialogo()).toContain(t('balance.total'));
  // Solo los estados abiertos que declara el modelo: uno desconocido daría 400.
  expect(
    pedidas.filter((p) => p.ruta === 'factura_venta').map((p) => p.consulta.get('estado')),
  ).toEqual(['confirmado']);

  await pulsar(t('action.close'));
  hayMas = true;
  await act(async () => viejo.click());
  await reposo();
  await reposo();
  await reposo();
  expect(dialogo()).toContain(t('data.partial', { n: 2 }));
  expect(dialogo()).not.toContain(t('balance.total'));
});

test('la previsión se rotula como informativa y avisa si faltan facturas', async () => {
  contestar = () => ({ registros: [factura('f1', '2020-01-01', 20_000)], siguiente: 'c' });
  await pintar(<PrevisionCobros locale="es" t={t} ventas={facturas} />);
  await reposo();
  await reposo();
  await reposo();
  expect(host.textContent).toContain(t('forecast.notice'));
  expect(host.textContent).toContain(t('data.partial', { n: 1 }));
  expect(host.querySelector('[data-prevision="vencido"]')?.textContent).toContain('200,00');
});
