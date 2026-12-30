/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las formas: dibujarlas arrastrando, con sus teclas; sus asas, sus cabos y su degradado encima de la foto;
 * y lo que dice un código. Por dónde va cada una lo dice el núcleo, y se prueba allí.
 * VISTO EN ROJO (2026-12-30), cada una quitando lo que comprueba.
 */
import { expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { FORMAS, LINEAL, type Forma } from '../editor/catalogo-formas.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import type { Paso, Receta } from '../editor/receta.js';
import { formaNueva } from '../editor/trazando.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
  calma,
  deslizar,
  elegirEn,
  enPantalla,
  escribir,
  foto,
  hayMando,
  lienzoDePrueba,
  mando,
  mesa,
  pantallaDePrueba,
  pulsar,
  puntero,
  t,
  tecla,
  tocar,
} from './enPruebas.js';

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();
const motor = motorDePrueba();

const leido = <T,>(bytes: unknown): T =>
  JSON.parse(new TextDecoder().decode(bytes as Uint8Array)) as T;

/** El asa de lo hondo que entra una estrella, como la diría el núcleo. */
const RADIO = { param: 'radio', en: [50, 60], desde: [0, 60], hasta: [100, 60], v0: 0, v1: 1 };

const editor = async (...pasos: Paso[]) => {
  motor.contesta['photos.figura'] ??= '{"camino":"M0 0L1 1","asas":[]}';
  motor.contesta['photos.leerqr'] ??= '{"tipo":"enlace","campos":{"enlace":"https://sytue.eu"}}';
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) return { recipe: { version: 1, pasos }, fingerprint: 'h' };
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
  await pulsar(t('editor.shape'));
  if (pasos.length > 0) {
    await pulsar(document.querySelector<HTMLElement>('[data-capa] button[aria-pressed]'));
  }
  return mesa();
};
const guardada = async (): Promise<Paso[]> => {
  await pulsar(t('editor.save'));
  const { recipe } = servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as {
    recipe: Receta;
  };
  return recipe.pasos;
};
const elegida = () =>
  document.querySelector('[data-capa] button[aria-pressed="true"]')?.textContent?.trim();
const capas = () => document.querySelectorAll('[data-capa]').length;
const dibujar = (f: Forma) => pulsar(t(FORMAS[f].rotulo));
const suelta = (code: string) =>
  void act(() => void window.dispatchEvent(new KeyboardEvent('keyup', { code, bubbles: true })));

test('se dibuja arrastrando, se queda elegida, y la siguiente sale igual', async () => {
  const m = await editor();
  await dibujar('estrella');
  await arrastrar([100, 75], [200, 225], m);
  expect(elegida()).toBe('Estrella');
  await deslizar('figura-lados', 7);
  // Un toque la suelta: los mandos son los de la próxima.
  await tocar([10, 10], m);
  expect(elegida()).toBeUndefined();
  expect((document.getElementById('figura-lados') as HTMLInputElement).value).toBe('7');
  await arrastrar([240, 75], [300, 135], m);
  await tocar([10, 10], m);
  await dibujar('elipse');
  await arrastrar([240, 175], [300, 235], m);
  const [una, otra, elipse] = await guardada();
  expect(una).toMatchObject({ tipo: 'trazado', figura: 'estrella' });
  expect(una!.params).toMatchObject({ x: 0.375, y: 0.5, ancho: 0.25, estirar: 1.5, lados: 7 });
  expect(otra!.params).toMatchObject({ lados: 7, x: 0.675 });
  expect(elipse).toMatchObject({ figura: 'elipse' });
  expect(elipse!.params).not.toHaveProperty('lados');
});

test('con sus teclas sale proporcionada, desde el centro, corrida o girada', async () => {
  const m = await editor();
  await arrastrar([100, 100], [160, 130], m, undefined, [{}, { shiftKey: true }]);
  await arrastrar([200, 150], [240, 180], m, undefined, [{}, { ctrlKey: true }]);
  // Espacio la lleva sin cambiarle el tamaño, y al soltarlo se sigue estirando.
  puntero('pointerdown', 100, 100, m);
  puntero('pointermove', 140, 140, m);
  await tecla(' ', { code: 'Space' });
  puntero('pointermove', 180, 140, m);
  suelta('Space');
  puntero('pointermove', 200, 140, m);
  puntero('pointerup', 200, 140, m);
  await calma();
  // R la gira alrededor de donde empezó, y con Mayús, de quince en quince.
  puntero('pointerdown', 200, 100, m);
  puntero('pointermove', 260, 100 + 60, m);
  await tecla('r', { code: 'KeyR' });
  puntero('pointermove', 205, 190, m, { shiftKey: true });
  puntero('pointerup', 205, 190, m, { shiftKey: true });
  await calma();
  const [igual, centro, corrida, girada] = (await guardada()).map((p) => p.params!);
  expect(igual).toMatchObject({ ancho: 0.15, x: 0.325 });
  expect(igual!.estirar ?? 1).toBe(1);
  expect(centro).toMatchObject({ x: 0.5, y: 0.5, ancho: 0.2, estirar: 0.75 });
  expect(corrida).toMatchObject({ x: 0.425, ancho: 0.15 });
  expect(girada).toMatchObject({ angulo: 45, ancho: 0.15 });
  // Lo que se suelta ya no manda en la siguiente.
  expect(corrida!.angulo ?? 0).toBe(0);
});

test('Escape deja lo que había, y sin conservarla no queda elegida', async () => {
  const m = await editor();
  puntero('pointerdown', 100, 100, m);
  puntero('pointermove', 160, 160, m);
  await calma();
  expect(capas()).toBe(1);
  await tecla('Escape');
  expect(capas()).toBe(0);
  puntero('pointermove', 200, 200, m);
  puntero('pointerup', 200, 200, m);
  await calma();
  expect(capas()).toBe(0);
  await pulsar(t('editor.shapeKeepSelected'));
  await arrastrar([100, 100], [160, 160], m);
  expect(capas()).toBe(1);
  expect(elegida()).toBeUndefined();
});

test('el tamaño exacto se escribe, y con Ctrl sale donde se toca', async () => {
  const m = await editor();
  puntero('pointerdown', 100, 75, m, { ctrlKey: true });
  puntero('pointerup', 100, 75, m, { ctrlKey: true });
  await calma();
  const campo = (rotulo: string) =>
    [...document.querySelectorAll<HTMLInputElement>('[role="dialog"] input')].find((x) =>
      document.querySelector(`label[for="${x.id}"]`)?.textContent?.startsWith(rotulo),
    )!;
  const [ancho, alto] = [foto('f1').width!, foto('f1').height!];
  expect(Number(campo(t('editor.posX')).value)).toBe(ancho / 4);
  await escribir(campo(t('editor.width')), String(ancho / 2));
  await escribir(campo(t('editor.height')), String(alto / 2));
  await pulsar(t('editor.apply'));
  // De una línea no se dice el alto, ni de un código.
  await tocar([10, 10], m);
  await dibujar('qr');
  await pulsar(t('editor.shapeExact'));
  expect(campo(t('editor.height'))).toBeUndefined();
  await escribir(campo(t('editor.width')), String(ancho / 4));
  await pulsar(t('editor.apply'));
  const [una, qr] = (await guardada()).map((p) => p.params!);
  expect(una).toMatchObject({ ancho: 0.5, x: 0.5, y: 0.5 });
  expect(una!.estirar).toBeCloseTo(alto / ancho, 5);
  expect(qr!.ancho).toBe(0.25);
  expect(qr!.estirar ?? 1).toBe(1);
});

const estrella = (mas: Record<string, number> = {}): Paso => {
  const p = formaNueva('estrella', { params: { tinta: 1 } });
  return { ...p, params: { ...p.params, x: 0.5, y: 0.5, ancho: 0.5, estirar: 0.75, ...mas } };
};

test('el asa roja se lleva por su sitio; las flechas y el doble clic también la mueven', async () => {
  motor.contesta['photos.figura'] = JSON.stringify({ camino: 'M0 0L1 1', asas: [RADIO] });
  await editor(estrella());
  const asa = () => document.querySelector<HTMLElement>('div[role="slider"]')!;
  expect(asa().getAttribute('aria-label')).toBe(t('editor.innerRadius'));
  expect(
    leido<Receta>(motor.pedidos.findLast((p) => p.operation === 'photos.figura')!.receta).pasos,
  ).toHaveLength(1);
  const vale = () => Number(asa().getAttribute('aria-valuenow'));
  await tecla('ArrowRight', {}, asa());
  expect(vale()).toBeCloseTo(0.46, 5);
  await tecla('ArrowLeft', { shiftKey: true }, asa());
  expect(vale()).toBeCloseTo(0.36, 5);
  void act(() => void asa().dispatchEvent(new MouseEvent('dblclick', { bubbles: true })));
  await calma();
  expect(vale()).toBe(0.45);
  // Con el teclado tampoco se sale.
  for (let i = 0; i < 7; i++) await tecla('ArrowRight', { shiftKey: true }, asa());
  expect(vale()).toBe(Number(asa().getAttribute('aria-valuemax')));
  void act(() => void asa().dispatchEvent(new MouseEvent('dblclick', { bubbles: true })));
  await calma();
  // De cogerla a soltarla es un cambio, y no pasa de su límite.
  await arrastrar([200, 150], [4000, 150], asa());
  const lejos = vale();
  expect(lejos).toBeGreaterThan(0.45);
  expect(lejos).toBeLessThanOrEqual(1);
  await pulsar(t('editor.undo'));
  expect(vale()).toBe(0.45);
});

test('un ángulo va de grado en grado, y con Mayús, de quince en quince', async () => {
  const gira = {
    param: 'inicio',
    en: [100, 0],
    desde: [100, 100],
    hasta: [100, 100],
    v0: 0,
    v1: 0,
  };
  motor.contesta['photos.figura'] = JSON.stringify({
    camino: 'M0 0L1 1',
    asas: [{ ...gira, gira: true }],
  });
  const tarta = formaNueva('tarta', { params: { tinta: 1 } });
  await editor({ ...tarta, params: { ...tarta.params, x: 0.5, y: 0.5, ancho: 0.5 } });
  const asa = () => document.querySelector<HTMLElement>('div[role="slider"]')!;
  const vale = () => Number(asa().getAttribute('aria-valuenow'));
  await arrastrar([200, 50], [283, 101], asa());
  const suelto = vale();
  expect(suelto).toBe(Math.round(suelto));
  expect(suelto % 15).not.toBe(0);
  await arrastrar([283, 101], [285, 103], asa(), undefined, [{}, { shiftKey: true }]);
  expect(vale() % 15).toBe(0);
});

test('Escape sin haber llegado a arrastrar no suelta la que había', async () => {
  const m = await editor(estrella());
  puntero('pointerdown', 10, 10, m);
  await tecla('Escape');
  puntero('pointerup', 10, 10, m);
  await calma();
  expect(elegida()).toBe('Estrella');
});

test('las esquinas van sueltas y con Mayús guardan la proporción; las de un código, siempre', async () => {
  await editor(estrella());
  const asa = (n: number) => document.querySelectorAll<HTMLElement>('span.cursor-move')[n]!;
  const q = async () => (await guardada()).at(-1)!.params!;
  // Ocho y la de girar. De [300, 225] a [340, 225]: más ancha, igual de alta.
  expect(asa(8)).toBeDefined();
  await arrastrar([300, 225], [340, 225], asa(4));
  const libre = await q();
  expect(libre.ancho).toBeCloseTo(0.6, 4);
  expect(libre.estirar).toBeCloseTo(150 / 240, 4);
  await arrastrar([340, 225], [300, 225], asa(4), undefined, [{}, { shiftKey: true }]);
  expect((await q()).estirar).toBeCloseTo(150 / 240, 4);
});

test('un código solo tiene esquinas, y no se deforma', async () => {
  const qr = formaNueva('qr', { params: { tinta: 1 } });
  await editor({ ...qr, params: { ...qr.params, x: 0.5, y: 0.5, ancho: 0.25 } });
  const asas = () => document.querySelectorAll<HTMLElement>('span.cursor-move');
  expect(asas()).toHaveLength(5);
  // Su contorno taparía lo que hay que leer.
  expect(document.querySelectorAll('path[d="M0 0L1 1"]')).toHaveLength(0);
  await arrastrar([250, 200], [300, 210], asas()[2]!);
  const [p] = await guardada();
  expect(p!.params!.ancho).toBeGreaterThan(0.25);
  expect(p!.params!.estirar ?? 1).toBe(1);
});

test('una línea se lleva por sus cabos', async () => {
  const linea = formaNueva('linea', { params: { lineatinta: 1, grosor: 0.005 } });
  await editor({ ...linea, params: { ...linea.params, x: 0.5, y: 0.5, ancho: 0.5 } });
  const cabo = () => mando(t('editor.end'));
  await arrastrar([300, 150], [300, 250], cabo());
  const [p] = await guardada();
  expect(p!.params!.angulo).toBeCloseTo((Math.atan2(100, 200) * 180) / Math.PI, 1);
  expect(p!.params!.ancho).toBeCloseTo(Math.hypot(200, 100) / 400, 4);
});

test('el degradado se tira encima de la forma, y sin ninguna es de todo el marco', async () => {
  const m = await editor(estrella());
  await pulsar(t('editor.gradient'));
  expect(elegida()).toBe('Estrella');
  await arrastrar([100, 75], [300, 225], m);
  expect(hayMando(`${t('editor.gradient')}: ${t('editor.start')}`)).toBe(true);
  // La línea lleva el suyo.
  await pulsar(t('editor.line'));
  await arrastrar([100, 150], [300, 150], m);
  await pulsar(document.querySelector<HTMLElement>('[data-capa] button[aria-pressed="true"]'));
  expect(elegida()).toBeUndefined();
  await arrastrar([0, 0], [400, 300], m);
  const [suya, fondo] = await guardada();
  expect(suya!.params).toMatchObject({ tinta: LINEAL, lineatinta: LINEAL });
  expect(fondo).toMatchObject({
    figura: 'rectangulo',
    params: { x: 0.5, y: 0.5, ancho: 1, estirar: 0.75, tinta: LINEAL },
  });
});

test('un código se escribe por campos, y lo que no vale no se le pone', async () => {
  motor.contesta['photos.qr'] = (p: { datos: unknown }) => {
    const { campos } = leido<{ campos: Record<string, string> }>(p.datos);
    const mal = campos.enlace === 'x';
    return JSON.stringify({ texto: campos.enlace, malos: mal ? ['enlace'] : [], cabe: true });
  };
  const m = await editor();
  await dibujar('qr');
  // El de uno que todavía no está no se escribe.
  expect(enPantalla()).not.toContain(t('editor.qrContent'));
  await arrastrar([100, 75], [200, 225], m);
  expect(enPantalla()).toContain(t('editor.qrContent'));
  // Cuadrado, se arrastre como se arrastre.
  expect((await guardada())[0]!.params!.estirar ?? 1).toBe(1);
  const campo = () =>
    [...document.querySelectorAll<HTMLInputElement>('aside input')].find(
      (x) => document.querySelector(`label[for="${x.id}"]`)?.textContent === t('editor.qrLink'),
    )!;
  await escribir(campo(), 'x');
  expect(campo().getAttribute('aria-invalid')).toBe('true');
  expect(enPantalla()).toContain(t('editor.qrFieldBad'));
  expect((mando(t('editor.save')) as HTMLButtonElement).disabled).toBe(true);
  await escribir(campo(), 'https://ejemplo.test');
  expect(mando(t('editor.qrVisit')).getAttribute('href')).toBe('https://ejemplo.test');
  const [p] = await guardada();
  expect(p).toMatchObject({ figura: 'qr', texto: 'https://ejemplo.test' });
  await elegirEn(t('editor.qrContent'), 'wifi');
  expect(enPantalla()).toContain(t('editor.qrNetwork'));
});

test('sin núcleo se dice, y la forma sigue teniendo sus mandos', async () => {
  motor.falla = 'photos.figura';
  await editor(estrella());
  await calma(30);
  expect(enPantalla()).toContain(t('editor.engineFailed'));
  expect(document.getElementById('figura-lados')).not.toBeNull();
});
