/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Convertir a otro formato» sin pantalla: qué lleva cada fila, cuándo se sigue
 * preguntando, cómo se llama lo que se baja y qué se dice cuando el servicio no deja.
 */
import { expect, test } from 'bun:test';
import { useT as traductor } from '../i18n/index.js';
import {
  avisoDeFallo,
  cambios,
  conItem,
  conNombre,
  enCurso,
  etiquetaDelOriginal,
  filasDe,
  motivoDeConversion,
  noSeOfrece,
  nombreDeDescarga,
  notaDe,
  sinItem,
} from './conversiones.js';
import { FalloDelServicio } from './fallo.js';
import type { Conversion, Conversiones, FormatoDeSalida } from './tipos.js';

const t = traductor('es');

const formato = (format: string, extra: Partial<FormatoDeSalida> = {}): FormatoDeSalida => ({
  format,
  extension: `.${format}`,
  name: format.toUpperCase(),
  audio_only: false,
  remux: false,
  max_seconds: 0,
  ...extra,
});
const item = (format: string, status: Conversion['status'], extra: Partial<Conversion> = {}) => ({
  format,
  status,
  bytes: 0,
  failure: '',
  updated_at: '2026-12-06T17:00:00Z',
  ...extra,
});
const lista = (items: Conversion[], has_audio = true): Conversiones => ({
  formats: [
    formato('mp4'),
    formato('mkv', { remux: true }),
    formato('gif', { max_seconds: 60 }),
    formato('mp3', { audio_only: true }),
    formato('opus', { audio_only: true }),
  ],
  original: { extension: '.mov', name: 'MOV' },
  items,
  has_audio,
});

test('una fila por formato, en el orden del servicio, con lo que toca a la derecha', () => {
  const c = lista([
    item('mp4', 'ready', { bytes: 2048, download_url: '/media/v/t/conversions/mp4.mp4' }),
    item('mkv', 'running'),
    item('gif', 'failed', { failure: 'ffmpeg: boom' }),
  ]);
  expect(filasDe(c).map((f) => [f.formato.format, f.estado])).toEqual([
    ['mp4', { tipo: 'listo', bytes: 2048, url: '/media/v/t/conversions/mp4.mp4' }],
    ['mkv', { tipo: 'convirtiendo' }],
    ['gif', { tipo: 'fallo', motivo: 'ffmpeg: boom' }],
    ['mp3', { tipo: 'convertir' }],
    ['opus', { tipo: 'convertir' }],
  ]);
});

test('sin sonido, lo de solo audio no se ofrece; lo ya convertido se sigue bajando', () => {
  const c = lista([item('mp3', 'ready', { bytes: 10 })], false);
  const estados = Object.fromEntries(filasDe(c).map((f) => [f.formato.format, f.estado.tipo]));
  expect(estados).toEqual({
    mp4: 'convertir',
    mkv: 'convertir',
    gif: 'convertir',
    mp3: 'listo',
    opus: 'sinSonido',
  });
  // Lista sin URL (quien pregunta no puede descargar): «Listo» sin enlace.
  expect(filasDe(c)[3]!.estado).toEqual({ tipo: 'listo', bytes: 10, url: null });
});

test('se sigue preguntando mientras alguna esté en cola o en marcha, y solo entonces', () => {
  expect(enCurso(null)).toBe(false);
  expect(enCurso(lista([]))).toBe(false);
  expect(enCurso(lista([item('mp4', 'ready'), item('gif', 'failed')]))).toBe(false);
  expect(enCurso(lista([item('mp4', 'ready'), item('mkv', 'pending')]))).toBe(true);
  expect(enCurso(lista([item('mkv', 'running')]))).toBe(true);
});

test('pedir y borrar cambian la lista sin reordenarla', () => {
  const c = lista([item('mp4', 'ready'), item('gif', 'failed')]);
  expect(conItem(c, item('gif', 'pending')).items.map((i) => [i.format, i.status])).toEqual([
    ['mp4', 'ready'],
    ['gif', 'pending'],
  ]);
  expect(conItem(c, item('mp3', 'pending')).items.map((i) => i.format)).toEqual([
    'mp4',
    'gif',
    'mp3',
  ]);
  expect(sinItem(c, 'mp4').items.map((i) => i.format)).toEqual(['gif']);
  // Sin mutar lo de antes: es estado de Preact.
  expect(c.items.map((i) => i.status)).toEqual(['ready', 'failed']);
});

test('se cuenta en voz alta lo que cambia de verdad, no el paso de la cola a la marcha', () => {
  const antes = [item('mp4', 'pending'), item('gif', 'running'), item('mkv', 'running')];
  const despues = [
    item('mp4', 'running'),
    item('gif', 'ready'),
    item('mkv', 'failed'),
    item('mp3', 'pending'),
  ];
  expect(cambios(antes, despues).map((i) => [i.format, i.status])).toEqual([
    ['gif', 'ready'],
    ['mkv', 'failed'],
    ['mp3', 'pending'],
  ]);
  expect(cambios(despues, despues)).toEqual([]);
});

test('la nota dice qué tiene de especial cada formato', () => {
  expect(notaDe(t, formato('mp4'))).toBeNull();
  expect(notaDe(t, formato('mp3', { audio_only: true }))).toBe('Solo el audio');
  expect(notaDe(t, formato('gif', { max_seconds: 60 }))).toBe(
    'Los primeros 60 segundos, sin sonido',
  );
  expect(notaDe(t, formato('mkv', { remux: true }))).toBe(
    'Sin recodificar: rápido y sin perder calidad',
  );
});

test('el original dice su formato si se sabe y, si no, solo «Original», en todos los idiomas', () => {
  expect(etiquetaDelOriginal(t, { name: 'MOV' })).toBe('Original (MOV)');
  expect(etiquetaDelOriginal(t, { name: '' })).toBe('Original');
  expect(etiquetaDelOriginal(t, null)).toBe('Original');
  expect(etiquetaDelOriginal(traductor('el'), null)).toBe('Πρωτότυπο');
  expect(etiquetaDelOriginal(traductor('fi'), { name: '' })).toBe('Alkuperäinen');
});

test('lo que se baja se llama como el vídeo, con la extensión del fichero', () => {
  expect(nombreDeDescarga('  Recorrido por la sede ', '.mp4')).toBe('Recorrido por la sede.mp4');
  expect(nombreDeDescarga('', '.gif')).toBe('video.gif');
  expect(conNombre('/cast/media/v/t/conversions/mp4.mp4', 'Año 1/2 «sede».mp4')).toBe(
    '/cast/media/v/t/conversions/mp4.mp4?download=A%C3%B1o%201%2F2%20%C2%ABsede%C2%BB.mp4',
  );
  expect(conNombre('https://x/media/v/t/original?a=1', 'a.mov')).toBe(
    'https://x/media/v/t/original?a=1&download=a.mov',
  );
});

test('cada negativa del servicio tiene su aviso', () => {
  const bytes = (n: number): string => `${n} B`;
  const cuota = new FalloDelServicio(507, 'quota_exceeded', { available_bytes: 12 });
  expect(motivoDeConversion(cuota)).toBe('cuota');
  expect(avisoDeFallo(t, cuota, bytes)).toEqual({
    title: 'No cabe en el espacio que queda en tu plan.',
    description: 'Quedan 12 B libres en tu plan.',
  });
  expect(avisoDeFallo(t, new FalloDelServicio(507), bytes)).toEqual({
    title: 'No cabe en el espacio que queda en tu plan.',
  });
  const sinAudio = new FalloDelServicio(422, 'no_audio');
  expect(motivoDeConversion(sinAudio)).toBe('sinSonido');
  expect(avisoDeFallo(t, sinAudio, bytes).title).toBe('Este vídeo no tiene sonido.');
  expect(motivoDeConversion(new FalloDelServicio(409, 'private_storage_frozen'))).toBe('boveda');
  expect(motivoDeConversion(new FalloDelServicio(400, 'invalid_format'))).toBe('error');
  expect(motivoDeConversion(new TypeError('Failed to fetch'))).toBe('error');
  expect(avisoDeFallo(t, new Error('x'), bytes).title).toBe('No se ha podido convertir');
});

test('sin permiso, sin terminar o en la bóveda la lista no se ofrece; lo demás se reintenta', () => {
  expect(noSeOfrece(new FalloDelServicio(403))).toBe(true);
  expect(noSeOfrece(new FalloDelServicio(404))).toBe(true);
  expect(noSeOfrece(new FalloDelServicio(409, 'video_not_ready'))).toBe(true);
  expect(noSeOfrece(new FalloDelServicio(500))).toBe(false);
  expect(noSeOfrece(new TypeError('Failed to fetch'))).toBe(false);
});
