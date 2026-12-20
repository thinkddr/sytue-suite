/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * UNA SOLA BARRA EN EL TELÉFONO, con la Sytue Shell de verdad: la topbar de la suite
 * acoge la barra de la app (AppShell, AdminShell) y la de 44 no se pinta. Y en la app
 * nativa, donde no hay topbar, la app conserva su barra.
 *
 * Visto en ROJO: con `nativo ? null : { destinos }` cambiado a `null` (no se publica el
 * contexto) salen dos barras y falla el primero.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, expect, test } from 'bun:test';
import { render, type ComponentChildren } from 'preact';
import { act } from 'preact/test-utils';
import { AdminShell, AppShell } from '@sytue/ui';
import type { SytueUser } from '@sytue/auth';
import { SytueShell } from './SytueShell.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

const user: SytueUser = {
  id: 'u1',
  email: 'ana@sytue.test',
  emailVerified: true,
  name: 'Ana García',
  preferredUsername: 'ana',
  roles: [],
  groups: [],
};

function barras(app: ComponentChildren): {
  movilesSueltas: number;
  escritorio: HTMLElement;
  movil: HTMLElement;
  quitar: () => void;
} {
  const host = document.createElement('div');
  document.body.appendChild(host);
  act(() => {
    render(
      <SytueShell currentApp="mail" user={user} hubBaseUrl="/hub" accessToken="x" locale="es">
        {app}
      </SytueShell>,
      host,
    );
  });
  return {
    movilesSueltas: host.querySelectorAll('.sytue-mobilebar').length,
    escritorio: host.querySelector<HTMLElement>('header.sytue-topbar-carril')!,
    movil: host.querySelector<HTMLElement>('header.sytue-topbar-limpia')!,
    quitar: () => {
      render(null, host);
      host.remove();
    },
  };
}

test('AppShell dentro de la Shell: una sola cabecera limpia móvil con menú circular, título y selector con icono de app', () => {
  const r = barras(
    <AppShell topbar={null} sidebar={<nav>menú</nav>} title="Recibidos">
      contenido
    </AppShell>,
  );
  // Sin barra móvil duplicada: AppShell porta menú y título a la cabecera limpia.
  expect(r.movilesSueltas).toBe(0);
  // Escritorio intacto (oculto solo en <768 px).
  expect(r.escritorio.className).toContain('max-md:hidden');
  expect(r.escritorio.querySelector('input[type="search"]')).not.toBeNull();
  expect(r.escritorio.querySelector('.sytue-esquina-marca')).not.toBeNull();
  // Cabecera móvil limpia (<768 px): botón circular de menú, título, switcher con icono y cuenta.
  expect(r.movil.className).toContain('md:hidden');
  const botonMenu = r.movil.querySelector<HTMLButtonElement>('button[aria-controls]')!;
  expect(botonMenu).not.toBeNull();
  expect(botonMenu.className).toContain('rounded-full');
  expect(r.movil.textContent).toContain('Recibidos');
  const switcher = r.movil.querySelector<HTMLButtonElement>(
    'button[aria-label="Mail · Sytue One — aplicaciones de la suite"]',
  )!;
  expect(switcher).not.toBeNull();
  expect(switcher.className).toContain('rounded-full');
  expect(switcher.querySelector('img')).not.toBeNull();
  expect(r.movil.querySelector('button[aria-label="Cuenta de Ana García"]')).not.toBeNull();
  // Al pulsar el selector de apps se despliega el AppGrid.
  const clases = () => switcher.className.split(/\s+/);
  expect(clases()).toContain('bg-surface-raised');
  act(() => switcher.click());
  expect(switcher.getAttribute('aria-expanded')).toBe('true');
  expect(r.movil.querySelector('a[href]')).not.toBeNull();
  // Abierto, el fondo de reposo SE VA: si convivieran, `bg-surface-raised` va detrás de
  // `bg-selected` en la hoja y el selector abierto se vería cerrado.
  expect(clases()).toContain('bg-selected');
  expect(clases()).not.toContain('bg-surface-raised');
  r.quitar();
});

test('AdminShell dentro de la Shell: porta menú y título a la cabecera limpia sin barra duplicada', () => {
  const r = barras(
    <AdminShell sidebar={<nav>menú</nav>} title="Mi unidad">
      contenido
    </AdminShell>,
  );
  expect(r.movilesSueltas).toBe(0);
  expect(r.movil.querySelector('button[aria-controls]')).not.toBeNull();
  expect(r.movil.textContent).toContain('Mi unidad');
  expect(
    r.movil.querySelector('button[aria-label="Mail · Sytue One — aplicaciones de la suite"]'),
  ).not.toBeNull();
  r.quitar();
});

test('sin barra de la app, la cabecera móvil limpia muestra el producto, el selector con icono y la cuenta', () => {
  const r = barras(<main>contenido</main>);
  expect(r.movilesSueltas).toBe(0);
  expect(r.movil.textContent).toContain('Mail');
  expect(
    r.movil.querySelector('button[aria-label="Mail · Sytue One — aplicaciones de la suite"]'),
  ).not.toBeNull();
  expect(r.movil.querySelector('button[aria-label="Cuenta de Ana García"]')).not.toBeNull();
  expect(r.escritorio.querySelector('.sytue-esquina-marca')).not.toBeNull();
  expect(r.escritorio.querySelector('input[type="search"]')).not.toBeNull();
  r.quitar();
});
