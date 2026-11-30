/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA CABECERA DE `SettingsSection` NO ESTRUJA SU TÍTULO.
 *
 * El título y su descripción llevaban `flex-1` —base 0, sin mínimo— junto a unas acciones
 * que no encogen. Una fila que envuelve solo baja un elemento cuando su BASE no cabe, y
 * una base 0 cabe siempre: con un buscador de 15rem en las acciones, en un teléfono el
 * título se quedaba con 110 px y «Abre un rol para cambiar sus permisos o a quién está
 * asignado» salía en cinco renglones al lado del campo (Roles, visto a 390 el
 * 2026-11-30). Con una base de 12rem, cuando no caben las dos cosas las acciones bajan a
 * su renglón y el título se queda con la fila entera; con sitio no cambia nada.
 *
 * La cabecera de la PÁGINA (`SettingsShell`) tenía el mismo defecto con su botón: «Inicio
 * de sesión único» en tres renglones y su descripción en siete, junto a «Conectar un
 * proveedor» (SSO, a 390). Su base es mayor, 16rem, porque su título es mayor.
 *
 * happy-dom no maqueta, así que se mira lo que decide la maqueta: las clases.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterAll, afterEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { SettingsSection, SettingsShell } from './SettingsShell.js';

const registrado = typeof document === 'undefined';
if (registrado) GlobalRegistrator.register();
afterAll(async () => {
  if (registrado) await GlobalRegistrator.unregister();
});

afterEach(() => {
  document.body.innerHTML = '';
});

function cabecera(plain: boolean): { fila: Element; titulo: Element; acciones: Element } {
  const raiz = document.createElement('div');
  document.body.append(raiz);
  render(
    <SettingsSection
      title="Roles de la organización"
      description="Abre un rol para cambiar sus permisos."
      actions={<input type="search" />}
      plain={plain}
    >
      contenido
    </SettingsSection>,
    raiz,
  );
  const titulo = raiz.querySelector('h2')!.parentElement!;
  const fila = titulo.parentElement!;
  const acciones = raiz.querySelector('input')!.parentElement!;
  return { fila, titulo, acciones };
}

const clases = (el: Element): string[] => (el.getAttribute('class') ?? '').split(/\s+/);

for (const plain of [true, false]) {
  test(`con acciones anchas, las acciones bajan y el título no se estruja (${plain ? 'sin' : 'con'} tarjeta)`, () => {
    const { fila, titulo, acciones } = cabecera(plain);
    // La fila envuelve; sin eso no hay a dónde bajar.
    expect(clases(fila)).toContain('flex-wrap');
    // El título crece, puede encoger, y pide una BASE: es lo que hace saltar la fila.
    expect(clases(titulo)).toContain('grow');
    expect(clases(titulo)).toContain('basis-48');
    expect(clases(titulo)).toContain('min-w-0');
    // `flex-1` pone la base a 0 y gana o pierde según el orden de la hoja: fuera.
    expect(clases(titulo)).not.toContain('flex-1');
    // Las acciones no encogen, pero tampoco pueden ser más anchas que la sección.
    expect(clases(acciones)).toContain('shrink-0');
    expect(clases(acciones)).toContain('max-w-full');
  });
}

test('la cabecera de la página tampoco estruja su título junto a un botón ancho', () => {
  const raiz = document.createElement('div');
  document.body.append(raiz);
  render(
    <SettingsShell
      title="Inicio de sesión único"
      description="Deja que tu equipo entre con la cuenta de la empresa."
      actions={<button type="button">Conectar un proveedor</button>}
    >
      contenido
    </SettingsShell>,
    raiz,
  );
  const titulo = raiz.querySelector('h1')!.parentElement!;
  const acciones = raiz.querySelector('button')!.parentElement!;
  expect(clases(titulo.parentElement!)).toContain('flex-wrap');
  expect(clases(titulo)).toContain('grow');
  expect(clases(titulo)).toContain('basis-64');
  expect(clases(titulo)).toContain('min-w-0');
  expect(clases(titulo)).not.toContain('flex-1');
  expect(clases(acciones)).toContain('shrink-0');
  expect(clases(acciones)).toContain('max-w-full');
});
