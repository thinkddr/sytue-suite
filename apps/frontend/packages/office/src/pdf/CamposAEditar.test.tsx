/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cambiar los campos de un formulario en la página: elegirlos, moverlos, borrarlos y lo que
 * se manda al motor al tocar sus propiedades.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { vistaConGuias } from '../../test/guias-de-prueba';
import { docsT } from '../i18n';
import type { Campo, Pagina, SitioDeCampo } from './api';
import { CamposAEditar } from './CamposAEditar';
import type { CambioDeCampo, CampoDuplicado, CampoElegido } from './campos';
import { camposPorPagina } from './CamposEnPagina';
import { VistaContext } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const pagina = { numero: 1, ancho: 200, alto: 300, rotacion: 0, caja: [0, 0, 200, 300] } as Pagina;
const comun = {
  pagina: 0,
  rect: [0, 0, 0, 0] as Campo['rect'],
  obligatorio: false,
  solo_lectura: false,
};
const campos: Campo[] = [
  {
    ...comun,
    nombre: 'nif',
    tipo: 'texto',
    etiqueta: 'NIF',
    max_longitud: 9,
    peine: true,
    sitios: [
      {
        pagina: 0,
        orden: 0,
        rect: [20, 200, 120, 220],
        tamano: 10,
        color: '#112233',
        borde: '#000000',
      },
      { pagina: 0, orden: 3, rect: [20, 20, 120, 40] },
    ],
  },
  {
    ...comun,
    nombre: 'pago',
    tipo: 'opcion',
    sitios: [{ pagina: 0, orden: 1, rect: [20, 150, 34, 164], valor: '0', opcion: 'Tarjeta' }],
  },
  {
    ...comun,
    nombre: 'pais',
    tipo: 'desplegable',
    opciones: ['España', 'Francia'],
    sitios: [{ pagina: 0, orden: 2, rect: [20, 100, 120, 120], fondo: '#ffff00' }],
  },
  { ...comun, nombre: '', tipo: 'texto', sitios: [{ pagina: 0, orden: 4, rect: [1, 1, 9, 9] }] },
  {
    ...comun,
    nombre: 'firma',
    tipo: 'firma',
    sitios: [{ pagina: 0, orden: 5, rect: [130, 1, 190, 9] }],
  },
];
let host: HTMLDivElement;
let elegidos: CampoElegido[] = [];
let duplicados: CampoDuplicado[] = [];
let repetidos: CampoDuplicado[] = [];
let cambios: CambioDeCampo[] = [];
let sale: boolean | Promise<boolean> = true;
let trabajando = false;
let total = 3;
/** Las guías verticales que hay en la página: lo que se arrastra cae en ellas. */
let guias: number[] = [];
/** «Elegir varios» puesto. */
let varios = false;

const pintar = (): void => {
  void act(() => {
    render(
      <VistaContext.Provider value={vistaConGuias(() => guias, { varios })}>
        <CamposAEditar
          pagina={pagina}
          zoom={1}
          campos={camposPorPagina(campos).get(0)!}
          todos={campos}
          total={total}
          locale="es"
          elegidos={elegidos}
          onElegir={(c) => {
            elegidos = c;
          }}
          onDuplicar={(c) => duplicados.push(...c)}
          onRepetir={(c) => repetidos.push(...c)}
          onCambiar={(c) => {
            cambios.push(...c);
            return Promise.resolve(sale);
          }}
          trabajando={trabajando}
          t={t}
        />
      </VistaContext.Provider>,
      host,
    );
  });
};
const el = <T extends Element = HTMLElement>(q: string): T => host.querySelector<T>(q)!;
const campo = (n: string, i = 0) => host.querySelectorAll(`[data-campo-puesto="${n}"]`)[i]!;
const tecla = (e: Element, key: string, mas: KeyboardEventInit = {}): void => {
  act(() => {
    e.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...mas }));
  });
};
const rotulo = (texto: string): HTMLInputElement => {
  const l = [...host.querySelectorAll('label')].find((x) => x.textContent?.trim() === texto);
  if (!l) throw new Error(`no hay «${texto}»`);
  return (l.querySelector('input') ??
    document.getElementById(l.getAttribute('for')!)) as HTMLInputElement;
};
const escribir = (texto: string, valor: string): void => {
  const c = rotulo(texto);
  act(() => {
    c.value = valor;
    c.dispatchEvent(new Event(c.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
};
const marcar = (c: HTMLInputElement): void => {
  act(() => c.click());
};
const aplicar = async (): Promise<void> => {
  await act(async () => {
    el('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    await Promise.resolve();
  });
};
const puntero = (e: Element, tipo: string, x: number, y: number, con = 'mouse'): void => {
  act(() => {
    e.dispatchEvent(
      new PointerEvent(`pointer${tipo}`, {
        bubbles: true,
        cancelable: true,
        pointerId: 1,
        isPrimary: true,
        pointerType: con,
        clientX: x,
        clientY: y,
      }),
    );
  });
};
const agarrar = (nombre: string, dx: number, dy: number, con?: string): void => {
  const r = campo(nombre).querySelector('rect')!;
  puntero(r, 'down', 50, 90, con);
  pintar();
  puntero(r, 'move', 50 + dx, 90 + dy, con);
};
const soltar = (nombre: string): void => puntero(campo(nombre).querySelector('rect')!, 'up', 0, 0);
const abrir = (nombre: string, sitio = 0): void => {
  elegidos = [{ nombre, sitio }];
  pintar();
  tecla(campo(nombre, sitio), 'Enter');
};

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [elegidos, cambios, duplicados, repetidos] = [[], [], [], []];
  [sale, trabajando, guias, varios] = [true, false, [], false];
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

test('lo que se arrastra cae en las guías: entero por sus bordes, y por la esquina de la que se tira', async () => {
  pintar();
  guias = [142];
  agarrar('nif', 20, 0); // de 20 a 120
  await act(async () => soltar('nif'));
  expect(cambios[0]).toMatchObject({ rect: [42, 200, 142, 220] });
  guias = [41, 142];
  puntero(el('[data-tirador="2"]'), 'down', 120, 100);
  puntero(el('[data-tirador="2"]'), 'move', 140, 100);
  await act(async () => puntero(el('[data-tirador="2"]'), 'up', 140, 100));
  expect(cambios[1]).toMatchObject({ rect: [20, 200, 142, 220] });
});

test('se ven todos con su nombre, y se elige uno de los sitios de cada campo', () => {
  pintar();
  expect(host.querySelectorAll('[data-campo-puesto]')).toHaveLength(5);
  expect(campo('pago').textContent).toContain('pago');
  expect(el('[role="toolbar"]')).toBeNull();
  tecla(campo('nif', 1), 'Enter');
  expect(elegidos).toEqual([{ nombre: 'nif', sitio: 1 }]);
  pintar();
  expect(campo('nif', 1).getAttribute('aria-pressed')).toBe('true');
  expect(campo('nif', 0).getAttribute('aria-pressed')).toBe('false');
  expect(host.querySelectorAll('[data-tirador]')).toHaveLength(4);
  tecla(campo('nif', 1), 'Escape');
  expect(elegidos).toEqual([]);
});

test('con las flechas se mueve, con Ctrl se estira y con Supr se quita ese sitio', () => {
  elegidos = [{ nombre: 'nif', sitio: 1 }];
  pintar();
  tecla(campo('nif', 1), 'ArrowRight', { shiftKey: true });
  tecla(campo('nif', 1), 'ArrowUp');
  act(() => render(null, host)); // al irse se guarda lo que falta
  expect(cambios).toEqual([{ nombre: 'nif', sitio: 1, rect: [30, 21, 130, 41] }]);
  cambios = [];
  elegidos = [{ nombre: 'pago', sitio: 0 }];
  pintar();
  tecla(campo('pago'), 'ArrowRight', { ctrlKey: true, shiftKey: true });
  act(() => render(null, host));
  expect(cambios).toEqual([{ nombre: 'pago', sitio: 0, rect: [20, 150, 44, 164] }]);
  cambios = [];
  pintar();
  tecla(campo('pago'), 'Delete');
  expect(cambios).toEqual([{ nombre: 'pago', sitio: 0, borrar: true }]);
});

test('de las propiedades se manda solo lo que se toca', async () => {
  abrir('nif');
  expect(rotulo('Nombre').value).toBe('nif');
  expect(rotulo('Tamaño de fuente').value).toBe('10');
  expect(el<HTMLButtonElement>('[type="submit"]').disabled).toBe(true);
  escribir('Nombre', 'NIF del titular');
  marcar(rotulo('Obligatorio'));
  escribir('Tamaño de fuente', '');
  await aplicar();
  expect(cambios).toEqual([
    { nombre: 'nif', sitio: 0, nuevo_nombre: 'NIF del titular', obligatorio: true, tamano: 0 },
  ]);
  expect(host.querySelector('form')).toBeNull();
});

test('si no se guarda, lo escrito sigue ahí', async () => {
  sale = false;
  abrir('nif');
  escribir('Texto de ayuda', 'Con letra');
  await aplicar();
  expect(rotulo('Texto de ayuda').value).toBe('Con letra');
  tecla(el('form'), 'Escape');
  expect(host.querySelector('form')).toBeNull();
  expect(elegidos).toHaveLength(1);
});

test('una casilla por letra pide un máximo, y no va con varias líneas', async () => {
  abrir('nif');
  const peine = () => rotulo('Una casilla por letra');
  expect([peine().checked, peine().disabled]).toEqual([true, false]);
  marcar(rotulo('Varias líneas'));
  expect(peine().checked).toBe(false);
  marcar(peine());
  expect(rotulo('Varias líneas').checked).toBe(false);
  escribir('Máximo de letras', '');
  expect([peine().checked, peine().disabled]).toEqual([false, true]);
  await aplicar();
  expect(cambios).toEqual([{ nombre: 'nif', sitio: 0, max_longitud: 0, peine: false }]);
});

test('las opciones de un desplegable, y sin fondo', async () => {
  abrir('pais');
  expect(() => rotulo('Varias líneas')).toThrow();
  escribir('Opciones, una por línea', 'Francia\n\n  Italia \n');
  const ninguno = [...host.querySelectorAll('label')].filter((l) => l.textContent === 'Ninguno');
  marcar(ninguno[0]!.querySelector('input')!);
  escribir('Alineación', '2');
  await aplicar();
  expect(cambios).toEqual([
    { nombre: 'pais', sitio: 0, opciones: ['Francia', 'Italia'], alineacion: 2, fondo: '' },
  ]);
});

test('cada clase de campo enseña lo suyo', () => {
  abrir('pago');
  expect(rotulo('Valor de esta opción').value).toBe('Tarjeta');
  expect(() => rotulo('Tamaño de fuente')).toThrow();
  act(() => render(null, host));
  // Una firma se ve como lo que se firme en ella.
  abrir('firma');
  expect(() => rotulo('Color de relleno')).toThrow();
  expect(rotulo('Obligatorio').checked).toBe(false);
});

test('el ratón lo coge a la primera y lo deja donde se suelta', async () => {
  pintar();
  agarrar('nif', 10, 5);
  expect(elegidos).toEqual([{ nombre: 'nif', sitio: 0 }]);
  let guardar!: (ok: boolean) => void;
  sale = new Promise<boolean>((ok) => {
    guardar = ok;
  });
  soltar('nif');
  expect(cambios).toEqual([{ nombre: 'nif', sitio: 0, rect: [30, 195, 130, 215] }]);
  // Hasta que se guarda se ve donde se soltó.
  const x = () => campo('nif').querySelector('rect')!.getAttribute('x');
  expect(x()).toBe('30');
  await act(async () => {
    guardar(true);
    await sale;
  });
  expect(x()).toBe('20');
  // Un clic que tiembla un punto no lo mueve.
  agarrar('nif', 1, -1);
  soltar('nif');
  expect(cambios).toHaveLength(1);
});

test('el dedo primero lo elige, y mientras se guarda no se mueve ni se borra', () => {
  pintar();
  agarrar('nif', 10, 5, 'touch');
  soltar('nif');
  expect([elegidos[0]?.nombre, cambios.length]).toEqual(['nif', 0]);
  agarrar('nif', 10, 5, 'touch');
  soltar('nif');
  expect(cambios).toHaveLength(1);
  trabajando = true;
  pintar();
  agarrar('nif', 10, 5);
  soltar('nif');
  tecla(campo('nif'), 'Delete');
  expect(cambios).toHaveLength(1);
  expect(host.querySelector('[data-tirador]')).toBeNull();
});

test('Supr sin elegirlo no lo borra, y las teclas que usa no llegan a la hoja', () => {
  pintar();
  tecla(campo('nif'), 'Delete');
  expect(cambios).toHaveLength(0);
  const llegan: string[] = [];
  host.addEventListener('keydown', (e) => llegan.push(e.key));
  elegidos = [{ nombre: 'nif', sitio: 0 }];
  pintar();
  expect(document.activeElement).toBe(campo('nif'));
  for (const k of ['ArrowDown', 'PageDown']) tecla(campo('nif'), k);
  expect(llegan).toEqual(['PageDown']);
});

test('sus opciones van encima si caben; sus propiedades, siempre debajo', () => {
  const barra = () => el('[data-opciones-en-pagina]').parentElement!;
  const lado = () => barra().style.transform;
  elegidos = [{ nombre: 'pais', sitio: 0 }];
  pintar();
  expect(lado()).toContain('-100%');
  // El hueco que la pone junto a su caja encoge si no cabe a la derecha.
  expect((barra().firstElementChild as HTMLElement).style.flexShrink).toBe('1');
  act(() => {
    campo('pais').dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
  });
  expect(host.querySelector('form')).not.toBeNull();
  expect(lado()).not.toContain('-100%');
  expect(document.activeElement).toBe(rotulo('Nombre'));
  // Al soltarlo se cierran: el siguiente que se elija empieza por sus opciones.
  elegidos = [];
  pintar();
  elegidos = [{ nombre: 'arriba', sitio: 0 }];
  campos.push({
    ...comun,
    nombre: 'arriba',
    tipo: 'texto',
    sitios: [{ pagina: 0, orden: 6, rect: [20, 270, 120, 290] }],
  });
  pintar();
  campos.pop();
  expect(host.querySelector('form')).toBeNull();
  expect(lado()).not.toContain('-100%');
});

test('quitar un color y volver a ponerlo deja el que había', () => {
  abrir('pais');
  const ninguno = [...host.querySelectorAll('label')].filter((l) => l.textContent === 'Ninguno');
  const sinFondo = ninguno[0]!.querySelector('input')!;
  marcar(sinFondo);
  expect(rotulo('Color de relleno').value).toBe('#ffffff');
  marcar(sinFondo);
  expect(rotulo('Color de relleno').value).toBe('#ffff00');
  expect(el<HTMLButtonElement>('[type="submit"]').disabled).toBe(true);
});

const opcionesDe = (texto: string) =>
  [...rotulo(texto).querySelectorAll('option')].map((o) => o.textContent);

test('un formato de número se pone a la manera del idioma y se cambia por partes', async () => {
  abrir('nif');
  expect(opcionesDe('Formato')).not.toContain('Un guion del documento');
  escribir('Formato', 'numero');
  expect(rotulo('Decimales').value).toBe('2');
  expect(rotulo('Separadores').value).toBe('2');
  expect(rotulo('La moneda, delante').disabled).toBe(true);
  escribir('Decimales', '0');
  escribir('Moneda', ' €');
  marcar(rotulo('La moneda, delante'));
  marcar(rotulo('Negativos entre paréntesis'));
  await aplicar();
  expect(cambios).toEqual([
    {
      nombre: 'nif',
      sitio: 0,
      formato: {
        clase: 'numero',
        decimales: 0,
        separadores: 2,
        moneda: ' €',
        moneda_delante: true,
        negativos: 2,
      },
    },
  ]);
});

test('una fecha, una hora y una máscara llevan su patrón', async () => {
  abrir('nif');
  escribir('Formato', 'fecha');
  expect(rotulo('Patrón').value).toBe('dd/mm/yyyy');
  escribir('Patrón', 'yyyy-mm-dd');
  escribir('Formato', 'hora');
  expect(opcionesDe('Patrón')).toEqual(['HH:MM', 'h:MM tt', 'HH:MM:ss', 'h:MM:ss tt']);
  escribir('Formato', 'especial');
  escribir('Patrón', '99999999A');
  await aplicar();
  expect(cambios[0]!.formato).toEqual({ clase: 'especial', patron: '99999999A' });
  // Volver al que tenía es no tocarlo.
  cambios = [];
  abrir('nif');
  escribir('Formato', 'numero');
  escribir('Formato', '');
  expect(el<HTMLButtonElement>('[type="submit"]').disabled).toBe(true);
});

test('un guion del documento se dice, y no se manda si no se cambia', async () => {
  const nif = campos[0]!;
  campos[0] = { ...nif, formato_puesto: { clase: 'propio' }, cuenta: { operacion: 'propio' } };
  abrir('nif');
  expect(rotulo('Formato').value).toBe('propio');
  expect(rotulo('Cálculo').value).toBe('propio');
  expect(host.textContent).toContain('Si eliges otra cosa, se pierde.');
  marcar(rotulo('Obligatorio'));
  await aplicar();
  expect(cambios).toEqual([{ nombre: 'nif', sitio: 0, obligatorio: true }]);
  campos[0] = nif;
});

test('una cuenta con otros campos: sin ninguno no se guarda', async () => {
  abrir('nif');
  escribir('Cálculo', 'suma');
  expect(el<HTMLButtonElement>('[type="submit"]').disabled).toBe(true);
  // Ni él mismo, ni la firma, ni el que no tiene nombre.
  const suyos = [...host.querySelectorAll('fieldset label')].map((l) => l.textContent);
  expect(suyos).toEqual(['pago', 'pais']);
  marcar(rotulo('pais'));
  marcar(rotulo('pago'));
  escribir('Cálculo', 'media');
  await aplicar();
  expect(cambios).toEqual([
    { nombre: 'nif', sitio: 0, cuenta: { operacion: 'media', campos: ['pago', 'pais'] } },
  ]);
});

/** Las propiedades de un campo que no está entre los de siempre. */
const abrirOtro = (c: Partial<Campo>, s: Partial<SitioDeCampo> = {}): void => {
  const sitio = { pagina: 0, orden: 9, rect: [20, 250, 120, 270], ...s } as SitioDeCampo;
  campos.push({ ...comun, tipo: 'texto', nombre: 'otro', sitios: [sitio], ...c });
  abrir('otro');
  campos.pop();
};

test('un código de barras: cuál es, qué lleva y nada de escribir en él', async () => {
  const codigo = { clase: 'qr', nivel: 1, campos: ['nif'], aviso: 'pequeno' } as const;
  const otro = { solo_lectura: true, calculado: true, codigo: { ...codigo, campos: ['nif'] } };
  abrirOtro(otro);
  expect([...host.querySelectorAll('form label')].map((l) => l.textContent)).toEqual([
    'Nombre',
    'Texto de ayuda',
    'Tipo',
    'Corrección de errores',
    'Contenido',
    'nif',
    'pago',
    'pais',
    'Con los nombres de los campos',
    'Color de relleno',
    'Ninguno',
    'Color del borde',
    'Ninguno',
  ]);
  expect(host.textContent).toContain(t('pdf.code.small'));
  expect(rotulo('Corrección de errores').value).toBe('1');
  marcar(rotulo('nif'));
  expect(el<HTMLButtonElement>('[type="submit"]').disabled).toBe(true); // no puede ir vacío
  marcar(rotulo('pais'));
  marcar(rotulo('Con los nombres de los campos'));
  escribir('Tipo', 'pdf417');
  expect(rotulo('Corrección de errores').value).toBe('4');
  await aplicar();
  expect(cambios).toMatchObject([
    {
      nombre: 'otro',
      sitio: 0,
      codigo: { clase: 'pdf417', nivel: 4, campos: ['pais'], sin_nombres: true },
    },
  ]);

  cambios = [];
  abrirOtro(otro);
  escribir('Contenido', 'texto');
  escribir('Texto', 'hola');
  escribir('Tipo', 'datamatrix');
  expect(host.textContent).not.toContain('Corrección de errores');
  await aplicar();
  expect(cambios[0]!.codigo).toEqual({ clase: 'datamatrix', nivel: 0, texto: 'hola' });

  // El que calcula otro programa se dice y se puede cambiar de clase sin perderlo.
  cambios = [];
  abrirOtro({ solo_lectura: true, codigo: { clase: 'pdf417', nivel: 4, ajeno: true } });
  expect(rotulo('Contenido').value).toBe('ajeno');
  expect(host.textContent).toContain(t('pdf.field.custom.note'));
  escribir('Tipo', 'qr');
  await aplicar();
  expect(cambios[0]!.codigo).toEqual({ clase: 'qr', nivel: 1, ajeno: true });
});

test('el valor por defecto, como se escribe en cada campo', async () => {
  abrirOtro({ por_defecto: 'Ana' });
  expect(rotulo('Valor por defecto').value).toBe('Ana');
  escribir('Valor por defecto', '');
  await aplicar();
  expect(cambios.pop()).toEqual({ nombre: 'otro', sitio: 0, por_defecto: '' });

  abrirOtro({ tipo: 'desplegable', opciones: ['a', 'b'], por_defecto: 'b' });
  expect(rotulo('Valor por defecto').value).toBe('b');
  expect(opcionesDe('Valor por defecto')).toEqual(['—', 'a', 'b']);
  escribir('Opciones, una por línea', 'a\nc');
  escribir('Valor por defecto', 'c');
  await aplicar();
  expect(cambios.pop()).toMatchObject({ opciones: ['a', 'c'], por_defecto: 'c' });

  abrirOtro({ tipo: 'desplegable', editable: true, opciones: ['a'] });
  expect(rotulo('Valor por defecto').tagName).toBe('TEXTAREA');
  tecla(el('form'), 'Escape');

  abrirOtro({ tipo: 'lista', multiple: true, opciones: ['a', 'b', 'c'], por_defecto: 'a' });
  const lista = rotulo('Valor por defecto') as unknown as HTMLSelectElement;
  act(() => {
    lista.options[2]!.selected = true;
    lista.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await aplicar();
  expect(cambios.pop()!.por_defecto).toBe('a\nc');

  abrir('firma');
  expect(() => rotulo('Valor por defecto')).toThrow();
});

test('una casilla o una opción, marcada de entrada o no', async () => {
  abrir('pago');
  const marcada = () => rotulo('Marcada por defecto');
  expect(marcada().checked).toBe(false);
  marcar(marcada());
  await aplicar();
  expect(cambios.pop()).toEqual({ nombre: 'pago', sitio: 0, por_defecto: '0' });
  abrirOtro({ tipo: 'opcion', por_defecto: 'M' }, { valor: '0', opcion: 'M' });
  expect(marcada().checked).toBe(true);
  marcar(marcada());
  await aplicar();
  expect(cambios.pop()!.por_defecto).toBe('');
});

test('un botón: su texto y lo que hace al pulsarlo', async () => {
  abrirOtro({ tipo: 'boton' }, { rotulo: 'Vale' });
  expect(() => rotulo('Valor por defecto')).toThrow();
  expect(opcionesDe('Al pulsarlo')).not.toContain('Otra cosa');
  escribir('Texto del botón', 'Borrar todo');
  escribir('Al pulsarlo', 'restablecer');
  await aplicar();
  expect(cambios.pop()).toEqual({
    nombre: 'otro',
    sitio: 0,
    rotulo: 'Borrar todo',
    accion: { hace: 'restablecer', destino: 0 },
  });
  abrirOtro({ tipo: 'boton' }, { accion: { hace: 'pagina', destino: 1 } });
  // Enseña una imagen: su texto no se vería.
  expect(() => rotulo('Texto del botón')).toThrow();
  const pagina = rotulo('Página');
  expect([pagina.value, pagina.min, pagina.max, pagina.required]).toEqual(['2', '1', '3', true]);
  escribir('Página', '3');
  await aplicar();
  expect(cambios.pop()!.accion).toEqual({ hace: 'pagina', destino: 2 });
  abrirOtro({ tipo: 'boton' }, { accion: { hace: 'otra', destino: 0 } });
  expect(host.textContent).toContain('Si eliges otra acción, se pierde.');
  escribir('Al pulsarlo', 'web');
  expect(rotulo('Dirección (URL)').required).toBe(true);
  escribir('Dirección (URL)', 'ana@example.org');
  await aplicar();
  expect(cambios.pop()!.accion).toEqual({ hace: 'web', url: 'ana@example.org', destino: 0 });
});

test('un botón que muestra y oculta campos, o que pide algo al lector', async () => {
  const marcas = (cual: 0 | 1) =>
    [...document.querySelectorAll('form fieldset')][cual]!.querySelectorAll<HTMLInputElement>(
      'input',
    );
  const nombres = [...new Set(campos.map((c) => c.nombre))];
  abrirOtro({ tipo: 'boton' });
  escribir('Al pulsarlo', 'ocultar');
  // Sin ningún campo no hace nada: no se guarda.
  expect(boton('Aplicar').disabled).toBe(true);
  expect(marcas(0)).toHaveLength(marcas(1).length);
  marcar(marcas(0)[0]!);
  marcar(marcas(0)[1]!);
  marcar(marcas(1)[0]!);
  // El que se marca en una lista se quita de la otra.
  expect([marcas(0)[0]!.checked, marcas(0)[1]!.checked, marcas(1)[0]!.checked]).toEqual([
    false,
    true,
    true,
  ]);
  await aplicar();
  expect(cambios.pop()!.accion).toEqual({
    hace: 'ocultar',
    destino: 0,
    muestra: [nombres[1]!],
    oculta: [nombres[0]!],
  });
  abrirOtro({ tipo: 'boton' });
  expect(opcionesDe('Al pulsarlo')).toEqual(
    expect.arrayContaining(['Página siguiente', 'Página anterior', 'Primera página']),
  );
  expect(opcionesDe('Al pulsarlo')).toEqual(expect.arrayContaining(['Última página', 'Imprimir']));
  escribir('Al pulsarlo', 'imprimir');
  await aplicar();
  expect(cambios.pop()!.accion).toEqual({ hace: 'imprimir', destino: 0 });
  abrirOtro({ tipo: 'boton' });
  escribir('Al pulsarlo', 'imagen');
  await aplicar();
  expect(cambios.pop()!.accion).toEqual({ hace: 'imagen', destino: 0 });
});

const conMayus = (nombre: string, sitio = 0): void => {
  tecla(campo(nombre, sitio), 'Enter', { shiftKey: true });
  pintar();
};
const boton = (texto: string) =>
  [...document.querySelectorAll('button')].find((b) => b.textContent === texto)!;
const hayBoton = (texto: string): boolean => Boolean(boton(texto));

test('con Mayús se eligen varios, que se mueven y se borran juntos', async () => {
  pintar();
  conMayus('nif', 0);
  conMayus('pago');
  conMayus('nif', 1);
  expect(elegidos.map((e) => [e.nombre, e.sitio])).toEqual([
    ['nif', 0],
    ['pago', 0],
    ['nif', 1],
  ]);
  // Varios no se estiran.
  expect(host.querySelector('[data-tirador]')).toBeNull();
  tecla(campo('nif', 1), 'ArrowRight', { ctrlKey: true });
  tecla(campo('nif', 1), 'ArrowUp', { shiftKey: true });
  // El de más abajo llega al borde, y los demás no lo adelantan.
  tecla(campo('nif', 1), 'ArrowDown', { shiftKey: true });
  tecla(campo('nif', 1), 'ArrowDown', { shiftKey: true });
  tecla(campo('nif', 1), 'ArrowDown', { shiftKey: true });
  tecla(campo('nif', 1), 'ArrowDown', { shiftKey: true });
  const y = (n: string, i = 0) => campo(n, i).querySelector('rect')!.getAttribute('y');
  expect([y('nif'), y('pago'), y('nif', 1)]).toEqual(['100', '156', '280']);
  // Pulsar otro mientras tanto guarda, y no cambia lo elegido.
  tecla(campo('pais'), 'Enter');
  expect(elegidos).toHaveLength(3);
  expect(cambios).toEqual([
    { nombre: 'nif', sitio: 0, rect: [21, 180, 121, 200] },
    { nombre: 'pago', sitio: 0, rect: [21, 130, 35, 144] },
    { nombre: 'nif', sitio: 1, rect: [21, 0, 121, 20] },
  ]);
  await act(async () => {
    await sale;
  });
  cambios = [];
  tecla(campo('pago'), 'Delete');
  // De atrás adelante, que al quitar un sitio los demás cambian de número.
  expect(cambios.map((c) => [c.nombre, c.sitio, c.borrar])).toEqual([
    ['nif', 1, true],
    ['nif', 0, true],
    ['pago', 0, true],
  ]);
  conMayus('nif', 0);
  expect(elegidos).toHaveLength(2);
  tecla(campo('pago'), 'Enter', { shiftKey: true });
  pintar();
  tecla(campo('nif', 1), 'Enter', { shiftKey: true });
  expect(elegidos).toEqual([]);
});

test('con el ratón: Mayús suma, y arrastrar uno de los elegidos se los lleva a todos', () => {
  pintar();
  const pulsar = (nombre: string, shiftKey: boolean): void => {
    act(() => {
      campo(nombre)
        .querySelector('rect')!
        .dispatchEvent(
          new PointerEvent('pointerdown', {
            bubbles: true,
            pointerId: 1,
            isPrimary: true,
            shiftKey,
          }),
        );
    });
    pintar();
  };
  pulsar('nif', false);
  soltar('nif');
  pulsar('pais', true);
  soltar('pais');
  expect(elegidos.map((e) => e.nombre)).toEqual(['nif', 'pais']);
  agarrar('nif', 10, 5);
  soltar('nif');
  expect(document.activeElement).toBe(campo('nif'));
  expect(cambios.map((c) => [c.nombre, c.rect])).toEqual([
    ['nif', [30, 195, 130, 215]],
    ['pais', [30, 95, 130, 115]],
  ]);
  // Con Mayús, el que ya lo estaba se quita, y el temblor del clic no mueve a los demás.
  cambios = [];
  pulsar('nif', true);
  puntero(campo('nif').querySelector('rect')!, 'move', 60, 60);
  soltar('nif');
  expect([elegidos.map((e) => e.nombre), cambios]).toEqual([['pais'], []]);
  // Sin Mayús, solo el que se pulsa.
  pulsar('pago', false);
  expect(elegidos.map((e) => e.nombre)).toEqual(['pago']);
});

test('los de otra página no se mezclan con los de esta', () => {
  elegidos = [{ nombre: 'lejos', sitio: 0 }];
  pintar();
  expect(host.querySelector('[role="toolbar"]')).toBeNull();
  conMayus('nif');
  expect(elegidos).toEqual([{ nombre: 'nif', sitio: 0 }]);
});

test('lo que varios tienen en común se cambia en todos', async () => {
  pintar();
  conMayus('nif', 0);
  conMayus('pais');
  tecla(campo('pais'), 'Enter');
  expect(() => rotulo('Nombre')).toThrow();
  expect(rotulo('Tamaño de fuente').placeholder).toBe('—');
  marcar(rotulo('Obligatorio'));
  escribir('Tamaño de fuente', '12');
  await aplicar();
  expect(cambios).toEqual([
    { nombre: 'nif', sitio: 0, obligatorio: true, tamano: 12 },
    { nombre: 'pais', sitio: 0, obligatorio: true, tamano: 12 },
  ]);
});

test('alinear, igualar y repartir', async () => {
  pintar();
  conMayus('pago');
  // Uno solo se centra en la página, y nada más.
  act(() => boton('Alinear').click());
  expect(boton('Alinear a la derecha').disabled).toBe(true);
  expect(boton('Centrar en la página a lo alto').disabled).toBe(false);
  act(() => boton('Alinear').click());
  conMayus('nif');
  act(() => boton('Alinear').click());
  expect(boton('Distribuir verticalmente').disabled).toBe(true); // con dos no hay nada en medio
  expect(document.querySelectorAll('[role="separator"]')).toHaveLength(3); // entre los cuatro grupos
  act(() => boton('Alinear a la derecha').click());
  expect(cambios.map((c) => c.rect)).toEqual([
    [106, 150, 120, 164],
    [20, 200, 120, 220],
  ]);
  await act(async () => {
    await sale;
  });
  expect(document.querySelectorAll('[role="menu"]')).toHaveLength(0);
  // El botón se inhabilita mientras se guarda; después, el teclado vuelve a ellos.
  trabajando = true;
  pintar();
  expect(boton('Alinear').disabled).toBe(true);
  // HappyDOM no suelta el foco al inhabilitar un botón (ni hace caso a `.blur()` ya inhabilitado).
  document.body.focus();
  trabajando = false;
  pintar();
  expect(document.activeElement?.getAttribute('aria-pressed')).toBe('true');
});

test('duplicar y repetir, cada campo con los sitios elegidos', () => {
  pintar();
  conMayus('nif', 1);
  conMayus('pais');
  conMayus('nif', 0);
  act(() => boton('Duplicar').click());
  act(() => boton('Repetir en otras páginas').click());
  const quiero = [
    { nombre: 'nif', sitios: [1, 0] },
    { nombre: 'pais', sitios: [0] },
  ];
  expect([duplicados, repetidos]).toEqual([quiero, quiero]);
  total = 1;
  pintar();
  expect(hayBoton('Repetir en otras páginas')).toBe(false);
  total = 3;
  conMayus('firma');
  expect(hayBoton('Repetir en otras páginas')).toBe(false);
  expect(hayBoton('Duplicar')).toBe(true);
});

test('con «Elegir varios», cada toque suma o quita, y no abre las propiedades', async () => {
  varios = true;
  elegidos = [{ nombre: 'nif', sitio: 0 }];
  pintar();
  const tocar = (nombre: string) => {
    const r = campo(nombre).querySelector('rect')!;
    puntero(r, 'down', 50, 90, 'touch');
    puntero(r, 'up', 50, 90, 'touch');
    act(() => void r.dispatchEvent(new MouseEvent('click', { bubbles: true })));
    pintar();
  };
  const cuales = () => elegidos.map((c) => c.nombre);
  tocar('pais');
  expect(cuales()).toEqual(['nif', 'pais']);
  agarrar('pago', 0, 40, 'touch'); // desplazando el documento
  soltar('pago');
  expect([cuales(), cambios.length]).toEqual([['nif', 'pais'], 0]);
  tocar('nif');
  expect(cuales()).toEqual(['pais']);
  tecla(campo('pais'), 'Enter');
  expect(cuales()).toEqual([]);
  expect(el('form')).toBeNull();
  // Los elegidos se siguen moviendo.
  elegidos = [{ nombre: 'pais', sitio: 0 }];
  pintar();
  agarrar('pais', 10, 0, 'touch');
  await act(async () => soltar('pais'));
  expect(cambios).toHaveLength(1);
});
