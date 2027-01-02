/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con el Drive de la persona en la bóveda, la galería abre el Drive cifrado SOLA: la
 * bóveda abre con la clave de Sytue ID, sin preguntar nada.
 *
 * VISTO EN ROJO (2026-12-05, «Debe desbloquearse la bóveda de Drive automáticamente
 * en vez de tener el usuario que pulsar en Drive cifrado en Photos»): la tarjeta «En
 * tu Drive cifrado» esperaba a que se pulsara «Mostrar», y hasta entonces las fotos
 * cifradas no salían en la galería. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import type { JSX } from 'preact';
import { render } from 'preact';
import { act } from 'preact/test-utils';

// El DOM falso solo mientras corre ESTE fichero (ver miniatura-seleccion.test.tsx): si
// se queda, las pruebas que corren después sin él (`localStorage`, la URL) fallan.
const baseAntes = process.env.BASE_URL;
const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (baseAntes === undefined) delete process.env.BASE_URL;
  else process.env.BASE_URL = baseAntes;
  if (registrado) await GlobalRegistrator.unregister();
});
process.env.BASE_URL ??= '/photos/';

const { FotosCifradas, useDriveCifrado } = await import('./FotosCifradas.js');
type Galeria = Parameters<typeof FotosCifradas>[0]['viva'];
type Deps = NonNullable<Parameters<typeof useDriveCifrado>[2]>;
type Drive = Awaited<ReturnType<Deps['abrir']>>;

const hosts: HTMLElement[] = [];
afterEach(() => {
  for (const h of hosts.splice(0)) {
    render(null, h);
    h.remove();
  }
});

const galeria = { abierta: false, indice: null, fallo: false } as unknown as Galeria;

function Tarjeta(props: { deps: Deps }): JSX.Element {
  const cifrado = useDriveCifrado('ana', 'org', props.deps);
  return <FotosCifradas locale="es" persona="u1" cifrado={cifrado} viva={galeria} />;
}

async function montar(deps: Deps): Promise<HTMLElement> {
  const h = document.createElement('div');
  document.body.appendChild(h);
  hosts.push(h);
  await act(async () => render(<Tarjeta deps={deps} />, h));
  for (let i = 0; i < 5; i++) await act(async () => {});
  return h;
}

const botones = (h: HTMLElement): string[] =>
  [...h.querySelectorAll('button')].map((b) => b.textContent?.trim() ?? '');

test('con el Drive en la bóveda, el Drive cifrado se abre solo, sin «Mostrar»', async () => {
  let aperturas = 0;
  const h = await montar({
    enBoveda: async () => true,
    abrir: async () => {
      aperturas++;
      return {
        repositorio: {},
        signal: new AbortController().signal,
        cerrar: async () => {},
      } as unknown as Drive;
    },
  });
  expect(aperturas).toBe(1);
  expect(h.textContent).toContain('En tu Drive cifrado');
  expect(botones(h)).not.toContain('Mostrar');
});

test('mientras abre dice que se está abriendo, no que hay que pulsar nada', async () => {
  const h = await montar({
    enBoveda: async () => true,
    abrir: () => new Promise<Drive>(() => {}),
  });
  expect(h.querySelector('[role="status"]')).not.toBeNull();
  expect(botones(h)).not.toContain('Mostrar');
});

test('con el Drive en el servidor no se abre nada ni sale la tarjeta', async () => {
  let aperturas = 0;
  const h = await montar({
    enBoveda: async () => false,
    abrir: async () => {
      aperturas++;
      throw new Error('no debería abrirse');
    },
  });
  expect(aperturas).toBe(0);
  expect(h.textContent).toBe('');
});

// Abrir el Drive cifrado en un dispositivo nuevo escribe su clave, y una fusión de la
// organización no lo deja hasta que acabe: no es un fallo, se dice como la puerta, sin
// alerta, y «Reintentar» sirve cuando acabe.
// VISTO EN ROJO (2026-12-14), sobre la tarjeta anterior: «Expected to contain: "Se está
// fusionando la organización. Inténtalo cuando termine."»; en pantalla, «No se pudo
// abrir tu Drive cifrado.».
test('si una fusión no deja abrirlo, lo dice como la puerta y sin alerta', async () => {
  const { PqVaultError } = await import('@sytue/offline/vault');
  const { catalogs } = await import('@sytue/i18n');
  const h = await montar({
    enBoveda: async () => true,
    abrir: () => Promise.reject(new PqVaultError('merging')),
  });
  expect(h.textContent).toContain(catalogs.es['vault.releaseMerging']);
  expect(h.querySelector('[role="alert"]')).toBeNull();
  expect(botones(h)).toContain('Reintentar');
});

// ADR 0105: a la galería le faltaba lo que ya hacían Drive y Mail. Sin la clave enseñaba la
// tarjeta con el botón, y la persona tenía que pulsarlo en cada equipo nuevo.
test('si falta la clave va sola a por ella; con cualquier otro fallo, no', async () => {
  const { PqVaultError } = await import('@sytue/offline/vault');
  for (const [motivo, idas] of [
    ['signin', 1],
    ['missing', 0],
    ['wrong', 0],
  ] as const) {
    let veces = 0;
    const h = await montar({
      enBoveda: async () => true,
      abrir: () => Promise.reject(new PqVaultError(motivo)),
      entrarSolo: () => {
        veces++;
        return true;
      },
    });
    expect([motivo, veces]).toEqual([motivo, idas]);
    // El aviso queda puesto: quien vuelve atrás tiene con qué seguir.
    expect(h.querySelector('[role="alert"]')).not.toBeNull();
  }
});

/** Hasta que se cumpla, dejando correr a Preact y a las promesas entre medias. */
async function hasta(condicion: () => boolean, que: string): Promise<void> {
  for (let i = 0; i < 50 && !condicion(); i++) await act(async () => {});
  if (!condicion()) throw new Error('no llegó: ' + que);
}

// Abrir el Drive de la bóveda reanuda el diario de Drive del dispositivo (lo que dejó a
// medias la galería, Drive o la ofimática), y lo que no terminaba no se decía en
// ninguna parte fuera de Drive. Ahora la tarjeta lo dice con la franja de Drive: lo que
// espera a la fusión, sin alerta, y lo que falló, en rojo; «Reintentar» reanuda otra vez.
// VISTO EN ROJO (2026-12-14), sobre la tarjeta anterior: «no llegó: la franja del
// diario».
test('lo que el diario de Drive deja sin subir sale en la tarjeta, y «Reintentar» lo reanuda', async () => {
  const { translate } = await import('@sytue/i18n');
  const events = new EventTarget();
  let reanudaciones = 0;
  const diario = {
    pendientes: [
      { nombre: 'IMG_0007.jpg', tamano: 7, fusion: true },
      { nombre: 'acta.pdf', tamano: 3, fusion: false },
    ],
    uploadFailed: true,
    events,
    resume: async () => {
      reanudaciones++;
      diario.pendientes = [];
      diario.uploadFailed = false;
      events.dispatchEvent(new Event('change'));
    },
  };
  const h = await montar({
    enBoveda: async () => true,
    abrir: async () =>
      ({
        repositorio: {},
        signal: new AbortController().signal,
        diario,
        cerrar: async () => {},
      }) as unknown as Drive,
  });
  const espera = () => h.querySelector('[data-drive-en-espera]');
  const rojo = () => h.querySelector('[data-drive-subida-fallida]');
  await hasta(() => !!espera() && !!rojo(), 'la franja del diario');
  expect(espera()!.getAttribute('role')).toBe('status');
  expect(espera()!.textContent).toContain(translate('es', 'vault.releaseMerging'));
  expect(h.querySelector('[data-drive-en-espera-nombres]')?.textContent).toBe(
    translate('es', 'vault.driveUploadsPending', { names: 'IMG_0007.jpg' }),
  );
  expect(rojo()!.textContent).toContain(translate('es', 'vault.driveUploadFailed'));
  expect(h.querySelector('[data-drive-subida-fallida-nombres]')?.textContent).toBe('acta.pdf');

  const reintentar = [...rojo()!.querySelectorAll('button')].find(
    (b) => b.textContent?.trim() === 'Reintentar',
  )!;
  await act(async () => reintentar.click());
  await hasta(() => !espera() && !rojo(), 'que la reanudación vacíe la franja');
  expect(reanudaciones).toBe(1);
});
