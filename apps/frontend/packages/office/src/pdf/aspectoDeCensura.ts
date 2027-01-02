/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se verá encima de lo censurado: el recuadro, el texto y los códigos del motivo; y las
 * zonas pendientes que viajan en el propio PDF, puestas al día con las de la pantalla. Quien
 * pinta de verdad es el motor (`pdfredactencima.go`); esto lo imita para enseñarlo antes.
 */
import { guardar, leer } from '../editor/recuerdos';
import type { EncimaDeCensura, Pagina } from './api';
import type { MarcaCensura } from './censurarBusqueda';
import { paginasPedidas } from './visor';

/** `relleno` de una zona sin recuadro. */
export const SIN_RECUADRO = 'no';
export const TEXTO_MAXIMO = 500;
export const TAMANO_MAXIMO = 200;

const HEX = /^#[0-9a-f]{6}$/;
const color = (v: unknown): string => {
  const s = typeof v === 'string' ? v.toLowerCase() : '';
  return HEX.test(s) ? s : '';
};

/** El color de la letra: el elegido, o el que se lea sobre el recuadro. */
export function tintaDe(e: EncimaDeCensura): string {
  if (color(e.color)) return color(e.color);
  if (e.relleno === SIN_RECUADRO) return '#000000';
  const n = parseInt((color(e.relleno) || '#000000').slice(1), 16);
  const luz = 0.299 * (n >> 16) + 0.587 * ((n >> 8) & 255) + 0.114 * (n & 255);
  return luz < 127.5 ? '#ffffff' : '#000000';
}

/** Solo lo que se aparta del recuadro negro, y nada que el motor no admita. */
export function normal(v: unknown): EncimaDeCensura {
  const x = (v ?? {}) as EncimaDeCensura;
  const relleno = x.relleno === SIN_RECUADRO ? SIN_RECUADRO : color(x.relleno);
  const out: EncimaDeCensura = relleno && relleno !== '#000000' ? { relleno } : {};
  const texto = typeof x.texto === 'string' ? x.texto.trim().slice(0, TEXTO_MAXIMO) : '';
  if (!texto) return out;
  const tamano = Number(x.tamano) || 0;
  const suyo = color(x.color);
  return {
    ...out,
    texto,
    ...(suyo && suyo !== tintaDe(out) && { color: suyo }),
    ...(tamano >= 1 && { tamano: Math.min(tamano, TAMANO_MAXIMO) }),
    ...((x.alineacion === 'izquierda' || x.alineacion === 'derecha') && {
      alineacion: x.alineacion,
    }),
    ...(x.repetir === true && { repetir: true }),
    ...(x.remates === true && { remates: true }),
    ...(x.negrita === true && { negrita: true }),
  };
}

export const mismoAspecto = (
  a: EncimaDeCensura | undefined,
  b: EncimaDeCensura | undefined,
): boolean => JSON.stringify(normal(a)) === JSON.stringify(normal(b));

/**
 * La zona con ese aspecto; el recuadro negro no se escribe. La que ya se ve así no se toca: en el
 * documento sigue siendo la misma.
 */
export function conAspecto(m: MarcaCensura, encima: EncimaDeCensura): MarcaCensura {
  if (mismoAspecto(m.encima, encima)) return m;
  const { encima: _, ...zona } = m;
  return Object.keys(encima).length > 0 ? { ...zona, encima } : zona;
}

/* --- Los códigos del motivo -------------------------------------------------- */

const letras = (de: string, hay: string): string[] => Array.from(hay, (l) => `${de}(${l})`);

/** Son códigos: ni se traducen ni se explican. */
export const CODIGOS: Readonly<Record<'foia' | 'privacy' | 'reglamento', readonly string[]>> = {
  foia: [...letras('(b)', '123456'), ...letras('(b)(7)', 'ABCDEF'), '(b)(8)', '(b)(9)'],
  privacy: ['(d)(5)', '(j)(2)', ...letras('(k)', '1234567')],
  reglamento: ['Art. 4(1)(a)', 'Art. 4(1)(b)', 'Art. 4(2)', 'Art. 4(3)'],
};

const entreComas = (texto: string): string => `, ${texto.trim()}, `;

export const llevaCodigo = (texto: string, codigo: string): boolean =>
  entreComas(texto).includes(entreComas(codigo));

/** Pone el código detrás de lo que ya dice o, si lo decía, lo quita. */
export function alternarCodigo(texto: string, codigo: string): string {
  if (llevaCodigo(texto, codigo))
    return entreComas(texto).replace(entreComas(codigo), ', ').slice(2, -2);
  return texto.trim() ? `${texto.trim()}, ${codigo}` : codigo;
}

/* --- Lo que recuerda el dispositivo ------------------------------------------ */

export interface AjustesDeCensura {
  /** El de las zonas nuevas. */
  encima: EncimaDeCensura;
  /** Los códigos propios. */
  codigos: string[];
}

export function leerAjustes(): AjustesDeCensura {
  const v = leer('pdfCensura') as Partial<AjustesDeCensura> | null;
  const codigos = Array.isArray(v?.codigos) ? v.codigos : [];
  return {
    encima: normal(v?.encima),
    codigos: codigos.filter((c) => typeof c === 'string' && c.trim() !== ''),
  };
}

export const guardarAjustes = (a: AjustesDeCensura): void => guardar('pdfCensura', a);

/* --- Las del documento ------------------------------------------------------- */

/** El fichero redondea lo que se le escribe. */
const mismoSitio = (a: MarcaCensura, b: MarcaCensura): boolean =>
  a.pagina === b.pagina && a.rect.every((v, i) => Math.abs(v - b.rect[i]!) < 0.05);

const buscar = (en: readonly MarcaCensura[], m: MarcaCensura): MarcaCensura | undefined =>
  en.find((x) => mismoSitio(x, m));

export const mismasMarcas = (a: readonly MarcaCensura[], b: readonly MarcaCensura[]): boolean =>
  a.length === b.length &&
  a.every((m) => {
    const otra = buscar(b, m);
    return otra !== undefined && mismoAspecto(m.encima, otra.encima);
  });

/**
 * Las de la pantalla con el documento releído: `antes` son las que tenía y `ahora` las que
 * tiene. Lo que aquí se ha cambiado y no se ha guardado sigue como estaba.
 */
export function alDia(
  zonas: readonly MarcaCensura[],
  antes: readonly MarcaCensura[],
  ahora: readonly MarcaCensura[],
): MarcaCensura[] {
  const suyas = ahora.flatMap((m) => {
    const mia = buscar(zonas, m);
    const era = buscar(antes, m);
    if (!mia) return era ? [] : [m];
    const cambiada = era !== undefined && !mismoAspecto(mia.encima, era.encima);
    return [cambiada ? conAspecto(m, normal(mia.encima)) : m];
  });
  return [...suyas, ...zonas.filter((z) => !buscar(ahora, z) && !buscar(antes, z))];
}

/**
 * Remapea el número de página de cada marca de censura según `orden`, donde `orden[nueva]` es el
 * índice 0-based de la página original (o `-1` para una página recién insertada). Las páginas
 * borradas descartan sus zonas; las duplicadas copian la zona sin `indice`.
 */
export function reordenarMarcas(
  zonas: readonly MarcaCensura[],
  orden: readonly number[],
): MarcaCensura[] {
  const usadas = new Set<number>();
  const out: MarcaCensura[] = [];
  for (let nueva = 0; nueva < orden.length; nueva++) {
    const vieja = orden[nueva]!;
    if (vieja < 0) continue;
    const duplicada = usadas.has(vieja);
    usadas.add(vieja);
    for (const z of zonas) {
      if (z.pagina !== vieja) continue;
      if (duplicada) {
        const { indice: _, ...copia } = z;
        out.push({ ...copia, pagina: nueva });
      } else {
        out.push({ ...z, pagina: nueva });
      }
    }
  }
  return out;
}

/**
 * Deduce la permutación `orden[nueva] = vieja` (0-based, `-1` si es nueva) de una operación
 * `op: 'paginas'`; `null` si las páginas no cambian de número.
 */
export function ordenDePaginas(
  campos: Record<string, unknown> | undefined,
  totalAntes: number,
  hojasAntes: readonly Pick<Pagina, 'ancho' | 'alto'>[],
  totalDespues?: number,
): number[] | null {
  if (!campos || totalAntes <= 0) return null;
  const op = typeof campos.op === 'string' ? campos.op : '';
  const texto = typeof campos.paginas === 'string' ? campos.paginas : '';
  switch (op) {
    case 'extraer': {
      const pedidas = paginasPedidas(texto, totalAntes, hojasAntes);
      return pedidas && pedidas.length > 0 ? pedidas.map((n) => n - 1) : null;
    }
    case 'borrar': {
      const pedidas = paginasPedidas(texto, totalAntes, hojasAntes);
      if (!pedidas) return null;
      const quitadas = new Set(pedidas);
      return Array.from({ length: totalAntes }, (_, i) => i).filter((i) => !quitadas.has(i + 1));
    }
    case 'invertir': {
      const todas = Array.from({ length: totalAntes }, (_, i) => i);
      if (texto.trim() === '') return todas.reverse();
      const pedidas = paginasPedidas(texto, totalAntes, hojasAntes);
      if (!pedidas || pedidas.length < 2) return null;
      const pos = pedidas.map((n) => n - 1);
      for (let i = 0; i < pos.length; i++) todas[pos[i]!] = pos[pos.length - 1 - i]!;
      return todas;
    }
    case 'insertar':
    case 'indice': {
      const anadidas = Math.max(0, (totalDespues ?? totalAntes) - totalAntes);
      if (anadidas === 0) return null;
      const raw = Number(campos.tras ?? campos.despues_de);
      const despuesDe = Number.isFinite(raw)
        ? Math.max(0, Math.min(totalAntes, Math.trunc(raw)))
        : totalAntes;
      return [
        ...Array.from({ length: despuesDe }, (_, i) => i),
        ...Array.from({ length: anadidas }, () => -1),
        ...Array.from({ length: totalAntes - despuesDe }, (_, i) => despuesDe + i),
      ];
    }
    case 'reemplazar': {
      const pedidas = paginasPedidas(texto, totalAntes, hojasAntes);
      if (!pedidas || pedidas.length === 0) return null;
      const quitadas = new Set(pedidas.map((n) => n - 1));
      const primera = Math.min(...quitadas);
      const quedan = Array.from({ length: totalAntes }, (_, i) => i).filter(
        (i) => !quitadas.has(i),
      );
      const anadidas = Math.max(0, (totalDespues ?? totalAntes) - quedan.length);
      const antes = quedan.filter((i) => i < primera);
      const despues = quedan.filter((i) => i > primera);
      return [...antes, ...Array.from({ length: anadidas }, () => -1), ...despues];
    }
    default:
      return null;
  }
}

/* --- Cómo quedará ------------------------------------------------------------ */

/** Lo que sube la letra y lo que ocupa una línea, en cuerpos; y lo que se separa del borde. */
export const SUBE = 0.905;
export const LINEA = 1.117;
export const AIRE = 1;
/** Una hoja entera de letra de un punto no se lee: con esto la muestra ya está llena. */
const TOPE_DE_REPETIDO = 200;

function partir(texto: string, cabe: number, medir: (s: string) => number): string[] {
  const out: string[] = [];
  for (const parrafo of texto.split('\n')) {
    let linea = '';
    for (const palabra of parrafo.split(/\s+/).filter(Boolean)) {
      const junta = linea ? `${linea} ${palabra}` : palabra;
      if (medir(junta) <= cabe) {
        linea = junta;
        continue;
      }
      if (linea) out.push(linea);
      let resto = Array.from(palabra);
      while (resto.length > 1 && medir(resto.join('')) > cabe) {
        let n = 1;
        while (medir(resto.slice(0, n + 1).join('')) <= cabe) n++;
        out.push(resto.slice(0, n).join(''));
        resto = resto.slice(n);
      }
      linea = resto.join('');
    }
    out.push(linea);
  }
  return out;
}

/** El tamaño y las líneas de un texto en una zona; `medir` da lo que ocupa, en cuerpos. */
export function componer(
  e: EncimaDeCensura,
  ancho: number,
  alto: number,
  medir: (s: string) => number,
): { tamano: number; lineas: string[] } {
  const texto = (e.texto ?? '').trim();
  const cabe = Math.max(ancho - 2 * AIRE, 0);
  const lineasA = (tamano: number) => partir(texto, cabe / tamano, medir);
  if (e.repetir) {
    const tamano = e.tamano || Math.max(Math.min(8, alto / LINEA), 1);
    const lineas = lineasA(tamano);
    if (lineas.length === 1) {
      const hueco = medir(' ');
      const veces = Math.floor((cabe / tamano + hueco) / (medir(lineas[0]!) + hueco));
      lineas[0] = Array(Math.min(Math.max(veces, 1), TOPE_DE_REPETIDO))
        .fill(lineas[0])
        .join(' ');
    }
    let filas = Math.min(Math.max(Math.floor(alto / (LINEA * tamano)), 1), TOPE_DE_REPETIDO);
    if (filas > lineas.length) filas -= filas % lineas.length;
    return { tamano, lineas: Array.from({ length: filas }, (_, i) => lineas[i % lineas.length]!) };
  }
  if (e.tamano) return { tamano: e.tamano, lineas: lineasA(e.tamano) };
  // El mayor en que cabe sin partir ninguna palabra; si no lo hay, partiéndolas.
  const larga = Math.max(...texto.split(/\s+/).map(medir), 1e-6);
  let tamano = Math.min(14, cabe / larga);
  if (tamano < 4) tamano = 4;
  for (;;) {
    const lineas = lineasA(tamano);
    if (lineas.length * LINEA * tamano <= alto || tamano <= 1) return { tamano, lineas };
    tamano = Math.max(tamano - 0.25, 1);
  }
}
