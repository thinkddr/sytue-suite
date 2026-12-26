/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las dos cosas que se repiten en lo que la consola pide al desplegar y en lo que hace
 * persona a persona: qué ha pasado con la petición y a quién no se le aplicó.
 */
import { login } from '@sytue/auth/client';
import { Button, InlineHelp, Spinner } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { useTHerramientas, type THerramientas } from '../i18n/herramientas/index.js';
import type { Carga } from '../lib/useCarga.js';

/** Por qué no salió, dicho para quien tiene que hacer algo con ello. */
export function motivoDeStatus(status: number, th: THerramientas): string {
  switch (status) {
    case 401:
      return th('herr.fallo.sesion');
    case 403:
      return th('herr.fallo.permiso');
    case 404:
      return th('herr.fallo.noEsta');
    default:
      return th('herr.fallo.otro');
  }
}

/** Cargando o error (con su botón de repetir); nada en los demás estados. */
export function EstadoDeCarga({
  carga,
  locale,
  onReintentar,
}: {
  carga: Carga<unknown>;
  locale: Locale;
  onReintentar: () => void;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  if (carga.estado === 'cargando') {
    return (
      <p class="text-text-muted flex items-center gap-2 text-sm" role="status">
        <Spinner size={16} /> {t('common.loading')}
      </p>
    );
  }
  if (carga.estado !== 'error') return null;
  return (
    <div class="flex flex-wrap items-center gap-2" role="alert">
      <p class="text-danger-text text-sm">{motivoDeStatus(carga.status, th)}</p>
      {/* Repetir un 403 da otro 403. */}
      {carga.status === 401 ? (
        <Button size="sm" variant="secondary" onClick={entrarDeNuevo}>
          {th('herr.fallo.entrar')}
        </Button>
      ) : carga.status === 403 ? null : (
        <Button size="sm" variant="secondary" onClick={onReintentar}>
          {t('common.retry')}
        </Button>
      )}
    </div>
  );
}

function entrarDeNuevo() {
  login(window.location.pathname + window.location.search);
}

export interface FalloDePersona {
  /** Nombre o correo de la persona (o del dispositivo). */
  nombre: string;
  status: number;
  /** Si se sabe algo más concreto que lo que dice el status. */
  motivo?: string;
}

/** A quién no se aplicó algo hecho en tanda, con el porqué de cada uno. */
export function FallosPorPersona({
  fallos,
  locale,
}: {
  fallos: readonly FalloDePersona[];
  locale: Locale;
}) {
  const th = useTHerramientas(locale);
  if (fallos.length === 0) return null;
  // Con la sesión caída fallan todos por lo mismo: se dice una vez y con la salida.
  const sinSesion = fallos.some((f) => f.status === 401);
  return (
    <InlineHelp
      tone="danger"
      title={th('herr.fallo.titulo', { count: fallos.length })}
      action={
        sinSesion ? (
          <Button size="sm" variant="secondary" onClick={entrarDeNuevo}>
            {th('herr.fallo.entrar')}
          </Button>
        ) : undefined
      }
    >
      <ul class="flex max-h-48 flex-col gap-1 overflow-y-auto">
        {fallos.map((f) => (
          <li key={f.nombre} class="flex flex-wrap items-baseline gap-x-2 text-sm">
            <span class="text-text font-medium break-all">{f.nombre}</span>
            <span class="text-text-muted">{f.motivo ?? motivoDeStatus(f.status, th)}</span>
          </li>
        ))}
      </ul>
    </InlineHelp>
  );
}
