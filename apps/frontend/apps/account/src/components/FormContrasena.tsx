/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El formulario de cambiar la contraseña. Lo usan la tarjeta de Seguridad y el último paso
 * de «No he sido yo»: la política, la sugerencia, el sobre del desbloqueo y las negativas
 * son las mismas en los dos sitios.
 *
 * Cambiarla cierra TODAS las sesiones, también esta. Por eso una respuesta que se pierde no
 * es un «no se ha podido»: puede estar cambiada, y repetirlo con la de antes daría «la
 * contraseña no es correcta» sin que nadie entendiera por qué. Se dice así.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, copiarAlPortapapeles, withBase } from '@sytue/ui';
import { sesionCaida } from '@sytue/auth';
import { sugerirContrasena } from '@sytue/config/contrasena-segura';
import type { T } from '../i18n/index.js';
import { sobreDeContrasena } from '../lib/desbloqueo.js';
import { motivoDelServicio } from '../lib/motivo.js';
import { requisitosPassword, type PoliticaPassword } from '../lib/requisitosPassword.js';
import { AL_CAMBIAR_CONTRASENA } from '../lib/textosDeSeguridad.js';
import { CampoContrasena } from './CampoContrasena.js';
import { RequisitosPassword } from './RequisitosPassword.js';

export interface FormContrasenaProps {
  t: T;
  /** Delante de los `id` de los campos: el asistente se abre con la tarjeta debajo. */
  prefijo?: string;
  /**
   * La política efectiva que sirve `/me`. Sin ella (servicio antiguo o `/me` caído) no se
   * pinta la lista ni se bloquea nada: el servidor sigue validando.
   */
  politica: PoliticaPassword | null;
  /** El `sub` de Sytue ID: de quién es la clave de desbloqueo que rehace el puente. */
  sujeto: string;
  /** El sobre del desbloqueo para la contraseña nueva (ADR 0085); el puente de Sytue ID. */
  sobreDeSeguridad?: typeof sobreDeContrasena;
  /** Cambiada: esta sesión ya no existe del lado del servicio. */
  onCambiada: () => void;
  /** La sesión se había caído (D25): no es la contraseña, es volver a entrar. */
  onSinSesion: () => void;
}

export function FormContrasena({
  t,
  prefijo = 'pwd',
  politica,
  sujeto,
  sobreDeSeguridad = sobreDeContrasena,
  onCambiada,
  onSinSesion,
}: FormContrasenaProps): JSX.Element {
  const [actual, setActual] = useState('');
  const [nueva, setNueva] = useState('');
  const [enviando, setEnviando] = useState(false);
  const [error, setError] = useState('');
  // La contraseña que se ha sugerido, mientras siga siendo la del campo: entonces se
  // enseña en claro (hay que poder leerla para guardarla) y se ofrece copiarla. En
  // cuanto se teclea encima deja de ser la sugerida y el campo vuelve a ocultarse.
  const [sugerida, setSugerida] = useState<string | null>(null);
  const [copiaSugerida, setCopiaSugerida] = useState<'nada' | 'hecha' | 'fallo'>('nada');

  const verSugerida = sugerida !== null && nueva === sugerida;
  const requisitos = politica ? requisitosPassword(politica, nueva, actual) : [];
  const faltanRequisitos = requisitos.some((r) => !r.cumplido);

  function sugerir(): void {
    const nuevaSugerida = sugerirContrasena(politica);
    setSugerida(nuevaSugerida);
    setNueva(nuevaSugerida);
    setCopiaSugerida('nada');
  }

  async function copiarSugerida(): Promise<void> {
    if (sugerida === null) return;
    setCopiaSugerida((await copiarAlPortapapeles(sugerida)) ? 'hecha' : 'fallo');
  }

  async function cambiar(e: Event): Promise<void> {
    e.preventDefault();
    setEnviando(true);
    setError('');
    // ADR 0085: el sobre del desbloqueo con la contraseña nueva viaja con el cambio,
    // y el servicio lo guarda solo si el cambio sale bien. Sin él, el cambio sigue.
    const sobre = await sobreDeSeguridad(sujeto, actual, nueva);
    const res = await fetch('/api/password', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({
        current_password: actual,
        new_password: nueva,
        ...(sobre ? { unlock_envelope: sobre } : {}),
      }),
    }).catch(() => null);
    setEnviando(false);
    // Sin red, o cortado por el camino (502, 504): puede haberse cambiado.
    if (!res || res.status >= 502) {
      setError(t('password.unknown'));
      return;
    }
    if (!res.ok) {
      if (await sesionCaida(res)) onSinSesion();
      else setError(await motivoDelServicio(res, t, AL_CAMBIAR_CONTRASENA));
      return;
    }
    setActual('');
    setNueva('');
    setSugerida(null);
    onCambiada();
  }

  const idRequisitos = `${prefijo}-requisitos`;
  return (
    // `(e) => void f(e)` y no `f` a secas: un manejador que devuelve una promesa en un
    // atributo que espera `void` deja los rechazos sin recoger —el navegador los tira como
    // «unhandled rejection» y el formulario se queda como si nada hubiera pasado—. Es el
    // patrón que usa el resto de la suite.
    <form onSubmit={(e) => void cambiar(e)} class="flex flex-col gap-4">
      <CampoContrasena
        t={t}
        id={`${prefijo}-actual`}
        etiqueta={t('security.password.current')}
        valor={actual}
        onValor={setActual}
        obligatorio
      />
      <CampoContrasena
        t={t}
        id={`${prefijo}-nueva`}
        etiqueta={t('security.password.new')}
        autocomplete="new-password"
        valor={nueva}
        onValor={setNueva}
        sugerida={verSugerida}
        descritoPor={politica ? idRequisitos : undefined}
        obligatorio
      />
      {/* Una contraseña larga y aleatoria, que cumple la política de la
          organización. Se genera en el navegador (`crypto.getRandomValues`) y
          no viaja a ningún sitio hasta que se pulsa «Cambiar». */}
      <div class="-mt-2 flex flex-wrap items-center gap-2">
        <Button type="button" variant="ghost" size="sm" onClick={sugerir}>
          {t('security.password.suggest')}
        </Button>
        {verSugerida && (
          <Button type="button" variant="ghost" size="sm" onClick={() => void copiarSugerida()}>
            {t('common.copy')}
          </Button>
        )}
        {/* Siempre montada y dentro de la fila: una región `status` que nace con
            el texto no la anuncian todos los lectores, y suelta en el
            formulario sumaría un hueco vacío entre campos. */}
        <span
          role="status"
          class={
            copiaSugerida === 'fallo' ? 'text-danger-text text-xs' : 'text-success-text text-xs'
          }
        >
          {verSugerida && copiaSugerida === 'hecha'
            ? t('common.copied')
            : verSugerida && copiaSugerida === 'fallo'
              ? t('common.copy_failed')
              : ''}
        </span>
      </div>
      {verSugerida && (
        <p class="text-text-muted -mt-2 text-xs">{t('security.password.suggested')}</p>
      )}
      {politica && (
        <RequisitosPassword
          t={t}
          id={idRequisitos}
          requisitos={requisitos}
          minimo={politica.min_length}
        />
      )}
      {error && (
        <p role="alert" class="text-danger-text text-sm">
          {error}
        </p>
      )}
      <div>
        <Button type="submit" disabled={enviando || !actual || !nueva || faltanRequisitos}>
          {t('security.password.submit')}
        </Button>
      </div>
    </form>
  );
}

/** Cambiada: se han cerrado todas las sesiones, y lo único que queda es volver a entrar. */
export function ContrasenaCambiada({ t }: { t: T }): JSX.Element {
  return (
    <>
      {/* `alert` y no `status`: sustituye entera a la tarjeta del formulario, y una
          región `status` que nace ya con su texto muchos lectores de pantalla no la
          anuncian. Además el aviso importa: las sesiones se han cerrado y hay que
          volver a entrar. */}
      <p role="alert" class="text-sm">
        {t('security.password.done')}
      </p>
      {/* `withBase`: la app se sirve bajo `/account`, así que `/auth/login` a
          secas es la raíz del host, donde no hay nada que enrutar. Lo vigila
          `rutaDeLogin.test.ts`, que fue quien lo cazó aquí. */}
      <a
        href={withBase(import.meta.env.BASE_URL, '/auth/login')}
        class="text-primary text-sm font-medium underline"
      >
        {t('security.password.signin_again')}
      </a>
    </>
  );
}
