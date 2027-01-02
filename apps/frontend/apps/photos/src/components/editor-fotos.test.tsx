/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Otra foto de la galería puesta sobre la que se edita: elegirla, subirla, moverla con sus asas,
 * cambiarla y ponerla al día. Lo que queda se mira en lo que se guardaría.
 * VISTO EN ROJO (2026-12-28) cada una, rompiendo a mano lo que mira.
 */
import { beforeEach, expect, test } from 'bun:test';
import { act } from 'preact/test-utils';
import { ToastProvider } from '@sytue/ui';
import type { Foto } from '../client/photosApi.js';
import type { FotoDeGaleria } from '../client/galeriaCifrada.js';
import { capaNueva } from '../editor/catalogo.js';
import { MAX_PASOS, type Paso, type Receta } from '../editor/receta.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import { Editor } from './Editor.js';
import { EditorCifrado } from './VisorCifrado.js';
import {
  arrastrar,
  calma,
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
  t,
  tecla,
  tesela,
  teselas,
} from './enPruebas.js';

const { servicio, montar } = pantallaDePrueba();
const lienzo = lienzoDePrueba();
const motor = motorDePrueba();
// Las otras se abren de 2 × 1.
beforeEach(() => {
  lienzo.grises = [0, 255];
});

const curva: Paso = { tipo: 'curvas', params: { canal: 0 }, puntos: [0, 0, 1, 0.5] };
/** La galería: cada foto con lo que tiene hecho; una sin receta no contesta y otra no está. */
let galeria: Record<string, { foto: Foto; pasos: Paso[] } | 'falla'> = {};
beforeEach(() => {
  galeria = {
    mar: { foto: foto('mar', { width: 600, height: 300 }), pasos: [curva] },
    sol: { foto: foto('sol', { width: 300, height: 300 }), pasos: [] },
  };
});

const editor = async (...pasos: Paso[]) => {
  servicio.contesta = (_, ruta) => {
    const [, id, que] = /\/assets\/([^/?]+)(\/\w+)?/.exec(ruta) ?? [];
    if (id === 'f1') {
      return que === '/recipe' ? { recipe: { version: 1, pasos }, fingerprint: 'h' } : foto('f1');
    }
    if (ruta.includes('/timeline')) {
      return { items: Object.values(galeria).flatMap((x) => (x === 'falla' ? [] : x.foto)) };
    }
    const suya = id ? galeria[id] : undefined;
    if (!suya || suya === 'falla') return id ? 'falla' : {};
    return que === '/recipe'
      ? { recipe: { version: 1, pasos: suya.pasos }, fingerprint: 'h' }
      : suya.foto;
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
  mesa();
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  const capa = document.querySelector<HTMLElement>('[data-capa] button[aria-pressed]');
  if (capa) await pulsar(capa);
  await calma(30);
};
const guardada = async (): Promise<Paso[]> => {
  await pulsar(t('editor.save'));
  const { recipe } = servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as {
    recipe: Receta;
  };
  return recipe.pasos;
};
const anyadir = async (que: string) => {
  await pulsar(t('editor.addLayer'));
  await pulsar(que);
  await calma(30);
};
const marco = () => document.querySelector<HTMLElement>('[role="group"][tabindex="0"]')!;
/** Un asa: las ocho del marco, desde arriba a la izquierda y a la derecha, y la de girar. */
const asa = (n: number) => document.querySelectorAll<HTMLElement>('span.cursor-move')[n]!;
const puesta: Paso = {
  tipo: 'imagen',
  foto: 'mar',
  nombre: 'mar',
  edicion: [curva],
  params: { opacidad: 1, x: 0.5, y: 0.5, ancho: 0.5 },
};

test('se elige de la galería y se pone entera en el centro, con lo que tiene hecho', async () => {
  await editor();
  await pulsar(t('editor.toolBrush'));
  await anyadir(t('editor.image'));
  expect(teselas()).toEqual(['mar', 'sol']);
  await pulsar(tesela('mar'));
  await calma(30);
  // Con la herramienta de mover, para llevarla a su sitio.
  expect(mando(t('editor.toolMove')).getAttribute('aria-pressed')).toBe('true');
  expect(document.querySelector('[role="dialog"]')).toBeNull();
  // 600 × 300 en 400 × 300: a lo ancho es donde topa, y ocupa el 60 %.
  expect(await guardada()).toEqual([
    { ...puesta, params: { opacidad: 1, x: 0.5, y: 0.5, ancho: 0.6 } },
  ]);
  expect(motor.pedidos.some((p) => p.foto === 'otra:mar')).toBe(true);
});

test('aplicar una foto también la elige antes, y sin ella usa lo de debajo', async () => {
  await editor();
  await anyadir(t('editor.applyImage'));
  await pulsar(tesela('sol'));
  await calma(30);
  await elegirEn(t('editor.colorSpace'), '3');
  // Las variables son las de ese espacio.
  expect(enPantalla()).toContain('l, a, b, o, sl, sa, sb, so, ');
  await pulsar(t('editor.removeNamed', { name: 'sol.jpg' }));
  expect(enPantalla()).toContain(t('editor.photoNone'));
  expect(await guardada()).toEqual([
    { tipo: 'aplicar', nombre: 'sol', params: { opacidad: 1, encaje: 1, espacio: 3 } },
  ]);
});

test('borrar la fórmula de una foto aplicada la vuelve a poner tal cual', async () => {
  const aplicar: Paso = { tipo: 'aplicar', params: { opacidad: 1, encaje: 1, espacio: 0 } };
  await editor(aplicar);
  await escribir(document.querySelector<HTMLInputElement>('aside textarea'), 'r = sr');
  expect(await guardada()).toEqual([{ ...aplicar, texto: 'r = sr' }]);
  await escribir(document.querySelector<HTMLInputElement>('aside textarea'), ' ');
  expect(await guardada()).toEqual([aplicar]);
});

test('se mueve con las flechas y arrastrándola, y con las asas se estira y se gira', async () => {
  await editor(puesta);
  await tecla('ArrowRight', { shiftKey: true }, marco());
  await arrastrar([200, 150], [220, 180], marco());
  expect((await guardada())[0]!.params).toMatchObject({ x: 0.6, y: 0.6, ancho: 0.5 });
  // El asa de la derecha: de [340, 180] a [380, 180], y la izquierda no se mueve.
  await arrastrar([340, 180], [380, 180], asa(3));
  const { params: ancha } = (await guardada())[0]!;
  expect(ancha!.ancho).toBeCloseTo(0.6, 5);
  expect(ancha!.x! - ancha!.ancho! / 2).toBeCloseTo(0.35, 5);
  // De lado se estira: el alto sigue siendo el mismo.
  expect(ancha!.ancho! * ancha!.estirar!).toBeCloseTo(0.5, 2);
  // A la derecha del centro, el asa de girar.
  await arrastrar([260, 100], [390, 180], asa(8));
  expect((await guardada())[0]!.params!.angulo).toBeCloseTo(90, 5);
});

test('una esquina se pega sin dejar su diagonal y, suelta, también a lo que miden las demás', async () => {
  await editor(puesta);
  // La diagonal corta el borde de la foto a la altura de los 250 píxeles, y no de los 248.
  await arrastrar([300, 200], [396, 248], asa(4));
  const sitio = async () => (await guardada())[0]!.params!;
  expect((await sitio()).ancho).toBeCloseTo(0.75, 5);
  await pulsar(t('editor.undo'));
  localStorage.setItem(
    'sytue.fotos.ayudas.u1',
    JSON.stringify({ iman: { huecos: true, pagina: false, cajas: false } }),
  );
  const forma = capaNueva('forma', { params: { x: 0.3, y: 0.75, ancho: 0.6, alto: 0.1 } });
  await editor(puesta, forma);
  await pulsar(document.querySelectorAll<HTMLElement>('[data-capa] button[aria-pressed]')[1]!);
  await calma(30);
  await arrastrar([300, 200], [337, 230], asa(4), undefined, [{}, { shiftKey: true }]);
  expect((await sitio()).ancho).toBeCloseTo(0.6, 5);
});

test('llenar la foto y verla entera la dejan derecha', async () => {
  await editor({ ...puesta, params: { ...puesta.params, angulo: 30, estirar: 2, motivo: 1 } });
  await pulsar(t('editor.fitFill'));
  expect((await guardada())[0]!.params).toEqual({
    opacidad: 1,
    x: 0.5,
    y: 0.5,
    ancho: 1.5,
    motivo: 1,
  });
  await pulsar(t('editor.fitWhole'));
  expect((await guardada())[0]!.params!.ancho).toBe(1);
});

test('sustituirla deja la capa donde está, con el nombre de la que entra', async () => {
  await editor(puesta);
  await pulsar(t('editor.photoReplace'));
  await calma(30);
  await pulsar(tesela('sol'));
  await calma(30);
  expect(await guardada()).toEqual([
    { tipo: 'imagen', foto: 'sol', nombre: 'sol', params: puesta.params! },
  ]);
});

test('el mapa de un desplazamiento es otra foto, y deja de empujar con nubes', async () => {
  await editor({ tipo: 'desplazar', params: { modo: 2, dx: 0.1, dy: 0.1, radio: 0.1, fuera: 2 } });
  await pulsar(t('editor.photoPick'));
  await calma(30);
  await pulsar(tesela('sol'));
  await calma(30);
  expect((await guardada())[0]).toMatchObject({ foto: 'sol', params: { modo: 0, dx: 0.1 } });
});

test('si la han editado después se dice, y se pone al día cuando se pide', async () => {
  await editor({ ...puesta, edicion: [] });
  expect(enPantalla()).toContain(t('editor.photoStale'));
  await pulsar(t('editor.photoRefresh'));
  await calma(30);
  expect(enPantalla()).not.toContain(t('editor.photoStale'));
  expect((await guardada())[0]!.edicion).toEqual([curva]);
});

test('la que no llega se puede volver a pedir', async () => {
  const { mar } = galeria;
  galeria.mar = 'falla';
  await editor(puesta);
  expect(enPantalla()).toContain(t('editor.photoFailed'));
  galeria.mar = mar!;
  await pulsar('Reintentar');
  await calma(30);
  expect(enPantalla()).not.toContain(t('editor.photoFailed'));
  expect(asa(0)).toBeDefined();
});

test('si su edición no cabe se pone sin ella, y si no cabe ni la foto, no se pone', async () => {
  const muchos = Array.from({ length: MAX_PASOS - 1 }, () => curva);
  await editor(...muchos);
  await anyadir(t('editor.image'));
  await pulsar(tesela('mar'));
  await calma(30);
  expect(enPantalla()).toContain(t('editor.photoPlain'));
  const pasos = await guardada();
  expect(pasos).toHaveLength(MAX_PASOS);
  expect(pasos.find((p) => p.tipo === 'imagen')?.edicion).toBeUndefined();
  await anyadir(t('editor.image'));
  await pulsar(tesela('sol'));
  await calma(30);
  expect(enPantalla()).toContain(t('editor.photoTooMany'));
});

test('una cifrada solo lleva cifradas, también la que se acaba de soltar encima', async () => {
  const entrada = { nombre: 'luna.jpg', ancho: 600, alto: 300, tomada: '2026-01-01T00:00:00Z' };
  const una = (id: string): FotoDeGaleria =>
    ({ id, nombre: 'x', bytes: 9, tipo: 'image/jpeg', suma: '', entrada }) as never;
  const subidas: string[] = [];
  const abiertas: string[] = [];
  await montar(
    <ToastProvider>
      <EditorCifrado
        locale="es"
        persona="u1"
        nombre="f1.jpg"
        original={new Blob(['x'])}
        viva={{
          galeria: {
            original: (f) => {
              abiertas.push(f.id);
              return Promise.resolve(new Blob(['x']));
            },
          },
          indice: { fotos: [una('luna')] },
          url: () => undefined,
          pedir: () => undefined,
          subir: (f) => {
            subidas.push(f.name);
            return Promise.resolve(una('nueva'));
          },
        }}
        alGuardar={() => Promise.resolve()}
        alCancelar={() => undefined}
      />
    </ToastProvider>,
  );
  const suelta = new Event('drop', { bubbles: true, cancelable: true });
  Object.assign(suelta, {
    dataTransfer: { files: [new File(['x'], 'nueva.jpg', { type: 'image/jpeg' })] },
  });
  void act(() => void mesa().dispatchEvent(suelta));
  await calma(30);
  await calma(30);
  expect(subidas).toEqual(['nueva.jpg']);
  expect(abiertas).toEqual(['nueva']);
  // Se ha puesto y se ven sus mandos.
  expect(hayMando(t('editor.photoReplace'))).toBe(true);
  await anyadir(t('editor.image'));
  expect(teselas()).toEqual(['luna']);
  await pulsar(tesela('luna'));
  await calma(30);
  expect(abiertas).toEqual(['nueva', 'luna']);
  // Al servicio no se le ha pedido nada.
  expect(servicio.pedidos.filter((p) => p.ruta.includes('/assets'))).toEqual([]);
});
