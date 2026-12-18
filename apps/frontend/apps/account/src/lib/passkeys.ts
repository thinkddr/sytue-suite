/*
 * Alta de una passkey desde el navegador.
 *
 * `navigator.credentials.create()` no se puede proxyar: el diálogo lo abre el
 * navegador y habla con el autenticador (Touch ID, una llave USB, el móvil). El
 * servidor solo pone el reto antes y verifica la attestation después, y por eso
 * esta parte vive aquí y no en el BFF.
 *
 * Los buffers viajan en base64url en las dos direcciones, que es lo que el
 * servicio guarda y compara. Es la misma conversión que hacía el script del HTML
 * de Go, traída tal cual porque ya estaba probada contra autenticadores reales.
 */

/** base64url → ArrayBuffer (el reto y los identificadores que manda el servidor). */
function aBuffer(s: string): ArrayBuffer {
  const b64 = s
    .replace(/-/g, '+')
    .replace(/_/g, '/')
    .padEnd(Math.ceil(s.length / 4) * 4, '=');
  const bin = atob(b64);
  const a = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i += 1) a[i] = bin.charCodeAt(i);
  return a.buffer;
}

import { paginaDeLaPasskeyNueva } from './desbloqueo.js';
import { pideVolverAEntrar, sesionCaida } from '@sytue/auth';

/** ArrayBuffer → base64url (lo que devuelve el autenticador). */
function aBase64Url(buf: ArrayBuffer): string {
  const a = new Uint8Array(buf);
  let s = '';
  for (let i = 0; i < a.length; i += 1) s += String.fromCharCode(a[i] as number);
  return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

/** Por qué no se pudo dar de alta. Cada caso se cuenta distinto. */
export type FalloPasskey =
  /** Cancelado en el diálogo del sistema. No es un fallo del que informar como si algo se hubiera roto. */
  | 'cancelado'
  /** Esa llave ya está registrada en esta cuenta: es la respuesta a lo que se preguntaba. */
  | 'duplicada'
  /** El navegador no sabe de passkeys. */
  | 'no_soportado'
  /**
   * Sytue ID pide haberse identificado hace menos de cinco minutos (`passkey_reauth`).
   * Repetirlo no lo arregla: hay que volver a entrar, y la tarjeta lo ofrece.
   */
  | 'reautenticar'
  /**
   * La sesión se ha caído (401 sin sesión, `sesionCaida`): tampoco es «no se ha
   * podido», es volver a entrar, y la tarjeta lo dice arriba como en lo demás (D25).
   */
  | 'sesion'
  | 'error';

/** Por qué contestó mal Sytue ID al alta: lo que se arregla volviendo a entrar, o no. */
async function falloDelServicio(res: Response): Promise<FalloPasskey> {
  if (await pideVolverAEntrar(res)) return 'reautenticar';
  if (await sesionCaida(res)) return 'sesion';
  return 'error';
}

/**
 * El alta salió bien, pero hay algo que decir (D4). `sin_prf`: el autenticador (o el
 * navegador) no da PRF, así que la passkey sirve para entrar pero no abrirá los
 * datos cifrados, ni ahora ni en su primer uso.
 */
export type AvisoPasskey = 'sin_prf';

/**
 * D4: la primera passkey de una cuenta que entra por el SSO trae códigos de
 * recuperación en la respuesta del alta (codigosConLaPrimeraPasskey en Sytue ID), y no
 * se vuelven a ver: el servicio solo guarda su hash, y sin aplicación de autenticación
 * no se pueden pedir otros. Por eso el alta no se va a Sytue ID con ellos en el aire:
 * los devuelve con lo que habría hecho, y la tarjeta los enseña antes.
 */
export interface CodigosDelAlta {
  codigos: string[];
  /** `sin_prf` si la passkey no abrirá los datos cifrados, como el alta sin códigos. */
  aviso: AvisoPasskey | null;
  /** La página de Sytue ID que le hace su sobre (con PRF), a la que se sigue después. */
  destino: string | null;
}

/** Lo que devuelve el alta: un fallo, un aviso, los códigos o `null` si fue bien. */
export type ResultadoAlta = FalloPasskey | AvisoPasskey | CodigosDelAlta | null;

/** Los códigos de la respuesta del alta, si los trae; cualquier otra cosa, ninguno. */
async function codigosDeLaRespuesta(res: Response): Promise<string[]> {
  const cuerpo = (await res.json().catch(() => null)) as { recovery_codes?: unknown } | null;
  const codigos = cuerpo?.recovery_codes;
  return Array.isArray(codigos) ? codigos.filter((c): c is string => typeof c === 'string') : [];
}

export function soportaPasskeys(): boolean {
  return (
    typeof window !== 'undefined' &&
    'PublicKeyCredential' in window &&
    typeof navigator.credentials?.create === 'function'
  );
}

/**
 * Da de alta una passkey. Devuelve `null` si fue bien, el motivo si no, `sin_prf` si
 * se dio de alta pero no abrirá los datos cifrados, o los códigos de recuperación de
 * la primera passkey de una cuenta SSO (CodigosDelAlta) sin haber salido de aquí.
 *
 * Los motivos se distinguen por el `name` de la excepción del navegador: sin eso,
 * cancelar el diálogo, tener la llave ya registrada y que fallara el servidor se
 * leen igual, y la persona no sabe si volver a intentarlo.
 */
export async function altaPasskey(nombre: string): Promise<ResultadoAlta> {
  if (!soportaPasskeys()) return 'no_soportado';
  try {
    const res = await fetch('/api/passkeys/begin', { method: 'POST' });
    if (!res.ok) return falloDelServicio(res);
    const o = (await res.json()) as {
      challenge: string;
      rp: PublicKeyCredentialRpEntity;
      user: { id: string; name: string; displayName: string };
      pubKeyCredParams: PublicKeyCredentialParameters[];
      timeout?: number;
      attestation?: AttestationConveyancePreference;
      excludeCredentials?: { type: string; id: string }[];
      authenticatorSelection?: AuthenticatorSelectionCriteria;
    };

    const cred = (await navigator.credentials.create({
      publicKey: {
        challenge: aBuffer(o.challenge),
        rp: o.rp,
        user: {
          id: aBuffer(o.user.id),
          name: o.user.name,
          displayName: o.user.displayName,
        },
        pubKeyCredParams: o.pubKeyCredParams,
        ...(o.timeout !== undefined ? { timeout: o.timeout } : {}),
        ...(o.attestation !== undefined ? { attestation: o.attestation } : {}),
        excludeCredentials: (o.excludeCredentials ?? []).map((k) => ({
          type: 'public-key' as const,
          id: aBuffer(k.id),
        })),
        ...(o.authenticatorSelection !== undefined
          ? { authenticatorSelection: o.authenticatorSelection }
          : {}),
        // Solo para saber si la passkey admite PRF (ADR 0085). Sin `eval`: aquí no
        // sale ninguna salida de la PRF; la pide Sytue ID en su propia página.
        extensions: { prf: {} },
      },
    })) as PublicKeyCredential | null;
    if (!cred) return 'error';

    const att = cred.response as AuthenticatorAttestationResponse;
    const fin = await fetch('/api/passkeys/finish', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({
        id: cred.id,
        rawId: aBase64Url(cred.rawId),
        type: cred.type,
        name: nombre,
        attestationObject: aBase64Url(att.attestationObject),
        clientDataJSON: aBase64Url(att.clientDataJSON),
      }),
    });
    // También aquí: el reto vive cinco minutos y la ventana puede vencer en medio.
    if (!fin.ok) return falloDelServicio(fin);
    // ADR 0085: una passkey con PRF desbloquea desde ya. Sytue ID le hace su sobre
    // en su página (pide la passkey una vez) y vuelve aquí.
    const extensiones = (cred.getClientExtensionResults?.() ?? {}) as {
      prf?: { enabled?: boolean };
    };
    // Sin PRF no hay sobre que hacerle: no viaja a ninguna parte, y se dice.
    const sinPrf = extensiones.prf?.enabled !== true;
    const destino = sinPrf
      ? null
      : paginaDeLaPasskeyNueva(aBase64Url(cred.rawId), window.location.href);
    const codigos = await codigosDeLaRespuesta(fin);
    if (codigos.length > 0) return { codigos, aviso: sinPrf ? 'sin_prf' : null, destino };
    if (sinPrf) return 'sin_prf';
    if (destino) window.location.assign(destino);
    return null;
  } catch (e) {
    const nombreErr = e instanceof Error ? e.name : '';
    if (nombreErr === 'NotAllowedError') return 'cancelado';
    if (nombreErr === 'InvalidStateError') return 'duplicada';
    return 'error';
  }
}
