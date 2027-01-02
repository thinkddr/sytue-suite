/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Rellenar sobre la página y en el panel: un solo valor por campo, los totales al dejarlo y
 * nada que tape el dibujo del documento hasta que se escribe.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { ErrorPDF, type Campo, type FormularioCalculado, type Pagina } from './api';
import { CamposEnPagina, camposPorPagina, letraQueCabe } from './CamposEnPagina';
import { CampoConImagen, CampoEditable, problemaDeCampo } from './Paneles';
import { guardarEntradas, leerEntradas } from './entradasDeFormulario';
import { cambiosDe, quedaMarcado, useRelleno, type Relleno } from './relleno';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const pagina = { numero: 1, ancho: 200, alto: 300, rotacion: 0, caja: [0, 0, 200, 300] } as Pagina;
const campo = (nombre: string, mas: Partial<Campo>): Campo => ({
  nombre,
  tipo: 'texto',
  pagina: 0,
  rect: [20, 200, 120, 220],
  obligatorio: false,
  solo_lectura: false,
  ...mas,
});
const sitio = (orden: number, mas: object = {}) => ({
  pagina: 0,
  rect: [20, 200, 120, 220] as [number, number, number, number],
  orden,
  ...mas,
});

const campos: Campo[] = [
  campo('total', {
    calculado: true,
    valor: '6',
    sitios: [sitio(9, { tamano: 10 })],
  }),
  campo('precio', {
    valor: '1',
    formato: { clase: 'numero', maximo: 50, ejemplo: '12,50' },
    sitios: [sitio(1, { tamano: 10, color: '#ff0000', fondo: '#ffff00' }), sitio(2)],
  }),
  campo('nif', { peine: true, max_longitud: 9, sitios: [sitio(3)] }),
  campo('notas', { varias_lineas: true, sitios: [sitio(4, { giro: 90 })] }),
  campo('acepto', {
    tipo: 'casilla',
    valor: 'Off',
    estado_activado: 'Yes',
    sitios: [sitio(5, { valor: 'Yes', marca: 'aspa' })],
  }),
  campo('sexo', {
    tipo: 'opcion',
    valor: 'F',
    opciones: ['M', 'F'],
    sitios: [
      sitio(6, { valor: 'M' }),
      sitio(7, { valor: '1', opcion: 'F', marcado: true }),
      sitio(8, { valor: '2', opcion: 'F' }),
    ],
  }),
  campo('ciudad', {
    tipo: 'desplegable',
    editable: true,
    opciones: ['Soria', 'Cuenca'],
    sitios: [sitio(10)],
  }),
  campo('pais', { tipo: 'desplegable', opciones: ['IT', 'FR'], sitios: [sitio(11)] }),
  campo('idiomas', {
    tipo: 'lista',
    multiple: true,
    opciones: ['es', 'en', 'fr'],
    valor: 'es',
    sitios: [sitio(12)],
  }),
  campo('fija', { solo_lectura: true, valor: 'x', sitios: [sitio(13)] }),
  campo('borrar', {
    tipo: 'boton',
    restablece: { campos: ['precio'] },
    // Avisa antes con un guion: aquí se restablece igual.
    sitios: [sitio(14, { accion: { hace: 'otra' } })],
  }),
  campo('otro', {
    tipo: 'boton',
    sitios: [
      sitio(15, { accion: { hace: 'otra' } }),
      sitio(19, { rotulo: 'Al final', accion: { hace: 'pagina', destino: 4 } }),
      sitio(20, { rotulo: 'La web', accion: { hace: 'web', url: 'https://example.org' } }),
    ],
  }),
  campo('apagado', {
    tipo: 'boton',
    solo_lectura: true,
    sitios: [sitio(21, { accion: { hace: 'pagina', destino: 0 } })],
  }),
  campo('firma', { tipo: 'firma', firma: { firmado: false }, sitios: [sitio(16)] }),
  campo('hecha', { tipo: 'firma', firma: { firmado: true }, sitios: [sitio(17)] }),
  campo('lejos', { sitios: [sitio(18, { pagina: 1 })] }),
];

let host: HTMLDivElement;
let relleno: Relleno;
let pedidos: Record<string, string>[] = [];
let respuesta: () => Promise<FormularioCalculado>;
let firmados: string[] = [];
let enfocados = 0;
let idas: number[] = [];
let ordenes: string[] = [];
const VACIO: FormularioCalculado = { valores: {}, visibles: {} };

function Pantalla(p: {
  campos: Campo[];
  enfocar?: number;
  apagado?: boolean;
  resaltar?: boolean;
  t?: typeof t;
  boveda?: boolean;
}) {
  const r = useRelleno(p.campos, p.boveda ? BOVEDA : FUENTE, '');
  useLayoutEffect(() => {
    relleno = r;
  });
  return (
    <CamposEnPagina
      pagina={pagina}
      zoom={2}
      campos={camposPorPagina(p.campos, true).get(0) ?? []}
      relleno={r}
      resaltar={p.resaltar ?? true}
      apagado={p.apagado ?? false}
      enfocar={p.enfocar ?? null}
      onEnfocado={() => enfocados++}
      onFirmar={(c) => firmados.push(c.nombre)}
      onIrA={(n) => idas.push(n)}
      onPedir={(que) => ordenes.push(que)}
      problema={(c) => problemaDeCampo(c, r, t)}
      t={p.t ?? t}
    />
  );
}
const FUENTE = {
  local: false,
  calcular: (v: Record<string, string>) => {
    pedidos.push(v);
    return respuesta();
  },
};
const BOVEDA = { ...FUENTE, local: true };
const pintar = (mas: Partial<Parameters<typeof Pantalla>[0]> = {}): void =>
  void act(() => render(<Pantalla campos={campos} {...mas} />, host));
const en = <E extends HTMLElement = HTMLInputElement>(orden: number): E =>
  host.querySelector<E>(`[data-orden="${orden}"]`)!;
const escribir = (el: HTMLInputElement, v: string): void =>
  void act(() => {
    el.value = v;
    el.dispatchEvent(new Event('input', { bubbles: true }));
  });
const lanzar = (el: Element, tipo: string): void =>
  void act(() => void el.dispatchEvent(new FocusEvent(tipo, { bubbles: true })));
const pulsar = (el: HTMLElement): void => void act(() => el.click());
const esperar = () => act(() => new Promise<void>((ok) => setTimeout(ok, 0)));

beforeEach(() => {
  host = document.createElement('div');
  document.body.appendChild(host);
  [pedidos, firmados, enfocados, idas, ordenes] = [[], [], 0, [], []];
  respuesta = () => Promise.resolve(VACIO);
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
  localStorage.clear();
});

// En una cifra, un código por casillas o donde el formulario no quiere, subrayar faltas estorba.
test('la ortografía la revisa el navegador, salvo donde no toca', () => {
  // happy-dom no conoce la propiedad, que en un navegador empieza encendida.
  const puesto = new Map<unknown, boolean>();
  Object.defineProperty(HTMLElement.prototype, 'spellcheck', {
    configurable: true,
    get(this: HTMLElement) {
      return puesto.get(this) ?? true;
    },
    set(this: HTMLElement, v: boolean | '') {
      puesto.set(this, v !== false);
    },
  });
  pintar({
    campos: [...campos, campo('clave', { sin_corrector: true, sitios: [sitio(22)] })],
  });
  const revisa = [1, 3, 22, 4, 10].map((orden) => en(orden).spellcheck);
  Reflect.deleteProperty(HTMLElement.prototype, 'spellcheck');
  expect(revisa).toEqual([false, false, false, true, true]);
});

test('cada campo, en su sitio y en el orden del tabulador', () => {
  pintar();
  // Los que no se rellenan (el de solo lectura, el total, un botón sin acción, una firma ya
  // hecha) no se paran; los de otra página van en la suya.
  expect(
    [...host.querySelectorAll('[data-orden]')].map((e) => e.getAttribute('data-orden')),
  ).toEqual(['1', '2', '3', '4', '5', '6', '7', '8', '10', '11', '12', '14', '16', '19', '20']);
  const caja = en(1).closest<HTMLElement>('[style*="transform"]')!;
  expect(caja.style.left).toBe('35%'); // el centro: 70 de 200
  expect(caja.style.top).toBe('30%'); // 300 − 210 = 90 de 300
  expect(caja.style.width).toBe('200px');
  expect(caja.style.height).toBe('40px');
  expect(caja.style.transform).toContain('rotate(0deg)');
  // Girado 90° contra el reloj, su ancho es el alto del hueco.
  const girada = en(4).closest<HTMLElement>('[style*="transform"]')!;
  expect(girada.style.transform).toContain('rotate(270deg)');
  expect(girada.style.width).toBe('40px');
  expect(en(3).maxLength).toBe(9);
  expect(en(4).tagName).toBe('TEXTAREA');
  expect(en(5).type).toBe('checkbox');
  expect(en(5).checked).toBe(false);
  expect([6, 7, 8].map((n) => en(n).checked)).toEqual([false, true, false]);
  expect(host.querySelector(`#${en(10).getAttribute('list')}`)!.children.length).toBe(2);
});

test('sin tocar se ve el documento; al escribir, lo escrito, y en todos sus sitios', async () => {
  pintar();
  expect(en(1).style.color).toBe('transparent');
  expect(en(1).style.backgroundColor).toBe('');
  expect(en(1).className).toContain('bg-accent/15');
  // Al entrar se ve lo que hay, para corregirlo.
  lanzar(en(1), 'focusin');
  expect(en(1).style.color).toBe('#ff0000');
  expect(en(1).style.backgroundColor).toBe('#ffff00');
  expect(en(1).placeholder).toBe('12,50');
  expect(en(2).style.color).toBe('transparent');
  escribir(en(1), '20');
  expect(relleno.cambios()).toEqual({ precio: '20' });
  expect(en(2).value).toBe('20');
  expect(en(2).style.color).toBe('#000000');
  expect(en(2).style.backgroundColor).toBe('#ffffff');
  expect(pedidos).toEqual([]); // aún se está escribiendo

  respuesta = () =>
    Promise.resolve({ valores: { total: '25' }, visibles: { total: '25,00 €', precio: '20,00' } });
  lanzar(en(1), 'focusout');
  await esperar();
  expect(pedidos).toEqual([{ precio: '20' }]);
  expect(en(1).value).toBe('20,00');
  expect(host.querySelector('output')!.textContent).toBe('25,00 €');
  expect(relleno.valor(campos[0]!)).toBe('25');
  expect(relleno.cambios()).toEqual({ precio: '20' }); // el total lo pone el motor
  // De vuelta en él, lo que se escribió y no cómo se lee.
  lanzar(en(1), 'focusin');
  expect(en(1).value).toBe('20');
  // En su otro sitio, lo que se escribe: «20,00» era de otro valor.
  escribir(en(1), '21');
  expect(en(2).value).toBe('21');
  // Volver a lo que había no es un cambio, y el total vuelve a ser el del documento.
  escribir(en(1), '1');
  lanzar(en(1), 'focusout');
  await esperar();
  expect(relleno.cambios()).toEqual({});
  expect(host.querySelector('output')).toBeNull();
  expect(pedidos.length).toBe(1);
});

test('un código no se escribe: se vela con los datos de antes y dice si no cabe', async () => {
  const codigo = { clase: 'qr', campos: ['precio'] } as const;
  const con = (mas: Partial<Campo>) =>
    campo('qr', { solo_lectura: true, calculado: true, valor: '1', sitios: [sitio(12)], ...mas });
  const suyos = [campos[1]!, con({ codigo: { ...codigo, campos: ['precio'] } })];
  pintar({ campos: suyos });
  const velo = () => host.querySelector('.opacity-80');
  expect(host.querySelector('[data-campo="qr"]')).toBeNull();
  expect(velo()).toBeNull();
  respuesta = () => Promise.resolve({ valores: { qr: '2' }, visibles: {} });
  escribir(en(1), '2');
  lanzar(en(1), 'focusout');
  await esperar();
  expect(velo()).not.toBeNull();
  expect(host.querySelector('output')).toBeNull();

  act(() => render(null, host));
  pintar({ campos: [con({ codigo: { clase: 'qr', texto: 'x', aviso: 'no-cabe' } })] });
  expect(host.querySelector('[role=note]')!.textContent).toBe(t('pdf.code.tooBig'));
});

test('lo que el impreso no admite se dice donde se escribió', async () => {
  pintar();
  lanzar(en(1), 'focusin');
  escribir(en(1), '60');
  expect(en(1).getAttribute('aria-invalid')).toBe('true');
  expect(host.querySelector(`#${en(1).getAttribute('aria-describedby')}`)!.textContent).toBe(
    t('pdf.fields.invalid.max', { max: '50' }),
  );
  escribir(en(1), '30');
  expect(host.querySelector('[role="alert"]')).toBeNull();
  respuesta = () =>
    Promise.reject(
      new ErrorPDF('x', 'pdf_field_invalid', 422, { field: 'precio', alert: 'Ni hablar' }),
    );
  lanzar(en(1), 'focusout');
  await esperar();
  expect(host.querySelector('[role="alert"]')!.textContent).toBe('Ni hablar');
  // Lo escrito sigue ahí, sin el formato de otra cuenta; y al corregirlo el aviso se va.
  expect(en(1).value).toBe('30');
  escribir(en(1), '31');
  expect(host.querySelector('[role="alert"]')).toBeNull();
});

test('casillas y opciones', async () => {
  pintar();
  pulsar(en(5));
  expect(relleno.cambios()).toEqual({ acepto: 'Yes' });
  expect(host.querySelector('[data-marca]')!.textContent).toBe('✘');
  pulsar(en(5));
  expect(relleno.cambios()).toEqual({}); // «Off» y vacío son lo mismo
  expect(host.querySelector('[data-marca]')).toBeNull();

  pulsar(en(8));
  expect(relleno.cambios()).toEqual({ sexo: '2' });
  expect([6, 7, 8].map((n) => en(n).checked)).toEqual([false, false, true]);
  // La que se apaga se tapa sin marca; la otra ni se toca.
  expect([...host.querySelectorAll('[data-marca]')].map((e) => e.textContent)).toEqual(['', '✔']);
  await esperar();
  expect(pedidos).toEqual([{ acepto: 'Yes' }, { sexo: '2' }]); // sin esperar a salir
});

test('listas, restablecer, descartar y firmar', () => {
  pintar();
  const lista = en<HTMLSelectElement>(12);
  act(() => {
    lista.options[2]!.selected = true;
    lista.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(relleno.cambios()).toEqual({ idiomas: 'es\nfr' });
  escribir(en(10), 'Lugo');
  escribir(en(1), '9');
  pulsar(en(14));
  expect(relleno.cambios()).toEqual({ idiomas: 'es\nfr', ciudad: 'Lugo', precio: '' });
  act(() => relleno.descartar());
  expect(relleno.cambios()).toEqual({});
  expect(en(10).value).toBe('');
  pulsar(en(16));
  expect(firmados).toEqual(['firma']);
});

test('un botón lleva a su página o abre su web', () => {
  pintar();
  expect(en(15)).toBeNull();
  expect(en(19).getAttribute('aria-label')).toBe('Al final');
  pulsar(en(19));
  expect(idas).toEqual([5]);
  const web = en<HTMLAnchorElement>(20);
  expect(web.getAttribute('href')).toBe('https://example.org');
  expect([web.target, web.rel]).toEqual(['_blank', 'noopener noreferrer nofollow']);
  expect(web.getAttribute('aria-label')).toContain('La web');
  expect(web.title).toBe('https://example.org');
});

test('un botón le pide al lector otra página o imprimir', () => {
  const pide = ['siguiente', 'anterior', 'primera', 'ultima', 'imprimir'] as const;
  const boton = campo('boton', {
    tipo: 'boton',
    sitios: pide.map((hace, i) => sitio(i, { accion: { hace, destino: 0 } })),
  });
  // Tampoco cambia nada: se puede aunque el documento no se deje rellenar.
  pintar({ campos: [boton], apagado: true });
  pide.forEach((_, i) => pulsar(en(i)));
  expect(ordenes).toEqual([...pide]);
  pintar({ campos: [{ ...boton, solo_lectura: true }] });
  expect(host.querySelector('button')).toBeNull();
});

const tapado = (nombre: string) => host.querySelector<HTMLElement>(`[data-tapado="${nombre}"]`);
const deBoton = (orden: number, accion: object) =>
  campo(`b${orden}`, {
    tipo: 'boton',
    sitios: [sitio(orden, { accion: { hace: 'ocultar', destino: 0, ...accion } })],
  });

test('un botón oculta campos: se tapan y no se rellenan, hasta que otro los enseña', () => {
  pintar({
    campos: [
      campo('nombre', { valor: 'Ana', sitios: [sitio(1), sitio(2)] }),
      campo('nif', { sitios: [sitio(3)] }),
      deBoton(4, { oculta: ['nombre', 'nadie'] }),
      deBoton(5, { muestra: ['nombre'] }),
    ],
  });
  expect(tapado('nombre')).toBeNull();
  pulsar(en(4));
  expect([en(1), en(2)]).toEqual([null, null] as never);
  expect(host.querySelectorAll('[data-tapado="nombre"]')).toHaveLength(2);
  expect(tapado('nombre')!.style.backgroundColor).toBe('#ffffff');
  expect(en(3)).not.toBeNull();
  expect([relleno.hayCambios(), relleno.ocultos()]).toEqual([true, { nombre: true }]);
  expect(relleno.cambios()).toEqual({});
  // Como está en el documento: no hay nada que guardar.
  pulsar(en(5));
  expect([relleno.hayCambios(), relleno.ocultos()]).toEqual([false, {}]);
  expect([en(1).value, tapado('nombre')]).toEqual(['Ana', null]);
  pulsar(en(4));
  act(() => relleno.descartar());
  expect([relleno.hayCambios(), tapado('nombre')]).toEqual([false, null]);
});

test('lo que un botón enseña se dibuja aquí hasta que se guarda', () => {
  pintar({
    campos: [
      campo('nombre', {
        valor: 'Ana',
        ocultos: [sitio(1, { tamano: 10, color: '#ff0000', fondo: '#ffff00', borde: '#0000ff' })],
      }),
      campo('leido', { valor: 'fijo', solo_lectura: true, ocultos: [sitio(2)] }),
      campo('acepto', {
        tipo: 'casilla',
        valor: 'Yes',
        ocultos: [sitio(3, { valor: 'Yes', marcado: true, marca: 'aspa' })],
      }),
      campo('otro', {
        tipo: 'boton',
        ocultos: [sitio(4, { rotulo: 'Vale', accion: { hace: 'otra' } })],
      }),
      // A medias: de sus dos sitios, uno está oculto.
      campo('medio', { valor: 'uno', sitios: [sitio(5)], ocultos: [sitio(6)] }),
      deBoton(7, { muestra: ['nombre', 'leido', 'acepto', 'otro', 'medio'] }),
      deBoton(8, { muestra: ['nombre'], oculta: ['nombre', 'medio'] }),
    ],
  });
  expect([1, 2, 3, 4, 6].map((n) => en(n))).toEqual([null, null, null, null, null] as never);
  expect(host.querySelector('[data-nuevo], [data-tapado]')).toBeNull();
  pulsar(en(7));
  const caja = host.querySelector<HTMLElement>('[data-nuevo="nombre"]')!;
  expect([en(1).value, en(1).style.color]).toEqual(['Ana', '#ff0000']);
  expect([caja.style.backgroundColor, caja.style.borderColor]).toEqual(['#ffff00', '#0000ff']);
  expect(host.querySelector('output')!.textContent).toBe('fijo');
  expect([en(3).checked, host.querySelector('[data-marca]')!.textContent]).toEqual([true, '✘']);
  expect(host.querySelector('[data-nuevo="otro"]')!.textContent).toBe('Vale');
  expect([en(5).style.color, en(6).style.color]).toEqual(['transparent', '#000000']);
  escribir(en(1), 'Eva');
  expect(relleno.cambios()).toEqual({ nombre: 'Eva' });
  expect(relleno.ocultos()).toEqual({
    nombre: false,
    leido: false,
    acepto: false,
    otro: false,
    medio: false,
  });
  // Oculto en el documento y otra vez oculto: no hay nada que tapar ni que guardar.
  pulsar(en(8));
  expect([en(1), tapado('nombre')]).toEqual([null, null] as never);
  expect([en(5), en(6)]).toEqual([null, null] as never);
  expect(host.querySelectorAll('[data-tapado="medio"]')).toHaveLength(1);
  expect(relleno.ocultos()).toEqual({ leido: false, acepto: false, otro: false, medio: true });
});

test('lo que se oculta mientras se guarda queda por guardar, y si falla, todo', () => {
  const doc = (oculto: string[]) => [
    ...['nombre', 'nif', 'edad'].map((n, i) =>
      campo(n, { [oculto.includes(n) ? 'ocultos' : 'sitios']: [sitio(i + 1)] }),
    ),
    deBoton(4, { oculta: ['nombre', 'nif'] }),
    deBoton(5, { oculta: ['edad'], muestra: ['nombre'] }),
  ];
  const guardando = () => {
    pintar({ campos: doc([]) });
    escribir(en(3), '40');
    pulsar(en(4));
    relleno.guardando(relleno.cambios());
    pulsar(en(5));
  };
  guardando();
  pintar({ campos: doc(['nombre', 'nif']) });
  expect(relleno.ocultos()).toEqual({ nombre: false, edad: true });
  expect([en(1), en(2)].map((x) => x === null)).toEqual([false, true]);
  pintar({ campos: doc([]), boveda: true });
  guardando();
  relleno.guardando(null);
  pintar({ campos: doc([]) });
  expect([relleno.cambios(), relleno.ocultos()]).toEqual([
    { edad: '40' },
    { nif: true, edad: true },
  ]);
});

test('un botón que restablece y además oculta hace las dos cosas', () => {
  pintar({
    campos: [
      campo('nombre', { valor: 'Ana', sitios: [sitio(1)] }),
      campo('nif', { sitios: [sitio(2)] }),
      campo('b', {
        tipo: 'boton',
        restablece: {},
        sitios: [sitio(3, { accion: { hace: 'otra', destino: 0, oculta: ['nif'] } })],
      }),
    ],
  });
  pulsar(en(3));
  expect([relleno.cambios(), relleno.ocultos()]).toEqual([{ nombre: '' }, { nif: true }]);
});

test('Escape deshace lo escrito en ese campo, y sin nada que deshacer lo deja pasar', () => {
  pintar();
  escribir(en(1), '7');
  lanzar(en(1), 'focusin');
  escribir(en(1), '78');
  const escape = () =>
    new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true });
  let e = escape();
  act(() => void en(1).dispatchEvent(e));
  expect([en(1).value, e.defaultPrevented]).toEqual(['7', true]);
  e = escape();
  act(() => void en(1).dispatchEvent(e));
  expect(e.defaultPrevented).toBe(false);
});

test('al volver a leer el documento queda lo que no se guardó, y en otro, nada', async () => {
  respuesta = () => Promise.resolve({ valores: { total: '8' }, visibles: { precio: '7,00' } });
  pintar();
  escribir(en(1), '7');
  escribir(en(3), '1234');
  escribir(en(4), 'x');
  relleno.guardando(relleno.cambios());
  escribir(en(3), '12345');
  escribir(en(4), ''); // como venía en el documento, que ya no es lo guardado
  escribir(en(10), 'Lugo');
  // El motor puede dejar de otra manera lo que se le manda: no es un cambio.
  const guardado: Record<string, string> = { precio: '7.0', nif: '1234', notas: 'x' };
  pintar({ campos: campos.map((c) => ({ ...c, valor: guardado[c.nombre] ?? c.valor ?? '' })) });
  expect(relleno.cambios()).toEqual({ nif: '12345', notas: '', ciudad: 'Lugo' });
  expect(relleno.hayCambios()).toBe(true);
  expect([en(1).value, en(3).value]).toEqual(['7.0', '12345']);
  // Las cuentas se echan con ello.
  expect(pedidos.at(-1)).toEqual({ nif: '12345', notas: '', ciudad: 'Lugo' });
  await esperar();
  expect(relleno.valor(campos[0]!)).toBe('8');
  pintar({ campos: [...campos], boveda: true });
  expect(relleno.cambios()).toEqual({});
});

test('el foco va al campo pedido, y en un documento que no se rellena no se entra', () => {
  pintar({ enfocar: 5 });
  expect(document.activeElement).toBe(en(5));
  expect(enfocados).toBe(1);
  pintar({ campos: [...campos], apagado: true, resaltar: false });
  expect(
    [...host.querySelectorAll<HTMLInputElement>('[data-orden]')]
      .filter((x) => !x.disabled)
      .map((x) => x.dataset.orden),
  ).toEqual(['19', '20']); // los que llevan a un sitio
  expect(en(1).className).not.toContain('bg-accent/15');
});

test('qué sitio marca lo elegido en el panel', () => {
  const sexo = campos.find((c) => c.nombre === 'sexo')!;
  const marcados = (v: string) => sexo.sitios!.map((s) => quedaMarcado(sexo, s, v));
  expect(marcados('F')).toEqual([false, true, false]); // de dos iguales, el primero
  expect(marcados('2')).toEqual([false, false, true]);
  expect(marcados('')).toEqual([false, false, false]);
  const acepto = campos.find((c) => c.nombre === 'acepto')!;
  expect(quedaMarcado(acepto, acepto.sitios![0]!, 'si')).toBe(true);
  expect(quedaMarcado(acepto, acepto.sitios![0]!, 'Off')).toBe(false);
  expect(quedaMarcado(acepto, acepto.sitios![0]!, 'Otra')).toBe(false);
  expect(cambiosDe([campo('a', { valor: 'x' })], { a: 'x', b: 'z' })).toEqual({});
});

test('una letra solo redibuja el campo en que se escribe', async () => {
  let dibujos = 0;
  const contando = ((...a: Parameters<typeof t>) => {
    if (a[0] === 'pdf.fields.signHere') dibujos++; // lo dice el hueco de la firma al dibujarse
    return t(...a);
  }) as typeof t;
  pintar({ t: contando });
  const antes = dibujos;
  expect(antes).toBeGreaterThan(0);
  escribir(en(1), '7');
  expect(en(2).value).toBe('7');
  // Un total que llega redibuja el suyo y nada más.
  respuesta = () => Promise.resolve({ valores: { total: '9' }, visibles: {} });
  lanzar(en(1), 'focusout');
  await esperar();
  expect(host.querySelector('output')!.textContent).toBe('9');
  expect(dibujos).toBe(antes);
});

test('de dos cuentas a la vez, vale la última que se pidió', async () => {
  pintar();
  const salen: ((r: FormularioCalculado) => void)[] = [];
  respuesta = () => new Promise((ok) => salen.push(ok));
  for (const v of ['2', '3']) {
    escribir(en(1), v);
    lanzar(en(1), 'focusout');
  }
  salen[1]!({ valores: { total: '13' }, visibles: {} });
  salen[0]!({ valores: { total: '12' }, visibles: {} });
  await esperar();
  expect(host.querySelector('output')!.textContent).toBe('13');
});

test('las casillas y la lista, como quedarán dibujadas', () => {
  pintar();
  escribir(en(3), '12');
  // 100 puntos menos 2 de borde, a dos píxeles por punto, entre nueve casillas.
  expect(en(3).style.backgroundSize).toContain('196px');
  expect(en(3).style.width).toContain(`${196 / 9}`.slice(0, 6));
  const lista = en<HTMLSelectElement>(12);
  const fondos = () => [...lista.options].map((o) => o.style.backgroundColor);
  expect(fondos()).toEqual(['transparent', 'transparent', 'transparent']);
  act(() => {
    lista.options[2]!.selected = true;
    lista.dispatchEvent(new Event('change', { bubbles: true }));
  });
  expect(fondos()).toEqual(['#003371', 'transparent', '#003371']);
  // Un desplegable sin nada elegido no escribe nada en el papel; al entrar, lo pide.
  expect(en<HTMLSelectElement>(11).options[0]!.textContent).toBe('');
  lanzar(en(11), 'focusin');
  expect(en<HTMLSelectElement>(11).options[0]!.textContent).toBe(t('pdf.fields.choose'));
});

test('la letra de tamaño automático cabe', () => {
  expect(letraQueCabe(100, 26, '', false)).toBe(20);
  expect(letraQueCabe(56, 26, 'diez letra', false)).toBe(10);
  expect(letraQueCabe(10, 26, 'una frase muy larga', false)).toBe(4);
  expect(letraQueCabe(100, 200, '', false)).toBe(40);
  expect(letraQueCabe(100, 200, 'x', true)).toBe(12);
});

test('se ofrece lo escrito otras veces, si se ha pedido y mientras se escribe', () => {
  const lista = [
    { texto: 'Ana Prado', campos: [] },
    { texto: 'Anabel Ruiz', campos: ['quien'] },
  ];
  const quien = campo('quien', { sitios: [sitio(22)] });
  const clave = campo('clave', { contrasena: true, sitios: [sitio(23)] });
  const ofrece = (orden: number) => {
    const id = en(orden).getAttribute('list');
    return id === null
      ? null
      : [...host.querySelector(`[id="${id}"]`)!.children].map(
          (o) => (o as HTMLOptionElement).value,
        );
  };
  pintar({ campos: [quien, clave] });
  lanzar(en(22), 'focusin');
  escribir(en(22), 'an');
  expect(ofrece(22)).toBeNull();
  expect(en(22).type).toBe('text');
  lanzar(en(22), 'focusout');

  guardarEntradas({ numeros: false, lista });
  expect(ofrece(22)).toBeNull();
  lanzar(en(22), 'focusin');
  expect(ofrece(22)).toEqual(['Anabel Ruiz', 'Ana Prado']);
  expect(en(22).className).toContain('calendar-picker-indicator');
  escribir(en(22), 'ana ');
  expect(ofrece(22)).toEqual(['Ana Prado']);
  escribir(en(22), '');
  expect(ofrece(22)).toEqual([]);
  lanzar(en(23), 'focusin');
  escribir(en(23), 'an');
  expect(ofrece(23)).toBeNull();
  expect(en(23).type).toBe('password');

  // Al guardar se apunta; de la bóveda, ni se ofrece ni se apunta.
  relleno.recordar({ quien: 'Eva Soto' });
  expect(leerEntradas()!.lista.map((x) => x.texto)).toEqual([
    'Eva Soto',
    'Ana Prado',
    'Anabel Ruiz',
  ]);
  pintar({ campos: [{ ...quien }], boveda: true });
  lanzar(en(22), 'focusin');
  escribir(en(22), 'an');
  expect(ofrece(22)).toBeNull();
  relleno.recordar({ quien: 'Otra' });
  expect(leerEntradas()!.lista).toHaveLength(3);
  // Y apagado, tampoco se apunta.
  guardarEntradas(null);
  pintar({ campos: [{ ...quien }] });
  relleno.recordar({ quien: 'Otra' });
  expect(leerEntradas()).toBeNull();
});

test('en el panel, un desplegable en el que también se escribe', () => {
  let puesto = '';
  act(() =>
    render(
      <CampoEditable
        campo={campos.find((c) => c.nombre === 'ciudad')!}
        valor=""
        onValor={(v) => {
          puesto = v;
        }}
        onIrA={() => undefined}
        t={t}
      />,
      host,
    ),
  );
  const caja = host.querySelector<HTMLInputElement>('#campo-ciudad')!;
  expect(host.querySelector(`#${caja.getAttribute('list')}`)!.children.length).toBe(2);
  escribir(caja, 'Lugo');
  expect(puesto).toBe('Lugo');
});

/* --- Fechas con calendario -------------------------------------------------- */

const fecha = campo('cita', {
  valor: '24/12/2026 09:30',
  formato: { clase: 'fecha', patron: 'dd/mm/yyyy HH:MM' },
  sitios: [sitio(30)],
});
const elDia = () => host.querySelector<HTMLInputElement>('[data-dia-de="cita"]')!;
const elBoton = () => host.querySelector<HTMLButtonElement>('button[aria-label^="cita: Elegir"]');
/** Abre el calendario y devuelve el día en el que se abre. */
const abrir = (hazlo: () => void): string[] => {
  const abiertos: string[] = [];
  elDia().showPicker = () => void abiertos.push(elDia().value);
  act(hazlo);
  return abiertos;
};
const elegirDia = (dia: string): void =>
  void act(() => {
    elDia().value = dia;
    elDia().dispatchEvent(new Event('change', { bubbles: true }));
  });

test('la fecha se elige en un calendario, que se abre en la escrita y deja su hora', () => {
  pintar({ campos: [fecha, campo('nota', { sitios: [sitio(31)] })] });
  expect(host.querySelectorAll('input[type="date"]')).toHaveLength(1);
  expect(elBoton()).toBeNull(); // solo mientras se escribe en él
  lanzar(en(30), 'focusin');
  expect(abrir(() => elBoton()!.click())).toEqual(['2026-12-24']);
  elegirDia('2027-01-07');
  expect(relleno.cambios()).toEqual({ cita: '07/01/2027 09:30' });
  // De vuelta en el día de partida, no hay nada que guardar.
  elegirDia('2026-12-24');
  expect(relleno.cambios()).toEqual({});

  // Lo que no se entiende no se pierde al abrirlo y cerrarlo.
  escribir(en(30), 'mañana a las 9');
  expect(abrir(() => elBoton()!.click())).toEqual(['']);
  elegirDia('2027-01-07');
  elegirDia('');
  expect(relleno.valor(fecha)).toBe('mañana a las 9');
  // Y con una fecha puesta, borrarla ahí la borra.
  escribir(en(30), '1/2/2027 8:00');
  expect(abrir(() => elBoton()!.click())).toEqual(['2027-02-01']);
  elegirDia('');
  expect(relleno.cambios()).toEqual({ cita: '' });
});

test('el calendario se abre también con Alt y flecha abajo', () => {
  pintar({ campos: [fecha] });
  lanzar(en(30), 'focusin');
  const tecla = (altKey: boolean) =>
    en(30).dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', altKey, bubbles: true }));
  expect(abrir(() => tecla(false))).toEqual([]);
  expect(abrir(() => tecla(true))).toEqual(['2026-12-24']);
});

test('el calendario queda fuera del campo, si hay papel', () => {
  const alLado = (mas: object) => {
    pintar({ campos: [{ ...fecha, sitios: [sitio(30, mas)] }] });
    lanzar(en(30), 'focusin');
    return elBoton()!.classList.contains('left-full');
  };
  expect(alLado({})).toBe(true);
  expect(alLado({ rect: [20, 200, 180, 220] })).toBe(false);
  expect(alLado({ giro: 90 })).toBe(false);
});

test('del campo a su botón se sigue dentro, y Escape deshace lo elegido', () => {
  pintar({ campos: [fecha] });
  const pasar = (de: HTMLElement, a: HTMLElement | null) => {
    act(
      () => void de.dispatchEvent(new FocusEvent('focusout', { bubbles: true, relatedTarget: a })),
    );
    if (!a) return;
    act(
      () => void a.dispatchEvent(new FocusEvent('focusin', { bubbles: true, relatedTarget: de })),
    );
  };
  lanzar(en(30), 'focusin');
  pasar(en(30), elBoton());
  abrir(() => elBoton()!.click());
  elegirDia('2027-01-07');
  pasar(elBoton()!, en(30));
  act(
    () => void en(30).dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })),
  );
  expect(relleno.cambios()).toEqual({});
  pasar(en(30), null);
  expect(elBoton()).toBeNull();
});

test('el primer Escape tras moverse con flechas en el calendario lo cierra y devuelve el día inicial', () => {
  pintar({ campos: [fecha] });
  lanzar(en(30), 'focusin');
  en(30).focus();
  expect(abrir(() => elBoton()!.click())).toEqual(['2026-12-24']);
  let desenfocado = 0;
  const blurOriginal = elDia().blur.bind(elDia());
  elDia().blur = () => {
    desenfocado++;
    blurOriginal();
  };
  // Caso 1: flecha + Escape directamente en el `<input type="date">`.
  act(() => {
    elDia().dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }));
    elDia().value = '2026-12-25';
    elDia().dispatchEvent(new Event('change', { bubbles: true }));
    elDia().dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }),
    );
  });
  expect([
    relleno.valor(fecha),
    elDia().value,
    desenfocado,
    document.activeElement === en(30),
  ]).toEqual(['24/12/2026 09:30', '2026-12-24', 1, true]);

  // Caso 2: Chromium revierte el día con `change` en el primer Escape tras moverse con flechas.
  expect(abrir(() => elBoton()!.click())).toEqual(['2026-12-24']);
  elegirDia('2026-12-25');
  elegirDia('2026-12-24');
  expect([relleno.valor(fecha), desenfocado, document.activeElement === en(30)]).toEqual([
    '24/12/2026 09:30',
    2,
    true,
  ]);
});

test('elegida la fecha con el foco ya fuera, se echan las cuentas', async () => {
  const dias = campo('dias', { calculado: true, valor: '', sitios: [sitio(32)] });
  pintar({ campos: [fecha, dias] });
  abrir(() => undefined);
  elegirDia('2027-01-07');
  await esperar();
  expect(pedidos).toEqual([{ cita: '07/01/2027 00:00' }]);
});

test('en el panel, la fecha lleva su calendario y lo demás no', () => {
  const puestos: string[] = [];
  const enElPanel = (c: Campo) =>
    act(() =>
      render(
        <CampoEditable
          campo={c}
          valor={c.valor ?? ''}
          onValor={(v) => puestos.push(v)}
          onIrA={() => undefined}
          t={t}
        />,
        host,
      ),
    );
  enElPanel(campos[1]!);
  expect(host.querySelector('input[type="date"]')).toBeNull();
  enElPanel(fecha);
  expect(abrir(() => elBoton()!.click())).toEqual(['2026-12-24']);
  elegirDia('2027-01-07');
  expect(puestos).toEqual(['07/01/2027 09:30']);
});

/* --- Campos de imagen ------------------------------------------------------- */

const foto = (hay: boolean, mas: object = {}) =>
  campo('foto', {
    tipo: 'boton',
    sitios: [
      sitio(40, {
        accion: { hace: 'imagen' },
        fondo: '#ffff00',
        imagen: { hay, en: [10, 2, 90, 18], cuando: 'A', x: 0.5, y: 0.5, ...mas },
      }),
    ],
  });
// 1 × 1; el navegador diría que mide 40 × 40.
const PNG = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
  'base64',
);
const elegirFichero = async (datos: Uint8Array<ArrayBuffer>, tipo = 'image/png'): Promise<void> => {
  const entrada = host.querySelector<HTMLInputElement>('[data-imagen-de="foto"]')!;
  const puesto: string[] = [];
  Object.defineProperties(entrada, {
    files: { configurable: true, value: [new File([datos], 'yo.png', { type: tipo })] },
    value: {
      configurable: true,
      set: (v: string) => {
        puesto.push(v);
      },
    },
  });
  act(() => void entrada.dispatchEvent(new Event('change', { bubbles: true })));
  expect(puesto).toEqual(['']); // o no se podría volver a elegir la misma
  await esperar();
  await esperar();
};
const mapas = globalThis.createImageBitmap;
const conMapa = (f: () => Promise<Partial<ImageBitmap>>) => {
  globalThis.createImageBitmap = f as unknown as typeof createImageBitmap;
};
afterEach(() => {
  globalThis.createImageBitmap = mapas;
});
const laImagen = () => host.querySelector<HTMLImageElement>('img');
const elDeQuitar = () => host.querySelector<HTMLButtonElement>('[data-quitar-imagen]');

test('en un campo de imagen se elige una, se ve encajada y se puede quitar', async () => {
  conMapa(() => Promise.resolve({ width: 40, height: 40, close: () => undefined }));
  pintar({ campos: [foto(false)] });
  let abierto = 0;
  host.querySelector<HTMLInputElement>('[data-imagen-de="foto"]')!.click = () => void abierto++;
  expect(en(40).getAttribute('aria-label')).toBe('foto: Elegir una imagen');
  pulsar(en(40));
  expect(abierto).toBe(1);
  expect([elDeQuitar(), laImagen(), relleno.hayCambios()]).toEqual([null, null, false]);
  const vacio = () => [en(40).querySelector('svg') !== null, /bg-accent/.test(en(40).className)];
  expect(vacio()).toEqual([true, true]);

  await elegirFichero(Uint8Array.from(PNG));
  expect(relleno.imagenes()).toEqual({ foto: PNG.toString('base64') });
  expect([relleno.hayCambios(), relleno.cambios()]).toEqual([true, {}]);
  // En un hueco de 80 × 16 puntos cabe a 16 × 16, centrada; a zoom 2, el doble.
  const { left, bottom, width, height } = laImagen()!.style;
  expect([left, bottom, width, height]).toEqual(['64px', '0px', '32px', '32px']);
  const hueco = laImagen()!.parentElement!.style;
  expect([hueco.left, hueco.bottom, hueco.width, hueco.height]).toEqual([
    '20px',
    '4px',
    '160px',
    '32px',
  ]);
  expect(hueco.backgroundColor).toBe('#ffff00');
  expect(vacio()).toEqual([false, false]);

  lanzar(en(40), 'focusin');
  pulsar(elDeQuitar()!);
  expect(document.activeElement).toBe(en(40));
  // El documento no traía ninguna: no hay nada que guardar.
  expect([laImagen(), elDeQuitar(), relleno.imagenes(), relleno.hayCambios()]).toEqual([
    null,
    null,
    {},
    false,
  ]);
});

test('la imagen que ya trae el documento se quita, también con el teclado', () => {
  pintar({ campos: [foto(true)] });
  expect(host.querySelector('[style*="background-color"]')).toBeNull();
  act(
    () => void en(40).dispatchEvent(new KeyboardEvent('keydown', { key: 'Delete', bubbles: true })),
  );
  expect([relleno.imagenes(), relleno.hayCambios()]).toEqual([{ foto: '' }, true]);
  // Lo que hay dibujado se tapa con el fondo del campo.
  expect(host.querySelector('[style*="background-color"]')).not.toBeNull();
  act(() => relleno.descartar());
  expect([relleno.imagenes(), relleno.hayCambios()]).toEqual([{}, false]);
});

test('la imagen elegida mientras se guarda queda por guardar y se ve al releer', () => {
  const [una, otra] = ['una', 'otra'].map((x) => ({ url: `data:,${x}`, ancho: 1, alto: 1 }));
  const [vacio, lleno] = [foto(false), foto(true)];
  pintar({ campos: [vacio] });
  act(() => relleno.ponerImagen(vacio, una!));
  relleno.guardando(relleno.cambios());
  pintar({ campos: [lleno] });
  expect([relleno.hayCambios(), relleno.imagenes(), laImagen()]).toEqual([false, {}, null]);

  // Se elige otra mientras la primera viaja al servidor: al volver el documento sigue pendiente.
  act(() => relleno.ponerImagen(lleno, una!));
  relleno.guardando(relleno.cambios());
  act(() => relleno.ponerImagen(lleno, otra!));
  pintar({ campos: [foto(true)] });
  expect([relleno.hayCambios(), relleno.imagenes(), laImagen()?.getAttribute('src')]).toEqual([
    true,
    { foto: 'otra' },
    'data:,otra',
  ]);

  // Si el guardado falla, lo pendiente no se pierde.
  relleno.guardando(null);
  pintar({ campos: [foto(true)] });
  expect([relleno.hayCambios(), relleno.imagenes()]).toEqual([true, { foto: 'otra' }]);
});

test('la imagen quitada mientras se guarda queda por quitar al releer', () => {
  const una = { url: 'data:,una', ancho: 1, alto: 1 };
  const [vacio, lleno] = [foto(false), foto(true)];
  // Quitada cuando el documento aún no la tenía: al leerlo ya la tiene y toca borrarla.
  pintar({ campos: [vacio] });
  act(() => relleno.ponerImagen(vacio, una));
  relleno.guardando(relleno.cambios());
  act(() => relleno.ponerImagen(vacio, null));
  pintar({ campos: [lleno] });
  expect([
    relleno.hayCambios(),
    relleno.imagenes(),
    laImagen(),
    host.querySelector('[style*="background-color"]') !== null,
  ]).toEqual([true, { foto: '' }, null, true]);
});

test('sin fondo, detrás de la imagen se ve el papel, salvo que haya otra que tapar', async () => {
  conMapa(() => Promise.resolve({ width: 40, height: 40, close: () => undefined }));
  const detras = async (hay: boolean) => {
    const c = foto(hay);
    delete c.sitios![0]!.fondo;
    pintar({ campos: [c] });
    await elegirFichero(Uint8Array.from(PNG));
    return laImagen()!.parentElement!.style.backgroundColor;
  };
  expect(await detras(false)).toBe('transparent');
  expect(await detras(true)).toBe('#ffffff');
});

test('una imagen que no se puede leer se dice en su campo, y deja la que hubiera', async () => {
  conMapa(() => Promise.reject(new Error('no es una imagen')));
  pintar({ campos: [foto(false)] });
  await elegirFichero(new Uint8Array([1, 2, 3]));
  expect(host.querySelector('[role="alert"]')!.textContent).toBe('No se pudo leer la imagen');
  expect(relleno.hayCambios()).toBe(false);
});

test('en el panel, la imagen se elige, se ve y se quita', async () => {
  conMapa(() => Promise.resolve({ width: 40, height: 40, close: () => undefined }));
  const Panel = ({ c }: { c: Campo[] }) => {
    const r = useRelleno(c, { ...FUENTE, local: true }, '');
    useLayoutEffect(() => {
      relleno = r;
    });
    return (
      <CampoConImagen id="campo-foto" campo={c[0]!} relleno={r} onIrA={() => undefined} t={t} />
    );
  };
  const botones = () => [...host.querySelectorAll('button')].map((b) => b.textContent);
  const c = [foto(false)];
  act(() => render(<Panel c={c} />, host));
  expect(botones()).toEqual(['Página 1', 'Elegir una imagen']);
  await elegirFichero(Uint8Array.from(PNG));
  expect(laImagen()!.src).toBe(`data:image/png;base64,${PNG.toString('base64')}`);
  expect(botones()).toEqual(['Página 1', 'Elegir una imagen', 'Eliminar imagen']);
  pulsar([...host.querySelectorAll('button')].at(-1)!);
  expect([laImagen(), relleno.hayCambios()]).toEqual([null, false]);
  const fija = [{ ...foto(true), solo_lectura: true }];
  act(() => render(<Panel c={fija} />, host));
  expect(botones()).toEqual(['Página 1', 'Elegir una imagen']);
});

test('los campos en la página usan la fuente y estilo de /DA de su sitio', () => {
  const conLetra: Campo[] = [
    campo('serif', {
      sitios: [
        sitio(1, { fuente: 'Times-BoldItalic', remate: true, negrita: true, cursiva: true }),
      ],
    }),
    campo('mono', {
      sitios: [sitio(2, { ancho_fijo: true })],
    }),
    campo('normal', { sitios: [sitio(3)] }),
  ];
  pintar({ campos: conLetra });
  const serif = host.querySelector<HTMLInputElement>('[data-campo="serif"]')!;
  const mono = host.querySelector<HTMLInputElement>('[data-campo="mono"]')!;
  const normal = host.querySelector<HTMLInputElement>('[data-campo="normal"]')!;
  expect(serif.style.fontFamily).toContain('Times');
  expect(serif.style.fontFamily).toContain('serif');
  expect(serif.style.fontWeight).toBe('700');
  expect(serif.style.fontStyle).toBe('italic');
  expect(mono.style.fontFamily).toContain('monospace');
  expect(normal.style.fontFamily).toBe('Arial, Helvetica, sans-serif');
});
