/**
 * Tests de Card — el relleno del cuerpo cede ante el que trae quien llama. happy-dom no
 * maqueta ni lee la hoja, así que se fija la CADENA de clases: que el `px-4 py-4` de la
 * casa no acompañe a un `p-0`, que es lo que le ganaba en la hoja compilada (medido en un
 * navegador: 16 px de relleno con `p-0`, 0 px después). Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import type { VNode } from 'preact';
import { CardBody } from './Card.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

function clases(children: VNode): string {
  const host = document.createElement('div');
  document.body.appendChild(host);
  render(children, host);
  return (host.firstElementChild as HTMLElement).className;
}

test('el cuerpo sin clase lleva el relleno de la casa', () => {
  expect(clases(<CardBody>x</CardBody>)).toBe('px-4 py-4');
  // Una clase que no habla de relleno no lo quita.
  expect(clases(<CardBody class="flex flex-col gap-4">x</CardBody>)).toBe(
    'px-4 py-4 flex flex-col gap-4',
  );
});

test('un relleno propio SUSTITUYE al de la casa en vez de sumarse', () => {
  // La lista a sangre: `p-0` perdía en la hoja ante `px-4 py-4` y no quitaba nada.
  expect(clases(<CardBody class="p-0">x</CardBody>)).toBe('p-0');
  expect(clases(<CardBody class="sytue-tiles flex flex-col gap-1 p-2">x</CardBody>)).toBe(
    'sytue-tiles flex flex-col gap-1 p-2',
  );
  // Eje a eje: el que no se nombra conserva el suyo.
  expect(clases(<CardBody class="px-2">x</CardBody>)).toBe('py-4 px-2');
  expect(clases(<CardBody class="py-0">x</CardBody>)).toBe('px-4 py-0');
});

test('lo que ya ganaba por su sitio en la hoja se deja como estaba', () => {
  // Un solo lado (`padding-top` va después de `padding-block`) y las variantes.
  expect(clases(<CardBody class="pt-0">x</CardBody>)).toBe('px-4 py-4 pt-0');
  expect(clases(<CardBody class="sm:p-0">x</CardBody>)).toBe('px-4 py-4 sm:p-0');
});
