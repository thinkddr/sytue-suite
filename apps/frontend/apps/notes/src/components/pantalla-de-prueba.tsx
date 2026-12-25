/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La pantalla entera con un servidor falso, para las pruebas que cruzan varias piezas.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();
import { render } from 'preact';
import type { SytueUser } from '@sytue/auth';
import { contiene } from '@sytue/i18n';
import type { Note, Notebook, Reminder, Tag } from '@sytue/api-clients';
import { NotesApp } from './NotesApp.js';

const savedFetch = globalThis.fetch;
const browser = window as unknown as { happyDOM: { setURL: (url: string) => void } };
const originalURL = window.location.href;
let host: HTMLElement | undefined;
/** Lo que deja cada prueba: la pantalla, el servicio, la dirección y lo recordado. */
export function limpiar(): void {
  if (host) {
    render(null, host);
    host.remove();
    host = undefined;
  }
  globalThis.fetch = savedFetch;
  browser.happyDOM.setURL(originalURL);
  localStorage.clear();
}

export async function until(check: () => boolean, que = '') {
  for (let i = 0; i < 300; i++) {
    if (check()) return;
    await new Promise((r) => setTimeout(r, 10));
  }
  throw new Error(`UI did not reach expected state: ${que}`);
}

export const nb = (id: string, title: string, extra: Partial<Notebook> = {}): Notebook => ({
  id,
  owner_sub: 'owner',
  title,
  color: '',
  layout: 'list',
  visibility: 'personal',
  indexable: false,
  encrypted: false,
  position: 0,
  note_count: 1,
  created_at: '2026-10-20T12:00:00Z',
  updated_at: '2026-10-20T12:00:00Z',
  ...extra,
});
export const nota = (id: string, title: string, extra: Partial<Note> = {}): Note => ({
  id,
  notebook_id: 'nb',
  owner_sub: 'owner',
  kind: 'text',
  title,
  content: `<p>about ${title}</p>`,
  x: 0,
  y: 0,
  col: 0,
  position: 0,
  width: 320,
  collapsed: false,
  checked: false,
  pinned: false,
  visibility: 'personal',
  indexable: false,
  created_at: '2026-10-20T12:00:00Z',
  updated_at: '2026-10-20T12:00:00Z',
  ...extra,
});

export interface Mundo {
  cuadernos: Notebook[];
  notas: Note[];
  tags?: Tag[];
  recordatorios?: Reminder[];
}
export type Llamada = { method: string; path: string; body?: Record<string, unknown> };

/** Un servicio que se acuerda de lo que le mandan: lo justo para que volver a leer cuadre. */
export function montar(m: Mundo, notaInicial?: string, query = ''): Llamada[] {
  const llamadas: Llamada[] = [];
  const papelera: Note[] = [];
  browser.happyDOM.setURL(`https://notes.invalid/notes${query}`);
  const responder = (url: string, init?: RequestInit): Response => {
    const path = url.replace(/^.*?\/api\//, '/api/');
    const method = init?.method ?? 'GET';
    const body = (typeof init?.body === 'string' ? JSON.parse(init.body) : undefined) as
      Record<string, unknown> | undefined;
    llamadas.push({ method, path, ...(body ? { body } : {}) });
    let r: RegExpMatchArray | null;
    if ((r = path.match(/\/api\/notebooks\/([^/?]+)\/notes/))) {
      if (method === 'GET')
        return Response.json({ notes: m.notas.filter((n) => n.notebook_id === r![1]) });
      const nueva = nota(`nueva${m.notas.length}`, '', { ...(body as object), notebook_id: r[1]! });
      m.notas.push(nueva);
      return Response.json(nueva);
    }
    if ((r = path.match(/\/api\/notes\/([^/?]+)\/state$/)) && body) {
      const tag = m.tags!.find((x) => x.id === body['tag_id'])!;
      const st = tag.states.find((x) => x.id === body['state_id']);
      m.notas = m.notas.map((n) =>
        n.id === r![1]
          ? {
              ...n,
              states: st
                ? [
                    {
                      tag_id: tag.id,
                      tag_name: tag.name,
                      state_id: st.id!,
                      name: st.name,
                      color: '',
                    },
                  ]
                : [],
            }
          : n,
      );
      return new Response(null, { status: 204 });
    }
    if ((r = path.match(/\/api\/notes\/([^/?]+)\/move/)) && body) {
      m.notas = m.notas.map((n) =>
        n.id === r![1] && typeof body['notebook_id'] === 'string'
          ? { ...n, notebook_id: body['notebook_id'] }
          : n,
      );
      return new Response(null, { status: 204 });
    }
    if ((r = path.match(/\/api\/notes\/([^/?]+)\/restore$/))) {
      m.notas = [...m.notas, ...papelera.filter((n) => n.id === r![1])];
      return new Response(null, { status: 204 });
    }
    if (/\/api\/(search|pinned)/.test(path)) {
      const q = new URLSearchParams(path.split('?')[1]).get('q') ?? '';
      const donde = (n: Note) => m.cuadernos.find((c) => c.id === n.notebook_id)!.title;
      return Response.json({
        notes: m.notas
          .filter((n) => (q ? contiene(n.title!, q) : n.pinned))
          .map((n) => ({ ...n, snippet: '', notebook: donde(n) })),
      });
    }
    if ((r = path.match(/\/api\/notes\/([^/?]+)$/))) {
      const antes = m.notas.find((n) => n.id === r![1]);
      if (method === 'DELETE') {
        if (antes) papelera.push(antes);
        m.notas = m.notas.filter((n) => n.id !== r![1]);
        return new Response(null, { status: 204 });
      }
      if (antes && body) {
        const despues: Note = { ...antes, ...body };
        m.notas = m.notas.map((n) => (n.id === antes.id ? despues : n));
        return Response.json(despues);
      }
    }
    if (path.includes('/api/notebooks')) return Response.json({ notebooks: m.cuadernos });
    if (path.includes('/api/tags')) return Response.json({ tags: m.tags ?? [] });
    if (path.includes('/api/reminders')) return Response.json({ reminders: m.recordatorios ?? [] });
    if (path.includes('/api/tasks')) return Response.json({ tasks: [] });
    if (method !== 'GET') return new Response(null, { status: 204 });
    return Response.json({ notifications: [], unread: 0, accessToken: '', access_token: '' });
  };
  globalThis.fetch = ((input: string | URL, init?: RequestInit) =>
    Promise.resolve(responder(input.toString(), init))) as typeof fetch;
  host = document.createElement('div');
  document.body.append(host);
  render(
    <NotesApp
      user={
        {
          id: 'owner',
          tenant: 'test',
          email: 'o@example.invalid',
          name: 'O',
          roles: [],
        } as unknown as SytueUser
      }
      hubBaseUrl="https://hub.invalid"
      publicBase="https://notes.invalid/notes"
      locale="en"
      notebookInicial="nb"
      notaInicial={notaInicial}
    />,
    host,
  );
  return llamadas;
}

export const texto = () => host?.textContent ?? '';
export const menuitem = (t: string) =>
  [...document.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')].find(
    (e) => e.textContent?.trim() === t,
  );
export const boton = (t: string, raiz: ParentNode = document) =>
  [...raiz.querySelectorAll<HTMLButtonElement>('button')].find((b) => b.textContent?.trim() === t);
/** Abre cada «More actions» hasta dar con el que tiene `item`, y lo pulsa. */
export async function delMenu(item: string, raiz: ParentNode = document) {
  for (const b of raiz.querySelectorAll<HTMLButtonElement>(
    'button[aria-label^="More actions"], button[aria-label^="Notebook actions"]',
  )) {
    b.click();
    await new Promise((r) => setTimeout(r, 15));
    const e = menuitem(item);
    if (e) return e;
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await new Promise((r) => setTimeout(r, 15));
  }
  throw new Error(`no hay «${item}» en ningún menú`);
}
