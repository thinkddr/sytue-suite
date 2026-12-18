/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LOS CÓDIGOS QUE MANDA SYTUE ID Y LOS QUE TRADUCE «MI CUENTA» SON LOS MISMOS (D25).
 *
 * Cada negativa de la seguridad y del acceso viaja con su código (`httpx.Fail`), y la
 * web lo convierte en un texto de su catálogo: los mapas de `textosDeSeguridad.ts`
 * (tarjeta de seguridad y su asistente) y los de `accesoCuenta.ts` (@usuario, móvil y
 * correo de recuperación). Son dos listas en dos lenguajes, y se separan solas: un
 * código nuevo en Go sale en la web con el genérico, y uno que Go deja de mandar se
 * queda en la web traduciendo nada. Esto lee los .go y para el build en los dos casos.
 *
 * Lo que la web dice a propósito con el genérico está en `CON_EL_GENERICO`, con su
 * porqué, y se compara por IGUALDAD: si deja de mandarse o pasa a tener texto, se borra.
 */
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, test } from 'bun:test';
import { PIDEN_VOLVER_A_ENTRAR } from '@sytue/auth';
import { FALLOS_CORREO, FALLOS_MOVIL, FALLOS_USUARIO } from './accesoCuenta.js';
import {
  AL_APAGAR,
  AL_CAMBIAR_CONTRASENA,
  AL_CONFIRMAR,
  AL_EMPEZAR,
  AL_PEDIR_CODIGOS,
  AL_QUITAR_PASSKEY,
  CON_EL_GENERICO,
} from './textosDeSeguridad.js';

const HTTP = join(import.meta.dir, '../../../../../../services/id/internal/http');
const fuente = (fichero: string): string => readFileSync(join(HTTP, fichero), 'utf8');

/**
 * Los códigos propios que declara un .go: `httpx.ErrX.WithCode("x")` y
 * `httpx.NewError(http.StatusX, "x", …)`. Los genéricos de httpx (`unauthorized`,
 * `not_found`, `internal`…) no salen: no son una negativa con texto propio.
 */
function codigosDeGo(codigo: string): Set<string> {
  const codigos = new Set<string>();
  for (const m of codigo.matchAll(/\.WithCode\(\s*"([a-z_]+)"\s*\)/g)) codigos.add(m[1]!);
  for (const m of codigo.matchAll(/NewError\(\s*http\.Status[A-Za-z]+,\s*"([a-z_]+)"/g))
    codigos.add(m[1]!);
  return codigos;
}

/** Negativas escritas con un genérico de httpx, sin `.WithCode`: la web no las distingue. */
function genericosSinCodigo(codigo: string): string[] {
  return [...codigo.matchAll(/httpx\.Err(?:Conflict|BadRequest)\b(?!\.WithCode)/g)].map(
    (m) => m[0],
  );
}

const claves = (...mapas: Readonly<Record<string, unknown>>[]): Set<string> =>
  new Set(mapas.flatMap((m) => Object.keys(m)));

const ordenada = (s: Iterable<string>): string[] => [...s].sort();

/** Los que la web reconoce en todas las peticiones sin mapa propio (`motivo.ts`). */
const COMUNES_DE_HTTPX = new Set(['too_many_requests']);

describe('la seguridad (me_security.go y me_passkeys.go)', () => {
  const go = new Set([
    ...codigosDeGo(fuente('me_security.go')),
    ...codigosDeGo(fuente('me_passkeys.go')),
  ]);
  const web = claves(
    AL_CAMBIAR_CONTRASENA,
    AL_APAGAR,
    AL_QUITAR_PASSKEY,
    AL_PEDIR_CODIGOS,
    AL_EMPEZAR,
    AL_CONFIRMAR,
  );

  // VISTO EN ROJO (2026-12-13): con me_security.go y me_passkeys.go de antes de D25,
  // «Expected: >= 10 Received: 3».
  test('se leen los códigos de Go (si no, la guarda no vigila nada)', () => {
    expect(go.size).toBeGreaterThanOrEqual(10);
    expect(go.has('passkey_only_way_in')).toBe(true);
  });

  // VISTO EN ROJO (2026-12-13): quitando `password_weak` del mapa de la contraseña,
  // «Expected: [] Received: ["password_weak"]».
  test('cada código que manda Go tiene texto, o vuelve a entrar, o va al genérico a propósito', () => {
    const sinTexto = [...go].filter(
      (c) => !web.has(c) && !PIDEN_VOLVER_A_ENTRAR.has(c) && !Object.hasOwn(CON_EL_GENERICO, c),
    );
    expect(ordenada(sinTexto)).toEqual([]);
  });

  // VISTO EN ROJO (2026-12-13): con `conflict` de nuevo en el mapa de quitar una
  // passkey, «Expected: [] Received: ["conflict"]».
  test('la web no traduce un código que Go ya no manda', () => {
    expect(ordenada([...web].filter((c) => !go.has(c) && !COMUNES_DE_HTTPX.has(c)))).toEqual([]);
  });

  // Por igualdad: un código del genérico que deja de mandarse, o que pasa a tener
  // texto, sobra en la lista.
  // VISTO EN ROJO (2026-12-13): añadiendo `totp_not_on` a CON_EL_GENERICO, «Expected:
  // ["passkey_name_invalid"] Received: ["passkey_name_invalid", "totp_not_on"]».
  test('lo que va al genérico a propósito es exactamente lo que Go manda sin texto', () => {
    const esperado = [...go].filter((c) => !web.has(c) && !PIDEN_VOLVER_A_ENTRAR.has(c));
    expect(ordenada(Object.keys(CON_EL_GENERICO))).toEqual(ordenada(esperado));
  });

  // Una negativa con `httpx.ErrConflict` a secas era lo que obligaba a la web a
  // adivinar por la petición. VISTO EN ROJO (2026-12-13): con me_security.go y
  // me_passkeys.go de antes de D25, nueve genéricos sin código («Received: [
  // "httpx.ErrConflict", "httpx.ErrConflict", "httpx.ErrBadRequest", …]»).
  test('ninguna negativa de la seguridad sale con un genérico sin código', () => {
    expect([
      ...genericosSinCodigo(fuente('me_security.go')),
      ...genericosSinCodigo(fuente('me_passkeys.go')),
    ]).toEqual([]);
  });
});

describe('el acceso (me_cuenta.go y me_recovery.go)', () => {
  // `wrong_password` lo manda `mapPasswordErr` (me_security.go), que es lo que usan
  // las dos para la contraseña actual que no vale.
  const contrasena = codigosDeGo(fuente('me_security.go'));
  const go = new Set([
    ...codigosDeGo(fuente('me_cuenta.go')),
    ...codigosDeGo(fuente('me_recovery.go')),
  ]);
  const web = claves(FALLOS_USUARIO, FALLOS_MOVIL, FALLOS_CORREO);

  test('las dos comprueban la contraseña con mapPasswordErr', () => {
    expect(contrasena.has('wrong_password')).toBe(true);
    for (const f of ['me_cuenta.go', 'me_recovery.go'])
      expect({ f, usa: fuente(f).includes('mapPasswordErr(errWrongCurrentPassword)') }).toEqual({
        f,
        usa: true,
      });
  });

  // VISTO EN ROJO (2026-12-13): quitando `sms_failed` del mapa del móvil, «Expected:
  // [] Received: ["sms_failed"]».
  test('cada código que manda Go tiene su aviso', () => {
    expect(ordenada([...go].filter((c) => !web.has(c)))).toEqual([]);
  });

  // VISTO EN ROJO (2026-12-13): con un `phone_busy` inventado en el mapa del móvil,
  // «Expected: [] Received: ["phone_busy"]».
  test('la web no traduce un código que Go no manda', () => {
    const conLaContrasena = new Set([...go, 'wrong_password']);
    expect(ordenada([...web].filter((c) => !conLaContrasena.has(c)))).toEqual([]);
  });
});
