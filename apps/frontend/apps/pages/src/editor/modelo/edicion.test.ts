/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { beforeEach, describe, expect, test } from 'bun:test';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { validar, type Nodo, type Seccion, type Sitio, type Tramo } from '@sytue/pages-render';
import { avisosDeDiseno, recursosEnUso } from './avisos';
import { empeora, insertarSeccion, resumenDe } from './insertar';
import {
  actualizarAjustesPagina,
  actualizarContenidoNodo,
  actualizarEstiloNodo,
  crearNodoPorTipo,
  crearPagina,
  duplicarNodo,
  duplicarPagina,
  encontrarNodo,
  insertarNodo,
  type BloqueInsertable,
} from './operaciones';
import { copiarBloque, pegarBloque } from './portapapeles';
import { reemplazarTextos } from './reemplazar';
import { columna, sitio } from './sitio-prueba';
import {
  alternarMarca,
  enlaceEn,
  ponerEnlace,
  reescribir,
  textoDeTramos,
  tieneMarca,
} from './tramos';

if (typeof document === 'undefined') GlobalRegistrator.register();
beforeEach(() => sessionStorage.clear());

const errores = (ir: Sitio) =>
  validar(ir, { modo: 'borrador' }).filter((p) => p.severity === 'error');

test('el sitio de prueba se puede guardar: si no, el resto no probaría nada', () => {
  expect(errores(sitio())).toEqual([]);
});

describe('texto con formato', () => {
  const base: Tramo[] = [
    { text: 'Hola ' },
    { text: 'mundo', bold: true },
    { text: ' y más', link: { url: 'https://example.test/' } },
  ];

  test('poner y quitar una marca parte los tramos y los vuelve a juntar', () => {
    const conMarca = alternarMarca([{ text: 'Hola mundo' }], 5, 10, 'italic');
    expect(conMarca).toEqual([{ text: 'Hola ' }, { text: 'mundo', italic: true }]);
    expect(tieneMarca(conMarca, 5, 10, 'italic')).toBe(true);
    expect(tieneMarca(conMarca, 4, 10, 'italic')).toBe(false);
    expect(alternarMarca(conMarca, 5, 10, 'italic')).toEqual([{ text: 'Hola mundo' }]);
  });

  test('escribir conserva la negrita y el enlace de lo que no se toca', () => {
    expect(reescribir(base, 'Hola, mundo y más')).toEqual([
      { text: 'Hola, ' },
      { text: 'mundo', bold: true },
      { text: ' y más', link: { url: 'https://example.test/' } },
    ]);
    // Dentro de la negrita, lo nuevo también va en negrita.
    expect(reescribir(base, 'Hola mundillo y más')[1]).toEqual({ text: 'mundillo', bold: true });
    // Detrás del enlace, no: escribir después de él no puede alargarlo.
    const seguido = reescribir(base, 'Hola mundo y más texto');
    expect(seguido.at(-1)).toEqual({ text: ' texto' });
    expect(textoDeTramos(reescribir(base, ''))).toBe('');
  });

  test('cambiar un emoji por otro no deja media pareja, que el servicio rechazaría', () => {
    const tramos = reescribir([{ text: 'a😀b', bold: true }], 'a😁b');
    expect(tramos).toEqual([{ text: 'a😁b', bold: true }]);
    const dos = reescribir([{ text: 'a😀' }, { text: 'b', bold: true }], 'a😁b');
    expect(dos.every((t) => encodeURIComponent(t.text) !== '')).toBe(true);
    expect(textoDeTramos(dos)).toBe('a😁b');
  });

  test('un enlace se pone en la selección, se encuentra con el cursor y se quita', () => {
    const con = ponerEnlace([{ text: 'Ver la carta' }], 7, 12, { page: 'pagina0001' });
    expect(con[1]).toEqual({ text: 'carta', link: { page: 'pagina0001' } });
    expect(enlaceEn(con, 9)).toEqual({ link: { page: 'pagina0001' }, desde: 7, hasta: 12 });
    expect(enlaceEn(con, 3)).toBeUndefined();
    expect(ponerEnlace(con, 7, 12, undefined)).toEqual([{ text: 'Ver la carta' }]);
  });

  test('editar el texto de un bloque ya no aplana su formato', () => {
    const ir = actualizarContenidoNodo(
      sitio(),
      'texto00001',
      { text: 'Reunión en Aurora mañana.' },
      'es',
    );
    const nodo = encontrarNodo(ir, 'texto00001')!.nodo;
    expect(nodo.type === 'text' && nodo.content.es?.[1]?.bold).toBe(true);
  });
});

describe('buscar y reemplazar', () => {
  test('encuentra sin acentos ni mayúsculas y conserva el formato de alrededor', () => {
    const { ir, coincidencias } = reemplazarTextos(sitio(), {
      buscar: 'AURORA',
      reemplazo: 'Ocaso & Cía',
      exacto: false,
    });
    const nodo = encontrarNodo(ir, 'texto00001')!.nodo;
    expect(nodo.type === 'text' && nodo.content.es).toEqual([
      { text: 'Reunión en ' },
      { text: 'Ocaso & Cía', bold: true },
      { text: '.' },
    ]);
    // Nombre del sitio, descripción de la página y texto, en los dos idiomas.
    expect(coincidencias).toHaveLength(6);
    expect(ir.seo.site_name.es).toBe('Ocaso & Cía');
    expect(ir.pages[0]!.description.en).toBe('Ocaso & Cía workshop');
    expect(errores(ir)).toEqual([]);
  });

  test('«reunion» encuentra «Reunión»; al pie de la letra, no', () => {
    const buscar = (exacto: boolean) =>
      reemplazarTextos(sitio(), { buscar: 'reunion', reemplazo: 'x', exacto }).coincidencias;
    expect(buscar(false)).toHaveLength(1);
    expect(buscar(false)[0]).toMatchObject({
      pagina: 'pagina0001',
      nodo: 'texto00001',
      idioma: 'es',
      despues: 'x en Aurora.',
    });
    expect(buscar(true)).toHaveLength(0);
  });

  test('lo excluido no cambia, y las direcciones de las páginas no se tocan nunca', () => {
    let ir = sitio();
    ir = { ...ir, pages: [...ir.pages, { ...ir.pages[0]!, id: 'pagina0002', sections: [] }] };
    ir.pages[1] = { ...ir.pages[1]!, slug: { es: 'aurora', en: 'aurora' } };
    const busqueda = { buscar: 'aurora', reemplazo: 'ocaso', exacto: false };
    const todas = reemplazarTextos(ir, busqueda).coincidencias;
    const nombre = todas.find((c) => c.clave === '/seo/site_name/es')!;
    const { ir: nuevo } = reemplazarTextos(ir, busqueda, new Set([nombre.clave]));
    expect(nuevo.seo.site_name).toEqual({ es: 'Aurora', en: 'ocaso' });
    expect(nuevo.pages[1]!.slug).toEqual({ es: 'aurora', en: 'aurora' });
    // Una búsqueda vacía no encuentra «todo».
    expect(reemplazarTextos(ir, { ...busqueda, buscar: '' }).coincidencias).toEqual([]);
  });

  test('llega también a formularios, tablas, menús y componentes guardados', () => {
    let ir = sitio();
    for (const tipo of ['formulario', 'tabla', 'menu'] as const) {
      ir = insertarNodo(ir, 'seccion001', 9, crearNodoPorTipo(tipo, 'es', ir.pages));
    }
    ir = {
      ...ir,
      components: [
        {
          id: 'maestro001',
          name: 'Tarjeta',
          root: {
            id: 'marco00001',
            type: 'frame',
            tag: 'div',
            layout: columna,
            children: [
              { id: 'texto00009', type: 'text', tag: 'p', content: { es: [{ text: 'Mensaje' }] } },
            ],
          },
        },
      ],
    };
    const veces = (buscar: string) =>
      reemplazarTextos(ir, { buscar, reemplazo: 'x', exacto: true }).coincidencias.length;
    expect(veces('Mensaje')).toBe(3); // Un campo, el aviso de envío y el componente.
    expect(veces('Columna')).toBe(3);
    expect(veces('Inicio')).toBe(2); // El título de la página y el elemento del menú.
  });
});

describe('bloques nuevos', () => {
  test('cualquier bloque insertado deja el borrador guardable', () => {
    const tipos: BloqueInsertable[] = [
      'texto',
      'imagen',
      'boton',
      'icono',
      'marco',
      'tabla',
      'formulario',
      'mapa',
      'video',
      'rejilla_productos',
      'menu',
      'pdf',
      'whatsapp',
      'redes',
    ];
    for (const tipo of tipos) {
      const nodo = crearNodoPorTipo(tipo, 'es', sitio().pages);
      expect({
        tipo,
        errores: errores(insertarNodo(sitio(), 'seccion001', 0, nodo)),
      }).toEqual({ tipo, errores: [] });
    }
  });

  test('duplicar un formulario, un menú o una sección con ancla no repite identificadores', () => {
    let ir = sitio();
    const formulario = crearNodoPorTipo('formulario', 'es', ir.pages);
    ir = insertarNodo(ir, 'seccion001', 0, formulario);
    ir = insertarNodo(ir, 'seccion001', 0, crearNodoPorTipo('menu', 'es', ir.pages));
    const copia = duplicarNodo(ir, 'seccion001')!;
    expect(errores(copia.ir)).toEqual([]);
    expect(copia.ir.pages[0]!.sections.map((s) => s.anchor)).toEqual(['portada', 'portada-2']);
    expect(errores(duplicarPagina(copia.ir, 'pagina0001')!.ir)).toEqual([]);
  });

  test('una página nueva tiene dirección en todos los idiomas y no repite ninguna', () => {
    const una = crearPagina(sitio(), 'Señalización');
    const dos = crearPagina(una.ir, 'Señalización');
    expect(dos.ir.pages.map((p) => p.slug)).toEqual([
      { es: '', en: '' },
      { es: 'senalizacion', en: 'senalizacion' },
      { es: 'senalizacion-2', en: 'senalizacion-2' },
    ]);
    // «Legal» es una dirección reservada del sitio publicado.
    expect(crearPagina(sitio(), 'Legal').ir.pages[1]!.slug.es).toBe('legal-2');
    expect(errores(dos.ir)).toEqual([]);
  });

  test('«no indexar», un color y el estilo del texto se pueden quitar', () => {
    let ir = actualizarAjustesPagina(sitio(), 'pagina0001', { noindex: true });
    ir = actualizarAjustesPagina(ir, 'pagina0001', { noindex: undefined } as never);
    expect('noindex' in ir.pages[0]!).toBe(false);
    ir = actualizarEstiloNodo(ir, 'texto00001', {
      color: '$primary',
      text: { align: 'center', weight: 700 },
    });
    ir = actualizarEstiloNodo(ir, 'texto00001', { text: { weight: undefined } });
    expect(encontrarNodo(ir, 'texto00001')!.nodo.style).toEqual({
      color: '$primary',
      text: { align: 'center' },
    });
    ir = actualizarEstiloNodo(ir, 'texto00001', { color: undefined, text: { align: undefined } });
    expect('style' in encontrarNodo(ir, 'texto00001')!.nodo).toBe(false);
    expect(errores(ir)).toEqual([]);
  });

  test('en el teléfono, el estilo del texto parte del que ya se ve y no lo pierde', () => {
    let ir = actualizarEstiloNodo(sitio(), 'texto00001', { text: { weight: 700, size: 40 } });
    ir = actualizarEstiloNodo(ir, 'texto00001', { text: { size: 24 } }, 'mobile');
    const nodo = encontrarNodo(ir, 'texto00001')!.nodo;
    expect(nodo.breakpoints?.mobile?.style?.text).toEqual({ weight: 700, size: 24 });
    expect(nodo.style?.text?.size).toBe(40);
    expect(errores(ir)).toEqual([]);
  });
});

describe('biblioteca de secciones', () => {
  const carpeta = join(
    import.meta.dir,
    '../../../../../../../services/pages/internal/plantillas/secciones',
  );
  const secciones = readdirSync(carpeta).map(
    (f) => [f, JSON.parse(readFileSync(join(carpeta, f), 'utf8')) as Seccion] as const,
  );

  test('las 34 entran, una tras otra, sin impedir guardar y con identificadores nuevos', () => {
    expect(secciones).toHaveLength(34);
    // Un solo idioma: los textos del que no tiene el sitio también impedían guardar.
    let ir: Sitio = { ...sitio(), languages: { default: 'es', others: [] } };
    ir = JSON.parse(JSON.stringify(ir, (k, v: unknown) => (k === 'en' ? undefined : v))) as Sitio;
    for (const [fichero, seccion] of secciones) {
      const antes = seccion.id;
      const res = insertarSeccion(ir, 'pagina0001', seccion);
      expect({ fichero, errores: errores(res.ir) }).toEqual({ fichero, errores: [] });
      expect(res.id).not.toBe(antes);
      expect(encontrarNodo(res.ir, res.id)).not.toBeNull();
      expect(resumenDe(seccion, 'es').length + (seccion.kind === 'header' ? 1 : 0)).toBeGreaterThan(
        0,
      );
      // Cabecera y pie van a su sitio, el resto a la página: 25 secciones es el tope.
      ir = seccion.kind === 'header' || seccion.kind === 'footer' ? res.ir : ir;
    }
    expect(ir.header?.kind).toBe('header');
    expect(ir.footer?.kind).toBe('footer');
    expect(ir.pages[0]!.sections).toHaveLength(1);
  });

  test('el menú de muestra lleva a las páginas de este sitio', () => {
    const cabecera = secciones.find(([f]) => f === 'header-1.json')![1];
    const { ir } = insertarSeccion(sitio(), 'pagina0001', cabecera);
    const menu = ir.header!.children.find((n) => n.type === 'menu');
    expect(menu?.type === 'menu' && menu.items.map((i) => i.link)).toEqual([
      { page: 'pagina0001' },
    ]);
  });
});

describe('copiar y pegar', () => {
  const bloque = (ir: Sitio, id: string) => encontrarNodo(ir, id)!.nodo;

  test('en otra página del mismo sitio entra detrás de lo elegido y con su imagen', () => {
    const { ir, paginaId } = crearPagina(sitio(), 'Otra');
    copiarBloque('sitio-1', bloque(ir, 'seccion001'));
    const res = pegarBloque(ir, 'sitio-1', paginaId, null);
    if (!res.ok) throw new Error(res.motivo);
    expect(res.sinImagenes).toBe(false);
    const nueva = res.ir.pages[1]!.sections[0]!;
    expect(nueva.id).toBe(res.id);
    expect(nueva.id).not.toBe('seccion001');
    expect(recursosEnUso({ ...res.ir, pages: [res.ir.pages[1]!] })).toEqual(new Set(['foto-1']));
    expect(errores(res.ir)).toEqual([]);
    // En la misma página, el nombre de enlace no se repite.
    const otra = pegarBloque(ir, 'sitio-1', 'pagina0001', 'texto00001');
    expect(otra.ok && otra.ir.pages[0]!.sections[1]!.anchor).toBe('portada-2');
  });

  test('un bloque suelto entra detrás del elegido, o dentro si es un contenedor', () => {
    const ir = sitio();
    copiarBloque('sitio-1', bloque(ir, 'imagen0001'));
    const detras = pegarBloque(ir, 'sitio-1', 'pagina0001', 'texto00001');
    expect(detras.ok && detras.ir.pages[0]!.sections[0]!.children.map((n) => n.type)).toEqual([
      'text',
      'image',
      'image',
    ]);
    const dentro = pegarBloque(ir, 'sitio-1', 'pagina0001', 'seccion001');
    expect(dentro.ok && dentro.ir.pages[0]!.sections[0]!.children.at(-1)!.id).toBe(
      dentro.ok ? dentro.id : '',
    );
  });

  test('en otro sitio no se cuelan imágenes, documentos ni páginas de aquel', () => {
    const origen = insertarNodo(sitio(), 'seccion001', 0, {
      id: 'boton00001',
      type: 'button',
      label: { es: 'Carta', en: 'Menu' },
      variant: 'primary',
      action: { file: 'carta-pdf' },
    });
    copiarBloque('sitio-1', bloque(origen, 'seccion001'));
    const res = pegarBloque(sitio(), 'sitio-2', 'pagina0001', null);
    if (!res.ok) throw new Error(res.motivo);
    expect(res.sinImagenes).toBe(true);
    const pegada = JSON.stringify(encontrarNodo(res.ir, res.id)!.nodo);
    expect(pegada).not.toContain('foto-1');
    expect(pegada).not.toContain('carta-pdf');
  });

  test('lo que no es un bloque válido no entra en el diseño', () => {
    expect(pegarBloque(sitio(), 's', 'pagina0001', null)).toEqual({ ok: false, motivo: 'vacio' });
    const malos: unknown[] = [
      { id: 'x', type: 'text', tag: 'script', content: { es: [{ text: 'x' }] } },
      { id: 'x', type: 'button', label: {}, variant: 'primary', action: { url: 'javascript:1' } },
      { id: 'x', type: 'raro' },
      { id: 'x', type: 'frame' },
    ];
    for (const nodo of malos) {
      copiarBloque('s', nodo as Nodo);
      expect(pegarBloque(sitio(), 's', 'pagina0001', null)).toEqual({
        ok: false,
        motivo: 'no_cabe',
      });
    }
    sessionStorage.setItem('sytue:pages:bloque', '{roto');
    expect(pegarBloque(sitio(), 's', 'pagina0001', null).ok).toBe(false);
  });

  test('un borrador que ya traía un error no impide seguir pegando', () => {
    const roto: Sitio = { ...sitio(), seo: { site_name: { es: 'A', fr: 'B' } } };
    expect(errores(roto).length).toBeGreaterThan(0);
    copiarBloque('s', bloque(roto, 'texto00001'));
    expect(pegarBloque(roto, 's', 'pagina0001', null).ok).toBe(true);
    expect(empeora(roto, roto)).toBe(false);
  });
});

describe('avisos', () => {
  test('cada problema lleva a su bloque, su página o su zona', () => {
    let ir = insertarNodo(sitio(), 'seccion001', 0, {
      id: 'boton00001',
      type: 'button',
      name: 'Reservar',
      label: { es: '' },
      variant: 'primary',
      action: { url: 'ftp://x' },
    });
    ir = {
      ...ir,
      seo: { site_name: { es: '' } },
      pages: ir.pages.map((p) => ({ ...p, description: { es: '' } })),
    };
    const avisos = avisosDeDiseno(ir, validar(ir, { modo: 'borrador' }), {
      images: {},
      files: {},
    });
    const de = (codigo: string, nodo: string | null) =>
      avisos.find((a) => a.codigo === codigo && a.nodo === nodo);
    // Lo que impide guardar va primero, que es lo que hay que arreglar ya.
    expect(avisos[0]).toMatchObject({ codigo: 'url', grave: true, nodo: 'boton00001' });
    expect(de('etiqueta_falta', 'boton00001')).toMatchObject({
      nombre: 'Reservar',
      pagina: 'pagina0001',
      zona: 'bloque',
      idioma: 'es',
    });
    expect(de('recurso_falta', 'imagen0001')?.grave).toBe(false);
    expect(avisos.filter((a) => a.codigo === 'texto_vacio').map((a) => a.zona)).toEqual([
      'pagina',
      'sitio',
    ]);
  });
});
