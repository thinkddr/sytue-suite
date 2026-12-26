/* SPDX-License-Identifier: Apache-2.0 */
import type { APIRoute } from 'astro';
import { appDomains } from '@sytue/config';
import {
  encodeStorageScopeHeader,
  isStorageProduct,
  storageScopeHeader,
  type MatrixStorageProduct,
} from '@sytue/config/matrix';
import {
  cifradoE2EDesactivado,
  resolveDriveServiceUrl,
  serverEnv,
  type EnvLike,
} from '../config.js';
import { sesionApi } from './app-bff.js';
import { respuestaSinSesion, type Bff } from './bff.js';
import { vieneDeOtroSitio } from './guard.js';
import { crearProxyDeServicio } from './proxy.js';
import { sessionOwnerHeader } from '@sytue/config/session-owner';
import {
  privateStorageBody,
  privateStorageFailure as fail,
  privateStorageScope,
  readPrivateStorageBody,
} from './matrix-storage-scope.js';
import { contextoDerivado } from './contexto-derivado.js';

const maxKeyBodyBytes = 16 << 10;
// Una clave pública híbrida y dos firmas ML-DSA-65, en base64: unos 14 KB.
const maxSigningKeyBodyBytes = 24 << 10;
const maxRecordBodyBytes = (96 << 10) + 2048;
/** El tope de `services/drive` (`MaxPQVaultEraseBytes`): una tanda entera de borrado. */
const maxEraseBodyBytes = 8 << 20;
const recordIdPath = /^records\/\$pqe_[A-Z2-7]{26,64}$/;
const copyIdQuery = /^\?id=[A-Za-z0-9_-]{22,64}$/;

/**
 * Si el cuerpo de `PUT keys` suelta la fuente del Drive al vaciar (`release`, ADR 0091
 * D17). El servicio decodifica con `encoding/json`, que casa los nombres sin mirar
 * mayúsculas (y con `ſ` como `s`): aquí se mira igual, para que ninguna grafía se
 * salte la sesión comprobada. Un cuerpo que no es JSON pasa: el servicio lo rechaza.
 */
function sueltaLaFuente(body: Uint8Array): boolean {
  let value: unknown;
  try {
    value = JSON.parse(new TextDecoder().decode(body));
  } catch {
    return false;
  }
  return (
    typeof value === 'object' &&
    value !== null &&
    Object.keys(value).some((key) => key.toLowerCase().replaceAll('ſ', 's') === 'release')
  );
}

/**
 * Puerta BFF compartida para la bóveda post-cuántica directa (ADR 0086).
 *
 * - `GET bootstrap`: metadatos de sesión + origen de Sytue ID (sin llamar a Synapse ni a Rooms).
 * - `GET/PUT keys`: envoltorios públicos PQ (`age-MLKEM768-X25519-v1`) en `services/drive`.
 * - `GET/POST records` y `GET records/$pqe_...`: registros cifrados PQ en `services/drive`.
 * - `DELETE copy?id=…`: cancelar la marca «copia en curso» que puso otro
 *   dispositivo (ADR 0086). La web no la pone: solo la ve (en `keys`) y la cancela.
 * - `GET/PUT signing-key`: la clave de firma de la bóveda, registrada en Sytue ID (ADR 0087).
 * - `POST erase`: eliminar definitivamente. Solo con `borrar`: destruye datos, así que las
 *   apps que nada más leen el Drive cifrado (Photos, adjuntos) no la dejan pasar.
 */
export function rutaBovedaPq(options: {
  bff: Bff;
  env: EnvLike;
  product: MatrixStorageProduct;
  /** Deja pasar `POST erase`. Solo donde la persona elimina definitivamente. */
  borrar?: boolean;
  fetchImpl?: typeof fetch;
}): APIRoute {
  const product = options.product;
  if (!isStorageProduct(product)) throw new Error('unsupported_matrix_product');
  const sessionFor = sesionApi(options.bff);
  const env = serverEnv(options.env);
  const idOrigin = new URL(env.SYTUE_OIDC_ISSUER ?? appDomains.id).origin;
  const headers = { 'cache-control': 'no-store', vary: 'Cookie' };
  const proxy = crearProxyDeServicio({
    destino: resolveDriveServiceUrl(env),
    bff: options.bff,
    prefijo: `/api/v1/pq-vault/${product}/`,
    ...(options.fetchImpl ? { fetchImpl: options.fetchImpl } : {}),
    // Con la sesión comprobada (vaciar soltando la fuente), se mira otra vez tras
    // leer el cuerpo: entre medias pudo cambiar.
    revalidarSesion: true,
    prepararAutenticada: async (ctx, session) => {
      const path = ctx.params.ruta ?? '';
      const method = ctx.request.method;
      const isKeys = path === 'keys';
      const isRecords = path === 'records';
      const isRecord = recordIdPath.test(path);
      const isCopy = path === 'copy';
      const isErase = path === 'erase' && options.borrar === true;
      if (!isKeys && !isRecords && !isRecord && !isCopy && !isErase)
        return fail(404, 'pq_vault_not_found');
      if (isErase && method !== 'POST') return fail(405, 'method_not_allowed');
      if (isCopy && method !== 'DELETE') return fail(405, 'method_not_allowed');
      if (isCopy && !copyIdQuery.test(ctx.url.search)) return fail(400, 'pq_vault_invalid');
      if (isKeys && method !== 'GET' && method !== 'PUT') return fail(405, 'method_not_allowed');
      if (isRecords && method !== 'GET' && method !== 'POST')
        return fail(405, 'method_not_allowed');
      if (isRecord && method !== 'GET') return fail(405, 'method_not_allowed');
      if ((isKeys || isErase || (isRecords && method === 'POST')) && ctx.url.search)
        return fail(400, 'pq_vault_invalid');
      const scope = privateStorageScope(ctx.request, session, product);
      if (scope instanceof Response) return scope;
      if (method === 'PUT' || method === 'POST') {
        const badBody = privateStorageBody(
          ctx.request,
          isKeys ? maxKeyBodyBytes : isErase ? maxEraseBodyBytes : maxRecordBodyBytes,
        );
        if (badBody) return badBody;
        // Vaciar el Drive soltando la fuente (D17) va atado a la sesión comprobada,
        // como el POST de soltar al que sustituye (`private_storage_session_required`).
        if (isKeys) {
          const body = await readPrivateStorageBody(ctx.request, maxKeyBodyBytes);
          if (body instanceof Response) return body;
          if (sueltaLaFuente(body) && !ctx.request.headers.has(sessionOwnerHeader))
            return fail(409, 'private_storage_session_required');
          return { headers: { [storageScopeHeader]: encodeStorageScopeHeader(scope) }, body };
        }
      } else if (ctx.request.body !== null) {
        return fail(400, 'pq_vault_invalid');
      }
      return { [storageScopeHeader]: encodeStorageScopeHeader(scope) };
    },
  });
  // La clave de firma de la bóveda (ADR 0087): el historial y el registro viven en
  // Sytue ID, que los acota con el token de la persona. El BFF solo reenvía.
  const proxyClaveDeFirma = crearProxyDeServicio({
    destino: (env.SYTUE_OIDC_INTERNAL_BASE_URL ?? env.SYTUE_OIDC_ISSUER ?? appDomains.id).replace(
      /\/$/,
      '',
    ),
    bff: options.bff,
    prefijo: `/api/v1/me/vault-keys/${product}`,
    ...(options.fetchImpl ? { fetchImpl: options.fetchImpl } : {}),
    prepararAutenticada: (ctx) => {
      const method = ctx.request.method;
      if (method !== 'GET' && method !== 'PUT') return fail(405, 'method_not_allowed');
      if (ctx.url.search) return fail(400, 'pq_vault_invalid');
      if (method === 'PUT') {
        const badBody = privateStorageBody(ctx.request, maxSigningKeyBodyBytes);
        if (badBody) return badBody;
      } else if (ctx.request.body !== null) {
        return fail(400, 'pq_vault_invalid');
      }
      return {};
    },
  });
  return async (ctxRecibido) => {
    // Astro descodifica la ruta con `decodeURI`, que deja los reservados como están:
    // `records/%24pqe_…` llegaba así y no casaba con `recordIdPath` (404), y Drive se
    // quedaba en `prepare/record.invalid`. Un `%24` delante de `pqe_` es el `$` del
    // id; cualquier otra cosa sigue pasando por la misma validación estricta.
    const recibida = ctxRecibido.params.ruta ?? '';
    const path = recibida.replace(/^records\/%24(?=pqe_)/iu, 'records/$');
    const ctx =
      path === recibida
        ? ctxRecibido
        : contextoDerivado(ctxRecibido, { ...ctxRecibido.params, ruta: path });
    if (path === 'signing-key') {
      const origin = ctx.request.headers.get('origin');
      if (
        vieneDeOtroSitio(ctx.request) ||
        (origin !== null && origin !== new URL(ctx.request.url).origin)
      )
        return fail(403, 'cross_site');
      // El proxy compone la ruta con `ruta`: aquí va vacía, la fija el prefijo.
      const sub = contextoDerivado(ctx, { ...ctx.params, ruta: '' });
      const response = await proxyClaveDeFirma(sub);
      response.headers.set('cache-control', 'no-store');
      response.headers.set('vary', 'Cookie');
      return response;
    }
    if (path === 'bootstrap') {
      if (ctx.request.method !== 'GET') return fail(405, 'method_not_allowed');
      const origin = ctx.request.headers.get('origin');
      if (
        vieneDeOtroSitio(ctx.request) ||
        (origin !== null && origin !== new URL(ctx.request.url).origin)
      )
        return fail(403, 'cross_site');
      if (ctx.url.search) return fail(400, 'pq_vault_invalid');
      const session = await sessionFor(ctx);
      if (!session) return respuestaSinSesion(headers);
      if (!session.user.tenant)
        return Response.json({ error: 'organisation_required' }, { status: 409, headers });
      if (cifradoE2EDesactivado(env))
        return Response.json({ cifrado: 'desactivado' }, { status: 200, headers });
      return Response.json(
        {
          actor: session.user.id,
          tenant: session.user.tenant,
          product,
          id_origin: idOrigin,
          encryption: 'age-MLKEM768-X25519-v1',
        },
        { status: 200, headers },
      );
    }
    const response = await proxy(ctx);
    response.headers.set('cache-control', 'no-store');
    response.headers.set('vary', 'Cookie');
    return response;
  };
}
