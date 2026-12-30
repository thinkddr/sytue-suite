/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El comprobador de accesibilidad de Diapos (slides/accesibilidad.ts), con los vectores que
 * recorre también la app nativa. El panel está en slides-lienzo.test.tsx.
 *   cd apps/frontend && bun test packages/office/test/slides-accesibilidad.test.ts
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
if (typeof document === 'undefined') GlobalRegistrator.register();

import { expect, test } from 'bun:test';
import vectores from './vectores/diapos-accesibilidad.json';
import {
  corregirAviso,
  revisarDiapos,
  type Aviso,
  type Vista,
} from '../src/editor/slides/accesibilidad';
import { slideVisuals, stageHeight } from '../src/editor/slides/SlidesCanvas';
import type { Pixeles } from '../src/editor/slides/fondos';
import { layoutEditBoxes } from '../src/editor/slides/disenos';
import { conAlt, esAdorno } from '../src/editor/slides/textoAlt';
import type { SlideBox, SlidesModel } from '../src/editor/types';

for (const c of vectores.casos)
  test(c.nombre, () => {
    const m = c.modelo as unknown as SlidesModel;
    const antes = JSON.stringify(m);
    const vista: Vista = {
      aspecto: slideVisuals,
      alto: stageHeight(m.size),
      pixeles: (src) => (vectores.imagenes as Record<string, Pixeles>)[src] ?? null,
    };
    const avisos = revisarDiapos(m, vista);
    const esperados = c.avisos as (Aviso & { orden?: string[]; queda?: unknown })[];
    expect(avisos).toEqual(esperados.map(({ orden: _o, queda: _q, ...a }) => a));
    avisos.forEach((a, i) => {
      const cambio = corregirAviso(m, a, vista);
      expect(cambio !== null).toBe(a.arreglo);
      if (!cambio) return;
      const { slides, master } = { ...m, ...cambio };
      const l = master?.layouts?.find((x) => a.patron && x.id === a.diapo);
      const cajas = a.patron
        ? l
          ? layoutEditBoxes(l)
          : master!.boxes
        : slides.find((s) => s.id === a.diapo)!.boxes;
      const { orden, queda } = esperados[i]!;
      if (orden) expect(cajas.map((b) => b.id)).toEqual(orden);
      else expect(cajas.find((b) => b.id === a.caja)).toEqual(queda as never);
      // Corregido, ya no sale; y no toca las demás diapositivas.
      const quedan = revisarDiapos({ ...m, ...cambio }, vista);
      expect(
        quedan.some((x) => x.tipo === a.tipo && x.diapo === a.diapo && x.caja === a.caja),
      ).toBe(false);
      expect(slides.filter((s) => m.slides.includes(s))).toHaveLength(
        m.slides.length - (a.patron ? 0 : 1),
      );
    });
    expect(JSON.stringify(m)).toBe(antes);
  });

test('describir una imagen le quita la marca de adorno; vaciar el campo no la pone', () => {
  const b = { id: 'i', x: 0, y: 0, w: 1, h: 1, kind: 'image', html: '' } as SlideBox;
  const adorno: SlideBox = { ...b, decorative: true };
  expect(esAdorno(adorno)).toBe(true);
  expect(conAlt(adorno, ' ')).toEqual(adorno);
  expect(conAlt(adorno, 'Mar')).toEqual({ ...b, alt: 'Mar' });
  expect(conAlt({ ...b, alt: 'Mar' }, '')).toEqual(b);
});
