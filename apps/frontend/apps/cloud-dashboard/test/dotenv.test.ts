/**
 * El analizador de .env: lo único con ramas de verdad del importador.
 *
 * Importa variables de producción, así que lo que importa aquí no es que acierte
 * con el caso bonito, sino que NO se invente ninguna: una línea rara se ignora y
 * se cuenta, nunca se guarda a medias.
 */
import { expect, test } from 'bun:test';
import { parseDotenv } from '../src/lib/variables.js';

test('lee lo que trae un .env de verdad', () => {
  const { vars, skipped } = parseDotenv(
    [
      '# comentario',
      '',
      'DATABASE_URL=postgres://u:p@host:5432/db',
      'export API_KEY="abc123"',
      "TOKEN='con espacios y = dentro'",
      '  SPACED = valor  ',
    ].join('\n'),
  );
  expect(vars).toEqual([
    { key: 'DATABASE_URL', value: 'postgres://u:p@host:5432/db' },
    { key: 'API_KEY', value: 'abc123' },
    { key: 'TOKEN', value: 'con espacios y = dentro' },
    { key: 'SPACED', value: 'valor' },
  ]);
  expect(skipped).toBe(0);
});

test('ignora y CUENTA lo que no es una asignación usable', () => {
  const { vars, skipped } = parseDotenv(
    ['sin_igual', '=sin_clave', '9MAL=x', 'VACIA=', 'BIEN=1'].join('\n'),
  );
  expect(vars).toEqual([{ key: 'BIEN', value: '1' }]);
  // Las cuatro anteriores: se dicen, no desaparecen en silencio.
  expect(skipped).toBe(4);
});

test('la última repetida gana, como cualquier cargador de .env', () => {
  const { vars } = parseDotenv('A=1\nA=2\nB=3');
  expect(vars).toEqual([
    { key: 'A', value: '2' },
    { key: 'B', value: '3' },
  ]);
});

test('sin comillas no expande variables ni interpreta escapes: el valor viaja tal cual', () => {
  const { vars } = parseDotenv('A=$OTRA\nB=linea\\ncon\\nbarras');
  expect(vars).toEqual([
    { key: 'A', value: '$OTRA' },
    { key: 'B', value: 'linea\\ncon\\nbarras' },
  ]);
});

test('un valor de varias líneas es un valor', () => {
  const pem = `-----BEGIN ${'PRIVATE KEY'}-----\nMIIE=\nab#c\n-----END ${'PRIVATE KEY'}-----`;
  for (const texto of [`CLAVE="${pem}"\nB=1`, `CLAVE='${pem}'\r\nB=1`, `CLAVE=${pem}\nB=1`]) {
    expect(parseDotenv(texto)).toEqual({
      vars: [
        { key: 'CLAVE', value: pem },
        { key: 'B', value: '1' },
      ],
      skipped: 0,
    });
  }
});

test('el comentario del final no es del valor, y una almohadilla pegada sí', () => {
  expect(parseDotenv('A=1 # uno\nB="dos" # x\nC=#fff\nD= # nada\nE=a#b').vars).toEqual([
    { key: 'A', value: '1' },
    { key: 'B', value: 'dos' },
    { key: 'C', value: '#fff' },
    { key: 'E', value: 'a#b' },
  ]);
});

test('lo que descarga el panel se vuelve a importar igual', () => {
  // Como lo escribe dotenvQuote (services/cloud/internal/service/service.go).
  const quote = (v: string) =>
    `"${v.replace(/[\\"\n\r]/g, (c) => ({ '\n': '\\n', '\r': '\\r' })[c] ?? `\\${c}`)}"`;
  for (const value of ['C:\\new\\t', 'di "hola"', 'a\nb\r\nc', "l'été #1", '$HOME `x`']) {
    expect(parseDotenv(`K=${quote(value)}`).vars).toEqual([{ key: 'K', value }]);
  }
});

test('una comilla sin cerrar no se come el resto del fichero', () => {
  expect(parseDotenv(`A="abierta\nB=it's\nC=3`).vars).toEqual([
    { key: 'A', value: '"abierta' },
    { key: 'B', value: "it's" },
    { key: 'C', value: '3' },
  ]);
});
