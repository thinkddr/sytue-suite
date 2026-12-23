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
import { CampoEditable, problemaDeCampo } from './Paneles';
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
const VACIO: FormularioCalculado = { valores: {}, visibles: {} };

function Pantalla(p: {
  campos: Campo[];
  enfocar?: number;
  apagado?: boolean;
  resaltar?: boolean;
  t?: typeof t;
}) {
  const r = useRelleno(p.campos, FUENTE, '');
  useLayoutEffect(() => {
    relleno = r;
  });
  return (
    <CamposEnPagina
      pagina={pagina}
      zoom={2}
      campos={camposPorPagina(p.campos).get(0) ?? []}
      relleno={r}
      resaltar={p.resaltar ?? true}
      apagado={p.apagado ?? false}
      enfocar={p.enfocar ?? null}
      onEnfocado={() => enfocados++}
      onFirmar={(c) => firmados.push(c.nombre)}
      onIrA={(n) => idas.push(n)}
      problema={(c) => problemaDeCampo(c, r, t)}
      t={p.t ?? t}
    />
  );
}
const FUENTE = {
  calcular: (v: Record<string, string>) => {
    pedidos.push(v);
    return respuesta();
  },
};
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
  [pedidos, firmados, enfocados, idas] = [[], [], 0, []];
  respuesta = () => Promise.resolve(VACIO);
});
afterEach(() => {
  act(() => render(null, host));
  host.remove();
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

test('el foco va al campo pedido, y con el documento releído se empieza de nuevo', () => {
  pintar({ enfocar: 5 });
  expect(document.activeElement).toBe(en(5));
  expect(enfocados).toBe(1);
  escribir(en(1), '7');
  pintar({ campos: [...campos] });
  expect(relleno.cambios()).toEqual({});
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
