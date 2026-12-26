/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La cabecera de cada página de Cast lleva la misma sangría que la caja del contenido
 * (`px-4 sm:px-6`): con la de `SectionHeader` sola, desde `sm` el título y los botones
 * quedaban 8 px por fuera de la columna (auditoría del 2026-12-22).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { render } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { CabeceraDePagina, SANGRIA_PAGINA } = await import('./Cabecera.js');

function fuentes(dir: string): string[] {
  return readdirSync(dir).flatMap((n) => {
    const ruta = join(dir, n);
    if (statSync(ruta).isDirectory()) return fuentes(ruta);
    return n.endsWith('.tsx') && !n.includes('.test.') ? [ruta] : [];
  });
}

test('ninguna página de Cast pone la cabecera de la suite sin su sangría', () => {
  const src = join(import.meta.dir, '..');
  const sueltas = fuentes(src).filter(
    (f) => !f.endsWith('Cabecera.tsx') && readFileSync(f, 'utf8').includes('<SectionHeader'),
  );
  expect(sueltas.map((f) => f.slice(src.length + 1))).toEqual([]);
});

test('la cabecera lleva la sangría de la caja del contenido', async () => {
  const host = document.createElement('div');
  document.body.appendChild(host);
  await act(() => render(<CabeceraDePagina level={1} title="Inicio" />, host));
  const caja = host.firstElementChild as HTMLElement;
  for (const c of SANGRIA_PAGINA.split(' ')) expect(caja.classList.contains(c)).toBe(true);
  expect(SANGRIA_PAGINA).toBe('px-4 sm:px-6');
  host.remove();
});
