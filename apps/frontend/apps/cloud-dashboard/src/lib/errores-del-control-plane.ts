/*
 * El código con que falla el control-plane, leído de su cuerpo.
 *
 * Vive aparte de `cloud.ts` porque aquel arrastra el BFF, que pide el entorno OIDC
 * al importarse: aquí no hay nada más que la lectura, y se prueba sin montar nada.
 */
import { HttpError } from '@sytue/api-clients';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';

/**
 * Distingue en una MUTACION un error REAL del control-plane (respondio con un status
 * HTTP de error: quota_exceeded 402, conflict 409, forbidden 403, invalid_state...)
 * de un fallo de "no hay backend" (fetch rechazado / red). Solo el primero debe
 * llegar a la UI como error real; el segundo degrada a modo demostracion (live:false),
 * igual que las CARGAS. Devuelve {status, code} si es un HttpError; null en otro caso.
 * Lo consumen las rutas BFF (/api/*) para devolver el status y codigo reales.
 */
export function httpErrorInfo(err: unknown): { status: number; code: string } | null {
  if (!(err instanceof HttpError)) return null;
  return {
    status: err.status,
    code: codigoDelCuerpo(err.body ?? '', err.statusText || 'backend_error'),
  };
}

/**
 * El código de un cuerpo ya leído como texto, o `fallback` si no trae ninguno legible.
 *
 * Lee con `codigoDeError`, la pieza de toda la web (D25, ADR 0084): el sobre de httpx,
 * el `code` de la raíz y el `error` de texto, en ese orden. La copia que había aquí no
 * miraba el `code` de la raíz, y un `{ error: 'Not Found', code: 'project_not_found' }`
 * llegaba a la UI como `Not Found`. Un código vacío no es un código: queda el respaldo.
 */
export function codigoDelCuerpo(text: string, fallback: string): string {
  let cuerpo: unknown;
  try {
    cuerpo = JSON.parse(text);
  } catch {
    return fallback; // Cuerpo no-JSON: se queda el fallback legible.
  }
  return codigoDeError(cuerpo) || fallback;
}
