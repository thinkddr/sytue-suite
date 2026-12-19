/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
/**
 * Ir a «Compartido» con la bóveda abierta no la cierra (ADR 0091). Lo que lo
 * demuestra es que el proveedor de la bóveda no se desmonta: al desmontarse llama a
 * `close()`, que aborta su señal, y con ella las subidas, la papelera en lote y el
 * ZIP que estuvieran en curso. Se monta el proveedor de verdad con una sesión mínima
 * —solo lo que lee al construirse— y se cuenta cuántas veces se cierra.
 * VISTO EN ROJO (2026-12-07): con el proveedor dentro del `oculta ? null`, como
 * estaba en Shell, ir a «Compartido» llamaba a close() una vez.
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register();
// Los módulos de la app, DESPUÉS de registrar happy-dom (ver PrivateFileBrowser.test).
const navegador = await import('../client/private-browser.js');
const { BovedaAbierta } = await import('./BovedaAbierta');

const tick = (ms = 30): Promise<void> => new Promise((r) => setTimeout(r, ms));

let host: HTMLElement | null = null;
afterEach(() => {
  if (host) act(() => render(null, host!));
  host?.remove();
  host = null;
});

test('ir a «Compartido» y volver no cierra la bóveda', async () => {
  const cerrar = spyOn(navegador.PrivateDriveBrowser.prototype, 'close');
  try {
    const vida = new AbortController();
    const session = {
      client: { isClosed: false },
      storage: { scope: { tenant: 'acme', subject: 'alice', product: 'drive' } },
      signal: vida.signal,
    };
    host = document.body.appendChild(document.createElement('div'));
    const pintar = (oculta: boolean) =>
      render(
        <BovedaAbierta
          session={session as never}
          baseURL="https://drive.example/drive"
          oculta={oculta}
        >
          <div data-explorador />
        </BovedaAbierta>,
        host!,
      );
    pintar(false);
    // Los efectos de Preact corren después de pintar: sin esperar, el que cierra al
    // desmontar aún no estaría puesto y la prueba no vería nada.
    await tick();
    expect(host.querySelector('[data-explorador]')).not.toBeNull();
    pintar(true);
    await tick();
    expect(host.querySelector('[data-explorador]')).toBeNull();
    expect(cerrar).not.toHaveBeenCalled();
    pintar(false);
    await tick();
    expect(host.querySelector('[data-explorador]')).not.toBeNull();
    // Y al salir de verdad, se cierra una vez (Preact 11 difiere el cleanup de useEffect tras pintar).
    act(() => render(null, host!));
    expect(cerrar).toHaveBeenCalledTimes(1);
    vida.abort();
  } finally {
    cerrar.mockRestore();
  }
});
