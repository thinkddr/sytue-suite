/**
 * POST /api/apple-profile — el perfil de Apple (.mobileconfig) que se instala SIN
 * escribir ninguna contraseña.
 *
 * Sytue ID crea una contraseña de aplicación para este dispositivo y la mete en las tres
 * cuentas del perfil (correo, calendario y contactos): el IMAP no acepta la contraseña
 * de la cuenta, así que el perfil sin ella instalaba cuentas que no podían entrar. La
 * contraseña solo viaja dentro del perfil y se revoca en Mi cuenta como cualquier otra.
 *
 * POST y no GET: crear una credencial no puede depender de una descarga que el
 * navegador precarga o repite (y el `checkOrigin` de Astro protege los POST). El access
 * token no llega al navegador.
 *
 * Como crea una contraseña de aplicación, pide lo mismo que crearla (D21): haberse
 * identificado hace menos de cinco minutos. El formulario es una navegación, no un
 * `fetch`, así que el 403 `app_password_reauth` no puede quedarse en un aviso de la
 * isla: se vuelve a «Conectar tus dispositivos» con la plataforma elegida
 * (`plataforma`, que manda el formulario) y `volver_a_entrar=1`, y la página enseña
 * ahí el aviso con su botón. Antes de D21 ese caso no existía; con D21 y sin esto, la
 * persona se quedaba en una página en blanco con un 502.
 *
 * Sin sesión, el 401 de `respuestaSinSesion` (D25), como cualquier BFF que habla con
 * Sytue ID en nombre de la sesión: lo que se ve es el sobre con «Sign in again.» en vez
 * de una página en blanco, y quien lo lea por programa tiene el código.
 */
import type { APIRoute } from 'astro';
import { pideVolverAEntrar } from '@sytue/auth';
import { respuestaSinSesion } from '@sytue/auth/server';
import { rutaConOrg } from '@sytue/config';
import { bff, getApiSession, idBaseUrl } from '../../lib/auth';

export const prerender = false;

export const POST: APIRoute = async (ctx) => {
  const session = await getApiSession(ctx);
  if (!session) return respuestaSinSesion();
  // Solo dos valores: lo que no sea `mac` es el iPhone (la de partida del asistente).
  let plataforma = 'iphone';
  try {
    if ((await ctx.request.formData()).get('plataforma') === 'mac') plataforma = 'mac';
  } catch {
    // Sin cuerpo de formulario (una llamada a mano): la plataforma por defecto.
  }

  let upstream: Response;
  try {
    upstream = await fetch(`${idBaseUrl()}/api/v1/me/apple-profile`, {
      method: 'POST',
      headers: {
        authorization: `Bearer ${session.accessToken}`,
        'content-type': 'application/json',
      },
      // Sin etiqueta: Sytue ID pone la suya por defecto a la contraseña de aplicación.
      body: '{}',
      signal: ctx.request.signal,
    });
  } catch {
    return new Response(null, { status: 502 });
  }
  if (await pideVolverAEntrar(upstream)) {
    const volver = rutaConOrg(
      bff.basePath,
      session.user.tenant,
      `/dispositivos?plataforma=${plataforma}&volver_a_entrar=1`,
    );
    return new Response(null, {
      status: 303,
      headers: { location: volver, 'cache-control': 'no-store' },
    });
  }
  if (!upstream.ok || !upstream.body) {
    return new Response(null, { status: upstream.status === 429 ? 429 : 502 });
  }
  return new Response(upstream.body, {
    status: 200,
    headers: {
      'content-type': 'application/x-apple-aspen-config',
      'content-disposition': 'attachment; filename="sytue.mobileconfig"',
      'cache-control': 'no-store',
    },
  });
};
