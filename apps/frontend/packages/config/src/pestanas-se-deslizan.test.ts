/**
 * LAS PESTAÑAS DEL PDF SE DESLIZAN, NO SE PARTEN (2026-12-20).
 *
 * Las pestañas de modo de «Firmar» —«A mano», «Desde imagen», «Con certificado», «Con mi
 * aplicación oficial»— iban en una fila `flex` sin `shrink-0`: en el teléfono no cabían, el
 * navegador las encogía y cada rótulo se partía en dos líneas («A / mano»). Lo mismo en
 * «Proteger» y «Comparar». La regla es la de `Tabs` de @sytue/ui: la tira se desliza
 * (`overflow-x-auto`, `data-scroll-x` para la auditoría de móvil) y cada pestaña conserva su
 * rótulo en una línea (`shrink-0 whitespace-nowrap`).
 *
 * Mira el fuente: cada `role="tablist"` de los ficheros del PDF. Pareja nativa:
 * `TestFirmarAlEstrechoEsElDeLaWeb` en `apps/fyne/apps/certipdf/dialogos_test.go`. Ejecutar:
 * `bun test`.
 */
import { expect, test } from 'bun:test';
import { readdirSync, readFileSync } from 'node:fs';

const PDF = new URL('../../office/src/pdf/', import.meta.url);

test('cada tira de pestañas del PDF se desliza y no parte sus rótulos', () => {
  const ficheros = readdirSync(PDF).filter((f) => f.endsWith('.tsx') && !f.includes('.test.'));
  let vistas = 0;
  for (const f of ficheros) {
    const fuente = readFileSync(new URL(f, PDF), 'utf8');
    for (const m of fuente.matchAll(/role="tablist"/g)) {
      vistas++;
      // La etiqueta de apertura: desde el `<div` de antes hasta su `>`.
      const inicio = fuente.lastIndexOf('<div', m.index);
      const fin = fuente.indexOf('>\n', m.index);
      const apertura = fuente.slice(inicio, fin);
      // Las pestañas: hasta el cierre de la tira.
      const cuerpo = fuente.slice(fin, fuente.indexOf('</div>', fin));
      const donde = `${f}:${fuente.slice(0, m.index).split('\n').length}`;
      expect(apertura, `${donde}: la tira no se desliza`).toContain('overflow-x-auto');
      expect(apertura, `${donde}: sin data-scroll-x`).toContain('data-scroll-x');
      expect(cuerpo, `${donde}: las pestañas se encogen`).toContain('shrink-0');
      expect(cuerpo, `${donde}: los rótulos se parten`).toContain('whitespace-nowrap');
    }
  }
  // El panel lateral, la cinta y `PestanasDeModo` (firmar, proteger y comparar).
  expect(vistas).toBeGreaterThanOrEqual(3);
});
