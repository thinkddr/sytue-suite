/**
 * «PRIMEROS PASOS» EN LA PORTADA.
 *
 * Se vigila:
 * - que cada paso lleva a donde se arregla: la sección de Mi cuenta por su ancla,
 *   o la página del portal;
 * - que sin pasos no hay tarjeta (la cuenta ya lista no ve nada);
 * - que «Ocultar» la quita y se recuerda por persona y organización;
 * - que en una cuenta personal «Ocultar» deja el paso de recuperación: nadie más
 *   puede restablecerle la contraseña, y olvidarla sin forma de volver a entrar es
 *   quedarse fuera. En una de organización, quien administra sí puede;
 * - que «instalar» se da por hecho al ir a las descargas, o abierta como app;
 * - que el guion de antes de pintar llega a lo mismo que el componente, para que
 *   el HTML del SSR no enseñe una tarjeta que al hidratar se va;
 * - que si el SSR no trajo los pasos se piden al BFF.
 *
 * Vistos en ROJO sin la tarjeta (no existía) y con el guion sin aplicar lo oculto.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { appDomains } from '@sytue/config';
import { primerosPasos } from '@sytue/shell';
import { en } from '../i18n/messages/en.js';
import type { PasoPendiente } from '../lib/primeros-pasos.js';

// El prefijo del portal, como en el build (`base: '/one'`).
process.env.BASE_URL ??= '/one/';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register({ url: 'https://one.sytue.test/' });

const { PrimerosPasos } = await import('./PrimerosPasos.js');
const { clavePrimerosPasos, GUION_ANTES_DE_PINTAR } = await import('../lib/primeros-pasos.js');

const CLAVE = clavePrimerosPasos('u-1', 'acme');
const fetchOriginal = globalThis.fetch;

// Los de una cuenta recién creada, con el mismo cálculo que hace el servidor.
const todos: PasoPendiente[] = primerosPasos({
  me: { mfa_enabled: false, has_avatar: false },
  passkeys: [],
  contrasenasApp: [],
  instalada: false,
});

const soloRecuperacion = todos.filter((p) => p.clave === 'recuperacion');
const sinRecuperacion = todos.filter((p) => p.clave !== 'recuperacion');

beforeEach(() => localStorage.clear());

afterEach(() => {
  act(() => render(null, document.body));
  document.body.innerHTML = '';
  globalThis.fetch = fetchOriginal;
});

afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

function montar(pasos: PasoPendiente[] | undefined, clave = CLAVE, recuperacionFija = false): void {
  act(() => {
    render(
      <PrimerosPasos
        locale="en"
        pasos={pasos}
        clave={clave}
        org={null}
        recuperacionFija={recuperacionFija}
      />,
      document.body,
    );
  });
}

const botonOcultar = () =>
  [...document.querySelectorAll('button')].find((b) => b.textContent === en['firstSteps.hide']);

const tarjeta = () => document.getElementById('primeros-pasos');
const enlaces = () =>
  Object.fromEntries(
    [...document.querySelectorAll<HTMLLIElement>('li[data-paso]')].map((li) => [
      li.dataset.paso,
      li.querySelector('a')!.getAttribute('href'),
    ]),
  );

test('cada paso lleva a donde se arregla', () => {
  montar(todos);
  expect(tarjeta()?.getAttribute('aria-labelledby')).toBe('primeros-pasos-titulo');
  expect(document.getElementById('primeros-pasos-titulo')?.textContent).toBe(
    en['firstSteps.title'],
  );
  const hrefs = enlaces();
  expect(hrefs.dos_pasos).toBe(`${appDomains.id}/account#seguridad`);
  expect(hrefs.recuperacion).toBe(`${appDomains.id}/account#recuperacion`);
  expect(hrefs.foto).toBe(`${appDomains.id}/account#perfil`);
  expect(hrefs.dispositivos).toBe('/one/dispositivos');
  expect(hrefs.instalar).toBe('/one/descargas');
  expect(tarjeta()!.textContent).toContain(en['firstSteps.mfa.title']);
  expect(tarjeta()!.textContent).toContain(en['ob.next.devices.title']);
});

test('una cuenta ya lista no ve la tarjeta', () => {
  montar([]);
  expect(tarjeta()).toBeNull();
});

test('«Ocultar» la quita y se recuerda por persona y organización', () => {
  // Una cuenta de organización: quien administra puede restablecer la contraseña.
  montar(todos);
  const boton = botonOcultar()!;
  expect(boton.getAttribute('aria-label')).toBe(en['firstSteps.hideAria']);
  act(() => boton.click());
  expect(tarjeta()).toBeNull();

  act(() => render(null, document.body));
  montar(todos);
  expect(tarjeta()).toBeNull();
  // Otra organización de la misma persona no hereda el «Ocultar».
  act(() => render(null, document.body));
  montar(todos, clavePrimerosPasos('u-1', 'otra'));
  expect(tarjeta()).not.toBeNull();
});

// VISTO EN ROJO (2026-12-07): sin `recuperacionFija`, «Ocultar» se llevaba la tarjeta
// entera y la recuperación con ella.
test('en una cuenta personal «Ocultar» deja la recuperación y se va el botón', () => {
  montar(todos, CLAVE, true);
  expect(tarjeta()?.hasAttribute('data-recuperacion-fija')).toBe(true);
  act(() => botonOcultar()!.click());
  expect(Object.keys(enlaces())).toEqual(['recuperacion']);
  expect(botonOcultar() === undefined).toBe(true);

  // Se recuerda, y al cumplirse la recuperación la tarjeta ya no vuelve.
  act(() => render(null, document.body));
  montar(todos, CLAVE, true);
  expect(Object.keys(enlaces())).toEqual(['recuperacion']);
  act(() => render(null, document.body));
  montar(sinRecuperacion, CLAVE, true);
  expect(tarjeta()).toBeNull();
});

// VISTO EN ROJO (2026-12-07): con el botón siempre pintado, quedaba un «Ocultar» que
// no ocultaba nada.
test('si solo queda la recuperación fija, no se ofrece «Ocultar»', () => {
  montar(soloRecuperacion, CLAVE, true);
  expect(Object.keys(enlaces())).toEqual(['recuperacion']);
  expect(botonOcultar() === undefined).toBe(true);
});

test('ir a las descargas da la instalación por hecha; si es lo único, no queda tarjeta', () => {
  const soloInstalar = todos.filter((p) => p.clave === 'instalar');
  montar(soloInstalar);
  const enlace = document.querySelector<HTMLAnchorElement>('li[data-paso="instalar"] a')!;
  enlace.addEventListener('click', (e) => e.preventDefault());
  act(() => enlace.click());
  act(() => render(null, document.body));
  montar(soloInstalar);
  expect(tarjeta()).toBeNull();
  act(() => render(null, document.body));
  montar(todos);
  expect(Object.keys(enlaces())).toEqual(['dos_pasos', 'recuperacion', 'foto', 'dispositivos']);
});

// El HTML del SSR, a mano para que el componente no aplique nada por su cuenta: la
// tarjeta lleva su clave en `data-clave`, como la pinta el componente (lo vigila «el
// guion es el mismo para todos»), y en una cuenta personal `data-recuperacion-fija`.
function ssr(pasos: PasoPendiente[], fija = false): HTMLElement {
  const marca = fija ? ' data-recuperacion-fija="1"' : '';
  document.body.innerHTML =
    `<section id="primeros-pasos" data-clave="${CLAVE}"${marca}>` +
    `<button data-ocultar></button><ul>${pasos
      .map((p) => `<li data-paso="${p.clave}"></li>`)
      .join('')}</ul></section>`;
  // eslint-disable-next-line no-new-func -- es el guion en línea tal cual sale en la página
  new Function(GUION_ANTES_DE_PINTAR)();
  return document.getElementById('primeros-pasos')!;
}

const pasosALaVista = (c: HTMLElement) =>
  [...c.querySelectorAll<HTMLElement>('[data-paso]:not([hidden])')].map((li) => li.dataset.paso);

test('el guion de antes de pintar esconde lo mismo que el componente', () => {
  expect(ssr(todos).hidden).toBe(false);

  localStorage.setItem(CLAVE, JSON.stringify({ instalada: true }));
  const sinInstalar = ssr(todos);
  expect(sinInstalar.hidden).toBe(false);
  expect(sinInstalar.querySelector<HTMLElement>('[data-paso="instalar"]')!.hidden).toBe(true);
  expect(ssr(todos.filter((p) => p.clave === 'instalar')).hidden).toBe(true);

  localStorage.setItem(CLAVE, JSON.stringify({ oculto: true }));
  expect(ssr(todos).hidden).toBe(true);
  // Lo guardado para otra persona no toca esta tarjeta.
  localStorage.clear();
  localStorage.setItem(clavePrimerosPasos('u-2', 'acme'), JSON.stringify({ oculto: true }));
  expect(ssr(todos).hidden).toBe(false);
});

// VISTO EN ROJO (2026-12-07): con el guion de antes, la tarjeta oculta se escondía
// entera aunque llevara la recuperación fija.
test('con la recuperación fija, el guion deja solo ese paso y esconde «Ocultar»', () => {
  localStorage.setItem(CLAVE, JSON.stringify({ oculto: true }));
  const fija = ssr(todos, true);
  expect(fija.hidden).toBe(false);
  expect(pasosALaVista(fija)).toEqual(['recuperacion']);
  expect(fija.querySelector<HTMLElement>('[data-ocultar]')!.hidden).toBe(true);
  // Sin el paso de recuperación no queda nada que enseñar.
  expect(ssr(sinRecuperacion, true).hidden).toBe(true);
  // Sin el atributo, como siempre: la tarjeta entera.
  expect(ssr(todos).hidden).toBe(true);
  // Sin «Ocultar» guardado, el guion no toca el botón.
  localStorage.clear();
  const intacta = ssr(todos, true);
  expect(intacta.querySelector<HTMLElement>('[data-ocultar]')!.hidden).toBe(false);
  expect(pasosALaVista(intacta)).toEqual(todos.map((p) => p.clave));
});

// Una cuenta personal que ya cumplió lo demás y tiene la app instalada (o la abre
// como PWA): quedan la recuperación y «instalar», y el guion esconde «instalar». Si
// dejara el «Ocultar» del SSR, el componente lo quitaría al hidratar y la cabecera
// cambiaría de alto, moviendo las apps de debajo.
//
// VISTO EN ROJO (2026-12-07): con el guion de antes, que solo escondía el botón con la
// tarjeta oculta, el «Ocultar» seguía a la vista y el componente ya no lo pintaba.
test('con la recuperación fija, el guion quita «Ocultar» cuando solo queda ese paso, como el componente', () => {
  const conInstalar = todos.filter((p) => p.clave === 'recuperacion' || p.clave === 'instalar');
  localStorage.setItem(CLAVE, JSON.stringify({ instalada: true }));
  const fija = ssr(conInstalar, true);
  expect(fija.hidden).toBe(false);
  expect(pasosALaVista(fija)).toEqual(['recuperacion']);
  expect(fija.querySelector<HTMLElement>('[data-ocultar]')!.hidden).toBe(true);
  document.body.innerHTML = '';
  montar(conInstalar, CLAVE, true);
  expect(Object.keys(enlaces())).toEqual(['recuperacion']);
  expect(botonOcultar() === undefined).toBe(true);

  // En una de organización el botón se queda en los dos: la tarjeta se puede ocultar.
  act(() => render(null, document.body));
  const deOrganizacion = ssr(conInstalar);
  expect(pasosALaVista(deOrganizacion)).toEqual(['recuperacion']);
  expect(deOrganizacion.querySelector<HTMLElement>('[data-ocultar]')!.hidden).toBe(false);
  document.body.innerHTML = '';
  montar(conInstalar);
  expect(botonOcultar() === undefined).toBe(false);
});

// La CSP del portal solo deja correr este guion en línea por su hash, que se fija al
// construir: si llevara la clave de la persona, cada una tendría otro y el navegador
// lo bloquearía. VISTO EN ROJO con la clave de vuelta dentro del guion.
test('el guion es el mismo para todos: la clave la lee de la tarjeta', () => {
  expect(GUION_ANTES_DE_PINTAR).not.toContain('sytue.one.primerosPasos');
  montar(todos);
  expect(tarjeta()?.getAttribute('data-clave')).toBe(CLAVE);
});

test('sin los pasos del SSR se piden al BFF y la tarjeta entra si queda algo', async () => {
  const pedidas: string[] = [];
  globalThis.fetch = (async (url: string) => {
    pedidas.push(String(url));
    return Response.json({ pasos: todos.slice(0, 1) });
  }) as typeof fetch;
  montar(undefined);
  expect(tarjeta()).toBeNull();
  await act(async () => {
    await new Promise((r) => setTimeout(r, 0));
  });
  expect(pedidas.some((u) => u.endsWith('/api/primeros-pasos'))).toBe(true);
  expect(Object.keys(enlaces())).toEqual(['dos_pasos']);
});
