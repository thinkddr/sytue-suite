/* SPDX-License-Identifier: Apache-2.0 */
import { expect, test } from 'bun:test';
import { HttpError } from '@sytue/api-clients';
import { StorageMigrationError } from '@sytue/config/matrix';
import { DriveImportError } from '../matrix/private-drive-migration.js';
import { PrivateDriveError } from '../matrix/private-drive.js';
import { StorageRecordError } from '../matrix/storage.js';
import { MatrixSecurityError } from '../matrix/types.js';
import { falloAjenoALoGuardado, vaciarArreglaDrive, vaultFailureCode } from './failure-code.js';
import { PqVaultError, pqVaultUnavailable } from './pq-vault.js';

const secret = 'https://drive.example/api/matrix/storage/migration/7f1e?nombre=informe.pdf';

test('el código del fallo dice qué comprobación fue, con lo que es fijo en el código', () => {
  const cases: [unknown, string][] = [
    [new PqVaultError('unavailable'), 'vault.unavailable'],
    [
      pqVaultUnavailable('signing_put', 403, 'vault_key_proof'),
      'vault.unavailable.signing_put_403_vault_key_proof',
    ],
    [pqVaultUnavailable('keys_get', 502, ''), 'vault.unavailable.keys_get_502'],
    [new DriveImportError('row_heads'), 'drive.import.row_heads'],
    [new PrivateDriveError('conflict', 'receipt'), 'drive.conflict.receipt'],
    [new PrivateDriveError('not_ready'), 'drive.not_ready'],
    [new MatrixSecurityError('locked'), 'security.locked'],
    [new StorageRecordError('incomplete'), 'record.incomplete'],
    // Lo que contestó el servicio al leer el registro: sin esto, `prepare/record.invalid`
    // no decía cuál de treinta comprobaciones fue.
    [
      Object.assign(new StorageRecordError(), { check: 'get_404_pq_vault_not_found' }),
      'record.invalid.get_404_pq_vault_not_found',
    ],
    [Object.assign(new StorageRecordError(), { check: secret }), 'record.invalid'],
    [new StorageMigrationError(), 'source.invalid'],
    [
      new HttpError(
        409,
        'Conflict',
        secret,
        JSON.stringify({ error: { code: 'private_storage_snapshot_changed', message: secret } }),
      ),
      'http.409.private_storage_snapshot_changed',
    ],
    // El BFF contesta `{"error":"cross_site"}`.
    [new HttpError(403, 'Forbidden', secret, '{"error":"cross_site"}'), 'http.403.cross_site'],
    [new HttpError(502, 'Bad Gateway', secret, secret), 'http.502'],
    [new DOMException('Aborted', 'AbortError'), 'aborted'],
    [new TypeError('Failed to fetch ' + secret), 'network'],
    [new TypeError('NetworkError when attempting to fetch resource.'), 'network'],
    [new TypeError('Load failed'), 'network'],
    // Un TypeError del código no es la red: así se escondió el `fetch` sin atar de
    // la bóveda (`prepare/network` en Mail y Drive).
    [new TypeError("Failed to execute 'fetch' on 'Window': Illegal invocation"), 'error.TypeError'],
    [
      new TypeError("Cannot read properties of undefined (reading '" + secret + "')"),
      'error.TypeError',
    ],
    [new AggregateError([new DriveImportError('inventory')], secret), 'drive.import.inventory'],
    [new Error(secret), 'error.Error'],
    // Los `new Error` del código con su texto fijo dicen cuál fue (antes, `error.Error`
    // a secas en Mail): el núcleo, IndexedDB y la caché cifrada. Nada más se copia.
    [new Error('crypto_rejected'), 'error.Error.crypto_rejected'],
    [new Error('crypto_runtime_unavailable'), 'error.Error.crypto_runtime_unavailable'],
    [new Error('indexeddb cleared'), 'error.Error.indexeddb_cleared'],
    [new Error('offline_record_tampered'), 'error.Error.offline_record_tampered'],
    [new Error('informe secreto'), 'error.Error'],
    [new Error('crypto ' + secret), 'error.Error'],
    // Y el paso en que iba la apertura, si lo marcó (`mail.capacidades`).
    [
      Object.defineProperty(new Error('crypto_rejected'), 'vaultStep', {
        value: 'mail.capacidades',
      }),
      'mail.capacidades.error.Error.crypto_rejected',
    ],
    [
      Object.defineProperty(new PqVaultError('unavailable'), 'vaultStep', { value: 'mail.motor' }),
      'mail.motor.vault.unavailable',
    ],
    [Object.defineProperty(new Error('x'), 'vaultStep', { value: secret }), 'error.Error'],
    // El núcleo contesta `crypto_rejected` cuando antes falló un puerto del anfitrión:
    // cuál y con qué código, que es lo que de verdad pasó.
    [
      Object.defineProperty(
        Object.defineProperty(new Error('crypto_rejected'), 'hostFailure', {
          value: {
            method: 'source.capabilities',
            error: new HttpError(
              409,
              'Conflict',
              secret,
              '{"error":{"code":"mail_source_frozen"}}',
            ),
          },
        }),
        'vaultStep',
        { value: 'mail.capacidades' },
      ),
      'mail.capacidades.error.Error.crypto_rejected.host.source.capabilities.http.409.mail_source_frozen',
    ],
    [
      Object.defineProperty(new Error('crypto_rejected'), 'hostFailure', {
        value: { method: secret, error: new Error('x') },
      }),
      'error.Error.crypto_rejected',
    ],
    // El núcleo dice con palabras fijas en qué paso dijo «no» (`motivo`, paquete
    // fallo de Go): así se vio que el servicio contestaba «entrada no lista».
    [
      Object.defineProperty(
        Object.defineProperty(new Error('crypto_rejected'), 'coreReason', {
          value: 'abrir.preparar.entrada_no_lista.no_listo',
        }),
        'vaultStep',
        { value: 'mail.motor' },
      ),
      'mail.motor.error.Error.crypto_rejected.core.abrir.preparar.entrada_no_lista.no_listo',
    ],
    [
      Object.defineProperty(new Error('crypto_rejected'), 'coreReason', { value: secret }),
      'error.Error.crypto_rejected',
    ],
    [
      Object.defineProperty(new Error('crypto_rejected'), 'coreReason', {
        value: 'a.'.repeat(90) + 'b',
      }),
      'error.Error.crypto_rejected',
    ],
    ['texto suelto', 'unknown'],
  ];
  for (const [error, code] of cases) {
    const got = vaultFailureCode(error);
    expect(got).toBe(code);
    expect(got).not.toContain('informe');
    expect(got).not.toContain('drive.example');
  }
});

test('un motivo o un código de servicio con forma rara no se copia tal cual', () => {
  const odd = Object.assign(new Error('x'), { name: 'PrivateDriveError', reason: secret });
  expect(vaultFailureCode(odd)).toBe('drive.other');
  const http = new HttpError(400, 'Bad Request', secret, JSON.stringify({ code: secret }));
  expect(vaultFailureCode(http)).toBe('http.400');
});

// El núcleo que dice «no» porque antes falló un puerto del anfitrión.
const rechazoTras = (error: unknown) =>
  Object.defineProperty(new Error('crypto_rejected'), 'hostFailure', {
    value: { method: 'source.capabilities', error },
  });

// VISTO EN ROJO (2026-12-06), contando a mano los 5xx como de lo guardado: «- "ajeno":
// true, + "ajeno": false, "error": [HttpError: HTTP 500 Internal Server Error en …]».
test('la red, el servidor, la sesión, el acceso y el plazo no vienen de lo guardado: vaciar no se ofrece', () => {
  const ajenos: unknown[] = [
    new TypeError('Failed to fetch'),
    new TypeError('Load failed'),
    new DOMException('Aborted', 'AbortError'),
    new DOMException('Timed out', 'TimeoutError'),
    new HttpError(401, 'Unauthorized', secret),
    new HttpError(403, 'Forbidden', secret, '{"error":{"code":"storage_access_denied"}}'),
    new HttpError(408, 'Request Timeout', secret),
    new HttpError(425, 'Too Early', secret),
    new HttpError(429, 'Too Many Requests', secret),
    new HttpError(500, 'Internal Server Error', secret),
    new HttpError(503, 'Service Unavailable', secret),
    new PqVaultError('signin'),
    new PqVaultError('reauth'),
    new PqVaultError('closed'),
    new PqVaultError('changed'),
    new PqVaultError('copy'),
    pqVaultUnavailable('keys_get', 502, ''),
    pqVaultUnavailable('bootstrap', 401, ''),
    pqVaultUnavailable('signing_put', 403, 'vault_key_proof'),
    Object.assign(new StorageRecordError(), { check: 'list_503' }),
    Object.assign(new StorageRecordError(), { check: 'get_429_rate_limited' }),
    // El núcleo dijo «no» porque el puerto se quedó sin red o el servidor no pudo.
    rechazoTras(new TypeError('Failed to fetch')),
    rechazoTras(new HttpError(503, 'Service Unavailable', secret)),
    new AggregateError([new DriveImportError('inventory'), new TypeError('Failed to fetch')]),
  ];
  for (const error of ajenos)
    expect({ error, ajeno: falloAjenoALoGuardado(error) }).toEqual({
      error,
      ajeno: true,
    });
});

// El núcleo que dice «no» con su motivo (paquete `fallo` de Go): los pasos y, al final,
// el error conocido o lo que dijo `api.Error` (`http_503` y el código del servicio).
const rechazoDelNucleo = (motivo: string, hostFailure?: unknown) => {
  const error = Object.defineProperty(new Error('crypto_rejected'), 'coreReason', {
    value: motivo,
  });
  return hostFailure === undefined
    ? error
    : Object.defineProperty(error, 'hostFailure', {
        value: { method: 'source.capabilities', error: hostFailure },
      });
};

// El núcleo de Mail pide la autoridad a Rooms, las capacidades y la inscripción por el
// puerto de servicio, que devuelve la respuesta con su estado aunque sea un 503: el
// puerto no falla y lo que dijo el servidor solo llega en el motivo del núcleo
// (`abrir.autoridad.http_503`). Es el `errors.As(*api.Error)` del nativo, y el plazo, la
// cancelación y el trabajo en pausa son sus centinelas.
//
// VISTO EN ROJO (2026-12-06), antes de leer el motivo del núcleo: «- "ajeno": true, +
// "ajeno": false, "error": [Error: crypto_rejected]» en los once primeros; y buscando a
// mano el centinela en cualquier trozo: «- "ajeno": false, + "ajeno": true».
test('lo que el servidor contestó al núcleo, o su plazo, tampoco viene de lo guardado', () => {
  const ajenos: unknown[] = [
    rechazoDelNucleo('abrir.autoridad.http_503'),
    rechazoDelNucleo('abrir.inscripcion.http_429'),
    rechazoDelNucleo('abrir.capacidades.http_401'),
    rechazoDelNucleo('abrir.autoridad.http_403.storage_access_denied'),
    rechazoDelNucleo('abrir.preparar.http_408'),
    rechazoDelNucleo('abrir.preparar.http_425'),
    rechazoDelNucleo('abrir.inscripcion.http_500.internal'),
    rechazoDelNucleo('abrir.preparar.plazo'),
    rechazoDelNucleo('abrir.cancelado'),
    rechazoDelNucleo('abrir.preparar.trabajo_pausado'),
    // El puerto falló antes por algo de lo guardado, pero el núcleo dijo «no» por el 502.
    rechazoDelNucleo('abrir.autoridad.http_502', new HttpError(409, 'Conflict', secret)),
    // Y el puerto que se quedó sin red sigue contando, diga lo que diga el motivo.
    rechazoDelNucleo('abrir.preparar.entrada_no_lista.no_listo', new TypeError('Failed to fetch')),
  ];
  for (const error of ajenos)
    expect({ error, ajeno: falloAjenoALoGuardado(error) }).toEqual({ error, ajeno: true });
  const deLoGuardado: unknown[] = [
    rechazoDelNucleo('abrir.preparar.entrada_no_lista.no_listo'),
    rechazoDelNucleo('abrir.registro_correo'),
    rechazoDelNucleo('abrir.autoridad.http_404.not_found'),
    rechazoDelNucleo('abrir.autoridad.http_409.snapshot_changed'),
    rechazoDelNucleo('abrir.preparar.trabajo_cerrado'),
    // Un paso que se llamara como un centinela no es el centinela: solo cuenta al final.
    rechazoDelNucleo('plazo.registro'),
    // Ni un estado que no es de tres cifras, ni un motivo con forma rara.
    rechazoDelNucleo('abrir.http_5030'),
    rechazoDelNucleo(secret + '.http_503'),
    rechazoDelNucleo('a.'.repeat(90) + 'http_503'),
  ];
  for (const error of deLoGuardado)
    expect({ error, ajeno: falloAjenoALoGuardado(error) }).toEqual({ error, ajeno: false });
});

// VISTO EN ROJO (2026-12-06), contando a mano lo que no se reconoce como ajeno: «-
// "ajeno": false, + "ajeno": true, "error": [DriveImportError: storage_invalid]».
test('lo que puede venir de lo guardado, o no se sabe de dónde viene, deja vaciar', () => {
  // Lo que no se reconoce cuenta como de lo guardado: un fallo que no se va
  // siempre tiene salida.
  const deLoGuardado: unknown[] = [
    new PqVaultError('unavailable'),
    new PqVaultError('wrong'),
    pqVaultUnavailable('keys_put_no_vault'),
    pqVaultUnavailable('signing_put', 400, 'vault_key_proof'),
    new StorageRecordError(),
    new StorageRecordError('incomplete'),
    Object.assign(new StorageRecordError(), { check: 'get_404_pq_vault_not_found' }),
    new DriveImportError('row_heads'),
    new PrivateDriveError('conflict', 'receipt'),
    new HttpError(400, 'Bad Request', secret),
    new HttpError(409, 'Conflict', secret, '{"error":{"code":"mail_source_frozen"}}'),
    // Un TypeError del código no es la red.
    new TypeError("Cannot read properties of undefined (reading 'x')"),
    new Error('crypto_rejected'),
    rechazoTras(new HttpError(409, 'Conflict', secret)),
    new Error('offline_record_tampered'),
    'texto suelto',
    undefined,
  ];
  for (const error of deLoGuardado)
    expect({ error, ajeno: falloAjenoALoGuardado(error) }).toEqual({
      error,
      ajeno: false,
    });
});

// VISTO EN ROJO (2026-12-06), sin contar a mano el catálogo que no se lee: «- "vaciar":
// true, + "vaciar": false, "error": [StorageRecordError: storage_invalid]».
test('en el Drive, vaciar solo cuando lo guardado no cuadra', () => {
  const vaciables: unknown[] = [
    new DriveImportError('row_heads'),
    new DriveImportError('source_mode'),
    new DriveImportError('begin_items'),
    new DriveImportError('inventory'),
    // El catálogo, el árbol o un recibo que la bóveda guarda no se leen.
    new StorageRecordError(),
    new StorageRecordError('incomplete'),
    new PrivateDriveError('conflict', 'receipt'),
    new PrivateDriveError('conflict', 'roots'),
    new AggregateError([new DriveImportError('inventory')]),
  ];
  for (const error of vaciables)
    expect({ error, vaciar: vaciarArreglaDrive(error) }).toEqual({
      error,
      vaciar: true,
    });
  // Pasajeros, de la sesión, de otra época o desconocidos: «Reintentar» y nada más.
  const soloReintentar: unknown[] = [
    new TypeError('Failed to fetch'),
    new DOMException('Aborted', 'AbortError'),
    new HttpError(503, 'Service Unavailable', secret),
    new HttpError(429, 'Too Many Requests', secret),
    new HttpError(401, 'Unauthorized', secret),
    new HttpError(403, 'Forbidden', secret),
    new HttpError(409, 'Conflict', secret),
    pqVaultUnavailable('keys_get', 503, ''),
    new PqVaultError('unavailable'),
    Object.assign(new StorageRecordError(), { check: 'list_503' }),
    Object.assign(new StorageRecordError(), { check: 'get_404_pq_vault_not_found' }),
    new PrivateDriveError('not_ready'),
    new PrivateDriveError('conflict'),
    new PrivateDriveError('cycle'),
    new StorageMigrationError(),
    new MatrixSecurityError('device'),
    new Error('crypto_rejected'),
    undefined,
  ];
  for (const error of soloReintentar)
    expect({ error, vaciar: vaciarArreglaDrive(error) }).toEqual({
      error,
      vaciar: false,
    });
});
