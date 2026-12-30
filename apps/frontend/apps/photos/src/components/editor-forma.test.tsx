/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La malla, la perspectiva, las anclas y las vistas: lo que se le pide al núcleo al arrastrar y con
 * los botones, y la edición de frente. Las cuentas son de Go, y se prueban allí.
 * VISTO EN ROJO (2026-12-29), cada una quitando lo que comprueba.
 */
import { expect, test } from 'bun:test';
import { ToastProvider } from '@sytue/ui';
import { capaNueva } from '../editor/catalogo.js';
import { conModo } from '../editor/deformar.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import type { OrdenDeForma } from '../editor/nucleo.js';
import type { Paso, Receta } from '../editor/receta.js';
import { Editor } from './Editor.js';
import {
  arrastrar,
  calma,
  deslizar,
  elegirEn,
  enPantalla,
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
import { EditorCifrado } from './VisorCifrado.js';

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();
const motor = motorDePrueba();

const leido = <T,>(bytes: unknown): T =>
  JSON.parse(new TextDecoder().decode(bytes as Uint8Array)) as T;
/** Las órdenes que han llegado al núcleo, sin lo que ocupa el dedo, y la capa de la última. */
const ordenes = () =>
  motor.pedidos
    .filter((p) => p.operation === 'photos.deformar')
    .map((p) => {
      const { cerca: _, ...o } = leido<OrdenDeForma>(p.orden);
      return o;
    });
const ultimaCapa = () =>
  leido<Paso>(motor.pedidos.findLast((p) => p.operation === 'photos.deformar')!.paso);
/** Un núcleo que hace algo con cada capa. */
const hace = (como: (p: Paso, o: OrdenDeForma) => Paso) => {
  motor.contesta['photos.deformar'] = (p: { paso: unknown; orden: unknown }) =>
    JSON.stringify(como(leido(p.paso), leido(p.orden)));
};

const editor = async (...pasos: Paso[]) => {
  hace((p) => p);
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) return { recipe: { version: 1, pasos }, fingerprint: 'h' };
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await pulsar(document.querySelector<HTMLElement>('[data-capa] button[aria-pressed]'));
  mesa();
};
const guardada = async (): Promise<Paso[]> => {
  await pulsar(t('editor.save'));
  const { recipe } = servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as {
    recipe: Receta;
  };
  return recipe.pasos;
};
const punto = (n: number) => mando(t('editor.pointN', { n }));
const esquina = (n: number) => mando(t('editor.cornerN', { n }));
const elegidos = () => [1, 2, 3, 4].filter((n) => punto(n).getAttribute('aria-pressed') === 'true');
const deEse = (e: HTMLElement) => [e.style.left, e.style.top];
const malla = capaNueva('malla');
const deFrente = () => pulsar(t('editor.editFlat'));

test('un nudo se lleva con los que estén elegidos, y se deshace de una vez', async () => {
  await editor(malla);
  hace((p, { dx }) => ({ ...p, puntos: p.puntos!.with(1, dx!) }));
  puntero('pointerdown', 0, 0, punto(1));
  puntero('pointermove', 20, 30, punto(1));
  await calma();
  puntero('pointermove', 40, 30, punto(1));
  puntero('pointerup', 40, 30, punto(1));
  await calma();
  const mueve = { que: 'mover', cuales: [0], dy: 0.1, fuente: false };
  expect(ordenes()).toEqual([
    { ...mueve, dx: 0.05 },
    { ...mueve, dx: 0.1 },
  ] as never);
  // Las dos salen de cómo estaba al cogerla.
  expect(ultimaCapa().puntos).toEqual(malla.puntos!);
  expect(deEse(punto(1))[0]).toBe('10%');
  await pulsar(t('editor.undo'));
  expect(deEse(punto(1))[0]).toBe('0%');
  // Con Mayús se elige otro más, o se suelta el que ya lo está; y van juntos.
  await arrastrar([400, 0], [400, 0], punto(2), undefined, [{ shiftKey: true }]);
  expect(elegidos()).toEqual([1, 2]);
  await tecla('ArrowDown', {}, punto(2));
  expect(ordenes().at(-1)).toMatchObject({ que: 'mover', cuales: [0, 1], dx: 0, dy: 0.01 });
  await arrastrar([400, 0], [400, 0], punto(2), undefined, [{ shiftKey: true }]);
  expect(elegidos()).toEqual([1]);
});

test('mientras el núcleo trabaja se ve por dónde va, y solo se le pide lo último', async () => {
  await editor(capaNueva('planos'));
  await pulsar(t('editor.frameSnap'));
  let suelta = () => {};
  motor.espera = new Promise((r) => (suelta = r));
  puntero('pointerdown', 0, 0, esquina(1));
  for (const x of [40, 60, 80]) puntero('pointermove', x, 30, esquina(1));
  puntero('pointerup', 80, 30, esquina(1));
  await calma();
  expect(deEse(esquina(1))).toEqual(['20%', '10%']);
  suelta();
  motor.espera = undefined;
  await calma(30);
  expect(ordenes().map((o) => o.x)).toEqual([0.2]);
  // El núcleo ha dicho que no se movía: vuelve a su sitio, y no hay nada que guardar.
  expect(deEse(esquina(1))).toEqual(['0%', '0%']);
  expect((mando(t('editor.save')) as HTMLButtonElement).disabled).toBe(true);
});

test('por dentro se tira de la foto, y con Mayús se eligen los de un marco', async () => {
  await editor(malla);
  const dentro = () => document.querySelector('polygon')!;
  // Un temblor no es arrastrar.
  await arrastrar([200, 150], [201, 151], dentro());
  expect(ordenes()).toEqual([]);
  await arrastrar([200, 150], [240, 120], dentro());
  const [tira] = ordenes();
  expect(tira).toMatchObject({ que: 'tirar', x: 0.5, y: 0.5, fuente: false });
  expect([tira!.dx, tira!.dy].map((v) => v!.toFixed(3))).toEqual(['0.100', '-0.100']);
  await arrastrar([-10, -10], [410, 150], dentro(), undefined, [{ shiftKey: true }]);
  expect(elegidos()).toEqual([1, 2]);
  expect(ordenes()).toHaveLength(1);
  await arrastrar([200, 150], [200, 150], dentro());
  expect(elegidos()).toEqual([]);
});

test('los botones de una malla, y lo de solo mover la malla', async () => {
  const nueve = {
    ...malla,
    params: { columnas: 3, filas: 3 },
    puntos: Array.from({ length: 9 }, () => malla.puntos!.slice(0, 21)).flat(),
  };
  await editor(nueve);
  const quitar = () => mando(t('editor.meshDelete')) as HTMLButtonElement;
  // Los de las esquinas no se quitan.
  await tocar([0, 0], punto(9));
  expect(quitar().disabled).toBe(true);
  await tocar([0, 0], punto(5));
  await pulsar(t('editor.meshSharp'));
  await pulsar(mando(t('editor.dragGrid')));
  expect(enPantalla()).toContain(t('editor.dragGridHint'));
  await tecla('ArrowLeft', { shiftKey: true }, punto(5));
  await tecla('ArrowRight', { altKey: true }, mando(t('editor.meshHandle', { n: 5 })));
  await pulsar(quitar());
  expect(elegidos()).toEqual([]);
  await pulsar(t('editor.meshColumn'));
  await pulsar(t('editor.meshRow'));
  await pulsar(t('editor.formSync'));
  await pulsar(t('editor.formReset'));
  await tecla('Delete', {}, punto(5));
  // Los toques le llegan a la malla, y no a lo que hay debajo.
  const dos = document.querySelector('svg polygon')!;
  dos.dispatchEvent(new MouseEvent('dblclick', { clientX: 100, clientY: 75, bubbles: true }));
  await calma();
  expect(ordenes()).toEqual([
    { que: 'agudo', cuales: [4], agudo: true },
    { que: 'mover', cuales: [4], dx: -0.05, dy: 0, fuente: true },
    { que: 'asa', cuales: [4], asa: 3, x: 0.01, y: 0.333333, fuente: true, suelto: false },
    { que: 'quitar', cuales: [4] },
    { que: 'partir', filas: false },
    { que: 'partir', filas: true },
    { que: 'igualar' },
    { que: 'reiniciar' },
    { que: 'quitar', cuales: [4] },
    { que: 'anyadir', x: 0.25, y: 0.25 },
  ]);
  // Escondida, no se dibuja pero se sigue pudiendo mover.
  expect(document.querySelectorAll('svg polyline').length).toBeGreaterThan(0);
  await pulsar(t('editor.meshShow'));
  expect(document.querySelectorAll('svg polyline')).toHaveLength(0);
  await tecla('ArrowLeft', {}, punto(1));
  expect(ordenes().at(-1)).toMatchObject({ que: 'mover', cuales: [0] });
});

test('una esquina va recta con Mayús, y los planos se doblan, se giran y se voltean', async () => {
  await editor(capaNueva('planos'));
  expect(hayMando(t('editor.autoClip'))).toBe(false);
  await arrastrar([400, 0], [360, 30], esquina(2), undefined, [{}, { shiftKey: true }]);
  hace((p, { caras }) => ({
    ...p,
    params: { ...p.params, caras: caras! },
    puntos: [0, 1].flatMap(() => [0, 0, 0.5, 0, 1, 0, 0, 1, 0.5, 1, 1, 1]),
  }));
  await pulsar(t('editor.twoPlanes'));
  expect(esquina(6)).toBeDefined();
  hace((p) => p);
  await pulsar(t('editor.autoClip'));
  await pulsar(t('editor.rotateLeft'));
  await pulsar(t('editor.flipV'));
  expect(ordenes()).toEqual([
    { que: 'esquina', cuales: [1], x: 0.9, y: 0.1, recto: true, iman: true, fuente: false },
    { que: 'caras', caras: 2 },
    { que: 'girar', cuartos: -1 },
    { que: 'espejar', eje: 'v' },
  ]);
  expect((await guardada())[0]!.params).toEqual({ caras: 2, corta: 1, opacidad: 1 });
});

test('con dos toques, un ancla más; las de siempre se cambian en su ficha', async () => {
  await editor(capaNueva('anclas'));
  const dos = document.querySelector('.absolute.inset-0:not(svg):not([role])')!;
  dos.dispatchEvent(new MouseEvent('dblclick', { clientX: 100, clientY: 75, bubbles: true }));
  await calma();
  expect(ordenes()).toEqual([{ que: 'anyadir', x: 0.25, y: 0.25 }]);
  await pulsar(t('editor.pinN', { n: 5 }));
  await deslizar('ficha4-2', 0.75);
  // Y arrastrando a dónde va, que está encima de la foto.
  const va = [...document.querySelectorAll<HTMLElement>('.cursor-move')].find(
    (e) => e.style.left === '75%',
  )!;
  await arrastrar([300, 150], [300, 90], va);
  expect((await guardada())[0]!.puntos!.slice(16)).toEqual([0.5, 0.5, 0.75, 0.3]);
});

test('una vista redonda se lleva sin pedírselo al núcleo', async () => {
  await editor(capaNueva('proyeccion'));
  await elegirEn(t('editor.mode'), '1');
  mesa();
  await arrastrar([200, 150], [300, 75], mando(t('editor.viewCenter')));
  expect(ordenes()).toEqual([]);
  expect((await guardada())[0]!.params).toEqual({
    modo: 1,
    giro: 90,
    cabeceo: 45,
    alabeo: 0,
    campo: 90,
    opacidad: 1,
  });
});

const trazo = [
  [40, 30],
  [80, 30],
] as const;

test('lo hecho de frente se queda dentro de la capa, en un solo cambio', async () => {
  const luz: Paso = { tipo: 'exposicion', params: { valor: 1 } };
  await editor(luz, capaNueva('proyeccion'));
  await elegirEn(t('editor.mode'), '1');
  await deFrente();
  const pide = motor.pedidos.findLast((p) => p.operation === 'photos.defrente')!;
  expect(leido<Paso>(pide.paso).tipo).toBe('proyeccion');
  // Se ve lo que hay debajo, y sin la propia vista.
  expect(leido<Receta>(pide.receta).pasos).toEqual([luz]);
  expect(enPantalla()).toContain(t('editor.editingFlat'));
  expect(hayMando(t('editor.crop'))).toBe(false);
  // Aunque ya hubiera algo que guardar, y sin lo que es de la foto entera.
  expect((mando(t('editor.save')) as HTMLButtonElement).disabled).toBe(true);
  await pulsar(t('editor.addLayer'));
  expect(hayMando(t('editor.projection'))).toBe(false);
  await tecla('Escape');
  await tecla('ArrowLeft', {}, document.querySelector('[role="tab"][aria-selected="true"]')!);
  expect(enPantalla()).toContain(t('editor.groupLight'));
  expect(enPantalla()).not.toContain(t('editor.groupGeometry'));
  // Dos pinceladas y un paso atrás: es otro deshacer.
  await tecla('b');
  await arrastrar(...trazo, mesa());
  await arrastrar([40, 90], [80, 90], mesa());
  await pulsar(t('editor.undo'));
  await pulsar(t('editor.flatDone'));
  const [suya] = (await guardada()).slice(1);
  expect(suya!.pasos!.map((p) => [p.tipo, p.trazos?.length])).toEqual([['pintura', 1]]);
  // Y fuera, un solo paso atrás lo quita entero.
  await pulsar(t('editor.undo'));
  expect((await guardada())[1]!.pasos).toBeUndefined();
});

test('salir de frente sin terminar pregunta, y no deja nada', async () => {
  await editor(capaNueva('proyeccion'));
  await deFrente();
  await pulsar(t('common.cancel'));
  expect(enPantalla()).not.toContain(t('editor.editingFlat'));
  await deFrente();
  await tecla('b');
  await arrastrar(...trazo, mesa());
  await pulsar(t('common.cancel'));
  expect(enPantalla()).toContain(t('editor.leaveConfirm'));
  await pulsar(t('editor.leave'));
  expect(enPantalla()).not.toContain(t('editor.editingFlat'));
  expect((mando(t('editor.save')) as HTMLButtonElement).disabled).toBe(true);
});

test('en una de 360° se mira a otro lado, mientras no haya nada puesto en ella', async () => {
  const redonda = conModo(capaNueva('proyeccion'), 1);
  await editor(redonda);
  await deFrente();
  hace((p, { dx }) => ({ ...p, params: { ...p.params, giro: p.params!.giro! + dx! * 100 } }));
  const mirar = () =>
    document.querySelector<HTMLElement>(`[aria-label="${t('editor.lookAround')}"]`);
  await tecla('ArrowLeft', { shiftKey: true }, mirar()!);
  expect(ordenes()).toEqual([{ que: 'mirar', dx: 0.25, dy: 0 }]);
  // Solo con mirar ya hay algo que guardar.
  await pulsar(t('editor.flatDone'));
  expect(await guardada()).toEqual([{ ...redonda, params: { ...redonda.params, giro: 25 } }]);
  await deFrente();
  await tecla('b');
  expect(mirar()).toBeNull();
  await arrastrar(...trazo, mesa());
  await tecla('v');
  expect(mirar()).toBeNull();
  await pulsar(t('editor.flatDone'));
  const [suya] = await guardada();
  expect(suya!.params!.giro).toBe(25);
  expect(suya!.pasos).toHaveLength(1);
});

test('si el núcleo no puede, se dice y se sigue en la foto', async () => {
  await editor(capaNueva('proyeccion'));
  motor.falla = 'photos.defrente';
  await deFrente();
  expect(enPantalla()).toContain(t('editor.engineFailed'));
  expect(enPantalla()).not.toContain(t('editor.editingFlat'));
});

test('una cifrada también se edita de frente, y no se sale de ella sin preguntar', async () => {
  let cerrada = false;
  await montar(
    <ToastProvider>
      <EditorCifrado
        locale="es"
        persona="u1"
        nombre="f1.jpg"
        original={new Blob(['x'])}
        viva={{
          galeria: { original: () => Promise.resolve(new Blob(['x'])) },
          indice: { fotos: [] },
          url: () => undefined,
          pedir: () => undefined,
          subir: () => Promise.reject(new Error('no')),
        }}
        alGuardar={() => Promise.resolve()}
        alCancelar={() => {
          cerrada = true;
        }}
      />
    </ToastProvider>,
  );
  await calma(30);
  await tecla('ArrowRight', {}, document.querySelector('[role="tab"]')!);
  await pulsar(t('editor.addLayer'));
  await pulsar(t('editor.projection'));
  await deFrente();
  expect(enPantalla()).toContain(t('editor.editingFlat'));
  const guardar = () => mando(t('gallery.encrypted.saveVersion')) as HTMLButtonElement;
  expect(guardar().disabled).toBe(true);
  await tecla('b');
  await arrastrar(...trazo, mesa());
  await pulsar(t('viewer.close'));
  expect(enPantalla()).toContain(t('editor.leaveConfirm'));
  await pulsar(t('common.cancel'));
  expect(cerrada).toBe(false);
  await pulsar(t('editor.flatDone'));
  expect(guardar().disabled).toBe(false);
});
