/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, it } from 'bun:test';
import { ErrorPDF, type Campo, type FormatoCampo } from './api';
import {
  campoRechazado,
  codigoNuevo,
  conOpcionDeLista,
  elegidasDeLista,
  enComun,
  formatoNuevo,
  losQueNoEstaban,
  loQueSeCrea,
  propiedadesDe,
  reparoDeValor,
  restablecerCampos,
} from './campos';

describe('lista de selección múltiple', () => {
  const opciones = ['Castellano', 'Frances', 'Italiano'];

  it('junta las elegidas en el orden de la lista, una por línea', () => {
    let v = conOpcionDeLista(opciones, '', 'Italiano', true);
    v = conOpcionDeLista(opciones, v, 'Castellano', true);
    expect(v).toBe('Castellano\nItaliano');
    expect(elegidasDeLista(v)).toEqual(['Castellano', 'Italiano']);
  });

  it('desmarcar quita solo esa, y sin ninguna el valor queda vacío', () => {
    let v = conOpcionDeLista(opciones, 'Castellano\nItaliano', 'Castellano', false);
    expect(v).toBe('Italiano');
    v = conOpcionDeLista(opciones, v, 'Italiano', false);
    expect(v).toBe('');
    expect(elegidasDeLista(v)).toEqual([]);
  });
});

describe('restablecer el formulario', () => {
  const campo = (nombre: string, tipo: Campo['tipo'], por_defecto?: string): Campo => ({
    nombre,
    tipo,
    ...(por_defecto === undefined ? {} : { por_defecto }),
    pagina: 0,
    rect: [0, 0, 0, 0],
    obligatorio: false,
    solo_lectura: false,
  });
  const campos = [
    campo('cliente.nombre', 'texto', 'Ana'),
    campo('notas', 'texto'),
    campo('acepto', 'casilla'),
    campo('firma', 'firma'),
    campo('borrar', 'boton'),
  ];
  const rellenos = {
    'cliente.nombre': 'Luis',
    notas: 'apunte',
    acepto: 'Yes',
    firma: 'Firmado',
    borrar: 'x',
  };

  it('sin acción vuelve todo a su valor por defecto, menos firmas y botones', () => {
    expect(restablecerCampos(campos, rellenos)).toEqual({
      'cliente.nombre': 'Ana',
      notas: '',
      acepto: '',
      firma: 'Firmado',
      borrar: 'x',
    });
  });

  it('un nombre abarca a sus descendientes, y excepto da la vuelta a la lista', () => {
    expect(restablecerCampos(campos, rellenos, { campos: ['cliente', 'acepto'] })).toEqual({
      ...rellenos,
      'cliente.nombre': 'Ana',
      acepto: '',
    });
    expect(restablecerCampos(campos, rellenos, { campos: ['cliente'], excepto: true })).toEqual({
      ...rellenos,
      notas: '',
      acepto: '',
    });
    // «client» no es el padre de «cliente.nombre».
    expect(restablecerCampos(campos, rellenos, { campos: ['client'] })).toEqual(rellenos);
  });
});

describe('avisos al vuelo con lo que el motor dice del campo', () => {
  // Expresiones tal como las da el motor (`pdfformreglas.go`): se escriben para que
  // valgan igual en RE2 que aquí con la bandera `u`.
  const fecha: FormatoCampo = { clase: 'fecha', admite: '^\\D*(?:\\d+\\D+){2,2}\\d+\\D*$' };
  const telefono: FormatoCampo = {
    admite:
      '^(?:\\d{3}[.\\- ]?\\d{4}|\\d{3}[.\\- ]?\\d{3}[.\\- ]?\\d{4}|\\(\\d{3}\\)[.\\- ]?\\d{3}[.\\- ]?\\d{4}|011[.\\- \\d]*)$',
  };
  const mascara: FormatoCampo = {
    admite: '^(?:\\(\\d\\d\\) [A-Za-z]-[A-Za-z0-9][\\s\\S]*|\\d\\d[A-Za-z][A-Za-z0-9][\\s\\S]*)$',
  };
  const unaLetra: FormatoCampo = { admite: '^(?:[\\s\\S]|[\\s\\S])$' };
  const importe: FormatoCampo = { admite: '^\\s*[+-]?(?:\\d+(?:[.,]\\d*)?|[.,]\\d+)\\s*$' };

  it('la expresión del campo avisa de lo que no encaja', () => {
    expect(reparoDeValor(fecha, '31/12/2026')).toBeNull();
    expect(reparoDeValor(fecha, '31.12.26')).toBeNull();
    expect(reparoDeValor(fecha, '31/12')).toBe('formato');
    expect(reparoDeValor(telefono, '(555) 123-4567')).toBeNull();
    expect(reparoDeValor(telefono, '555-12')).toBe('formato');
    expect(reparoDeValor(mascara, '(12) A-B resto')).toBeNull();
    expect(reparoDeValor(mascara, '12AB')).toBeNull();
    expect(reparoDeValor(mascara, '1-AB')).toBe('formato');
    expect(reparoDeValor(importe, ' 1234,56 ')).toBeNull();
    expect(reparoDeValor(importe, '12a')).toBe('formato');
  });

  it('una letra es una letra aunque no quepa en un carácter de JavaScript', () => {
    // RE2 cuenta runas; sin la `u`, un emoji serían dos y se avisaría de más.
    expect(reparoDeValor(unaLetra, '😀')).toBeNull();
    expect(reparoDeValor(unaLetra, 'ab')).toBe('formato');
  });

  it('el rango, leyendo el número como el motor', () => {
    const edad: FormatoCampo = { minimo: 18, maximo: 99 };
    expect(reparoDeValor(edad, '17')).toBe('rango');
    expect(reparoDeValor(edad, '99,5')).toBe('rango');
    expect(reparoDeValor(edad, '18')).toBeNull();
    expect(reparoDeValor(edad, ' 99 ')).toBeNull();
    // Lo que no es número no es asunto del rango: el motor tampoco lo rechaza.
    expect(reparoDeValor(edad, 'abc')).toBeNull();
    expect(reparoDeValor(edad, '1.000,5')).toBeNull();
    expect(reparoDeValor({ minimo: 0 }, '-1')).toBe('minimo');
    expect(reparoDeValor({ maximo: 10 }, '10.5')).toBe('maximo');
    expect(reparoDeValor({ maximo: 10 }, '1e3')).toBe('maximo');
  });

  it('sin nada que comprobar no se avisa', () => {
    expect(reparoDeValor(undefined, 'x')).toBeNull();
    expect(reparoDeValor(fecha, '')).toBeNull();
    // Una expresión que aquí no compila no avisa de todo: decide el motor.
    expect(reparoDeValor({ admite: '(' }, 'x')).toBeNull();
  });
});

describe('el campo que el motor no admite al guardar', () => {
  it('se saca de los detalles del error, con el aviso del impreso si lo hay', () => {
    const e = new ErrorPDF('m', 'pdf_field_invalid', 422, { field: 'fecha', alert: 'Mal' });
    expect(campoRechazado(e)).toEqual({ campo: 'fecha', aviso: 'Mal' });
    const sinAviso = new ErrorPDF('m', 'pdf_field_invalid', 422, { field: 'fecha' });
    expect(campoRechazado(sinAviso)).toEqual({ campo: 'fecha', aviso: '' });
  });

  it('otro fallo no señala ningún campo', () => {
    expect(campoRechazado(new ErrorPDF('m', 'pdf_xfa_dynamic', 400, { field: 'x' }))).toBeNull();
    expect(campoRechazado(new ErrorPDF('m', 'pdf_field_invalid', 422))).toBeNull();
    expect(campoRechazado(new Error('red'))).toBeNull();
  });
});

describe('formatos a la manera del idioma', () => {
  it('los separadores y la fecha son los suyos', () => {
    const de = (l: string) => [
      formatoNuevo('numero', l).separadores,
      formatoNuevo('fecha', l).patron,
    ];
    expect(de('es')).toEqual([2, 'dd/mm/yyyy']);
    expect(de('en')).toEqual([0, 'mm/dd/yyyy']);
    expect(de('fr')).toEqual([3, 'dd/mm/yyyy']); // sus millares van con un espacio
    expect(de('sv')).toEqual([3, 'yyyy-mm-dd']);
    // El «г.» del búlgaro no es de la fecha.
    expect(de('bg')).toEqual([3, 'dd.mm.yyyy']);
  });
});

it('cada tipo de la lista, como lo crea el motor', () => {
  const de = (tipo: Parameters<typeof loQueSeCrea>[0]) => loQueSeCrea(tipo, 'x', [], 'es');
  expect(de('firma')).toEqual({ tipo: 'firma' });
  expect(de('imagen')).toEqual({ tipo: 'boton', imagen: true });
  expect(de('fecha')).toEqual({ tipo: 'texto', formato: { clase: 'fecha', patron: 'dd/mm/yyyy' } });
  expect(de('codigo')).toEqual({ tipo: 'texto', codigo: { clase: 'qr', nivel: 1, texto: 'x' } });
});

it('de varios campos, lo que tienen igual', () => {
  const base: Campo = {
    nombre: 'a',
    tipo: 'texto',
    pagina: 0,
    rect: [0, 0, 9, 9],
    obligatorio: true,
    solo_lectura: false,
    formato_puesto: { clase: 'hora', patron: 'HH:MM' },
  };
  const sitio = { pagina: 0, orden: 0, rect: base.rect, color: '#ff0000' };
  const de = (c: Partial<Campo>) => propiedadesDe({ ...base, ...c }, sitio);
  const x = enComun([de({}), de({ nombre: 'b' }), de({ solo_lectura: true })]);
  expect(x.nuevo_nombre).toBeUndefined();
  expect(x.solo_lectura).toBeUndefined();
  expect(x).toMatchObject({ obligatorio: true, color: '#ff0000', formato: base.formato_puesto! });
});

it('los sitios que hay de más tras duplicar', () => {
  const de = (nombre: string, ...x: number[]) =>
    ({ nombre, sitios: x.map((x) => ({ pagina: 0, orden: 1, rect: [x, 0, x + 9, 9] })) }) as Campo;
  const antes = [de('a', 1), de('talla', 10, 20)];
  expect(losQueNoEstaban(antes, antes)).toEqual([]);
  // La copia puede ir en medio, o justo encima de la suya.
  expect(losQueNoEstaban(antes, [de('a', 1), de('talla', 10, 15, 20, 10), de('a_2', 1)])).toEqual([
    { nombre: 'talla', sitio: 1 },
    { nombre: 'talla', sitio: 3 },
    { nombre: 'a_2', sitio: 0 },
  ]);
  // O en una página de antes.
  const enLaOtra = { ...antes[0]!, sitios: [{ ...antes[0]!.sitios![0]!, pagina: 1 }] };
  const enLasDos = { ...enLaOtra, sitios: [...antes[0]!.sitios!, ...enLaOtra.sitios] };
  expect(losQueNoEstaban([enLaOtra], [enLasDos])).toEqual([{ nombre: 'a', sitio: 0 }]);
});

it('un código nuevo lleva un texto, o los datos de los campos que los tienen', () => {
  const de = (nombre: string, mas: Partial<Campo> = {}) =>
    ({ nombre, tipo: 'texto', ...mas }) as Campo;
  const campos = [
    de('nif'),
    de('talla', { tipo: 'lista' }),
    de('enviar', { tipo: 'boton' }),
    de('firma', { tipo: 'firma' }),
    de('otro', { codigo: { clase: 'qr' } }),
    de(''),
  ];
  expect(codigoNuevo('', campos)).toEqual({ clase: 'qr', nivel: 1, campos: ['nif', 'talla'] });
  expect(codigoNuevo('hola', campos)).toEqual({ clase: 'qr', nivel: 1, texto: 'hola' });
});
