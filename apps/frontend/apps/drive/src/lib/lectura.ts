/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un Markdown con formato y un CSV como tabla, para la vista previa. El fichero lo pudo
 * escribir cualquiera, así que de aquí NO sale HTML: salen bloques de tipos cerrados y
 * celdas de texto, y la pantalla los pinta con sus elementos. Un enlace o una imagen se
 * escriben con su dirección al lado y no se cargan: abrir un fichero no puede avisar a
 * nadie. La nativa lee igual (`apps/fyne/apps/drive/lectura.go`), con los casos de su
 * `testdata/mejoras.json`.
 */
import { trozosDe, type Trozo } from '@sytue/ai';

export type BloqueMd =
  | { tipo: 'h1' | 'h2' | 'h3' | 'p' | 'cita'; trozos: Trozo[] }
  /** `marca` es «•», «3.», «☐» o «☑»; `nivel`, cuánto va sangrado. */
  | { tipo: 'li'; marca: string; nivel: number; trozos: Trozo[] }
  | { tipo: 'codigo'; texto: string }
  | { tipo: 'raya' };

const TITULO = /^ {0,3}(#{1,6})\s+(.*?)\s*#*$/;
const LISTA = /^(\s*)([-*+]|\d{1,9}[.)])\s+(?:\[([ xX])\]\s+)?(.*)$/;
const CITA = /^ {0,3}>\s?(.*)$/;
const RAYA = /^ {0,3}(?:(?:-\s*){3,}|(?:\*\s*){3,}|(?:_\s*){3,})$/;
const VALLA = /^ {0,3}(```|~~~)/;
const ENLACE = /(!?)\[([^\]]*)\]\(\s*<?([^()\s>]+)>?[^()]*\)/g;
/** Sustituto del guion bajo de «snake_case»: dentro de una palabra no es cursiva. */
const BAJO = '\uE000';

/** Bloques que se pintan como mucho: un fichero de un megabyte de «#» no cuelga la vista. */
export const TOPE_BLOQUES = 5000;
/** Un renglón más largo se enseña sin formato: buscarle marcas a uno de un megabyte cuelga. */
const TOPE_LINEA = 4000;

function enLinea(texto: string): Trozo[] {
  if (texto.length > TOPE_LINEA) return [{ texto }];
  const plano = texto
    .replace(ENLACE, (_, imagen: string, rotulo: string, destino: string) =>
      imagen
        ? rotulo || destino
        : rotulo === destino || !rotulo
          ? destino
          : `${rotulo} (${destino})`,
    )
    .replace(/`([^`]+)`/g, '$1')
    .replace(/(?<=[\p{L}\p{N}])_(?=[\p{L}\p{N}])/gu, BAJO);
  return trozosDe(plano).map((t) => ({ ...t, texto: t.texto.replaceAll(BAJO, '_') }));
}

export function leerMarkdown(texto: string): BloqueMd[] {
  const out: BloqueMd[] = [];
  let parrafo: string[] = [];
  let codigo: string[] | null = null;
  let valla = '';
  const cerrar = (): void => {
    if (parrafo.length) out.push({ tipo: 'p', trozos: enLinea(parrafo.join(' ')) });
    parrafo = [];
  };
  for (const l of texto
    .replace(/^\uFEFF/, '')
    .replace(/\r\n?/g, '\n')
    .split('\n')) {
    if (out.length >= TOPE_BLOQUES) break;
    if (codigo) {
      if (l.trim().startsWith(valla)) {
        out.push({ tipo: 'codigo', texto: codigo.join('\n') });
        codigo = null;
      } else codigo.push(l);
      continue;
    }
    const v = VALLA.exec(l);
    if (v) {
      cerrar();
      codigo = [];
      valla = v[1]!;
      continue;
    }
    if (l.trim() === '') {
      cerrar();
      continue;
    }
    if (l.length > TOPE_LINEA) {
      parrafo.push(l.trim());
      continue;
    }
    if (RAYA.test(l)) {
      cerrar();
      out.push({ tipo: 'raya' });
      continue;
    }
    const h = TITULO.exec(l);
    if (h) {
      cerrar();
      out.push({
        tipo: h[1]!.length === 1 ? 'h1' : h[1]!.length === 2 ? 'h2' : 'h3',
        trozos: enLinea(h[2]!),
      });
      continue;
    }
    const li = LISTA.exec(l);
    if (li) {
      cerrar();
      const marca = li[2]!;
      out.push({
        tipo: 'li',
        marca:
          li[3] === undefined
            ? /^\d/.test(marca)
              ? marca.slice(0, -1) + '.'
              : '•'
            : li[3] === ' '
              ? '☐'
              : '☑',
        nivel: Math.min(Math.floor(li[1]!.replaceAll('\t', '    ').length / 2), 5),
        trozos: enLinea(li[4]!),
      });
      continue;
    }
    const c = CITA.exec(l);
    if (c) {
      cerrar();
      out.push({ tipo: 'cita', trozos: enLinea(c[1]!) });
      continue;
    }
    parrafo.push(l.trim());
  }
  cerrar();
  // Una valla sin cerrar llega hasta el final, como en cualquier visor.
  if (codigo) out.push({ tipo: 'codigo', texto: codigo.join('\n') });
  return out;
}

/** Cómo estaba escrito el fichero: al guardarlo vuelve a quedar igual. */
export interface FormaTexto {
  bom: boolean;
  crlf: boolean;
}

/** El texto de un fichero para editarlo. Lanza si no es UTF-8: guardarlo lo estropearía. */
export function leerTexto(datos: ArrayBuffer | Uint8Array): { texto: string; forma: FormaTexto } {
  const s = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true }).decode(datos),
    bom = s.startsWith('\uFEFF'),
    crlf = s.includes('\r\n');
  return { texto: (bom ? s.slice(1) : s).replace(/\r\n?/g, '\n'), forma: { bom, crlf } };
}
export const cerrarTexto = (texto: string, { bom, crlf }: FormaTexto): string =>
  (bom ? '\uFEFF' : '') + (crlf ? texto.replaceAll('\n', '\r\n') : texto);

export interface Tabla {
  filas: string[][];
  /** Había más de lo que se enseña. */
  recortada: boolean;
}
export const TOPE_FILAS = 500;
export const TOPE_COLUMNAS = 50;

/**
 * Un CSV (RFC 4180) en filas: comillas dobles, saltos dentro de las comillas y separador
 * coma, punto y coma, tabulador o barra, el que más salga en la primera línea. Unas
 * comillas sin cerrar llegan hasta el final en vez de dar error: esto es para mirar.
 */
export function leerTabla(texto: string): Tabla {
  const s = texto.replace(/^\uFEFF/, '').replace(/\r\n?/g, '\n');
  const primera = s.split('\n', 1)[0]!;
  const veces = (x: string): number => primera.split(x).length;
  const separador = [',', ';', '\t', '|'].reduce((a, b) => (veces(b) > veces(a) ? b : a));
  const filas: string[][] = [];
  let fila: string[] = [],
    celda = '',
    dentro = false,
    recortada = false;
  const cerrarCelda = (): void => {
    if (fila.length < TOPE_COLUMNAS) fila.push(celda);
    else recortada = true;
    celda = '';
  };
  const cerrarFila = (): void => {
    cerrarCelda();
    if (fila.some((x) => x.trim() !== '')) filas.push(fila);
    fila = [];
  };
  for (let i = 0; i < s.length; i++) {
    if (filas.length >= TOPE_FILAS) return { filas, recortada: true };
    const c = s[i]!;
    if (dentro) {
      if (c !== '"') celda += c;
      else if (s[i + 1] === '"') celda += s[++i]!;
      else dentro = false;
    } else if (c === '"' && celda === '') dentro = true;
    else if (c === separador) cerrarCelda();
    else if (c === '\n') cerrarFila();
    else celda += c;
  }
  if (celda !== '' || fila.length) cerrarFila();
  return { filas, recortada };
}

/**
 * Las filas como CSV, con la marca de orden de bytes que Excel necesita para los acentos.
 * El nombre de un fichero lo pudo poner otro: el que empieza por = + - @ lleva delante una
 * comilla para que la hoja de cálculo no lo tome por una fórmula (`CeldaCSV` de
 * `apps/nucleo/bases/dominio`).
 */
export function escribirTabla(filas: readonly (readonly string[])[]): string {
  const celda = (x: string): string => {
    const v = /^[=+\-@\t\r]/.test(x) ? `'${x}` : x;
    return /[",\r\n]/.test(v) ? `"${v.replaceAll('"', '""')}"` : v;
  };
  return '\uFEFF' + filas.map((f) => f.map(celda).join(',') + '\r\n').join('');
}
