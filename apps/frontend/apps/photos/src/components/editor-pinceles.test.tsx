/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La biblioteca de pinceles y el editor de uno. Qué hace cada orden lo prueban
 * `editor/biblioteca.test.ts` y `editor/punta.test.ts`; aquí, que cada mando mande la suya, que se
 * guarde y que se pinte con lo que hay puesto.
 */
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { translate } from '@sytue/i18n';
import {
  MAX_CLASES,
  MAX_PINCELES,
  type Biblioteca,
  type PincelPropio,
} from '../editor/biblioteca.js';
import { motorDePrueba } from '../editor/motorDePrueba.js';
import type { Punta } from '../editor/pintura.js';
import type { Paso, Receta } from '../editor/receta.js';
import { baseDePrueba } from '../lib/baseDePrueba.js';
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
  responder,
  t,
  tecla,
} from './enPruebas.js';

const { servicio, montar } = pantallaDePrueba();
const lienzo = lienzoDePrueba();
const motor = motorDePrueba();
const base = baseDePrueba();

const AZUL: PincelPropio = {
  id: 'azul',
  nombre: 'Azulejo',
  radio: 0.05,
  dureza: 0.25,
  punta: { params: { separa: 0.5, flujo: 0.3 }, otras: [{ params: { escala: 0.5 } }] },
  mezcla: 'multiplicar',
};
const GOMA: PincelPropio = {
  id: 'goma',
  nombre: 'Miga',
  radio: 0.02,
  dureza: 1,
  punta: {},
  con: 'borrar',
};
const MIOS: Biblioteca = [
  { id: 'c1', nombre: 'Tinta', creada: 1, pinceles: [AZUL, GOMA] },
  { id: 'c2', nombre: 'Agua', creada: 2, pinceles: [] },
];

const guardados = () => base.guardado.get('bibliotecas/u1') as Biblioteca;
const nombres = () => guardados().map((c) => [c.nombre, c.pinceles.map((p) => p.nombre)]);
const muestras = () =>
  [...document.querySelectorAll('aside button[title]')].map((b) => b.textContent);
const lista = (rotulo: string) =>
  [...document.querySelectorAll<HTMLSelectElement>('select')].find(
    (s) => document.querySelector(`label[for="${s.id}"]`)?.textContent === rotulo,
  );
const enClase = (n: string) => elegirEn(t('editor.brushGroup'), n);
const dialogo = () => document.querySelector<HTMLElement>('[role="dialog"]')!;
const cerrar = () => tecla('Escape', {}, dialogo());
const menuDe = (nombre: string, que: string) =>
  pulsar(t('editor.selMore', { name: nombre })).then(() => pulsar(que));

const pintando = async (mios: Biblioteca = MIOS) => {
  base.guardado.set('bibliotecas/u1', mios);
  servicio.contesta = (_, ruta) => {
    if (ruta.endsWith('/recipe')) return { recipe: { version: 1, pasos: [] }, fingerprint: 'h' };
    if (ruta.endsWith('/assets/f1')) return foto('f1');
    return {};
  };
  await montar(<Editor locale="es" id="f1" persona="u1" />);
  await calma(30);
  await tecla('b');
};
/** Pinta una raya y dice con qué se ha pintado. */
const raya = async () => {
  await arrastrar([40, 30], [80, 30], mesa());
  await pulsar(t('editor.save'));
  const puesta = servicio.pedidos.findLast((p) => p.metodo === 'PUT')!;
  const [{ trazos, puntas }] = (puesta.cuerpo as { recipe: Receta }).recipe.pasos as [Paso];
  const trazo = trazos!.at(-1)!;
  return { ...trazo, lleva: puntas?.[(trazo.punta ?? 0) - 1] };
};

/** El fichero que se elige cuando se pide uno. */
let elegido: File;
let abrirElegidor: () => void;
beforeEach(() => {
  elegido = new File(['x'], 'Hojas de otoño.abr');
  abrirElegidor = HTMLInputElement.prototype.click;
  HTMLInputElement.prototype.click = function (this: HTMLInputElement) {
    Object.defineProperty(this, 'files', { value: [elegido], configurable: true });
    this.dispatchEvent(new Event('change', { bubbles: true }));
  };
});
afterEach(() => {
  HTMLInputElement.prototype.click = abrirElegidor;
});

// Cada una, VISTA EN ROJO (2026-12-29) quitando lo que comprueba.

test('los propios están con los de serie, y se pinta con ellos', async () => {
  await pintando();
  await enClase('c1');
  expect(muestras()).toEqual(['Azulejo', 'Miga']);
  await pulsar('Azulejo');
  expect(await raya()).toMatchObject({
    radio: 0.05,
    dureza: 0.25,
    lleva: AZUL.punta,
  });
  // Vuelve a la suya si no se dice otra.
  expect(lista(t('editor.brushGroup'))!.value).toBe('c1');
  await enClase('c2');
  expect(enPantalla()).toContain(t('editor.brushEmpty'));
});

test('el que es para otra herramienta se la pone', async () => {
  await pintando();
  await enClase('c1');
  await pulsar('Miga');
  expect(mando(t('editor.erase')).getAttribute('aria-pressed')).toBe('true');
  expect(document.querySelector('aside button[title][aria-pressed="true"]')?.textContent).toBe(
    'Miga',
  );
});

test('se busca en todas las clases, sin mirar las tildes', async () => {
  await pintando();
  const campo = document.querySelector<HTMLInputElement>('aside input[type="search"]');
  await escribir(campo, 'aereo');
  expect(muestras()).toEqual([]);
  expect(enPantalla()).toContain(t('editor.brushNone'));
  await escribir(campo, 'AERÓGRAFO');
  expect(muestras()).toEqual([t('editor.tipAirbrush')]);
  // También por la clase.
  await escribir(campo, 'tinta azul');
  expect(muestras()).toEqual(['Azulejo']);
});

test('lo que se le cambia al de serie se guarda como otro, en una clase propia', async () => {
  await pintando([]);
  await enClase('basicos');
  await pulsar(t('editor.tipAirbrush'));
  await pulsar(t('editor.brushEdit'));
  expect(hayMando(t('editor.save'))).toBe(true); // el de la receta
  expect(dialogo().textContent).not.toContain(`${t('editor.brushSaveAs')}${t('editor.save')}`);
  await deslizar('punta-dureza', 0.7);
  await deslizar('punta-separa', 0.4);
  await pulsar(t('editor.brushSaveAs'));
  await responder('Niebla', t('editor.save'));
  expect(nombres()).toEqual([[t('editor.brushMine'), ['Niebla']]]);
  const [{ pinceles }] = guardados() as [Biblioteca[0]];
  expect(pinceles[0]).toMatchObject({
    radio: 0.05,
    dureza: 0.7,
    punta: { params: { flujo: 0.12, separa: 0.4 } },
  });
  // Y es el que queda puesto.
  expect(dialogo().getAttribute('aria-label')).toBe(`${t('editor.brushEdit')}: Niebla`);
  expect(muestras()).toEqual(['Niebla']);
  // El siguiente va a la misma clase, detrás de él.
  await pulsar(t('editor.brushSaveAs'));
  await responder('Bruma', t('editor.save'));
  expect(nombres()).toEqual([[t('editor.brushMine'), ['Niebla', 'Bruma']]]);
});

test('uno propio se guarda en su sitio, o se deja como estaba', async () => {
  await pintando();
  await enClase('c1');
  await pulsar('Azulejo');
  await pulsar(t('editor.brushEdit'));
  await deslizar('punta-angulo', 45);
  await pulsar(t('editor.brushRestore'));
  expect((document.getElementById('punta-angulo') as HTMLInputElement).value).toBe('0');
  await deslizar('punta-angulo', 30);
  await elegirEn(t('editor.blend'), '', dialogo());
  await elegirEn(t('editor.tipTool'), 'pincel', dialogo());
  await pulsar(
    [...dialogo().querySelectorAll('button')].findLast((b) => b.textContent === t('editor.save')),
  );
  const { mezcla: _, ...sinMezcla } = AZUL;
  expect(guardados()[0]!.pinceles[0]).toEqual({
    ...sinMezcla,
    punta: { ...AZUL.punta, params: { ...AZUL.punta.params, angulo: 30 } },
    con: 'pincel',
  });
  expect(enPantalla()).toContain(t('editor.brushSaved'));
});

test('cada mando cambia su punta, y se pinta con lo que hay puesto', async () => {
  await pintando();
  await enClase('c1');
  await pulsar('Azulejo');
  await pulsar(t('editor.brushEdit'));
  // La de dentro que hay, y otra.
  await elegirEn(t('editor.tipPart'), '1', dialogo());
  expect((document.getElementById('punta-dureza') as HTMLInputElement).value).toBe('0.25');
  await deslizar('punta-escala', 2);
  await pulsar(t('editor.tipAdd'));
  expect(lista(t('editor.tipPart'))!.value).toBe('2');
  await pulsar(t('editor.tipBehind'));
  await elegirEn(t('editor.blend'), 'trama', dialogo());
  await pulsar(t('editor.tipDynamics'));
  await elegirEn(t('editor.angle'), 'direccion', dialogo());
  await deslizar('punta-varia-angulo', 0.5);
  await pulsar(t('editor.texture'));
  await pulsar(t('editor.tipShapeAdd'));
  await pulsar(t('editor.tipLeaves'));
  await elegirEn(t('editor.texture'), 'lienzo', dialogo());
  // Y la principal, que sigue como estaba salvo lo suyo.
  await elegirEn(t('editor.tipPart'), '0', dialogo());
  await pulsar(t('editor.tipGeneral'));
  await pulsar(t('editor.wetEdges'));
  await cerrar();
  const { lleva } = await raya();
  expect(lleva).toEqual({
    params: { separa: 0.5, flujo: 0.3, mojado: 1 },
    otras: [
      { params: { escala: 2 } },
      {
        params: { escala: 0.5, detras: 1, separa: 0.2, texmodo: 2 },
        varia: [{ que: 'angulo', con: 'direccion', cuanto: 0.5 }],
        dibujos: [{ serie: 'hoja' }],
        textura: { serie: 'lienzo' },
        mezcla: 'trama',
      },
    ],
  } as Punta);
});

test('se quita lo que se le ha puesto', async () => {
  const lleno: PincelPropio = {
    ...AZUL,
    punta: {
      dibujos: [{ serie: 'hoja' }, { serie: 'tiza' }],
      varia: [{ que: 'dibujo', con: 'azar', cuanto: 1 }],
      textura: { serie: 'lienzo' },
      otras: [{ params: { escala: 0.5 } }],
    },
  };
  await pintando([{ ...MIOS[0]!, pinceles: [lleno] }]);
  await enClase('c1');
  await pulsar('Azulejo');
  await pulsar(t('editor.brushEdit'));
  await elegirEn(t('editor.tipPart'), '1', dialogo());
  await pulsar(t('editor.tipRemove'));
  expect(lista(t('editor.tipPart'))!.value).toBe('0');
  await pulsar(t('editor.texture'));
  await elegirEn(t('editor.tipWhichShape'), '', dialogo());
  await pulsar(t('editor.removeNamed', { name: t('editor.tipLeaves') }));
  // Con una no hay nada que elegir.
  expect(lista(t('editor.tipWhichShape'))).toBeUndefined();
  await elegirEn(t('editor.texture'), '', dialogo());
  await cerrar();
  expect((await raya()).lleva).toEqual({ dibujos: [{ serie: 'tiza' }] });
});

test('un pincel nuevo, de una imagen, con su forma y listo para editar', async () => {
  const forma: Punta = { params: { separa: 0.2 }, dibujos: [{ ancho: 1, alto: 2, pix: '8A==' }] };
  motor.contesta['photos.forma'] = JSON.stringify(forma);
  await pintando();
  await enClase('c2');
  elegido = new File(['x'], 'Encina.png');
  await pulsar(t('editor.brushCreate'));
  await pulsar(t('editor.tipOfImageColor'));
  await calma(30);
  const pedido = motor.pedidos.findLast((p) => p.operation === 'photos.forma')!;
  expect(pedido).toMatchObject({ cual: 0, ancho: 3, alto: 1, color: true });
  expect(nombres()).toEqual([
    ['Tinta', ['Azulejo', 'Miga']],
    ['Agua', ['Encina']],
  ]);
  expect(guardados()[1]!.pinceles[0]!.punta).toEqual(forma);
  expect(dialogo().getAttribute('aria-label')).toBe(`${t('editor.brushEdit')}: Encina`);
  // Al que está puesto se le da otra, o un papel.
  await pulsar(t('editor.texture'));
  await pulsar(t('editor.tipShapeAdd'));
  await pulsar(t('editor.tipOfImage'));
  await calma(30);
  expect(motor.pedidos.findLast((p) => p.operation === 'photos.forma')).toMatchObject({
    color: false,
  });
  await pulsar(
    [...dialogo().querySelectorAll('button')].find((b) => b.textContent === t('editor.tipOfImage')),
  );
  await calma(30);
  expect(motor.pedidos.findLast((p) => p.operation === 'photos.forma')).toMatchObject({
    papel: true,
  });
});

test('si de la imagen no sale nada, se dice y no hay pincel', async () => {
  await pintando();
  lienzo.abre = false;
  await pulsar(t('editor.brushCreate'));
  await pulsar(t('editor.tipOfImage'));
  await calma(30);
  expect(enPantalla()).toContain(t('editor.tipFailed'));
  lienzo.abre = true;
  motor.falla = 'photos.forma';
  await pulsar(t('editor.brushCreate'));
  await pulsar(t('editor.tipOfImage'));
  await calma(30);
  expect(guardados()).toEqual(MIOS);
  // Editando, en el propio diálogo.
  await pulsar(t('editor.brushEdit'));
  await pulsar(t('editor.texture'));
  await pulsar(t('editor.tipShapeAdd'));
  await pulsar(t('editor.tipOfImage'));
  await calma(30);
  expect(enPantalla()).toContain(t('editor.tipFull'));
});

test('de lo seleccionado, solo si hay algo', async () => {
  motor.contesta['photos.forma'] = JSON.stringify({ dibujos: [{ serie: 'hoja' }] });
  await pintando();
  await pulsar(t('editor.brushCreate'));
  expect(mando(t('editor.tipOfSelection')).hasAttribute('disabled')).toBe(true);
  await tecla('Escape');
  await tecla('a', { ctrlKey: true });
  await pulsar(t('editor.brushCreate'));
  await pulsar(t('editor.tipOfSelection'));
  await calma(30);
  expect(motor.pedidos.findLast((p) => p.operation === 'photos.recorte')).toMatchObject({
    lado: 1024,
  });
  // La clase que se mira es de serie: va a la primera que tenga.
  expect(nombres()[0]).toEqual(['Tinta', ['Azulejo', 'Miga', t('editor.tabSelection')]]);
});

test('se importan en una clase con el nombre del fichero, y el que no los tiene se rechaza', async () => {
  await pintando();
  motor.contesta['photos.pinceles'] = JSON.stringify({
    pinceles: [{ radio: 0.1, dureza: 1, punta: { params: { cuadrada: 1 } } }],
  });
  await menuDe(t('editor.tipBasic'), t('editor.brushImport'));
  await calma(30);
  expect(nombres().at(-1)).toEqual(['Hojas de otoño', [`${t('editor.paintBrush')} 1`]]);
  expect(lista(t('editor.brushGroup'))!.selectedOptions[0]!.textContent).toBe('Hojas de otoño');
  expect(enPantalla()).toContain(t('editor.brushImported', { count: 1 }));
  motor.contesta['photos.pinceles'] = JSON.stringify({ pinceles: [] });
  await menuDe('Hojas de otoño', t('editor.brushImport'));
  await calma(30);
  expect(enPantalla()).toContain(t('editor.brushBad'));
  expect(guardados()).toHaveLength(3);
});

test('las clases: nueva, otro nombre, duplicada, ordenadas y quitada, con vuelta', async () => {
  await pintando();
  await enClase('c1');
  await menuDe('Tinta', t('editor.layerRename'));
  await responder('Tintas', t('editor.save'));
  await menuDe('Tintas', t('editor.layerDuplicate'));
  expect(nombres().map(([n]) => n)).toEqual(['Tintas', 'Tintas 2', 'Agua']);
  expect(guardados()[1]!.pinceles.map((p) => p.id)).not.toEqual(['azul', 'goma']);
  await menuDe('Tintas 2', t('editor.brushSortName'));
  expect(nombres().map(([n]) => n)).toEqual(['Agua', 'Tintas', 'Tintas 2']);
  await menuDe('Tintas 2', t('editor.layerDelete'));
  expect(guardados()).toHaveLength(2);
  await pulsar(t('gallery.undo'));
  expect(nombres().map(([n]) => n)).toEqual(['Agua', 'Tintas', 'Tintas 2']);
  await enClase('basicos');
  await menuDe(t('editor.tipBasic'), t('editor.brushGroupNew'));
  await responder('Humo', t('editor.save'));
  expect(nombres().at(-1)).toEqual(['Humo', []]);
  // Las de serie no se tocan: se duplican, y la copia es de quien la hace.
  await enClase('basicos');
  await pulsar(t('editor.selMore', { name: t('editor.tipBasic') }));
  expect(mando(t('editor.layerDelete')).hasAttribute('disabled')).toBe(true);
  expect(mando(t('editor.layerRename')).hasAttribute('disabled')).toBe(true);
  await pulsar(t('editor.layerDuplicate'));
  expect(guardados().at(-1)!.pinceles[0]!.nombre).toBe(t('editor.tipRound'));
});

test('el que está puesto: otro nombre, duplicado, a otra clase y quitado, con vuelta', async () => {
  await pintando();
  await enClase('c1');
  await pulsar('Azulejo');
  await menuDe('Azulejo', t('editor.layerRename'));
  await responder('Añil', t('editor.save'));
  await menuDe('Añil', t('editor.layerDuplicate'));
  expect(nombres()[0]).toEqual(['Tinta', ['Añil', 'Añil', 'Miga']]);
  const [mover, copiar] = [t('editor.brushMoveTo'), t('editor.selCopyTo')].map(
    (rotulo) => () =>
      [...document.querySelectorAll('[role="group"]')]
        .find((g) => g.getAttribute('aria-label') === rotulo)!
        .querySelector<HTMLElement>('[role="menuitem"]'),
  );
  await pulsar(t('editor.selMore', { name: 'Añil' }));
  await pulsar(copiar!());
  expect(nombres()).toEqual([
    ['Tinta', ['Añil', 'Añil', 'Miga']],
    ['Agua', ['Añil']],
  ]);
  await pulsar(t('editor.selMore', { name: 'Añil' }));
  await pulsar(mover!());
  expect(nombres()).toEqual([
    ['Tinta', ['Añil', 'Miga']],
    ['Agua', ['Añil', 'Añil']],
  ]);
  await pulsar(t('editor.selMore', { name: 'Añil' }));
  await pulsar(t('editor.layerDelete'));
  expect(enPantalla()).toContain(t('editor.brushDeleted', { name: 'Añil' }));
  expect(nombres()[1]).toEqual(['Agua', ['Añil']]);
  await pulsar(t('gallery.undo'));
  expect(nombres()[1]).toEqual(['Agua', ['Añil', 'Añil']]);
});

test('lo que no cabe en la biblioteca se dice', async () => {
  const llena = (id: string) => ({ ...MIOS[0]!, id, nombre: id });
  const muchos = Array.from({ length: MAX_PINCELES }, (_, i) => ({ ...GOMA, id: `g${i}` }));
  await pintando([
    { ...llena('una'), pinceles: muchos },
    ...Array.from({ length: MAX_CLASES - 1 }, (_, i) => llena(`c${i}`)),
  ]);
  await pulsar(t('editor.brushCreate'));
  await pulsar(t('editor.tipRound'));
  expect(enPantalla()).toContain(t('editor.brushNotKept'));
  expect(document.querySelectorAll('[role="dialog"]')).toHaveLength(0);
  motor.contesta['photos.pinceles'] = JSON.stringify({ pinceles: [GOMA] });
  await menuDe(t('editor.tipBasic'), t('editor.brushImport'));
  await calma(30);
  expect(enPantalla()).not.toContain(t('editor.brushImported', { count: 1 }));
});

test('de una clase grande se enseñan sesenta, y los demás al pedirlos', async () => {
  const muchos = Array.from({ length: 130 }, (_, i) => ({ ...GOMA, id: `g${i}` }));
  await pintando([{ ...MIOS[0]!, pinceles: muchos }]);
  await enClase('c1');
  const mas = translate('es', 'notifications.loadMore');
  expect(muestras()).toHaveLength(60);
  await pulsar(mas);
  expect(muestras()).toHaveLength(120);
  await pulsar(mas);
  expect(muestras()).toHaveLength(130);
  expect(hayMando(mas)).toBe(false);
  await enClase('basicos');
  await enClase('c1');
  expect(muestras()).toHaveLength(60);
});

test('sin almacenamiento valen mientras dure la página, y se dice', async () => {
  await pintando([]);
  base.falla = true;
  await pulsar(t('editor.brushCreate'));
  await pulsar(t('editor.tipSquare'));
  expect(enPantalla()).toContain(t('editor.brushNotKept'));
  expect(muestras()).toEqual([t('editor.tipSquare')]);
});
