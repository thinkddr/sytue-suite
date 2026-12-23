/*
 * «PAUSAR AVISOS» SE OYE CON SU CONTEXTO.
 *
 * Las cinco duraciones cuelgan de un título que es un <p> suelto: un lector de
 * pantalla que recorre el menú por sus ítems oía «Durante 1 hora» sin saber de
 * qué (docs/design.md §2.6). Cada opción lleva el título en su nombre accesible.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { roomsT } from '../i18n/index.js';
import { StatusMenu } from './StatusMenu.js';

// Solo aquí, y se retira al acabar: el resto de la suite prueba los BFF con el
// fetch/Request/Response de Bun.
const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

test('cada duración de «Pausar avisos» dice en su nombre que pausa los avisos', async () => {
  const t = roomsT('es');
  const host = document.createElement('div');
  document.body.appendChild(host);
  try {
    await act(async () => {
      render(
        <StatusMenu
          state="online"
          status=""
          onChange={() => {}}
          dmNotify={false}
          onToggleDmNotify={() => {}}
          onOpenNotifySettings={() => {}}
          pausedUntilLabel={null}
          onPause={() => {}}
          onMarkAllRead={() => {}}
          onOpenIntegrations={() => {}}
          canManageIntegrations={false}
          t={t}
        />,
        host,
      );
    });
    await act(async () => {
      host.querySelector<HTMLButtonElement>('button[aria-haspopup]')!.click();
    });
    const items = [...document.querySelectorAll('[role="menuitem"]')];
    const hora = items.find((b) => b.textContent?.trim() === t('pause.1h'));
    expect(hora).toBeDefined();
    expect(hora!.getAttribute('aria-label')).toBe('Pausar avisos: Durante 1 hora');
  } finally {
    render(null, host);
    host.remove();
  }
});

/*
 * EL PUNTO DE PRESENCIA SE VE, Y EL MENÚ ARRANCA EN UNA SOLA LÍNEA.
 *
 * El punto de cada estado era un <span> en línea con alto y ancho: en línea, alto y
 * ancho no cuentan, así que medía 0×0 y «En línea / Ausente / No molestar» salían
 * sin su color (el texto quedaba 8 px más a la izquierda que el de los ítems con
 * icono). Ahora va en una caja de 16 px, la de los iconos de los demás ítems, y el
 * bloque del estado personalizado usa el mismo margen (px-3) que el resto.
 */
test('el punto de cada estado tiene tamaño y ocupa la columna de los iconos', async () => {
  const t = roomsT('es');
  const host = document.createElement('div');
  document.body.appendChild(host);
  try {
    await act(async () => {
      render(
        <StatusMenu
          state="online"
          status=""
          onChange={() => {}}
          dmNotify={false}
          onToggleDmNotify={() => {}}
          onOpenNotifySettings={() => {}}
          pausedUntilLabel={null}
          onPause={() => {}}
          onMarkAllRead={() => {}}
          onOpenIntegrations={() => {}}
          canManageIntegrations={false}
          t={t}
        />,
        host,
      );
    });
    await act(async () => {
      host.querySelector<HTMLButtonElement>('button[aria-haspopup]')!.click();
    });
    const clases = (el: Element | null) => (el?.getAttribute('class') ?? '').split(/\s+/);
    // Por el prefijo del color del punto (se escribe partido para que el guion de
    // diseño no lo tome por una clase con un token que el tema no declara).
    const prefijo = ['bg', 'presence', ''].join('-');
    const puntos = [...document.querySelectorAll(`[role="menuitem"] [class*="${prefijo}"]`)];
    expect(puntos.length).toBe(3);
    for (const punto of puntos) {
      // Con tamaño: o el punto es un bloque, o su padre lo coloca en flex.
      const conCaja =
        clases(punto).some((c) => c === 'block' || c === 'inline-block') ||
        clases(punto.parentElement).some((c) => c === 'flex' || c === 'inline-flex');
      expect(conCaja).toBe(true);
      // Y la caja mide lo que un icono de 16 px.
      expect(clases(punto.parentElement)).toContain('w-4');
    }
    const etiqueta = document.querySelector('label[for="sytue-status-input"]');
    expect(clases(etiqueta!.parentElement)).toContain('px-3');
  } finally {
    render(null, host);
    host.remove();
  }
});
