/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Acciones por lotes: hacerlas con los diálogos de siempre, guardarlas sin contraseñas y pasar
 * por ellas muchos documentos sin que uno que falla pare a los demás.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { DialogosDelEditor } from '@sytue/ui';
import { docsT } from '../i18n';
import { fijarPersona, guardar, leer } from '../editor/recuerdos';
import { Acciones } from './Acciones';
import { guardarAcciones, leerAcciones, TIPOS, type Accion } from './listaDeAcciones';
import { ErrorPDF, type Contenido } from './api';
import type { Encargo, ResultadoDeEncargo } from './encadenar';
import { FuenteContext, type FuentePdf } from './fuente';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let encargos: Encargo[];
let hay: Awaited<ReturnType<FuentePdf['pdfsDe']>>;
let contesta: (e: Encargo) => Partial<ResultadoDeEncargo> | Promise<Partial<ResultadoDeEncargo>>;
let cerrado: number;

beforeEach(() => {
  fijarPersona('ana');
  localStorage.clear();
  encargos = [];
  hay = { rutas: ['/Casos/a.pdf'], omitidos: [] };
  contesta = () => ({});
  cerrado = 0;
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
  localStorage.clear();
  fijarPersona('');
});

function montar(o: { local?: boolean; sinGuardar?: boolean } = {}): void {
  const fuente = {
    local: o.local === true,
    pdfsDe: () => Promise.resolve(hay),
    encadenar: async (e: Encargo) => {
      encargos.push(e);
      const base = { path: e.ruta.replace('.pdf', ` (${e.sufijo}).pdf`), copia: true, numeros: {} };
      return { ...base, ...(await contesta(e)) };
    },
    estadoOCR: () => Promise.reject(new Error('no')),
  } as unknown as FuentePdf;
  act(() =>
    render(
      <FuenteContext.Provider value={fuente}>
        <Acciones
          t={t}
          path="/Casos/a.pdf"
          clave="del abierto"
          contenido={
            {
              paginas: [],
              total: 2,
              permisos: {},
              huella: { Autor: 'Otra' },
            } as unknown as Contenido
          }
          svgs={{}}
          paginaActual={1}
          sinGuardar={o.sinGuardar === true}
          onCerrar={() => void cerrado++}
        />
        <DialogosDelEditor />
      </FuenteContext.Provider>,
      host,
    ),
  );
}
const quieto = () => act(async () => void (await new Promise((r) => setTimeout(r, 5))));
/** El de más arriba con ese texto o ese nombre. */
const boton = (rotulo: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll('button')]
    .filter((b) => (b.getAttribute('aria-label') ?? b.textContent?.trim()) === rotulo)
    .at(-1);
async function pulsar(rotulo: string): Promise<void> {
  const b = boton(rotulo);
  if (!b) throw new Error(`no hay «${rotulo}»`);
  act(() => b.click());
  await quieto();
}
const campo = <T extends HTMLElement = HTMLInputElement>(selector: string): T => {
  const c = [...document.querySelectorAll<T>(selector)].at(-1);
  if (!c) throw new Error(`no hay ${selector}`);
  return c;
};
async function poner(selector: string, valor: string): Promise<void> {
  const c = campo(selector);
  act(() => {
    c.value = valor;
    c.dispatchEvent(new Event(c.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
  await quieto();
}
const cual = (rotulo: Parameters<typeof t>[0]) =>
  String(TIPOS.findIndex((x) => x.rotulo === rotulo));
const informe = () => [...document.querySelectorAll('ul li')].map((x) => x.textContent);
const dicho = () => campo('[role=status]').textContent;
const guardadas = () => leer('pdfAcciones') as Accion[];
const bates: Accion = {
  nombre: 'Expediente',
  pasos: [{ op: 'paginas', campos: { op: 'bates', texto: 'EXP-' } }],
};

test('una acción se hace con los diálogos de las operaciones, y se guarda', async () => {
  montar();
  expect([...campo('select').querySelectorAll('option')].map((o) => o.textContent)).toEqual([
    t('pdf.actions.preset.publish'),
    t('pdf.actions.preset.bates'),
    t('pdf.actions.preset.protect'),
  ]);
  await pulsar(t('pdf.actions.new'));
  expect(boton(t('action.save'))!.disabled).toBe(true);
  await poner('input', 'La mía');
  // Lo que no tiene nada que elegir entra sin preguntar.
  await poner('select', cual('pdf.tools.gray.run'));
  await pulsar(t('action.add'));
  // Lo demás, con el diálogo de su operación, y solo con lo suyo.
  await poner('select', cual('pdf.tools.compress'));
  await pulsar(t('action.add'));
  expect(document.body.textContent).toContain(t('pdf.actions.step.note'));
  expect(document.body.textContent).not.toContain(t('pdf.tools.crop.margins'));
  await poner('select', 'fuerte');
  await pulsar(t('pdf.tools.compress.run'));
  // Si se cancela, no hay paso.
  await poner('select', cual('pdf.op.bates'));
  await pulsar(t('action.add'));
  await pulsar(t('pdf.cancel'));
  await pulsar(`${t('common.moveUp')}: ${t('pdf.tools.compress')}`);
  // Arriba del todo ya no sube: el foco pasa a su «Bajar».
  expect(document.activeElement).toBe(
    boton(`${t('common.moveDown')}: ${t('pdf.tools.compress')}`)!,
  );
  await pulsar(t('action.save'));
  expect(guardadas()).toHaveLength(4);
  expect(guardadas()[3]).toEqual({
    nombre: 'La mía',
    pasos: [{ op: 'comprimir', campos: { nivel: 'fuerte' } }, { op: 'grises' }],
  });
  // Queda elegida la que se acaba de hacer.
  expect([...document.querySelectorAll('ol li')].map((x) => x.textContent)).toEqual([
    t('pdf.tools.compress'),
    t('pdf.tools.gray.run'),
  ]);
});

test('un paso se cambia con lo que tenía ya puesto', async () => {
  guardarAcciones([bates]);
  montar();
  await pulsar(t('action.edit'));
  await pulsar(`${t('action.edit')}: ${t('pdf.op.bates')}: EXP-`);
  const texto = [...document.querySelectorAll<HTMLInputElement>('input')].find(
    (x) => x.value === 'EXP-',
  );
  expect(texto).toBeDefined();
  act(() => {
    texto!.value = 'ACTA-';
    texto!.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await pulsar(t('pdf.apply'));
  act(() => campo('input[type=checkbox]').click());
  await pulsar(t('action.save'));
  expect(guardadas()).toMatchObject([
    { pasos: [{ campos: { op: 'bates', texto: 'ACTA-' }, preguntar: true }] },
  ]);
});

test('comprimir para la web se queda en el paso, y se puede quitar', async () => {
  const pasos = [{ op: 'comprimir', campos: { nivel: 'fuerte', web: '1' } }];
  guardarAcciones([{ nombre: 'Publicar', pasos }]);
  montar();
  await pulsar(t('action.edit'));
  const paso = `${t('action.edit')}: ${t('pdf.tools.compress')}`;
  const enElPaso = () =>
    [...document.querySelectorAll('label')]
      .find((x) => x.textContent === t('pdf.tools.compress.web'))!
      .querySelector('input')!;
  await pulsar(paso);
  expect(enElPaso().checked).toBe(true);
  await pulsar(t('pdf.tools.compress.run'));
  await pulsar(paso);
  act(() => enElPaso().click());
  await pulsar(t('pdf.tools.compress.run'));
  await pulsar(t('action.save'));
  expect(guardadas()[0]!.pasos[0]!.campos).toEqual({ nivel: 'fuerte' });
});

test('cambiar el tamaño de las páginas se queda en el paso, sin el de la primera página', async () => {
  montar();
  await pulsar(t('pdf.actions.new'));
  await poner('input', 'A imprenta');
  await poner('select', cual('pdf.tools.size'));
  await pulsar(t('action.add'));
  const papeles = () => [...document.querySelectorAll('option')];
  expect(papeles().some((o) => o.value === 'medida')).toBe(true);
  expect(papeles().some((o) => o.value === 'primera')).toBe(false);
  const de = (clave: Parameters<typeof t>[0]) =>
    [...document.querySelectorAll('label')]
      .filter((x) => x.textContent?.startsWith(t(clave)))
      .at(-1)!
      .querySelector<HTMLInputElement>('input, select')!;
  const cambiar = async (clave: Parameters<typeof t>[0], valor: string) => {
    act(() => {
      de(clave).value = valor;
      de(clave).dispatchEvent(
        new Event(de(clave).tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }),
      );
    });
    await quieto();
  };
  await cambiar('pdf.poster.paper', 'medida');
  await cambiar('pdf.tools.size.width', '254');
  await cambiar('pdf.tools.size.height', '50.8');
  await cambiar('pdf.tools.size.margin', '12.7');
  await cambiar('layout.orientation', 'vertical');
  await cambiar('pdf.dialog.organizar.pages', '40-60');
  await pulsar(t('pdf.tools.size.run'));
  // Al volver a él sigue puesto, y guardarlo sin tocar nada lo deja igual.
  await pulsar(`${t('action.edit')}: ${t('pdf.tools.size')}`);
  expect(de('pdf.poster.paper').value).toBe('medida');
  expect([de('pdf.tools.size.width').value, de('pdf.tools.size.height').value]).toEqual([
    '254',
    '50.8',
  ]);
  await pulsar(t('pdf.tools.size.run'));
  await pulsar(t('action.save'));
  expect(
    guardadas()
      .at(-1)!
      .pasos.map(({ op, campos }) => ({ op, campos })),
  ).toEqual([
    {
      op: 'tamano',
      campos: {
        papel: '720,144',
        orientacion: 'vertical',
        contenido: 'ajustar',
        margen: '36',
        paginas: '40-60',
      },
    },
  ]);
});

test('preparar para imprenta va con su papel, y el perfil propio viaja en el paso', async () => {
  montar();
  await pulsar(t('pdf.actions.new'));
  await poner('input', 'A imprenta');
  await poner('select', cual('pdf.press.copy.title'));
  await pulsar(t('action.add'));
  const dialogo = () => campo<HTMLElement>('[role=dialog]');
  expect(dialogo().textContent).toContain(t('pdf.actions.step.note'));
  // El título lo pone cada documento.
  expect(dialogo().textContent).not.toContain(t('pdf.meta.field.title'));
  expect(campo('select').value).toBe('suyo');
  expect(dialogo().textContent).toContain(t('pdf.press.paper.each'));
  await pulsar(t('pdf.apply'));
  const paso = `${t('action.edit')}: ${t('pdf.press.copy.title')}`;
  await pulsar(paso);
  const casilla = (clave: Parameters<typeof t>[0]) =>
    [...dialogo().querySelectorAll('label')]
      .find((x) => x.textContent?.includes(t(clave)))!
      .querySelector('input')!;
  expect(casilla('pdf.press.copy.comments').checked).toBe(false);
  await poner('select', 'fogra47');
  act(() => casilla('pdf.press.copy.marks').click());
  act(() => casilla('pdf.press.copy.comments').click());
  act(() => {
    casilla('pdf.press.bleed').value = '3';
    casilla('pdf.press.bleed').dispatchEvent(new Event('input', { bubbles: true }));
  });
  await pulsar(t('pdf.apply'));
  // Como se dejó.
  await pulsar(paso);
  expect(campo('select').value).toBe('fogra47');
  expect(casilla('pdf.press.copy.marks').checked).toBe(true);
  expect(casilla('pdf.press.copy.comments').checked).toBe(true);
  expect(casilla('pdf.press.bleed').value).toBe('3');
  await pulsar(t('pdf.apply'));
  await pulsar(t('action.save'));
  expect(
    guardadas()
      .at(-1)!
      .pasos.map(({ op, campos }) => ({ op, campos })),
  ).toEqual([{ op: 'imprenta', campos: { condicion: 'fogra47', sangre: '3', marcas: '1' } }]);
  // El de un fichero.
  await pulsar(t('action.edit'));
  await pulsar(paso);
  const f = new File(['icc'], 'papel.icc');
  const entrada = campo('[role=dialog] input[type=file]');
  Object.defineProperty(entrada, 'files', { value: [f], configurable: true });
  act(() => void entrada.dispatchEvent(new Event('change', { bubbles: true })));
  await quieto();
  expect(campo('select').value).toBe('otro');
  // El fichero se lee al aplicar, y tarda lo que tarde.
  const aplicar = async () => {
    await pulsar(t('pdf.apply'));
    for (let i = 0; i < 400 && boton(t('pdf.apply')); i++) await quieto();
  };
  await aplicar();
  await pulsar(paso);
  expect(campo('select').value).toBe('otro');
  await aplicar();
  await pulsar(t('action.save'));
  expect(guardadas().at(-1)!.pasos[0]!.campos).toEqual({
    perfil: btoa('icc'),
    sangre: '3',
    marcas: '1',
  });
});

test('duplicar y eliminar, que se pregunta', async () => {
  guardarAcciones([bates]);
  montar();
  await pulsar(t('slides.layout.duplicate'));
  await pulsar(t('action.save'));
  expect(guardadas().map((a) => a.nombre)).toEqual(['Expediente', 'Expediente 2']);
  await pulsar(t('tile.delete'));
  expect(document.body.textContent).toContain(
    t('pdf.actions.delete.confirm', { name: 'Expediente 2' }),
  );
  await pulsar(t('tile.delete'));
  expect(guardadas().map((a) => a.nombre)).toEqual(['Expediente']);
  await pulsar(t('tile.delete'));
  await pulsar(t('tile.delete'));
  // Sin ninguna, tampoco vuelven las de siempre.
  expect(leerAcciones(t)).toEqual([]);
  expect(boton(t('scripts.run'))!.disabled).toBe(true);
});

test('una contraseña no se guarda: se pide al ejecutar', async () => {
  montar();
  await pulsar(t('pdf.actions.new'));
  await poner('input', 'Cerrar');
  await poner('select', cual('pdf.dialog.proteger.title'));
  await pulsar(t('action.add'));
  expect(document.querySelectorAll('input[type=password]')).toHaveLength(0);
  expect(document.body.textContent).toContain(t('pdf.actions.password.later'));
  act(() => campo('[role=dialog]:last-of-type input[type=checkbox]').click()); // un permiso menos
  await pulsar(t('pdf.apply'));
  await pulsar(t('action.save'));
  const { permisos, ...resto } = guardadas().at(-1)!.pasos[0]!.campos!;
  expect(resto).toEqual({});
  expect(String(permisos).split(',').length).toBe(5);

  await pulsar(t('scripts.run'));
  expect(encargos).toHaveLength(0);
  const clave = [...document.querySelectorAll<HTMLInputElement>('input[type=password]')].find(
    (x) => x.required,
  )!;
  act(() => {
    clave.value = 'secreta';
    clave.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await pulsar(t('pdf.apply'));
  expect(encargos).toHaveLength(1);
  expect(encargos[0]!.pasos).toEqual([
    { op: 'proteger', campos: { usuario: 'secreta', dueno: '', permisos } },
  ]);
  expect(JSON.stringify(localStorage)).not.toContain('secreta');
});

test('lo que se pregunta sale una vez por paso, cada uno con lo suyo, y cancelar no hace nada', async () => {
  const pie = { op: 'paginas', campos: { op: 'pie', texto: 'Pie' }, preguntar: true };
  const cabeza = { op: 'paginas', campos: { op: 'encabezado', texto: 'Cabeza' }, preguntar: true };
  guardarAcciones([{ nombre: 'Dos', pasos: [pie, cabeza] }]);
  montar();
  await pulsar(t('scripts.run'));
  const lleva = (texto: string) =>
    [...document.querySelectorAll('input')].some((x) => x.value === texto);
  expect([lleva('Pie'), lleva('Cabeza')]).toEqual([true, false]);
  await pulsar(t('pdf.apply'));
  expect([lleva('Pie'), lleva('Cabeza')]).toEqual([false, true]);
  await pulsar(t('pdf.cancel'));
  expect(encargos).toHaveLength(0);
  expect(boton(t('scripts.run'))).toBeDefined();

  await pulsar(t('scripts.run'));
  await pulsar(t('pdf.apply'));
  await pulsar(t('pdf.apply'));
  expect(encargos[0]!.pasos.map((p) => p.campos?.texto)).toEqual(['Pie', 'Cabeza']);
});

test('de unas propiedades solo van las escritas', async () => {
  guardarAcciones([{ nombre: 'Autoría', pasos: [{ op: 'metadatos', preguntar: true }] }]);
  montar();
  await pulsar(t('scripts.run'));
  await poner('input[name=autor]', 'Ada');
  await pulsar(t('pdf.meta.save'));
  expect(encargos[0]!.pasos).toEqual([{ op: 'metadatos', datos: { autor: 'Ada' } }]);
});

test('sin escribir ninguna propiedad, el paso no cambia nada y la acción sigue', async () => {
  guardarAcciones([{ nombre: 'Autoría', pasos: [{ op: 'metadatos', preguntar: true }] }]);
  montar();
  await pulsar(t('scripts.run'));
  await pulsar(t('pdf.meta.save'));
  expect(encargos[0]!.pasos).toEqual([{ op: 'metadatos', datos: {} }]);
});

test('unas propiedades personalizadas guardadas salen puestas, y una sin valor no se toca', async () => {
  const propias = [
    { nombre: 'Expediente', valor: 'X-14' },
    { nombre: 'Copias', valor: '3' },
  ];
  guardarAcciones([
    {
      nombre: 'Archivo',
      pasos: [{ op: 'metadatos', preguntar: true, datos: { autor: 'Ada', propias } }],
    },
  ]);
  montar();
  await pulsar(t('scripts.run'));
  expect(document.querySelector<HTMLInputElement>('[name="autor"]')!.value).toBe('Ada');
  expect(document.body.textContent).toContain(t('pdf.actions.emptyKeeps'));
  await poner('fieldset input:last-child', ''); // el valor de la última
  await pulsar(t('pdf.meta.save'));
  expect(encargos[0]!.pasos).toEqual([
    { op: 'metadatos', datos: { autor: 'Ada', propias: [propias[0]!] } },
  ]);
});

test('uno que falla no para a los demás, y los números siguen por el último que salió', async () => {
  guardarAcciones([bates]);
  montar();
  await poner('textarea', '/Casos/\n /b.pdf ');
  hay = {
    rutas: ['/Casos/1.pdf', '/Casos/1 (Expediente).pdf', '/Casos/2.pdf', '/Casos/3.pdf', '/b.pdf'],
    omitidos: [{ nombre: '/No/', motivo: 'download_failed' }],
  };
  contesta = ({ ruta }) => {
    if (ruta === '/Casos/2.pdf')
      throw new ErrorPDF('x', 'pdf_invalidates_signatures', 409, { paso: '0' });
    if (ruta === '/Casos/3.pdf') return { copia: false, path: ruta, numeros: { 0: '4' } };
    return { numeros: { 0: ruta === '/b.pdf' ? '9' : '4' }, pdfa: 'perdido' };
  };
  await pulsar(t('scripts.run'));
  // La copia que dejó la otra vez en la carpeta no vuelve a pasar.
  expect(encargos.map((e) => [e.ruta, e.numeros])).toEqual([
    ['/Casos/1.pdf', {}],
    ['/Casos/2.pdf', { 0: '4' }],
    ['/Casos/3.pdf', { 0: '4' }],
    ['/b.pdf', { 0: '4' }],
  ]);
  expect(encargos[0]).toMatchObject({
    clave: 'del abierto',
    sufijo: 'Expediente',
    firmados: false,
  });
  expect(dicho()).toBe(
    t('pdf.actions.done', { ok: 2, same: 1, failed: 2 }) + t('pdf.actions.batesNext', { n: '9' }),
  );
  expect(informe()).toEqual([
    `/No/${t('pdf.error.download')}`,
    `1.pdf → 1 (Expediente).pdf${t('pdf.saved.pdfa.lost')}`,
    `2.pdf${t('pdf.op.bates')}: EXP-: ${t('pdf.error.signed')}`,
    `3.pdf${t('pdf.actions.nothing')}`,
    `b.pdf → b (Expediente).pdf${t('pdf.saved.pdfa.lost')}`,
  ]);
  expect(campo<HTMLAnchorElement>('li a').href).toContain(
    encodeURIComponent('/b (Expediente).pdf'),
  );
  await pulsar(t('mobile.back'));
  expect(boton(t('scripts.run'))).toBeDefined();
});

test('parar espera al que está a medias y cuenta los que faltan', async () => {
  guardarAcciones([bates]);
  montar();
  hay.rutas = ['/1.pdf', '/2.pdf', '/3.pdf'];
  let acabar = () => {};
  contesta = () => new Promise((r) => (acabar = () => r({})));
  await pulsar(t('scripts.run'));
  expect(dicho()).toBe(t('pdf.actions.progress', { n: 1, total: 3, name: '1.pdf' }));
  acabar();
  await quieto();
  expect(dicho()).toBe(t('pdf.actions.progress', { n: 2, total: 3, name: '2.pdf' }));
  await pulsar(t('pdf.autoscroll.stop'));
  expect(cerrado).toBe(0);
  acabar();
  await quieto();
  expect(encargos).toHaveLength(2);
  expect(dicho()).toBe(
    t('pdf.actions.done', { ok: 2, same: 0, failed: 0 }) + t('pdf.actions.stopped', { n: 1 }),
  );
  await pulsar(t('pdf.close'));
  expect(cerrado).toBe(1);
});

test('exportar va siempre el último, y lo que sale no se abre en el visor', async () => {
  contesta = (e) =>
    e.ruta === '/b.pdf'
      ? Promise.reject(new ErrorPDF('x', 'pdf_export_empty', 422, { paso: '1' }))
      : { path: '/Casos/a (Hoja).xlsx' };
  hay = { rutas: ['/Casos/a.pdf', '/b.pdf'], omitidos: [] };
  montar();
  await pulsar(t('pdf.actions.new'));
  await poner('input', 'Hoja');
  await poner('select', cual('pdf.export.title'));
  await pulsar(t('action.add'));
  expect(document.body.textContent).toContain(t('pdf.actions.step.note'));
  // Las páginas son las de uno abierto: aquí salen todas.
  expect(document.body.textContent).not.toContain(t('pdf.dialog.organizar.pages'));
  await poner('select:has(option[value=xlsx])', 'xlsx');
  act(() => campo('input[type=checkbox]').click());
  await pulsar(t('pdf.apply'));
  const excel = `${t('pdf.export.run')}: Excel (.xlsx)`;
  expect(document.body.textContent).toContain(`1. ${excel}`);
  // No hay dos, y los demás se ponen delante.
  const pasos = () => [...document.querySelectorAll('ol li span.flex-1')].map((x) => x.textContent);
  expect(campo('select').textContent).not.toContain(t('pdf.export.title'));
  await pulsar(t('action.add'));
  expect(boton(t('pdf.tools.compress.run'))).toBeDefined();
  await pulsar('Close');
  for (const rotulo of ['pdf.tools.gray.run', 'pdf.dialog.proteger.clean'] as const) {
    await poner('select', cual(rotulo));
    await pulsar(t('action.add'));
  }
  const [grises, limpiar] = [t('pdf.tools.gray.run'), t('pdf.dialog.proteger.clean')];
  expect(pasos()).toEqual([`1. ${grises}`, `2. ${limpiar}`, `3. ${excel}`]);
  const apagados = (mando: 'common.moveUp' | 'common.moveDown') =>
    [grises, limpiar, excel].map((x) => boton(`${t(mando)}: ${x}`)!.disabled);
  expect([apagados('common.moveUp'), apagados('common.moveDown')]).toEqual([
    [true, false, true],
    [false, true, true],
  ]);
  await pulsar(`${t('action.removeItem')}: ${limpiar}`);
  // Al cambiarlo sale con lo que tenía.
  await pulsar(`${t('action.edit')}: ${excel}`);
  expect(campo<HTMLSelectElement>('select:has(option[value=xlsx])').value).toBe('xlsx');
  expect(campo('input[type=checkbox]').checked).toBe(true);
  await pulsar(t('pdf.apply'));
  await pulsar(t('action.save'));
  await pulsar(t('scripts.run'));
  expect(encargos[0]!.pasos).toMatchObject([
    { op: 'grises' },
    {
      op: 'exportar',
      datos: {
        formato: 'xlsx',
        hojas: 'tabla',
        solo_tablas: true,
        nombres: { tabla: 'Tabla', pagina: 'Página {n}', texto: 'Texto' },
      },
    },
  ]);
  expect(informe()).toEqual([
    'a.pdf → a (Hoja).xlsx',
    `b.pdf${excel}: ${t('pdf.export.noTables')}`,
  ]);
  expect(document.querySelector('ul li a')).toBeNull();
});

test('los del equipo van junto al documento abierto, y con la bóveda no se enlazan', async () => {
  guardarAcciones([bates]);
  montar({ local: true });
  hay.rutas = [];
  const f = new File(['%PDF'], 'mio.pdf');
  Object.defineProperty(campo('input[type=file]'), 'files', { value: [f], configurable: true });
  act(() => void campo('input[type=file]').dispatchEvent(new Event('change', { bubbles: true })));
  act(() => campo('input[type=checkbox]').click());
  await pulsar(t('scripts.run'));
  expect(encargos).toMatchObject([{ ruta: '/Casos/mio.pdf', fichero: f, firmados: true }]);
  expect(document.querySelector('li a')).toBeNull();
});

test('no empieza con respuestas sin guardar, sin ningún PDF ni con demasiados', async () => {
  guardarAcciones([bates]);
  montar({ sinGuardar: true });
  await pulsar(t('scripts.run'));
  expect(document.querySelector('[role=alert]')?.textContent).toBe(t('pdf.fill.pending'));
  act(() => render(null, host));

  montar();
  hay.rutas = [];
  await pulsar(t('scripts.run'));
  expect(document.querySelector('[role=alert]')?.textContent).toBe(t('pdf.actions.none'));
  hay.rutas = Array.from({ length: 501 }, (_, i) => `/${i}.pdf`);
  await pulsar(t('scripts.run'));
  expect(document.querySelector('[role=alert]')?.textContent).toBe(
    t('pdf.actions.limit', { max: 500 }),
  );
  expect(encargos).toHaveLength(0);
});

test('lo guardado que no se entiende no sale, y lo que no cabe se dice', () => {
  guardar('pdfAcciones', [bates, null, { nombre: 'x' }, { nombre: 'y', pasos: [{ op: 'raro' }] }]);
  expect(leerAcciones(t)).toEqual([bates]);
  const { localStorage: suyo } = globalThis;
  const lleno = {
    getItem: (k: string) => suyo.getItem(k),
    setItem: () => {
      throw new Error('lleno');
    },
  };
  Object.defineProperty(globalThis, 'localStorage', { value: lleno, configurable: true });
  expect(guardarAcciones([{ ...bates, nombre: 'Otra' }])).toBe(false);
  Object.defineProperty(globalThis, 'localStorage', { value: suyo, configurable: true });
  expect(guardarAcciones([{ ...bates, nombre: 'Otra' }])).toBe(true);
});

test('con la bóveda no se ofrece lo que necesita un servicio', async () => {
  montar({ local: true });
  await pulsar(t('pdf.actions.new'));
  const pasos = [...campo('select').querySelectorAll('option')].map((o) => o.textContent);
  expect(pasos).toContain(t('pdf.tools.scans'));
  expect(pasos).not.toContain(t('pdf.tools.ocr.run'));
  expect(pasos).toContain(t('pdf.batch.exportForm'));
  expect(pasos).toContain(t('pdf.batch.protectCert'));
});

test('exportar datos del formulario va al final, elige formato, se guarda y se ejecuta por lotes', async () => {
  hay.rutas = ['/Casos/alta.pdf', '/Casos/baja.pdf'];
  contesta = (e) => ({
    path: e.ruta.replace('.pdf', ` (${e.sufijo}).csv`),
    convertido: { extension: 'csv', tipo: 'text/csv; charset=utf-8' },
  });
  montar();
  await pulsar(t('pdf.actions.new'));
  await poner('input', 'Datos CSV');
  await poner('select', cual('pdf.batch.exportForm'));
  await pulsar(t('action.add'));
  await poner('select:has(option[value=csv])', 'csv');
  await pulsar(t('pdf.apply'));

  const pasoForm = `${t('pdf.batch.exportForm')}: CSV`;
  expect(document.body.textContent).toContain(`1. ${pasoForm}`);
  // Es paso final: ya no se ofrece otro final, y los pasos normales entran delante.
  expect(campo('select').textContent).not.toContain(t('pdf.batch.exportForm'));
  expect(campo('select').textContent).not.toContain(t('pdf.batch.protectCert'));
  await poner('select', cual('pdf.tools.gray.run'));
  await pulsar(t('action.add'));
  expect([...document.querySelectorAll('ol li span.flex-1')].map((x) => x.textContent)).toEqual([
    `1. ${t('pdf.tools.gray.run')}`,
    `2. ${pasoForm}`,
  ]);

  // Al editarlo recuerda el formato CSV.
  await pulsar(`${t('action.edit')}: ${pasoForm}`);
  expect(campo<HTMLSelectElement>('select:has(option[value=csv])').value).toBe('csv');
  await pulsar(t('pdf.apply'));
  await pulsar(t('action.save'));

  // Se guarda y se vuelve a leer en la lista de acciones.
  const leidas = leerAcciones(t);
  expect(leidas.at(-1)).toEqual({
    nombre: 'Datos CSV',
    pasos: [
      { op: 'grises' },
      { op: 'exportar-formulario', campos: { formato: 'csv', idioma: 'es' }, preguntar: false },
    ],
  });

  await pulsar(t('scripts.run'));
  expect(encargos).toHaveLength(2);
  expect(encargos[0]!.pasos).toMatchObject([
    { op: 'grises' },
    { op: 'exportar-formulario', campos: { formato: 'csv', idioma: 'es' } },
  ]);
});

test('proteger con certificado carga .pem, configura permisos, va al final y se ejecuta sin pedir clave', async () => {
  const pem = '-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----';
  montar();
  await pulsar(t('pdf.actions.new'));
  await poner('input', 'Confidencial');
  await poner('select', cual('pdf.batch.protectCert'));
  await pulsar(t('action.add'));

  // Sin certificado no deja aplicar.
  expect(boton(t('pdf.apply'))!.disabled).toBe(true);
  expect(document.body.textContent).toContain(t('pdf.batch.protectCertHint'));
  expect(document.body.textContent).toContain(t('pdf.batch.protectCertLast'));

  // Cargar un .pem válido desde el selector de ficheros.
  const fileInput = campo<HTMLInputElement>('input[type=file][accept*=".pem"]');
  const certFile = new File([`${pem}\n`], 'destinatario.pem', { type: 'application/x-pem-file' });
  Object.defineProperty(fileInput, 'files', { value: [certFile], configurable: true });
  act(() => void fileInput.dispatchEvent(new Event('change', { bubbles: true })));
  await quieto();
  expect(campo<HTMLTextAreaElement>('textarea').value.trim()).toBe(pem);
  expect(boton(t('pdf.apply'))!.disabled).toBe(false);

  // Desmarcar el permiso «Modificar».
  const labelModificar = [...document.querySelectorAll('fieldset label')].find(
    (l) => l.textContent?.trim() === t('pdf.permission.modificar'),
  )!;
  act(() => labelModificar.querySelector<HTMLInputElement>('input')!.click());
  await quieto();

  await pulsar(t('pdf.apply'));
  // Es paso final: no se puede añadir otro paso final.
  expect(campo('select').textContent).not.toContain(t('pdf.batch.protectCert'));
  await pulsar(t('action.save'));

  const guardada = leerAcciones(t).at(-1)!;
  expect(guardada.nombre).toBe('Confidencial');
  expect(guardada.pasos).toEqual([
    {
      op: 'proteger-certificado',
      campos: {
        certificados: pem,
        permisos: 'imprimir,imprimir-alta,copiar,anotar,rellenar,ensamblar',
      },
    },
  ]);

  // Ejecutar usa los certificados y permisos guardados directamente sin abrir otro diálogo.
  await pulsar(t('scripts.run'));
  expect(encargos).toHaveLength(1);
  expect(encargos[0]!.pasos).toEqual(guardada.pasos);
});
