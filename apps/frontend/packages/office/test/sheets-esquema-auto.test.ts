// El esquema automático: los vectores que comparte con la app nativa
// (apps/nucleo/formula/analisis/esquema_auto_test.go). Ejecutar: `bun test`.
import { expect, test } from 'bun:test';
import { parseRangeRef } from '../src/editor/sheets/format';
import { extractRefs } from '../src/editor/sheets/formula-edit';
import { esquemaAutomatico } from '../src/editor/sheets/outline';
import v from '../../../../nucleo/formula/analisis/testdata/esquema_auto.json';

test.each(v.casos)('$nombre', ({ celdas, rows, cols, summary }) => {
  const formulas = Object.entries(celdas).map(([ref, f]) => {
    const p = parseRangeRef(ref)!;
    const refs = extractRefs(f).filter((x) => x.sheet === undefined);
    return { c: p.c1, r: p.r1, refs: refs.map((x) => x.rect) };
  });
  const sale = esquemaAutomatico(formulas);
  const corto = (gs: typeof sale.rows) => gs.map((g) => [g.start, g.end, g.level]);
  expect(corto(sale.rows)).toEqual(rows);
  expect(corto(sale.cols)).toEqual(cols);
  expect(sale.summary as unknown).toEqual(summary);
});
