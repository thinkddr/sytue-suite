/**
 * Con el dedo, el pie de una fila de la libreta —los estados de etiqueta— empieza donde
 * su texto.
 *
 * El asa va ahí en la línea (24 px) y el cuerpo ya se corre con ella (`padding-left:
 * 4.25rem`); el pie se quedaba con el `pl-8` del ratón y «● Alta» caía bajo el asa, 36 px a
 * la izquierda del texto que califica. Ningún test de componente lo ve: es una regla de
 * la hoja, dentro de una media query.
 */
import { expect, test } from 'bun:test';

const css = await Bun.file(new URL('./app.css', import.meta.url)).text();

test('con el dedo, el pie de la fila se corre con el asa igual que su cuerpo', () => {
  const asa = '.notes-stream-note:has(> header > button.cursor-grab)';
  const cuerpo = css.indexOf(`${asa} > .notes-stream-body {`);
  const pie = css.indexOf(`${asa} > footer {`);
  expect(cuerpo).toBeGreaterThan(-1);
  expect(pie).toBeGreaterThan(cuerpo);
  // Las dos, en el mismo bloque de puntero grueso.
  const bloque = css.lastIndexOf('@media (pointer: coarse) {', cuerpo);
  expect(bloque).toBeGreaterThan(-1);
  expect(css.slice(bloque, pie)).not.toContain('\n}\n');
  // El cuerpo a 4.25rem y el pie 2 px antes, como con ratón (`pl-[2.125rem]` y `pl-8`).
  expect(css.slice(cuerpo, css.indexOf('}', cuerpo))).toContain('padding-left: 4.25rem');
  expect(css.slice(pie, css.indexOf('}', pie))).toContain('padding-left: 4.125rem');
});
