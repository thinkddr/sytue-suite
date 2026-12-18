/**
 * El explorador de tablas de DB Studio cabe en un teléfono.
 *
 * Eran dos columnas siempre: la lista de tablas, con sus 256 px fijos, y los datos en lo
 * que sobrara. A 390 sobraban 86 px —una columna de `id` partida en dos renglones y el
 * nombre de la tabla cortado en «public.c»—: los datos no se podían leer. En el teléfono
 * la lista va ARRIBA, a todo el ancho y con su propio desplazamiento, y los datos debajo;
 * las dos columnas vuelven desde `md`.
 *
 * happy-dom no maqueta, así que se mira lo que decide la maqueta: las clases. Ejecutar:
 * `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import type { DbRows, DbTable } from '../src/lib/types.js';
import { appT } from '../src/i18n/index.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

const { default: TableBrowser } = await import('../src/components/db/TableBrowser.js');

const tablas: DbTable[] = [
  {
    schema: 'public',
    name: 'clientes',
    rowCount: 1842,
    apiExposed: true,
    columns: [{ name: 'id', type: 'uuid', nullable: false, isPrimaryKey: true }],
  },
];
const filas: Record<string, DbRows> = {
  'public.clientes': { columns: ['id'], rows: [{ id: '7c1f' }], totalRows: 1842 },
};

afterEach(() => {
  document.body.innerHTML = '';
});

function montar(): HTMLElement {
  const raiz = document.createElement('div');
  document.body.append(raiz);
  render(
    <TableBrowser
      project="tienda-acme"
      tables={tablas}
      rowsByTable={filas}
      t={appT('es')}
      locale="es"
    />,
    raiz,
  );
  return raiz;
}

const clases = (el: Element | null | undefined): string[] =>
  (el?.getAttribute('class') ?? '').split(/\s+/).filter(Boolean);

test('en el teléfono la lista de tablas va encima de los datos, no al lado', () => {
  const marco = montar().firstElementChild;
  // Sin punto de corte, en columna; las dos columnas, desde `md`.
  expect(clases(marco)).toContain('flex-col');
  expect(clases(marco)).toContain('md:flex-row');
});

test('la lista no se queda 256 px de un teléfono: su ancho fijo empieza en `md`', () => {
  const lista = montar().querySelector('input[type="search"]')?.closest('.bg-surface-sunken');
  expect(lista).toBeTruthy();
  const propias = clases(lista);
  expect(propias).not.toContain('w-64');
  expect(propias).toContain('md:w-64');
  // Apilada, tiene techo y desplaza por dentro: cuarenta tablas no se llevan la pantalla.
  expect(propias).toContain('max-h-60');
  expect(propias).toContain('md:max-h-none');
  // El filete que la separa de los datos va debajo en el teléfono y a la derecha desde `md`.
  expect(propias).toContain('border-b');
  expect(propias).toContain('md:border-r');
  expect(propias).toContain('md:border-b-0');
});
