/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Revisión de seguridad»: lo primero de Mi cuenta. Mira cinco cosas (el segundo factor,
 * cómo se vuelve a entrar si se olvida la contraseña, las sesiones en otros equipos y las
 * credenciales olvidadas) y dice cuántas están bien, «4 de 5». Lo que conviene arreglar va
 * primero, con un enlace a la sección que lo resuelve; lo que está bien se lista debajo,
 * en pequeño: saber que se ha mirado también tranquiliza. No se puede ocultar.
 *
 * Lo que no se ha podido leer se dice aparte, «sin comprobar», y no cuenta como bien: «todo
 * en orden» solo sale con las cinco miradas.
 *
 * El criterio es `revisionDeCuenta` de `@sytue/shell` —el mismo que usan el portal y el
 * Hub—; aquí solo se trae y se pinta. Las lecturas son las compartidas con las tarjetas de
 * abajo (`useRecurso`): la revisión no añade ni una petición a la página, y se pone al día
 * cuando se arregla algo.
 *
 * La sesión de esta página no llega marcada (el BFF no reenvía la cookie de Sytue ID), y
 * contarla como ajena haría salir un aviso siempre: se descuenta la que parece ser esta.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo } from 'preact/hooks';
import { Button, Card, Icon, ProgressBar, marcarAppLista } from '@sytue/ui';
import { ANCLAS, revisionDeCuenta, type ClaveRevision } from '@sytue/shell';
import type { AccountMessageKey, T } from '../i18n/index.js';
import { laDeAqui } from '../lib/esteNavegador.js';
import { useRecurso } from '../lib/recurso.js';
import type { Yo } from '../lib/yo.js';
import { LISTA_DE_CONTRASENAS, type AppPassword } from './AppPasswordsCard.js';
import type { Sesion } from './CerrarDemas.js';
import type { Dispositivo } from './DispositivosCard.js';
import { FilasCargando } from './FilasCargando.js';

const ACCION: Record<ClaveRevision, AccountMessageKey> = {
  dos_pasos: 'checkup.turn_on',
  recuperacion: 'checkup.add',
  sesiones: 'checkup.review',
  contrasenas_app: 'checkup.review',
  dispositivos: 'checkup.review',
};

/** El mismo punto, dicho cuando está bien. */
const BIEN: Record<ClaveRevision, AccountMessageKey> = {
  // La frase de la actividad: dice lo mismo.
  dos_pasos: 'activity.kind.mfa_enabled',
  recuperacion: 'checkup.ok.recuperacion',
  sesiones: 'checkup.ok.sesiones',
  contrasenas_app: 'checkup.ok.contrasenas_app',
  dispositivos: 'checkup.ok.dispositivos',
};

/** De qué sección es, para lo que no se ha podido mirar. */
const SECCION: Record<ClaveRevision, AccountMessageKey> = {
  dos_pasos: 'security.mfa.title',
  recuperacion: 'recovery.title',
  sesiones: 'sessions.title',
  contrasenas_app: 'app_passwords.title',
  dispositivos: 'devices.title',
};

const CLAVES = Object.keys(ANCLAS) as ClaveRevision[];

export function RevisionSeguridad({ t }: { t: T }): JSX.Element | null {
  const me = useRecurso<Yo>('/api/me');
  const passkeys = useRecurso<unknown[]>('/api/passkeys', 'credentials');
  const sesiones = useRecurso<Sesion[]>('/api/sessions', 'sessions');
  const dispositivos = useRecurso<Dispositivo[]>('/api/devices', 'devices');
  const contrasenas = useRecurso<AppPassword[]>(...LISTA_DE_CONTRASENAS);
  const recursos = [me, passkeys, sesiones, dispositivos, contrasenas];
  // Lo que ya llegó una vez no se borra porque una relectura falle.
  const listo = recursos.every((r) => r.valor !== null || r.error);

  const puntos = useMemo(() => {
    const propia = laDeAqui(sesiones.valor ?? []);
    return revisionDeCuenta({
      me: me.valor,
      passkeys: passkeys.valor,
      sesiones: sesiones.valor?.map((s) => (s === propia ? { ...s, current: true } : s)) ?? null,
      dispositivos: dispositivos.valor,
      contrasenasApp: contrasenas.valor,
      ahora: new Date(),
    });
  }, [me.valor, passkeys.valor, sesiones.valor, dispositivos.valor, contrasenas.valor]);

  // `sytue:app-ready`: la revisión, lo primero de la página y lo que lee de cinco
  // sitios, ya está pintada. Lo que se presupuesta en vez del LCP.
  useEffect(() => {
    if (listo) marcarAppLista();
  }, [listo]);

  // Si no ha llegado nada no hay revisión que hacer: una tarjeta vacía, o «todo
  // bien» sin haber mirado, sería peor que no enseñarla.
  if (listo && puntos.length === 0) return null;
  const avisos = puntos.filter((p) => p.estado === 'aviso');
  const bien = puntos.filter((p) => p.estado === 'ok');
  const sinMirar = CLAVES.filter((c) => !puntos.some((p) => p.clave === c));
  const total = CLAVES.length;

  return (
    <Card id="revision" aria-labelledby="revision-titulo">
      <div class="flex flex-col gap-3 p-4 sm:p-5">
        <h2 id="revision-titulo" class="text-lg font-semibold">
          {t('checkup.title')}
        </h2>
        {!listo ? (
          <FilasCargando etiqueta={t('common.loading')} filas={1} accion="boton" />
        ) : (
          <>
            {bien.length === total ? (
              <p class="text-success-text flex items-center gap-2 text-sm" data-revision="ok">
                <Icon name="shield" size={16} />
                {t('checkup.all_good')}
              </p>
            ) : null}
            <div class="flex flex-col gap-1">
              {/* La barra repite lo que dice el texto: el lector de pantalla oye el texto. */}
              <p class="text-text-muted text-xs">
                {t('checkup.progress', { ok: bien.length, total })}
              </p>
              <div aria-hidden="true">
                <ProgressBar
                  value={bien.length / total}
                  label={t('checkup.progress', { ok: bien.length, total })}
                />
              </div>
            </div>
            {avisos.length > 0 ? (
              <ul class="flex flex-col gap-3">
                {avisos.map((p) => (
                  <li
                    key={p.clave}
                    class="flex items-center justify-between gap-3"
                    data-revision={p.clave}
                  >
                    <span class="flex min-w-0 items-start gap-2 text-sm">
                      <Icon name="warning" size={16} class="text-warning-text mt-0.5 shrink-0" />
                      <span>
                        {t(`checkup.${p.clave}` as AccountMessageKey, { count: p.cuantos })}
                      </span>
                    </span>
                    <Button variant="secondary" size="sm" href={p.ancla} class="shrink-0">
                      {t(ACCION[p.clave])}
                    </Button>
                  </li>
                ))}
              </ul>
            ) : null}
            {sinMirar.length > 0 ? (
              <div class="flex items-center justify-between gap-3" data-revision="sin-comprobar">
                <span class="flex min-w-0 items-start gap-2 text-sm">
                  <Icon name="info" size={16} class="text-text-muted mt-0.5 shrink-0" />
                  <span>
                    {t('checkup.unknown', { what: sinMirar.map((c) => t(SECCION[c])).join(', ') })}
                  </span>
                </span>
                <Button
                  variant="ghost"
                  size="sm"
                  class="shrink-0"
                  onClick={() => recursos.forEach((r) => r.error && void r.releer())}
                >
                  {t('common.retry')}
                </Button>
              </div>
            ) : null}
            {bien.length > 0 ? (
              <ul class="flex flex-col gap-1" data-revision="correctos">
                {bien.map((p) => (
                  <li key={p.clave} class="text-text-muted flex items-start gap-2 text-xs">
                    <Icon name="check" size={14} class="text-success-text mt-0.5 shrink-0" />
                    {t(BIEN[p.clave])}
                  </li>
                ))}
              </ul>
            ) : null}
          </>
        )}
      </div>
    </Card>
  );
}

export default RevisionSeguridad;
