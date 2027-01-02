/**
 * El menú de «/» que se abre donde no debe se come la barra de una URL o de una
 * fecha; uno que no se abre es un comando que no existe. Los negativos importan.
 */
import { expect, test } from 'bun:test';
import { COMANDOS, consultaDeBarra, consultaDeEnlace, filtrarComandos } from './comandos.js';
import { en } from '../i18n/messages/en.js';
import { es } from '../i18n/messages/es.js';

test('la barra abre el menú al principio de la línea o detrás de un blanco', () => {
  expect(consultaDeBarra('/')).toBe('');
  expect(consultaDeBarra('/tit')).toBe('tit');
  expect(consultaDeBarra('Hola /h1')).toBe('h1');
  expect(consultaDeBarra('Hola\u00a0/')).toBe('');
  expect(consultaDeBarra('/título ')).toBe('título ');
  expect(consultaDeBarra('/título\u00a0')).toBe('título ');
  expect(consultaDeBarra('/título 1')).toBe('título 1');
  expect(consultaDeBarra('Hola /lista numerada')).toBe('lista numerada');
});

test('la barra dentro de una palabra, de una URL, seguida de espacio o con doble espacio no abre nada', () => {
  expect(consultaDeBarra('a/b')).toBeNull();
  expect(consultaDeBarra('https://sytue.eu/')).toBeNull();
  expect(consultaDeBarra('/ ')).toBeNull();
  expect(consultaDeBarra('Hola / ')).toBeNull();
  expect(consultaDeBarra('/\u00a0')).toBeNull();
  expect(consultaDeBarra('/titulo  ')).toBeNull();
  expect(consultaDeBarra('/titulo  1')).toBeNull();
  expect(consultaDeBarra('/titulo\n1')).toBeNull();
  expect(consultaDeBarra('/titulo\t1')).toBeNull();
  expect(consultaDeBarra('/a/b')).toBeNull();
  expect(consultaDeBarra('/' + 'x'.repeat(21))).toBeNull();
  expect(consultaDeBarra('sin barra')).toBeNull();
});

test('sin consulta salen todos, en el orden de la lista', () => {
  expect(filtrarComandos('', (c) => String(en[c.clave])).map((c) => c.id)).toEqual(
    COMANDOS.map((c) => c.id),
  );
});

test('se filtra por el nombre en el idioma de la app, sin acentos y con espacios', () => {
  const ids = filtrarComandos('titulo', (c) => String(es[c.clave])).map((c) => c.id);
  expect(ids).toEqual(['h1', 'h2', 'h3']);
  expect(filtrarComandos('título ', (c) => String(es[c.clave])).map((c) => c.id)).toEqual([
    'h1',
    'h2',
    'h3',
  ]);
  expect(filtrarComandos('título 1', (c) => String(es[c.clave])).map((c) => c.id)).toEqual(['h1']);
  expect(filtrarComandos('lista numerada', (c) => String(es[c.clave])).map((c) => c.id)).toEqual([
    'numeros',
  ]);
  expect(filtrarComandos('cita', (c) => String(es[c.clave])).map((c) => c.id)).toEqual(['cita']);
});

test('los alias valen en cualquier idioma', () => {
  expect(filtrarComandos('h2', (c) => String(es[c.clave])).map((c) => c.id)).toEqual(['h2']);
  expect(filtrarComandos('todo', (c) => String(es[c.clave])).map((c) => c.id)).toEqual(['tarea']);
  expect(filtrarComandos('---', (c) => String(es[c.clave])).map((c) => c.id)).toEqual(['regla']);
  expect(filtrarComandos('zzz', (c) => String(es[c.clave]))).toEqual([]);
});

test('[[ abre la lista de notas en cualquier sitio de la línea, y un corchete la cierra', () => {
  expect(consultaDeEnlace('[[')).toBe('');
  expect(consultaDeEnlace('ver [[Presupuesto de oc')).toBe('Presupuesto de oc');
  expect(consultaDeEnlace('a[[b')).toBe('b');
  // El espacio que pone el navegador al final de una línea editable es un no separable.
  expect(consultaDeEnlace('[[Plan ')).toBe('Plan ');
  expect(consultaDeEnlace('[[x]] y sigue')).toBeNull();
  expect(consultaDeEnlace('[[x] y')).toBeNull();
  expect(consultaDeEnlace('[ [x')).toBeNull();
  expect(consultaDeEnlace(`[[${'a'.repeat(61)}`)).toBeNull();
});
