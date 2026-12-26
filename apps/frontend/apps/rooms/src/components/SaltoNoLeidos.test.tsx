/*
 * «SALTAR A NO LEÍDO» SE RETIRA CON EL SEPARADOR A LA VISTA.
 *
 * El botón lleva a «Nuevos mensajes». Con el separador ya en pantalla —pocos sin
 * leer, o subiendo a mano hasta él— llevaba a lo que ya se ve y tapaba el principio
 * de la lista. Ver el separador cuenta como usarlo. Gemelo de Fyne:
 * apps/fyne/apps/rooms/salto_a_la_vista_test.go.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import type { ChatMessage } from '../lib/chat.js';
import { MessageView } from './MessageView.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const t = ((k: string) => k) as never;

function msg(id: string): ChatMessage {
  return {
    id,
    channelId: 'c1',
    author: { id: 'beto', name: 'Beto' },
    body: `texto de ${id}`,
    createdAt: '2026-11-05T10:00:00Z',
  };
}

// happy-dom no tiene layout: se finge un viewport de 600 px para que la lista virtual
// pinte filas, y la caja de la lista y la del separador donde diga cada prueba.
const restaurar: (() => void)[] = [];
function fingirGeometria(separador: { top: number; bottom: number }): void {
  for (const [campo, px] of [
    ['clientHeight', 600],
    ['clientWidth', 800],
    ['offsetHeight', 600],
    ['offsetWidth', 800],
  ] as const) {
    const d = Object.getOwnPropertyDescriptor(HTMLElement.prototype, campo);
    Object.defineProperty(HTMLElement.prototype, campo, { configurable: true, get: () => px });
    restaurar.push(() =>
      d
        ? Object.defineProperty(HTMLElement.prototype, campo, d)
        : Reflect.deleteProperty(HTMLElement.prototype, campo),
    );
  }
  const original = Element.prototype.getBoundingClientRect;
  Element.prototype.getBoundingClientRect = function (this: Element) {
    const caja = (top: number, bottom: number) =>
      ({
        top,
        bottom,
        height: bottom - top,
        left: 0,
        right: 800,
        width: 800,
        x: 0,
        y: top,
      }) as DOMRect;
    if (this.hasAttribute('data-no-leidos')) return caja(separador.top, separador.bottom);
    if (this.getAttribute('aria-label') === 'message.listAria') return caja(0, 600);
    return original.call(this);
  };
  restaurar.push(() => (Element.prototype.getBoundingClientRect = original));
}

let host: HTMLElement | null = null;
afterEach(() => {
  if (host) {
    render(null, host);
    host.remove();
  }
  host = null;
  while (restaurar.length) restaurar.pop()!();
});

async function pintar(): Promise<HTMLElement> {
  host ??= document.body.appendChild(document.createElement('div'));
  const mensajes = Array.from({ length: 6 }, (_, i) => msg(`m${i}`));
  await act(async () => {
    render(
      <MessageView messages={mensajes} unreadDividerId="m3" loading={false} locale="es" t={t} />,
      host!,
    );
  });
  // El repaso va en un requestAnimationFrame, tras colocarse la lista.
  await act(async () => {
    await new Promise((r) => requestAnimationFrame(() => r(null)));
  });
  return host;
}

const haySalto = (el: HTMLElement) =>
  [...el.querySelectorAll('button')].some((b) => b.textContent?.includes('message.jumpToUnread'));

test('con «Nuevos mensajes» fuera de la vista se ofrece saltar', async () => {
  fingirGeometria({ top: -400, bottom: -380 });
  const el = await pintar();
  expect(el.querySelector('[data-no-leidos]')).not.toBeNull();
  expect(haySalto(el)).toBe(true);
});

test('con «Nuevos mensajes» en pantalla no se ofrece saltar a él', async () => {
  fingirGeometria({ top: 320, bottom: 340 });
  const el = await pintar();
  expect(haySalto(el)).toBe(false);
});

test('al subir a mano hasta el separador el botón se retira', async () => {
  const separador = { top: -400, bottom: -380 };
  fingirGeometria(separador);
  const el = await pintar();
  expect(haySalto(el)).toBe(true);
  separador.top = 40;
  separador.bottom = 60;
  const lista = el.querySelector('[aria-label="message.listAria"]')!;
  await act(async () => {
    lista.dispatchEvent(new Event('scroll'));
  });
  expect(haySalto(el)).toBe(false);
});

// Tras «Nuevos mensajes» empieza un grupo: el primer mensaje sin leer lleva su autor
// aunque el anterior sea del mismo. Agrupado con el de encima, cruzaba el separador
// y quedaba solo el texto, sin quién ni cuándo (la auditoría de Fyne lo vio en
// «Respondió en un hilo», que llegaba justo después). VISTO EN ROJO el 2026-12-22: Beto
// salía una vez, en el primer mensaje del día.
test('tras «Nuevos mensajes» el mensaje lleva su autor aunque el anterior sea suyo', async () => {
  fingirGeometria({ top: 320, bottom: 340 });
  const el = await pintar();
  const nombres = [...el.querySelectorAll('*')].filter(
    (n) => n.children.length === 0 && n.textContent === 'Beto',
  );
  expect(nombres.length).toBe(2);
});
