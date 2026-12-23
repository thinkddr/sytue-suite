/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Cerrar las demás»: todas las sesiones menos esta.
 *
 * Cuál es «esta» lo sabe Sytue ID por su cookie, que el BFF no reenvía (por eso
 * `DELETE /api/sessions` las cierra todas). Así que lo pide el navegador a Go directamente,
 * `POST /account/sessions/revoke-others`, y la cookie va sola: la misma vía que «Marcar de
 * confianza» en los dispositivos. Es un formulario del servicio, con su comprobación de
 * mismo origen: si todo va bien redirige a la página de la cuenta, y sin sesión, al login.
 *
 * El resultado no se deduce de esa respuesta, que es una página: se relee la lista. Si solo
 * queda una, hecho; si quedan más, no; y si no se puede leer, no se sabe y se dice.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button } from '@sytue/ui';
import { formatTimeAgo, type Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import { laDeAqui } from '../lib/esteNavegador.js';
import { ConfirmarLista } from './ConfirmarLista.js';
import { SinSaber } from './Limpieza.js';
import { VolverAEntrar } from '@sytue/shell';

export interface Sesion {
  id: string;
  ip: string;
  user_agent: string;
  device: string;
  /** Cómo se entró: `pwd`, `mfa`, `webauthn`, `federated`, `saml`. */
  amr?: string[] | null;
  auth_time: string;
  expires_at: string;
  current: boolean;
}

/** «Iniciada hace 3 horas»; vacío si la fecha no se entiende. */
export function inicioDeSesion(t: T, locale: Locale, iso: string): string {
  const d = new Date(iso);
  return Number.isNaN(d.getTime())
    ? ''
    : t('sessions.signed_in', { time: formatTimeAgo(locale, d) });
}

type Estado =
  | { clase: 'quieto' | 'cerrando' | 'hecho' | 'sesion' | 'duda' }
  | { clase: 'quedan'; cuantas: number };

export function CerrarDemas({
  t,
  locale,
  sesiones,
  releer,
}: {
  t: T;
  locale: Locale;
  sesiones: readonly Sesion[];
  releer: () => Promise<Sesion[] | null>;
}): JSX.Element {
  const [preguntando, setPreguntando] = useState(false);
  const [estado, setEstado] = useState<Estado>({ clase: 'quieto' });
  const deAqui = laDeAqui(sesiones);

  async function mirar(): Promise<void> {
    const lista = await releer();
    if (!lista) setEstado({ clase: 'duda' });
    else if (lista.length <= 1) setEstado({ clase: 'hecho' });
    else setEstado({ clase: 'quedan', cuantas: lista.length - 1 });
  }

  async function cerrar(): Promise<void> {
    setPreguntando(false);
    setEstado({ clase: 'cerrando' });
    try {
      // Ruta de Go, no del BFF: absoluta a propósito, sin el prefijo de la app.
      const res = await fetch('/account/sessions/revoke-others', { method: 'POST' });
      if (res.redirected && new URL(res.url).pathname.startsWith('/login')) {
        setEstado({ clase: 'sesion' });
        return;
      }
    } catch {
      // Sin respuesta puede haberse hecho o no: lo dice la lista.
    }
    await mirar();
  }

  return (
    <div class="flex flex-col gap-2">
      {sesiones.length > 1 ? (
        <div>
          <Button
            variant="secondary"
            multilinea
            disabled={estado.clase === 'cerrando'}
            onClick={() => setPreguntando(true)}
          >
            {t('sessions.close_rest')}
          </Button>
        </div>
      ) : null}
      <div role="status" class="text-sm empty:hidden">
        {estado.clase === 'hecho' ? (
          <p class="text-success-text">{t('sessions.close_rest_done')}</p>
        ) : estado.clase === 'quedan' ? (
          <p class="text-danger-text">
            {t('sessions.close_rest_failed', { count: estado.cuantas })}
          </p>
        ) : estado.clase === 'sesion' ? (
          <VolverAEntrar motivo={t('security.session_expired')} reautenticar={false} />
        ) : estado.clase === 'duda' ? (
          <SinSaber t={t} onMirar={() => void mirar()} />
        ) : null}
      </div>
      <ConfirmarLista
        abierta={preguntando}
        titulo={t('sessions.close_rest')}
        mensaje={t('sessions.close_rest_confirm', { total: sesiones.length })}
        filas={sesiones.map((s) => ({
          id: s.id,
          nombre: s.device,
          detalle: [
            s.ip,
            inicioDeSesion(t, locale, s.auth_time),
            s === deAqui ? t(s.current ? 'sessions.current' : 'sessions.maybe_this') : '',
          ]
            .filter(Boolean)
            .join(' · '),
        }))}
        onConfirmar={() => void cerrar()}
        onCerrar={() => setPreguntando(false)}
      />
    </div>
  );
}
