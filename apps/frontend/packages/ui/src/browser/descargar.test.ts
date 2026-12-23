/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, beforeAll, expect, test } from 'bun:test';
import { descargarTexto } from './descargar.js';

let registrado = false;
beforeAll(() => {
  if (typeof document === 'undefined') {
    GlobalRegistrator.register();
    registrado = true;
  }
});
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

test('descargarTexto baja el texto con su nombre y no deja nada en la página', async () => {
  const [crear, soltar] = [URL.createObjectURL, URL.revokeObjectURL];
  const hecho: { blob?: Blob; nombre?: string; suelta?: string } = {};
  URL.createObjectURL = (b: Blob) => ((hecho.blob = b), 'blob:x');
  URL.revokeObjectURL = (u: string) => void (hecho.suelta = u);
  const alPulsar = (e: Event) => {
    e.preventDefault();
    hecho.nombre = (e.target as HTMLAnchorElement).download;
  };
  document.addEventListener('click', alPulsar);
  try {
    const antes = document.body.innerHTML;
    descargarTexto('a.csv', 'á,b', 'text/csv');
    expect(await hecho.blob!.text()).toBe('á,b');
    expect(hecho.blob!.type).toBe('text/csv;charset=utf-8');
    expect([hecho.nombre, hecho.suelta]).toEqual(['a.csv', 'blob:x']);
    expect(document.body.innerHTML).toBe(antes);
  } finally {
    document.removeEventListener('click', alPulsar);
    [URL.createObjectURL, URL.revokeObjectURL] = [crear, soltar];
  }
});
