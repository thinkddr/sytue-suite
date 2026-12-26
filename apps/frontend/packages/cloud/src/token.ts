/**
 * El token de cada petición a la API de datos.
 *
 * Lo que la plataforma deja en `PGRST_JWT` es la CLAVE con la que esa API comprueba las
 * firmas, no un token. Mandarla como si lo fuera hacía que rechazara todas las
 * peticiones, y además paseaba la clave en una cabecera. Aquí se firma con ella un JWT
 * de vida corta y la clave no sale del proceso.
 */

/** El rol de la app en su base de datos (services/cloud: `postgrestServiceRole`). */
const ROL = 'service_role';
const VIDA_S = 600;

let ultimo: { clave: string; token: string; hasta: number } | undefined;

/** Un JWT ya firmado se devuelve igual; con la clave del proyecto se firma uno. */
export async function tokenPara(claveOToken: string): Promise<string> {
  if (claveOToken.split('.').length === 3) return claveOToken;
  const ahora = Math.floor(Date.now() / 1000);
  // Se reutiliza hasta media vida: el que se manda siempre tiene margen de sobra.
  if (ultimo?.clave === claveOToken && ahora < ultimo.hasta) return ultimo.token;

  const texto = new TextEncoder();
  const datos = `${json64({ alg: 'HS256', typ: 'JWT' })}.${json64({ role: ROL, exp: ahora + VIDA_S })}`;
  const clave = await crypto.subtle.importKey(
    'raw',
    texto.encode(claveOToken),
    { name: 'HMAC', hash: 'SHA-256' },
    false,
    ['sign'],
  );
  const firma = await crypto.subtle.sign('HMAC', clave, texto.encode(datos));
  const token = `${datos}.${base64url(String.fromCharCode(...new Uint8Array(firma)))}`;
  ultimo = { clave: claveOToken, token, hasta: ahora + VIDA_S / 2 };
  return token;
}

const json64 = (v: unknown): string => base64url(JSON.stringify(v));

const base64url = (binario: string): string =>
  btoa(binario).replaceAll('+', '-').replaceAll('/', '_').replace(/=+$/, '');
