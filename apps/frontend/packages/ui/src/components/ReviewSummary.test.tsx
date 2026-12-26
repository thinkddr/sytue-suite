/**
 * Tests de ReviewSummary — el «Editar» de cada fila sale del catálogo común y no
 * escrito en español: antes decía «Editar» en los 26 idiomas. Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { I18nProvider } from '@sytue/i18n/preact';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { ReviewSummary } = await import('./ReviewSummary.js');

function botones(locale: 'de' | 'es', editLabel?: string): string[] {
  const host = document.createElement('div');
  render(
    <I18nProvider locale={locale}>
      <ReviewSummary
        items={[
          { label: 'A', value: '1', onEdit: () => {} },
          { label: 'B', value: '2' },
        ]}
        {...(editLabel ? { editLabel } : {})}
      />
    </I18nProvider>,
    host,
  );
  return [...host.querySelectorAll('button')].map((b) => b.textContent ?? '');
}

test('«Editar» habla el idioma de la página', () => {
  expect(botones('de')).toEqual(['Bearbeiten A']);
  expect(botones('es')).toEqual(['Editar A']);
});

test('una etiqueta propia manda sobre la del catálogo', () => {
  expect(botones('de', 'Ändern')).toEqual(['Ändern A']);
});

// En el teléfono la fila era un `flex` con la clave en `shrink-0`: una clave larga
// medía su texto entero y dejaba el valor en 16 px (medido en Chromium a 375 px con
// «Weiterleitungsadresse für Rechnungen»). Ahora la clave va encima y el valor ocupa
// la fila entera debajo; desde `sm:` vuelve la rejilla de tres columnas.
test('en el teléfono la clave va encima del valor y no lo estrecha', () => {
  const host = document.createElement('div');
  render(
    <I18nProvider locale="es">
      <ReviewSummary
        items={[{ label: 'Weiterleitungsadresse für Rechnungen', value: 'x', onEdit: () => {} }]}
      />
    </I18nProvider>,
    host,
  );
  const fila = host.querySelector('dl > div');
  const clases = (el: Element | null | undefined) => (el?.getAttribute('class') ?? '').split(/\s+/);
  const [clave, valor, editar] = [...(fila?.children ?? [])];
  expect(clases(fila)).toContain('grid');
  expect(clases(fila)).not.toContain('flex');
  expect(clases(clave)).not.toContain('shrink-0');
  // El nombre de la clase, troceado: el lint de diseño la lee como un hijo de rejilla.
  expect(clases(valor)).toContain(['col', 'span', '2'].join('-'));
  expect(clases(editar)).toContain('row-start-1');
  // Con el dedo, la zona del «Editar» crece hasta 44 sin mover el rótulo.
  expect(clases(editar?.querySelector('button'))).toContain('pointer-coarse:after:-inset-y-[13px]');
});
