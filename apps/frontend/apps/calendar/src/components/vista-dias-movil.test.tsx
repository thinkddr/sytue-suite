/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ALINEACIÓN DEL MENÚ DE VISTA EN MÓVIL (pareja en Fyne: TestVistaDiasEnMovilAlineaElMenu).
 *
 * En el teléfono (`width < 40rem`, `useEstrecha`), TODAS las vistas —incluida la de 3 días
 * (`days`)— deben dejar el selector de vista (mes/semana/3 días/día/agenda), buscar,
 * recordatorios e invitaciones dentro del cajón lateral (`BloqueVistaMovil`), nunca en la
 * barra superior. Antes `days` tenía `posicionDeVista('days') === null` y dejaba esos
 * controles en `<header>` mientras el cajón perdía el bloque de vista.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { CONSULTA_ESTRECHA } from '@sytue/ui';
import { useT as traductor } from '../i18n/index.js';
import { guardarVista } from '../lib/preferencias.js';
import { CalendarApp } from './CalendarApp.js';
import type { ViewMode } from './dates.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://calendar.sytue.eu/' });
else
  (window as unknown as { happyDOM?: { setURL: (u: string) => void } }).happyDOM?.setURL(
    'https://calendar.sytue.eu/',
  );

const t = traductor('es');
const SELECTOR_VISTA = `[role="radiogroup"][aria-label="${t('view.label')}"]`;

const fetchOriginal = globalThis.fetch;
const matchMediaOriginal = window.matchMedia;

const USUARIO = {
  id: 'u-movil',
  tenant: 't-movil',
  email: 'ana@sytue.eu',
  emailVerified: true,
  preferredUsername: 'ana',
  name: 'Ana',
  roles: [],
  groups: [],
};

function fijarEstrecha(estrecha: boolean): void {
  window.matchMedia = ((query: string) => ({
    matches: query === CONSULTA_ESTRECHA ? estrecha : false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as typeof window.matchMedia;
}

beforeEach(() => {
  localStorage.clear();
  globalThis.fetch = (async () =>
    new Response(JSON.stringify({ calendars: [], events: [], reminders: [], invitations: [] }), {
      status: 200,
      headers: { 'content-type': 'application/json' },
    })) as unknown as typeof fetch;
});

afterEach(() => {
  render(null, document.body);
  globalThis.fetch = fetchOriginal;
  window.matchMedia = matchMediaOriginal;
});

afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

async function montar(vista: ViewMode, estrecha: boolean): Promise<void> {
  guardarVista(USUARIO.id, vista);
  fijarEstrecha(estrecha);
  await act(async () => {
    render(
      <CalendarApp locale="es" user={USUARIO} hubBaseUrl="https://hub.sytue.eu" />,
      document.body,
    );
    await new Promise((r) => setTimeout(r, 0));
  });
}

describe('selector de vista alineado en móvil en todas las vistas', () => {
  test('en móvil (< 640px), la vista de 3 días deja el selector en el cajón y nunca en la barra superior', async () => {
    await montar('days', true);
    const cajon = document.querySelector('aside');
    const cabecera = document.querySelector('main header');
    expect(cajon).not.toBeNull();
    expect(cabecera).not.toBeNull();

    // El selector de vista vive en el cajón lateral, con los 5 modos en rejilla.
    const selectorCajon = cajon!.querySelector(SELECTOR_VISTA);
    expect(selectorCajon).not.toBeNull();
    expect(selectorCajon!.querySelectorAll('[role="radio"]')).toHaveLength(5);

    // La subcabecera de 3 días solo conserva las flechas y el rango; ni selector, ni
    // buscar, ni invitaciones, ni botón «Hoy» duplicado.
    expect(cabecera!.querySelector('[role="radiogroup"]')).toBeNull();
    expect(cabecera!.querySelector(`button[aria-label="${t('search.events')}"]`)).toBeNull();
    expect(cabecera!.textContent).not.toContain(t('header.invitations'));
    expect(cabecera!.textContent).not.toContain(t('header.today'));
    expect(cabecera!.querySelector(`button[aria-label="${t('nav.prev')}"]`)).not.toBeNull();
    expect(cabecera!.querySelector(`button[aria-label="${t('nav.next')}"]`)).not.toBeNull();

    // Un único <h1> en la barra móvil (y <h2> en la subcabecera del rango).
    expect(document.querySelectorAll('h1')).toHaveLength(1);
    expect(cabecera!.querySelector('h2')).not.toBeNull();
  });

  test('en móvil (< 640px), todas las vistas ponen exactamente un selector de vista en el cajón', async () => {
    for (const vista of ['month', 'week', 'days', 'day', 'agenda'] as const) {
      await montar(vista, true);
      const todos = document.querySelectorAll(SELECTOR_VISTA);
      expect(todos).toHaveLength(1);
      expect(todos[0]!.closest('aside')).not.toBeNull();
      expect(todos[0]!.closest('header')).toBeNull();
      render(null, document.body);
    }
  });

  test('en escritorio (>= 640px), la vista de 3 días mantiene el selector en la barra superior y no en el lateral', async () => {
    await montar('days', false);
    const cajon = document.querySelector('aside');
    const cabecera = document.querySelector('main header');
    expect(cajon!.querySelector(SELECTOR_VISTA)).toBeNull();
    expect(cabecera!.querySelector(SELECTOR_VISTA)).not.toBeNull();
    expect(cabecera!.textContent).toContain(t('header.today'));
    expect(cabecera!.querySelector(`button[aria-label="${t('search.events')}"]`)).not.toBeNull();
  });
});
