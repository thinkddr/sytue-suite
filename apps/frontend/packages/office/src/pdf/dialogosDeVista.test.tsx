/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LO QUE MANDA CADA DIÁLOGO NUEVO: el organizador, dividir, recomponer, las opciones de
 * una capa, el recorte, los sellos y las imágenes. El motor lee estos mismos campos
 * (`apps/nucleo/pdf`, `page_operation_test.go` y `layer_operation_test.go`).
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, beforeEach, expect, spyOn, test } from 'bun:test';
import { render, type ComponentChildren } from 'preact';
import { useEffect } from 'preact/hooks';
import { act } from 'preact/test-utils';
import { DialogosDelEditor } from '@sytue/ui';
import { docsT } from '../i18n';
import type { Campo, CamposDeLoMarcado, Contenido } from './api';
import { camposPorPagina } from './CamposEnPagina';
import { DialogoDeSello } from './DialogoDeSello';
import { Dividir, Recomponer } from './DialogosDePaginas';
import { FuenteContext, type FuentePdf } from './fuente';
import { ImagenesDelDocumento } from './ImagenesDelDocumento';
import { OrdenDeCampos } from './OrdenDeCampos';
import { RepetirCampos } from './RepetirCampos';
import { OrganizadorDePaginas } from './OrganizadorDePaginas';
import { Dialogos } from './Paneles';
import { RecuentoDePalabras } from './RecuentoDePalabras';
import { ResumenDeComentarios } from './ResumenDeComentarios';
import { RotulosDePagina } from './RotulosDePagina';
import { Transiciones } from './Transiciones';
import { TOPE_SIN_MARGENES, type CapaPuesta } from './visor';
import { useVistaPdf, VistaContext, type VistaPdf } from './vista';

if (typeof document === 'undefined') GlobalRegistrator.register();

const t = docsT('es');
let host: HTMLDivElement;
let pedidos: Record<string, unknown>[];
let cerrado: number;
/** Los que el motor rechaza, por su orden. */
let fallan: number[];

beforeEach(() => {
  localStorage.clear();
  pedidos = [];
  cerrado = 0;
  fallan = [];
  puestas = () => Promise.resolve({ capas: null });
  conClave = [];
  host = document.createElement('div');
  document.body.appendChild(host);
});
afterEach(() => {
  act(() => render(null, host));
  document.body.innerHTML = '';
});

const contenido = (total: number, cambios: Partial<Contenido> = {}): Contenido =>
  ({
    paginas: Array.from({ length: total }, (_, i) => ({
      numero: i + 1,
      ancho: 600,
      alto: 800,
      rotacion: 0,
      caja: [0, 0, 600, 800],
    })),
    total,
    indice: null,
    permisos: { Copiar: true },
    ...cambios,
  }) as unknown as Contenido;

const comunes = (c: Contenido) => ({
  t,
  contenido: c,
  onAplicar: (
    cuerpo: Record<string, unknown>,
    _aviso?: string,
    alFallar?: (e: unknown) => void,
  ) => {
    pedidos.push(cuerpo);
    const falla = fallan.includes(pedidos.length);
    if (falla) alFallar?.(new Error('red'));
    return Promise.resolve(!falla);
  },
  onCerrar: () => void cerrado++,
  trabajando: false,
});
const montar = (hijo: ComponentChildren): void => void act(() => render(hijo, host));

function control<T extends HTMLElement = HTMLInputElement>(texto: string): T {
  // El rótulo exacto: «Páginas» no es «Páginas por hoja». El de una casilla va detrás.
  const rotulo = [...document.querySelectorAll('label')].find((l) =>
    [...l.childNodes].some((n) => n.nodeType === 3 && n.textContent?.trim() === texto),
  );
  const c = rotulo?.querySelector('input,textarea,select');
  if (!c) throw new Error(`no hay «${texto}»`);
  return c as unknown as T;
}
async function escribir(texto: string, valor: string): Promise<void> {
  const c = control(texto);
  await act(async () => {
    c.value = valor;
    c.dispatchEvent(new Event(c.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
}
async function marcar(texto: string, si = true): Promise<void> {
  const c = control(texto);
  await act(async () => {
    c.checked = si;
    c.dispatchEvent(new Event('change', { bubbles: true }));
  });
}
const boton = (rotulo: string): HTMLButtonElement => {
  const b = [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (x) => (x.getAttribute('aria-label') ?? x.textContent?.trim()) === rotulo,
  );
  if (!b) throw new Error(`no hay botón «${rotulo}»`);
  return b;
};
const pulsar = (rotulo: string): Promise<void> => act(async () => boton(rotulo).click());
const enviar = (): Promise<void> =>
  act(async () => {
    document
      .querySelector('form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    // Dividir va de fichero en fichero.
    await new Promise((r) => setTimeout(r, 10));
  });
const texto = (): string => document.body.textContent ?? '';

/* --- Organizador ---------------------------------------------------------- */

const cartas = (): HTMLElement[] => [...document.querySelectorAll<HTMLElement>('[data-carta]')];
const orden = (): string =>
  cartas()
    .map((c) => c.textContent?.trim())
    .join(' ');

test('el organizador mueve, gira, duplica y quita, y lo manda todo de una vez', async () => {
  const c = contenido(4);
  montar(<OrganizadorDePaginas {...comunes(c)} svgs={{}} onPedir={() => undefined} />);
  expect(boton(t('pdf.apply')).disabled).toBe(true); // sin cambios no hay nada que hacer
  await act(async () => cartas()[3]!.click());
  await pulsar(t('pdf.organizer.left'));
  expect(orden()).toBe('1 2 4 3');
  await pulsar(t('pdf.view.rotateRight'));
  await pulsar(t('slides.layout.duplicate'));
  expect(orden()).toBe('1 2 4 4 3');
  await act(async () => cartas()[2]!.click()); // suelta la primera de las dos
  await act(async () => {
    // Con el teclado, sobre la carta: una sin elegir se mueve sola.
    cartas()[0]!.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'ArrowRight', altKey: true, bubbles: true }),
    );
  });
  expect(orden()).toBe('2 1 4 4 3');
  await enviar();
  expect(pedidos).toEqual([
    {
      op: 'paginas',
      campos: { op: 'extraer', paginas: '2,1,4,4,3', grados: '0,0,90,90,0' },
      sufijo: t('pdf.suffix.organized'),
    },
  ]);
  expect(cerrado).toBe(1);
});

test('el organizador no deja quedarse sin páginas, y si falla no se pierde lo ordenado', async () => {
  const c = contenido(2);
  montar(<OrganizadorDePaginas {...comunes(c)} svgs={{}} onPedir={() => undefined} />);
  await pulsar(t('pdf.organizer.all'));
  await pulsar(t('pdf.op.borrar'));
  expect(cartas()).toHaveLength(0);
  expect(boton(t('pdf.apply')).disabled).toBe(true);

  act(() => render(null, host));
  fallan = [1];
  montar(<OrganizadorDePaginas {...comunes(c)} svgs={{}} onPedir={() => undefined} />);
  await act(async () => cartas()[1]!.click());
  await pulsar(t('pdf.organizer.left'));
  await enviar();
  expect(cerrado).toBe(0);
  expect(orden()).toBe('2 1');
});

/* --- Dividir --------------------------------------------------------------- */

test('dividir cada tantas páginas: un extraer por trozo, con su número', async () => {
  let dicho = '';
  montar(<Dividir {...comunes(contenido(7))} onHecho={(m) => (dicho = m)} />);
  await escribir(t('pdf.split.pagesPerFile'), '3');
  expect(texto()).toContain(t('pdf.split.count', { n: 3 }));
  await enviar();
  expect(pedidos.map((p) => [p.op, p.campos, p.sufijo])).toEqual([
    ['paginas', { op: 'extraer', paginas: '1-3' }, `1 ${t('pdf.suffix.part')}`],
    ['paginas', { op: 'extraer', paginas: '4-6' }, `2 ${t('pdf.suffix.part')}`],
    ['paginas', { op: 'extraer', paginas: '7' }, `3 ${t('pdf.suffix.part')}`],
  ]);
  expect(dicho).toBe(t('pdf.split.done', { n: 3 }));
  expect(cerrado).toBe(1);
});

test('dividir dice qué trozos no se guardaron, y no admite más ficheros de los que caben', async () => {
  fallan = [2];
  montar(<Dividir {...comunes(contenido(60))} onHecho={() => undefined} />);
  await escribir(t('pdf.split.pagesPerFile'), '1');
  expect(boton(t('pdf.apply')).disabled).toBe(true); // sesenta ficheros
  await escribir(t('pdf.split.how'), 'escritos');
  await escribir(t('pdf.dialog.organizar.pages'), '1-3, 4-10, 11');
  await enviar();
  expect(pedidos).toHaveLength(3);
  expect(texto()).toContain(t('pdf.split.failed', { pages: '4-10' }));
  expect(cerrado).toBe(0);
});

test('dividir un documento firmado pregunta una vez, no una por fichero', async () => {
  const c = contenido(4, { firmas: [{}] } as unknown as Partial<Contenido>);
  montar(
    <>
      <Dividir {...comunes(c)} onHecho={() => undefined} />
      <DialogosDelEditor />
    </>,
  );
  await escribir(t('pdf.split.pagesPerFile'), '2');
  await enviar();
  expect(pedidos).toHaveLength(0);
  expect(texto()).toContain(t('pdf.signatures.invalidate.confirm'));
  await pulsar(t('pdf.signatures.invalidate.apply'));
  await act(async () => new Promise((r) => setTimeout(r, 20)));
  expect(pedidos.map((p) => (p.campos as Record<string, string>).invalidar_firmas)).toEqual([
    '1',
    '1',
  ]);
});

/* --- Recomponer ------------------------------------------------------------- */

test('intercalar, partir, varias por hoja y folleto mandan los campos del motor', async () => {
  const c = contenido(4);
  c.paginas[1]!.ancho = 1200;
  montar(<Recomponer {...comunes(c)} nombre="Plano" />);
  await escribir(t('pdf.recompose.backs'), ' /reversos.pdf ');
  await marcar(t('pdf.recompose.reverse'));
  await enviar();
  await escribir(t('pdf.recompose.what'), 'partir');
  await marcar(t('pdf.recompose.rightFirst'));
  await enviar();
  await escribir(t('pdf.recompose.what'), 'varias');
  // Aplana comentarios y campos: se dice antes de hacerlo.
  expect(texto()).toContain(t('pdf.recompose.flattens'));
  await escribir(t('pdf.recompose.perSheet'), '4');
  await escribir(t('pdf.dialog.organizar.pages'), '1-3');
  await enviar();
  await escribir(t('pdf.recompose.what'), 'folleto');
  await escribir(t('pdf.dialog.organizar.pages'), '');
  await escribir(t('pdf.print.what'), 'solo-pagina');
  await enviar();
  expect(pedidos).toEqual([
    {
      op: 'paginas',
      campos: { op: 'intercalar', invertir: '1' },
      rutas: ['/reversos.pdf'],
      sufijo: t('pdf.suffix.interleaved'),
    },
    {
      op: 'paginas',
      campos: { op: 'partir', corte: '50', derecha: '1' },
      sufijo: t('pdf.suffix.halved'),
    },
    {
      op: 'paginas',
      campos: { op: 'varias', porhoja: '4', paginas: '1-3' },
      sufijo: t('pdf.suffix.sheets'),
    },
    {
      op: 'paginas',
      campos: { op: 'varias', folleto: '1', anotaciones: 'solo-pagina' },
      sufijo: t('pdf.suffix.booklet'),
    },
  ]);
});

test('partir sin páginas dobles lo dice y no manda nada', async () => {
  montar(<Recomponer {...comunes(contenido(3))} nombre="Plano" />);
  await escribir(t('pdf.recompose.what'), 'partir');
  expect(texto()).toContain(t('pdf.recompose.split.none'));
  expect(boton(t('pdf.apply')).disabled).toBe(true);
});

test('el póster dice cuántas hojas pide y manda el papel y el solape en puntos', async () => {
  const c = contenido(3);
  c.paginas[1]!.ancho = 2000;
  montar(<Recomponer {...comunes(c)} nombre="Plano" />);
  await escribir(t('pdf.recompose.what'), 'poster');
  expect(texto()).toContain(t('pdf.recompose.flattens'));
  expect(texto()).toContain(t('pdf.poster.count', { total: 6 + 18 + 6 }));
  await escribir(t('pdf.dialog.organizar.pages'), '3');
  expect(texto()).toContain(t('pdf.poster.count', { total: 6 }));
  await enviar();
  await escribir(t('pdf.poster.scale'), '120');
  await escribir(t('pdf.poster.paper'), '');
  await escribir(t('pdf.poster.overlap'), '0');
  await marcar(t('pdf.poster.marks'), false);
  await marcar(t('pdf.poster.labels'), false);
  await escribir(t('pdf.print.what'), 'sin-comentarios');
  await enviar();
  expect(pedidos).toEqual([
    {
      op: 'paginas',
      campos: {
        op: 'poster',
        escala: '200',
        papel: '595.28,841.89',
        solape: String((5 * 72) / 25.4),
        marcas: '1',
        rotulo: 'Plano · página {pagina} · fila {fila}, columna {columna}',
        paginas: '3',
      },
      sufijo: 'póster',
    },
    {
      op: 'paginas',
      campos: {
        op: 'poster',
        escala: '120',
        solape: '0',
        anotaciones: 'sin-comentarios',
        paginas: '3',
      },
      sufijo: 'póster',
    },
  ]);

  // De un documento larguísimo no se enseñan todas: no se sabe cuántas saldrán.
  montar(<Recomponer {...comunes({ ...c, total: 9 })} nombre="Plano" />);
  await escribir(t('pdf.dialog.organizar.pages'), '');
  expect(texto()).not.toContain('Hojas:');
});

/* --- Etiquetas de página ----------------------------------------------------- */

const tramo = (n: number): HTMLElement =>
  document.querySelectorAll<HTMLElement>('[role="dialog"] li')[n]!;
/** Un campo de la fila: desde, estilo, prefijo o primero. */
async function enTramo(n: number, cual: number, valor: string): Promise<void> {
  const c = tramo(n).querySelectorAll<HTMLInputElement>('input,select')[cual]!;
  await act(async () => {
    c.value = valor;
    c.dispatchEvent(new Event(c.tagName === 'SELECT' ? 'change' : 'input', { bubbles: true }));
  });
}
const deMarcado = { locale: 'es', clave: '', fuente: {} as FuentePdf };

test('el resumen de comentarios va con sus palabras, y sin comentarios no se pide', async () => {
  const anotaciones = [{ tipo: 'Highlight' }, { tipo: 'DeOtroFabricante' }];
  const c = contenido(2, { anotaciones: anotaciones as unknown as Contenido['anotaciones'] });
  montar(<ResumenDeComentarios {...comunes(c)} {...deMarcado} nombre="Contrato" />);
  await enviar();
  await escribir('Qué lleva', 'paginas');
  await escribir('Agrupar por', 'autor');
  await enviar();
  const [lista, conPaginas] = pedidos as { campos: Record<string, string>; sufijo: string }[];
  expect(lista).toMatchObject({ op: 'resumen-comentarios', sufijo: 'comentarios' });
  expect(lista!.campos).toEqual({ agrupar: 'pagina', rotulos: expect.any(String) as string });
  expect(conPaginas!.campos).toMatchObject({ agrupar: 'autor', conpaginas: '1' });
  expect(JSON.parse(lista!.campos.rotulos!)).toMatchObject({
    titulo: 'Comentarios de Contrato',
    pagina: 'Página {n}',
    anonimo: 'Sin firmar',
    sinfecha: 'Sin fecha',
    Highlight: 'Resaltado',
    DeOtroFabricante: 'Comentario',
    Accepted: 'Aceptado',
  });
  expect(cerrado).toBe(2);

  montar(<ResumenDeComentarios {...comunes(contenido(2))} {...deMarcado} nombre="Contrato" />);
  expect(boton(t('pdf.apply')).disabled).toBe(true);
  expect(texto()).toContain(t('pdf.comments.empty'));
});

test('el texto marcado se ve, se copia y se guarda en el formato que se elija', async () => {
  const anotaciones = [{ tipo: 'Highlight' }] as unknown as Contenido['anotaciones'];
  const leidos: CamposDeLoMarcado[] = [];
  let cuantos = 1;
  const fuente = {
    textoMarcado: (campos: CamposDeLoMarcado) => {
      leidos.push(campos);
      return Promise.resolve({ cuantos, texto: cuantos > 0 ? `en ${campos.formato}` : '' });
    },
  } as unknown as FuentePdf;
  const abrir = (c: Contenido) =>
    montar(
      <ResumenDeComentarios {...comunes(c)} {...deMarcado} fuente={fuente} nombre="Contrato" />,
    );
  let copiado = '';
  const portapapeles = navigator.clipboard;
  Object.defineProperty(navigator, 'clipboard', {
    configurable: true,
    value: { writeText: (s: string) => Promise.resolve(void (copiado = s)) },
  });
  const bajado: string[] = [];
  const enlace = spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
    this: HTMLAnchorElement,
  ) {
    bajado.push(this.download);
  });
  try {
    abrir(contenido(2, { anotaciones }));
    await escribir('Qué lleva', 'marcado');
    expect(document.querySelector('pre')!.textContent).toBe('en txt');
    await escribir('Formato', 'csv');
    expect(leidos.map((x) => [x.formato, x.idioma])).toEqual([
      ['txt', 'es'],
      ['csv', 'es'],
    ]);
    expect(JSON.parse(leidos[0]!.rotulos)).toMatchObject({
      Highlight: 'Resaltado',
      '#f9b923': 'Ámbar',
      'columna-texto': 'Texto marcado',
    });
    await act(async () => boton(t('pdf.ai.copy')).click());
    expect(copiado).toBe('en csv');
    expect(texto()).toContain(t('ai.copied'));
    const cerradoAntes = cerrado;
    await enviar();
    expect(bajado).toEqual(['Contrato - Texto marcado.csv']);
    expect(cerrado).toBe(cerradoAntes + 1);
    expect(pedidos).toHaveLength(0);

    cuantos = 0;
    abrir(contenido(2, { anotaciones }));
    await escribir('Qué lleva', 'marcado');
    expect(texto()).toContain(t('pdf.report.marked.none'));
    expect(boton(t('pdf.menu.download')).disabled).toBe(true);
    expect(boton(t('pdf.ai.copy')).disabled).toBe(true);

    const permisos = { Copiar: false, SoloConClaveDeDueno: true } as Contenido['permisos'];
    abrir(contenido(2, { anotaciones, permisos }));
    expect(document.querySelector('option[value="marcado"]')).toBeNull();
  } finally {
    enlace.mockRestore();
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: portapapeles });
  }
});

test('etiquetas: un documento sin ellas empieza por «1, 2, 3» y se le añaden tramos', async () => {
  montar(<RotulosDePagina {...comunes(contenido(6))} paginaActual={3} />);
  expect(document.querySelectorAll('[role="dialog"] li')).toHaveLength(1);
  // Sin cambiar nada no hay nada que aplicar, y no hay etiquetas que quitar.
  expect(boton(t('pdf.apply')).disabled).toBe(true);
  expect(texto()).not.toContain(t('pdf.labels.clear'));
  expect(tramo(0).querySelector('input')!.disabled).toBe(true);
  expect(boton(t('pdf.labels.remove', { n: 1 })).disabled).toBe(true);

  await enTramo(0, 1, 'r');
  await act(async () => boton(t('pdf.labels.add')).click()); // desde la que se mira
  await enTramo(1, 2, 'A-');
  await enTramo(1, 3, '5');
  await act(async () => boton(t('pdf.labels.add')).click()); // y detrás
  await enTramo(2, 1, '');
  expect(tramo(2).querySelectorAll('input')[2]!.disabled).toBe(true);
  await enviar();
  expect(pedidos).toEqual([
    {
      op: 'rotulos',
      datos: [
        { desde: 1, estilo: 'r', prefijo: '', primero: 1 },
        { desde: 3, estilo: 'D', prefijo: 'A-', primero: 5 },
        { desde: 4, estilo: '', prefijo: '', primero: 1 },
      ],
    },
  ]);
  expect(cerrado).toBe(1);
});

/* --- Transiciones ------------------------------------------------------------ */

test('transiciones: sale lo de la página que se mira, y al cambiar de estilo, sus direcciones', async () => {
  const c = contenido(3);
  c.paginas[1]!.transicion = { estilo: 'Wipe', segundos: 2, grados: 270, espera: 5 };
  montar(<Transiciones {...comunes(c)} paginaActual={2} />);
  const [estilo, direccion] = ['pdf.labels.style', 'pdf.trans.direction'] as const;
  expect(control(t(estilo)).value).toBe('Wipe');
  const { options, value } = control<HTMLSelectElement>(t(direccion));
  expect(options[Number(value)]!.textContent).toBe(t('pdf.trans.down'));
  await escribir(t('pdf.dialog.organizar.pages'), '1-2');
  await enviar();

  montar(<Transiciones key="b" {...comunes(c)} paginaActual={2} />);
  await escribir(t(estilo), 'Split');
  expect([...control<HTMLSelectElement>(t(direccion)).options].map((o) => o.textContent)).toEqual([
    'Horizontal · Hacia dentro',
    'Horizontal · Hacia fuera',
    'Vertical · Hacia dentro',
    'Vertical · Hacia fuera',
  ]);
  expect(control(t(direccion)).value).toBe('0');
  await escribir(t(direccion), '3');
  await escribir(t('slides.advance'), '');
  await enviar();

  montar(<Transiciones key="c" {...comunes(c)} paginaActual={2} />);
  await escribir(t(estilo), '');
  expect(() => control(t(direccion))).toThrow();
  expect(() => control(t('slides.transition.duration'))).toThrow();
  await enviar();
  expect(pedidos).toEqual([
    {
      op: 'transiciones',
      campos: { paginas: '1-2' },
      datos: { estilo: 'Wipe', segundos: 2, grados: 270, espera: 5 },
    },
    {
      op: 'transiciones',
      campos: { paginas: '' },
      datos: { estilo: 'Split', segundos: 2, vertical: true, hacia_fuera: true, espera: 0 },
    },
    { op: 'transiciones', campos: { paginas: '' }, datos: { espera: 5 } },
  ]);
  expect(cerrado).toBe(3);
});

test('transiciones: lo de «Volar» que no se ofrece no se pierde al cambiar otra cosa', async () => {
  const c = contenido(1);
  c.paginas[0]!.transicion = { estilo: 'Fly', segundos: 1, grados: -1, escala: 0.5 };
  montar(<Transiciones {...comunes(c)} paginaActual={1} />);
  await escribir(t('slides.advance'), '3');
  await enviar();
  expect(pedidos[0]!.datos).toEqual({
    estilo: 'Fly',
    segundos: 1,
    grados: -1,
    hacia_fuera: false,
    escala: 0.5,
    espera: 3,
  });
});

/* --- Orden de tabulación --------------------------------------------------- */

const montarOrden = () => {
  const en = (pagina: number, orden: number, valor?: string) => ({
    pagina,
    orden,
    rect: [0, 0, 9, 9] as [number, number, number, number],
    ...(valor ? { valor } : {}),
  });
  const campos = [
    { nombre: 'nif', sitios: [en(0, 1), en(2, 3)] },
    { nombre: 'talla', sitios: [en(0, 2, 'S'), en(0, 0, 'L')] },
  ] as unknown as Campo[];
  montar(
    <OrdenDeCampos
      {...comunes(contenido(4))}
      enPaginas={camposPorPagina(campos)}
      total={4}
      paginaActual={1}
    />,
  );
};
const filas = () => [...document.querySelectorAll('[role="dialog"] li')].map((x) => x.textContent);

test('orden de tabulación: a mano, moviendo filas con el foco detrás', async () => {
  montarOrden();
  expect(filas()).toEqual(['1talla · L', '2nif', '3talla · S']);
  expect(boton(t('pdf.apply')).disabled).toBe(true); // sin cambiar nada
  const subir = boton(`${t('common.moveUp')}: talla · S`);
  subir.focus();
  await act(async () => subir.click());
  expect(document.activeElement).toBe(subir);
  await act(async () => subir.click());
  expect(filas()).toEqual(['1talla · S', '2talla · L', '3nif']);
  // Arriba del todo ya no sube: el foco pasa a su «Bajar».
  expect(document.activeElement).toBe(boton(`${t('common.moveDown')}: talla · S`));
  await enviar();
  expect(pedidos).toEqual([
    { op: 'ordenar-campos', datos: [{ pagina: 0, modo: 'mano', orden: [2, 0, 1] }] },
  ]);
  expect(cerrado).toBe(1);
});

test('orden de tabulación: la de otra página, y varias por filas', async () => {
  montarOrden();
  await escribir(t('pdf.outline.pageLabel'), '2');
  expect(filas()).toEqual(['1nif']);
  await escribir(t('slides.arrange.order'), 'columnas');
  await enviar(); // sin decir cuáles, todas las que tienen campos
  await escribir(t('slides.arrange.order'), 'filas');
  await escribir(t('pdf.dialog.organizar.pages'), '2-3');
  await enviar();
  await escribir(t('pdf.dialog.organizar.pages'), '4');
  expect(boton(t('pdf.apply')).disabled).toBe(true); // ahí no hay campos
  expect(pedidos.map((p) => p.datos)).toEqual([
    [
      { pagina: 0, modo: 'columnas' },
      { pagina: 2, modo: 'columnas' },
    ],
    [{ pagina: 2, modo: 'filas' }],
  ]);
});

test('repetir un campo: en todas las páginas o en las que se digan', async () => {
  const campos = [{ nombre: 'nif', sitios: [0] }];
  montar(<RepetirCampos {...comunes(contenido(3))} campos={campos} total={3} />);
  await enviar();
  await escribir(t('pdf.dialog.organizar.pages'), '2-3');
  await enviar();
  expect(pedidos).toEqual([
    { op: 'duplicar-campos', datos: [{ nombre: 'nif', sitios: [0], paginas: [0, 1, 2] }] },
    { op: 'duplicar-campos', datos: [{ nombre: 'nif', sitios: [0], paginas: [1, 2] }] },
  ]);
  expect(cerrado).toBe(2);
  await escribir(t('pdf.dialog.organizar.pages'), '9');
  expect(boton(t('pdf.apply')).disabled).toBe(true);
});

test('etiquetas: mientras se guarda otra cosa no se puede aplicar', async () => {
  montar(<RotulosDePagina {...comunes(contenido(6))} trabajando paginaActual={3} />);
  await enTramo(0, 1, 'r');
  expect(boton(t('pdf.apply')).disabled).toBe(true);
});

test('etiquetas: las que hay se cambian y se quitan; dos en la misma página, no', async () => {
  const c = contenido(4, {
    rotulos: {
      tramos: [
        { desde: 2, estilo: 'R', prefijo: '', primero: 1 },
        { desde: 4, estilo: 'A', prefijo: 'x', primero: 2 },
      ],
      paginas: ['1', 'I', 'II', 'xB'],
    },
  });
  montar(<RotulosDePagina {...comunes(c)} paginaActual={2} />);
  // La primera página siempre tiene su tramo, aunque el documento no se lo dé.
  expect(document.querySelectorAll('[role="dialog"] li')).toHaveLength(3);
  expect(boton(t('pdf.apply')).disabled).toBe(true);
  expect(boton(t('pdf.labels.add')).disabled).toBe(true); // la última ya empieza uno

  await enTramo(2, 0, '2');
  expect(texto()).toContain(t('pdf.labels.repeated'));
  expect(boton(t('pdf.apply')).disabled).toBe(true);
  await enTramo(2, 0, '3');
  expect(texto()).not.toContain(t('pdf.labels.repeated'));
  await act(async () => boton(t('pdf.labels.remove', { n: 2 })).click());
  expect(document.activeElement).toBe(boton(t('pdf.labels.add')));

  // Si falla se dice y no se pierde nada.
  fallan = [1];
  await enviar();
  expect(cerrado).toBe(0);
  expect(document.querySelectorAll('[role="dialog"] li')).toHaveLength(2);
  expect(texto()).toContain(t('pdf.error.offline'));
  await act(async () => boton(t('pdf.labels.clear')).click());
  await enviar();
  expect(pedidos.map((p) => p.datos)).toEqual([
    [
      { desde: 1, estilo: 'D', prefijo: '', primero: 1 },
      { desde: 3, estilo: 'A', prefijo: 'x', primero: 2 },
    ],
    [{ desde: 1, estilo: 'D', prefijo: '', primero: 1 }],
  ]);
  expect(cerrado).toBe(1);
});

/* --- Capas y recorte, dentro de sus diálogos ---------------------------------- */

/** Las que el documento ya lleva, según el motor. */
let puestas: () => Promise<{ capas: CapaPuesta[] | null }>;
/** Con qué contraseña se preguntó. */
let conClave: (string | undefined)[];

let vista: VistaPdf;
function ConVista({ dialogo, c }: { dialogo: 'capas' | 'herramientas'; c: Contenido }) {
  const v = useVistaPdf('ana', '');
  useEffect(() => {
    vista = v;
  });
  return (
    <FuenteContext.Provider value={fuenteConCapas}>
      <VistaContext.Provider value={v}>
        <Dialogos
          {...comunes(c)}
          dialogo={dialogo}
          path="/a.pdf"
          clave="abre"
          svgs={{}}
          onRestaurada={() => undefined}
          paginaActual={1}
        />
      </VistaContext.Provider>
    </FuenteContext.Provider>
  );
}
const fuenteConCapas = {
  capasPuestas: (clave?: string) => {
    conClave.push(clave);
    return puestas();
  },
  espacio: () => Promise.reject(new Error('sin motor')),
} as unknown as FuentePdf;

const YA_PUESTAS: CapaPuesta[] = [
  { id: 'a1', clase: 'encabezado-y-pie', texto: '', paginas: '', cuantas: 5 },
  {
    id: 'b2',
    clase: 'bates',
    texto: 'EXP000007',
    paginas: '2-4',
    cuantas: 3,
    campos: { texto: 'EXP', desde: '7', digitos: '6', posicion: 'superior-derecha' },
  },
];

test('se quitan de una vez las que ya estaban puestas y se marquen', async () => {
  puestas = () => Promise.resolve({ capas: YA_PUESTAS });
  montar(<ConVista dialogo="capas" c={contenido(5)} />);
  await act(() => Promise.resolve());
  expect(conClave).toEqual(['abre']);
  const lista = [...document.querySelectorAll('fieldset li > div')].map((l) => l.textContent);
  expect(lista).toEqual([
    `${t('pdf.dialog.capas.both')} · ${t('pdf.dialog.capas.noText')}${t('pdf.dialog.capas.everyPage')}`,
    `${t('pdf.op.bates')} · EXP000007${t('pdf.dialog.capas.somePages', { pages: '2-4' })}`,
  ]);
  expect(boton(t('pdf.dialog.capas.remove')).disabled).toBe(true);
  // Marcar y desmarcar la primera la deja fuera.
  for (const i of [0, 1, 0, 0]) {
    const c = document.querySelectorAll<HTMLInputElement>('fieldset input[type=checkbox]')[i]!;
    await act(async () => c.click());
  }
  await pulsar(t('pdf.dialog.capas.remove'));
  expect(pedidos).toEqual([
    {
      op: 'paginas',
      campos: { op: 'quitar-capas', capas: 'b2,a1' },
      sufijo: t('pdf.suffix.unstamped'),
    },
  ]);
  expect(cerrado).toBe(1);
});

test('cambiar una que ya estaba trae lo que tenía y la sustituye', async () => {
  puestas = () => Promise.resolve({ capas: YA_PUESTAS });
  montar(<ConVista dialogo="capas" c={contenido(5)} />);
  await act(() => Promise.resolve());
  // La de otro programa no dice con qué se hizo: solo se quita.
  expect(document.querySelectorAll('fieldset button[aria-pressed]')).toHaveLength(1);
  const cambiar = `${t('pdf.dialog.capas.change')}: ${t('pdf.op.bates')} · EXP000007`;
  await pulsar(cambiar);
  expect(texto()).toContain(t('pdf.dialog.capas.changeNote'));
  expect(control(t('pdf.dialog.capas.what')).value).toBe('bates');
  expect(control(t('pdf.dialog.capas.prefix')).value).toBe('EXP');
  expect(control(t('pdf.dialog.organizar.pages')).value).toBe('2-4');
  await escribir(t('pdf.dialog.capas.digits'), '8');
  // Si el motor lo rechaza, el diálogo sigue abierto con lo escrito.
  fallan = [1];
  await enviar();
  expect(cerrado).toBe(0);
  expect(document.querySelector('[role=alert]')?.textContent).toBe(t('pdf.error.offline'));
  await enviar();
  expect(cerrado).toBe(1);
  // Pulsar otra vez «Cambiar» la suelta, y lo que se aplique se añade.
  await pulsar(cambiar);
  await enviar();
  const campos = {
    op: 'bates',
    texto: 'EXP',
    posicion: 'superior-derecha',
    desde: '7',
    digitos: '8',
    paginas: '2-4',
  };
  expect(pedidos.map((p) => p.campos)).toEqual([
    { ...campos, sustituye: 'b2' },
    { ...campos, sustituye: 'b2' },
    campos,
  ]);
});

test('si no se puede mirar lo que hay puesto, se dice, y poner una nueva sigue ahí', async () => {
  puestas = () => Promise.reject(new Error('red'));
  montar(<ConVista dialogo="capas" c={contenido(5)} />);
  await act(() => new Promise((sigue) => setTimeout(sigue)));
  expect(document.querySelector('[role=alert]')?.textContent).toBe(t('pdf.error.offline'));
  expect(control(t('pdf.dialog.capas.what')).value).toBe('marca-agua');
});

test('las opciones de la capa llegan enteras, y al cambiar de capa no viaja lo que no es suyo', async () => {
  montar(<ConVista dialogo="capas" c={contenido(5)} />);
  // Sin nada puesto no se enseña un recuadro vacío.
  await act(() => Promise.resolve());
  expect(texto()).not.toContain(t('pdf.dialog.capas.present'));
  await escribir(t('pdf.dialog.capas.what'), 'numerar');
  await escribir(t('pdf.dialog.firmar.posicion'), 'superior-derecha');
  await escribir(t('pdf.dialog.capas.first'), '3');
  await escribir(t('pdf.dialog.capas.digits'), '4');
  await escribir(t('pdf.dialog.capas.size'), '14');
  await escribir(t('pdf.opacity'), '60');
  await escribir(t('pdf.dialog.organizar.pages'), '2-5');
  await enviar();
  await escribir(t('pdf.dialog.capas.what'), 'marca-agua');
  await escribir(t('pdf.dialog.capas.text'), 'Copia');
  await enviar();
  expect(pedidos.map((p) => p.campos)).toEqual([
    {
      op: 'numerar',
      texto: '',
      posicion: 'superior-derecha',
      desde: '3',
      digitos: '4',
      tamano: '14',
      opacidad: '60',
      paginas: '2-5',
    },
    { op: 'marca-agua', texto: 'Copia', tamano: '14', opacidad: '60', paginas: '2-5' },
  ]);
});

test('una marca de agua puede ser una capa del documento, y al cambiarla trae su nombre', async () => {
  const campos = { texto: 'BORRADOR', capa: 'Borradores' };
  puestas = () =>
    Promise.resolve({
      capas: [
        { id: 'm1', clase: 'marca-agua', texto: 'BORRADOR', paginas: '', cuantas: 5, campos },
      ],
    });
  montar(<ConVista dialogo="capas" c={contenido(5)} />);
  await act(() => Promise.resolve());
  await pulsar(`${t('pdf.dialog.capas.change')}: ${t('pdf.op.watermark')} · BORRADOR`);
  const capa = control(t('pdf.layer.name')) as HTMLInputElement;
  expect(capa.value).toBe('Borradores');
  expect(capa.maxLength).toBe(100);
  // La explicación acompaña al campo sin formar parte de su nombre.
  const ayuda = document.getElementById(capa.getAttribute('aria-describedby')!);
  expect(ayuda?.textContent?.trim()).toBe(t('pdf.dialog.capas.layerHint'));
  await escribir(t('pdf.layer.name'), 'Copias');
  await enviar();
  // Lo que numera no la lleva.
  await escribir(t('pdf.dialog.capas.what'), 'numerar');
  expect(texto()).not.toContain(t('pdf.layer.name'));
  await enviar();
  expect(pedidos.map((p) => p.campos)).toEqual([
    { op: 'marca-agua', texto: 'BORRADOR', capa: 'Copias', sustituye: 'm1' },
    { op: 'numerar', texto: 'BORRADOR', sustituye: 'm1' },
  ]);
});

/** Se elige un fichero, y hasta que se sabe si vale: leerlo tarda lo que tarde. */
async function elegir(f: File): Promise<void> {
  const entrada = document.querySelector<HTMLInputElement>('input[type=file]')!;
  let vaciada = false; // si no, elegir otra vez el mismo no avisaría
  Object.defineProperty(entrada, 'files', { value: [f], configurable: true });
  Object.defineProperty(entrada, 'value', {
    configurable: true,
    get: () => `C:\\fakepath\\${f.name}`,
    set: (v) => {
      vaciada = v === '';
    },
  });
  act(() => void entrada.dispatchEvent(new Event('change', { bubbles: true })));
  const leido = () => document.querySelector('[role=alert]') ?? texto().includes(f.name);
  for (let i = 0; i < 200 && !leido(); i++) {
    await act(() => new Promise((r) => setTimeout(r, 10)));
  }
  expect(vaciada).toBe(true);
}

test('una marca de agua con una imagen o la página de un PDF manda el fichero y lo suyo', async () => {
  montar(<ConVista dialogo="capas" c={contenido(5)} />);
  await escribir(t('pdf.dialog.capas.text'), 'Copia');
  await escribir(t('pdf.dialog.capas.size'), '14');
  await escribir(t('pdf.dialog.capas.source'), 'fichero');
  const entrada = document.querySelector<HTMLInputElement>('input[type=file]')!;
  expect(entrada.required).toBe(true); // sin él, el navegador no deja aplicar
  expect(entrada.accept).toMatch(/image\/webp.*application\/pdf/);

  // Uno enorme no se llega a leer; uno vacío o que no se deja leer tampoco vale. Se dice por qué.
  const queMide = (bytes: number) => {
    const f = new File(['x'], 'foto.png');
    Object.defineProperty(f, 'size', { value: bytes });
    return f;
  };
  const noSeLee = spyOn(FileReader.prototype, 'readAsDataURL').mockImplementationOnce(function (
    this: FileReader,
  ) {
    this.onerror?.({} as never);
  });
  for (const [f, motivo] of [
    [new File(['x'], 'foto.png'), 'pdf.error.layerFile.unreadable'],
    [queMide(25 * 1024 * 1024 + 1), 'pdf.error.layerFile.tooLarge'],
    [new File([], 'foto.png'), 'pdf.error.layerFile.unreadable'],
  ] as const) {
    await elegir(f);
    expect(document.querySelector('[role=alert]')?.textContent).toBe(t(motivo));
    expect(entrada.required).toBe(true);
  }
  noSeLee.mockRestore();
  await elegir(queMide(25 * 1024 * 1024));
  expect(entrada.required).toBe(false);

  // De un PDF se elige la página; de una imagen no hay nada que elegir.
  await elegir(new File(['%PDF'], 'Membrete.PDF'));
  expect(document.querySelector('[role=alert]')).toBeNull();
  expect(entrada.required).toBe(false);
  await escribir(t('pdf.dialog.capas.filePage'), '3');
  // Sin tocar nada, en el centro y a la mitad.
  expect(control<HTMLSelectElement>(t('pdf.dialog.firmar.posicion')).selectedOptions[0]?.text).toBe(
    t('image.align.center'),
  );
  expect(control(t('pdf.dialog.capas.percent')).value).toBe('50');
  await escribir(t('pdf.dialog.firmar.posicion'), 'superior-derecha');
  await escribir(t('pdf.dialog.capas.percent'), '20');
  const giro = control(t('pdf.dialog.capas.rotation'));
  expect([giro.min, giro.max]).toEqual(['-360', '360']);
  await escribir(t('pdf.dialog.capas.rotation'), '-90');
  await escribir(t('pdf.opacity'), '80');
  await enviar();
  const pdf = { op: 'marca-agua', nombre: 'Membrete.PDF', hoja: '3', giro: '-90', opacidad: '80' };
  expect(pedidos[0]).toEqual({
    op: 'paginas',
    campos: { ...pdf, posicion: 'superior-derecha', escala: '20' },
    fichero: btoa('%PDF'),
    sufijo: t('pdf.suffix.stamped'),
  });

  // Otro fichero no hereda la página, y ajustado a la página no hay porcentaje que escribir.
  await elegir(new File(['PNG!'], 'logo.png'));
  expect(texto()).toContain('logo.png');
  expect(texto()).not.toContain(t('pdf.dialog.capas.filePage'));
  await escribir(t('pdf.dialog.capas.fileSize'), 'pagina');
  expect(texto()).toContain(t('pdf.dialog.capas.percent')); // la opción, no el campo
  expect(() => control(t('pdf.dialog.capas.percent'))).toThrow();
  await enviar();
  expect(pedidos[1]).toMatchObject({ fichero: btoa('PNG!') });
  expect(pedidos[1]!.campos).toEqual({
    op: 'marca-agua',
    nombre: 'logo.png',
    posicion: 'superior-derecha',
    escala: 'pagina',
    giro: '-90',
    opacidad: '80',
  });

  // De vuelta al texto no viaja nada del fichero; ni en un encabezado, que no lo admite.
  await escribir(t('pdf.dialog.capas.source'), 'texto');
  await enviar();
  await escribir(t('pdf.dialog.capas.source'), 'fichero');
  await escribir(t('pdf.dialog.capas.what'), 'encabezado');
  await enviar();
  expect(pedidos.slice(2)).toEqual(
    [
      { op: 'marca-agua', texto: 'Copia', tamano: '14', opacidad: '80' },
      {
        op: 'encabezado',
        texto: 'Copia',
        tamano: '14',
        opacidad: '80',
        posicion: 'superior-derecha',
      },
    ].map((campos) => ({ op: 'paginas', campos, sufijo: t('pdf.suffix.stamped') })),
  );
});

test('un fondo con un fichero se ajusta a la página, y no se queda sin porcentaje', async () => {
  montar(<ConVista dialogo="capas" c={contenido(5)} />);
  await escribir(t('pdf.dialog.capas.what'), 'fondo');
  await escribir(t('pdf.dialog.capas.source'), 'fichero');
  expect(control(t('pdf.dialog.capas.fileSize')).value).toBe('pagina');
  await escribir(t('pdf.dialog.capas.fileSize'), '');
  expect(control(t('pdf.dialog.capas.percent')).value).toBe('50');
  // Vacío, el navegador no deja aplicar; y si las opciones están cerradas, se abren para decirlo.
  await escribir(t('pdf.dialog.capas.percent'), '');
  const porcentaje = control(t('pdf.dialog.capas.percent'));
  expect(porcentaje.required).toBe(true);
  const opciones = document.querySelector('details')!;
  expect(opciones.open).toBe(false);
  act(() => void porcentaje.dispatchEvent(new Event('invalid')));
  expect(opciones.open).toBe(true);
});

test('al cambiar la que se hizo con un fichero no se vuelve a pedir', async () => {
  const campos = { nombre: 'Papel.pdf', escala: 'pagina', opacidad: '40' };
  puestas = () =>
    Promise.resolve({
      capas: [{ id: 'c3', clase: 'fondo', texto: 'Papel.pdf', paginas: '', cuantas: 5, campos }],
    });
  montar(<ConVista dialogo="capas" c={contenido(5)} />);
  await act(() => Promise.resolve());
  const cambiar = `${t('pdf.dialog.capas.change')}: ${t('pdf.op.background')} · Papel.pdf`;
  await pulsar(cambiar);
  expect(control(t('pdf.dialog.capas.source')).value).toBe('fichero');
  const entrada = () => document.querySelector<HTMLInputElement>('input[type=file]')!;
  expect(entrada().required).toBe(false);
  expect(entrada().closest('label')?.textContent).toContain('Papel.pdf');
  // La página ya no se puede elegir: del otro PDF solo queda esa.
  expect(texto()).not.toContain(t('pdf.dialog.capas.filePage'));
  await escribir(t('pdf.opacity'), '70');
  await enviar();
  // Para poner una nueva sí hace falta: el de la otra no vale.
  await pulsar(cambiar);
  expect(entrada().required).toBe(true);
  await elegir(new File(['PNG!'], 'logo.png'));
  await pulsar(cambiar);
  await elegir(new File(['PNG!'], 'logo.png'));
  await enviar();
  // Y el que se acaba de elegir se queda al soltarla.
  await pulsar(cambiar);
  expect(entrada().required).toBe(false);
  const nuevo = { ...campos, op: 'fondo', sustituye: 'c3' };
  expect(pedidos).toEqual([
    { op: 'paginas', campos: { ...nuevo, opacidad: '70' }, sufijo: t('pdf.suffix.stamped') },
    {
      op: 'paginas',
      campos: { ...nuevo, nombre: 'logo.png' },
      fichero: btoa('PNG!'),
      sufijo: t('pdf.suffix.stamped'),
    },
  ]);
});

test('recortar: por páginas, sin lo blanco, y dibujando', async () => {
  montar(<ConVista dialogo="herramientas" c={contenido(5)} />);
  await escribir(t('pdf.tools.crop.margins'), '1,2,3,4');
  await escribir(t('pdf.dialog.organizar.pages'), '2-3');
  await pulsar(t('pdf.tools.crop.run'));
  await pulsar(t('pdf.crop.auto'));
  await pulsar(t('pdf.crop.draw'));
  expect(vista.cortando).toBe(true);
  expect(pedidos).toEqual([
    {
      op: 'recortar',
      campos: { margenes: '1,2,3,4', paginas: '2-3' },
      sufijo: t('pdf.suffix.cropped'),
    },
    {
      op: 'recortar',
      campos: { margenes: 'auto', paginas: '2-3' },
      sufijo: t('pdf.suffix.cropped'),
    },
  ]);
});

test('pasar a grises es otra copia', async () => {
  montar(<ConVista dialogo="herramientas" c={contenido(5)} />);
  await pulsar(t('pdf.tools.gray.run'));
  expect(pedidos).toEqual([{ op: 'grises', sufijo: t('pdf.suffix.gray') }]);
});

test('quitar lo blanco de más páginas de las que caben se dice antes de mandarlo', async () => {
  montar(<ConVista dialogo="herramientas" c={contenido(TOPE_SIN_MARGENES + 1)} />);
  expect(texto()).toContain(t('pdf.crop.auto.limit', { max: TOPE_SIN_MARGENES }));
  expect(boton(t('pdf.crop.auto')).disabled).toBe(true);
  expect(boton(t('pdf.tools.crop.run')).disabled).toBe(false); // escritos no tienen ese tope
  await escribir(t('pdf.dialog.organizar.pages'), `1-${TOPE_SIN_MARGENES}`);
  expect(texto()).not.toContain(t('pdf.crop.auto.limit', { max: TOPE_SIN_MARGENES }));
  expect(boton(t('pdf.crop.auto')).disabled).toBe(false);
  await escribir(t('pdf.dialog.organizar.pages'), '0-9999999999');
  expect(boton(t('pdf.crop.auto')).disabled).toBe(true);
  expect(pedidos).toHaveLength(0);
});

/* --- Sellos ------------------------------------------------------------------ */

test('el sello lleva el nombre y la fecha, y el propio se recuerda y se olvida', async () => {
  const puestos: (string | null)[] = [];
  const abrir = () =>
    montar(
      <DialogoDeSello
        key={puestos.length}
        t={t}
        locale="es"
        autor="Ana"
        onSello={(s) => puestos.push(s)}
      />,
    );
  abrir();
  await escribir(t('pdf.dialog.capas.text'), 'Visto bueno');
  await marcar(t('pdf.stamp.withName'));
  await marcar(t('pdf.stamp.remember'));
  await enviar();
  expect(puestos).toEqual(['Visto bueno · Ana']);
  abrir();
  await pulsar('Visto bueno');
  await pulsar(t('pdf.stamp.forget', { name: 'Visto bueno' }));
  expect(() => boton('Visto bueno')).toThrow();
  await enviar(); // sigue escrito aunque ya no se recuerde
  expect(puestos.at(-1)).toBe('Visto bueno');
});

/* --- Imágenes ----------------------------------------------------------------- */

test('las imágenes: las de la página sin pedir nada, y las de todo el documento sin repetir', async () => {
  const pedidas: string[] = [];
  const imagen = (d: string) => `<svg><image href="data:image/png;base64,${btoa(d)}"/></svg>`;
  const fuente = {
    render: (rango: string) => {
      pedidas.push(rango);
      const [a, b = a] = rango.split('-').map(Number) as [number, number?];
      const paginas: Record<string, string> = {};
      for (let n = a; n <= b; n++) paginas[n] = imagen(n === 5 ? 'foto' : 'logo');
      return Promise.resolve({ paginas, total: 6 });
    },
  } as unknown as FuentePdf;
  montar(
    <ImagenesDelDocumento
      t={t}
      fuente={fuente}
      clave=""
      svgs={{ 1: imagen('logo') }}
      paginaActual={1}
      total={6}
      onAviso={() => undefined}
      onCerrar={() => undefined}
    />,
  );
  await act(async () => new Promise((r) => setTimeout(r, 20)));
  expect(document.querySelectorAll('[role="dialog"] img')).toHaveLength(1);
  expect(pedidas).toEqual([]);
  await pulsar(t('pdf.images.all'));
  await act(async () => new Promise((r) => setTimeout(r, 20)));
  expect(document.querySelectorAll('[role="dialog"] img')).toHaveLength(2);
  expect(pedidas).toEqual(['2-4', '5-6']);
  expect(boton(t('pdf.images.download', { n: 2 })).disabled).toBe(false);
});

/* --- Recuento de palabras -------------------------------------------------- */

test('el recuento es de todo, y de las páginas que se escriban cuando existen', async () => {
  const pedidas: string[] = [];
  const cuenta = (paginas: number, palabras: number) => ({
    paginas,
    palabras,
    caracteres: 6000,
    sin_espacios: 5000,
    lineas: 90,
  });
  const fuente = {
    contar: (paginas: string) => {
      pedidas.push(paginas);
      return Promise.resolve({
        paginas:
          paginas === ''
            ? { ...cuenta(4, 1200), repetidas: 40, sin_leer: 1 }
            : cuenta(2, paginas === '2-3' ? 700 : 0),
      });
    },
  } as unknown as FuentePdf;
  montar(
    <RecuentoDePalabras
      t={t}
      locale="es"
      fuente={fuente}
      clave=""
      total={4}
      onCerrar={() => undefined}
    />,
  );
  expect(texto()).toContain(t('pdf.ai.working'));
  const cifras = () => [...document.querySelectorAll('td')].map((c) => c.textContent);
  const espera = (ms: number) => act(async () => new Promise((r) => setTimeout(r, ms)));
  await espera(20);
  expect(cifras()).toEqual([
    'Páginas',
    '4',
    'Palabras',
    '1200',
    'Caracteres',
    '6000',
    'Caracteres sin espacios',
    '5000',
    'Líneas',
    '90',
  ]);
  expect(texto()).toContain(t('pdf.count.repeated', { n: '40' }));
  expect(texto()).toContain(t('pdf.outline.partial', { n: '3' }));
  expect(document.querySelector('thead')!.textContent).toContain(t('wordcount.document'));
  await escribir(t('pdf.dialog.organizar.pages'), '9');
  await escribir(t('pdf.dialog.organizar.pages'), '2');
  await escribir(t('pdf.dialog.organizar.pages'), '2-3');
  await espera(500);
  expect(pedidas).toEqual(['', '2-3']);
  expect(cifras()[3]).toBe('700');
  expect(document.querySelector('thead')!.textContent).toContain(t('wordcount.pages'));
});

test('lo seleccionado al abrir el recuento va en su columna, sin páginas', async () => {
  host.insertAdjacentHTML(
    'beforebegin',
    '<svg><g class="p1-t"><text><tspan>dos palabras</tspan></text></g></svg>',
  );
  const nodo = document.querySelector('tspan')!.firstChild!;
  const rango = document.createRange();
  rango.setStart(nodo, 0);
  rango.setEnd(nodo, 5);
  const sel = { rangeCount: 1, isCollapsed: false, getRangeAt: () => rango };
  const de = spyOn(document, 'getSelection').mockReturnValue(sel as unknown as Selection);
  let pedido = '';
  const fuente = {
    contar: (_: string, elegido: string) => {
      pedido = elegido;
      const c = { paginas: 1, palabras: 9, caracteres: 9, sin_espacios: 9, lineas: 9 };
      return Promise.resolve({ paginas: c, seleccion: { ...c, paginas: 0, palabras: 2 } });
    },
  } as unknown as FuentePdf;
  try {
    montar(
      <RecuentoDePalabras
        t={t}
        locale="es"
        fuente={fuente}
        clave=""
        total={1}
        onCerrar={() => undefined}
      />,
    );
    await act(async () => new Promise((r) => setTimeout(r, 20)));
  } finally {
    de.mockRestore();
  }
  expect(pedido).toBe('dos p');
  const filas = [...document.querySelectorAll('tbody tr')].map((f) =>
    [...f.querySelectorAll('td')].map((c) => c.textContent),
  );
  expect(filas.slice(0, 2)).toEqual([
    ['Páginas', '', '1'],
    ['Palabras', '2', '9'],
  ]);
});
