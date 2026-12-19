/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pruebas de metadatos de lectura, índice interactivo de encabezados y botón
 * «Copiar código» en la vista de lectura de Sytue Notepads.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import type { Note } from '@sytue/api-clients';
import { cargarHtml } from '../client/html.js';
import { analizarNota, NoteCard } from './NoteCard.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
await cargarHtml();

const t = ((k: string, p?: Record<string, unknown>) =>
  p && 'count' in p ? `${k}:${p.count}` : k) as never;
const nada = () => {};
let host: HTMLElement | null = null;
afterEach(() => {
  if (host) {
    render(null, host);
    host.remove();
    host = null;
  }
});

test('analizarNota cuenta palabras, tiempo de lectura, tareas internas y encabezados con ancla', () => {
  const html = `
    <h1>Arquitectura</h1>
    <p>Uno dos tres cuatro cinco.</p>
    <h2>Decisiones</h2>
    <div class="task-row"><input type="checkbox" checked> <span>Hecha</span></div>
    <div class="task-row"><input type="checkbox"> <span>Pendiente</span></div>
  `;
  const r = analizarNota(html);
  expect(r.palabras).toBeGreaterThanOrEqual(8);
  expect(r.minutos).toBe(1);
  expect(r.tareasHechas).toBe(1);
  expect(r.tareasTotal).toBe(2);
  expect(r.encabezados.map((h) => [h.nivel, h.texto])).toEqual([
    [1, 'Arquitectura'],
    [2, 'Decisiones'],
  ]);
  expect(r.encabezados[0]!.id).toBeTruthy();
});

test('una hoja con varios títulos muestra la barra de lectura, índice desplegable y botón de copiar código', () => {
  const el = document.createElement('div');
  host = el;
  document.body.append(el);
  const html = `
    <h1>Resumen</h1>
    <p>Texto inicial de prueba.</p>
    <h2>Comandos</h2>
    <pre><code data-lenguaje="sh">echo hola</code></pre>
  `;
  act(() => {
    render(
      <ToastProvider>
        <NoteCard
          t={t}
          llenar
          seleccionada={false}
          note={
            {
              id: 'hoja-1',
              kind: 'text',
              title: 'Guía',
              content: html,
              checked: false,
            } as Note
          }
          onSelect={nada}
          onChange={nada}
          onDelete={nada}
          onDuplicate={nada}
          onTogglePin={nada}
          onShare={nada}
          onTags={nada}
          onBacklinks={nada}
        />
      </ToastProvider>,
      el,
    );
  });

  const botonIndice = [...el.querySelectorAll('button')].find((b) =>
    b.textContent?.includes('note.outline'),
  );
  expect(botonIndice).toBeDefined();
  act(() => botonIndice!.click());
  const nav = el.querySelector('nav[aria-label="note.outline"]');
  expect(nav).not.toBeNull();
  expect(nav!.textContent).toContain('Resumen');
  expect(nav!.textContent).toContain('Comandos');

  const btnCopiar = host.querySelector<HTMLButtonElement>('.notes-code-copy');
  expect(btnCopiar).not.toBeNull();
  expect(btnCopiar!.textContent).toBe('note.copyCode');
});
