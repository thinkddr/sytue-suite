/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LOS DATOS DE UNA TABLA, como texto: leer un número escrito a mano, ordenar por una
 * columna, sumar, y pasar de CSV o TSV a celdas y al revés. Sin DOM: la tabla de la nota
 * la toca `components/tabla-notas.ts`.
 *
 * Es el mismo cálculo que `apps/fyne/apps/notes/tabla_datos.go`, y los dos leen los casos
 * de `apps/fyne/apps/notes/testdata/tabla_datos.json`: una suma que saliera distinta en el
 * teléfono y en el navegador no valdría en ninguno.
 */

/** Un número escrito a mano y lo que lleva alrededor («12,50 €»: el símbolo se conserva). */
export interface Numero {
  n: number;
  /** Cuántos decimales trae escritos. */
  decimales: number;
  antes: string;
  despues: string;
}

const CON_SIMBOLO = /^(\p{Sc}? ?)([-−+]?\d[\d., '’]*?)( ?(?:\p{Sc}|%)?)$/u;
const MILES_CON_HUECO = /^\d{1,3}(?:[ '’]\d{3})+(?:[.,]\d+)?$/;
const MILES = { '.': /^\d{1,3}(?:\.\d{3})+$/, ',': /^\d{1,3}(?:,\d{3})+$/ } as const;

/** Más cifras que estas no caben exactas en un número: un IBAN no se suma. */
const CIFRAS_MAXIMAS = 15;

/**
 * El número que hay escrito en `texto`, o null. `decimal` es el separador del idioma, que
 * solo decide lo ambiguo: «1.234» es mil y pico donde se escribe con coma y uno coma dos
 * donde se escribe con punto. Una fecha («12.03.2026») o una versión («1.2.3») no lo son.
 */
export function numeroDe(texto: string, decimal: string): Numero | null {
  const m = CON_SIMBOLO.exec(texto.replace(/[\u00a0\u202f\s]/g, ' ').trim());
  if (!m) return null;
  let cuerpo = m[2]!;
  let signo = 1;
  if (/^[-−+]/.test(cuerpo)) {
    if (cuerpo[0] !== '+') signo = -1;
    cuerpo = cuerpo.slice(1);
  }
  if (/[ '’]/.test(cuerpo)) {
    if (!MILES_CON_HUECO.test(cuerpo)) return null;
    cuerpo = cuerpo.replace(/[ '’]/g, '');
  }
  let entero = cuerpo;
  let fraccion = '';
  const punto = cuerpo.lastIndexOf('.');
  const coma = cuerpo.lastIndexOf(',');
  if (punto >= 0 || coma >= 0) {
    const sep = punto > coma ? '.' : ',';
    const otro = sep === '.' ? ',' : '.';
    const corte = Math.max(punto, coma);
    const deMiles = MILES[sep].test(cuerpo);
    const unico = cuerpo.indexOf(sep) === corte;
    const conOtro = cuerpo.includes(otro);
    // Un solo separador con tres cifras detrás es lo ambiguo: manda el idioma.
    if (!conOtro && deMiles && (!unico || sep !== decimal)) {
      entero = cuerpo.split(sep).join('');
    } else {
      if (!unico) return null;
      entero = cuerpo.slice(0, corte);
      fraccion = cuerpo.slice(corte + 1);
      if (!fraccion) return null;
      if (conOtro) {
        if (!MILES[otro].test(entero)) return null;
        entero = entero.split(otro).join('');
      }
    }
  }
  if (!entero || entero.length + fraccion.length > CIFRAS_MAXIMAS) return null;
  return {
    n: signo * Number(fraccion ? `${entero}.${fraccion}` : entero),
    decimales: fraccion.length,
    antes: m[1]!,
    despues: m[3]!,
  };
}

/** Si la columna es de números: alguno, y nada que no lo sea (los huecos no cuentan). */
function numerosDe(textos: readonly string[], decimal: string): (Numero | null)[] | null {
  const nums = textos.map((x) => (x.trim() ? numeroDe(x, decimal) : null));
  const hay = nums.some((n) => n !== null);
  return hay && textos.every((x, i) => !x.trim() || nums[i] !== null) ? nums : null;
}

/**
 * En qué orden quedan las filas según el texto de una columna: por valor si toda es de
 * números, y si no por la colación del idioma. Los huecos van al final en los dos
 * sentidos, y lo que empata se queda como estaba.
 */
export function ordenDeFilas(
  textos: readonly string[],
  desc: boolean,
  decimal: string,
  comparar: (a: string, b: string) => number,
): number[] {
  const nums = numerosDe(textos, decimal);
  const sentido = desc ? -1 : 1;
  return textos
    .map((_, i) => i)
    .sort((a, b) => {
      const va = !textos[a]!.trim();
      const vb = !textos[b]!.trim();
      if (va || vb) return va === vb ? a - b : va ? 1 : -1;
      const c = nums ? nums[a]!.n - nums[b]!.n : comparar(textos[a]!.trim(), textos[b]!.trim());
      return c === 0 ? a - b : c * sentido;
    });
}

export type OperacionDeTabla = 'suma' | 'media' | 'recuento';

function escribirNumero(n: number, decimales: number, decimal: string): string {
  const p = 10 ** decimales;
  // Redondeado a mano: `toFixed` y Go deciden distinto los empates.
  return (Math.floor(n * p + 0.5) / p).toFixed(decimales).replace('.', decimal);
}

/** El total de una columna, escrito como se escriben sus celdas; null si no es de números. */
export function totalDe(
  op: OperacionDeTabla,
  textos: readonly string[],
  decimal: string,
): string | null {
  if (op === 'recuento') return String(textos.filter((x) => x.trim()).length);
  const nums = numerosDe(textos, decimal)?.filter((n): n is Numero => n !== null);
  if (!nums) return null;
  const suma = nums.reduce((s, x) => s + x.n, 0);
  let decimales = Math.max(...nums.map((x) => x.decimales));
  let valor = suma;
  if (op === 'media') {
    valor = suma / nums.length;
    decimales = Math.max(decimales, 2);
  }
  let escrito = escribirNumero(valor, decimales, decimal);
  // Una media exacta no lleva ceros de adorno.
  if (op === 'media' && escrito.includes(decimal))
    escrito = escrito.replace(/0+$/, '').replace(/[.,]$/, '');
  const { antes, despues } = nums[0]!;
  return nums.every((x) => x.antes === antes && x.despues === despues)
    ? antes + escrito + despues
    : escrito;
}

/**
 * La fila de totales de unas filas: el total de cada columna que lo tenga, y `rotulo` en la
 * primera si no es de números. null si no hay nada que sumar.
 */
export function filaDeTotales(
  filas: readonly (readonly string[])[],
  op: OperacionDeTabla,
  rotulo: string,
  decimal: string,
): string[] | null {
  const ancho = Math.max(0, ...filas.map((f) => f.length));
  const columna = (k: number) => filas.map((f) => f[k] ?? '');
  const numerica = (k: number) => numerosDe(columna(k), decimal) !== null;
  const out: string[] = [];
  let hay = false;
  for (let k = 0; k < ancho; k++) {
    if (k === 0 && ancho > 1 && !numerica(0)) {
      out.push(rotulo);
      continue;
    }
    const total = totalDe(op, columna(k), decimal);
    if (total !== null) hay = true;
    out.push(total ?? '');
  }
  return hay ? out : null;
}

/** Un CSV (RFC 4180) con las celdas de una tabla: lo que abre cualquier hoja de cálculo. */
export function csvDe(filas: readonly (readonly string[])[]): string {
  return filas
    .map((f) => f.map((c) => (/[",\r\n]/.test(c) ? `"${c.replace(/"/g, '""')}"` : c)).join(','))
    .join('\r\n');
}

/** Hasta dónde se convierte lo pegado: más grande que esto no es una tabla de una nota. */
const MAX_FILAS = 500;
const MAX_COLUMNAS = 50;

/** Las filas de un texto separado por `sep`, con sus comillas; null si está mal formado. */
function leerSeparado(texto: string, sep: string): string[][] | null {
  const filas: string[][] = [[]];
  let celda = '';
  let i = 0;
  const cerrarCelda = () => {
    filas[filas.length - 1]!.push(celda);
    celda = '';
  };
  while (i < texto.length) {
    const c = texto[i]!;
    if (c === '"' && celda === '') {
      let j = i + 1;
      for (;;) {
        const k = texto.indexOf('"', j);
        if (k < 0) return null;
        celda += texto.slice(j, k);
        if (texto[k + 1] !== '"') {
          i = k + 1;
          break;
        }
        celda += '"';
        j = k + 2;
      }
      if (i < texto.length && texto[i] !== sep && texto[i] !== '\n') return null;
      continue;
    }
    if (c === sep) {
      cerrarCelda();
      // «Hola, Ana» es una frase: en un CSV el separador va pegado a lo que sigue.
      if (sep !== '\t' && texto[i + 1] === ' ') return null;
    } else if (c === '\n') {
      cerrarCelda();
      filas.push([]);
    } else celda += c;
    i++;
  }
  cerrarCelda();
  return filas;
}

/**
 * Las celdas de un texto pegado si es una tabla: TSV (lo que copia una hoja de cálculo) o
 * CSV con coma o punto y coma, de dos filas y dos columnas por lo menos y todas del mismo
 * ancho. Con la menor duda, null: entra como el texto que es.
 */
export function tablaDeTexto(texto: string): string[][] | null {
  const limpio = texto.replace(/\r\n?/g, '\n').replace(/\n+$/, '');
  for (const sep of ['\t', ';', ',']) {
    if (!limpio.includes(sep)) continue;
    const filas = leerSeparado(limpio, sep);
    const ancho = filas?.[0]?.length ?? 0;
    if (
      filas &&
      filas.length >= 2 &&
      filas.length <= MAX_FILAS &&
      ancho >= 2 &&
      ancho <= MAX_COLUMNAS &&
      filas.every((f) => f.length === ancho)
    )
      return filas.map((f) => f.map((c) => c.trim()));
  }
  return null;
}

/** El separador decimal del idioma. */
export function decimalDe(locale: string): string {
  return (
    new Intl.NumberFormat(locale).formatToParts(1.5).find((p) => p.type === 'decimal')?.value ?? '.'
  );
}
