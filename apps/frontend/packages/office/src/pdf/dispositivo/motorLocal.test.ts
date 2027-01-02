/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EL MOTOR DE PDF EN EL DISPOSITIVO (ADR 0086, tercera y cuarta entregas): lo que el
 * estudio de la bóveda le pide al módulo `pdf` (`cmd/pdf-wasm`) y cómo traduce el
 * «aplicar» del estudio a sus operaciones. El motor en sí (Go) tiene sus pruebas en
 * `apps/nucleo/pdf/device_session_test.go` y `device_session_boveda_test.go` (lo
 * protegido no abre sin su contraseña, lo censurado no queda en los bytes); aquí, el
 * contrato de mensajes y la tabla.
 */
import { expect, test } from 'bun:test';
import { clientCoreModuleBounds, isClientCoreModule } from '@sytue/config/client-core';
import type { StorageFileSink } from '@sytue/offline/matrix';
import { ErrorPDF, invalidaFirmas } from '../api';
import { mensajeDeError } from '../errores';
import { docsT } from '../../i18n';
import { motorSobre, type EjecutorModulo, type MotorPdf } from './motorPdf';
import { aplicarEnDispositivo, limpiarSufijo, seHaceEnElDispositivo } from './aplicarLocal';
import { fuenteLocal } from './fuenteLocal';

const t = docsT('es');
const bytes = (s: string) => new TextEncoder().encode(s);
const texto = (b: unknown) => new TextDecoder().decode(b as Uint8Array);

/** Un ejecutor que apunta lo que recibe y contesta lo que se le diga. */
function ejecutor(responder: (r: Record<string, unknown>) => unknown) {
  const pedido: Record<string, unknown>[] = [];
  let cerrado = false;
  const e: EjecutorModulo = {
    invoke: <T>(r: Record<string, unknown>) => {
      pedido.push(r);
      return Promise.resolve(responder(r) as T);
    },
    close: () => {
      cerrado = true;
    },
  };
  return { e, pedido, cerrado: () => cerrado };
}

test('el módulo `pdf` es del núcleo de cliente, con su tope', () => {
  expect(isClientCoreModule('pdf')).toBe(true);
  expect(clientCoreModuleBounds.pdf).toBe(48 << 20);
});

test('el motor manda bytes (no cadenas) y una COPIA del PDF; los errores son ErrorPDF', async () => {
  const contenido = { total: 2, paginas: [] };
  const { e, pedido, cerrado } = ejecutor((r) => {
    switch (r.operation) {
      case 'pdf.abrir':
        return { doc: 'd1', contenido: bytes(JSON.stringify(contenido)) };
      case 'pdf.render':
        return { body: bytes(JSON.stringify({ paginas: { '1': '<svg/>', '2': '<svg/>' } })) };
      case 'pdf.paginas':
        return {
          error: {
            codigo: 'pdf_invalidates_signatures',
            mensaje: 'Saving this change would invalidate the signatures',
          },
        };
      case 'pdf.firma':
        return { objetos: [bytes('<<>>')] };
      default:
        return { body: bytes('%PDF-x'), content_type: 'application/pdf', pdfa: 'perdido' };
    }
  });
  const motor = motorSobre(e);
  const pdf = bytes('%PDF-1.7 original');
  const abierto = await motor.abrir(pdf);
  expect(abierto).toEqual({ doc: 'd1', contenido: contenido as never });
  // El worker borra lo que recibe: lo que se manda no es el array de quien llama.
  expect(pedido[0]!.pdf).not.toBe(pdf);
  expect(pedido[0]!.pdf).toEqual(pdf);

  const como = { anotaciones: 'solo-pagina', lineas: 'finas' } as const;
  expect(await motor.render('d1', '1-2', 1, como)).toEqual({ 1: '<svg/>', 2: '<svg/>' });
  expect(pedido[1]!.campos).toBeInstanceOf(Uint8Array);
  expect(JSON.parse(texto(pedido[1]!.campos))).toEqual({
    paginas: '1-2',
    escala: '1',
    ...como,
  });
  await motor.render('d1', '1-2', 2, { pintada: '1' });
  expect(JSON.parse(texto(pedido.pop()!.campos))).toMatchObject({ escala: '2', pintada: '1' });

  const anotado = await motor.anotar('d1', { op: 'poner', anotaciones: '[]' }, 'Ana');
  expect(anotado).toMatchObject({ tipo: 'application/pdf', pdfa: 'perdido' });
  expect(texto(anotado.datos)).toBe('%PDF-x');
  expect(pedido[2]).toMatchObject({ operation: 'pdf.anotar', doc: 'd1', autor: 'Ana' });

  const png = bytes('PNG!');
  const fallo = await motor.paginas(['d1'], { op: 'fondo' }, png).catch((x: unknown) => x);
  expect(fallo).toBeInstanceOf(ErrorPDF);
  expect(invalidaFirmas(fallo)).toBe(true);
  expect(pedido[3]!.docs).toEqual(['d1']);
  expect(pedido[3]!.fichero).not.toBe(png);
  expect(pedido[3]!.fichero).toEqual(png);

  // El recuadro de una firma: ni el documento ni la clave viajan al motor.
  const recuadro = {
    nombre: 'Νίκος',
    fecha: new Date('2026-12-21T10:00:00Z'),
    rect: [56, 56, 296, 130] as [number, number, number, number],
    trazos: [],
    giro: 90,
    primero: 7,
  };
  expect(await motor.firma(recuadro)).toEqual([bytes('<<>>')]);
  expect(Object.keys(pedido[4]!)).toEqual(['operation', 'campos']);
  expect(JSON.parse(texto(pedido[4]!.campos))).toEqual({
    ...recuadro,
    fecha: '2026-12-21T10:00:00.000Z',
  });

  motor.apagar();
  expect(cerrado()).toBe(true);
});

/** Un motor que apunta qué se le pidió, sin wasm. */
function motorQueApunta() {
  const llamadas: {
    que: string;
    docs: string[];
    campos: Record<string, string>;
    bytes?: string;
    prestado?: Uint8Array;
  }[] = [];
  const abiertos: string[] = [];
  const cerrados: string[] = [];
  const edicion = { datos: bytes('%PDF-nuevo'), tipo: 'application/pdf' };
  const motor: MotorPdf = {
    abrir: () => {
      const doc = `o${abiertos.length + 1}`;
      abiertos.push(doc);
      return Promise.resolve({ doc, contenido: {} as never });
    },
    render: () => Promise.resolve({}),
    certificado: () => Promise.reject(new Error('aquí no se abre con certificado')),
    firma: () => Promise.reject(new Error('aquí no se firma')),
    anotar: (doc, campos) => (
      llamadas.push({ que: 'anotar', docs: [doc], campos }),
      Promise.resolve(edicion)
    ),
    formulario: (doc, campos, _nombre, datos) => (
      llamadas.push({
        que: 'formulario',
        docs: [doc],
        campos,
        ...(datos ? { bytes: texto(datos) } : {}),
      }),
      Promise.resolve(edicion)
    ),
    hoja: (doc, campos, _nombre, { ficheros, datos }) => (
      llamadas.push({
        que: 'hoja',
        docs: [doc],
        campos,
        bytes: ficheros?.map((f) => `${f.nombre}=${texto(f.datos)}`).join() ?? texto(datos),
      }),
      Promise.resolve(edicion)
    ),
    crear: (op, ficheros) => (
      llamadas.push({
        que: 'crear',
        docs: [],
        campos: { op },
        bytes: ficheros.map((f) => texto(f)).join(),
      }),
      Promise.resolve({ ...edicion, datos: bytes('%PDF-pegado'), letrasPerdidas: true })
    ),
    paginas: (docs, campos, fichero) => (
      llamadas.push({
        que: 'paginas',
        docs,
        campos,
        ...(fichero ? { bytes: texto(fichero), prestado: fichero } : {}),
      }),
      Promise.resolve(edicion)
    ),
    herramienta: (doc, campos) => (
      llamadas.push({ que: 'herramienta', docs: [doc], campos }),
      Promise.resolve(edicion)
    ),
    proteger: (doc, campos) => (
      llamadas.push({ que: 'proteger', docs: [doc], campos }),
      Promise.resolve(edicion)
    ),
    editar: (doc, campos, imagen) => (
      llamadas.push({
        que: 'editar',
        docs: [doc],
        campos,
        ...(imagen ? { bytes: texto(imagen) } : {}),
      }),
      Promise.resolve({ ...edicion, reemplazos: 2 })
    ),
    comparar: () => Promise.resolve({}),
    texto: () => Promise.resolve({ paginas: [] }),
    verificar: () => Promise.resolve({ firmas: [], anclas: false }),
    adjunto: () => Promise.resolve(bytes('adjunto')),
    multimedia: (_, id) => Promise.resolve(bytes(`multimedia ${id}`)),
    cerrar: (doc) => (cerrados.push(doc), Promise.resolve()),
    apagar: () => undefined,
  };
  return { motor, llamadas, abiertos, cerrados };
}

test('aplicar en el dispositivo es la tabla del BFF: operación, campo de datos y copia', async () => {
  const { motor, llamadas, cerrados } = motorQueApunta();
  const base = { motor, doc: 'd1', nombre: 'Acta.pdf', autor: 'Ana' };
  const abrirOtro = (ruta: string) => motor.abrir(bytes(ruta)).then((a) => a.doc);

  const anotado = await aplicarEnDispositivo({
    ...base,
    abrirOtro,
    cuerpo: { op: 'anotar', datos: [{ pagina: 0, tipo: 'nota' }] },
  });
  expect(anotado.copia).toBe(false);
  expect(llamadas[0]).toEqual({
    que: 'anotar',
    docs: ['d1'],
    campos: { op: 'poner', anotaciones: '[{"pagina":0,"tipo":"nota"}]' },
  });
  const borrado = await aplicarEnDispositivo({
    ...base,
    abrirOtro,
    cuerpo: { op: 'borrar-trazos', datos: [{ pagina: 0, puntos: [[1, 2]], radio: 6 }] },
  });
  expect(borrado.copia).toBe(false);
  expect(llamadas.pop()).toEqual({
    que: 'anotar',
    docs: ['d1'],
    campos: { op: 'goma', anotaciones: '[{"pagina":0,"puntos":[[1,2]],"radio":6}]' },
  });

  const relleno = await aplicarEnDispositivo({
    ...base,
    abrirOtro,
    cuerpo: { op: 'rellenar', datos: { nombre: 'Ana' }, campos: { ocultar: '{"nif":true}' } },
  });
  expect(relleno.copia).toBe(false);
  expect(llamadas[1]!.campos).toEqual({
    op: 'rellenar',
    valores: '{"nombre":"Ana"}',
    ocultar: '{"nif":true}',
  });

  // Organizar deja SIEMPRE copia, con la palabra acotada como en el BFF.
  const girado = await aplicarEnDispositivo({
    ...base,
    abrirOtro,
    cuerpo: {
      op: 'paginas',
      campos: { op: 'rotar', paginas: '1', grados: 90 },
      sufijo: 'gi/ra..do',
    },
  });
  expect(girado).toMatchObject({ copia: true, sufijo: 'girado' });
  expect(llamadas[2]).toEqual({
    que: 'paginas',
    docs: ['d1'],
    campos: { op: 'rotar', paginas: '1', grados: '90' },
  });

  // Combinar abre los otros de la bóveda, en su orden, y los cierra al acabar.
  await aplicarEnDispositivo({
    ...base,
    abrirOtro,
    cuerpo: { op: 'paginas', campos: { op: 'combinar' }, rutas: ['/A.pdf', ' ', '/B.pdf'] },
  });
  expect(llamadas[3]!.docs).toEqual(['d1', 'o1', 'o2']);
  expect(llamadas[3]!.campos).toEqual({ op: 'combinar' });
  expect(cerrados).toEqual(['o1', 'o2']);

  await aplicarEnDispositivo({
    ...base,
    abrirOtro,
    cuerpo: {
      op: 'comprimir',
      campos: { nivel: 'a-medida', invalidar_firmas: '1' },
      datos: { quitar: ['capas'] },
    },
  });
  // Con el nombre del fichero, que es el título de la copia para imprenta si no hay otro.
  expect(llamadas[4]!.campos).toEqual({
    op: 'comprimir',
    nivel: 'a-medida',
    cambio: '{"quitar":["capas"]}',
    invalidar_firmas: '1',
    nombre: base.nombre,
  });

  // El resumen de los comentarios es otro documento.
  const resumen = { op: 'resumen-comentarios', campos: { agrupar: 'autor' } };
  expect(await aplicarEnDispositivo({ ...base, abrirOtro, cuerpo: resumen })).toMatchObject({
    copia: true,
  });
  expect(llamadas[5]).toMatchObject({
    que: 'herramienta',
    campos: { op: 'resumir-comentarios', agrupar: 'autor' },
  });

  expect(
    await aplicarEnDispositivo({ ...base, abrirOtro, cuerpo: { op: 'grises' } }),
  ).toMatchObject({ copia: true });
  expect(llamadas[6]).toMatchObject({ que: 'herramienta', campos: { op: 'grises' } });

  const escaneos = { op: 'escaneos', campos: { enderezar: '1', papel: '2' }, sufijo: 'mejorado' };
  expect(await aplicarEnDispositivo({ ...base, abrirOtro, cuerpo: escaneos })).toMatchObject({
    copia: true,
    sufijo: 'mejorado',
  });
  expect(llamadas[7]).toMatchObject({ que: 'herramienta', campos: { ...escaneos.campos } });

  expect(limpiarSufijo('  a b/../c\n')).toBe('a bc');
});

test('la cuarta entrega: proteger, censurar, sellos, editar, índice e importar, con la tabla del BFF', async () => {
  const { motor, llamadas } = motorQueApunta();
  const base = { motor, doc: 'd1', nombre: 'Acta.pdf', autor: 'Ana' };
  const abrirOtro = () => Promise.reject(new Error('no'));
  const aplicar = (cuerpo: Record<string, unknown>) =>
    aplicarEnDispositivo({ ...base, abrirOtro, cuerpo });

  // Proteger (AES-256 en el motor) y censurar dejan SIEMPRE copia, aunque se pida guardar.
  expect(
    await aplicar({
      op: 'proteger',
      destino: 'guardar',
      campos: { usuario: 'abre', dueno: 'dueño', permisos: 'imprimir' },
    }),
  ).toMatchObject({ copia: true, sufijo: 'proteger' });
  expect(llamadas.at(-1)).toEqual({
    que: 'proteger',
    docs: ['d1'],
    campos: { op: 'proteger', usuario: 'abre', dueno: 'dueño', permisos: 'imprimir' },
  });
  const zonas = [{ pagina: 0, x1: 1, y1: 2, x2: 3, y2: 4 }];
  expect(await aplicar({ op: 'redactar', datos: zonas, destino: 'guardar' })).toMatchObject({
    copia: true,
  });
  expect(llamadas.at(-1)!.campos).toEqual({ op: 'redactar', areas: JSON.stringify(zonas) });
  // Las propiedades no dejan copia: son el mismo documento.
  expect(await aplicar({ op: 'metadatos', datos: { Titulo: 'Acta' } })).toMatchObject({
    copia: false,
  });

  // Sellos y marcas de agua van por `paginas`, como en el servicio.
  await aplicar({ op: 'paginas', campos: { op: 'marca-agua', texto: 'BORRADOR' } });
  expect(llamadas.at(-1)).toMatchObject({
    que: 'paginas',
    campos: { op: 'marca-agua', texto: 'BORRADOR' },
  });

  expect(llamadas.at(-1)!.bytes).toBeUndefined();
  // Con una imagen o un PDF, el fichero va aparte, como al BFF.
  const logo = { op: 'marca-agua', nombre: 'logo.png' };
  await aplicar({ op: 'paginas', campos: logo, fichero: btoa('PNG!') });
  expect(llamadas.at(-1)).toMatchObject({ que: 'paginas', campos: logo, bytes: 'PNG!' });
  expect(llamadas.at(-1)!.prestado).toEqual(new Uint8Array(4)); // y se borra al acabar
  const roto = await aplicar({ op: 'paginas', campos: logo, fichero: '%' }).catch(
    (x: unknown) => x,
  );
  expect((roto as ErrorPDF).codigo).toBe('bad_attachment');

  // Editar texto, reemplazar (con `aplicar=1` y la búsqueda en JSON) y el índice.
  await aplicar({ op: 'editar-texto', datos: [{ pagina: 0, id: 1, nuevo: 'x' }] });
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'texto',
    cambios: '[{"pagina":0,"id":1,"nuevo":"x"}]',
  });
  const reemplazo = await aplicar({
    op: 'reemplazar-texto',
    busqueda: { buscar: 'a', reemplazar: 'b' },
    elegidas: [{ pagina: 0, id: 3 }],
  });
  expect(reemplazo.reemplazos).toBe(2);
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'buscar-reemplazar',
    aplicar: '1',
    busqueda: '{"buscar":"a","reemplazar":"b"}',
    elegidas: '[{"pagina":0,"id":3}]',
  });
  await aplicar({ op: 'indice', datos: [{ titulo: 'Uno', pagina: 0, nivel: 0 }] });
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'indice',
    marcadores: '[{"titulo":"Uno","pagina":0,"nivel":0}]',
  });
  // Cómo se abre se queda en el mismo documento, como sus propiedades.
  expect(await aplicar({ op: 'apertura', datos: { pagina: 2 } })).toMatchObject({ copia: false });
  expect(llamadas.at(-1)!.campos).toEqual({ op: 'apertura', apertura: '{"pagina":2}' });
  await aplicar({ op: 'cambiar-destino', datos: { id: 'YQ==', quitar: true } });
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'cambiar-destino',
    cambio: '{"id":"YQ==","quitar":true}',
  });
  await aplicar({ op: 'cambiar-articulo', datos: { cual: 0, quitar: true } });
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'cambiar-articulo',
    cambio: '{"cual":0,"quitar":true}',
  });
  await aplicar({ op: 'transiciones', campos: { paginas: '2' }, datos: { espera: 3 } });
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'transiciones',
    paginas: '2',
    transicion: '{"espera":3}',
  });

  // La imagen nueva llega como dataURL y al motor como bytes; una que no es imagen, no.
  // Se queda en el mismo documento: moverla es un gesto tras otro.
  const png = `data:image/png;base64,${btoa('PNG!')}`;
  const cambio = { pagina: 0, ids: ['7'], giro: 90 };
  expect(await aplicar({ op: 'editar-imagen', datos: cambio, imagen: png })).toMatchObject({
    copia: false,
  });
  expect(llamadas.at(-1)).toMatchObject({
    que: 'editar',
    campos: { op: 'imagen', cambio: JSON.stringify(cambio) },
    bytes: 'PNG!',
  });
  await aplicar({
    op: 'poner-imagen',
    datos: [1, 2, 3, 4],
    campos: { paginas: '2' },
    imagen: png,
  });
  expect(llamadas.at(-1)).toMatchObject({
    que: 'editar',
    campos: { op: 'poner-imagen', paginas: '2', rect: '[1,2,3,4]' },
    bytes: 'PNG!',
  });
  // Los textos, igual: en el mismo documento, con el cambio en JSON.
  for (const [op, motor] of [
    ['editar-bloque', 'bloque'],
    ['poner-texto', 'poner-texto'],
  ]) {
    const datos = { pagina: 0, texto: 'Hola' };
    expect(await aplicar({ op, datos })).toMatchObject({ copia: false });
    expect(llamadas.at(-1)).toMatchObject({
      que: 'editar',
      campos: { op: motor, cambio: JSON.stringify(datos) },
    });
  }
  const mala = await aplicar({
    op: 'editar-imagen',
    datos: cambio,
    imagen: 'data:text/html;base64,PHA+',
  }).catch((x: unknown) => x);
  expect(mala).toBeInstanceOf(ErrorPDF);
  expect((mala as ErrorPDF).codigo).toBe('bad_image');

  // El fichero que se adjunta llega en base64, como al BFF, y se queda en el mismo
  // documento; sin él falta el dato, y lo que no es base64 se dice con su código.
  const adjuntado = await aplicar({
    op: 'adjuntar',
    campos: { nombre: 'notas.txt', descripcion: 'Las notas' },
    adjunto: btoa('hola'),
  });
  expect(adjuntado.copia).toBe(false);
  expect(llamadas.at(-1)).toMatchObject({
    que: 'editar',
    campos: { op: 'adjuntar', nombre: 'notas.txt', descripcion: 'Las notas' },
    bytes: 'hola',
  });
  for (const [adjunto, codigo] of [
    [undefined, 'missing_data'],
    ['%%%', 'bad_attachment'],
  ] as const) {
    const e = await aplicar({ op: 'adjuntar', campos: { nombre: 'x' }, adjunto }).catch(
      (x: unknown) => x,
    );
    expect((e as ErrorPDF).codigo).toBe(codigo);
  }
  // Un vídeo de una página, igual; y su portada, como la imagen que es.
  const puesto = await aplicar({
    op: 'poner-multimedia',
    campos: { pagina: 1, nombre: 'clase.mp4' },
    datos: [1, 2, 30, 40],
    adjunto: btoa('hola'),
  });
  expect(puesto.copia).toBe(false);
  expect(llamadas.at(-1)).toMatchObject({
    campos: { op: 'poner-multimedia', pagina: '1', nombre: 'clase.mp4', rect: '[1,2,30,40]' },
    bytes: 'hola',
  });
  await aplicar({
    op: 'cambiar-multimedia',
    campos: { multimedia: '0.1' },
    imagen: `data:image/png;base64,${btoa('foto')}`,
  });
  expect(llamadas.at(-1)).toMatchObject({
    campos: { op: 'cambiar-multimedia', multimedia: '0.1' },
    bytes: 'foto',
  });
  const quitado = await aplicar({ op: 'quitar-adjunto', campos: { nombre: 'notas.txt', cual: 0 } });
  expect(quitado.copia).toBe(false);
  expect(llamadas.at(-1)).toEqual({
    que: 'editar',
    docs: ['d1'],
    campos: { op: 'quitar-adjunto', nombre: 'notas.txt', cual: '0' },
  });

  // Importar el XFDF: el texto del cuerpo, como bytes al motor; sin él, nada.
  await aplicar({ op: 'importar-datos', xfdf: '<xfdf/>' });
  expect(llamadas.at(-1)).toMatchObject({
    que: 'formulario',
    campos: { op: 'importar-datos' },
    bytes: '<xfdf/>',
  });
  const sinDatos = await aplicar({ op: 'importar-datos' }).catch((x: unknown) => x);
  expect((sinDatos as ErrorPDF).codigo).toBe('missing_data');
  // Los comentarios van igual, y sobre el mismo documento: no dejan copia.
  const traidos = await aplicar({ op: 'importar-comentarios', fdf: btoa('%FDF-1.2') });
  expect(llamadas.at(-1)).toMatchObject({
    que: 'formulario',
    campos: { op: 'importar-comentarios' },
    bytes: '%FDF-1.2',
  });
  expect(traidos.copia).toBe(false);
});

test('el motor manda la imagen y el XFDF como bytes, y lee las lecturas como JSON', async () => {
  const { e, pedido } = ejecutor((r) => {
    switch (r.operation) {
      case 'pdf.comparar':
        return { body: bytes('{"iguales":true,"diferencias":[]}') };
      case 'pdf.adjunto':
        return { body: bytes('<factura/>'), content_type: 'application/octet-stream' };
      default:
        return {
          body: bytes('%PDF-x'),
          content_type: 'application/pdf',
          xmp: true,
          reemplazos: 3,
          letras_sustituidas: 2,
          letras_perdidas: true,
          letras_como_texto: 4,
          imagenes_quitadas: 1,
          con_color: '1-2',
          escaneos: { escaneadas: '1-4', enderezadas: '2', limpias: '1-3' },
        };
    }
  });
  const motor = motorSobre(e);
  const imagen = bytes('PNG');
  const editado = await motor.editar('d1', { op: 'imagen' }, imagen);
  expect(editado).toMatchObject({
    xmp: true,
    reemplazos: 3,
    letrasSustituidas: 2,
    letrasComoTexto: 4,
    imagenesQuitadas: 1,
    conColor: '1-2',
    escaneos: { enderezadas: '2', limpias: '1-3' },
  });
  expect(pedido[0]!.imagen).toEqual(imagen);
  expect(pedido[0]!.imagen).not.toBe(imagen);
  const letrasPerdidas = (await motor.crear('texto-a-pdf', [bytes('Hola')])).letrasPerdidas;
  expect(letrasPerdidas).toBe(true);
  expect(pedido.pop()).toEqual({
    operation: 'pdf.crear',
    op: 'texto-a-pdf',
    ficheros: [{ datos: bytes('Hola') }],
  });
  await motor.formulario('d1', { op: 'importar-datos' }, 'a.pdf', bytes('<xfdf/>'));
  expect(texto(pedido[1]!.datos)).toBe('<xfdf/>');
  expect(await motor.comparar('d1', 'd2', { modo: 'texto' })).toEqual({
    iguales: true,
    diferencias: [],
  });
  expect(pedido[2]).toMatchObject({ operation: 'pdf.comparar', docs: ['d1', 'd2'] });
  expect(texto(await motor.adjunto('d1', 'factura.xml'))).toBe('<factura/>');
  expect(pedido[3]).toMatchObject({ operation: 'pdf.adjunto', doc: 'd1', nombre: 'factura.xml' });
  // Al adjuntar, el fichero va en `adjunto`, que es el campo que lee el motor
  // para esa operación (`pdf.EditOperationFile`), y no en `imagen`.
  await motor.editar('d1', { op: 'adjuntar', nombre: 'n.txt' }, bytes('hola'));
  expect(texto(pedido[4]!.adjunto)).toBe('hola');
  expect(pedido[4]).not.toHaveProperty('imagen');
  await motor.editar('d1', { op: 'poner-multimedia', nombre: 'n.mp4' }, bytes('hola'));
  expect(texto(pedido[5]!.adjunto)).toBe('hola');
  // Los de una página van por su `id`, y sin nombre: con los dos no se sabría cuál.
  expect(texto(await motor.multimedia('d1', '0.2'))).toBe('<factura/>');
  expect(pedido[6]).toMatchObject({ operation: 'pdf.adjunto', doc: 'd1', multimedia: '0.2' });
  expect(pedido[6]).not.toHaveProperty('nombre');
});

test('la página pintada, para imprimirla como imagen, también se pide aquí', async () => {
  const { motor } = motorQueApunta();
  const pedidas: unknown[][] = [];
  motor.render = async (...x) => (pedidas.push(x.slice(1)), { 1: '<svg/>' });
  const f = fuenteLocal({
    motor,
    repositorio: {} as never,
    signal: new AbortController().signal,
    pdf: { ruta: '/a.pdf', nombre: 'a.pdf' } as never,
    datos: bytes('%PDF'),
    autor: 'Ana',
  });
  await f.contenido();
  await f.render('1', 2, undefined, { pintada: '1' });
  expect(pedidas.at(-1)).toEqual(['1', 2, { pintada: '1' }]);
});

test('lo que hay en unas páginas se le pregunta al motor de aquí', async () => {
  const { motor, llamadas } = motorQueApunta();
  const hay = { imagenes: [{ id: '1' }], objetos: [{ id: '2' }], textos: [{ id: '3' }] };
  const { editar, herramienta } = motor;
  const datos = () => bytes(JSON.stringify(hay));
  motor.editar = async (...x) => ({ ...(await editar(...x)), datos: datos() });
  motor.herramienta = async (...x) => ({ ...(await herramienta(...x)), datos: datos() });
  const f = fuenteLocal({
    motor,
    repositorio: {} as never,
    signal: new AbortController().signal,
    pdf: { ruta: '/a.pdf', nombre: 'a.pdf' } as never,
    datos: bytes('%PDF'),
    autor: 'Ana',
  });
  await f.contenido();
  expect((await f.imagenes('1-3')).imagenes).toEqual(hay.imagenes as never);
  expect((await f.objetos('1-3')).objetos).toEqual(hay.objetos as never);
  expect((await f.textos('1-3')).textos).toEqual(hay.textos as never);
  expect(llamadas.map((x) => x.campos)).toEqual(
    ['imagenes', 'objetos', 'textos'].map((op) => ({ op, paginas: '1-3' })),
  );
  // Las etiquetas, las de todo el documento.
  expect(await f.accesibilidad()).toEqual(hay as never);
  expect(llamadas.at(-1)!.campos).toEqual({ op: 'accesibilidad' });
  expect(await f.comprobarImprenta({ condicion: 'fogra47', ppp: 300 })).toEqual(hay as never);
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'comprobar-imprenta',
    condicion: 'fogra47',
    ppp: '300',
  });
  expect(await f.tintas({ pagina: 3, sobreimpresion: '0' })).toEqual(hay as never);
  expect(llamadas.at(-1)!.campos).toEqual({ op: 'tintas', pagina: '3', sobreimpresion: '0' });
  // Los títulos y lo que ocupa, también.
  expect(await f.proponerIndice()).toEqual(hay as never);
  expect(await f.acciones()).toEqual(hay as never);
  expect(await f.censuraPendiente()).toEqual(hay as never);
  expect(await f.articulos()).toEqual(hay as never);
  expect(await f.destinos()).toEqual(hay as never);
  expect(await f.espacio()).toEqual(hay as never);
  expect(await f.fuentes()).toEqual(hay as never);
  expect(llamadas.slice(-7).map((x) => x.campos.op)).toEqual([
    'proponer-indice',
    'acciones',
    'censura-pendiente',
    'articulos',
    'destinos',
    'espacio',
    'fuentes',
  ]);
  expect(await f.proponerDivision({ por: 'blancas' })).toEqual(hay as never);
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'proponer-division',
    division: '{"por":"blancas"}',
  });
  const fichero = await f.exportar('2-3', { formato: 'pptx', sin_imagenes: true });
  expect(JSON.parse(await fichero.text())).toEqual(hay);
  expect(llamadas.at(-1)!.campos).toEqual({
    op: 'exportar',
    paginas: '2-3',
    exportar: '{"formato":"pptx","sin_imagenes":true}',
  });
  expect(await f.optimizable()).toEqual(hay as never);
  expect(llamadas.at(-1)).toMatchObject({ que: 'herramienta', campos: { op: 'optimizable' } });
  expect(await f.contar('2', 'uno')).toEqual(hay as never);
  expect(llamadas.at(-1)!.campos).toEqual({ op: 'contar', paginas: '2', texto: 'uno' });
  await f.textoMarcado({ formato: 'md', idioma: 'es', rotulos: '{}' }).catch(() => undefined);
  expect(llamadas.at(-1)).toMatchObject({
    campos: { op: 'texto-marcado', formato: 'md', idioma: 'es', rotulos: '{}' },
  });
  await f.cerrar();
});

test('comparar con otro, de la bóveda o del equipo, lo abre una vez y lo cierra al acabar', async () => {
  const { motor } = motorQueApunta();
  const hecho: string[] = [];
  motor.abrir = (datos, clave) => {
    hecho.push(`abre ${texto(datos)} ${clave ?? ''}`.trim());
    return Promise.resolve({ doc: texto(datos), contenido: { total: 1 } as never });
  };
  motor.comparar = (a, b, campos) => {
    hecho.push(`${a} ${b} ${JSON.stringify(campos)}`);
    return Promise.resolve({ iguales: true } as never);
  };
  motor.render = (doc, paginas, escala, { firma, lineas = '' } = {}) => {
    hecho.push(`dibuja ${doc} ${paginas} ${escala} ${firma || lineas}`.trim());
    return Promise.resolve({ '1': '<svg/>' });
  };
  motor.cerrar = (doc) => Promise.resolve(void hecho.push(`cierra ${doc}`));
  const f = fuenteLocal({
    motor,
    repositorio: {
      root: () => Promise.resolve({ id: 'raiz' }),
      children: () =>
        Promise.resolve({
          folders: [],
          files: [{ id: 'u', name: 'uno.pdf', size_bytes: 3 }],
          next_cursor: '',
        }),
      download: async (id: string, sink: StorageFileSink) => {
        await sink.write(bytes(`%${id}%`));
        await sink.commit();
      },
    } as never,
    signal: new AbortController().signal,
    pdf: { ruta: '/a.pdf', nombre: 'a.pdf' } as never,
    datos: bytes('%PDF'),
    autor: 'Ana',
  });
  await f.contenido('mía');
  const uno = f.compararCon({ de: new File(['%f%'], 'suelto.pdf'), clave: 'abre' }, 'mía');
  expect((await uno.comparar()).otro).toEqual({ total: 1 } as never);
  expect((await uno.render('1', 2)).paginas).toEqual({ '1': '<svg/>' });
  // Al revés, el abierto es el segundo.
  await uno.visualDePagina('3-4', 16, true);
  const dos = f.compararCon({ de: '/uno.pdf' });
  await dos.comparar();
  uno.soltar(); // ya no es el suyo
  await dos.visual('1-1 0-2', 16, false);
  dos.soltar();
  await new Promise((r) => setTimeout(r));
  expect(hecho).toEqual([
    'abre %PDF mía',
    'abre %f% abre',
    '%PDF %f% {"modo":"lado"}',
    'dibuja %f% 1 2',
    '%f% %PDF {"modo":"visual","parejas":"3-4","tolerancia":"16"}',
    'cierra %f%',
    'abre %u%',
    '%PDF %u% {"modo":"lado"}',
    '%PDF %u% {"modo":"visual","parejas":"1-1 0-2","tolerancia":"16"}',
    'cierra %u%',
  ]);
  const nada = f.compararCon({ de: '/no está.pdf' });
  expect(((await nada.comparar().catch((x: unknown) => x)) as ErrorPDF).codigo).toBe(
    'download_failed',
  );
  const grande = new File([], 'x.pdf');
  Object.defineProperty(grande, 'size', { value: 1e12 });
  const pesa = await f
    .compararCon({ de: grande })
    .comparar()
    .catch((x: unknown) => x);
  expect((pesa as ErrorPDF).codigo).toBe('too_large');
  // Lo que se firmó está en el mismo fichero: ni se abre ni se cierra nada.
  hecho.length = 0;
  motor.comparar = (a, b, campos) => {
    hecho.push(`${a} ${b} ${JSON.stringify(campos)}`);
    return Promise.resolve({ hojas_a: [{ numero: 1 }] } as never);
  };
  const firmado = f.compararCon({ firma: 2 });
  expect((await firmado.comparar()).otro).toEqual({ paginas: [{ numero: 1 }] } as never);
  await firmado.render('1', 1);
  firmado.soltar();
  await f.render('2', 1, 'mía', { lineas: 'finas' });
  expect(hecho).toEqual([
    '%PDF %PDF {"modo":"lado","firma":"2"}',
    'dibuja %PDF 1 1 2',
    'dibuja %PDF 2 1 finas',
  ]);
  await f.cerrar();
});

test('los cambios como comentarios se piden al derecho o al revés y van al segundo', async () => {
  const { motor } = motorQueApunta();
  const pedidos: unknown[] = [];
  motor.abrir = (datos) => Promise.resolve({ doc: texto(datos), contenido: {} as never });
  motor.comparar = (a, b, campos) => {
    pedidos.push([a, b, campos]);
    return Promise.resolve({ anotaciones: [{ pagina: pedidos.length }] } as never);
  };
  const f = fuenteLocal({
    motor,
    repositorio: {} as never,
    signal: new AbortController().signal,
    pdf: { ruta: '/Casos/a.pdf', nombre: 'a.pdf' } as never,
    datos: bytes('%PDF'),
    autor: 'Ana',
  });
  await f.contenido('mía');
  const encargos: unknown[] = [];
  f.encadenar = (e) => {
    encargos.push(e);
    return Promise.resolve({ path: '/x.pdf', copia: true, numeros: {} });
  };
  const de = new File(['%f%'], 'suelto.pdf');
  const copia = { rotulos: '{}', sufijo: 'x', firmados: false };
  const con = f.compararCon({ de, clave: 'suya' }, 'mía');
  await con.comentado({ ...copia, alReves: false });
  await con.comentado({ ...copia, alReves: true, firmados: true });
  await f.compararCon({ firma: 2 }, 'mía').comentado({ ...copia, alReves: false });
  const campos = { modo: 'lado', salida: 'comentarios', rotulos: '{}' };
  expect(pedidos).toEqual([
    ['%PDF', '%f%', campos],
    ['%f%', '%PDF', campos],
    ['%PDF', '%PDF', { ...campos, firma: '2' }],
  ]);
  const paso = (pagina: number) => [{ op: 'anotar', datos: [{ pagina }] }];
  const suya = { ruta: '/Casos/suelto.pdf', fichero: de, clave: 'suya' };
  const abierto = { ruta: '/Casos/a.pdf', clave: 'mía' };
  expect(encargos).toEqual([
    { ...suya, sufijo: 'x', firmados: false, pasos: paso(1) },
    { ...abierto, sufijo: 'x', firmados: true, pasos: paso(2) },
    { ...abierto, sufijo: 'x', firmados: false, pasos: paso(3) },
  ]);
  await f.cerrar();
});

test('los datos de los formularios de la bóveda no salen de aquí', async () => {
  const { motor, llamadas } = motorQueApunta();
  const carpetas: Record<string, Record<string, unknown>[]> = {
    raiz: [{ id: 'otra', name: 'Impresos' }],
    otra: [],
  };
  const pdfs = [
    { id: 'u', name: 'uno.pdf', size_bytes: 3 },
    { id: 'n', name: 'notas.txt', size_bytes: 3 },
    { id: 'd', name: 'dos.pdf', size_bytes: 3 },
  ];
  const f = fuenteLocal({
    motor,
    repositorio: {
      root: () => Promise.resolve({ id: 'raiz' }),
      children: (id: string) =>
        Promise.resolve({
          folders: carpetas[id],
          files: id === 'otra' ? pdfs : [],
          next_cursor: '',
        }),
      download: async (id: string, sink: StorageFileSink) => {
        if (id === 'd') throw new Error('no llega entero');
        await sink.write(bytes(`%${id}%`));
        await sink.commit();
      },
    } as never,
    signal: new AbortController().signal,
    pdf: { ruta: '/a.pdf', nombre: 'a.pdf' } as never,
    datos: bytes('%PDF'),
    autor: 'Ana',
  });
  await f.contenido('clave');
  const r = await f.hojaDeDatos({
    campos: { op: 'reunir', idioma: 'es' },
    rutas: ['/Impresos/', '/Impresos/uno.pdf', '/no está.pdf', '/../'],
    ficheros: [new File(['%f%'], 'suelto.pdf')],
  });
  expect(await r.datos.text()).toBe('%PDF-nuevo');
  expect(r.informe.omitidos).toEqual(
    ['dos.pdf', '/no está.pdf', '/../'].map((nombre) => ({ nombre, motivo: 'download_failed' })),
  );
  expect(llamadas).toEqual([
    {
      que: 'hoja',
      docs: ['o1'],
      campos: { op: 'reunir', idioma: 'es', clave: 'clave' },
      bytes: 'uno.pdf=%u%,suelto.pdf=%f%',
    },
  ]);
  await f.hojaDeDatos({ campos: { op: 'repartir' }, hoja: btoa('a,b') });
  expect(llamadas[1]).toMatchObject({ que: 'hoja', campos: { op: 'repartir' }, bytes: 'a,b' });
  const nada = f.hojaDeDatos({ campos: { op: 'reunir' }, rutas: ['/no está.pdf'] });
  expect(await nada.catch((x: unknown) => x)).toBeInstanceOf(ErrorPDF);
  expect(llamadas).toHaveLength(2);
  await f.cerrar();
});

test('varios pasos sobre uno de la bóveda no salen de aquí, y dejan una copia cifrada', async () => {
  const { motor, llamadas, abiertos, cerrados } = motorQueApunta();
  const abre: [string, string | undefined][] = [];
  const { abrir } = motor;
  motor.abrir = (datos, clave) => {
    abre.push([texto(datos), clave]);
    if (texto(datos) === '%u%' && clave !== 'abre')
      return Promise.reject(new ErrorPDF('x', 'pdf_password_required'));
    return abrir(datos, clave);
  };
  motor.paginas = (docs, campos) => {
    llamadas.push({ que: 'paginas', docs, campos });
    return Promise.resolve({ datos: bytes('%bates'), tipo: 'application/pdf', siguiente: '8' });
  };
  // Lo que deja un paso se borra al pasar al siguiente: cada vez, uno nuevo.
  motor.proteger = (doc, campos) => {
    llamadas.push({ que: 'proteger', docs: [doc], campos });
    return Promise.resolve({ datos: bytes('%PDF-nuevo'), tipo: 'application/pdf' });
  };
  const subidos: [string, string, string][] = [];
  const tipos: [string, string][] = [];
  const pdfs = [
    { id: 'u', name: '10.pdf', size_bytes: 3, folder_id: 'otra' },
    { id: 'd', name: '9.pdf', size_bytes: 3, folder_id: 'otra' },
    { id: 'n', name: 'notas.txt', size_bytes: 3, folder_id: 'otra' },
  ];
  const f = fuenteLocal({
    motor,
    repositorio: {
      root: () => Promise.resolve({ id: 'raiz' }),
      file: (id: string) =>
        Promise.resolve(pdfs.find((x) => x.id === id) ?? { id, name: 'a.pdf', folder_id: 'raiz' }),
      children: (id: string) =>
        Promise.resolve({
          folders: id === 'raiz' ? [{ id: 'otra', name: 'Casos' }] : [],
          files: id === 'otra' ? pdfs : [],
          next_cursor: '',
        }),
      download: async (id: string, sink: StorageFileSink) => {
        await sink.write(bytes(`%${id}%`));
        await sink.commit();
      },
      upload: async (carpeta: string, nombre: string, tipo: string, datos: Blob) => {
        subidos.push([carpeta, nombre, await datos.text()]);
        tipos.push([tipo, datos.type]);
        return { id: 'nuevo', name: nombre };
      },
    } as never,
    signal: new AbortController().signal,
    pdf: { id: 'a', ruta: '/a.pdf', nombre: 'a.pdf' } as never,
    datos: bytes('%PDF'),
    autor: 'Ana',
  });
  expect(await f.pdfsDe(['/a.pdf', '/Casos/', '/No/'])).toEqual({
    rutas: ['/a.pdf', '/Casos/9.pdf', '/Casos/10.pdf'],
    omitidos: [{ nombre: '/No/', motivo: 'download_failed' }],
  });
  const pasos = [{ op: 'sanear' }, { op: 'paginas', campos: { op: 'bates', texto: 'EXP' } }];
  const r = await f.encadenar({
    ruta: '/Casos/10.pdf',
    pasos,
    clave: 'abre',
    numeros: { 1: '5' },
    sufijo: 'Expediente: ya',
  });
  expect(r).toEqual({ path: '/Casos/10 (Expediente ya).pdf', copia: true, numeros: { 1: '8' } });
  expect(abre.splice(0)).toEqual([
    ['%u%', undefined],
    ['%u%', 'abre'],
    ['%PDF-nuevo', 'abre'],
  ]);
  expect(llamadas.map((x) => x.campos)).toEqual([
    { op: 'sanear' },
    { op: 'bates', texto: 'EXP', desde: '5' },
  ]);
  // El abierto, y uno del equipo, que va a su lado.
  await f.encadenar({ ruta: '/a.pdf', pasos, sufijo: 'x' });
  const fichero = new File(['%f%'], 'suelto.pdf');
  const suelto = await f.encadenar({ ruta: '/suelto.pdf', fichero, pasos, sufijo: 'x' });
  expect(suelto.path).toBe('/suelto (x).pdf');
  expect(subidos).toEqual([
    ['otra', '10 (Expediente ya).pdf', '%bates'],
    ['raiz', 'a (x).pdf', '%bates'],
    ['raiz', 'suelto (x).pdf', '%bates'],
  ]);
  expect(cerrados).toEqual(abiertos);
  // El abierto sigue entero, y uno que no está se dice.
  const igual = await f.encadenar({ ruta: '/a.pdf', pasos: [], sufijo: 'x' });
  expect([igual.copia, subidos.length]).toEqual([false, 3]);
  await f.encadenar({ ruta: '/a.pdf', pasos, sufijo: 'x' });
  expect(abre.map(([de]) => de).filter((de) => de !== '%PDF-nuevo')).toEqual([
    '%PDF',
    '%f%',
    '%PDF',
  ]);
  const nada = await f.encadenar({ ruta: '/no.pdf', pasos, sufijo: 'x' }).catch((x: unknown) => x);
  expect((nada as ErrorPDF).codigo).toBe('download_failed');
  // Exportado, la copia es de su formato: en unos pasos y suelto.
  motor.editar = (doc, campos) => {
    llamadas.push({ que: 'editar', docs: [doc], campos });
    return Promise.resolve({ datos: bytes('PK'), tipo: 'ms/word' });
  };
  subidos.length = tipos.length = llamadas.length = 0;
  const exportar = { op: 'exportar', datos: { formato: 'docx' } };
  await f.encadenar({ ruta: '/Casos/9.pdf', pasos: [exportar], sufijo: 'x' });
  await f.contenido();
  expect((await f.aplicar({ ...exportar, sufijo: 'y' })).path).toBe('/a (y).docx');
  expect(subidos).toEqual([
    ['otra', '9 (x).docx', 'PK'],
    ['raiz', 'a (y).docx', 'PK'],
  ]);
  expect(tipos).toEqual([
    ['ms/word', 'ms/word'],
    ['ms/word', 'ms/word'],
  ]);
  expect(llamadas.map((x) => x.campos)).toEqual([
    { op: 'exportar', exportar: '{"formato":"docx","nombres":{"documento":"9"}}' },
    { op: 'exportar', exportar: '{"formato":"docx"}' },
  ]);
  // Buscar en otro lo abre, le pregunta y lo cierra, también si falla.
  abre.length = llamadas.length = 0;
  let falla = false;
  motor.editar = (doc, campos) => {
    llamadas.push({ que: 'editar', docs: [doc], campos });
    if (falla) return Promise.reject(new ErrorPDF('x', 'pdf_unreadable'));
    return Promise.resolve({ datos: bytes('{"coincidencias":[]}'), tipo: 'application/json' });
  };
  const busqueda = { textos: ['Ana'] };
  expect(await f.buscarEnOtro({ ruta: '/Casos/9.pdf' }, busqueda)).toMatchObject({
    coincidencias: [],
  });
  falla = true;
  const roto = f.buscarEnOtro({ ruta: '/suelto.pdf', fichero }, busqueda);
  expect(await roto.catch((x: ErrorPDF) => x.codigo)).toBe('pdf_unreadable');
  expect(abre).toEqual([
    ['%d%', undefined],
    ['%f%', undefined],
  ]);
  expect(llamadas.map((x) => x.campos)).toEqual(
    Array(2).fill({ op: 'buscar-zonas', busqueda: JSON.stringify(busqueda) }),
  );
  // El que se está viendo se cierra con el estudio.
  await f.cerrar();
  expect(cerrados.toSorted()).toEqual(abiertos.toSorted());
});

test('lo que no se hace en el dispositivo se dice, sin llamar al motor', async () => {
  const { motor, llamadas } = motorQueApunta();
  for (const op of ['reconocer-texto', 'capa-de-texto', 'firmar', 'firmar-certificado', 'x']) {
    expect(seHaceEnElDispositivo(op)).toBe(false);
    const e = await aplicarEnDispositivo({
      motor,
      doc: 'd1',
      nombre: 'Acta.pdf',
      autor: 'Ana',
      abrirOtro: () => Promise.reject(new Error('no')),
      cuerpo: { op },
    }).catch((x: unknown) => x);
    expect(e).toBeInstanceOf(ErrorPDF);
    expect(mensajeDeError(e, t, 'pdf.error.apply')).toBe(t('pdf.vault.unavailable'));
  }
  expect(llamadas).toHaveLength(0);
});

test('lo demás que hace el servidor se hace también aquí, y deja copia lo mismo', async () => {
  const fuente = (f: string) => Bun.file(new URL(f, import.meta.url)).text();
  const operaciones = (texto: string, tabla: string, copia: string) => {
    const suya = texto.slice(texto.indexOf(`const ${tabla}`)).split('\n};')[0]!;
    return new Map(
      [...suya.matchAll(/^ {2}'?([\w-]+)'?: \{([^}]*)\}/gm)].map((m) => [
        m[1]!,
        m[2]!.includes(`${copia}: true`),
      ]),
    );
  };
  const enElServidor = operaciones(
    await fuente('../../pages/api/pdf-aplicar.ts'),
    'OPERACIONES',
    'siempreCopia',
  );
  const aqui = operaciones(await fuente('./aplicarLocal.ts'), 'LOCALES', 'copia');
  expect(enElServidor.size).toBeGreaterThan(50);
  // Firmar va por su diálogo, y lo demás necesita un servicio.
  for (const op of ['firmar', 'firmar-certificado', 'cartera', 'validacion'])
    enElServidor.delete(op);
  for (const op of ['capa-de-texto', 'reconocer-texto', 'corregir-texto']) enElServidor.delete(op);
  const ordenadas = (de: Map<string, boolean>) => [...de].sort(([a], [b]) => a.localeCompare(b));
  expect(ordenadas(aqui)).toEqual(ordenadas(enElServidor));
});

test('el motor se carga solo en el estudio de la bóveda, y solo al abrir', async () => {
  const fuente = (f: string) => Bun.file(new URL(f, import.meta.url)).text();
  const motorPdf = await fuente('./motorPdf.ts');
  // El runtime (worker y wasm) entra por `import()` dinámico, no al cargar la página.
  expect(motorPdf).toContain("await import('@sytue/offline/pqc/runtime')");
  expect(motorPdf).not.toMatch(/^import .*@sytue\/offline\/pqc\/runtime/m);
  const estudio = await fuente('../EstudioBoveda.tsx');
  expect(estudio).not.toContain('@sytue/offline/pqc/runtime');
  // El estudio del servidor ni lo conoce.
  for (const f of ['../PdfApp.tsx', '../Paneles.tsx', '../Barra.tsx'])
    expect(await fuente(f)).not.toContain('motorPdf');
});

test('en la bóveda se combina también lo pegado, cada uno con su marcador', async () => {
  const { motor, llamadas, cerrados } = motorQueApunta();
  const traidos: string[] = [];
  const prestados: Uint8Array[] = [];
  const { abrir } = motor;
  motor.abrir = (pdf, clave) => (prestados.push(pdf), traidos.push(texto(pdf)), abrir(pdf, clave));
  const pedir = (rutas: unknown[]) =>
    aplicarEnDispositivo({
      motor,
      doc: 'd1',
      nombre: 'Acta.pdf',
      autor: 'Ana',
      abrirOtro: (ruta) => motor.abrir(bytes(ruta)).then((a) => a.doc),
      cuerpo: {
        op: 'paginas',
        campos: { op: 'combinar' },
        rutas,
        marcadores: ['Acta', 'Nada', 'Pegado', ''],
      },
    });
  await pedir([' ', { pdf: btoa('%PDF-pegado') }, '/B.pdf']);
  expect(traidos).toEqual(['%PDF-pegado', '/B.pdf']);
  expect(prestados[0]!.every((b) => b === 0)).toBe(true); // abierto, no se queda en claro
  expect(llamadas[0]).toMatchObject({
    docs: ['d1', 'o1', 'o2'],
    campos: { op: 'combinar', marcadores: '["Acta","Pegado",""]' },
  });
  expect(cerrados).toEqual(['o1', 'o2']);
  await expect(pedir(['/A.pdf', { pdf: '%%' }])).rejects.toMatchObject({
    codigo: 'bad_attachment',
  });
  expect(cerrados).toEqual(['o1', 'o2', 'o3']);
});

test('lo copiado se hace PDF en el dispositivo, sin el servidor', async () => {
  const { motor, llamadas } = motorQueApunta();
  const f = fuenteLocal({
    motor,
    repositorio: {} as never,
    signal: new AbortController().signal,
    pdf: { ruta: '/a.pdf', nombre: 'a.pdf' } as never,
    datos: bytes('%PDF'),
    autor: 'Ana',
  });
  const hecho = await f.hacerPdf({ texto: 'Hola 🎉' });
  expect([await hecho.pdf.text(), hecho.incompleto]).toEqual(['%PDF-pegado', true]);
  await f.hacerPdf({ imagenes: [new File(['una'], ''), new File(['dos'], '')] });
  expect(llamadas.map((l) => [l.campos.op, l.bytes])).toEqual([
    ['texto-a-pdf', 'Hola 🎉'],
    ['imagenes-a-pdf', 'una,dos'],
  ]);
  const pdf = new File(['%PDF'], 'a.pdf');
  expect(await f.hacerPdf({ pdf })).toEqual({ pdf, incompleto: false });
  await expect(f.hacerPdf({ imagenes: [] })).rejects.toThrow('vacio');
  expect(llamadas.length).toBe(2);
});

test('en la lista de combinar de la bóveda vale la ruta de una imagen', async () => {
  const { motor, llamadas, cerrados } = motorQueApunta();
  const subidos: { carpeta: string; nombre: string; tipo: string }[] = [];
  const repositorio = {
    root: async () => ({ id: 'raiz' }),
    children: async (id: string) => {
      if (id === 'raiz') {
        return {
          folders: [{ id: 'fotos', name: 'Fotos' }],
          files: [
            {
              id: 'f1',
              folder_id: 'raiz',
              name: 'Acta.pdf',
              content_type: 'application/pdf',
              size_bytes: 10,
            },
          ],
          next_cursor: '',
        };
      }
      if (id === 'fotos') {
        return {
          folders: [],
          files: [
            {
              id: 'img1',
              folder_id: 'fotos',
              name: 'recibo.jpg',
              content_type: 'image/jpeg',
              size_bytes: 8,
            },
            {
              id: 'txt1',
              folder_id: 'fotos',
              name: 'nota.txt',
              content_type: 'text/plain',
              size_bytes: 4,
            },
          ],
          next_cursor: '',
        };
      }
      return { folders: [], files: [], next_cursor: '' };
    },
    file: async (id: string) => ({ id, folder_id: 'raiz', name: 'Acta.pdf' }),
    download: async (id: string, sink: StorageFileSink) => {
      await sink.write(bytes(id === 'img1' ? 'JPEGDATA' : '%PDF-1.4'));
      await sink.commit();
    },
    upload: async (carpeta: string, nombre: string, tipo: string) => {
      subidos.push({ carpeta, nombre, tipo });
      return { id: 'nuevo', name: nombre };
    },
  };
  const f = fuenteLocal({
    motor,
    repositorio: repositorio as never,
    signal: new AbortController().signal,
    pdf: { id: 'f1', ruta: '/Acta.pdf', nombre: 'Acta.pdf', modificado: null },
    datos: bytes('%PDF-1.4'),
    autor: 'Ana',
  });
  await f.contenido('');
  const res = await f.aplicar({
    op: 'paginas',
    campos: { op: 'combinar' },
    rutas: ['/Fotos/recibo.jpg'],
    sufijo: 'combinado',
  });
  expect(res.copia).toBe(true);
  expect(llamadas.map((l) => l.que)).toEqual(['crear', 'paginas']);
  expect(llamadas[0]).toMatchObject({ campos: { op: 'imagenes-a-pdf' }, bytes: 'JPEGDATA' });
  expect(llamadas[1]!.docs).toHaveLength(2);
  expect(cerrados).toHaveLength(1);
  expect(subidos).toEqual([
    { carpeta: 'raiz', nombre: 'Acta (combinado).pdf', tipo: 'application/pdf' },
  ]);
  // Un fichero que no es ni PDF ni imagen sigue fallando con 404.
  await expect(
    f.aplicar({ op: 'paginas', campos: { op: 'combinar' }, rutas: ['/Fotos/nota.txt'] }),
  ).rejects.toMatchObject({ codigo: 'download_failed' });
});

test('en el dispositivo escala-pagina va a editar y prepararImpresion llama a paginas op=imprimir', async () => {
  expect(seHaceEnElDispositivo('escala-pagina')).toBe(true);
  const { motor, llamadas } = motorQueApunta();
  const r = await aplicarEnDispositivo({
    motor,
    doc: 'd1',
    nombre: 'Plano.pdf',
    cuerpo: {
      op: 'escala-pagina',
      datos: { escala: 200, unidad: 'm' },
      campos: { pagina: '3' },
    },
    autor: 'Ana',
    abrirOtro: () => Promise.reject(new Error('no')),
  });
  expect(r.copia).toBe(false);
  expect(llamadas[0]).toMatchObject({
    que: 'editar',
    docs: ['d1'],
    campos: { op: 'escala-pagina', escala: '{"escala":200,"unidad":"m"}', pagina: '3' },
  });

  const f = fuenteLocal({
    motor,
    repositorio: {} as never,
    signal: new AbortController().signal,
    pdf: { id: 'f1', ruta: '/Plano.pdf', nombre: 'Plano.pdf', modificado: null },
    datos: bytes('%PDF-1.4'),
    autor: 'Ana',
  });
  await f.contenido('');
  const blob = await f.prepararImpresion!({
    marcadores: '0,2',
    marcas: '1',
    sangrado: '3',
    sobreimpresion: '1',
  });
  expect(blob.type).toBe('application/pdf');
  expect(await blob.text()).toBe('%PDF-nuevo');
  expect(llamadas.at(-1)).toMatchObject({
    que: 'paginas',
    campos: {
      op: 'imprimir',
      marcadores: '0,2',
      marcas: '1',
      sangrado: '3',
      sobreimpresion: '1',
    },
  });
});

test('motor.crear con op=plantilla manda campos JSON sin ficheros de entrada', async () => {
  const { e, pedido } = ejecutor(() => ({
    body: bytes('%PDF-plantilla'),
    content_type: 'application/pdf',
  }));
  const motor = motorSobre(e);
  const res = await motor.crear('plantilla', [], {
    plantilla: 'acta',
    tamano: 'a4',
    horizontal: 'false',
    paginas: '2',
    titulo: 'Reunión',
  });
  expect(texto(res.datos)).toBe('%PDF-plantilla');
  expect(pedido[0]).toMatchObject({ operation: 'pdf.crear', op: 'plantilla' });
  expect(pedido[0]!.campos).toBeInstanceOf(Uint8Array);
  expect(JSON.parse(texto(pedido[0]!.campos))).toEqual({
    plantilla: 'acta',
    tamano: 'a4',
    horizontal: 'false',
    paginas: '2',
    titulo: 'Reunión',
  });
});

test('en el dispositivo exportar-formulario, proteger-certificado y texto-paginas usan el motor local', async () => {
  expect(seHaceEnElDispositivo('exportar-formulario')).toBe(true);
  expect(seHaceEnElDispositivo('proteger-certificado')).toBe(true);

  const { motor, llamadas } = motorQueApunta();
  motor.formulario = (doc, campos) => {
    llamadas.push({ que: 'formulario', docs: [doc], campos });
    return Promise.resolve({ datos: bytes('<xfdf/>'), tipo: 'application/vnd.adobe.xfdf' });
  };
  motor.herramienta = (doc, campos) => {
    llamadas.push({ que: 'herramienta', docs: [doc], campos });
    return Promise.resolve({
      datos: bytes(JSON.stringify({ paginas: ['Texto de página 1', 'Texto de página 2'] })),
      tipo: 'application/json',
    });
  };

  const exp = await aplicarEnDispositivo({
    motor,
    doc: 'd1',
    nombre: 'Alta.pdf',
    cuerpo: { op: 'exportar-formulario', campos: { formato: 'xfdf', idioma: 'es' } },
    autor: 'Ana',
    abrirOtro: () => Promise.reject(new Error('no')),
  });
  expect(exp.copia).toBe(true);
  expect(exp.tipo).toBe('application/vnd.adobe.xfdf');
  expect(llamadas[0]).toMatchObject({
    que: 'formulario',
    docs: ['d1'],
    campos: { op: 'exportar-datos', formato: 'xfdf', idioma: 'es' },
  });

  const pem = '-----BEGIN CERTIFICATE-----\nAA==\n-----END CERTIFICATE-----';
  const prot = await aplicarEnDispositivo({
    motor,
    doc: 'd1',
    nombre: 'Alta.pdf',
    cuerpo: {
      op: 'proteger-certificado',
      campos: { certificados: pem, permisos: 'imprimir,copiar' },
    },
    autor: 'Ana',
    abrirOtro: () => Promise.reject(new Error('no')),
  });
  expect(prot.copia).toBe(true);
  expect(llamadas[1]).toMatchObject({
    que: 'proteger',
    docs: ['d1'],
    campos: { op: 'proteger-certificado', certificados: pem, permisos: 'imprimir,copiar' },
  });

  const subidos: { nombre: string; tipo: string }[] = [];
  const repositorio = {
    root: async () => ({ id: 'raiz' }),
    file: async () => ({ id: 'f1', name: 'Alta.pdf', folder_id: 'raiz' }),
    children: async () => ({ folders: [], files: [], next_cursor: '' }),
    upload: async (_c: string, nombre: string, tipo: string) => {
      subidos.push({ nombre, tipo });
      return { id: 'nuevo', name: nombre };
    },
  };
  const f = fuenteLocal({
    motor,
    repositorio: repositorio as never,
    signal: new AbortController().signal,
    pdf: { id: 'f1', ruta: '/Alta.pdf', nombre: 'Alta.pdf', modificado: null },
    datos: bytes('%PDF-1.4'),
    autor: 'Ana',
  });
  await f.contenido('');

  // Aplicar exportar-formulario sube con extensión .xfdf
  const aplicado = await f.aplicar({
    op: 'exportar-formulario',
    sufijo: 'datos',
    campos: { formato: 'xfdf', idioma: 'es' },
  });
  expect(aplicado.copia).toBe(true);
  expect(subidos).toEqual([{ nombre: 'Alta (datos).xfdf', tipo: 'application/vnd.adobe.xfdf' }]);

  // textoPorPagina pide op=texto-paginas sobre el documento abierto
  const paginas = await f.textoPorPagina!({ ruta: '/Alta.pdf' });
  expect(paginas).toEqual({ paginas: ['Texto de página 1', 'Texto de página 2'] });
  expect(llamadas.at(-1)).toMatchObject({
    que: 'herramienta',
    docs: ['o1'],
    campos: { op: 'texto-paginas' },
  });
});
