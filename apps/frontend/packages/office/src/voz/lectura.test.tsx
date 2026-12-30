/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con qué voz se lee un documento en voz alta.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { docsT } from '../i18n';
import { guardar } from '../editor/recuerdos';
import {
  FranjaDeLectura,
  idiomaDeLectura,
  useLectura,
  type Lectura,
  type ParaLeer,
} from './lectura';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const g = globalThis as unknown as Record<string, unknown>;
const deSerie = { voz: g.speechSynthesis, frase: g.SpeechSynthesisUtterance };
interface Frase {
  text: string;
  lang: string;
  voice?: { name: string };
  onend: () => void;
  onerror: () => void;
}
let dichas: Frase[];
let voces: { name: string; lang: string }[];
let llegan: (() => void) | undefined;
let montado: HTMLElement;
let lectura: Lectura;
let avisos: string[];
let paraLeer: ParaLeer;
let marcados: [number, number, number][];

beforeEach(() => {
  localStorage.clear();
  [dichas, voces, avisos, marcados, llegan] = [[], [], [], [], undefined];
  paraLeer = { textos: ['Una frase.', 'Una frase.'], desde: 0 };
  g.speechSynthesis = {
    speak: (f: Frase) => dichas.push(f),
    cancel: () => {},
    getVoices: () => voces,
    addEventListener: (_: string, f: () => void) => {
      llegan = f;
    },
    removeEventListener: () => {},
  };
  g.SpeechSynthesisUtterance = class {
    lang = '';
    constructor(readonly text: string) {}
  };
  montado = document.createElement('div');
  document.body.append(montado);
});
afterEach(() => {
  render(null, montado);
  montado.remove();
  g.speechSynthesis = deSerie.voz;
  g.SpeechSynthesisUtterance = deSerie.frase;
});

const voz = (name: string, lang: string) => ({ name, lang });
function Prueba({ declarado }: { declarado: string | undefined }) {
  const suya = useLectura({
    t,
    locale: 'es',
    declarado,
    onTextos: () => Promise.resolve(paraLeer),
    onDice: (unidad, trozo) => marcados.push([unidad, trozo.desde, trozo.hasta]),
    onAviso: (a) => avisos.push(a),
  });
  useLayoutEffect(() => {
    lectura = suya;
  });
  return suya.leyendo ? <FranjaDeLectura t={t} locale="es" lectura={suya} /> : null;
}
const esperar = async (que: () => boolean) => {
  for (let i = 0; i < 100 && !que(); i++) await new Promise((r) => setTimeout(r, 5));
  expect(que()).toBe(true);
};
/** La primera frase de un documento que declara ese idioma. */
async function leer(declarado: string | undefined): Promise<Frase> {
  render(<Prueba declarado={declarado} />, montado);
  if (lectura.leyendo) lectura.parar();
  await esperar(() => !lectura.leyendo);
  const n = dichas.length;
  lectura.alternar();
  await esperar(() => dichas.length > n && montado.querySelector('[role="status"]') !== null);
  return dichas[n]!;
}
const dice = () => montado.querySelector('[role="status"]')!.textContent;
const seOfrecen = () =>
  [...(montado.querySelector(`select[aria-label="${t('pdf.speak.voice')}"]`)?.children ?? [])].map(
    (o) => o.textContent,
  );
const falta = (codigo: string) => {
  const language = new Intl.DisplayNames(['es'], { type: 'language' }).of(codigo)!;
  return `${t('pdf.speak.reading')}. ${t('pdf.speak.noVoice', { language })}`;
};

test('el idioma es el que declara el documento si es uno, y si no el de la interfaz', () => {
  const casos: [string | undefined, Locale, string][] = [
    ['de-DE', 'es', 'de-DE'],
    ['de_DE', 'es', 'de-DE'],
    ['deu', 'es', 'de'],
    [' fr ', 'es', 'fr'],
    ['es-MX', 'es', 'es-MX'],
    [undefined, 'es', 'es'],
    ['', 'pt', 'pt'],
    ['und', 'es', 'es'],
    ['x-none', 'es', 'es'],
    ['german', 'es', 'es'],
    ['Español (España)', 'es', 'es'],
  ];
  for (const [declarado, locale, sale] of casos)
    expect([declarado, idiomaDeLectura(declarado, locale)]).toEqual([declarado, sale]);
});

test('se lee con una voz del idioma del documento, y solo se ofrecen las suyas', async () => {
  voces = [
    voz('Mónica', 'es-ES'),
    voz('Anna', 'de-DE'),
    voz('Markus', 'de_DE'),
    voz('Angelo', 'fil-PH'),
    voz('Nora', 'nb-NO'),
  ];
  guardar('pdfVoz', { velocidad: 1, voz: 'Mónica' });
  let frase = await leer('de-DE');
  // La de siempre es de otro idioma: lo lee la del sistema para el suyo.
  expect([frase.lang, frase.voice]).toEqual(['de-DE', undefined]);
  expect(dice()).toBe(t('pdf.speak.reading'));
  expect(seOfrecen()).toEqual([t('pdf.speak.voice.auto'), 'Anna', 'Markus']);
  lectura.ajustar({ voz: 'Markus' });
  expect(dichas.at(-1)!.voice?.name).toBe('Markus');
  // «fi» no es «fil», y el noruego se declara de dos maneras.
  await leer('fi');
  expect(dice()).toBe(falta('fi'));
  frase = await leer('no');
  expect([frase.lang, dice()]).toEqual(['no', t('pdf.speak.reading')]);
});

test('sin voz del idioma del documento se lee con una de la interfaz, y se dice', async () => {
  voces = [voz('Mónica', 'es-ES'), voz('Jorge', 'es-ES'), voz('Anna', 'de-DE')];
  guardar('pdfVoz', { velocidad: 1, voz: 'Jorge' });
  const frase = await leer('ga-IE');
  expect([frase.lang, frase.voice?.name]).toEqual(['es', 'Jorge']);
  expect(dice()).toBe(falta('ga-IE'));
  expect(seOfrecen()).toEqual([t('pdf.speak.voice.auto'), 'Mónica', 'Jorge']);
  // Ni del documento ni de la interfaz, pero el documento es de la interfaz: no hay otra que decir.
  voces = [voz('Anna', 'de-DE')];
  expect((await leer('es-MX')).lang).toBe('es-MX');
  expect(dice()).toBe(t('pdf.speak.reading'));
});

test('hasta que el navegador da las voces no se dice que falten, y luego cuentan', async () => {
  const frase = await leer('de-DE');
  expect([frase.lang, dice()]).toEqual(['de-DE', t('pdf.speak.reading')]);
  await esperar(() => llegan !== undefined);
  voces = [voz('Mónica', 'es-ES')];
  llegan!();
  await esperar(() => dice() === falta('de-DE'));
  frase.onend();
  expect(dichas.at(-1)!.lang).toBe('es');
  // Si al ir a hablar no puede, no se queda callado sin más.
  dichas.at(-1)!.onerror();
  await esperar(() => !lectura.leyendo);
  expect(avisos).toEqual([t('pdf.speak.unsupported')]);
});

test('se empieza por la frase del cursor, y se salta de un párrafo a otro', async () => {
  const larga =
    'Una frase que pasa de las ochenta letras para que el trozo se corte en su punto, aquí.';
  paraLeer = { textos: ['Uno.', '', `  ${larga} Y otra.`, ' ', 'Fin.'], desde: 2, letra: 95 };
  expect((await leer('es')).text).toBe('Y otra.');
  const dicho = () => dichas.at(-1)!.text;
  lectura.saltar(-1); // al principio del suyo, y luego al de antes
  expect(dicho()).toBe(larga);
  expect(marcados.at(-1)).toEqual([2, 2, 2 + larga.length]);
  lectura.saltar(-1);
  expect(dicho()).toBe('Uno.');
  lectura.saltar(-1); // no hay otro: se repite
  expect(dicho()).toBe('Uno.');
  lectura.pausar();
  lectura.saltar(1); // en pausa, sigue leyendo desde allí
  await esperar(() => lectura.estado === 'leyendo');
  lectura.saltar(1);
  expect(dicho()).toBe('Fin.');
  dichas.at(-1)!.onend();
  await esperar(() => !lectura.leyendo);
  expect(marcados.map((m) => m[0])).toEqual([2, 2, 0, 0, 2, 4]);
});
