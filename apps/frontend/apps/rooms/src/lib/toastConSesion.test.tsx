/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con la sesión de la página caída, los avisos de error de Rooms se callan: lo que pasa
 * lo dice el aviso de la sesión, y «No se pudo enviar el mensaje» haría creer que el
 * servicio ha fallado. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { useEffect } from 'preact/hooks';
import { ToastProvider } from '@sytue/ui';

// Se quita al acabar: con él puesto, el `Request` del navegador descarta `Origin` y las
// pruebas del BFF que van detrás (`dmNotifications.test.ts`) daban 403.
const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const { useToastConSesion } = await import('./toastConSesion.js');
const { marcarCaida, olvidarSesionDeLaPagina } = await import('@sytue/shell/sesion');

let host: HTMLElement | null = null;
afterEach(async () => {
  if (host) await act(async () => render(null, host!));
  host = null;
  document.body.innerHTML = '';
  olvidarSesionDeLaPagina();
});

function Avisa({ tone, title }: { tone: 'danger' | 'success'; title: string }) {
  const toast = useToastConSesion();
  useEffect(() => {
    toast.notify({ tone, title });
  }, [toast, tone, title]);
  return null;
}

async function montar(tone: 'danger' | 'success', title: string): Promise<string> {
  host = document.createElement('div');
  document.body.appendChild(host);
  await act(async () =>
    render(
      <ToastProvider>
        <Avisa tone={tone} title={title} />
      </ToastProvider>,
      host!,
    ),
  );
  return document.body.textContent ?? '';
}

// VISTO EN ROJO (2026-12-14): con `notify` sin mirar la sesión, salía «No se pudo enviar».
test('con la sesión caída, el aviso de error no sale', async () => {
  marcarCaida();
  expect(await montar('danger', 'No se pudo enviar')).not.toContain('No se pudo enviar');
});

// VISTO EN ROJO (2026-12-14): con `notify` callando todos los avisos con la sesión caída,
// el de éxito tampoco salía.
test('con la sesión caída, lo que no es un error sigue saliendo', async () => {
  marcarCaida();
  expect(await montar('success', 'Enviado')).toContain('Enviado');
});

// VISTO EN ROJO (2026-12-14): con `notify` callando los errores siempre, no salía.
test('con la sesión bien, el aviso de error sale como siempre', async () => {
  expect(await montar('danger', 'No se pudo enviar')).toContain('No se pudo enviar');
});
