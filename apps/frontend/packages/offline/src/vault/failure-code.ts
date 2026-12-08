/* SPDX-License-Identifier: Apache-2.0 */
/**
 * El código corto de por qué una bóveda no abrió (o su app no pudo prepararse),
 * para «Más información» y la consola. Sirve para saber en producción QUÉ
 * comprobación lo rechazó sin reproducirlo a mano.
 *
 * Solo lleva lo que es fijo en el código: el nombre de la clase del error, su
 * motivo cerrado (`reason`, `check`), el estado HTTP y el código de error del
 * servicio (`private_storage_snapshot_changed`). Nunca mensajes, URLs, nombres,
 * identificadores ni nada que venga de los datos de la persona. Va por nombres y
 * no por `instanceof` para no arrastrar aquí el motor de Drive ni el cliente HTTP.
 */
const token = /^[a-z0-9_]{1,64}$/u;
const className = /^[A-Za-z]{1,40}$/u;
// Lo que dice cada navegador cuando `fetch` no llega al servidor: Chromium, Firefox
// y Safari (en sus variantes de sin red, sin servidor y tiempo agotado).
const fetchFailure =
  /^(?:failed to fetch|networkerror when attempting to fetch resource|network error|load failed|the network connection was lost|could not connect to the server|the internet connection appears to be offline|a server with the specified hostname could not be found|the request timed out)/iu;

function part(value: unknown): string {
  return typeof value === 'string' && token.test(value) ? value : '';
}

/** El código de error de un servicio (`{"error":{"code"}}`, `{"code"}` o `{"error":"…"}`). */
function serviceCode(error: { code?: unknown; body?: unknown }): string {
  try {
    const direct = part(error.code);
    if (direct) return direct;
  } catch {
    // Un getter que falla no tapa el resto del código.
  }
  if (typeof error.body !== 'string' || error.body.length > 4096) return '';
  try {
    const root = JSON.parse(error.body) as Record<string, unknown> | null;
    if (!root || typeof root !== 'object') return '';
    const inner = root.error;
    if (inner && typeof inner === 'object') return part((inner as Record<string, unknown>).code);
    return part(root.code) || part(inner);
  } catch {
    return '';
  }
}

// Los `new Error(...)` del propio código que dicen qué falló con un texto FIJO: el
// núcleo de cifrado (`crypto_rejected`, `crypto_runtime_unavailable`,
// `host_port_rejected`), IndexedDB (`indexeddb cleared`…) y la caché cifrada
// (`offline_record_tampered`…). Solo esas familias: un mensaje cualquiera puede llevar
// datos de la persona y no se copia.
const fixedMessage = /^(?:crypto|host|indexeddb|offline)[a-z0-9_ ]{0,48}$/u;
// El paso en que iba la apertura cuando falló (`mail.capacidades`), si lo marcó.
const stepToken = /^[a-z][a-z0-9_.]{1,40}$/u;
// El motivo del núcleo: palabras fijas del código Go separadas por puntos (paquete
// `fallo`), acotado allí a 8 trozos y 160 caracteres.
const coreReason = /^[a-z0-9_]{1,32}(?:\.[a-z0-9_]{1,32}){0,7}$/u;

export function vaultFailureCode(error: unknown): string {
  if (!(error instanceof Error)) return 'unknown';
  const step = (error as Error & { vaultStep?: unknown }).vaultStep;
  const code = failureCodeOf(error);
  return typeof step === 'string' && stepToken.test(step) ? `${step}.${code}` : code;
}

function failureCodeOf(error: Error): string {
  const e = error as Error & {
    reason?: unknown;
    check?: unknown;
    status?: unknown;
    code?: unknown;
    body?: unknown;
    errors?: unknown;
  };
  const reason = part(e.reason),
    check = part(e.check);
  switch (e.name) {
    case 'PqVaultError':
      return 'vault.' + (reason || 'other') + (check ? '.' + check : '');
    case 'DriveImportError':
      return 'drive.import.' + (check || 'other');
    case 'PrivateDriveError':
      return 'drive.' + (reason || 'other') + (check ? '.' + check : '');
    case 'MatrixSecurityError':
      return 'security.' + (reason || 'other');
    case 'StorageRecordError':
      return 'record.' + (reason || 'other') + (check ? '.' + check : '');
    case 'StorageMigrationError':
      return 'source.invalid';
    case 'CipherBlobError':
      return 'blob.invalid';
    case 'EncryptedOfflineError':
      return 'offline.unavailable';
    case 'ResponseTooLargeError':
      return 'http.too_large';
    case 'HttpError': {
      const status =
        typeof e.status === 'number' && Number.isSafeInteger(e.status) ? String(e.status) : 'other';
      const code = serviceCode(e);
      return 'http.' + status + (code ? '.' + code : '');
    }
    case 'AbortError':
    case 'TimeoutError':
      return 'aborted';
    case 'AggregateError': {
      const first = Array.isArray(e.errors) ? (e.errors as unknown[])[0] : undefined;
      return first === undefined ? 'aggregate' : vaultFailureCode(first);
    }
    // `fetch` sin red (o cortado por el navegador) es un TypeError, pero no todo
    // TypeError es la red: «Illegal invocation» o leer de `undefined` son fallos del
    // código, y contarlos como `network` escondió durante días el de la bóveda (ver
    // `PqVault`). El mensaje solo se compara, nunca se copia al código.
    case 'TypeError':
      return typeof e.message === 'string' && fetchFailure.test(e.message)
        ? 'network'
        : 'error.TypeError';
    default: {
      const name = className.test(e.name) ? e.name : 'other';
      const message = typeof e.message === 'string' ? e.message : '';
      if (name !== 'Error' || !fixedMessage.test(message)) return 'error.' + name;
      let base = `error.Error.${message.replaceAll(' ', '_')}`;
      // En qué paso dijo «no» el núcleo (`core.abrir.preparar.entrada_no_lista…`).
      const core = (e as { coreReason?: unknown }).coreReason;
      if (typeof core === 'string' && core.length <= 160 && coreReason.test(core))
        base += `.core.${core}`;
      // El núcleo dijo «no» porque antes falló un puerto del anfitrión: cuál y por qué.
      const host = (e as { hostFailure?: { method?: unknown; error?: unknown } }).hostFailure;
      if (host && typeof host.method === 'string' && stepToken.test(host.method))
        return `${base}.host.${host.method}.${failureCodeOf(host.error instanceof Error ? host.error : new Error())}`;
      return base;
    }
  }
}

// ---------------------------------------------------------------------------
// ¿Arregla «Vaciar» este fallo? La misma regla que la app nativa
// (`apps/fyne/cifrado/codigo_fallo.go`: `falloAjenoALoGuardado`, y
// `vaciar_tras_fallo.go`: `vaciarArreglaDrive`), y por la misma razón: vaciar borra
// lo que solo está en la bóveda —en Mail, el correo recibido desde el traspaso; en
// Drive, suelta la fuente y estrena la bóveda del Drive entero— y un fallo que no
// viene de lo guardado no lo arregla. Como el código de arriba, va por nombres y no
// por `instanceof`.
// ---------------------------------------------------------------------------

// Los motivos de la bóveda que no vienen de lo que guarda: la sesión que hay que
// renovar, la bóveda que se cerró, que cambió mientras se abría, que otro dispositivo
// copia en ella o que está ocupada con otra apertura.
const motivosAjenos = new Set(['signin', 'reauth', 'closed', 'changed', 'copy', 'busy']);
// El estado HTTP que lleva el `check` de una petición rechazada (`keys_get_503`,
// `signing_put_403_vault_key_proof`, `get_404_pq_vault_not_found`): la operación va
// antes y no lleva cifras, así que es el primer trozo de tres cifras.
const estadoEnCheck = /(?:^|_)([1-5][0-9]{2})(?:_|$)/u;

/**
 * 401 y 403: la sesión o el acceso. 408, 425 y 429: el servidor pide esperar. 5xx: el
 * servidor no pudo. Un 4xx de otro tipo puede ser lo guardado (un registro que ya no
 * está, un estado que no cuadra).
 */
function estadoAjeno(status: number): boolean {
  return (
    status === 401 ||
    status === 403 ||
    status === 408 ||
    status === 425 ||
    status === 429 ||
    (status >= 500 && status <= 599)
  );
}

function checkAjeno(check: unknown): boolean {
  if (typeof check !== 'string' || check.length > 64) return false;
  const status = estadoEnCheck.exec(check)?.[1];
  return status !== undefined && estadoAjeno(Number(status));
}

// Los centinelas del núcleo que no vienen de lo guardado, con el nombre que les da
// `fallo.Conocido` (`apps/nucleo/fallo` y `apps/nucleo/cmd/mail-wasm/main.go`): los
// mismos que `ajenosALoGuardado` del nativo (`context.Canceled`,
// `context.DeadlineExceeded` y `offline.ErrWorkPaused`). Un conocido corta la cadena,
// así que es el último trozo del motivo.
const centinelasAjenos = new Set(['cancelado', 'plazo', 'trabajo_pausado']);
// Lo que dice `api.Error` del núcleo (`MotivoFallo`): `http_503` y, si lo hay, el código
// del servicio. También corta la cadena: es el último trozo o el penúltimo.
const estadoDelNucleo = /^http_([1-5][0-9]{2})$/u;

/**
 * El motivo del núcleo (`coreReason`) dice que el servidor no pudo o pidió esperar, o
 * que venció un plazo. Hace falta además de `hostFailure`: el núcleo de Mail pide la
 * autoridad a Rooms, las capacidades y la inscripción por el puerto de servicio, que
 * DEVUELVE la respuesta con su estado aunque sea un 503 —el puerto no falla, y no queda
 * `hostFailure`—, y el 503 solo llega en el motivo (`abrir.autoridad.http_503`). Es lo
 * que el nativo ve con `errors.As(*api.Error)`. Un motivo truncado o con otra forma no
 * dice nada: cuenta como de lo guardado.
 */
function motivoAjeno(motivo: unknown): boolean {
  if (typeof motivo !== 'string' || motivo.length > 160 || !coreReason.test(motivo)) return false;
  const trozos = motivo.split('.');
  if (centinelasAjenos.has(trozos.at(-1)!)) return true;
  return trozos.slice(-2).some((trozo) => {
    const status = estadoDelNucleo.exec(trozo)?.[1];
    return status !== undefined && estadoAjeno(Number(status));
  });
}

/**
 * Si el fallo no viene de lo que guarda la bóveda sino de la red, del servidor, de la
 * sesión, del acceso de la cuenta o de un plazo vencido: «Reintentar» (o volver a
 * entrar, o que alguien devuelva el acceso) lo arregla y vaciar no. Ante uno así no se
 * ofrece vaciar: con la autoridad del correo en la bóveda, vaciar por un corte de red
 * borraba el correo recibido desde el traspaso.
 *
 * Lo que no se reconoce cuenta como de lo guardado, a propósito: para un fallo que no
 * se va, vaciar sigue siendo la salida, y nadie se queda sin ninguna. El núcleo que
 * dice «no» cuenta por lo que le pasó al puerto del anfitrión que falló antes
 * (`hostFailure`) y por lo que dice su motivo (`coreReason`: el estado HTTP que le
 * contestó el servidor, el plazo, la cancelación o el trabajo en pausa), como
 * `errors.Is` y `errors.As` miran en Go lo envuelto.
 */
export function falloAjenoALoGuardado(error: unknown): boolean {
  return ajeno(error, 0);
}

function ajeno(error: unknown, depth: number): boolean {
  if (!(error instanceof Error) || depth > 4) return false;
  const e = error as Error & {
    reason?: unknown;
    check?: unknown;
    status?: unknown;
    errors?: unknown;
    hostFailure?: { error?: unknown } | null;
    coreReason?: unknown;
  };
  switch (e.name) {
    case 'AbortError':
    case 'TimeoutError':
      return true;
    // Solo el `fetch` que no llegó: un TypeError del código no es la red.
    case 'TypeError':
      return typeof e.message === 'string' && fetchFailure.test(e.message);
    case 'HttpError':
      return typeof e.status === 'number' && estadoAjeno(e.status);
    case 'PqVaultError':
      return motivosAjenos.has(part(e.reason)) || checkAjeno(e.check);
    case 'StorageRecordError':
      return checkAjeno(e.check);
    case 'AggregateError':
      return Array.isArray(e.errors) && e.errors.some((inner) => ajeno(inner, depth + 1));
  }
  // El núcleo que dijo «no»: por lo que le pasó al puerto del anfitrión, o por lo que
  // le contestó el servidor a través de él. Cualquiera de los dos, como `errors.Is` en
  // Go encuentra el centinela en cualquier rama.
  return (
    (e.hostFailure ? ajeno(e.hostFailure.error, depth + 1) : false) || motivoAjeno(e.coreReason)
  );
}

/**
 * Si el fallo de un Drive cuya bóveda abrió es de lo guardado, que reintentar no
 * cambia y vaciar sí: una comprobación de la importación lo paró (`DriveImportError`,
 * con su `check`), o lo que la bóveda guarda del Drive no cuadra (el `ErrSource` del
 * nativo): un `StorageRecordError` del propio código —sin el `check` de una respuesta
 * del servicio— porque el catálogo, el árbol o un recibo no se leen, o un conflicto de
 * recibos o de raíces (`PrivateDriveError('conflict')` con su comprobación). Nada más.
 *
 * Vaciar el Drive no es barato: suelta la fuente descartando lo escrito desde que pasó
 * a la bóveda y estrena la bóveda del Drive entero. Ante un fallo pasajero (sin red, un
 * 5xx, un plazo), uno de la sesión, uno que no se sabe de qué es o una época que no
 * está en la bóveda (`not_ready`), la salida es reintentar.
 */
export function vaciarArreglaDrive(error: unknown): boolean {
  if (!(error instanceof Error)) return false;
  const e = error as Error & { reason?: unknown; check?: unknown; errors?: unknown };
  switch (e.name) {
    case 'DriveImportError':
      return true;
    case 'StorageRecordError':
      return e.check === undefined;
    case 'PrivateDriveError':
      return e.reason === 'conflict' && (e.check === 'receipt' || e.check === 'roots');
    // El mismo que enseña el código corto (`vaultFailureCode`): el primero.
    case 'AggregateError':
      return Array.isArray(e.errors) && vaciarArreglaDrive(e.errors[0]);
  }
  return false;
}
