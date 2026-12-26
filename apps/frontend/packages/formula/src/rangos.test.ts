// Los rangos que leen las fórmulas: quién se recalcula cuando cambia algo dentro, y que sus
// valores se leen una vez para todas. El gemelo de Go es rangos_test.go. `bun test`.
import { expect, test } from 'bun:test';
import { Engine } from './engine.js';

const H = 'Hoja1';

test('un total de columna, fila o rango se entera de lo que cambia dentro por otra fórmula', () => {
  const e = new Engine();
  e.defineName('Todo', 'Hoja1!$A:$A');
  e.setCell(H, 'B1', '1');
  e.setCell(H, 'A5', '=B1'); // cambia sin que nadie la escriba
  const totales = ['=SUM(A:A)', '=SUM(5:5)', '=SUM(A1:A200000)', '=SUM(A1:A100)', '=SUM(Todo)'];
  totales.forEach((f, i) => e.setCell(H, `D${i + 10}`, f));
  const leidos = () => totales.map((_, i) => e.getValue(H, `D${i + 10}`));
  expect(leidos()).toEqual([1, 1, 1, 1, 1]);
  e.setCell(H, 'B1', '7');
  expect(leidos()).toEqual([7, 7, 7, 7, 7]);
  e.setCell(H, 'A9000', '1'); // más abajo de lo que había
  expect(leidos()).toEqual([8, 7, 8, 7, 8]);
});

test('lo que derrama una fórmula cuenta en los totales que ya se habían leído', () => {
  const e = new Engine();
  e.setCell(H, 'B1', '=SUM(A:A)');
  e.setCell(H, 'C1', '=COUNT(A4:A99)');
  e.setCell(H, 'E1', '=SEQUENCE(2)'); // con otra matriz en el libro, una vacía no se recuerda
  expect([e.getValue(H, 'C1'), e.getValue(H, 'B1')]).toEqual([0, 0]);
  e.setCell(H, 'A3', '=SEQUENCE(4)'); // acaba en A6, por debajo de lo escrito
  expect([e.getValue(H, 'C1'), e.getValue(H, 'B1')]).toEqual([3, 10]);
});

/** Un número al azar de 0 a n-1, siempre los mismos. */
function dado(semilla: number): (n: number) => number {
  let s = semilla;
  return (n) => {
    s = (s * 48_271) % 2_147_483_647;
    return s % n;
  };
}

test('tras cada edición, lo mismo que un libro recién abierto', () => {
  const azar = dado(7);
  const col = (): string => 'ABCDEF'[azar(6)]!;
  const fila = (): number => azar(40) + 1;
  const ref = (): string => col() + fila();
  const formulas: (() => string)[] = [
    () => String(azar(50)),
    () => String(azar(50)),
    () => '',
    () => `=${ref()}+1`,
    () => `=IF(${ref()}>20,${ref()},${ref()})`,
    () => `=SUM(${col()}:${col()})`,
    () => `=COUNT(${fila()}:${fila()})`,
    () => `=SUM(${ref()}:${ref()})`,
    () => `=IFERROR(VLOOKUP(${azar(50)},$A$1:$C$40,2,FALSE),"no")`,
    () => `=IFERROR(SUM($A$1:$C$40),0)`,
    () => `=COUNTBLANK($A$1:$C$40)`,
    () => `=SEQUENCE(${azar(4) + 1})`,
    () => `=SUBTOTAL(9,$D$1:$F$40)`,
  ];
  for (let vuelta = 0; vuelta < 12; vuelta++) {
    const vivo = new Engine();
    const celdas = new Map<string, string>();
    for (let paso = 0; paso < 60; paso++) {
      const a1 = ref();
      const raw = formulas[azar(formulas.length)]!();
      vivo.setCell(H, a1, raw);
      celdas.set(a1, raw);
      if (paso % 3 > 0) continue;
      const nuevo = new Engine();
      for (const [k, v] of celdas) nuevo.setCell(H, k, v);
      for (const [k, v] of celdas) {
        const hay = vivo.getDisplay(H, k);
        const debe = nuevo.getDisplay(H, k);
        // En un ciclo, a quién le toca el #CIRC! depende de por dónde se empiece a leer.
        if (hay === debe || `${hay}${debe}`.includes('#CIRC!')) continue;
        expect(`${vuelta}.${paso} ${k} ${v} ${hay}`).toBe(debe);
      }
    }
  }
}, 60_000);

test('miles de búsquedas sobre la misma tabla no la apuntan ni la leen una vez cada una', () => {
  const e = new Engine();
  const n = 3000;
  for (let i = 1; i <= n; i++) {
    e.setCell(H, `A${i}`, `c${i}`);
    e.setCell(H, `C${i}`, String(i));
  }
  // Eran 27 millones de apuntes y 5,7 GB; el plazo de la prueba son 5 segundos.
  for (let i = 1; i <= n; i++) e.setCell(H, `E${i}`, `=VLOOKUP("c${i}",$A$1:$C$${n},3,FALSE)`);
  for (let i = 1; i <= n; i++) e.getValue(H, `E${i}`);
  e.setCell(H, 'C7', '70');
  expect(e.getValue(H, 'E7')).toBe(70);
  expect(e.getValue(H, `E${n}`)).toBe(n);
});
