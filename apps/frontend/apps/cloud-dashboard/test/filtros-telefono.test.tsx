/**
 * En el teléfono, los campos de una barra de filtros y los de un formulario en fila
 * ocupan su fila entera; el ancho fijo empieza en `sm`.
 *
 * Dos defectos, vistos al abrir las pantallas a 390 (2026-11-30):
 *
 *  - «Añadir variable» (Entorno): Clave y Valor llevaban `flex-1` —base 0, sin mínimo— y
 *    «Dónde se aplica» 14rem, así que en un teléfono los tres seguían en UNA fila: el
 *    desplegable con sus 224 px y Clave y Valor con 30 px cada uno. No se veía lo que se
 *    escribía.
 *  - Las barras de filtros: desde que el ancho que pide cada campo manda (`w-56`, `w-52`,
 *    `w-40`…), en un teléfono quedaban apilados con cuatro anchos distintos y un tercio
 *    de la fila vacío a su derecha.
 *
 * happy-dom no maqueta, así que se mira lo que decide la maqueta: las clases. Ejecutar:
 * `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import type { EnvVar } from '../src/lib/types.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

const { default: AuditPanel } = await import('../src/components/AuditPanel.js');
const { default: EnvPanel } = await import('../src/components/EnvPanel.js');

afterEach(() => {
  document.body.innerHTML = '';
});

function montar(vista: ComponentChild): HTMLElement {
  const raiz = document.createElement('div');
  document.body.append(raiz);
  render(vista, raiz);
  return raiz;
}

const clases = (el: Element | null | undefined): string[] =>
  (el?.getAttribute('class') ?? '').split(/\s+/).filter(Boolean);

/** Las clases de ancho sin punto de corte (`w-56`, no `sm:w-56` ni `w-full`). */
const anchoFijo = (el: Element | null | undefined): string[] =>
  clases(el).filter((c) => /^w-\d/.test(c));

const variable: EnvVar = {
  id: '1',
  key: 'DATABASE_URL',
  preview: 'postgres://…',
  secret: true,
  scopes: ['production'],
  source: 'manual',
  updatedAt: '2026-11-29T10:00:00Z',
};

test('Auditoría: cada filtro ocupa su fila en el teléfono y las dos fechas la comparten', () => {
  const raiz = montar(<AuditPanel events={[]} nextCursor="" live locale="es" />);
  const [persona, accion] = [...raiz.querySelectorAll('input[type="search"]')];
  // El de la lupa va envuelto: quien mide es el envoltorio.
  const cajaPersona = persona?.parentElement;
  expect(anchoFijo(cajaPersona)).toEqual([]);
  expect(clases(cajaPersona)).toContain('w-full');
  expect(clases(cajaPersona)).toContain('sm:w-56');
  expect(anchoFijo(accion)).toEqual([]);
  expect(clases(accion)).toContain('w-full');
  expect(clases(accion)).toContain('sm:w-52');

  const fechas = [...raiz.querySelectorAll('input[type="date"]')];
  expect(fechas).toHaveLength(2);
  for (const fecha of fechas) {
    expect(anchoFijo(fecha)).toEqual([]);
    // Se reparten la fila a medias —con una base, para no quedarse en la fila de los
    // botones a 60 px—, y desde `sm` vuelven a sus 10rem.
    expect(clases(fecha)).toContain('grow');
    expect(clases(fecha)).toContain('basis-32');
    expect(clases(fecha)).toContain('sm:flex-none');
    expect(clases(fecha)).toContain('sm:w-40');
  }
});

test('Entorno: Clave, Valor y «Dónde se aplica» van cada uno en su fila en el teléfono', () => {
  const raiz = montar(
    <EnvPanel vars={[variable]} project="tienda-acme" projects={[]} live locale="es" />,
  );
  for (const id of ['env-key', 'env-value', 'env-scope']) {
    const grupo = raiz.querySelector(`#${id}`)?.closest('[data-field-group]');
    expect(grupo).toBeTruthy();
    expect(clases(grupo)).toContain('max-sm:basis-full');
  }
});

test('Entorno: el buscador y el ámbito de la lista ocupan su fila en el teléfono', () => {
  const raiz = montar(
    <EnvPanel vars={[variable]} project="tienda-acme" projects={[]} live locale="es" />,
  );
  const cajaBuscador = raiz.querySelector('input[type="search"]')?.parentElement;
  expect(anchoFijo(cajaBuscador)).toEqual([]);
  expect(clases(cajaBuscador)).toContain('w-full');
  expect(clases(cajaBuscador)).toContain('sm:w-64');

  // El desplegable de la lista es el que NO está en el formulario de arriba.
  const ambito = [...raiz.querySelectorAll('select')].find((s) => s.id !== 'env-scope');
  const cajaAmbito = ambito?.parentElement;
  expect(anchoFijo(cajaAmbito)).toEqual([]);
  expect(clases(cajaAmbito)).toContain('w-full');
  expect(clases(cajaAmbito)).toContain('sm:w-52');
});
