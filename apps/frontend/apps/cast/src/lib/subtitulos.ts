/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Subtítulos propios: un .srt o .vtt que la persona abre desde su dispositivo y que no
 * sale de él. Se queda en frases de TEXTO —las etiquetas (`<i>`, `{\an8}`) se quitan, no
 * se interpretan— porque el fichero viene de cualquier sitio. La pareja nativa es
 * `apps/fyne/apps/cast/subtitulos.go`, con los mismos casos (`testdata/subtitulos.json`).
 */
export interface Frase {
  /** En segundos. */
  desde: number;
  hasta: number;
  texto: string;
}

/** Un largometraje subtitulado no llega a 200 KB: 2 MiB ya no son subtítulos. */
export const MAX_SUBTITULOS = 2 * 1024 * 1024;
/** Lo que se pinta de una frase: el resto taparía el vídeo. */
const MAX_FRASE = 400;

const TIEMPOS =
  /^\s*(?:(\d{1,3}):)?(\d{1,2}):(\d{2})[.,](\d{1,3})\s*-->\s*(?:(\d{1,3}):)?(\d{1,2}):(\d{2})[.,](\d{1,3})/;

const ENTIDADES: Readonly<Record<string, string>> = {
  '&amp;': '&',
  '&lt;': '<',
  '&gt;': '>',
  '&nbsp;': ' ',
  '&lrm;': '',
  '&rlm;': '',
};

const enSegundos = (h: string | undefined, m: string, s: string, ms: string): number =>
  Number(h ?? 0) * 3600 + Number(m) * 60 + Number(s) + Number(ms.padEnd(3, '0')) / 1000;

/** Un `<` sin cerrar no es una etiqueta («I <3 you») y se queda: la frase se pinta como texto. */
function limpiar(linea: string): string {
  return linea
    .split(/<[^>]*>|\{\\[^}]*\}/)
    .join('')
    .replace(/&(?:amp|lt|gt|nbsp|lrm|rlm);/g, (e) => ENTIDADES[e]!)
    .trim();
}

/**
 * Las frases del fichero, por su principio; null si no tiene ninguna que valga (no es un
 * .srt ni un .vtt, o está roto). Un bloque suelto mal escrito se salta y lo demás sirve.
 */
export function leerSubtitulos(contenido: string): Frase[] | null {
  const lineas = contenido.replace(/^\uFEFF/, '').split(/\r\n|\r|\n/);
  const out: Frase[] = [];
  for (let i = 0; i < lineas.length; i++) {
    const m = TIEMPOS.exec(lineas[i]!);
    if (!m) continue;
    const desde = enSegundos(m[1], m[2]!, m[3]!, m[4]!);
    const hasta = enSegundos(m[5], m[6]!, m[7]!, m[8]!);
    const texto: string[] = [];
    for (i++; i < lineas.length && lineas[i]!.trim(); i++) {
      const l = limpiar(lineas[i]!);
      if (l) texto.push(l);
    }
    if (hasta > desde && texto.length) {
      out.push({ desde, hasta, texto: Array.from(texto.join('\n')).slice(0, MAX_FRASE).join('') });
    }
  }
  return out.length ? out.sort((a, b) => a.desde - b.desde) : null;
}

/** Lo que se lee en ese segundo; vacío entre frases. */
export function fraseEn(frases: readonly Frase[], s: number): string {
  return frases
    .filter((f) => f.desde <= s && s < f.hasta)
    .map((f) => f.texto)
    .join('\n');
}

/** Los bytes como texto: UTF-8 o, si no lo son, Windows-1252, que es lo que traen los viejos. */
export function decodificar(bytes: Uint8Array): string {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(bytes);
  } catch {
    return new TextDecoder('windows-1252').decode(bytes);
  }
}
