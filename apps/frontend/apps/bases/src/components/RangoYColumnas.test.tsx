/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La rejilla por rangos y por columnas: marcar varias celdas y copiarlas, rellenarlas o
 * vaciarlas de una vez; ensanchar una columna, colorear las filas y elegir qué se calcula
 * al pie. Y las piezas que la rodean: plegar y sumar en el tablero, añadir un CSV con sus
 * columnas emparejadas y crear un registro desde el selector de enlaces.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { BasesField, BasesRecord, BasesSummary, BasesValue } from '@sytue/api-clients/bases';
import type { CambioDeFila } from '../lib/rango.js';
import { DialogoAnadirCsv } from './DialogoAnadirCsv.js';
import { ListaDeVarios } from './ListaDeVarios.js';
import { Rejilla, type RejillaProps } from './Rejilla.js';
import { Tablero } from './Tablero.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});
afterEach(() => {
  act(() => render(null, document.body));
  document.body.innerHTML = '';
});

const t = ((k: string, v?: Record<string, unknown>) =>
  v ? `${k}:${Object.values(v).join(',')}` : k) as never;

const CAMPOS: BasesField[] = [
  { id: 'nom', table_id: 't1', name: 'Nombre', kind: 'text', position: 0 },
  { id: 'imp', table_id: 't1', name: 'Importe', kind: 'number', position: 1 },
  {
    id: 'est',
    table_id: 't1',
    name: 'Estado',
    kind: 'select',
    choices: ['Uno', 'Dos'],
    position: 2,
  },
];
const reg = (id: string, data: BasesRecord['data']): BasesRecord =>
  ({ id, table_id: 't1', rev: 1, data, links: {} }) as unknown as BasesRecord;
const REGISTROS = [
  reg('r1', { nom: 'Pan', imp: 1, est: 'Uno' }),
  reg('r2', { nom: 'Sal', imp: 2, est: 'Dos' }),
  reg('r3', { nom: 'Té', imp: 3 }),
];

function montar(extra: Partial<RejillaProps> = {}): CambioDeFila[][] {
  const cambios: CambioDeFila[][] = [];
  act(() =>
    render(
      <Rejilla
        t={t}
        nombreTabla="Pedidos"
        campos={CAMPOS}
        registros={REGISTROS}
        puedeEditar
        etiquetas={{}}
        onCambiar={async () => null}
        onCambiarVarios={async (cs) => {
          cambios.push(cs);
          return null;
        }}
        onElegirVarios={() => undefined}
        onAdjuntos={() => undefined}
        onAbrir={() => undefined}
        onNuevo={() => undefined}
        desde={0}
        hayAntes={false}
        onAntes={() => undefined}
        hayMas={false}
        onMas={() => undefined}
        {...extra}
      />,
      document.body,
    ),
  );
  return cambios;
}
const celda = (fila: number, col: number) =>
  document.querySelector<HTMLElement>(`[data-fila="${fila}"][data-col="${col}"]`)!;
async function tecla(el: Element, key: string, extra: KeyboardEventInit = {}): Promise<void> {
  await act(async () => {
    el.dispatchEvent(
      new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...extra }),
    );
    // Lo que escribe la tecla contesta en otra vuelta.
    await new Promise((ok) => setTimeout(ok, 0));
  });
}
async function pulsar(el: Element | null | undefined, extra: MouseEventInit = {}): Promise<void> {
  if (!el) throw new Error('no está');
  await act(async () => {
    el.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, ...extra }));
  });
}
const conTexto = (texto: string): Element | undefined =>
  Array.from(document.querySelectorAll('button, [role^=menuitem]')).find(
    (b) => b.textContent?.trim() === texto || b.getAttribute('aria-label') === texto,
  );
function copiar(el: Element): string {
  let texto = '';
  const e = new Event('oncopy' in document.body ? 'copy' : 'Copy', {
    bubbles: true,
    cancelable: true,
  });
  Object.defineProperty(e, 'clipboardData', {
    value: { setData: (_: string, v: string) => (texto = v) },
  });
  act(() => void el.dispatchEvent(e));
  return texto;
}
const datosDe = (cs: CambioDeFila[]) => cs.map((c) => [c.registro.id, c.datos]);

test('Mayús+flechas marcan un rango: se copia como bloque y Escape lo deshace', async () => {
  montar();
  await tecla(celda(0, 0), 'ArrowDown', { shiftKey: true });
  await tecla(celda(1, 0), 'ArrowRight', { shiftKey: true });
  expect(document.querySelectorAll('td[aria-selected=true]')).toHaveLength(4);
  expect(document.body.textContent).toContain('grid.rangeCount:4');
  expect(copiar(celda(1, 1))).toBe('Pan\t1\nSal\t2');
  await tecla(celda(1, 1), 'Escape');
  expect(document.querySelectorAll('td[aria-selected=true]')).toHaveLength(0);
  expect(copiar(celda(1, 1))).toBe('2');
});

test('rellenar hacia abajo y vaciar escriben el rango en un solo cambio', async () => {
  const cambios = montar();
  await tecla(celda(0, 1), 'ArrowDown', { shiftKey: true });
  await tecla(celda(1, 1), 'ArrowDown', { shiftKey: true });
  await tecla(celda(2, 1), 'd', { ctrlKey: true });
  expect(cambios.map(datosDe)).toEqual([
    [
      ['r2', { imp: 1 }],
      ['r3', { imp: 1 }],
    ],
  ]);
  await tecla(celda(2, 1), 'Delete');
  expect(datosDe(cambios[1]!)).toEqual([
    ['r1', { imp: null }],
    ['r2', { imp: null }],
    ['r3', { imp: null }],
  ]);
});

test('lo que no se ha podido escribir se dice a la vista', async () => {
  montar({ onCambiarVarios: async () => 'batch.result' });
  await tecla(celda(0, 1), 'ArrowDown', { shiftKey: true });
  await tecla(celda(1, 1), 'Delete');
  expect(document.querySelector('[data-aviso-pegado]')?.textContent).toBe('batch.result');
});

test('quien solo lee copia un rango, pero ni lo rellena ni lo vacía', async () => {
  const cambios = montar({ puedeEditar: false });
  await tecla(celda(0, 0), 'ArrowDown', { shiftKey: true });
  expect(conTexto('grid.fillDown')).toBeUndefined();
  await tecla(celda(1, 0), 'd', { ctrlKey: true });
  await tecla(celda(1, 0), 'Delete');
  expect(cambios).toEqual([]);
  expect(copiar(celda(1, 0))).toBe('Pan\nSal');
});

test('marcar filas: una, y con Mayús el tramo entero', async () => {
  let marcadas: ReadonlySet<string> = new Set();
  const pintar = (): void =>
    void montar({ seleccion: { marcadas, onMarcar: (m) => ((marcadas = m), pintar()) } });
  pintar();
  const casilla = (n: number) => document.querySelector(`[aria-label="grid.selectRow:${n}"]`);
  await pulsar(casilla(1));
  expect([...marcadas]).toEqual(['r1']);
  await pulsar(casilla(3), { shiftKey: true });
  expect([...marcadas].sort()).toEqual(['r1', 'r2', 'r3']);
});

test('la columna se ensancha, se colorea y calcula lo que se elige', async () => {
  const hecho: unknown[] = [];
  const resumen = {
    count: 3,
    fields: { imp: { filled: 3, sum: 6, avg: 2, min: 1, max: 3 } },
  } as unknown as BasesSummary;
  montar({
    resumen,
    ajustes: {
      anchos: { nom: 200 },
      onAncho: (c, px) => hecho.push([c.id, px]),
      calculos: { imp: 'max' },
      onCalculo: (c, x) => hecho.push([c.id, x]),
      color: 'est',
      onColor: (c) => hecho.push(['color', c]),
    },
  });
  expect(celda(0, 0).style.width).toBe('200px');
  expect(document.querySelector('tfoot')?.textContent).toContain('summary.max:3');
  // Cada opción, su color; sin valor, ninguno.
  const fondos = [0, 1, 2].map((f) => celda(f, 0).closest('tr')!.className);
  expect(fondos[0]).toContain('bases-fila-');
  expect(fondos[1]).toContain('bases-fila-');
  expect(fondos[0]).not.toBe(fondos[1]);
  expect(fondos[2]).not.toContain('bases-fila-');

  await pulsar(conTexto('field.actions:Nombre'));
  await pulsar(conTexto('grid.wider'));
  await pulsar(conTexto('grid.autoWidth'));
  await pulsar(conTexto('field.actions:Estado'));
  await pulsar(conTexto('grid.colorOff'));
  await pulsar(document.querySelector('[aria-label^="summary.calcOf:Importe"]'));
  await pulsar(conTexto('summary.calc.min'));
  expect(hecho).toEqual([
    ['nom', 240],
    ['nom', undefined],
    ['color', ''],
    ['imp', 'min'],
  ]);
});

test('el tablero suma cada columna, pliega las que se piden y dice si faltan tarjetas', async () => {
  const plegar: string[] = [];
  act(() =>
    render(
      <Tablero
        t={t}
        campos={CAMPOS}
        agrupar={CAMPOS[2]!}
        registros={REGISTROS}
        puedeEditar
        onMover={async () => null}
        onAbrir={() => undefined}
        onAnadir={() => undefined}
        suma={{ campo: 'imp', onElegir: () => undefined }}
        plegado={{ valores: ['Dos'], onPlegar: (v) => plegar.push(v) }}
        parcial
      />,
      document.body,
    ),
  );
  expect(document.body.textContent).toContain('summary.sum:1');
  expect(document.body.textContent).toContain('grid.partialLoaded');
  // Plegada, sus tarjetas no están; el botón que la abre, sí.
  expect(document.body.textContent).not.toContain('Sal');
  await pulsar(conTexto('board.unfold:Dos'));
  await pulsar(conTexto('board.fold:Uno'));
  expect(plegar).toEqual(['Dos', 'Uno']);
});

test('añadir un CSV empareja las columnas, cuenta lo que no encaja y manda las filas', async () => {
  const enviado: Record<string, BasesValue>[][] = [];
  act(() =>
    render(
      <DialogoAnadirCsv
        t={t}
        tabla="Pedidos"
        campos={CAMPOS}
        onAnadir={(f) => enviado.push(f)}
        onCerrar={() => undefined}
      />,
      document.body,
    ),
  );
  const elegir = async (texto: string): Promise<void> => {
    const entrada = document.querySelector<HTMLInputElement>('#anadir-fichero')!;
    Object.defineProperty(entrada, 'files', {
      configurable: true,
      value: [new File([texto], 'x.csv')],
    });
    await act(async () => {
      entrada.dispatchEvent(new Event('change', { bubbles: true }));
      await new Promise((ok) => setTimeout(ok, 5));
    });
  };
  await elegir('sin datos');
  expect(document.querySelector('[role=alert]')?.textContent).toBe('append.unreadable');
  await elegir('importe;Nombre\n4;Sal\nmucho;Aceite\n');
  expect(document.querySelector('[role=alert]')).toBeNull();
  expect(document.querySelector<HTMLSelectElement>('#anadir-nom')!.value).toBe('1');
  expect(document.querySelector<HTMLSelectElement>('#anadir-est')!.value).toBe('-1');
  expect(document.body.textContent).toContain('append.count:2 append.skipped:1');
  await pulsar(conTexto('append.open'));
  expect(enviado).toEqual([[{ nom: 'Sal', imp: 4 }, { nom: 'Aceite' }]]);
});

test('el selector de enlaces crea lo que no encuentra y lo deja marcado', async () => {
  let marcados: string[] = ['a'];
  const pintar = (): void =>
    void act(() =>
      render(
        <ListaDeVarios
          t={t}
          nombre="Cliente"
          opciones={[{ id: 'a', etiqueta: 'Ana' }]}
          marcados={marcados}
          onMarcar={(ids) => (marcados = ids)}
          onCrear={async (n) => (n === 'mal' ? 'pick.cannotCreate' : { id: 'nuevo', etiqueta: n })}
        />,
        document.body,
      ),
    );
  pintar();
  const escribir = async (texto: string): Promise<void> => {
    const q = document.querySelector<HTMLInputElement>('input[type=search]')!;
    q.value = texto;
    await act(async () => void q.dispatchEvent(new Event('input', { bubbles: true })));
  };
  await escribir('ána');
  // Ya está, aunque se escriba distinto: no se ofrece crear otra Ana.
  expect(conTexto('pick.create:ána')).toBeUndefined();
  await escribir('mal');
  await pulsar(conTexto('pick.create:mal'));
  expect(document.querySelector('[role=alert]')?.textContent).toBe('pick.cannotCreate');
  expect(marcados).toEqual(['a']);
  await escribir('Bea');
  await pulsar(conTexto('pick.create:Bea'));
  expect(marcados).toEqual(['a', 'nuevo']);
});
