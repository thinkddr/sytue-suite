/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { colorARGB, type AnotacionLeida, type AnotacionNueva } from './api';
import type { ZonaEncontrada } from './censurarBusqueda';
import { ElegirHallazgos, MarcarHallazgos, MARCAS, porMarcar } from './MarcarHallazgos';
import { conTrazo, trazoDe, type Trazo, type Trazos } from './trazoDeHerramienta';
import { VistaContext, type VistaPdf } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');

const hallazgo = (pagina: number, x: number, mas?: Partial<ZonaEncontrada>): ZonaEncontrada => ({
  pagina,
  texto: `en ${x}`,
  zonas: [[x, 10, x + 20, 20]],
  ...mas,
});
const puesta = (pagina: number, tipo: string, rect: AnotacionLeida['rect']): AnotacionLeida => ({
  pagina,
  tipo,
  rect,
});

/** El bloque montado, con lo que ha mandado poner. */
function montar(lista: ZonaEncontrada[], anotaciones: AnotacionLeida[] = [], trabajando = false) {
  const el = document.body.appendChild(document.createElement('div'));
  let trazos: Trazos = {};
  const puestas: AnotacionNueva[][] = [];
  const idas: number[] = [];
  const dibujar = (): void =>
    render(
      <VistaContext.Provider
        value={
          {
            hallazgos: { lista, cual: 0 },
            trazoDe: (h: string) => trazoDe(trazos, h),
            ponerTrazo: (h: string, cambio: Partial<Trazo>) => {
              trazos = conTrazo(trazos, h, cambio);
              dibujar();
            },
          } as unknown as VistaPdf
        }
      >
        <MarcarHallazgos
          t={t}
          anotaciones={anotaciones}
          onIrA={(n) => void idas.push(n)}
          onAnotar={(x) => void puestas.push(x)}
          trabajando={trabajando}
        />
      </VistaContext.Provider>,
      el,
    );
  const pintar = (l = lista, a = anotaciones) =>
    act(() => {
      [lista, anotaciones] = [l, a];
      dibujar();
    });
  void pintar();
  const casillas = () => [...el.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')];
  const boton = () => el.querySelector<HTMLButtonElement>('button.bg-primary');
  const elegir = (cual: number) =>
    act(() => {
      const s = el.querySelector('select')!;
      s.value = String(cual);
      s.dispatchEvent(new Event('change', { bubbles: true }));
    });
  const quitar = () => {
    render(null, el);
    el.remove();
  };
  return { el, pintar, puestas, idas, casillas, boton, elegir, quitar };
}

test('se marca de una vez lo encontrado, menos lo que se quita de la lista', async () => {
  const dosRenglones = hallazgo(2, 50, {
    zonas: [
      [400, 100, 500, 112],
      [50, 80, 90, 92],
    ],
  });
  const m = montar([hallazgo(0, 5), hallazgo(1, 7), dosRenglones]);
  expect(m.boton()!.textContent).toBe(t('pdf.markSearch.apply', { n: 3 }));
  await act(() => m.casillas()[1]!.click());
  expect(m.boton()!.textContent).toBe(t('pdf.markSearch.apply', { n: 2 }));
  await act(() => m.casillas()[2]!.click());
  await act(() => m.casillas()[2]!.click());
  expect(m.boton()!.textContent).toBe(t('pdf.markSearch.apply', { n: 2 }));
  const color = m.el.querySelector<HTMLInputElement>('input[type="color"]')!;
  await act(() => {
    color.value = '#ff0000';
    color.dispatchEvent(new Event('input', { bubbles: true }));
  });
  m.boton()!.click();
  await m.elegir(3);
  expect(m.boton()!.textContent).toBe(t('pdf.markSearch.apply', { n: 3 }));
  m.boton()!.click();
  // El color y la opacidad son los de su herramienta.
  const ambar = colorARGB('#f9b923');
  expect(
    m.puestas.map((p) => p.map((a) => [a.pagina, a.tipo, a.color, a.opacidad, a.cuadros])),
  ).toEqual([
    [
      [0, 'resaltado', [1, 0, 0], 0.4, [[5, 10, 25, 20]]],
      [2, 'resaltado', [1, 0, 0], 0.4, dosRenglones.zonas],
    ],
    [
      [0, 'tachado', ambar, 1, [[5, 10, 25, 20]]],
      [1, 'tachado', ambar, 1, [[7, 10, 27, 20]]],
      [2, 'tachado', ambar, 1, dosRenglones.zonas],
    ],
  ]);
  // Con todas quitadas no hay nada que poner.
  for (const c of m.casillas()) await act(() => c.click());
  expect(m.boton()!.disabled).toBe(true);
  // Y lo quitado era de esa búsqueda, no de la siguiente.
  await m.pintar([hallazgo(4, 9)]);
  expect(m.casillas().map((c) => c.checked)).toEqual([true]);
  m.quitar();
});

test('no se ofrece marcar lo que ya lleva esa marca ni lo que no está en la página', () => {
  const lista = [
    hallazgo(0, 5),
    hallazgo(1, 5),
    hallazgo(0, 60, { comentario: 0 }),
    hallazgo(0, 60, { marcador: 0 }),
    hallazgo(0, 60, { encima: true }),
    hallazgo(-1, 60, { zonas: [] }),
    hallazgo(3, 60, {
      zonas: [
        [400, 100, 500, 112],
        [50, 80, 90, 92],
      ],
    }),
  ];
  const paginas = (leida: string, puestas: AnotacionLeida[]) =>
    porMarcar(lista, leida, puestas).map((h) => h.pagina);
  expect(paginas('Highlight', [])).toEqual([0, 1, 3]);
  expect(paginas('Highlight', [puesta(0, 'Highlight', [4, 9, 26, 21])])).toEqual([1, 3]);
  expect(paginas('Highlight', [puesta(0, 'Highlight', [4, 9, 36, 21])])).toEqual([0, 1, 3]);
  expect(paginas('Highlight', [puesta(0, 'Underline', [4, 9, 26, 21])])).toEqual([0, 1, 3]);
  expect(paginas('Highlight', [puesta(3, 'Highlight', [50, 80, 500, 112])])).toEqual([0, 1]);

  const m = montar([lista[0]!], [puesta(0, 'Highlight', [5, 10, 25, 20])]);
  expect(m.boton()).toBeNull();
  expect(m.el.textContent).toContain(t('pdf.markSearch.none'));
  void m.elegir(1);
  expect(m.boton()!.textContent).toBe(t('pdf.markSearch.apply', { n: 1 }));
  m.quitar();
  const nada = montar([]);
  expect(nada.el.innerHTML).toBe('');
  nada.quitar();
});

test('mientras se guarda otra cosa no se puede marcar y el botón conserva el foco', () => {
  const m = montar([hallazgo(0, 5)], [], true);
  const b = m.boton()!;
  b.focus();
  expect([b.getAttribute('aria-disabled'), document.activeElement === b]).toEqual(['true', true]);
  b.click();
  expect(m.puestas).toEqual([]);
  m.quitar();
});

test('cada marca es la de su herramienta, y desde la lista se va a la página', () => {
  expect(MARCAS.map(([tipo, leida, clave]) => [tipo, leida, t(clave)])).toEqual([
    ['resaltado', 'Highlight', 'Resaltar'],
    ['subrayado', 'Underline', 'Subrayar'],
    ['ondulado', 'Squiggly', 'Subrayado ondulado'],
    ['tachado', 'StrikeOut', 'Tachar'],
  ]);
  const m = montar([hallazgo(6, 5)]);
  m.el.querySelector<HTMLButtonElement>('li button')!.click();
  expect(m.idas).toEqual([7]);
  m.quitar();
});

test('de una lista muy larga se enseña el principio, y se dice cuántas más hay', () => {
  const el = document.createElement('div');
  render(
    <ElegirHallazgos
      t={t}
      encontradas={Array.from({ length: 203 }, (_, i) => hallazgo(0, i))}
      descartadas={new Set([1])}
      onDescartadas={() => {}}
      onIrA={() => {}}
    />,
    el,
  );
  expect(el.querySelectorAll('input').length).toBe(200);
  expect([...el.querySelectorAll('input')].slice(0, 3).map((c) => c.checked)).toEqual([
    true,
    false,
    true,
  ]);
  expect(el.textContent).toContain('+3');
  render(null, el);
});
