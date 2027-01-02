/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Ver las páginas como saldrán impresas: el panel «Imprenta» con una hoja al lado, y un motor que
 * contesta planchas de dos por dos.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { render } from 'preact';
import { useLayoutEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { docsT } from '../i18n';
import { bytesABase64 } from '../lib/base64';
import { ErrorPDF, type Contenido, type Pagina } from './api';
import type { FuentePdf } from './fuente';
import type { OpcionesDeImprenta } from './imprenta';
import { PanelDeImprenta } from './PanelDeImprenta';
import type { OpcionesDeTintas, TintasDeLaPagina } from './tintas';
import { FranjaDeTintas, TintasDeLaHoja } from './TintasEnPagina';
import { VistaContext, type VistaPdf } from './vista';
import { crearTintas, hojaDe, SIN_TINTAS, useTintas, type HojaSeparada } from './vistaEnTintas';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
const PUESTA = t('pdf.press.view');
const PAPEL = t('pdf.poster.paper');
const NBSP = '\u00a0';

/** Los que miran si cada hoja se ve, para decírselo desde la prueba. */
let miradores: ((seVe: boolean) => void)[];
/** El primer punto de lo último que se pintó, y cuántas veces se ha pintado. */
let pintado: { primero: string; veces: number };
let pedidas: OpcionesDeTintas[];
let claves: (string | undefined)[];
let limites: OpcionesDeImprenta[];
let contesta: (o: OpcionesDeTintas) => Promise<TintasDeLaPagina>;
let tintas: ReturnType<typeof crearTintas>;
let alVer: number;
let host: HTMLDivElement;
let antes: { observador: unknown; contexto: unknown; imagen: unknown };

const plano = async (puntos: number[]) =>
  bytesABase64(
    new Uint8Array(
      await new Response(
        new Blob([Uint8Array.from(puntos)]).stream().pipeThrough(new CompressionStream('deflate')),
      ).arrayBuffer(),
    ),
  );
// Lado 2: las dieciséis esquinas del cubo. La que solo tiene cian es roja, para reconocerla.
const papel = Uint8Array.from({ length: 48 }, (_, i) => (i < 24 ? 255 : i % 3 === 0 ? 200 : 0));
const PUNTOS: Record<string, number[]> = {
  Cyan: [255, 0, 0, 0],
  Magenta: [255, 0, 0, 0],
  Yellow: [255, 0, 51, 0],
  Black: [255, 0, 102, 0],
  'PANTONE 485 C': [0, 255, 0, 0],
};
const separada = async (nombres = Object.keys(PUNTOS)): Promise<TintasDeLaPagina> => ({
  ancho: 2,
  alto: 2,
  lado: 2,
  papel: bytesABase64(papel),
  tope: 330,
  tintas: await Promise.all(
    nombres.map(async (nombre) => ({
      nombre,
      directa: nombre.startsWith('PANTONE'),
      pasos: bytesABase64(Uint8Array.from([255, 255, 255, 213, 43, 30])),
      plano: await plano(PUNTOS[nombre]!),
    })),
  ),
});

const fuente = {
  comprobarImprenta: (o: OpcionesDeImprenta) => {
    limites.push(o);
    return Promise.resolve({
      paginas: 3,
      limites: { ppp: 225, ppplinea: 550, sangre: 3, margen: 3, tinta: 330 },
      ancho: 210,
      alto: 297,
      tintas: [{ nombre: 'Cyan', paginas: 3 }],
      problemas: null,
    });
  },
  tintas: (o: OpcionesDeTintas, clave?: string) => {
    pedidas.push(o);
    claves.push(clave);
    return contesta(o);
  },
} as unknown as FuentePdf;
const contenido = { total: 3, huella: {}, paginas: [] } as unknown as Contenido;
const hojaN = (numero: number) => ({ numero, ancho: 200, alto: 100 }) as Pagina;

const esperar = (ms = 15) => act(async () => void (await new Promise((r) => setTimeout(r, ms))));
const montar = async ({
  zoom = 1,
  giro = 0,
  panel = true,
  hojas = [2],
  suyo = contenido,
  clave = 'k',
} = {}) => {
  await act(() =>
    render(
      <VistaContext.Provider value={{ tintas } as unknown as VistaPdf}>
        <FranjaDeTintas tintas={tintas} locale="es" t={t} />
        {panel && (
          <PanelDeImprenta
            fuente={fuente}
            clave={clave}
            contenido={suyo}
            onVer={() => undefined}
            pagina={2}
            onVerEnTintas={() => alVer++}
            onAplicar={() => Promise.resolve(true)}
            trabajando={false}
            locale="es"
            t={t}
          />
        )}
        {hojas.map((n) => (
          <div key={n} data-hoja={n}>
            <TintasDeLaHoja
              tintas={tintas}
              pagina={hojaN(n)}
              zoom={zoom}
              giro={giro}
              locale="es"
              t={t}
            />
          </div>
        ))}
      </VistaContext.Provider>,
      host,
    ),
  );
  await esperar();
};
const casilla = (rotulo: string) =>
  [...host.querySelectorAll('label')]
    .find((l) => l.textContent?.trim() === rotulo)!
    .querySelector<HTMLInputElement>('input')!;
const marcar = async (rotulo: string) => {
  await act(() => casilla(rotulo).click());
  await esperar();
};
const encender = async (cual?: Parameters<typeof montar>[0]) => {
  await montar(cual);
  await marcar(PUESTA);
  await act(() => miradores.forEach((seVe) => seVe(true)));
  await esperar();
};
const lienzo = (n = 2) => host.querySelector<HTMLCanvasElement>(`[data-hoja="${n}"] canvas`)!;
const hoja = (n = 2) => host.querySelector<HTMLElement>(`[data-hoja="${n}"]`)!;
const medidas = () =>
  Object.fromEntries(
    [...host.querySelectorAll<HTMLElement>('[data-medida]')].map((x) => [
      x.dataset.medida,
      x.textContent,
    ]),
  );
const puntero = (tipo: string, x: number, y: number, mas: object = {}) =>
  act(
    () =>
      void hoja().dispatchEvent(
        new PointerEvent(tipo, { clientX: x, clientY: y, detail: 1, bubbles: true, ...mas }),
      ),
  );
const poner = async (campo: HTMLInputElement | HTMLSelectElement, valor: string) => {
  await act(() => {
    campo.value = valor;
    campo.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await esperar();
};
const campoDe = (rotulo: string) =>
  [...host.querySelectorAll('label')]
    .find((l) => l.textContent?.includes(rotulo))!
    .querySelector<HTMLInputElement>('input,select')!;

beforeEach(() => {
  [miradores, pedidas, claves, limites, alVer] = [[], [], [], [], 0];
  pintado = { primero: '', veces: 0 };
  contesta = () => separada();
  tintas = crearTintas();
  antes = {
    observador: globalThis.IntersectionObserver,
    contexto: HTMLCanvasElement.prototype.getContext,
    imagen: globalThis.ImageData,
  };
  Object.assign(globalThis, {
    IntersectionObserver: class {
      constructor(avisar: (v: { isIntersecting: boolean }[]) => void) {
        miradores.push((seVe) => avisar([{ isIntersecting: seVe }]));
      }
      observe() {}
      disconnect() {}
    },
    ImageData: class {
      constructor(public data: Uint8ClampedArray) {}
    },
  });
  HTMLCanvasElement.prototype.getContext = (() => ({
    putImageData: ({ data }: { data: Uint8ClampedArray }) => {
      pintado = { primero: [...data.subarray(0, 3)].join(), veces: pintado.veces + 1 };
    },
  })) as never;
  host = document.createElement('div');
  document.body.append(host);
});
afterEach(async () => {
  await act(() => render(null, host));
  host.remove();
  Object.assign(globalThis, { IntersectionObserver: antes.observador, ImageData: antes.imagen });
  HTMLCanvasElement.prototype.getContext = antes.contexto as never;
});

test('se pide lo que se ve, al tamaño de la pantalla, y se pinta encima', async () => {
  await montar({ zoom: 1.5 });
  expect(lienzo()).toBeNull();
  await marcar(PUESTA);
  expect(alVer).toBe(1);
  // Aún no se sabe si la hoja se ve.
  expect(pedidas).toEqual([]);
  expect(host.textContent).toContain(t('pdf.working'));
  await act(() => miradores[0]!(true));
  await esperar();
  expect(pedidas).toEqual([
    {
      pagina: 2,
      escala: 1.5 * window.devicePixelRatio,
      condicion: undefined,
      perfil: undefined,
      anotaciones: 'sin-comentarios',
      sobreimpresion: undefined,
    },
  ]);
  expect(host.textContent).not.toContain(t('pdf.working'));
  expect([lienzo().width, lienzo().height]).toEqual([2, 2]);
  expect(lienzo().dataset.tintas).toBe('puestas');
  // Todas las del primer punto: la última esquina del papel.
  expect(pintado).toEqual({ primero: '200,0,0', veces: 1 });
  expect(host.textContent).toContain(t('pdf.press.view.on', { name: t('pdf.press.paper.coated') }));
  // La que deja de verse se suelta, y al volver se pide otra vez.
  await act(() => miradores[0]!(false));
  expect(lienzo().width).toBe(0);
  expect(tintas.leer().hojas.size).toBe(0);
  await act(() => miradores[0]!(true));
  await esperar();
  expect(pedidas).toHaveLength(2);
});

test('quitar una tinta no vuelve a pedir nada', async () => {
  await encender();
  const nombres = ['cyan', 'magenta', 'yellow', 'black'] as const;
  for (const x of nombres) await marcar(t(`pdf.press.ink.${x}`));
  expect(pintado.primero).toBe('255,255,255');
  expect(pedidas).toHaveLength(1);
  await marcar(t('pdf.press.ink.cyan'));
  expect(tintas.leer().quitadas).toEqual(new Set(['Magenta', 'Yellow', 'Black']));
  expect(casilla('PANTONE 485 C').checked).toBe(true);
  const muestras = [...host.querySelectorAll<HTMLElement>('li [aria-hidden="true"]')];
  expect(muestras.some((m) => m.style.background.includes('213'))).toBe(true);
});

test('la sobreimpresión y el papel se vuelven a pedir, y no vale lo que llegue tarde', async () => {
  await encender();
  await marcar(t('pdf.press.view.overprint'));
  await esperar(220);
  expect(pedidas.at(-1)).toMatchObject({ sobreimpresion: '0' });
  const lentas: ((x: TintasDeLaPagina) => void)[] = [];
  contesta = () => new Promise((r) => lentas.push(r));
  await poner(campoDe(PAPEL), 'ifra26');
  await esperar(220);
  await poner(campoDe(PAPEL), 'fogra47');
  await esperar(220);
  expect(pedidas.slice(-2).map((x) => x.condicion)).toEqual(['ifra26', 'fogra47']);
  // Mientras llega sigue puesta la de antes, y se dice que se está en ello.
  expect(lienzo().width).toBe(2);
  expect(host.textContent).toContain(t('pdf.working'));
  lentas[1]!(await separada(['Cyan']));
  await esperar();
  lentas[0]!(await separada());
  await esperar();
  expect(host.querySelectorAll('li [aria-hidden="true"]')).toHaveLength(1);
});

test('donde hay demasiada tinta se marca, y se dice cuánta', async () => {
  await encender();
  await marcar(t('pdf.press.view.limit'));
  expect(pintado.primero).toBe('255,0,0');
  expect(host.textContent).toContain(t('pdf.press.view.max', { n: `400${NBSP}%` }));
  expect(host.textContent).toContain(t('pdf.press.view.over', { n: `25${NBSP}%` }));
  const tope = campoDe(t('pdf.press.limit.ink'));
  expect(tope.value).toBe('330');
  await poner(tope, '400');
  // Es el mismo con que se comprueba el documento.
  expect(limites.at(-1)).toMatchObject({ tinta: 400 });
  expect(pintado.primero).toBe('200,0,0');
  const pasa = t('pdf.press.view.over', { n: '|' }).split('|')[0]!;
  expect(host.textContent).not.toContain(pasa);
  // Cuentan solo las que se ven.
  await poner(campoDe(t('pdf.press.limit.ink')), '300');
  expect(pintado.primero).toBe('255,0,0');
  await marcar(t('pdf.press.ink.cyan'));
  expect(pintado.primero).not.toBe('255,0,0');
  expect(host.textContent).toContain(t('pdf.press.view.max', { n: `300${NBSP}%` }));
  expect(pedidas).toHaveLength(1);
});

test('bajo el puntero, cuánta hay de cada una; al pulsar se queda', async () => {
  await encender();
  hoja().getBoundingClientRect = () => new DOMRect(100, 50, 200, 100);
  expect(medidas()).toEqual({ suma: t('pdf.press.view.point') });
  await puntero('pointermove', 110, 140);
  const abajo = { Cyan: '0', Magenta: '0', Yellow: '20', Black: '40', 'PANTONE 485 C': '0' };
  const con = (x: Record<string, string>) =>
    Object.fromEntries(Object.entries(x).map(([k, v]) => [k, `${v}${NBSP}%`]));
  expect(medidas()).toEqual({ ...con(abajo), suma: `Total60${NBSP}%` });
  await marcar(t('pdf.press.ink.black'));
  expect(medidas().suma).toBe(`Total20${NBSP}%`);
  await puntero('pointerleave', 0, 0);
  expect(medidas()).toEqual({ suma: t('pdf.press.view.point') });
  // El dedo no pasa por encima: toca. Y un clic que no dice dónde no cuenta.
  await puntero('pointermove', 110, 60, { pointerType: 'touch' });
  await puntero('click', 0, 0, { detail: 0 });
  expect(medidas()).toEqual({ suma: t('pdf.press.view.point') });
  await puntero('click', 290, 60);
  expect(medidas()['PANTONE 485 C']).toBe(`100${NBSP}%`);
  await puntero('pointermove', 110, 60);
  expect(medidas().Cyan).toBe(`100${NBSP}%`);
  await puntero('pointerleave', 0, 0);
  expect(medidas()['PANTONE 485 C']).toBe(`100${NBSP}%`);
  const mira = host.querySelector<HTMLElement>('[data-mira="puesta"]')!;
  expect(mira.style.left).toBe('95%');
});

test('con la vista girada, el punto es el de la página', async () => {
  // Arriba a la derecha de la hoja como se ve, según cuánto se haya girado.
  for (const [giro, cual] of [
    [90, 'Cyan'],
    [270, undefined],
    [180, 'Black'],
  ] as const) {
    tintas = crearTintas();
    miradores = [];
    await act(() => render(null, host));
    await encender({ giro });
    hoja().getBoundingClientRect = () => new DOMRect(0, 0, 100, 200);
    await puntero('pointermove', 90, 10);
    const hay = Object.entries(medidas()).filter(([k, v]) => k !== 'suma' && v !== `0${NBSP}%`);
    expect(hay.some(([k]) => k === cual)).toBe(cual !== undefined);
    expect(hay.length > 0).toBe(cual !== undefined);
  }
});

test('la mira se mueve con las flechas, y lo que mide se dice', async () => {
  const pasan: string[] = [];
  host.addEventListener('keydown', (e) => pasan.push(e.key));
  await encender();
  const mira = host.querySelector<HTMLButtonElement>('[data-mira]')!;
  await act(() => mira.focus());
  expect(tintas.leer().fijo).toEqual({ pagina: 2, x: 0.5, y: 0.5 });
  const tecla = (key: string, mas: object = {}) =>
    act(
      () => void mira.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, ...mas })),
    );
  await tecla('ArrowLeft');
  await tecla('ArrowUp', { shiftKey: true });
  const { x, y } = tintas.leer().fijo!;
  expect([x, y].map((n) => Math.round(n * 1000))).toEqual([490, 300]);
  expect(host.querySelector('.sr-only[role="status"]')!.textContent).toBe(
    `Cian 100${NBSP}%, Magenta 100${NBSP}%, Amarillo 100${NBSP}%, Negro 100${NBSP}%, Total 400${NBSP}%`,
  );
  await tecla('Escape');
  await tecla('ArrowLeft', { altKey: true });
  expect(pasan).toEqual(['Escape', 'ArrowLeft']);
  for (let i = 0; i < 9; i++) await tecla('ArrowUp', { shiftKey: true });
  expect(tintas.leer().fijo!.y).toBe(0);
  await montar({ giro: 90 });
  await tecla('ArrowUp', { shiftKey: true });
  expect(Math.round(tintas.leer().fijo!.x * 1000)).toBe(390);
  await act(() => mira.blur());
  expect(host.querySelector('.sr-only[role="status"]')).toBeNull();
});

test('si una página no se puede separar se dice, y se vuelve a intentar', async () => {
  contesta = () => Promise.reject(new ErrorPDF('x', 'pdf_print_profile'));
  await encender();
  expect(host.querySelector('[role="alert"]')!.textContent).toContain(t('pdf.error.press.profile'));
  expect(host.textContent).not.toContain(t('pdf.working'));
  expect(lienzo().width).toBe(0);
  contesta = () => separada();
  await act(() =>
    [...host.querySelectorAll('button')].find((b) => b.textContent === t('pdf.retry'))!.click(),
  );
  await esperar();
  expect(host.querySelector('[role="alert"]')).toBeNull();
  expect(lienzo().width).toBe(2);
  // La que ya estaba puesta, para otro papel, no se queda como si valiera.
  contesta = () => Promise.reject(new ErrorPDF('x', 'pdf_print_profile'));
  await poner(campoDe(PAPEL), 'ifra26');
  await esperar(220);
  expect(host.querySelector('[role="alert"]')).not.toBeNull();
  expect(lienzo().width).toBe(0);
});

test('otro contenido del documento se vuelve a separar, con su contraseña', async () => {
  await encender({ clave: 'la suya' });
  expect(claves).toEqual(['la suya']);
  await montar({ clave: 'la suya', suyo: { ...contenido } });
  await esperar(220);
  expect(claves).toEqual(['la suya', 'la suya']);
});

test('con el perfil de quien lo imprime, se separa con él', async () => {
  await encender();
  const f = host.querySelector<HTMLInputElement>('input[type="file"]')!;
  Object.defineProperty(f, 'files', { value: [new File(['icc'], 'prensa.icc')] });
  await act(() => void f.dispatchEvent(new Event('change', { bubbles: true })));
  await esperar(220);
  expect(pedidas.at(-1)).toMatchObject({ perfil: btoa('icc'), condicion: undefined });
  expect(tintas.leer().papel).toBe('prensa.icc');
});

test('donde el panel tapa la página, la franja dice lo que se mide', async () => {
  const deVerdad = window.matchMedia;
  const consultas: string[] = [];
  window.matchMedia = ((consulta: string) => {
    consultas.push(consulta);
    return { matches: consulta === '(width < 64rem)', addEventListener: () => undefined };
  }) as unknown as typeof window.matchMedia;
  try {
    await encender();
    const dicho = () => host.querySelector('[role="status"]')!.textContent;
    const siempre = t('pdf.press.view.on', { name: tintas.leer().papel });
    expect(dicho()).toBe(siempre);
    await act(() => tintas.poner({ fijo: { pagina: 2, x: 0.1, y: 0.1 } }));
    expect(dicho()).toBe(
      `${t('pdf.press.ink.cyan')} 100${NBSP}%, ${t('pdf.press.ink.magenta')} 100${NBSP}%, ` +
        `${t('pdf.press.ink.yellow')} 100${NBSP}%, ${t('pdf.press.ink.black')} 100${NBSP}%, ` +
        `${t('sheet.total')} 400${NBSP}%`,
    );
    // Ni dos veces con el teclado.
    await act(() => host.querySelector<HTMLButtonElement>('[data-mira]')!.focus());
    expect(host.querySelector('.sr-only[role="status"]')).toBeNull();
    // Con el panel al lado, no.
    window.matchMedia = deVerdad;
    await act(() => render(null, host));
    await encender();
    await act(() => tintas.poner({ fijo: { pagina: 2, x: 0.1, y: 0.1 } }));
    expect(dicho()).toBe(siempre);
  } finally {
    window.matchMedia = deVerdad;
  }
});

test('se deja desde la franja y al irse del panel', async () => {
  await encender();
  await marcar(t('pdf.press.ink.cyan'));
  await marcar(t('pdf.press.view.limit'));
  await marcar(PUESTA);
  // Al volver a ponerla están todas.
  expect(tintas.leer()).toMatchObject({ quitadas: new Set(), marcar: false });
  await marcar(PUESTA);
  await act(() =>
    host.querySelector<HTMLButtonElement>(`[aria-label="${t('pdf.press.view.stop')}"]`)!.click(),
  );
  expect(lienzo()).toBeNull();
  await puntero('pointermove', 1, 1);
  expect(tintas.leer().bajo).toBeNull();
  expect(casilla(PUESTA).checked).toBe(false);
  await marcar(PUESTA);
  expect(lienzo()).not.toBeNull();
  await montar({ panel: false });
  expect(lienzo()).toBeNull();
  expect(tintas.leer()).toEqual(SIN_TINTAS);
});

test('las tintas de todas las hojas que se ven salen juntas', async () => {
  contesta = (o) => separada(o.pagina === 2 ? ['Cyan'] : ['Cyan', 'PANTONE 485 C']);
  await encender({ hojas: [2, 3] });
  expect(pedidas.map((x) => x.pagina)).toEqual([2, 3]);
  expect([...host.querySelectorAll('li')].map((x) => x.textContent)).toEqual([
    t('pdf.press.ink.cyan'),
    'PANTONE 485 C',
  ]);
});

test('de una página abierta dos veces vale la que ya está separada', () => {
  const hecha = { pagina: 2, tintas: {} } as unknown as HojaSeparada;
  const con = (...hojas: HojaSeparada[]) =>
    hojaDe({ ...SIN_TINTAS, hojas: new Map(hojas.map((h) => [{}, h])) }, 2);
  expect(con({ pagina: 3, tintas: hecha.tintas }, { pagina: 2 }, hecha)).toBe(hecha);
  expect(con({ pagina: 3, tintas: hecha.tintas })).toBeUndefined();
  expect(con({ pagina: 2, fallo: 'x' })).toEqual({ pagina: 2, fallo: 'x' });
});

test('se oye lo que cambia, también mientras se monta, y se deja de oír', async () => {
  function DePaso() {
    useLayoutEffect(() => tintas.poner({ papel: 'periódico' }), []);
    return null;
  }
  function Quien() {
    return (
      <p>
        {useTintas(tintas, (e) => e.papel)}
        <DePaso />
      </p>
    );
  }
  await act(() => render(<Quien />, host));
  expect(host.textContent).toBe('periódico');
  let veces = 0;
  const dejar = tintas.oir(() => veces++);
  tintas.poner({ marcar: true });
  dejar();
  tintas.poner({ marcar: false });
  expect(veces).toBe(1);
});

test('a 6400 % de zoom acota la escala de tintas para no pedir bitmaps descomunales', async () => {
  await montar({ zoom: 85.333333 });
  await marcar(PUESTA);
  await act(() => miradores[0]!(true));
  await esperar();
  expect(pedidas).toHaveLength(1);
  expect(pedidas[0]!.escala).toBe(8);
});
