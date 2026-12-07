import { expect, test } from 'bun:test';
import {
  ACEPTA,
  MAX_BYTES,
  TIPOS_DE_VIDEO,
  cambiar,
  esVideo,
  nuevo,
  progresoTotal,
  siguiente,
  tipoDeSubida,
  tituloDe,
} from './cola.js';

test('se rechaza ANTES de subir lo que no es vídeo o pasa de 8 GiB', () => {
  expect(nuevo('1', { name: 'a.pdf', size: 10, type: 'application/pdf' }, 'org')).toMatchObject({
    estado: 'fallo',
    motivo: 'tipo',
  });
  expect(
    nuevo('2', { name: 'a.mp4', size: MAX_BYTES + 1, type: 'video/mp4' }, 'org'),
  ).toMatchObject({
    estado: 'fallo',
    motivo: 'grande',
  });
  expect(nuevo('3', { name: 'a.mp4', size: MAX_BYTES, type: 'video/mp4' }, 'org').estado).toBe(
    'esperando',
  );
});

test('un .mkv sin tipo MIME (Linux) también es vídeo', () => {
  expect(esVideo('clase.mkv', '')).toBe(true);
  expect(esVideo('notas.txt', '')).toBe(false);
});

test('el título sale del nombre del fichero', () => {
  expect(tituloDe('entrevista_final.mp4')).toBe('entrevista final');
  expect(tituloDe('.mp4')).toBe('.mp4');
});

test('de uno en uno: mientras uno sube no sale el siguiente', () => {
  let cola = [
    nuevo('a', { name: 'a.mp4', size: 100, type: 'video/mp4' }, 'org'),
    nuevo('b', { name: 'b.mp4', size: 300, type: 'video/mp4' }, 'org'),
  ];
  expect(siguiente(cola)?.clave).toBe('a');
  cola = cambiar(cola, 'a', { estado: 'subiendo', progreso: 0.5 });
  expect(siguiente(cola)).toBeUndefined();
  expect(progresoTotal(cola)).toBeCloseTo(50 / 400);
  cola = cambiar(cola, 'a', { estado: 'procesando', progreso: 1 });
  expect(siguiente(cola)?.clave).toBe('b');
  expect(progresoTotal(cola)).toBeCloseTo(100 / 400);
});

test('se admiten los contenedores que abre el transcodificador, por extensión', () => {
  for (const n of ['a.MXF', 'b.ts', 'c.mts', 'd.m2ts', 'e.vob', 'f.3g2', 'g.h264', 'h.265'])
    expect(esVideo(n, ''), n).toBe(true);
  // El navegador da un `.ts` por una traducción de Qt: manda la extensión.
  expect(esVideo('clase.ts', 'text/vnd.trolltech.linguist')).toBe(true);
  expect(esVideo('rara.divx', 'video/divx')).toBe(true);
  expect(esVideo('notas.pdf', 'application/pdf')).toBe(false);
  expect(esVideo('mp4', '')).toBe(false);
});

test('el Content-Type de la subida sale de la extensión, no del navegador', () => {
  expect(tipoDeSubida('clase.MKV', '')).toBe('video/x-matroska');
  expect(tipoDeSubida('clase.ts', 'text/vnd.trolltech.linguist')).toBe('video/mp2t');
  expect(tipoDeSubida('clase.mov', 'video/quicktime')).toBe('video/quicktime');
  expect(tipoDeSubida('clase.mxf', 'application/mxf')).toBe('video/mxf');
  // Lo que no se conoce: lo que diga el navegador si es vídeo y, si no, genérico.
  expect(tipoDeSubida('rara.divx', 'video/divx')).toBe('video/divx');
  expect(tipoDeSubida('sin-extension', '')).toBe('application/octet-stream');
  expect(tipoDeSubida('rara.xyz', 'application/x-xyz')).toBe('application/octet-stream');
});

test('cada extensión admitida sube como vídeo, y el selector las ofrece todas', () => {
  const admitidas = ACEPTA.split(',');
  expect(admitidas[0]).toBe('video/*');
  for (const [ext, tipo] of Object.entries(TIPOS_DE_VIDEO)) {
    expect(tipo, ext).toStartWith('video/');
    expect(admitidas, ext).toContain(ext);
  }
  // La lista del encargo, entera: la misma que enumera `upload.hint` y la nativa.
  const encargo =
    '.mp4 .m4v .mov .qt .mkv .webm .avi .wmv .asf .flv .ts .mts .m2ts .mpg .mpeg .m2v .vob ' +
    '.ogv .3gp .3g2 .mxf .dv .h264 .264 .hevc .265';
  expect(Object.keys(TIPOS_DE_VIDEO).sort()).toEqual(encargo.split(' ').sort());
});
