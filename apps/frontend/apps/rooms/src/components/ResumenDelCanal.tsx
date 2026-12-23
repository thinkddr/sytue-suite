/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ponme al día»: pedir el resumen del canal (`POST /api/resumen`) y lo que se enseña en
 * su ventana.
 *
 * Vivía dentro de ChatApp leyendo `error` como texto con un `fetch` a pelo: con la sesión
 * caída salía «No se ha podido resumir el canal. Inténtalo dentro de un momento», que
 * invitaba a un reintento que no podía salir bien. Ahora se pide con la sesión de la
 * página (`mandarConLaPagina`): la sesión caída (D25), o vuelta con otra cuenta u otra
 * organización, se dice en la ventana con el botón de la suite, en una pestaña nueva.
 * Volver a entrar en esta tiraba lo escrito en el redactor del canal, cuyo borrador vive
 * en memoria y llega a Matrix con retraso (`lib/drafts.ts`), no en el navegador. El
 * código del error se lee con `codigoDeError`, venga como texto en la raíz (el de esta
 * ruta) o en el sobre de httpx.
 */
import type { JSX } from 'preact';
import { codigoDeError } from '@sytue/api-clients/codigo-de-error';
import { AvisoDeSesionAqui } from '@sytue/shell';
import { mandarConLaPagina } from '@sytue/shell/sesion';
import type { T } from '../i18n/index.js';
import { TextoDelAsistente } from './TextoDelAsistente.js';

/** Lo que contestó el resumen: el texto, la sesión caída, el asistente apagado o un fallo. */
export type Resumen =
  | { tipo: 'texto'; texto: string }
  | { tipo: 'sinSesion'; estado: 'caida' | 'otra' }
  | { tipo: 'apagado' }
  | { tipo: 'fallo' };

/** Pide el resumen de `canal`. No cachea: lo interesante es lo de ahora. */
export async function pedirResumen(canal: string): Promise<Resumen> {
  try {
    const res = await mandarConLaPagina('/api/resumen', {
      method: 'POST',
      credentials: 'include',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ channelId: canal }),
    });
    if (typeof res === 'string') return { tipo: 'sinSesion', estado: res };
    const cuerpo: unknown = await res.json().catch(() => null);
    const texto = (cuerpo as { texto?: unknown } | null)?.texto;
    if (res.ok && typeof texto === 'string' && texto) return { tipo: 'texto', texto };
    return codigoDeError(cuerpo) === 'ai_not_configured' ? { tipo: 'apagado' } : { tipo: 'fallo' };
  } catch {
    return { tipo: 'fallo' };
  }
}

/** El cuerpo de la ventana del resumen. */
export function ResumenDelCanal({ resumen, t }: { resumen: Resumen; t: T }): JSX.Element {
  if (resumen.tipo === 'sinSesion') return <AvisoDeSesionAqui estado={resumen.estado} />;
  return (
    <TextoDelAsistente
      texto={
        resumen.tipo === 'texto'
          ? resumen.texto
          : t(resumen.tipo === 'apagado' ? 'channel.summaryOff' : 'channel.summaryError')
      }
    />
  );
}
