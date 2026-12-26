/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Recortar una grabación sin recodificarla: se leen los fotogramas del WebM que da el
 * navegador y se escribe otro con los del trozo. De paso lleva la duración, que
 * `MediaRecorder` no pone y sin la que no se puede ni buscar en él.
 *
 * Se empieza siempre en un fotograma completo (los demás son diferencias con el
 * anterior), así que el corte de delante cae en el completo más cercano por detrás.
 * La pareja nativa es `apps/fyne/video/grabar.go`: mismos bytes, mismos casos.
 */

const SEGMENTO = 0x18538067;
const INFO = 0x1549a966;
const ESCALA = 0x2ad7b1;
const PISTAS = 0x1654ae6b;
const PISTA = 0xae;
const NUMERO = 0xd7;
const TIPO = 0x83;
const GRUPO = 0x1f43b675;
const HORA = 0xe7;
const BLOQUE_SIMPLE = 0xa3;
const GRUPO_DE_BLOQUE = 0xa0;
const BLOQUE = 0xa1;
const REFERENCIA = 0xfb;

interface Fotograma {
  pista: number;
  ms: number;
  /** Se ve por sí solo: por ahí se puede empezar. */
  completo: boolean;
  /** Las marcas del bloque, menos la de completo. */
  marcas: number;
  datos: Uint8Array;
}

export interface Cinta {
  /** El elemento de las pistas, tal cual venía. */
  pistas: Uint8Array;
  video: number | null;
  fotogramas: Fotograma[];
  duracionMs: number;
}

/** Un número EBML en `i`: su valor y lo que ocupa. `entero` conserva la marca (un id). */
function numero(b: Uint8Array, i: number, entero: boolean): [valor: number, largo: number] | null {
  const primero = b[i];
  if (!primero) return null;
  const largo = Math.clz32(primero) - 23;
  if (i + largo > b.length) return null;
  let v = entero ? primero : primero & (0xff >> largo);
  // Todo a unos es «tamaño desconocido»: lo que escribe un navegador que graba en vivo.
  let unos = (primero | ((0xff << (8 - largo)) & 0xff)) === 0xff;
  for (let k = 1; k < largo; k++) {
    v = v * 256 + b[i + k]!;
    unos &&= b[i + k] === 0xff;
  }
  return [!entero && unos ? Infinity : v, largo];
}

const sinSigno = (b: Uint8Array): number => b.reduce((v, x) => v * 256 + x, 0);

/** Los elementos de `b`, uno a uno; en los de `entrar` se mete dentro. */
function* elementos(
  b: Uint8Array,
  entrar: readonly number[],
): Generator<{ id: number; dentro: Uint8Array; entero: Uint8Array }> {
  let i = 0;
  while (i < b.length) {
    const id = numero(b, i, true);
    const tam = id && numero(b, i + id[1], false);
    if (!id || !tam) return;
    const desde = i + id[1] + tam[1];
    if (entrar.includes(id[0])) {
      i = desde;
      continue;
    }
    // Cortado a medias (se cerró la grabación de golpe): vale lo anterior.
    if (desde + tam[0] > b.length) return;
    const hasta = desde + tam[0];
    yield { id: id[0], dentro: b.subarray(desde, hasta), entero: b.subarray(i, hasta) };
    i = hasta;
  }
}

/** Lo que hay en un WebM; null si no lo es o no trae ni un fotograma. */
export function leerWebm(b: Uint8Array): Cinta | null {
  let pistas: Uint8Array | null = null;
  let video: number | null = null;
  let escala = 1_000_000;
  let hora = 0;
  const fotogramas: Fotograma[] = [];
  const bloque = (d: Uint8Array, completo: boolean | null): void => {
    const pista = numero(d, 0, false);
    if (!pista || d.length < pista[1] + 3) return;
    const i = pista[1];
    const relativo = ((d[i]! << 24) >> 16) | d[i + 1]!;
    const marcas = d[i + 2]!;
    fotogramas.push({
      pista: pista[0],
      ms: Math.round(((hora + relativo) * escala) / 1_000_000),
      completo: completo ?? (marcas & 0x80) !== 0,
      marcas: marcas & 0x0e,
      datos: d.subarray(i + 3),
    });
  };
  for (const e of elementos(b, [SEGMENTO, GRUPO])) {
    if (e.id === INFO) {
      for (const x of elementos(e.dentro, [])) if (x.id === ESCALA) escala = sinSigno(x.dentro);
    } else if (e.id === PISTAS) {
      pistas = e.entero;
      for (const p of elementos(e.dentro, [])) {
        if (p.id !== PISTA) continue;
        const campos = new Map([...elementos(p.dentro, [])].map((x) => [x.id, x.dentro]));
        const n = campos.get(NUMERO);
        const tipo = campos.get(TIPO);
        if (video === null && n && tipo && sinSigno(tipo) === 1) video = sinSigno(n);
      }
    } else if (e.id === HORA) hora = sinSigno(e.dentro);
    else if (e.id === BLOQUE_SIMPLE) bloque(e.dentro, null);
    else if (e.id === GRUPO_DE_BLOQUE) {
      const partes = [...elementos(e.dentro, [])];
      const suyo = partes.find((x) => x.id === BLOQUE);
      if (suyo) bloque(suyo.dentro, !partes.some((x) => x.id === REFERENCIA));
    }
  }
  if (!pistas || !fotogramas.length) return null;
  return { pistas, video, fotogramas, duracionMs: Math.max(...rango(fotogramas)) };
}

/** Los instantes, sin pasar cien mil argumentos a `Math.max`. */
function rango(fs: readonly Fotograma[]): [number] {
  return [fs.reduce((m, f) => Math.max(m, f.ms), 0)];
}

/** Dónde empezaría de verdad un corte pedido en `ms`: el fotograma completo de detrás. */
export function principioDe(c: Cinta, ms: number): number {
  let da: number | null = null;
  for (const f of c.fotogramas) {
    if (!(c.video === null || (f.pista === c.video && f.completo))) continue;
    if (da !== null && f.ms > ms) break;
    da = f.ms;
  }
  return da ?? 0;
}

const texto = (s: string): number[] => [...new TextEncoder().encode(s)];
/** Un entero en `n` bytes, de más a menos peso. */
const entero = (v: number, n: number): number[] =>
  Array.from({ length: n }, (_, i) => Math.floor(v / 256 ** (n - 1 - i)) % 256);
/** El tamaño de un elemento, siempre en 8 bytes: se escribe sin contar antes. */
const tam = (n: number): number[] => [0x01, ...entero(n, 7)];
const elemento = (id: number[], dentro: number[]): number[] => [
  ...id,
  ...tam(dentro.length),
  ...dentro,
];
const real = (v: number): number[] => {
  const d = new DataView(new ArrayBuffer(8));
  d.setFloat64(0, v);
  return [...new Uint8Array(d.buffer)];
};

/** Lo más que cabe entre la hora de un grupo y la de un bloque suyo (16 bits). */
const MAX_GRUPO_MS = 30_000;

/** El WebM con lo que hay entre `desde` y `hasta` (ms), en trozos para un `Blob`. */
export function recortar(c: Cinta, desde = 0, hasta = Infinity): Uint8Array[] {
  const inicio = principioDe(c, desde);
  const van = c.fotogramas.filter((f) => f.ms >= inicio && f.ms <= hasta);
  const grupos: { hora: number; bloques: Uint8Array[] }[] = [];
  for (const f of van) {
    const ms = f.ms - inicio;
    let g = grupos.at(-1);
    if (!g || ms - g.hora > MAX_GRUPO_MS || (f.pista === c.video && f.completo && ms > g.hora)) {
      g = { hora: ms, bloques: [] };
      grupos.push(g);
    }
    const relativo = (ms - g.hora) & 0xffff;
    const marca = f.marcas | (f.completo ? 0x80 : 0);
    g.bloques.push(
      new Uint8Array([
        BLOQUE_SIMPLE,
        ...tam(f.datos.length + 4),
        0x80 | f.pista,
        relativo >> 8,
        relativo & 0xff,
        marca,
      ]),
      f.datos,
    );
  }
  const ultimo = van.reduce((m, f) => Math.max(m, f.ms - inicio), 0);
  const cabecera = elemento(
    [0x1a, 0x45, 0xdf, 0xa3],
    [
      ...elemento([0x42, 0x86], [1]),
      ...elemento([0x42, 0xf7], [1]),
      ...elemento([0x42, 0xf2], [4]),
      ...elemento([0x42, 0xf3], [8]),
      ...elemento([0x42, 0x82], texto('webm')),
      ...elemento([0x42, 0x87], [4]),
      ...elemento([0x42, 0x85], [2]),
    ],
  );
  const info = elemento(
    [0x15, 0x49, 0xa9, 0x66],
    [
      ...elemento([0x2a, 0xd7, 0xb1], entero(1_000_000, 3)),
      ...elemento([0x44, 0x89], real(ultimo)),
      ...elemento([0x4d, 0x80], texto('Sytue Cast')),
      ...elemento([0x57, 0x41], texto('Sytue Cast')),
    ],
  );
  const dentro: Uint8Array[] = [new Uint8Array(info), c.pistas];
  for (const g of grupos) {
    const hora = elemento([HORA], entero(g.hora, 8));
    const largo = g.bloques.reduce((n, b) => n + b.length, hora.length);
    dentro.push(new Uint8Array([0x1f, 0x43, 0xb6, 0x75, ...tam(largo), ...hora]), ...g.bloques);
  }
  const largo = dentro.reduce((n, b) => n + b.length, 0);
  return [new Uint8Array([...cabecera, 0x18, 0x53, 0x80, 0x67, ...tam(largo)]), ...dentro];
}
