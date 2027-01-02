/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se manda al motor al escribir en un texto de la página, moverlo o cambiarle la letra,
 * y que lo escrito no se pierda por el camino.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, describe, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import type { Contenido, Pagina } from './api';
import type { FuentePdf } from './fuente';
import {
  conCambio,
  esDeTodo,
  espaciadoDe,
  letraComun,
  letrasDe,
  limpio,
  losNuevos,
  reencontrar,
  tramosCon,
  tramosDe,
  useTextos,
  type CambioDeTexto,
  type Letra,
  type TextoDePagina,
  type Textos,
} from './textosDePagina';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const hoja = { numero: 1, ancho: 400, alto: 600, rotacion: 0, caja: [0, 0, 400, 600] } as Pagina;
const bloque = (id: string, texto: string, mas: Partial<TextoDePagina> = {}): TextoDePagina => ({
  id,
  pagina: 0,
  texto,
  rect: [50, 500, 150, 511.5],
  ancho: 100,
  alto: 11.5,
  tamano: 10,
  interlineado: 12,
  alinear: 'izquierda',
  ...mas,
});

describe('las letras de un texto', () => {
  const tramos = [
    { tamano: 10, hasta: 4 },
    { tamano: 10, negrita: true, hasta: 8 },
  ];

  test('se cambian de un carácter a otro, partiendo lo que haga falta', () => {
    expect(tramosCon(tramos, 2, 6, { cursiva: true })).toEqual([
      { tamano: 10, hasta: 2 },
      { tamano: 10, cursiva: true, hasta: 4 },
      { tamano: 10, negrita: true, cursiva: true, hasta: 6 },
      { tamano: 10, negrita: true, hasta: 8 },
    ]);
    expect(tramosCon(tramos, 0, Infinity, { tamano: 20 }).map((x) => x.tamano)).toEqual([20, 20]);
    expect(tramosCon(tramos, 4, 8, { negrita: false })).toEqual([
      { tamano: 10, hasta: 4 },
      { tamano: 10, negrita: false, hasta: 8 },
    ]);
  });

  test('lo que se dice en la barra es lo que comparten las seleccionadas', () => {
    expect(letrasDe(tramos, 0, 4)).toEqual([tramos[0]!]);
    expect(letrasDe(tramos, 3, 5)).toEqual(tramos);
    expect(letrasDe(tramos, 4, 4)).toEqual([tramos[1]!]); // el cursor, sin nada seleccionado
    expect(letrasDe(tramos, 8, 8)).toEqual([tramos[1]!]);
    expect(letrasDe([...tramos, { tamano: 9, hasta: 9 }], 4, 4)).toEqual([tramos[1]!]);
    expect(letraComun(tramos)).toMatchObject({ tamano: 10, negrita: false });
    expect(letraComun([{ tamano: 8 }, { tamano: 9 }]).tamano).toBeUndefined();
    expect(letraComun(tramos.slice(1)).negrita).toBe(true);
  });

  test('sin tramos, es uno con la letra del bloque; otra letra deja de ser la suya', () => {
    expect(tramosDe(bloque('a', 'añ😀', { negrita: true }))).toMatchObject([
      { tamano: 10, negrita: true, hasta: 3 },
    ]);
    const l = { tamano: 10, fuente: 'Garamond', ancho_fijo: true };
    expect(conCambio(l, { fuente: 'remate' })).toMatchObject({ remate: true, ancho_fijo: false });
    expect(conCambio(l, { fuente: 'remate' }).fuente).toBeUndefined();
    expect(conCambio(l, { tamano: 12 }).fuente).toBe('Garamond');
    // Lo que sube una llamada de nota va con su cuerpo.
    expect(conCambio({ tamano: 6, subida: 3 }, { tamano: 12 }).subida).toBe(6);
    expect(conCambio({ tamano: 6, subida: 3 }, { negrita: true }).subida).toBe(3);
  });

  test('un índice encoge una vez, y al dejar de serlo vuelve al cuerpo del texto', () => {
    const l: Letra = { tamano: 20, negrita: true };
    const sube = conCambio(l, { posicion: 'superindice' });
    expect(sube).toEqual({ tamano: 12, negrita: true, subida: 6.6000000000000005 });
    const baja = conCambio(sube, { posicion: 'subindice' }, 20);
    expect(baja).toEqual({ tamano: 12, negrita: true, subida: -3 });
    expect(conCambio(baja, { posicion: 'normal' }, 20)).toEqual(l);
    // Lo pequeño que no sube no es un índice.
    expect(conCambio({ tamano: 8 }, { posicion: 'normal' }, 20)).toEqual({ tamano: 8 });
    const tramos = tramosCon([{ ...l, hasta: 4 }], 1, 2, { posicion: 'superindice' }, 10);
    expect(tramos[1]).toEqual({ tamano: 12, negrita: true, subida: 3.3000000000000003, hasta: 2 });
  });

  test('las rayas y lo que sube, lo que comparten', () => {
    const [raya, sin] = [
      { tamano: 10, subrayado: true, tachado: true },
      { tamano: 10, tachado: true },
    ];
    expect(letraComun([raya, sin])).toMatchObject({ subrayado: false, tachado: true });
    expect(letraComun([raya, { tamano: 10 }])).toMatchObject({ subrayado: false, tachado: false });
    expect(tramosDe(bloque('a', 'uno', { subrayado: true }))).toMatchObject([{ subrayado: true }]);
    const sube = (...xs: number[]) =>
      letraComun(xs.map((subida) => ({ tamano: 10, subida }))).subida;
    expect([sube(3, 4), sube(-1, -1), sube(3, 0), sube(3, -1)]).toEqual([
      3,
      -1,
      undefined,
      undefined,
    ]);
  });

  test('lo que hay entre las letras crece con ellas, si no se dice otra cosa', () => {
    const l = { tamano: 10, entre_letras: 1, ancho_letra: 80 };
    expect(conCambio(l, { tamano: 20 })).toMatchObject({ entre_letras: 2, ancho_letra: 80 });
    expect(conCambio(l, { tamano: 20, entre_letras: 0.5 }).entre_letras).toBe(0.5);
    expect(conCambio(l, { ancho_letra: 120 })).toEqual({ ...l, ancho_letra: 120 });
    expect(tramosDe(bloque('a', 'uno', l))).toMatchObject([{ entre_letras: 1, ancho_letra: 80 }]);
  });

  test('el espaciado, lo que comparten; sin decirlo, el de siempre', () => {
    const a = bloque('a', 'uno', { interlineado: 11.996 });
    expect(espaciadoDe([a], tramosDe(a))).toEqual({
      renglones: 1.2,
      entre_parrafos: 0,
      entre_letras: 0,
      entre_palabras: 0,
      ancho_letra: 100,
    });
    const b = bloque('b', 'dos', { entre_palabras: 3, entre_parrafos: 6, interlineado: 15 });
    expect(espaciadoDe([b, b], tramosDe(b))).toMatchObject({
      renglones: 1.5,
      entre_parrafos: 6,
      entre_palabras: 3,
    });
    const letras = [
      { tamano: 10, entre_letras: 1 },
      { tamano: 10, entre_letras: 1, ancho_letra: 90 },
    ];
    // Que uno no lo diga no es que vaya como el otro.
    expect(espaciadoDe([a, b], letras)).toEqual({
      renglones: undefined,
      entre_parrafos: undefined,
      entre_letras: 1,
      entre_palabras: undefined,
      ancho_letra: undefined,
    });
  });

  test('los renglones, los párrafos y las palabras son del texto entero', () => {
    const deTodo = [
      { alinear: 'centro' },
      { renglones: 2 },
      { entre_parrafos: 0 },
      { entre_palabras: 0 },
    ] as const;
    expect(deTodo.map(esDeTodo)).toEqual([true, true, true, true]);
    expect([{ entre_letras: 1 }, { ancho_letra: 90 }, { tamano: 9 }].map(esDeTodo)).toEqual([
      false,
      false,
      false,
    ]);
  });

  test('el texto se limpia como lo hace el motor, que cuenta sobre él', () => {
    expect(limpio('a\r\nb\rc\u2028d\u00a0e\u200bf\u00adg')).toBe('a\nb\nc\nd efg');
    expect(limpio('e\u0301\t')).toBe('é\t');
  });
});

test('son nuevos los que han cambiado de texto o de sitio', () => {
  const en = (id: string, texto: string, x: number) =>
    bloque(id, texto, { rect: [x, 90, x + 50, 100] });
  const antes = [en('1', 'uno', 0), en('2', 'dos', 100)];
  // Al volver a escribir la página, los que siguen igual pueden bailar una milésima.
  const ahora = [en('3', 'uno', 0.001), en('4', 'dos', 200), en('5', 'tres', 100)];
  expect(losNuevos(antes, ahora).map((x) => x.id)).toEqual(['4', '5']);
});

describe('reencontrar los elegidos', () => {
  const en = (id: string, x: number, y: number) => bloque(id, id, { rect: [x, y - 10, x + 50, y] });

  test('por su puesto mientras haya los mismos', () => {
    const antes = [en('1', 0, 100), en('2', 0, 80), en('3', 0, 60)];
    const ahora = [en('7', 0, 100), en('8', 200, 300), en('9', 0, 60)];
    expect(reencontrar(antes, ['2', '3'], ahora).map((x) => x.id)).toEqual(['8', '9']);
  });

  test('si no, el que empieza donde quedó; y si no hay ninguno cerca, nada', () => {
    const antes = [en('1', 0, 100), en('2', 0, 80), en('3', 0, 60)];
    const juntos = [en('5', 0, 100), en('6', 30, 60)];
    expect(reencontrar(antes, ['3'], juntos, [30, 0]).map((x) => x.id)).toEqual(['6']);
    expect(reencontrar(antes, ['1', '2'], [en('5', 0, 100), en('6', 0, 20)])).toHaveLength(1);
    expect(reencontrar(antes, ['3'], [en('5', 300, 300)])).toEqual([]);
  });
});

/* --- El hook ------------------------------------------------------------------ */

let host: HTMLDivElement;
let tx: Textos;
let mandado: { op: string; datos: Record<string, unknown> }[] = [];
let errores: string[] = [];
let vueltas = 0;
let sale = true;
/** Lo que se espera a guardar, para teclear entretanto. */
let espera: Promise<void> | null = null;
let motor: TextoDePagina[] = [];
/** Lo que hace el motor con cada guardado. */
let alGuardar: (datos: Record<string, unknown>) => void = () => undefined;
let estado: { contenido: Contenido; activa: boolean; trabajando: boolean };

/** Lo que tarda en leerse cada vez que se pide. */
let lecturas: Promise<void>[] = [];
let pedidas = 0;

const fuente = {
  textos: async () => {
    const textos = motor;
    await lecturas[pedidas++];
    return { textos };
  },
} as unknown as FuentePdf;
const aplicar = async (cuerpo: Record<string, unknown>): Promise<boolean> => {
  mandado.push(cuerpo as (typeof mandado)[0]);
  if (espera) await espera;
  if (!sale) return false;
  alGuardar(cuerpo.datos as Record<string, unknown>);
  estado = { ...estado, contenido: { ...estado.contenido } };
  render(<Sonda />, host);
  return true;
};
const onError = (m: string): void => void errores.push(m);

function Sonda() {
  const textos = useTextos({
    ...estado,
    fuente,
    clave: '',
    paginaActual: 1,
    aplicar,
    onError,
    onVolver: () => void vueltas++,
    t,
  });
  useLayoutEffect(() => {
    tx = textos;
  });
  return null;
}
const pasar = (ms = 5) =>
  act(async () => {
    await new Promise((r) => setTimeout(r, ms));
  });
const pintar = async (mas: Partial<typeof estado> = {}): Promise<void> => {
  estado = { ...estado, ...mas };
  void act(() => render(<Sonda />, host));
  await pasar();
};
/** Hace algo y espera a que acabe, dejando pintar entretanto: guardar espera a que se relea. */
const haz = async <T,>(f: () => T | Promise<T>): Promise<T> => {
  let r!: T | Promise<T>;
  void act(() => {
    r = f();
  });
  let hecho = false;
  void Promise.resolve(r).finally(() => (hecho = true));
  for (let i = 0; i < 100 && (i === 0 || !hecho); i++) await pasar(1);
  await pasar(1);
  return r;
};
const elegir = (...ids: string[]) => haz(() => tx.elegir({ pagina: 0, ids }));
const teclear = (texto: string) =>
  tx.anotar({ texto, tramos: [{ tamano: 10, hasta: [...texto].length }] });
/** Deja en el motor el bloque de ese id con lo que se manda. */
const obedece = (): void => {
  alGuardar = (d) => {
    const ids = d.ids as string[] | undefined;
    const {
      ids: _,
      desde: __,
      hasta: ___,
      quitar,
      ...cambio
    } = d as CambioDeTexto & {
      ids?: string[];
      desde?: number;
      hasta?: number;
    };
    // Los números cambian con cada guardado, como en el motor.
    motor = motor
      .filter(
        (x) => !(quitar || cambio['texto' as keyof typeof cambio] === '') || !ids?.includes(x.id),
      )
      .map((x) => ({ ...x, ...(ids?.includes(x.id) ? cambio : {}), id: `${x.id}'` }));
    if (!ids) motor = [...motor, bloque('n', String(d.texto))];
  };
};

beforeEach(async () => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [mandado, errores, vueltas, sale, espera] = [[], [], 0, true, null];
  [lecturas, pedidas] = [[], 0];
  motor = [bloque('a', 'uno'), bloque('b', 'dos', { rect: [50, 400, 150, 411.5] })];
  obedece();
  estado = { contenido: { total: 1 } as Contenido, activa: true, trabajando: false };
  await pintar();
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
});

describe('lo elegido', () => {
  test('se cambia de una vez y sigue elegido con sus números nuevos', async () => {
    await elegir('a', 'b');
    expect(await haz(() => tx.cambiar({ mover: [3, 0] }))).toBe(true);
    expect(mandado).toEqual([
      { op: 'editar-bloque', datos: { pagina: 0, ids: ['a', 'b'], mover: [3, 0] } },
    ]);
    expect(tx.elegidos).toEqual({ pagina: 0, ids: ["a'", "b'"] });
    await haz(() => tx.cambiar({ quitar: true }));
    expect(tx.elegidos).toBeNull();
  });

  test('quitado uno, no se queda elegido el de al lado', async () => {
    motor = [bloque('a', 'uno'), bloque('b', 'dos', { rect: [60, 500, 160, 511.5] })];
    await pintar({ contenido: { total: 1 } as Contenido });
    await elegir('a');
    await haz(() => tx.cambiar({ quitar: true }));
    expect([motor.length, tx.elegidos]).toEqual([1, null]);
  });

  test('si al moverlo cambian los que hay, el que está adonde se movió', async () => {
    await elegir('b');
    alGuardar = () => {
      motor = [bloque('x', 'cos', { rect: [50, 400, 150, 411.5] }), motor[0]!, bloque('y', 'd')];
      motor[2] = { ...motor[2]!, rect: [50, 300, 150, 311.5] };
    };
    await haz(() => tx.cambiar({ mover: [0, -100] }));
    expect(tx.elegidos?.ids).toEqual(['y']);
  });

  test('lo que llega tarde es de otro documento, y no se enseña', async () => {
    const llegar: (() => void)[] = [];
    lecturas = [0, 1, 2].map(() => new Promise((r) => llegar.push(r)));
    pedidas = 0;
    motor = [bloque('v', 'viejo')];
    await pintar({ contenido: { total: 1 } as Contenido });
    motor = [bloque('n', 'nuevo')];
    await pintar({ contenido: { total: 1 } as Contenido });
    await haz(llegar[1]!);
    await haz(llegar[0]!);
    expect([tx.de(0)?.[0]?.texto, tx.viejos, pedidas]).toEqual(['nuevo', false, 2]);
  });

  test('al unir queda elegido el que sale, y al partir, sus trozos', async () => {
    motor = [...motor, bloque('c', 'aparte')];
    await pintar({ contenido: { total: 1 } as Contenido });
    await elegir('b', 'a');
    const lejos: Partial<TextoDePagina> = { rect: [300, 700, 400, 711.5] };
    alGuardar = () => (motor = [bloque('u', 'uno dos', lejos), bloque('z', 'aparte')]);
    await haz(() => tx.cambiar({ hacer: 'unir' }));
    expect(mandado.at(-1)).toEqual({
      op: 'editar-bloque',
      datos: { pagina: 0, ids: ['b', 'a'], hacer: 'unir' },
    });
    expect(tx.elegidos?.ids).toEqual(['u']);
    alGuardar = () => (motor = [bloque('p', 'uno'), bloque('q', 'dos'), bloque('z', 'aparte')]);
    await haz(() => tx.cambiar({ hacer: 'partir' }));
    expect(tx.elegidos?.ids).toEqual(['p', 'q']);
    // Enlazarlos no los cambia: siguen elegidos los mismos.
    obedece();
    await haz(() => tx.cambiar({ hacer: 'enlazar' }));
    expect(tx.elegidos?.ids).toEqual(["p'", "q'"]);
    // En trazados ya no son textos.
    alGuardar = () => (motor = [bloque('z', 'aparte')]);
    await haz(() => tx.cambiar({ hacer: 'trazar' }));
    expect(tx.elegidos).toBeNull();
  });

  test('si no se guarda, sigue como estaba', async () => {
    await elegir('a');
    sale = false;
    expect(await haz(() => tx.cambiar({ color: '#ff0000' }))).toBe(false);
    expect(tx.elegidos).toEqual({ pagina: 0, ids: ['a'] });
  });
});

describe('escribir', () => {
  const abrir = (cual = 0) => haz(() => tx.escribir(motor[cual]!));

  test('partirlo por el cursor guarda antes lo escrito', async () => {
    await abrir();
    const partido = () => (motor = [bloque('p', 'un'), bloque('q', 'o'), motor[1]!]);
    alGuardar = partido;
    await haz(() => tx.partir(2)); // sin nada que guardar
    expect(mandado).toEqual([
      { op: 'editar-bloque', datos: { pagina: 0, ids: ['a'], hacer: 'partir', en: [2] } },
    ]);
    expect([tx.borrador, tx.elegidos?.ids]).toEqual([null, ['p', 'q']]);

    await abrir(2);
    teclear('dos más');
    obedece();
    const guardar = alGuardar;
    alGuardar = (d) => (d.hacer ? partido() : guardar(d));
    await haz(() => tx.partir(3));
    expect(mandado.slice(1).map((x) => x.datos)).toEqual([
      { pagina: 0, ids: ['b'], texto: 'dos más' },
      { pagina: 0, ids: ["b'"], hacer: 'partir', en: [3] },
    ]);
    expect(tx.borrador).toBeNull();
  });

  test('si no se guarda, no se parte ni se pierde lo escrito', async () => {
    await abrir();
    sale = false;
    teclear('uno más');
    expect(await haz(() => tx.partir(1))).toBe(false);
    expect([mandado.length, tx.borrador?.bloque.id, tx.escrito().texto]).toEqual([
      1,
      'a',
      'uno más',
    ]);
    // Lo que se teclea mientras se guarda sigue abierto, y entero.
    sale = true;
    espera = new Promise((r) => setTimeout(r, 10));
    const partido = tx.partir(1);
    await pasar(1);
    teclear('uno más y más');
    await haz(() => partido);
    expect(await partido).toBe(false);
    expect([mandado.length, tx.borrador !== null, tx.hayCambios()]).toEqual([2, true, true]);
  });

  test('se guarda al cerrar solo si ha cambiado, y queda elegido', async () => {
    await abrir();
    expect(tx.escrito().texto).toBe('uno');
    expect(tx.hayCambios()).toBe(false);
    expect(await haz(() => tx.cerrar())).toBe(true);
    expect([mandado.length, tx.borrador]).toEqual([0, null]);
    await abrir();
    await haz(() => tx.cerrar({ pagina: 0, ids: ['b'] })); // se ha pulsado en otro
    expect([mandado.length, tx.elegidos?.ids]).toEqual([0, ['b']]);
    await abrir();
    teclear('uno más');
    expect(tx.hayCambios()).toBe(true);
    await haz(() => tx.cerrar());
    expect(mandado).toEqual([
      { op: 'editar-bloque', datos: { pagina: 0, ids: ['a'], texto: 'uno más' } },
    ]);
    expect([tx.borrador, tx.elegidos]).toEqual([null, { pagina: 0, ids: ["a'"] }]);
  });

  test('al pulsar en otro se guarda y queda elegido el otro, que ya tiene otro número', async () => {
    await abrir();
    teclear('x');
    await haz(() => tx.cerrar({ pagina: 0, ids: ['b'] }));
    expect(tx.elegidos).toEqual({ pagina: 0, ids: ["b'"] });
  });

  test('también si es de otra página', async () => {
    motor.push(bloque('c', 'tres', { pagina: 1 }));
    await pintar({ contenido: { total: 2 } as Contenido });
    await abrir();
    teclear('x');
    await haz(() => tx.cerrar({ pagina: 1, ids: ['c'] }));
    expect(tx.elegidos).toEqual({ pagina: 1, ids: ['c'] });
  });

  test('vaciarlo y pulsar en uno que está en el mismo sitio elige ese', async () => {
    motor = ['a', 'b', 'c'].map((id) => bloque(id, id));
    await pintar({ contenido: { total: 1 } as Contenido });
    await abrir();
    teclear('');
    await haz(() => tx.cerrar({ pagina: 0, ids: ['c'] }));
    expect(tx.elegidos?.ids).toEqual(["c'"]);
  });

  test('mientras se vuelve a leer la página no se guarda ni se cierra', async () => {
    await abrir();
    teclear('x');
    let leida = (): void => undefined;
    lecturas = [new Promise((r) => (leida = r))];
    pedidas = 0;
    await pintar({ contenido: { total: 1 } as Contenido });
    expect(await haz(() => tx.cerrar())).toBe(false);
    expect([mandado.length, tx.escrito().texto, tx.borrador === null]).toEqual([0, 'x', false]);
    await haz(leida);
    expect(await haz(() => tx.cerrar())).toBe(true);
    expect(mandado).toHaveLength(1);
  });

  test('vaciarlo lo quita', async () => {
    await abrir();
    teclear('');
    await haz(() => tx.cerrar());
    expect(mandado[0]!.datos).toEqual({ pagina: 0, ids: ['a'], texto: '' });
    expect([tx.borrador, tx.elegidos, motor.length]).toEqual([null, null, 1]);
  });

  test('cancelar lo deja como estaba, y elegido', async () => {
    await abrir();
    teclear('otra cosa');
    await haz(() => tx.cancelar());
    expect([tx.borrador, tx.elegidos, mandado.length]).toEqual([
      null,
      { pagina: 0, ids: ['a'] },
      0,
    ]);
  });

  test('si no se puede guardar, sigue abierto con lo escrito', async () => {
    await abrir();
    teclear('漢');
    sale = false;
    expect(await haz(() => tx.cerrar(null))).toBe(false);
    expect([tx.borrador?.bloque.id, tx.escrito().texto]).toEqual(['a', '漢']);
    expect(tx.hayCambios()).toBe(true);
    // Tampoco se pierde al quitarlo sin éxito.
    expect(await haz(() => tx.cambiar({ quitar: true }))).toBe(false);
    expect(tx.escrito().texto).toBe('漢');
  });

  test('lo que se teclea mientras se guarda sigue abierto', async () => {
    await abrir();
    teclear('una');
    let sigue = (): void => undefined;
    espera = new Promise((r) => (sigue = r));
    const cierre = tx.cerrar();
    await pasar();
    teclear('una más');
    sigue();
    await haz(() => cierre);
    expect([tx.borrador?.bloque.id, tx.escrito().texto]).toEqual(["a'", 'una más']);
    espera = null;
    await haz(() => tx.cerrar());
    expect(mandado[1]!.datos).toEqual({ pagina: 0, ids: ["a'"], texto: 'una más' });
  });

  test('la letra de una parte va con el texto ya cambiado, y sigue abierto', async () => {
    await abrir();
    teclear('uno y pico');
    await haz(() => tx.cambiar({ negrita: true }, [0, 3]));
    expect(mandado[0]!.datos).toEqual({
      pagina: 0,
      ids: ['a'],
      texto: 'uno y pico',
      negrita: true,
      desde: 0,
      hasta: 3,
    });
    expect(tx.borrador).toMatchObject({ version: 1, bloque: { id: "a'" } });
    expect(tx.escrito().tramos).toMatchObject([{ negrita: true, hasta: 3 }, { hasta: 10 }]);
    expect(tx.hayCambios()).toBe(false);
  });

  test('un índice sube según el cuerpo del texto, y no el de su parte', async () => {
    await abrir();
    const tramos = [40, 10].map((tamano, i) => ({ tamano, hasta: [3, 10][i]! }));
    tx.anotar({ texto: 'uno y pico', tramos });
    await haz(() => tx.cambiar({ posicion: 'superindice' }, [0, 3]));
    expect(tx.escrito().tramos[0]).toMatchObject({ tamano: 24, subida: 3.3000000000000003 });
  });

  test('dos cambios seguidos van uno detrás de otro, el segundo con los números del primero', async () => {
    await abrir();
    let sigue = (): void => undefined;
    espera = new Promise((r) => (sigue = r));
    const [uno, dos] = [tx.cambiar({ negrita: true }), tx.cambiar({ cursiva: true })];
    await pasar();
    expect(mandado).toHaveLength(1);
    sigue();
    await haz(() => Promise.all([uno, dos]));
    expect(mandado.map((x) => x.datos)).toEqual([
      { pagina: 0, ids: ['a'], negrita: true },
      { pagina: 0, ids: ["a'"], cursiva: true },
    ]);
  });

  test('si esa letra no se puede poner, se ve como estaba y no se pierde lo escrito', async () => {
    await abrir();
    teclear('uno y pico');
    sale = false;
    await haz(() => tx.cambiar({ tamano: 20 }));
    expect(tx.borrador).toMatchObject({ version: 2, bloque: { tamano: 10, interlineado: 12 } });
    expect(tx.escrito()).toMatchObject({ texto: 'uno y pico', tramos: [{ tamano: 10 }] });
  });

  test('otro cuerpo lleva el interlineado con él', async () => {
    await abrir();
    espera = new Promise(() => undefined);
    void tx.cambiar({ tamano: 20 });
    await pasar();
    expect(tx.borrador!.bloque).toMatchObject({ tamano: 20, interlineado: 24 });
  });

  test('y el espaciado que tenía, salvo el que se pone', async () => {
    motor[0] = {
      ...motor[0]!,
      entre_letras: 1,
      entre_palabras: 2,
      entre_parrafos: 3,
      ancho_letra: 90,
    };
    await abrir();
    espera = new Promise(() => undefined);
    void tx.cambiar({ tamano: 20 });
    await pasar();
    expect(tx.borrador!.bloque).toMatchObject({
      interlineado: 24,
      entre_letras: 2,
      entre_palabras: 4,
      entre_parrafos: 6,
      ancho_letra: 90,
    });
    expect(tx.escrito().tramos).toMatchObject([{ entre_letras: 2, ancho_letra: 90 }]);
  });

  test('el que se pone se ve antes de que lo diga el motor', async () => {
    await abrir();
    espera = new Promise(() => undefined);
    void tx.cambiar({ renglones: 2 });
    await pasar();
    expect(tx.borrador!.bloque.interlineado).toBe(20);
  });

  test('el de una parte, no', async () => {
    await abrir();
    espera = new Promise(() => undefined);
    void tx.cambiar({ tamano: 20 }, [0, 2]);
    await pasar();
    expect(tx.borrador!.bloque).toMatchObject({ tamano: 10, interlineado: 12 });
    expect(tx.escrito().tramos.map((x) => x.tamano)).toEqual([20, 10]);
  });

  test('uno que solo se mueve no se abre, ni otro mientras se guarda', async () => {
    await haz(() => tx.escribir({ ...motor[0]!, solo_mover: 'letras' }));
    expect(tx.borrador).toBeNull();
    await pintar({ trabajando: true });
    await abrir();
    expect(tx.borrador).toBeNull();
  });

  test('con otra herramienta se guarda, y si no se puede, se vuelve', async () => {
    await abrir();
    teclear('x');
    sale = false;
    await pintar({ activa: false });
    expect([mandado.length, vueltas, tx.escrito().texto]).toEqual([1, 1, 'x']);
    await pintar({ activa: true });
    expect(tx.borrador).not.toBeNull();
    sale = true;
    await pintar({ activa: false });
    expect([mandado.length, vueltas, tx.borrador]).toEqual([2, 1, null]);
  });

  test('si el documento ha cambiado por otro lado, no se toca lo que no es', async () => {
    await abrir();
    teclear('x');
    motor = [bloque('a', 'otro texto')];
    await pintar({ contenido: { total: 1 } as Contenido });
    expect(await haz(() => tx.cerrar())).toBe(false);
    expect([mandado.length, errores]).toEqual([0, [t('pdf.error.apply')]]);
    // Uno igual con otro número sí es el suyo.
    motor = [bloque('z', 'uno')];
    await pintar({ contenido: { total: 1 } as Contenido });
    await haz(() => tx.cerrar());
    expect(mandado[0]!.datos).toMatchObject({ ids: ['z'], texto: 'x' });
  });
});

describe('uno nuevo', () => {
  const punto = { x: 40, y: 100, ancho: 0, alto: 0 };

  test('donde se pulsa, a su altura y sin anchura; el elegido queda el último', async () => {
    await haz(() => tx.nuevo(hoja, punto));
    expect(tx.borrador!.bloque).toMatchObject({ id: '', ancho: 0, tamano: 12 });
    teclear('hola');
    await haz(() => tx.cerrar());
    const { rect, ...datos } = mandado[0]!.datos as { rect: number[] };
    expect(mandado[0]!.op).toBe('poner-texto');
    expect(rect.map((v) => Math.round(v * 10) / 10)).toEqual([40, 493.1, 40, 506.9]);
    expect(datos).toEqual({
      pagina: 0,
      texto: 'hola',
      tamano: 12,
      color: '#000000',
      negrita: false,
      cursiva: false,
      fuente: 'sans',
      alinear: 'izquierda',
    });
    expect(tx.elegidos).toEqual({ pagina: 0, ids: ['n'] });
  });

  test('con el espaciado que se le ponga, que no pasa al siguiente', async () => {
    await haz(() => tx.nuevo(hoja, punto));
    teclear('hola');
    await haz(() => tx.cambiar({ renglones: 2, entre_parrafos: 6 }));
    await haz(() => tx.cambiar({ entre_letras: 1 }));
    await haz(() => tx.cambiar({ entre_palabras: 3 }));
    await haz(() => tx.cambiar({ ancho_letra: 80 }));
    expect(mandado).toHaveLength(0);
    await haz(() => tx.cerrar(null));
    const suyo = {
      renglones: 2,
      entre_parrafos: 6,
      entre_letras: 1,
      entre_palabras: 3,
      ancho_letra: 80,
    };
    expect(mandado[0]!.datos).toMatchObject(suyo);
    await haz(() => tx.nuevo(hoja, punto));
    teclear('otro');
    await haz(() => tx.cerrar());
    const claves = Object.keys(mandado[1]!.datos as object);
    expect(claves.filter((k) => k in suyo)).toEqual([]);
  });

  test('vacío no guarda nada', async () => {
    await haz(() => tx.nuevo(hoja, punto));
    teclear('  \n');
    await haz(() => tx.cerrar());
    expect([mandado.length, tx.borrador]).toEqual([0, null]);
  });

  test('arrastrando, empieza donde se empezó y con la última letra que se puso', async () => {
    await elegir('a');
    await haz(() => tx.cambiar({ subrayado: true }));
    await haz(() => tx.cambiar({ tachado: true, lista: '•' }));
    await haz(() => tx.cambiar({ tamano: 20, color: '#ff0000', fuente: 'remate' }));
    await haz(() => tx.cambiar({ alinear: 'centro', negrita: true }));
    await haz(() => tx.nuevo(hoja, { ...punto, ancho: 200 }));
    expect(tx.borrador!.bloque).toMatchObject({
      ancho: 200,
      tamano: 20,
      color: '#ff0000',
      remate: true,
      negrita: true,
      subrayado: true,
      alinear: 'centro',
    });
    expect(tx.borrador!.bloque).not.toHaveProperty('lista');
    expect(tx.borrador!.bloque.rect[3]).toBe(500);
    teclear('hola');
    await haz(() => tx.cerrar(null));
    expect(mandado.at(-1)!.datos).toMatchObject({ fuente: 'remate', alinear: 'centro' });
    expect(mandado.at(-1)!.datos).toMatchObject({ subrayado: true, tachado: true });
    // Un clic no dice en qué anchura alinearlo.
    await haz(() => tx.nuevo(hoja, punto));
    expect(tx.borrador!.bloque.alinear).toBe('izquierda');
  });

  test('cambiar la letra de todo no lo guarda aún; la de una parte, antes lo guarda', async () => {
    await haz(() => tx.nuevo(hoja, punto));
    teclear('hola');
    await haz(() => tx.cambiar({ negrita: true }));
    expect(mandado).toHaveLength(0);
    expect(tx.borrador!.bloque.negrita).toBe(true);
    await haz(() => tx.cambiar({ cursiva: true }, [0, 2]));
    expect(mandado.map((x) => x.op)).toEqual(['poner-texto', 'editar-bloque']);
    expect(mandado[0]!.datos).toMatchObject({ negrita: true, cursiva: false });
    expect(mandado[1]!.datos).toEqual({ pagina: 0, ids: ['n'], cursiva: true, desde: 0, hasta: 2 });
  });

  test('el clic que suelta lo elegido o cierra lo escrito no añade otro; un arrastre sí', async () => {
    await elegir('a');
    await haz(() => tx.nuevo(hoja, punto));
    expect([tx.elegidos, tx.borrador]).toEqual([null, null]);
    await haz(() => tx.nuevo(hoja, punto));
    expect(tx.borrador).not.toBeNull();
    teclear('hola');
    await haz(() => tx.nuevo(hoja, punto));
    expect([mandado.length, tx.borrador, tx.elegidos]).toEqual([1, null, null]);
    await elegir("a'");
    await haz(() => tx.nuevo(hoja, { ...punto, ancho: 80 }));
    expect([tx.elegidos, tx.borrador?.bloque.ancho]).toEqual([null, 80]);
    await haz(() => tx.soltar());
    await elegir("a'");
    await haz(() => tx.soltar());
    expect([tx.borrador, tx.elegidos, mandado.length]).toEqual([null, null, 1]);
  });
});

describe('acomodar y enlazar entre páginas', () => {
  test('acomodar con el mismo salto guarda en una sola petición y con saltos distintos reencuentra el resto', async () => {
    await elegir('a', 'b');
    await haz(() =>
      tx.acomodar!([
        { id: 'a', mover: [20, 0] },
        { id: 'b', mover: [20, 0] },
      ]),
    );
    expect(mandado).toEqual([
      { op: 'editar-bloque', datos: { pagina: 0, ids: ['a', 'b'], mover: [20, 0] } },
    ]);
    expect(tx.elegidos?.ids).toEqual(["a'", "b'"]);

    mandado = [];
    await haz(() =>
      tx.acomodar!([
        { id: "a'", mover: [0, 0] },
        { id: "b'", mover: [-15, 0] },
      ]),
    );
    expect(mandado).toEqual([
      { op: 'editar-bloque', datos: { pagina: 0, ids: ["b'"], mover: [-15, 0] } },
    ]);
    expect(tx.elegidos?.ids).toEqual(["a''", "b''"]);
  });

  test('enlazar textos de páginas distintas manda sus páginas y bloques', async () => {
    motor = [bloque('a', 'uno', { pagina: 0 }), bloque('b', 'dos', { pagina: 1 })];
    await pintar({ contenido: { total: 2 } as Contenido });
    await haz(() =>
      tx.elegir({
        pagina: 1,
        ids: ['b'],
        enPaginas: [
          { pagina: 0, id: 'a' },
          { pagina: 1, id: 'b' },
        ],
      }),
    );
    await haz(() => tx.cambiar({ hacer: 'enlazar' }));
    expect(mandado.at(-1)).toEqual({
      op: 'editar-bloque',
      datos: {
        pagina: 0,
        paginas: [0, 1],
        ids: ['a', 'b'],
        hacer: 'enlazar',
      },
    });
  });
});
