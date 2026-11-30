/**
 * Tests de SectionHeader — la maqueta de la fila, que es lo que decide qué baja de línea
 * en un teléfono. happy-dom no maqueta, así que se fija la ESTRUCTURA de la que depende:
 * el efecto se mide en un navegador (el banco de estrés a 375 px). Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import type { VNode } from 'preact';
import { BarraUnicaContext } from './BarraMovil.js';
import { SectionHeader } from './SectionHeader.js';

// Idempotente: otro fichero de test puede haber registrado ya happy-dom.
if (typeof document === 'undefined') GlobalRegistrator.register();

function mount(children: VNode): HTMLElement {
  const host = document.createElement('div');
  document.body.appendChild(host);
  render(children, host);
  return host.firstElementChild as HTMLElement;
}

const clases = (el: Element | null | undefined): string[] => (el?.className ?? '').split(/\s+/);

test('el icono y el título son una sola pieza de la fila: lo que baja son las acciones', () => {
  // Sueltos, en cuanto el título no cabía a su ancho natural bajaba ÉL y el icono se
  // quedaba solo en la primera línea: tres pisos en un teléfono (icono, título,
  // acciones). `ui.CabeceraApp`, en las nativas, ya los llevaba juntos.
  const raiz = mount(
    <SectionHeader
      title="Nutzungsbedingungen und Datenschutzerklärung"
      icon={<svg data-icono="" />}
      actions={<button type="button">Neu</button>}
    />,
  );
  // Dos hijos en la fila que envuelve: la pieza del título y las acciones.
  expect(raiz.children.length).toBe(2);
  const pieza = raiz.children[0]!;
  expect(pieza.querySelector('[data-icono]')).not.toBeNull();
  expect(pieza.querySelector('h2')?.textContent).toBe(
    'Nutzungsbedingungen und Datenschutzerklärung',
  );
  // `min-w-0` para que encoja (y el título se recorte) y `grow` sin `flex-1`: con base
  // cero el título se quedaría en nada en vez de mandar las acciones a la otra línea.
  for (const c of ['flex', 'min-w-0', 'grow', 'items-center', 'gap-x-3']) {
    expect(clases(pieza)).toContain(c);
  }
  expect(clases(pieza)).not.toContain('flex-1');
  expect(clases(pieza.querySelector('h2'))).toContain('truncate');
  // El icono no encoge: lo que cede es el texto.
  expect(clases(pieza.firstElementChild)).toContain('shrink-0');
});

test('sin icono la cabecera es la de siempre', () => {
  const raiz = mount(<SectionHeader title="Recibidos" subtitle="17 sin leer" />);
  expect(raiz.children.length).toBe(1);
  expect(raiz.children[0]!.className).toBe('min-w-0 grow');
  expect(raiz.querySelector('h2')?.className).toBe('sytue-h4 truncate');
});

test('el subtítulo no decide solo si las acciones bajan de fila', () => {
  // Un subtítulo de frase entera pedía su ancho natural (1190 px el de Plataforma) y
  // echaba las acciones a otra fila hasta a 1280. Pide como mucho 20rem (`max-w-xs`) y
  // ocupa toda la pieza (`min-w-full`: un mínimo en porcentaje no cuenta al medir el
  // contenido). Medido en un navegador: de 105 px de alto y dos filas a 65 y una.
  const raiz = mount(
    <SectionHeader
      title="Plataforma"
      subtitle="Gobierno global de la instalación: organizaciones, administradores y planes."
      actions={<button type="button">Nueva organización</button>}
    />,
  );
  const subtitulo = raiz.querySelector('p');
  for (const c of ['max-w-xs', 'min-w-full', 'truncate']) {
    expect(clases(subtitulo)).toContain(c);
  }
  // El título sigue pidiendo lo suyo: es quien manda las acciones abajo cuando no cabe.
  expect(clases(raiz.querySelector('h2'))).not.toContain('max-w-xs');
  expect(raiz.children[0]!.className).toBe('min-w-0 grow');
});

test('plegada en el teléfono, la pieza del icono no crece: sigue junto a las acciones', () => {
  const raiz = mount(
    <BarraUnicaContext.Provider value={{ destinos: null }}>
      <SectionHeader
        title="Contactos"
        repiteLaBarra
        icon={<svg data-icono="" />}
        actions={<button type="button">Nuevo</button>}
      />
    </BarraUnicaContext.Provider>,
  );
  expect(clases(raiz)).toContain('max-md:justify-end');
  expect(clases(raiz.children[0])).toContain('max-md:grow-0');
  // El título sigue en el documento para el lector de pantalla.
  expect(clases(raiz.querySelector('h2')?.parentElement)).toContain('max-md:sr-only');
});
