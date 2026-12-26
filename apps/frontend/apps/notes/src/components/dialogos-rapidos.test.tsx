/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los diálogos pequeños, sueltos: recordatorio, posponer, mover, etiquetas, el selector de
 * la suite, los retroenlaces, «Fijadas» y el conflicto. Lo que importa es que un fallo se
 * diga, no se lleve lo escrito y deje el foco en un sitio útil.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();
import { afterEach, expect, test } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import type { Note, Notebook, NoteHit, ReminderInput, Tag } from '@sytue/api-clients';
import { ToastProvider } from '@sytue/ui';
import { BacklinksPanel } from './BacklinksPanel.js';
import { ConflictoNota } from './ConflictoNota.js';
import { MoverNotaModal } from './MoverNotaModal.js';
import { PanelFijadas } from './Archivo.js';
import { PosponerModal } from './Tareas.js';
import { RecordatorioModal } from './RecordatorioModal.js';
import { SuitePicker } from './SuitePicker.js';
import { TagsModal } from './TagsModal.js';
import { desplazarDia, diaLocal } from '../client/diario.js';

const t = ((clave: string) => clave) as never;
const nada = () => undefined;
const fetchOriginal = globalThis.fetch;
let raiz: HTMLElement | undefined;
afterEach(() => {
  if (raiz) {
    render(null, raiz);
    raiz.remove();
    raiz = undefined;
  }
  globalThis.fetch = fetchOriginal;
});

function pintar(que: ComponentChild): void {
  raiz = document.createElement('div');
  document.body.append(raiz);
  render(<ToastProvider>{que}</ToastProvider>, raiz);
}
async function hasta(cond: () => boolean, que = ''): Promise<void> {
  for (let i = 0; i < 200; i++) {
    if (cond()) return;
    await new Promise((r) => setTimeout(r, 5));
  }
  throw new Error(`no llegó: ${que}`);
}
/** Lo que tarda Preact en pintar y en correr sus efectos. */
const pausa = () => new Promise((r) => setTimeout(r, 150));
/** Lo que dicen los `status` o `alert` de la página: los avisos tienen los suyos. */
const conRol = (rol: string) =>
  [...document.querySelectorAll(`[role="${rol}"]`)].map((e) => e.textContent);
const boton = (rotulo: string) =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === rotulo || b.getAttribute('aria-label') === rotulo,
  )!;
function escribir(campo: HTMLInputElement, valor: string): void {
  campo.value = valor;
  campo.dispatchEvent(new Event('input', { bubbles: true }));
}
const tecla = (el: Element, key: string) =>
  el.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));

const nota = (id: string, o: Partial<Note> = {}): Note =>
  ({
    id,
    notebook_id: 'c1',
    kind: 'text',
    title: id,
    content: '<p>texto</p>',
    pinned: false,
    ...o,
  }) as Note;
const cuaderno = (id: string, title: string, o: Partial<Notebook> = {}): Notebook =>
  ({ id, title, layout: 'list', encrypted: false, ...o }) as Notebook;

// --- Recordatorio y Posponer ------------------------------------------------

test('las fechas rápidas rellenan sin guardar, y respetan la hora puesta a mano', async () => {
  const guardados: ReminderInput[] = [];
  pintar(
    <RecordatorioModal
      t={t}
      nota={nota('n')}
      actual={undefined}
      onClose={nada}
      onSave={(r) => guardados.push(r)}
      onRemove={nada}
    />,
  );
  const campo = () => document.querySelector<HTMLInputElement>('#rec-cuando')!;
  await hasta(() => campo()?.value !== '');
  boton('when.in1Week').click();
  await hasta(() => campo().value === `${desplazarDia(diaLocal(), 7)}T09:00`, 'una semana');
  escribir(campo(), `${desplazarDia(diaLocal(), 2)}T17:30`);
  await pausa();
  boton('task.tomorrow').click();
  await hasta(() => campo().value === `${desplazarDia(diaLocal(), 1)}T17:30`, 'la hora a mano');
  // «En 3 horas» lleva hora: apaga «Todo el día», y no cambia la de los demás.
  document.querySelector<HTMLInputElement>('[role="switch"]')!.click();
  await hasta(() => campo().type === 'date');
  boton('when.in3Hours').click();
  await hasta(() => campo().type === 'datetime-local');
  expect(new Date(campo().value).getMinutes() % 5).toBe(0);
  boton('task.tomorrow').click();
  await hasta(() => campo().value.endsWith('T17:30'), 'la hora sigue');
  expect(guardados).toHaveLength(0);
});

test('un recordatorio en el pasado se dice bajo la fecha y no se guarda', async () => {
  const guardados: ReminderInput[] = [];
  pintar(
    <RecordatorioModal
      t={t}
      nota={nota('n')}
      actual={undefined}
      onClose={nada}
      onSave={(r) => guardados.push(r)}
      onRemove={nada}
    />,
  );
  const campo = () => document.querySelector<HTMLInputElement>('#rec-cuando')!;
  await hasta(() => campo()?.value !== '');
  escribir(campo(), '2020-01-01T09:00');
  await hasta(() => campo().value.startsWith('2020'));
  boton('common.save').click();
  await hasta(() => document.body.textContent!.includes('reminder.past'));
  expect(guardados).toHaveLength(0);
  expect(document.activeElement).toBe(campo());
  expect(document.getElementById(campo().getAttribute('aria-describedby')!)!.textContent).toContain(
    'reminder.past',
  );
  boton('when.nextMonday').click();
  await hasta(() => !document.body.textContent!.includes('reminder.past'));
  boton('common.save').click();
  expect(guardados).toHaveLength(1);
});

test('«Posponer» tiene los mismos tres días, y pospone al pulsar', () => {
  const dias: string[] = [];
  const manana = desplazarDia(diaLocal(), 1);
  pintar(
    <PosponerModal t={t} abierto manana={manana} onClose={nada} onPick={(d) => dias.push(d)} />,
  );
  boton('task.tomorrow').click();
  boton('when.nextMonday').click();
  boton('when.in1Week').click();
  expect([dias[0], dias[2]]).toEqual([manana, desplazarDia(diaLocal(), 7)]);
  expect(new Date(`${dias[1]}T12:00:00`).getDay()).toBe(1);
  expect(dias[1]! > diaLocal()).toBe(true);
});

// --- Mover ------------------------------------------------------------------

test('con más de ocho cuadernos se busca, y las flechas saltan los cifrados', async () => {
  const cuadernos = Array.from({ length: 9 }, (_, i) =>
    cuaderno(`c${i}`, i === 1 ? 'Viaje secreto' : `Viaje ${i}`, { encrypted: i === 1 }),
  );
  const elegidos: (string | undefined)[] = [];
  pintar(
    <MoverNotaModal
      t={t}
      abierto
      cuadernos={cuadernos}
      onClose={nada}
      onPick={(nb) => elegidos.push(nb?.id)}
    />,
  );
  const campo = document.querySelector<HTMLInputElement>('[role="combobox"]')!;
  expect(document.activeElement).toBe(campo);
  const activa = () => campo.getAttribute('aria-activedescendant');
  await pausa();
  await hasta(() => activa() === 'notes-mover-c0');
  tecla(campo, 'ArrowDown');
  await hasta(() => activa() === 'notes-mover-c2', 'salta el cifrado');
  escribir(campo, 'secreto');
  await hasta(() => document.querySelectorAll('[role="option"]').length === 1);
  tecla(campo, 'Enter');
  expect(elegidos).toEqual([]);
  escribir(campo, 'nada de esto');
  await hasta(() => conRol('status').includes('quickOpen.empty'));
  escribir(campo, 'viaje 7');
  await hasta(() => activa() === 'notes-mover-c7');
  tecla(campo, 'Enter');
  expect(elegidos).toEqual(['c7']);
});

test('con ocho cuadernos o menos, la lista de siempre', () => {
  const ocho = Array.from({ length: 8 }, (_, i) => cuaderno(`c${i}`, `C${i}`));
  pintar(<MoverNotaModal t={t} abierto cuadernos={ocho} onClose={nada} onPick={nada} />);
  expect(document.querySelector('[role="combobox"]')).toBeNull();
  expect(document.querySelector('[role="option"]')).toBeNull();
  expect(document.querySelectorAll('[role="dialog"] li button')).toHaveLength(8);
});

// --- Etiquetas --------------------------------------------------------------

const ETIQUETA = {
  id: 'e1',
  name: 'Fase',
  states: [{ id: 's1', name: 'Hecho', color: '' }],
} as unknown as Tag;

test('la etiqueta dice qué falta, y si no se guarda lo escrito sigue ahí', async () => {
  let falla = true;
  const guardadas: string[] = [];
  pintar(
    <TagsModal
      t={t}
      tags={[]}
      onClose={nada}
      onSave={async (e) => {
        if (falla) throw new Error('sin red');
        guardadas.push(e.name);
      }}
      onDelete={async () => undefined}
    />,
  );
  boton('tags.new').click();
  await hasta(() => !!document.querySelector('#etiqueta-nombre'));
  const nombre = () => document.querySelector<HTMLInputElement>('#etiqueta-nombre')!;
  const estado = () => document.querySelector<HTMLInputElement>('#etiqueta-estado')!;
  boton('common.save').click();
  await hasta(() => document.body.textContent!.includes('tags.nameNeeded'));
  expect(document.activeElement).toBe(nombre());
  expect(nombre().getAttribute('aria-invalid')).toBe('true');
  expect(nombre().getAttribute('aria-describedby')).toBe('etiqueta-nombre-error');
  escribir(nombre(), 'Fase');
  await hasta(() => !document.body.textContent!.includes('tags.nameNeeded'));
  boton('common.save').click();
  await hasta(() => document.body.textContent!.includes('tags.stateNeeded'));
  expect(document.activeElement).toBe(estado());
  escribir(estado(), 'Hecho');
  await hasta(() => !document.body.textContent!.includes('tags.stateNeeded'));
  boton('common.save').click();
  await hasta(() => document.body.textContent!.includes('tags.saveFailed'));
  expect([nombre().value, estado().value]).toEqual(['Fase', 'Hecho']);
  falla = false;
  await hasta(() => !boton('common.save').disabled);
  boton('common.save').click();
  await hasta(() => guardadas.length === 1 && !document.querySelector('#etiqueta-nombre'));
});

test('si una etiqueta no se elimina, se dice', async () => {
  pintar(
    <TagsModal
      t={t}
      tags={[ETIQUETA]}
      onClose={nada}
      onSave={async () => undefined}
      onDelete={() => Promise.reject(new Error('sin red'))}
    />,
  );
  boton('common.delete').click();
  await hasta(() => document.body.textContent!.includes('tags.deleteConfirm'));
  [...document.querySelectorAll<HTMLButtonElement>('button')]
    .filter((b) => b.textContent?.trim() === 'common.delete')
    .at(-1)!
    .click();
  await hasta(() => document.body.textContent!.includes('tags.deleteFailed'));
  expect(document.body.textContent).toContain('Fase');
});

// --- Selector de la suite ---------------------------------------------------

test('«Cargar más» que falla deja la lista y repite esa página', async () => {
  const pedidas: string[] = [];
  let falla = true;
  globalThis.fetch = (async (url: string) => {
    const u = String(url);
    pedidas.push(u);
    const segunda = u.includes('cursor=');
    if (segunda && falla) return new Response('{}', { status: 500 });
    return Response.json(
      segunda
        ? {
            items: [{ id: 'd2', name: 'Segundo', isDirectory: false, url: '/2' }],
            nextCursor: null,
          }
        : {
            items: [{ id: 'd1', name: 'Primero', isDirectory: false, url: '/1' }],
            nextCursor: 'p2',
          },
    );
  }) as unknown as typeof fetch;
  pintar(<SuitePicker t={t} origen="docs" onClose={nada} onPick={nada} />);
  expect(document.activeElement).toBe(document.querySelector('input[type="search"]'));
  await hasta(() => !!boton('picker.loadMore'), 'primera página');
  boton('picker.loadMore').click();
  await hasta(() => !!boton('common.retry'), 'el fallo');
  expect(document.body.textContent).toContain('Primero');
  expect(conRol('alert')).toContain('picker.failed');
  falla = false;
  boton('common.retry').click();
  await hasta(() => document.body.textContent!.includes('Segundo'));
  expect(document.body.textContent).toContain('Primero');
  expect(pedidas.filter((u) => u.includes('cursor='))).toHaveLength(2);
});

// --- Retroenlaces, Fijadas y conflicto --------------------------------------

test('un retroenlace abre la nota aquí, y con Ctrl sigue siendo un enlace', async () => {
  globalThis.fetch = (async () =>
    Response.json({ notes: [nota('n2')] })) as unknown as typeof fetch;
  const abiertas: string[] = [];
  pintar(
    <BacklinksPanel t={t} note={nota('n1')} onAbrir={(n) => abiertas.push(n.id)} onClose={nada} />,
  );
  await hasta(() => !!document.querySelector('a[href*="note=n2"]'));
  const a = document.querySelector('a[href*="note=n2"]')!;
  const clic = (o: MouseEventInit) => {
    const e = new MouseEvent('click', { bubbles: true, cancelable: true, button: 0, ...o });
    // Que la prueba no navegue: lo que se mira es si el panel lo ha parado ANTES.
    let parado = false;
    document.addEventListener(
      'click',
      (x) => {
        parado = x.defaultPrevented;
        x.preventDefault();
      },
      { once: true },
    );
    a.dispatchEvent(e);
    return parado;
  };
  expect(clic({ ctrlKey: true })).toBe(false);
  expect(clic({ metaKey: true })).toBe(false);
  expect(abiertas).toEqual([]);
  expect(clic({})).toBe(true);
  expect(abiertas).toEqual(['n2']);
});

test('«Fijadas»: dejar de fijar solo donde se puede escribir', () => {
  const hit = (id: string, notebook_id: string) =>
    ({ id, notebook_id, kind: 'text', title: id, snippet: '', notebook: notebook_id }) as NoteHit;
  const quitadas: string[] = [];
  pintar(
    <PanelFijadas
      t={t}
      hits={[hit('a', 'mio'), hit('b', 'ajeno')]}
      onReintentar={nada}
      puedeDesfijar={(h) => h.notebook_id === 'mio'}
      onDesfijar={(h) => quitadas.push(h.id)}
    />,
  );
  const botones = document.querySelectorAll<HTMLButtonElement>('[data-desfijar]');
  expect([...botones].map((b) => b.getAttribute('aria-label'))).toEqual(['note.unpin: a']);
  // Fuera del enlace: un botón dentro de un `<a>` abriría además la nota.
  expect(botones[0]!.closest('a')).toBeNull();
  botones[0]!.click();
  expect(quitadas).toEqual(['a']);
});

test('el conflicto compara: lo de la otra versión se quita y lo de aquí se añade', async () => {
  pintar(
    <ConflictoNota
      t={t}
      mia={{ title: 'Plan', content: '<p>pan</p><p>mío</p>' }}
      otra={{ title: 'Plan', content: '<p>pan</p><p>suyo</p>' }}
      onMia={nada}
      onOtra={nada}
      onLasDos={nada}
      onClose={nada}
    />,
  );
  document.querySelector<HTMLInputElement>('[role="switch"]')!.click();
  await hasta(() => document.querySelectorAll('section li').length > 0);
  const lineas = [...document.querySelectorAll('section li')].map((li) => li.textContent);
  expect(lineas).toContain('−versions.removed: suyo');
  expect(lineas).toContain('+versions.added: mío');
});
