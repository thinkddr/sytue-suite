/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las etiquetas de un PDF: adónde va cada elemento, cómo se llama después y qué se le manda al
 * motor, sin perder lo escrito mientras tanto ni cambiar otro elemento por el que se había elegido.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF, type Contenido } from './api';
import type { FuentePdf } from './fuente';
import { Arbol, nodo } from './etiquetasDePrueba';
import {
  bloquesPorPagina,
  conCambios,
  elMismo,
  haciaDonde,
  nombreDeTipo,
  puedeSerAdorno,
  puestoNuevo,
  queDice,
  siguienteSinDescribir,
  tiposPara,
  traducir,
  useAccesibilidad,
  useDe,
  type Accesibilidad,
  type CambiosDeEtiquetas,
  type InformeDeAccesibilidad,
} from './accesibilidad';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const acta = () =>
  new Arbol([
    nodo('Document', [
      nodo('H1', 'Acta'),
      nodo('Sect', [nodo('P', 'uno'), nodo('P', [nodo('Span', 'dos')]), nodo('Figure')]),
      nodo('Table', [
        nodo('TR', [nodo('TH', 'a'), nodo('TH', 'b')]),
        nodo('TR', [nodo('TD', 'c'), nodo('TD', 'd')]),
      ]),
      nodo('Figure', '', { pagina: 1 }),
    ]),
  ]);

describe('subir y bajar', () => {
  test('al lado de su hermano y, si no lo hay, fuera de quien lo lleva', () => {
    const i = acta().informe();
    expect(haciaDonde(i, '0.1.1', -1)).toEqual({ junto: '0.1.0', donde: 'delante' });
    expect(haciaDonde(i, '0.1.1', 1)).toEqual({ junto: '0.1.2', donde: 'detras' });
    expect(haciaDonde(i, '0.1.0', -1)).toEqual({ junto: '0.1', donde: 'delante' });
    expect(haciaDonde(i, '0.1.2', 1)).toEqual({ junto: '0.1', donde: 'detras' });
  });

  test('el documento no se mueve ni se sale de él, y una celda no sale de su fila', () => {
    const i = acta().informe();
    for (const [id, sentido] of [
      ['0', 1],
      ['0.0', -1],
      ['0.3', 1],
      ['0.2.0.0', -1],
      ['0.2.0.1', 1],
      ['0.2.0', -1],
      ['0.2.1', 1],
      ['nada', 1],
    ] as const)
      expect(`${id} ${JSON.stringify(haciaDonde(i, id, sentido))}`).toBe(`${id} null`);
    expect(haciaDonde(i, '0.2.0.0', 1)).toEqual({ junto: '0.2.0.1', donde: 'detras' });
    // Ni lo que lleva una celda sale a la fila; y con dos documentos, cada uno en su sitio.
    const otro = new Arbol([
      nodo('Document', [nodo('Table', [nodo('TR', [nodo('TD', [nodo('P', 'a')])])])]),
      nodo('Document'),
    ]).informe();
    expect(haciaDonde(otro, '0.0.0.0.0', 1)).toBeNull();
    expect(haciaDonde(otro, '0', 1)).toBeNull();
  });

  test('detrás del último que se dice puede haber más, y entonces no se baja', () => {
    const i = { ...new Arbol([nodo('Sect', [nodo('P', [nodo('P', 'a')])])]).informe() };
    expect(haciaDonde(i, '0.0.0', 1)).toEqual({ junto: '0.0', donde: 'detras' });
    expect(haciaDonde({ ...i, recortado: true }, '0.0.0', 1)).toBeNull();
    expect(haciaDonde({ ...i, recortado: true }, '0.0.0', -1)).not.toBeNull();
  });

  test('cada elemento sigue siendo el suyo, se mueva el que se mueva', () => {
    let probados = 0;
    const ids = acta()
      .informe()
      .elementos.map((e) => e.id);
    for (const id of ids)
      for (const sentido of [-1, 1] as const) {
        const arbol = acta();
        const antes = arbol.informe();
        const sitio = haciaDonde(antes, id, sentido);
        if (!sitio) continue;
        const nodos = new Map(ids.map((x) => [x, arbol['sitio'](x).nodo]));
        arbol.aplicar({ elementos: [{ id, ...sitio }] });
        const puesto = puestoNuevo(id, sitio.junto, sitio.donde);
        for (const x of ids) {
          const ahora = arbol['sitio'](traducir(x, id, puesto)).nodo;
          expect(`${id} ${sentido} ${x} ${ahora === nodos.get(x)}`).toBe(
            `${id} ${sentido} ${x} true`,
          );
        }
        probados++;
      }
    expect(probados).toBe(20);
    // Y al quitar uno, los de detrás de él.
    expect(
      ['0.1', '0.3', '0.3.4', '0.2', '1', '0.20'].map((x) => traducir(x, '0.2', null)),
    ).toEqual(['0.1', '0.2', '0.2.4', '0.2', '1', '0.19']);
  });
});

describe('lo que se dice de cada uno', () => {
  test('lo suyo, o lo de los que lleva dentro', () => {
    const { elementos } = acta().informe();
    const dice = (id: string) =>
      queDice(
        elementos,
        elementos.findIndex((e) => e.id === id),
      );
    expect(dice('0.0')).toBe('Acta');
    expect(dice('0.1.1')).toBe('dos');
    expect(dice('0.1')).toBe('uno dos');
    expect(dice('0.2.1')).toBe('c d');
    expect(dice('0.3')).toBe('');
    expect(queDice(elementos, -1)).toBe('');
    const largo = new Arbol([nodo('Sect', [nodo('P', 'x'.repeat(90)), nodo('P', 'y')])]).informe();
    expect(queDice(largo.elementos, 0)).toBe('x'.repeat(90));
  });

  test('su nombre, y los que se le pueden poner', () => {
    expect(nombreDeTipo('Figure', t)).toBe('Imagen');
    expect(nombreDeTipo('Sect', t)).toBe('Sect');
    const de = (id: string) =>
      tiposPara(
        acta()
          .informe()
          .elementos.find((e) => e.id === id)!,
      );
    expect(de('0.2.1.0')).toEqual(['TH', 'TD']);
    expect(de('0.2')).toEqual(['Table']);
    expect(de('0.0')).toContain('Figure');
    expect(de('0.0')).not.toContain('TD');
    expect(de('0.1')[0]).toBe('Sect');
  });

  test('un adorno no puede ser una celda ni un apartado con lo suyo dentro', () => {
    const { elementos } = acta().informe();
    const pueden = elementos.filter((_, i) => puedeSerAdorno(elementos, i)).map((e) => e.id);
    expect(pueden).toEqual([
      '0.0',
      '0.1.0',
      '0.1.1',
      '0.1.1.0',
      '0.1.2',
      '0.2',
      '0.2.0',
      '0.2.1',
      '0.3',
    ]);
    expect(puedeSerAdorno(elementos, -1)).toBe(false);
    // Con un enlace o un campo dentro, el motor se niega: no se ofrece.
    expect(puedeSerAdorno([{ ...elementos[1]!, interactivo: true }], 0)).toBe(false);
  });

  test('en otra lectura, el mismo es el que ocupa lo suyo; el tipo distingue a quien lo lleva', () => {
    const uno = (id: string, tipo: string, y: number) => ({
      id,
      tipo,
      prof: 0,
      pagina: 0,
      caja: [0, y, 10, y] as [number, number, number, number],
    });
    const antes = [uno('0', 'P', 1), uno('0.0', 'Span', 1), uno('1', 'P', 2)];
    const detras = [uno('0', 'P', 3), uno('1', 'P', 1), uno('1.0', 'Span', 1), uno('2', 'P', 2)];
    const ahora = (id: string) => elMismo(id, antes, detras);
    expect(['0', '0.0', '1', '7'].map(ahora)).toEqual(['1', '1.0', '2', undefined]);
    // Con el mismo `id` sigue siendo él aunque sea de otro tipo.
    const cambiado = [uno('0', 'H1', 1), uno('0.0', 'P', 1)];
    expect(elMismo('0', antes, cambiado)).toBe('0');
    expect(elMismo('1', antes, cambiado)).toBeUndefined();
  });

  test('la siguiente imagen sin describir da la vuelta, y la que se acaba de escribir no lo es', () => {
    const i = acta().informe();
    expect(siguienteSinDescribir(i, null)).toBe('0.1.2');
    expect(siguienteSinDescribir(i, '0.1.2')).toBe('0.3');
    expect(siguienteSinDescribir(i, '0.3')).toBe('0.1.2');
    expect(siguienteSinDescribir(i, null, new Map([['0.1.2', 'Un mapa']]))).toBe('0.3');
    expect(siguienteSinDescribir(i, null, new Map([['0.1.2', ' ']]))).toBe('0.1.2');
    expect(siguienteSinDescribir({ ...i, problemas: [] }, null)).toBeNull();
  });
});

test('en la página se ven los de primer nivel, numerados en cada una', () => {
  const arbol = new Arbol([
    nodo('Document', [
      nodo('Sect', [nodo('H1', 'a'), nodo('P', [nodo('Span', 'b')])]),
      nodo('Table', [nodo('TR', [nodo('TD', 'c')]), nodo('TR', [nodo('TD', 'd')], { pagina: 1 })]),
      nodo('P', 'e', { pagina: 1 }),
      nodo('P', 'f', { pagina: -1 }),
      nodo('Div'),
    ]),
  ]);
  const { elementos } = arbol.informe();
  const en = bloquesPorPagina(elementos);
  const los = (p: number) => en.get(p)?.map((b) => `${b.n} ${b.e.id}`);
  expect(los(0)).toEqual(['1 0.0.0', '2 0.0.1', '3 0.1', '4 0.4']);
  // La tabla sigue en la otra página: allí, con lo que ocupa allí.
  expect(los(1)).toEqual(['1 0.1', '2 0.2']);
  expect(en.has(-1)).toBe(false);
  const fila = elementos.find((e) => e.id === '0.1.1')!;
  expect(en.get(1)![0]!.caja).toEqual(fila.caja);
  // Y si allí ocupa más de una cosa, con todas.
  const dos = elementos.map((e) => (e.id === '0.1.1.0' ? { ...e, pagina: 1 } : e));
  const celda = dos.find((e) => e.id === '0.1.1.0')!;
  expect(bloquesPorPagina(dos).get(1)![0]!.caja).toEqual([50, celda.caja[1], 150, fila.caja[3]]);
});

test('lo escrito quita lo que faltaba sin volver a leer, y borrarlo lo pone', () => {
  const i: InformeDeAccesibilidad = {
    ...acta().informe(),
    titulo: '',
    idioma: '',
  };
  i.problemas.push(
    { codigo: 'sinTitulo', pagina: -1 },
    { codigo: 'sinIdioma', pagina: -1 },
    { codigo: 'tituloSaltado', pagina: 0, elemento: '0.0' },
  );
  const faltan = (x: InformeDeAccesibilidad) =>
    x.problemas.map((p) => `${p.codigo} ${p.elemento ?? ''}`.trim()).sort();
  const hecho = conCambios(i, {
    titulo: 'Acta',
    idioma: 'fr',
    elementos: [{ id: '0.1.2', alt: 'Un mapa' }],
  });
  expect(faltan(hecho)).toEqual(['imagenSinAlternativo 0.3', 'tituloSaltado 0.0']);
  expect(hecho).toMatchObject({ titulo: 'Acta', idioma: 'fr' });
  expect(hecho.elementos.find((e) => e.id === '0.1.2')!.alt).toBe('Un mapa');
  const otraVez = { titulo: '', idioma: '', elementos: [{ id: '0.1.2', alt: '' }] };
  expect(faltan(conCambios(hecho, otraVez))).toEqual(faltan(i));
  // Cambiar de tipo no borra lo que decía, y lo que eso arregla se lee.
  const otro = conCambios(hecho, { elementos: [{ id: '0.1.2', tipo: 'Formula' }] });
  expect(otro.elementos.find((e) => e.id === '0.1.2')).toMatchObject({
    tipo: 'Formula',
    alt: 'Un mapa',
  });
  expect(otro.problemas).toEqual(hecho.problemas);
});

/* --- Leer y guardar ------------------------------------------------------ */

let acc: Accesibilidad;
let arbol: Arbol;
let pedido: Record<string, unknown>[] = [];
let lecturas = 0;
/** Lo que hace el motor con lo que se le manda; `false`, que la persona ha dicho que no. */
let alAplicar: () => Promise<boolean> | boolean = () => true;
let alLeer: () => Promise<void> | void = () => undefined;
let contenido = {} as Contenido;
let activa = true;
let pintados = 0;
const host = document.createElement('div');

const fuente = {
  accesibilidad: async () => {
    lecturas++;
    const i = arbol.informe();
    await alLeer();
    return i;
  },
} as unknown as FuentePdf;

const aplicar = async (
  cuerpo: Record<string, unknown>,
  _mensaje: string,
  alFallar: (e: unknown) => void,
): Promise<Contenido | null> => {
  pedido.push(cuerpo);
  try {
    if (!(await alAplicar())) return null;
    if (cuerpo.op === 'etiquetas') arbol.aplicar(cuerpo.datos as CambiosDeEtiquetas);
  } catch (e) {
    alFallar(e);
    return null;
  }
  contenido = {} as Contenido;
  pintar();
  return contenido;
};

function Sonda() {
  const etiquetas = useAccesibilidad({ activa, fuente, clave: '', contenido, aplicar, t });
  useLayoutEffect(() => {
    acc = etiquetas;
  });
  return <Elegido etiquetas={etiquetas} />;
}
function Elegido({ etiquetas }: { etiquetas: Accesibilidad }) {
  const id = useDe(etiquetas, (e) => e.elegido?.id);
  pintados++;
  return <p>{id}</p>;
}
const pintar = () => render(<Sonda />, host);
const quieto = () => act(async () => new Promise((r) => setTimeout(r, 15)));
const hacer = async (que: () => unknown) => {
  await act(async () => {
    await que();
  });
  await quieto();
};
/** Lo que se ha mandado cambiar desde la última vez. */
const mandado = () => pedido.splice(0).map((x) => x.datos ?? x.campos);
const elegido = () => {
  const e = acc.estado().elegido;
  return e && `${e.id} ${e.tipo} ${e.texto ?? ''}`.trim();
};

describe('leerlas y cambiarlas', () => {
  beforeEach(async () => {
    arbol = acta();
    pedido = [];
    lecturas = 0;
    alAplicar = () => true;
    alLeer = () => undefined;
    contenido = {} as Contenido;
    activa = true;
    await act(pintar);
    await quieto();
  });
  afterEach(() => render(null, host));

  test('se leen con el panel puesto, y otra vez si el documento cambia', async () => {
    expect(lecturas).toBe(1);
    expect(acc.estado()).toMatchObject({ leyendo: false, elegido: null });
    const otro = async (con: boolean) => {
      activa = con;
      contenido = {} as Contenido;
      await act(pintar);
      await quieto();
    };
    await otro(true);
    expect(lecturas).toBe(2);
    await otro(false);
    expect(lecturas).toBe(2);
    activa = true;
    await act(pintar);
    await quieto();
    expect(lecturas).toBe(3);
  });

  test('elegir uno no vuelve a pintar a quien no lo mira', async () => {
    const antes = pintados;
    await hacer(() => acc.escribir({ alt: '0.3' }, 'x'));
    expect(pintados).toBe(antes);
    await hacer(() => acc.elegir('0.3'));
    expect(pintados).toBe(antes + 1);
    expect(host.textContent).toBe('0.3');
    // Elegirlo en la página no la mueve.
    const { visita } = acc.estado();
    acc.elegir('0.1', false);
    expect(acc.estado().visita).toBe(visita);
    acc.elegir('0.1');
    expect(acc.estado().visita).toBe(visita + 1);
  });

  test('lo escrito se guarda junto, solo si cambia algo, y sin volver a leer', async () => {
    await hacer(() => acc.guardar());
    acc.escribir('titulo', 'Acta');
    acc.escribir({ alt: '0.1.2' }, '  ');
    await hacer(() => acc.guardar());
    expect(mandado()).toEqual([]);
    expect(acc.estado().hayEscrito).toBe(false);
    acc.escribir('titulo', ' Acta de hoy ');
    acc.escribir('idioma', 'fr');
    acc.escribir({ alt: '0.1.2' }, 'Un mapa ');
    expect(acc.hayCambios()).toBe(true);
    expect(acc.estado().hayEscrito).toBe(true);
    await hacer(() => acc.guardar());
    expect(mandado()).toEqual([
      { titulo: 'Acta de hoy', idioma: 'fr', elementos: [{ id: '0.1.2', alt: 'Un mapa' }] },
    ]);
    expect(lecturas).toBe(1);
    expect(acc.hayCambios()).toBe(false);
    expect(acc.estado().hayEscrito).toBe(false);
    const { informe } = acc.estado();
    expect(informe).toEqual({ ...arbol.informe(), problemas: informe!.problemas });
    expect(informe!.problemas.map((x) => x.elemento)).toEqual(['0.3']);
  });

  test('lo que se escribe mientras se guarda sigue pendiente', async () => {
    let soltar = () => {};
    alAplicar = () => new Promise((r) => (soltar = () => r(true)));
    acc.escribir({ alt: '0.1.2' }, 'Un mapa');
    const uno = acc.guardar();
    await quieto();
    acc.escribir({ alt: '0.1.2' }, 'Un mapa del río');
    acc.escribir({ alt: '0.3' }, 'Una torre');
    await hacer(async () => {
      soltar();
      await uno;
    });
    expect([...acc.escrito().alt]).toEqual([
      ['0.1.2', 'Un mapa del río'],
      ['0.3', 'Una torre'],
    ]);
    expect(acc.estado().hayEscrito).toBe(true);
    alAplicar = () => true;
    await hacer(() => acc.guardar());
    expect(mandado()).toHaveLength(2);
    expect(arbol.informe().elementos.at(-1)!.alt).toBe('Una torre');
  });

  test('la siguiente sin describir guarda la de antes', async () => {
    await hacer(() => acc.siguiente());
    expect(elegido()).toBe('0.1.2 Figure');
    acc.escribir({ alt: '0.1.2' }, 'Un mapa');
    await hacer(() => acc.siguiente());
    expect(elegido()).toBe('0.3 Figure');
    expect(mandado()).toEqual([{ elementos: [{ id: '0.1.2', alt: 'Un mapa' }] }]);
  });

  test('al moverlo, el elegido y lo que se escribe después son los suyos', async () => {
    acc.elegir('0.1.0');
    acc.escribir({ alt: '0.1.2' }, 'Un mapa');
    // Dos veces seguidas: la segunda parte de donde lo dejó la primera.
    void acc.mover(-1);
    void acc.mover(-1);
    void acc.escribir({ alt: '0.3' }, '');
    await quieto();
    await quieto();
    expect(mandado()).toEqual([
      {
        elementos: [
          { id: '0.1.2', alt: 'Un mapa' },
          { id: '0.1.0', junto: '0.1', donde: 'delante' },
        ],
      },
      { elementos: [{ id: '0.1', junto: '0.0', donde: 'delante' }] },
    ]);
    expect(elegido()).toBe('0.0 P uno');
    expect(acc.estado()).toMatchObject({ moviendo: false, leyendo: false });
    expect(lecturas).toBe(3);
    // No se puede más: ni se manda.
    await hacer(() => acc.mover(-1));
    expect(mandado()).toEqual([]);
  });

  test('entre varios que ocupan lo mismo también se sigue al suyo', async () => {
    const vacio = () => nodo('P', '', { y: 0 });
    arbol = new Arbol([nodo('Sect', [vacio(), vacio(), vacio()])]);
    await hacer(() => acc.releer());
    acc.elegir('0.0');
    await hacer(() => acc.mover(1));
    expect(elegido()).toBe('0.1 P');
  });

  test('quitado, se elige el de detrás; con él se va quien se queda sin nada', async () => {
    acc.elegir('0.1.0');
    await hacer(() => acc.quitar());
    expect(mandado()).toEqual([{ elementos: [{ id: '0.1.0', adorno: true }] }]);
    expect(elegido()).toBe('0.1.0 P');
    // El último texto de un párrafo: también se va el párrafo.
    acc.elegir('0.1.0.0');
    await hacer(() => acc.quitar());
    expect(elegido()).toBe('0.1.0 Figure');
    acc.elegir('0.3');
    await hacer(() => acc.quitar());
    expect(elegido()).toBe('0.2.1.1 TD d');
    arbol = acta();
    await hacer(() => acc.releer());
    acc.elegir('0.1.1');
    await hacer(() => acc.quitar());
    expect(elegido()).toBe('0.1.1 Figure');
  });

  test('si el documento cambia por otro lado, el elegido y lo escrito siguen a los suyos', async () => {
    acc.elegir('0.1.2');
    acc.escribir({ alt: '0.1.2' }, 'Un mapa');
    acc.escribir({ alt: '0.3' }, 'Una torre');
    const cambia = async (otro: () => void) => {
      otro();
      contenido = {} as Contenido;
      await act(pintar);
      await quieto();
    };
    await cambia(() => arbol.aplicar({ elementos: [{ id: '0.0', adorno: true }] }));
    expect(elegido()).toBe('0.0.2 Figure');
    expect([...acc.escrito().alt]).toEqual([
      ['0.0.2', 'Un mapa'],
      ['0.2', 'Una torre'],
    ]);
    expect(acc.estado().hayEscrito).toBe(true);
    // Quitados, no se le ponen a otro.
    await cambia(() => arbol.raices[0]!.hijos!.pop());
    await cambia(() => arbol.raices[0]!.hijos!.shift());
    expect(elegido()).toBeNull();
    expect(acc.escrito().alt.size).toBe(0);
    expect(acc.estado().hayEscrito).toBe(false);
    // Y lo que se ha guardado se puede deshacer sin que vuelva.
    acc.escribir('titulo', 'Otro');
    acc.escribir('idioma', 'fr');
    await hacer(() => acc.guardar());
    await cambia(() => arbol.aplicar({ titulo: 'Acta', idioma: 'es' }));
    expect(acc.hayCambios()).toBe(false);
  });

  test('mientras se mueve se dice, y una lectura que llega tarde no pisa a la de después', async () => {
    const esperan: (() => void)[] = [];
    alLeer = () => new Promise((r) => esperan.push(r));
    acc.elegir('0.1.0');
    await hacer(() => acc.cambiarTipo('0.1.0', 'H2'));
    const mueve = acc.mover(-1);
    await quieto();
    expect(acc.estado()).toMatchObject({ moviendo: true, leyendo: true });
    expect(esperan).toHaveLength(2);
    await hacer(async () => {
      esperan[1]!();
      await mueve;
      esperan[0]!();
    });
    expect(elegido()).toBe('0.1 H2 uno');
    expect(acc.estado().informe).toEqual(arbol.informe());
    expect(acc.estado()).toMatchObject({ moviendo: false, leyendo: false });
  });

  test('quien las mira ve lo que cambia mientras se pinta, y deja de mirarlas al irse', async () => {
    let miradas = 0;
    const Dentro = () => {
      useLayoutEffect(() => acc.elegir('0.3'), []);
      return null;
    };
    const Fuera = () => {
      const id = useDe(acc, (e) => (miradas++, e.elegido?.id));
      return (
        <p>
          {id}
          <Dentro />
        </p>
      );
    };
    const otro = document.createElement('div');
    await act(() => render(<Fuera />, otro));
    expect(otro.textContent).toBe('0.3');
    await act(() => render(null, otro));
    miradas = 0;
    acc.elegir('0.1');
    expect(miradas).toBe(0);
  });

  test('cambiar el tipo se ve ya, y se lee lo que arregla', async () => {
    acc.elegir('0.3');
    acc.escribir({ alt: '0.3' }, 'Una torre');
    await hacer(() => acc.cambiarTipo('0.3', 'Formula'));
    expect(mandado()).toEqual([{ elementos: [{ id: '0.3', alt: 'Una torre', tipo: 'Formula' }] }]);
    expect(elegido()).toBe('0.3 Formula');
    expect(lecturas).toBe(2);
    await hacer(() => acc.anunciarTitulo());
    expect(mandado()).toEqual([{ titulo: 'Acta' }]);
  });

  test('si falla, lo escrito se queda; si la persona dice que no, vuelve lo del documento', async () => {
    acc.escribir({ alt: '0.3' }, 'Una torre');
    alAplicar = () => Promise.reject(new Error('sin red'));
    expect(await acc.guardar()).toBe(false);
    expect(acc.escrito().alt.get('0.3')).toBe('Una torre');
    expect(acc.hayCambios()).toBe(true);
    expect(lecturas).toBe(1);
    alAplicar = () => false;
    await hacer(() => acc.guardar());
    expect(acc.hayCambios()).toBe(false);
    expect(acc.estado().hayEscrito).toBe(false);
    // Las que se leyeron ya no son las que hay: se vuelven a leer.
    alAplicar = () => Promise.reject(new ErrorPDF('no está', 'pdf_tag_missing'));
    await hacer(() => acc.cambiarTipo('0.3', 'Formula'));
    expect(lecturas).toBe(2);
    expect(acc.estado().moviendo).toBe(false);
  });

  test('un cambio de otro sitio después de uno que falló se lee', async () => {
    alAplicar = () => Promise.reject(new Error('sin red'));
    await hacer(() => acc.cambiarTipo('0.3', 'Formula'));
    contenido = {} as Contenido;
    await act(pintar);
    await quieto();
    expect(lecturas).toBe(2);
  });

  test('etiquetar empieza de cero', async () => {
    acc.elegir('0.3');
    acc.escribir({ alt: '0.3' }, 'Una torre');
    await hacer(() => acc.etiquetar('fr', true));
    await hacer(() => acc.etiquetar('fr', false));
    expect(mandado()).toEqual([{ idioma: 'fr', rehacer: '1' }, { idioma: 'fr' }]);
    expect(elegido()).toBeNull();
    expect(acc.hayCambios()).toBe(false);
    expect(acc.estado().etiquetando).toBe(false);
  });

  test('no poder leerlas se dice y se repite', async () => {
    alLeer = () => Promise.reject(new Error('sin red'));
    await hacer(() => acc.releer());
    expect(acc.estado().fallo).not.toBe('');
    expect(acc.estado().leyendo).toBe(false);
    alLeer = () => undefined;
    await hacer(() => acc.releer());
    expect(acc.estado().fallo).toBe('');
  });

  test('las cajas de la página se rehacen al volver a leer', async () => {
    acc.ponerCajas(true);
    expect(
      acc
        .estado()
        .bloques!.get(1)!
        .map((b) => b.e.id),
    ).toEqual(['0.3']);
    arbol = new Arbol([nodo('P', 'solo', { pagina: 1 })]);
    await hacer(() => acc.releer());
    expect(
      acc
        .estado()
        .bloques!.get(1)!
        .map((b) => b.e.id),
    ).toEqual(['0']);
    acc.ponerCajas(false);
    expect(acc.estado().bloques).toBeNull();
  });
});
