/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Piezas sueltas de la pantalla: el bloqueo por inactividad, el objetivo de palabras, el
 * mes del diario, el visor, la búsqueda con filtros, la papelera, «Juntar», y los menús del
 * árbol. Con `t` devolviendo la clave: lo que se mira es qué se ofrece y cuándo.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();
import { afterEach, expect, test } from 'bun:test';
import { render, type ComponentChild } from 'preact';
import type { DailyDay, Note, NoteHit, Notebook, TrashedNote } from '@sytue/api-clients';
import { DiasVista } from './DiasVista.js';
import { NoteTree } from './NoteTree.js';
import { PanelBusqueda } from './PanelBusqueda.js';
import { PanelPapelera } from './Papelera.js';
import { PieDelEditor, objetivoEscrito } from './PieDelEditor.js';
import { PublicNotebook } from './PublicNotebook.js';
import { SeleccionDeNotas } from './SeleccionDeNotas.js';
import { VisorDeImagen } from './VisorDeImagen.js';
import { useAutobloqueo } from './useAutobloqueo.js';

const t = ((clave: string, v?: Record<string, unknown>) =>
  v ? `${clave}(${Object.values(v).join(',')})` : clave) as never;
const nada = () => undefined;
const fetchOriginal = globalThis.fetch;
const ahoraOriginal = Date.now;
let raiz: HTMLElement | undefined;
afterEach(() => {
  if (raiz) {
    render(null, raiz);
    raiz.remove();
    raiz = undefined;
  }
  globalThis.fetch = fetchOriginal;
  Date.now = ahoraOriginal;
});

function pintar(que: ComponentChild): HTMLElement {
  if (!raiz) {
    raiz = document.createElement('div');
    document.body.append(raiz);
  }
  render(que, raiz);
  return raiz;
}
/** Preact deja los efectos para después de pintar; con la máquina cargada, hasta 100 ms. */
const CON_EFECTOS = 150;
const pausa = (ms = 40) => new Promise((r) => setTimeout(r, ms));
async function hasta(cond: () => boolean, que = ''): Promise<void> {
  for (let i = 0; i < 200; i++) {
    if (cond()) return;
    await pausa(5);
  }
  throw new Error(`no llegó: ${que}`);
}
const boton = (rotulo: string) =>
  [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === rotulo || b.getAttribute('aria-label') === rotulo,
  );
const nota = (id: string, o: Partial<Note> = {}): Note =>
  ({
    id,
    notebook_id: 'c1',
    kind: 'text',
    title: id,
    content: '<p>texto</p>',
    pinned: false,
    updated_at: '2026-10-20T12:00:00Z',
    ...o,
  }) as Note;

// --- Bloqueo por inactividad ------------------------------------------------

function ConAutobloqueo({ minutos, bloquear }: { minutos: number; bloquear: () => boolean }) {
  useAutobloqueo(minutos, bloquear);
  return null;
}

test('se bloquea al pasar el plazo sin tocar nada, y usar el teclado lo alarga', async () => {
  let ahora = 1_000_000;
  Date.now = () => ahora;
  let veces = 0;
  pintar(<ConAutobloqueo minutos={5} bloquear={() => ++veces > 0} />);
  await pausa(CON_EFECTOS);
  const mirar = async () => {
    window.dispatchEvent(new Event('focus'));
    await pausa(10);
  };
  ahora += 4 * 60_000;
  document.dispatchEvent(new KeyboardEvent('keydown', { key: 'a', bubbles: true }));
  ahora += 4 * 60_000;
  await mirar();
  expect(veces).toBe(0);
  ahora += 60_000;
  await mirar();
  expect(veces).toBe(1);
});

test('al volver de un rato fuera, el primer toque ya no lo salva', async () => {
  // Con el portátil dormido los temporizadores no corren: manda la hora.
  let ahora = 1_000_000;
  Date.now = () => ahora;
  let veces = 0;
  pintar(<ConAutobloqueo minutos={5} bloquear={() => ++veces > 0} />);
  await pausa(CON_EFECTOS);
  ahora += 60 * 60_000;
  document.dispatchEvent(new Event('pointerdown', { bubbles: true }));
  await pausa(10);
  expect(veces).toBe(1);
  pintar(<ConAutobloqueo minutos={0} bloquear={() => ++veces > 0} />);
  await pausa(CON_EFECTOS);
  ahora += 60 * 60_000;
  window.dispatchEvent(new Event('focus'));
  await pausa(10);
  expect(veces).toBe(1);
});

// --- Objetivo de palabras ---------------------------------------------------

test('el objetivo: número, nada, o no vale', () => {
  expect(objetivoEscrito(' 500 ')).toBe(500);
  expect(objetivoEscrito('')).toBeNull();
  expect(objetivoEscrito('0')).toBeNull();
  expect([objetivoEscrito('-3'), objetivoEscrito('1.5'), objetivoEscrito('100001')]).toEqual([
    undefined,
    undefined,
    undefined,
  ]);
});

test('«Objetivo alcanzado» se dice una vez, y no si la nota ya venía con él cumplido', async () => {
  const cuentas = (palabras: number) =>
    ({ palabras, caracteres: palabras * 5, minutos: 1 }) as never;
  const dicho = () => document.querySelector('[role="status"]')!.textContent;
  const pie = (n: number) => (
    <PieDelEditor t={t} cuentas={cuentas(n)} seleccion={null} objetivo={10} onObjetivo={nada} />
  );
  pintar(pie(9));
  await pausa();
  expect(dicho()).toBe('');
  pintar(pie(10));
  await hasta(() => dicho() === 'note.wordGoalReached');
  render(null, raiz!);
  pintar(pie(12));
  await pausa();
  expect(dicho()).toBe('');
});

// --- Mes y días del diario --------------------------------------------------

const dia = (date: string, notes: Note[]): DailyDay =>
  ({ date, total: notes.length, pending: 0, notes }) as unknown as DailyDay;
const vista = (v: 'month' | 'days', o: { onDay?: (d: string) => void; onNota?: unknown } = {}) => (
  <DiasVista
    t={t}
    locale="es"
    date="2026-10-17"
    vista={v}
    version={0}
    onDay={o.onDay ?? nada}
    onNota={(o.onNota ?? nada) as never}
  />
);

test('el mes empieza en su día de la semana y cada día abre el suyo', async () => {
  const pedidas: string[] = [];
  globalThis.fetch = (async (u: string) => {
    pedidas.push(String(u));
    return Response.json({
      days: [
        dia(
          '2026-10-03',
          ['a', 'b', 'c', 'd', 'e'].map((x) => nota(x)),
        ),
      ],
    });
  }) as unknown as typeof fetch;
  const abiertos: string[] = [];
  pintar(vista('month', { onDay: (d) => abiertos.push(d) }));
  await hasta(() => document.querySelectorAll('.notes-month-day').length === 31);
  const dias = document.querySelectorAll<HTMLButtonElement>('.notes-month-day');
  // El 1 de octubre de 2026 es jueves: cuarta columna.
  expect(dias[0]!.style.gridColumnStart).toBe('4');
  expect(dias[2]!.querySelector('.notes-month-more')!.textContent).toMatch(/^\+\d/);
  dias[2]!.click();
  expect(abiertos).toEqual(['2026-10-03']);
  expect(pedidas).toHaveLength(1);
  expect(pedidas[0]).toContain('2026-10-01');
  expect(pedidas[0]).toContain('2026-10-31');
});

test('«Días anteriores» que falla deja lo leído y repite solo su tramo', async () => {
  let n = 0;
  globalThis.fetch = (async () => {
    n++;
    if (n === 2) return new Response('{}', { status: 500 });
    return Response.json({
      days: [n === 1 ? dia('2026-10-17', [nota('hoy')]) : dia('2026-10-01', [nota('antes')])],
    });
  }) as unknown as typeof fetch;
  const abiertas: string[] = [];
  pintar(vista('days', { onNota: (x: Note) => abiertas.push(x.id) }));
  await hasta(() => !!boton('daily.more'));
  boton('hoy')!.click();
  expect(abiertas).toEqual(['hoy']);
  boton('daily.more')!.click();
  await hasta(() => !!boton('common.retry'));
  expect(boton('hoy')).toBeDefined();
  boton('common.retry')!.click();
  await hasta(() => !!boton('antes'));
  expect(n).toBe(3);
});

// --- Visor ------------------------------------------------------------------

test('el visor pasa de imagen con las flechas y no se sale por los lados', async () => {
  const src = (n: number) => `data:image/png;base64,${n}`;
  pintar(
    <VisorDeImagen
      t={t}
      imagenes={[0, 1].map((n) => ({ src: src(n), alt: `foto ${n}` }))}
      onCerrar={nada}
    />,
  );
  const alt = () => document.querySelector('dialog img')!.getAttribute('alt');
  const tecla = async (key: string) => {
    document
      .querySelector('dialog')!
      .dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
    await pausa(10);
  };
  await tecla('ArrowLeft');
  expect(alt()).toBe('foto 0');
  await tecla('ArrowRight');
  await tecla('ArrowRight');
  expect(alt()).toBe('foto 1');
  render(null, raiz!);
  await pausa(10);
  expect(document.querySelector('dialog')).toBeNull();
});

// --- Búsqueda ---------------------------------------------------------------

const hit = (id: string, o: Partial<NoteHit> = {}): NoteHit =>
  ({
    id,
    notebook_id: 'c1',
    notebook: 'Casa',
    kind: 'text',
    title: id,
    snippet: '',
    updated_at: new Date().toISOString(),
    ...o,
  }) as NoteHit;

test('los filtros de la búsqueda no vuelven a buscar, y su vacío ofrece quitarlos', async () => {
  const buscadas: string[] = [];
  pintar(
    <PanelBusqueda
      t={t}
      inicial="pan"
      hashtags={[]}
      resultados={[
        hit('una', { kind: 'todo' }),
        hit('otra', { notebook_id: 'c2', notebook: 'Trabajo' }),
      ]}
      estado="listo"
      onBuscar={(q) => buscadas.push(q)}
      recientes={['sal']}
      onRecientes={nada}
      colorDe={nada}
      onAbrir={() => true}
    />,
  );
  await pausa();
  const elegir = async (i: number, valor: string) => {
    const s = document.querySelectorAll<HTMLSelectElement>('select')[i]!;
    s.value = valor;
    s.dispatchEvent(new Event('change', { bubbles: true }));
    await pausa(15);
  };
  const filas = () => document.querySelectorAll('.notes-rows a').length;
  expect(filas()).toBe(2);
  const antes = buscadas.length;
  await elegir(0, 'c2');
  expect(filas()).toBe(1);
  await elegir(1, 'todo');
  expect(filas()).toBe(0);
  expect(document.body.textContent).toContain('search.noneFiltered');
  expect(buscadas).toHaveLength(antes);
});

test('las búsquedas recientes se ofrecen con el campo vacío y se quitan de una en una', async () => {
  const listas: string[][] = [];
  const buscadas: string[] = [];
  pintar(
    <PanelBusqueda
      t={t}
      inicial=""
      hashtags={[]}
      resultados={[]}
      estado="listo"
      onBuscar={(q) => buscadas.push(q)}
      recientes={['pan', 'sal']}
      onRecientes={(l) => listas.push(l)}
      colorDe={nada}
      onAbrir={() => true}
    />,
  );
  await pausa();
  boton('search.removeRecent(pan)')!.click();
  expect(listas).toEqual([['sal']]);
  boton('sal')!.click();
  await pausa();
  expect(buscadas.at(-1)).toBe('sal');
});

// --- Papelera ---------------------------------------------------------------

test('con más de ocho, la papelera se filtra, y se lee antes de restaurar', async () => {
  const notas = Array.from({ length: 9 }, (_, i) =>
    nota(`Nota ${i}`, {
      deleted_at: '2026-10-19T12:00:00Z',
      content: `<p>cuerpo ${i}</p>`,
    } as never),
  ) as TrashedNote[];
  const panel = (lista: TrashedNote[]) => (
    <PanelPapelera
      t={t}
      notes={lista}
      ahora={new Date('2026-10-20T12:00:00Z')}
      onRestore={nada}
      onPurge={nada}
      onVaciar={nada}
      onLeer={async (n) => n}
    />
  );
  pintar(panel(notas.slice(0, 8)));
  expect(document.querySelector('input[type="search"]')).toBeNull();
  pintar(panel(notas));
  const campo = document.querySelector<HTMLInputElement>('input[type="search"]')!;
  campo.value = 'nota 3';
  campo.dispatchEvent(new Event('input', { bubbles: true }));
  await hasta(() => document.querySelectorAll('[data-abrir]').length === 1);
  document.querySelector<HTMLElement>('[data-abrir]')!.click();
  await hasta(() => !!document.querySelector('[role="dialog"]'));
  expect(document.querySelector('[role="dialog"]')!.textContent).toContain('cuerpo 3');
});

// --- Juntar -----------------------------------------------------------------

test('«Juntar» pide dos de texto sin proteger, y dice por qué no se puede', () => {
  let juntadas = 0;
  const notas = [nota('a'), nota('b'), nota('foto', { kind: 'image' })];
  const barra = (ids: string[]) => (
    <SeleccionDeNotas
      t={t}
      titulo="Casa"
      notas={notas}
      marcadas={new Set(ids)}
      onMarcadas={nada}
      onCerrar={nada}
      ocupado={false}
      onEtiquetar={nada}
      onJuntar={() => juntadas++}
      onFijar={nada}
      onEliminar={nada}
    />
  );
  pintar(barra(['a', 'foto']));
  const juntar = () => boton('select.merge')!;
  juntar().click();
  expect(juntadas).toBe(0);
  expect(juntar().getAttribute('aria-disabled')).toBe('true');
  expect(document.getElementById(juntar().getAttribute('aria-describedby')!)!.textContent).toBe(
    'select.mergeHint',
  );
  pintar(barra(['a', 'b']));
  juntar().click();
  expect(juntadas).toBe(1);
});

// --- Árbol de notas ---------------------------------------------------------

test('desde el árbol se copian enlace y texto; bloqueado, solo el enlace', async () => {
  const copiadas: string[] = [];
  const arbol = (bloqueado: boolean) => (
    <NoteTree
      t={t}
      locale="es"
      notes={[nota('a')]}
      claro={{}}
      bloqueado={bloqueado}
      soloLectura={false}
      seleccionada={null}
      onSelect={nada}
      onNueva={nada}
      onNuevaDentro={nada}
      onSacar={nada}
      onToggle={nada}
      onRenombrar={nada}
      onDelete={nada}
      onInfo={nada}
      onCopiarEnlace={(n) => copiadas.push(`enlace ${n.id}`)}
      onCopiarTexto={(n) => copiadas.push(`texto ${n.id}`)}
    />
  );
  const menu = async () => {
    boton('common.more')!.click();
    await hasta(() => !!document.querySelector('[role="menuitem"]'));
    return [...document.querySelectorAll<HTMLElement>('[role="menuitem"]')];
  };
  pintar(arbol(true));
  const cerrado = await menu();
  expect(cerrado.map((m) => m.textContent)).toEqual(['note.copyLink']);
  cerrado[0]!.click();
  // Elegir cierra el menú, y el foco se queda en el «…» del que salió.
  await hasta(() => !document.querySelector('[role="menuitem"]'));
  expect(document.activeElement).toBe(boton('common.more')!);
  pintar(arbol(false));
  const abierto = await menu();
  const rotulos = abierto.map((m) => m.textContent!);
  const i = rotulos.indexOf('note.info');
  expect(rotulos.slice(i, i + 3)).toEqual(['note.info', 'note.copyLink', 'note.copyText']);
  abierto[i + 2]!.click();
  expect(copiadas).toEqual(['enlace a', 'texto a']);
});

// --- Cuaderno publicado -----------------------------------------------------

test('el cuaderno publicado lleva índice con cuatro notas con título, y no antes', () => {
  const cuaderno = { id: 'c1', title: 'Guía', encrypted: false } as Notebook;
  const notas = ['a', 'b', 'c'].map((id) => nota(id));
  pintar(
    <PublicNotebook locale="es" notebook={cuaderno} notes={[...notas, nota('d', { title: '' })]} />,
  );
  expect(document.querySelector('nav')).toBeNull();
  pintar(<PublicNotebook locale="es" notebook={cuaderno} notes={[...notas, nota('d')]} />);
  const enlaces = [...document.querySelectorAll<HTMLAnchorElement>('nav a')];
  expect(enlaces.map((a) => a.getAttribute('href'))).toEqual([
    '#nota-a',
    '#nota-b',
    '#nota-c',
    '#nota-d',
  ]);
  for (const a of enlaces)
    expect(document.getElementById(a.getAttribute('href')!.slice(1))).not.toBeNull();
  // En el teléfono nace plegado, y el botón dice cómo está.
  const plegar = document.querySelector<HTMLButtonElement>('nav button')!;
  expect(plegar.getAttribute('aria-expanded')).toBe('false');
});
