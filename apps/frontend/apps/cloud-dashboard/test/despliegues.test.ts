/**
 * El historial de despliegues con datos REALES: qué fila es la producción viva, qué
 * verbo ofrece cada una, el filtro y las cifras de entrega.
 *
 * La que más importa es la primera: con datos vivos ninguna fila llegaba marcada
 * como producción y las anteriores salían «En cola», así que el menú escondía el
 * rollback justo a las versiones a las que se vuelve.
 */
import { expect, test } from 'bun:test';
import {
  accionDisponible,
  cambiosEntre,
  commitValido,
  enlaceDeCommit,
  enlaceDeComparacion,
  filtrarDespliegues,
  marcarProduccionActual,
  masAlla,
  metricasDeEntrega,
  peticionDeReintento,
  produccionesAnteriores,
  recienTerminados,
  refValida,
  unirHistorial,
} from '../src/lib/despliegues.js';
import type { Deployment } from '../src/lib/types.js';

const DIA = 24 * 60 * 60 * 1000;
const AHORA = Date.parse('2026-11-25T12:00:00Z');

function dep(p: Partial<Deployment> & Pick<Deployment, 'id'>): Deployment {
  return {
    project: 'web',
    status: 'ready',
    target: 'production',
    branch: 'main',
    commitSha: 'abc1234',
    commitMessage: '',
    author: 'ana',
    url: 'https://web.apps.sytue.eu',
    createdAt: new Date(AHORA - DIA).toISOString(),
    ...p,
  };
}

test('la producción viva es la producción lista, y solo una', () => {
  const lista = marcarProduccionActual([
    dep({ id: 'nueva', status: 'building' }),
    dep({ id: 'viva', status: 'ready' }),
    dep({ id: 'vieja', status: 'retired' }),
    dep({ id: 'pr', status: 'ready', target: 'preview', pr: 4 }),
  ]);
  expect(lista.filter((d) => d.current).map((d) => d.id)).toEqual(['viva']);
});

test('al juntar páginas solo queda una producción viva, y nada se repite', () => {
  const primera = [dep({ id: 'a', status: 'building' }), dep({ id: 'b', current: true })];
  const segunda = [dep({ id: 'b', current: true }), dep({ id: 'c', current: true })];
  const junta = unirHistorial(primera, segunda);
  expect(junta.map((d) => d.id)).toEqual(['a', 'b', 'c']);
  expect(junta.filter((d) => d.current).map((d) => d.id)).toEqual(['b']);
  // Con la primera llena de vistas previas, la viva está en la siguiente.
  expect(unirHistorial([dep({ id: 'pr', target: 'preview' })], segunda)[1]?.current).toBe(true);
});

test('al repetir la primera página, lo cargado más atrás se conserva si no queda un hueco', () => {
  const cargados = ['optimista', 'c', 'b', 'a', 'z'].map((id) => dep({ id }));
  const ids = (primera: string[]) =>
    masAlla(
      cargados,
      primera.map((id) => dep({ id })),
    ).map((d) => d.id);
  expect(ids(['nueva', 'c', 'b'])).toEqual(['a', 'z']);
  expect(ids(['x', 'y'])).toEqual([]);
  expect(ids([])).toEqual([]);
});

test('cada fila ofrece su verbo: publicar una preview, volver a una producción anterior', () => {
  const [viva, vieja, pr, fallo] = marcarProduccionActual([
    dep({ id: 'viva' }),
    dep({ id: 'vieja', status: 'retired' }),
    dep({ id: 'pr', target: 'preview', pr: 9 }),
    dep({ id: 'fallo', status: 'error' }),
  ]);
  expect(accionDisponible(viva!)).toBeNull();
  // La reemplazada es exactamente a la que se vuelve con un rollback.
  expect(accionDisponible(vieja!)).toBe('rollback');
  expect(accionDisponible(pr!)).toBe('promote');
  expect(accionDisponible(fallo!)).toBeNull();
});

test('el filtro busca sin acentos en rama, commit, mensaje, autor y número de PR', () => {
  const lista = [
    dep({ id: 'a', branch: 'feature/pago', commitMessage: 'Arregla la canción' }),
    dep({ id: 'b', author: 'Íñigo', status: 'error' }),
    dep({ id: 'c', target: 'preview', pr: 42 }),
  ];
  expect(filtrarDespliegues(lista, { q: 'CANCION', estado: '' }).map((d) => d.id)).toEqual(['a']);
  expect(filtrarDespliegues(lista, { q: 'inigo', estado: '' }).map((d) => d.id)).toEqual(['b']);
  expect(filtrarDespliegues(lista, { q: '#42', estado: '' }).map((d) => d.id)).toEqual(['c']);
  expect(filtrarDespliegues(lista, { q: '', estado: 'error' }).map((d) => d.id)).toEqual(['b']);
  expect(filtrarDespliegues(lista, { q: '', estado: '' })).toBe(lista);
});

test('las cifras de entrega no cuentan lo cancelado y no inventan frecuencia en un día', () => {
  const m = metricasDeEntrega(
    [
      dep({ id: '1', createdAt: new Date(AHORA - 1 * DIA).toISOString(), durationSec: 60 }),
      dep({
        id: '2',
        status: 'retired',
        createdAt: new Date(AHORA - 7 * DIA).toISOString(),
        durationSec: 120,
      }),
      dep({
        id: '3',
        status: 'error',
        createdAt: new Date(AHORA - 13 * DIA).toISOString(),
        durationSec: 30,
      }),
      dep({ id: '4', status: 'canceled', createdAt: new Date(AHORA - 14 * DIA).toISOString() }),
    ],
    AHORA,
  );
  expect(m.muestra).toBe(4);
  // Dos producciones publicadas en 14 días: una por semana.
  expect(m.produccionPorSemana).toBeCloseTo(1, 5);
  // Dos de tres TERMINADOS salieron bien; el cancelado no cuenta.
  expect(m.tasaExito).toBeCloseTo(2 / 3, 5);
  expect(m.duracionMediana).toBe(60);
  expect(m.ultimaProduccion).toBe(new Date(AHORA - DIA).toISOString());

  // Todo hoy: uno es uno, no «siete por semana».
  const hoy = metricasDeEntrega(
    [dep({ id: 'x', createdAt: new Date(AHORA - 60_000).toISOString() })],
    AHORA,
  );
  expect(hoy.produccionPorSemana).toBeCloseTo(1, 5);
  expect(metricasDeEntrega([], AHORA).tasaExito).toBeNull();
});

test('rama y commit con las mismas reglas que el control-plane', () => {
  expect(refValida('hotfix/pago-1.2')).toBe(true);
  expect(refValida('../etc')).toBe(false);
  expect(refValida('rama con espacio')).toBe(false);
  expect(refValida('-opcion')).toBe(false);
  expect(commitValido('a1b2c3d')).toBe(true);
  expect(commitValido('a1b2c3')).toBe(false);
  expect(commitValido('zzzzzzz')).toBe(false);
});

const SHA = 'a'.repeat(40);

test('reintentar: el mismo commit, y una preview nunca sale hacia producción', () => {
  expect(peticionDeReintento(dep({ id: 'x', status: 'error', commit: SHA }))).toEqual({
    commit: SHA,
    ref: 'main',
  });
  const preview = dep({ id: 'x', status: 'error', target: 'preview', commit: SHA });
  // Sin su número de solicitud el control-plane la publicaría en producción.
  expect(peticionDeReintento(preview)).toBeNull();
  expect(peticionDeReintento({ ...preview, pr: 12, branch: 'pr-12' })).toEqual({
    commit: SHA,
    pr: 12,
  });
  // Lo que salió bien no se reintenta, y sin el SHA entero no hay qué repetir.
  expect(peticionDeReintento(dep({ id: 'x', commit: SHA }))).toBeNull();
  expect(peticionDeReintento(dep({ id: 'x', status: 'error' }))).toBeNull();
});

test('avisa de lo que estaba en curso y ya ha terminado, no de lo que ya estaba', () => {
  const antes = [dep({ id: 'a', status: 'building' }), dep({ id: 'b', status: 'error' })];
  const ahora = [dep({ id: 'c' }), dep({ id: 'a' }), dep({ id: 'b', status: 'error' })];
  expect(recienTerminados(antes, ahora).map((d) => d.id)).toEqual(['a']);
});

const dia = (n: number) => new Date(AHORA - n * DIA).toISOString();
const historial = [
  dep({ id: '4', commitSha: 'ddddddd', createdAt: dia(1), current: true }),
  dep({ id: 'p', commitSha: 'eeeeeee', createdAt: dia(1.5), target: 'preview' }),
  dep({ id: '3', commitSha: 'ccccccc', createdAt: dia(2), status: 'error' }),
  dep({ id: '2', commitSha: 'bbbbbbb', createdAt: dia(3), status: 'retired' }),
  dep({ id: '1', commitSha: 'aaaaaaa', createdAt: dia(4), status: 'retired' }),
];
const cual = (id: string) => historial.find((d) => d.id === id)!;

test('qué ha cambiado: los commits de producción posteriores, sin las previews', () => {
  expect(produccionesAnteriores(historial).map((d) => d.id)).toEqual(['2', '1']);
  const { sentido, commits } = cambiosEntre(historial, cual('4'), cual('1'));
  expect(sentido).toBe('entran');
  expect(commits.map((d) => d.id)).toEqual(['4', '3', '2']);
});

test('tras recuperar una versión dice lo que ha dejado de estar', () => {
  const { sentido, commits } = cambiosEntre(historial, cual('1'), cual('4'));
  expect(sentido).toBe('salen');
  expect(commits.map((d) => d.id)).toEqual(['4', '3', '2']);
});

test('los enlaces al repositorio no arrastran credenciales ni salen de https', () => {
  const [a, b] = [dep({ id: 'a', commit: SHA }), dep({ id: 'b', commit: 'b'.repeat(40) })];
  expect(enlaceDeCommit('https://yo:clave@forja.example/o/r.git', a)).toBe(
    `https://forja.example/o/r/commit/${SHA}`,
  );
  expect(enlaceDeComparacion('https://forja.example/o/r/', a, b)).toBe(
    `https://forja.example/o/r/compare/${SHA}...${'b'.repeat(40)}`,
  );
  expect(enlaceDeCommit('javascript:alert(1)', a)).toBe('');
  expect(enlaceDeCommit('git@forja.example:o/r.git', a)).toBe('');
});
