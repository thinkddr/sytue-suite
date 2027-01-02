/**
 * Las páginas escritas a mano de «Organizar páginas» (`expandirPaginas`,
 * PdfPageOrder.tsx). Ejecutar: `bun test`. Las nativas pasan los mismos casos
 * (`apps/fyne/apps/drive/organizar_test.go`).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';

if (typeof document === 'undefined') GlobalRegistrator.register();

const { expandirPaginas, moverEnLista } = await import('./PdfPageOrder');

test('conserva el orden, las repeticiones y los rangos al revés', () => {
  expect(expandirPaginas('1,3,5-8', 10)).toEqual([1, 3, 5, 6, 7, 8]);
  expect(expandirPaginas(' 8-5 , 2', 10)).toEqual([8, 7, 6, 5, 2]);
  expect(expandirPaginas('3,3', 10)).toEqual([3, 3]);
  expect(expandirPaginas('0,11,x,-3,2-', 10)).toEqual([]);
});

test('un rango enorme se queda en las páginas que hay, y no cuelga el navegador', () => {
  const antes = performance.now();
  expect(expandirPaginas('9-2000000000', 10)).toEqual([9, 10]);
  expect(expandirPaginas('2000000000-9,1', 10)).toEqual([10, 9, 1]);
  expect(performance.now() - antes).toBeLessThan(200);
});

test('mover una página fuera de la lista la deja igual', () => {
  expect(moverEnLista([1, 2, 3, 4], 0, 2)).toEqual([2, 3, 1, 4]);
  expect(moverEnLista([1, 2, 3, 4], 1, 4)).toEqual([1, 2, 3, 4]);
});
