/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Remitentes de confianza (D-MAIL-08): «Mostrar siempre las imágenes de este
 * remitente» junto a «Mostrar imágenes», y los correos de un remitente de confianza
 * se abren con sus imágenes —por el proxy— sin pulsar nada. Salvo en spam o con la
 * autenticación en contra: ahí el `From` es justo lo que no se cree.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { ContextoDelRemitente } from './confianzaImagenes.js';

if (typeof document === 'undefined') GlobalRegistrator.register();
process.env.BASE_URL ??= '/mail/';

const { ThemeProvider } = await import('@sytue/ui');
const { HtmlBody } = await import('./MessageReader.js');
const { ConfianzaImagenes } = await import('./confianzaImagenes.js');
// Fuera de un componente: es un traductor, no un hook (el nombre `useT` lo es solo en las islas).
const { useT: traductor } = await import('../i18n/index.js');
type Contexto = ContextoDelRemitente;

const t = traductor('es');
const HTML = '<p>Ofertas</p><img src="https://cdn.tienda.eu/banner.png" alt="">';
const LIMPIO: Contexto = { enSpam: false, autenticacion: 'verificado' };

const hosts: HTMLElement[] = [];

function crearHost(): HTMLElement {
  const host = document.body.appendChild(document.createElement('div'));
  hosts.push(host);
  return host;
}

afterEach(() => {
  for (const host of hosts.splice(0)) {
    act(() => render(null, host));
    host.remove();
  }
  document.body.innerHTML = '';
  document.documentElement.removeAttribute('data-theme');
  try {
    localStorage.clear();
  } catch {
    // noop
  }
});

function montar(opciones: {
  confiados?: string[];
  confiar?: ((d: string) => void) | null;
  remitente?: string;
  contexto?: Contexto;
}): HTMLElement {
  const host = crearHost();
  act(() =>
    render(
      <ThemeProvider>
        <ConfianzaImagenes.Provider
          value={{
            confiados: new Set(opciones.confiados ?? []),
            confiar: opciones.confiar === undefined ? () => {} : opciones.confiar,
          }}
        >
          <HtmlBody
            t={t}
            html={HTML}
            remitente={opciones.remitente ?? 'Boletin@Tienda.eu'}
            contexto={opciones.contexto ?? LIMPIO}
          />
        </ConfianzaImagenes.Provider>
      </ThemeProvider>,
      host,
    ),
  );
  return host;
}

const documento = (host: HTMLElement): string =>
  host.querySelector('iframe')?.getAttribute('srcdoc') ?? '';
const boton = (host: HTMLElement, texto: string): HTMLButtonElement | undefined =>
  [...host.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.textContent?.trim() === texto,
  );

test('un remitente desconocido se abre bloqueado y ofrece confiar en él', () => {
  const pedidos: string[] = [];
  const host = montar({ confiar: (d) => pedidos.push(d) });
  expect(documento(host)).not.toContain('/api/remote-image');
  expect(boton(host, 'Mostrar imágenes')).toBeDefined();
  const siempre = boton(host, 'Mostrar siempre las de este remitente');
  expect(siempre?.getAttribute('aria-label')).toBe(
    'Mostrar siempre las imágenes de Boletin@Tienda.eu',
  );
  act(() => siempre?.click());
  expect(pedidos).toEqual(['Boletin@Tienda.eu']);
});

test('un remitente de confianza se abre con las imágenes por el proxy, sin preguntar', () => {
  // La lista va normalizada; el `From` del mensaje puede venir con mayúsculas.
  const host = montar({ confiados: ['boletin@tienda.eu'] });
  expect(documento(host)).toContain('/api/remote-image');
  expect(documento(host)).not.toContain('src="https://cdn.tienda.eu');
  expect(boton(host, 'Mostrar imágenes')).toBeUndefined();
});

test('en spam o con la autenticación en contra no cuenta la confianza ni se ofrece', () => {
  for (const contexto of [
    { enSpam: true, autenticacion: 'verificado' },
    { enSpam: false, autenticacion: 'aviso' },
  ] satisfies Contexto[]) {
    const host = montar({ confiados: ['boletin@tienda.eu'], contexto });
    expect(documento(host)).not.toContain('/api/remote-image');
    expect(boton(host, 'Mostrar imágenes')).toBeDefined();
    expect(boton(host, 'Mostrar siempre las de este remitente')).toBeUndefined();
    document.body.innerHTML = '';
  }
});

test('sin poder confiar (buzón de solo lectura) solo queda «Mostrar imágenes»', () => {
  const host = montar({ confiar: null });
  expect(boton(host, 'Mostrar imágenes')).toBeDefined();
  expect(boton(host, 'Mostrar siempre las de este remitente')).toBeUndefined();
});

test('preserva estilos de <head> y atributos de <body> sin !important en el fondo', () => {
  const host = crearHost();
  const htmlCompleto =
    '<!doctype html><html><head><style>.btn{background:#16734d;color:#fff}</style></head>' +
    '<body bgcolor="#111111" style="background-color:#111111;color:#ffffff">' +
    '<a class="btn" href="https://sytue.eu">Abrir</a></body></html>';
  act(() =>
    render(
      <ThemeProvider>
        <HtmlBody t={t} emailId="m-full" html={htmlCompleto} />
      </ThemeProvider>,
      host,
    ),
  );
  const srcdoc = documento(host);
  expect(srcdoc).toContain('.btn{background:#16734d;color:#fff}');
  expect(srcdoc).toContain(
    '<body bgcolor="#111111" style="background-color:#111111;color:#ffffff">',
  );
  expect(srcdoc).not.toContain('background:transparent!important');
  expect(srcdoc).not.toContain('overflow-wrap:anywhere');
});

test('preserva <style> sueltos antes de <body>, no trunca en </body> comentado y retira meta refresh', () => {
  const host = crearHost();
  const boletin =
    '<!doctype html><html lang="es" dir="ltr"><head>' +
    '<meta http-equiv="refresh" content="0;url=https://evil.example">' +
    '<style>.hero{color:#ff6900}</style></head>' +
    '<style>.cta{background:#111}</style>' +
    '<body><!-- </body> --><table><tr><td class="hero">Zalando</td></tr></table>' +
    '<a class="cta" href="https://zalando.example">Ver oferta</a></body></html>';
  act(() =>
    render(
      <ThemeProvider>
        <HtmlBody t={t} emailId="m-promo" html={boletin} />
      </ThemeProvider>,
      host,
    ),
  );
  const srcdoc = documento(host);
  expect(srcdoc).toContain('<html lang="es" dir="ltr">');
  expect(srcdoc).toContain('.hero{color:#ff6900}');
  expect(srcdoc).toContain('.cta{background:#111}');
  expect(srcdoc).toContain('Ver oferta');
  expect(srcdoc).not.toContain('http-equiv="refresh"');
});

test('un boletín con @media (prefers-color-scheme: dark) propio no se invierte en modo oscuro', () => {
  const hostClaro = crearHost();
  const htmlSoloClaro =
    '<!doctype html><html><body><table><tr><td>Oferta clara</td></tr></table></body></html>';
  act(() =>
    render(
      <ThemeProvider defaultMode="dark">
        <HtmlBody t={t} emailId="m-light-only" html={htmlSoloClaro} />
      </ThemeProvider>,
      hostClaro,
    ),
  );
  expect(documento(hostClaro)).toContain('filter:invert(1)');
  // VISTO EN ROJO: el enlace llevaba la tinta de noche, e invertida salía oscura sobre negro.
  // El texto de una imagen que no se ve se invierte dos veces: ahí sí va la de noche.
  expect(documento(hostClaro)).toContain('a{color:#0c636b}');
  expect(documento(hostClaro)).toMatch(/[^,]img\{color:/);

  const hostOscuro = crearHost();
  const htmlOscuro =
    '<!doctype html><html><head><style>@media (prefers-color-scheme: dark){body{background:#121212;color:#fff}}</style></head>' +
    '<body><table><tr><td>Oferta nocturna</td></tr></table></body></html>';
  act(() =>
    render(
      <ThemeProvider defaultMode="dark">
        <HtmlBody t={t} emailId="m-dark-native" html={htmlOscuro} />
      </ThemeProvider>,
      hostOscuro,
    ),
  );
  const srcdoc = documento(hostOscuro);
  expect(srcdoc).toContain('prefers-color-scheme: dark');
  expect(srcdoc).not.toContain('filter:invert(1)');
});

test('un mensaje externo con HTML e imagen CID se pinta en iframe y no lista la imagen inline como adjunto', async () => {
  const { ToastProvider } = await import('@sytue/ui');
  const { MessageReader } = await import('./MessageReader.js');
  const { groupByThread } = await import('./utils.js');
  const { idExterno } = await import('./vistaExterna.js');
  const host = crearHost();
  const extId = idExterno({ cuenta: 'acc-outlook', carpeta: 'INBOX', id: 'msg-zalando' });
  const resumen = {
    id: extId,
    threadId: '',
    subject: 'Renueva tu armario: hasta -50%',
    from: [{ name: 'Zalando', email: 'message@news1.zalando.com' }],
    to: [{ email: 'ana.garcia@outlook.es' }],
    cc: [],
    preview: 'Zalando SE * Nuevos looks',
    receivedAt: '2026-12-18T17:00:00Z',
    keywords: { $seen: true },
    hasAttachment: true,
    mailboxId: 'INBOX',
  };
  const nada = (): void => {};
  await act(async () => {
    render(
      <ThemeProvider>
        <ToastProvider>
          <MessageReader
            locale="es"
            conversation={groupByThread([resumen])[0] ?? null}
            onReply={nada}
            onCompose={nada}
            onToggleFlag={nada}
            onMarkUnread={nada}
            onArchive={null}
            onTrash={null}
            onSpam={null}
            onNotSpam={null}
            onPurge={null}
            onMove={nada}
            moveTargets={[]}
            labels={[]}
            onToggleLabel={nada}
            cuerpoExterno={async () => ({
              text: 'Zalando SE * Nuevos looks',
              html: '<table><tr><td><img src="cid:logo@zalando"><img src="https://img01.ztat.net/look.jpg"></td></tr></table>',
              adjuntos: [
                {
                  name: 'logo.png',
                  type: 'image/png',
                  size: 8,
                  cid: 'logo@zalando',
                  inline: true,
                  content_base64: 'iVBORw0KGgo=',
                },
                {
                  name: 'cupon.pdf',
                  type: 'application/pdf',
                  size: 1024,
                  content_base64: 'JVBERi0=',
                },
              ],
            })}
          />
        </ToastProvider>
      </ThemeProvider>,
      host,
    );
  });
  for (let i = 0; i < 5; i++) await act(async () => {});
  const srcdoc = documento(host);
  expect(srcdoc).toContain('data:image/png;base64,iVBORw0KGgo=');
  expect(srcdoc).not.toContain('/api/attachments');
  expect(host.textContent).toContain('cupon.pdf');
  expect(host.textContent).not.toContain('logo.png');
  expect(boton(host, 'Mostrar imágenes')).toBeDefined();
});
