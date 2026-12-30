/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel del historial: volver a cualquier momento, los futuros que se habían dejado, lo que se
 * guarda con la foto y las capturas. Las cuentas tienen sus casos en `editor/historial.test.ts`; aquí,
 * que cada botón las use.
 */
import { afterAll, beforeAll, expect, test } from 'bun:test';
import { ToastProvider } from '@sytue/ui';
import { MAX_CAPTURAS } from '../editor/archivo.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import { capaNueva } from '../editor/catalogo.js';
import type { Paso, Receta } from '../editor/receta.js';
import { ERROR_DRIVE_CIFRADO } from '../lib/unidadCifrada.js';
import { Editor } from './Editor.js';
import { EditorCifrado } from './VisorCifrado.js';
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
  responder,
  t,
  tecla,
} from './enPruebas.js';

const { servicio, montar } = pantallaDePrueba();
lienzoDePrueba();
motorDePrueba();

/** happy-dom no dice qué se ve: aquí, todo o nada. */
const alcance = { seVe: true, avisa: false };
const deVerdad = globalThis.IntersectionObserver;
beforeAll(() => {
  globalThis.IntersectionObserver = class {
    constructor(private readonly dice: (x: { isIntersecting: boolean }[]) => void) {}
    observe() {
      if (alcance.seVe || alcance.avisa) this.dice([{ isIntersecting: alcance.seVe }]);
    }
    disconnect() {}
  } as unknown as typeof IntersectionObserver;
});
afterAll(() => {
  globalThis.IntersectionObserver = deVerdad;
});

const FONDO: Paso = { tipo: 'relleno', params: { r: 1, g: 0, b: 0, opacidad: 1 }, nombre: 'Fondo' };
const FORMA: Paso = {
  tipo: 'invertir',
  params: { opacidad: 1 },
  nombre: 'Negativo',
};

const editor = async (
  receta: Partial<Receta> = {},
  contesta: (ruta: string) => unknown = () => undefined,
) => {
  servicio.contesta = (metodo, ruta) => {
    const suya = contesta(ruta);
    if (suya !== undefined) return suya;
    if (metodo === 'GET' && ruta.endsWith('/recipe')) {
      return { recipe: { version: 1, pasos: [], ...receta }, fingerprint: 'h' };
    }
    if (ruta.endsWith('/assets/f1')) return foto('f1', { driveFileId: 'd1' });
    return {};
  };
  await montar(
    <ToastProvider>
      <Editor locale="es" id="f1" persona="u1" />
    </ToastProvider>,
  );
  await calma(30);
};
const abrir = () => pulsar(t('editor.history'));
const guardada = async (): Promise<Receta> => {
  await pulsar(t('editor.save'));
  return (servicio.pedidos.findLast((p) => p.metodo === 'PUT')!.cuerpo as { recipe: Receta })
    .recipe;
};
/** Los momentos de la lista, de arriba abajo; el de ahora, entre corchetes. */
const momentos = () =>
  [...document.querySelectorAll('ol > li > button:first-child')].map((b) =>
    b.getAttribute('aria-current') ? `[${b.textContent}]` : b.textContent,
  );
const elMomento = (dice: string) =>
  [...document.querySelectorAll<HTMLElement>('ol > li > button:first-child')].find(
    (b) => b.textContent === dice,
  );
const alGirar = () => pulsar(t('editor.rotate'));
const alVoltear = () => pulsar(t('editor.flipV'));
const deFuturo = (name: string, count = 2) => t('editor.historyFutures', { name, count });
const conCaptura = async (nombre: string) => {
  await pulsar(t('editor.snapshotAdd'));
  await responder(nombre, t('editor.save'));
};
const deLaCaptura = (name: string) => pulsar(t('editor.snapshotOptions', { name }));

test('se abre, se ve todo lo hecho y se va a cualquier momento', async () => {
  await editor({ pasos: [FONDO, FORMA] });
  await abrir();
  const [inicio, uno, dos] = ['Punto de partida', 'Añadir: Fondo', 'Añadir: Negativo'];
  expect(momentos()).toEqual([`[${dos}]`, uno, inicio]);
  expect(mando(t('editor.history')).getAttribute('aria-pressed')).toBe('true');
  await pulsar(elMomento(uno!));
  expect(momentos()).toEqual([dos, `[${uno}]`, inicio]);
  expect((await guardada()).pasos).toEqual([FONDO]);
  await deslizar('editor-momento', 1);
  expect(momentos()).toEqual([dos, uno, `[${inicio}]`]);
  const vistos: string[] = [];
  Element.prototype.scrollIntoView = function () {
    vistos.push(this.textContent);
  };
  await deslizar('editor-momento', 3);
  expect(vistos).toEqual([dos!]); // puede haber cientos: queda a la vista
  expect((await guardada()).pasos).toEqual([FONDO, FORMA]);
  await abrir();
  expect(momentos()).toEqual([]);
});

test('lo que se había hecho antes de cambiar de idea sigue ahí', async () => {
  await editor();
  await alGirar();
  await tecla('z', { ctrlKey: true });
  await alVoltear();
  await abrir();
  expect(momentos()).toEqual(['[Voltear en vertical]', 'Punto de partida']);
  await pulsar(deFuturo('Punto de partida'));
  expect(momentos()).toEqual(['[Girar 90°]', 'Punto de partida']);
  expect((await guardada()).pasos.map((p) => p.tipo)).toEqual(['giro']);
  await pulsar(deFuturo('Punto de partida'));
  expect(momentos()).toEqual(['[Voltear en vertical]', 'Punto de partida']);
});

test('el historial solo va con la foto si se dice, y al abrirla otra vez está', async () => {
  await editor();
  await alGirar();
  await alVoltear();
  await tecla('z', { ctrlKey: true });
  expect((await guardada()).historia).toBeUndefined();
  const guardar = () => mando(t('editor.save')) as HTMLButtonElement;
  expect(guardar().disabled).toBe(true);
  await abrir();
  expect(enPantalla()).not.toContain(t('editor.historyKeepHint'));
  await pulsar(t('editor.historyKeep'));
  expect(enPantalla()).toContain(t('editor.historyKeepHint'));
  // No ha cambiado nada más, y aun así hay algo que guardar.
  expect(guardar().disabled).toBe(false);
  const suya = await guardada();
  expect(suya.historia!.momentos).toHaveLength(3);
  expect(guardar().disabled).toBe(true);
  await editor(suya);
  expect(guardar().disabled).toBe(true);
  await abrir();
  expect(momentos()).toEqual(['Voltear en vertical', '[Girar 90°]', 'Punto de partida']);
  // Y dejar de llevarlo también se guarda.
  await pulsar(t('editor.historyKeep'));
  expect((await guardada()).historia).toBeUndefined();
});

test('una captura guarda la edición con su nombre, y se vuelve a ella', async () => {
  await editor();
  await alGirar();
  await abrir();
  await conCaptura('  De lado ');
  await alVolverAEmpezar();
  await pulsar(t('editor.snapshotRestore', { name: 'De lado' }));
  expect(momentos()[0]).toBe('[Captura: De lado]');
  const suya = await guardada();
  expect(suya.pasos).toEqual([{ tipo: 'giro', params: { grados: 90 } }]);
  expect(suya.capturas).toEqual([
    { nombre: 'De lado', cuando: expect.any(Number), pasos: suya.pasos },
  ]);
  // Deshacer no se la lleva.
  await tecla('z', { ctrlKey: true });
  expect(hayMando(t('editor.snapshotRestore', { name: 'De lado' }))).toBe(true);
});
const alVolverAEmpezar = () => deslizar('editor-momento', 1);

test('sin nombre se llama como su hora, y quitarla se puede deshacer', async () => {
  const cuando = new Date(2026, 0, 5, 10, 30).getTime();
  await editor({ capturas: [{ cuando, pasos: [] }] });
  await abrir();
  const name = '5 ene 2026, 10:30';
  await deLaCaptura(name);
  await pulsar(t('editor.layerDelete'));
  expect(hayMando(t('editor.snapshotRestore', { name }))).toBe(false);
  expect((await guardada()).capturas).toBeUndefined();
  await pulsar(
    [...document.querySelectorAll<HTMLElement>('[role="status"] button, li button, div button')]
      .filter((b) => b.textContent === t('editor.undo') && !b.getAttribute('aria-label'))
      .at(-1),
  );
  expect(hayMando(t('editor.snapshotRestore', { name }))).toBe(true);
  expect((await guardada()).capturas).toHaveLength(1);
});

test('con todas las que caben no se añaden más, y se dice', async () => {
  const llenas = Array.from({ length: MAX_CAPTURAS }, (_, i) => ({ cuando: i + 1, pasos: [] }));
  await editor({ capturas: llenas });
  await abrir();
  expect((mando(t('editor.snapshotAdd')) as HTMLButtonElement).disabled).toBe(true);
  expect(enPantalla()).toContain(t('editor.snapshotsFull'));
  await editor({ capturas: llenas.slice(1) });
  await abrir();
  expect((mando(t('editor.snapshotAdd')) as HTMLButtonElement).disabled).toBe(false);
  expect(enPantalla()).not.toContain(t('editor.snapshotsFull'));
});

test('el pincel de deshacer vuelve al momento o a la captura que se le diga', async () => {
  const cuando = 5;
  await editor({
    pasos: [FONDO, FORMA],
    capturas: [{ nombre: 'Rara', cuando, pasos: [FORMA] }],
  });
  await abrir();
  const partida = (name: string) => mando(t('editor.historySource', { name }));
  expect(partida('Añadir: Fondo').getAttribute('aria-pressed')).toBe('false');
  await pulsar(partida('Añadir: Fondo'));
  expect(partida('Añadir: Fondo').getAttribute('aria-pressed')).toBe('true');
  const conElPincel = async () => {
    await tecla('e');
    const deDeshacer = [...document.querySelectorAll<HTMLOptionElement>('aside option')].find(
      (x) => x.textContent === t('editor.eraseUndo'),
    )!;
    const lista = deDeshacer.closest('select')!;
    const rotulo = document.querySelector(`label[for="${lista.id}"]`)!.textContent;
    await elegirEn(rotulo, deDeshacer.value, lista.parentElement!);
    await arrastrar([100, 100], [200, 100], mesa());
    return (await guardada()).pasos.findLast((p) => p.tipo === 'antes')?.edicion;
  };
  expect(await conElPincel()).toEqual([FONDO]);
  await abrir();
  await pulsar(partida('Rara'));
  expect(partida('Añadir: Fondo').getAttribute('aria-pressed')).toBe('false');
  expect(partida('Rara').getAttribute('aria-pressed')).toBe('true');
});

test('una captura se pone en una capa, encima de todo', async () => {
  await editor({
    pasos: [FORMA],
    capturas: [{ nombre: 'Rojo', cuando: 5, pasos: [FONDO] }],
  });
  await tecla('b');
  await abrir();
  await deLaCaptura('Rojo');
  await pulsar(t('editor.snapshotLayer'));
  // Lista para moverla, y no para pintar en ella.
  expect(mando(t('editor.toolMove')).getAttribute('aria-pressed')).toBe('true');
  const { pasos } = await guardada();
  expect(pasos.map((p) => p.tipo)).toEqual(['invertir', 'antes']);
  expect(pasos[1]).toMatchObject({ nombre: 'Rojo', edicion: [FONDO] });
});

test('o en otra foto: Drive copia el original y la edición es la suya', async () => {
  await editor(
    { pasos: [FORMA], capturas: [{ nombre: 'Rojo', cuando: 5, pasos: [FONDO] }] },
    (ruta) =>
      ruta.includes('/api/drive-copiar')
        ? { id: 'd2' }
        : ruta.endsWith('/api/v1/assets')
          ? foto('f2')
          : undefined,
  );
  await abrir();
  await deLaCaptura('Rojo');
  await pulsar(t('editor.snapshotPhoto'));
  await calma(30);
  const hechos = servicio.pedidos.filter((p) => p.metodo !== 'GET');
  expect(hechos.map((p) => [p.metodo, p.ruta.replace(/^.*\/api\//, ''), p.cuerpo])).toEqual([
    ['POST', 'drive-copiar?file_id=d1', undefined],
    ['POST', 'v1/assets', { driveFileId: 'd2' }],
    ['PUT', 'v1/assets/f2/recipe', { recipe: { version: 1, pasos: [FONDO] } }],
  ]);
  expect(enPantalla()).toContain(t('editor.snapshotPhotoDone'));
});

test('si la foto no se puede crear, se dice', async () => {
  await editor({ capturas: [{ nombre: 'Rojo', cuando: 5, pasos: [FONDO] }] }, (ruta) =>
    ruta.includes('/api/drive-copiar') ? 'falla' : undefined,
  );
  await abrir();
  await deLaCaptura('Rojo');
  await pulsar(t('editor.snapshotPhoto'));
  await calma(30);
  expect(enPantalla()).toContain(t('editor.snapshotPhotoFailed'));
  expect(servicio.pedidos.some((p) => p.ruta.endsWith('/v1/assets'))).toBe(false);
});

test('con el Drive en la bóveda, se dice eso', async () => {
  await editor({ capturas: [{ nombre: 'Rojo', cuando: 5, pasos: [FONDO] }] }, (ruta) =>
    ruta.includes('/api/drive-copiar')
      ? Response.json({ error: ERROR_DRIVE_CIFRADO }, { status: 409 })
      : undefined,
  );
  await abrir();
  await deLaCaptura('Rojo');
  await pulsar(t('editor.snapshotPhoto'));
  await calma(30);
  expect(enPantalla()).toContain(t('editor.photoVault'));
});

test('las miniaturas y la hora se piden, y se recuerda', async () => {
  const cuando = new Date(2026, 0, 5, 10, 30).getTime();
  const historia = {
    pasos: [FONDO],
    momentos: [{ sigue: 1 }, { pasos: [0], cuando }],
    ahora: 1,
  };
  await editor({ pasos: [FONDO], historia, capturas: [{ cuando, pasos: [] }] });
  await abrir();
  const pintadas = () =>
    [...document.querySelectorAll<HTMLCanvasElement>('ol canvas')].map((c) => c.width);
  expect(pintadas()).toEqual([]);
  expect(momentos()[0]).toBe('[Añadir: Fondo]');
  await pulsar(t('editor.historyThumbs'));
  await calma(30);
  expect(momentos()[0]).toBe('[Añadir: Fondo5 ene 2026, 10:30]');
  // La captura ya se llama así.
  expect(mando('Volver a la captura: 5 ene 2026, 10:30').textContent).toBe('5 ene 2026, 10:30');
  // La de la prueba tiene tres píxeles; sin pintar, el lienzo mide 48.
  expect(pintadas()).toEqual([3, 3]);
  alcance.seVe = false;
  await editor({ pasos: [FONDO], historia });
  alcance.avisa = true;
  await abrir();
  await calma(30);
  expect(pintadas()).toEqual([48, 48]);
  Object.assign(alcance, { seVe: true, avisa: false });
});

test('de frente a una vista no hay capturas ni nada que guardar: son de la foto', async () => {
  await editor({ pasos: [capaNueva('proyeccion')] });
  await pulsar(t('editor.tabLayers'));
  await pulsar(
    [...document.querySelectorAll<HTMLElement>('aside li button')].find((b) =>
      b.textContent?.includes(t('editor.projection')),
    ),
  );
  await pulsar(t('editor.editFlat'));
  await abrir();
  expect(momentos()).toEqual(['[Punto de partida]']);
  expect(hayMando(t('editor.snapshotAdd'))).toBe(false);
  expect(hayMando(t('editor.historyKeep'))).toBe(false);
});

test('en una cifrada, las capturas duran lo que el editor, y no hay historial que guardar', async () => {
  const subidas: unknown[] = [];
  await montar(
    <ToastProvider>
      <EditorCifrado
        locale="es"
        persona="u1"
        nombre="mar.heic"
        tomada="2025-05-05T10:00:00Z"
        original={new Blob(['x'])}
        viva={{
          galeria: { original: () => Promise.resolve(new Blob(['x'])) },
          indice: { fotos: [] },
          url: () => undefined,
          pedir: () => undefined,
          subir: (f, tomada) => {
            subidas.push([f.name, tomada]);
            return Promise.reject(new Error('no'));
          },
        }}
        alGuardar={() => Promise.resolve()}
        alCancelar={() => undefined}
      />
    </ToastProvider>,
  );
  await calma(30);
  await abrir();
  expect(hayMando(t('editor.historyKeep'))).toBe(false);
  expect(enPantalla()).toContain(t('editor.snapshotsLost'));
  await conCaptura('Una');
  HTMLCanvasElement.prototype.toBlob = function (hecho) {
    hecho(new Blob(['x'], { type: 'image/jpeg' }));
  };
  await deLaCaptura('Una');
  await pulsar(t('editor.snapshotPhoto'));
  await calma(30);
  // Sale sin EXIF: se le dice cuándo se hizo.
  expect(subidas).toEqual([['mar.jpg', '2025-05-05T10:00:00Z']]);
  expect(enPantalla()).toContain(t('editor.snapshotPhotoFailed'));
});

test('Ctrl+G agrupa las capas elegidas, y con Mayús las suelta', async () => {
  await editor({ pasos: [FONDO, FORMA] });
  await pulsar(t('editor.tabLayers'));
  await pulsar(
    [...document.querySelectorAll<HTMLElement>('aside button')].find((b) =>
      b.textContent?.includes('Negativo'),
    ),
  );
  await tecla('g', { ctrlKey: true });
  const { pasos } = await guardada();
  expect(pasos.map((p) => p.tipo)).toEqual(['relleno', 'grupo']);
  expect(pasos[1]!.pasos).toEqual([FORMA]);
  await tecla('g', { ctrlKey: true, shiftKey: true });
  expect((await guardada()).pasos).toEqual([FONDO, FORMA]);
});
