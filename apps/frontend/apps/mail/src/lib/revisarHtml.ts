/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se mira en el HTML de un correo ANTES de fiarse de él: los enlaces que dicen una
 * dirección y llevan a otra, y las imágenes invisibles que solo sirven para saber cuándo
 * se abrió. Se mira aquí, en el dispositivo; nada de esto sale.
 *
 * Gemelo de `Revisar` en `apps/fyne/apps/mail/revisar.go`; los casos de los dos, en
 * `apps/fyne/apps/mail/testdata/revisar-html.json`.
 */
import { dominioRegistrable } from './dominioRemitente.js';

export interface EnlaceEnganoso {
  /** La máquina que se lee en el texto del enlace. */
  dice: string;
  /** La máquina a la que lleva de verdad. */
  lleva: string;
}

export interface RevisionHtml {
  enganosos: EnlaceEnganoso[];
  /** Imágenes remotas de 1×1 o escondidas: píxeles de seguimiento. */
  rastreadores: number;
}

const TOPE_ENGANOSOS = 5;
/** Un correo más largo se revisa hasta aquí: analizarlo entero pararía la página. */
export const TOPE_HTML = 2_000_000;

/** Un texto que ES una dirección web, entera: con su esquema o sin él. */
const DIRECCION_WEB = /^(https?:\/\/)?((?:[a-z0-9-]+\.)+[a-z]{2,24})(?::\d{1,5})?(?:[/?#]\S*)?$/i;

/**
 * «Informe.pdf» o «notas.md» tienen forma de dominio y son nombres de fichero, que es lo
 * que ponen Drive y compañía de texto en sus enlaces. Sin esquema ni «www.» no cuentan.
 */
const EXTENSIONES = new Set(
  (
    'pdf doc docx odt rtf txt csv xls xlsx ods ppt pptx odp jpg jpeg png gif webp svg ' +
    'heic zip rar gz tar html htm xml json md ics eml js ts css exe dmg apk mov wav'
  ).split(' '),
);

const sinWww = (maquina: string): string => maquina.toLowerCase().replace(/^www\./, '');

/** La máquina que el texto dice que es, o '' si no es una dirección web. */
function maquinaDelTexto(texto: string): string {
  const m = DIRECCION_WEB.exec(texto.trim());
  if (!m) return '';
  const maquina = m[2]!.toLowerCase();
  const extension = maquina.slice(maquina.lastIndexOf('.') + 1);
  if (!m[1] && !maquina.startsWith('www.') && EXTENSIONES.has(extension)) return '';
  return sinWww(maquina);
}

/** La máquina a la que lleva una dirección web, sin `www.`, o '' si no lo es. */
export function maquinaDelDestino(href: string): string {
  try {
    const u = new URL(href.trim());
    return u.protocol === 'https:' || u.protocol === 'http:' ? sinWww(u.hostname) : '';
  } catch {
    return '';
  }
}

/** Misma casa: mismo dominio registrable (`shop.acme.eu` y `acme.eu` lo son). */
const casa = (maquina: string): string => dominioRegistrable(maquina) ?? maquina;

/** 0 o 1, con «px» o sin él: lo que mide un píxel de seguimiento. */
const minusculo = (v: string | null | undefined): boolean => /^\s*[01](?:px)?\s*$/i.test(v ?? '');

function esRastreador(img: Element): boolean {
  if (!/^\s*https?:/i.test(img.getAttribute('src') ?? '')) return false;
  const estilo = new Map<string, string>();
  for (const declaracion of (img.getAttribute('style') ?? '').split(';')) {
    const i = declaracion.indexOf(':');
    if (i > 0)
      estilo.set(
        declaracion.slice(0, i).trim().toLowerCase(),
        declaracion
          .slice(i + 1)
          .replace(/!important/i, '')
          .trim(),
      );
  }
  if (/^none$/i.test(estilo.get('display') ?? '')) return true;
  return (
    minusculo(estilo.get('width') ?? img.getAttribute('width')) &&
    minusculo(estilo.get('height') ?? img.getAttribute('height'))
  );
}

export function revisarHtml(html: string): RevisionHtml {
  const enganosos: EnlaceEnganoso[] = [];
  // `DOMParser` da un documento inerte: ni ejecuta scripts ni pide imágenes.
  const doc = new DOMParser().parseFromString(html.slice(0, TOPE_HTML), 'text/html');
  for (const a of doc.querySelectorAll('a[href]')) {
    const dice = maquinaDelTexto(a.textContent ?? '');
    const lleva = dice ? maquinaDelDestino(a.getAttribute('href') ?? '') : '';
    if (!lleva || casa(dice) === casa(lleva)) continue;
    if (enganosos.some((e) => e.dice === dice && e.lleva === lleva)) continue;
    enganosos.push({ dice, lleva });
    if (enganosos.length === TOPE_ENGANOSOS) break;
  }
  let rastreadores = 0;
  for (const img of doc.querySelectorAll('img')) if (esRastreador(img)) rastreadores++;
  return { enganosos, rastreadores };
}
