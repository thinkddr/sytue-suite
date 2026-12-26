/*
 * Sesiones abiertas. Lista lo que devuelve `GET /api/v1/me/sessions` y permite
 * cerrar una, las demás (`CerrarDemas`) o TODAS —esta incluida—.
 *
 * La sesión EN USO se marca y no lleva aspa: cerrarla de una en una expulsaría
 * por descuido a quien está mirando la pantalla, que es lo que hace el botón de
 * salir y no esta lista.
 *
 * «Cerrar todas» es otra cosa y llegó a MENTIR. Decía «cerrar las demás»,
 * pero `DELETE /api/v1/me/sessions` solo perdona la actual si la petición trae la
 * cookie de sesión del IdP, y desde la web NUNCA la trae: el BFF llama a Sytue ID
 * con el bearer y nada más (`proxyId` en `lib/bff.ts`). Sin cookie el servicio no
 * puede saber cuál es la tuya y las cierra todas, que es la opción segura y está
 * escrita así a propósito (`services/id/internal/http/me_sessions.go`). Lo que
 * faltaba era decirlo: el rótulo dice «todas» y la nota avisa de que hay que
 * volver a entrar.
 *
 * Tampoco llega marcada la sesión en uso, por lo mismo. La que parece ser esta se señala
 * como lo que es, una suposición (`laDeAqui`), y se puede cerrar como cualquiera.
 *
 * Las salidas son irreversibles y por eso se confirman, diciendo QUÉ sesión
 * se cierra (el aspa lleva el nombre del dispositivo) y qué pasa después. Y la
 * respuesta se mira: si el `DELETE` falla, la tarjeta lo dice en vez de releer la
 * lista y callar.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, Card, EmptyState, Icon, IconButton, cx, useConfirm } from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import type { AccountMessageKey, T } from '../i18n/index.js';
import { laDeAqui } from '../lib/esteNavegador.js';
import { useRecurso } from '../lib/recurso.js';
import { CerrarDemas, inicioDeSesion, type Sesion } from './CerrarDemas.js';
import { Detalle } from './Detalle.js';
import { FilasCargando } from './FilasCargando.js';
import { FILA, LISTA } from './filas.js';

/** Con qué se entró. Uno que no esté aquí sale tal cual: es mejor que callarlo. */
const COMO: Record<string, AccountMessageKey> = {
  pwd: 'security.password.title',
  mfa: 'security.mfa.title',
  otp: 'security.mfa.title',
  webauthn: 'security.passkeys.title',
  federated: 'sessions.amr.org',
  saml: 'sessions.amr.org',
};

export function SesionesCard({ t, locale }: { t: T; locale: Locale }): JSX.Element {
  const { valor: sesiones, error, releer } = useRecurso<Sesion[]>('/api/sessions', 'sessions');
  const [falloAccion, setFalloAccion] = useState(false);
  const { confirmar, dialogo } = useConfirm();

  async function cerrar(sesion?: Sesion): Promise<void> {
    const ok = await confirmar(
      sesion
        ? {
            mensaje: t('sessions.close_one_confirm', { device: sesion.device }),
            confirmLabel: t('sessions.close_one'),
            tone: 'danger',
          }
        : {
            mensaje: t('sessions.close_all_confirm'),
            confirmLabel: t('sessions.close_others'),
            tone: 'danger',
          },
    );
    if (!ok) return;
    setFalloAccion(false);
    // Optimista NO: cerrar una sesión es irreversible y el listado es corto, así
    // que se relee. Si el servidor falla, la lista sigue diciendo la verdad y la
    // tarjeta avisa de que no se ha cerrado nada.
    try {
      const res = await fetch(`/api/sessions${sesion ? `/${sesion.id}` : ''}`, {
        method: 'DELETE',
      });
      if (!res.ok) setFalloAccion(true);
    } catch {
      setFalloAccion(true);
    }
    await releer();
  }

  const inicio = (iso: string): string => inicioDeSesion(t, locale, iso);
  const momento = (iso: string): string => {
    const d = new Date(iso);
    return Number.isNaN(d.getTime())
      ? ''
      : formatDateTime(locale, d, { dateStyle: 'medium', timeStyle: 'short' });
  };
  const deAqui = laDeAqui(sesiones ?? []);

  const otras = (sesiones ?? []).filter((s) => !s.current).length;

  return (
    <Card id="sesiones">
      <div class="flex flex-col gap-4 p-4 sm:p-5">
        <h2 class="text-lg font-semibold">{t('sessions.title')}</h2>

        {/* `danger-text`, no `danger`: el rojo de relleno sobre la superficie
            oscura da 3,17:1 y el texto necesita 4,5:1. */}
        {error && (
          <div role="alert" class="flex items-center justify-between gap-3">
            <p class="text-danger-text text-sm">{t('sessions.failed')}</p>
            <Button variant="ghost" onClick={() => void releer()}>
              {t('common.retry')}
            </Button>
          </div>
        )}
        {falloAccion && (
          <p role="alert" class="text-danger-text text-sm">
            {t('security.failed')}
          </p>
        )}
        {!error && sesiones === null && <FilasCargando etiqueta={t('common.loading')} />}
        {!error && sesiones?.length === 0 && <EmptyState title={t('sessions.empty')} />}

        <ul class={LISTA}>
          {(sesiones ?? []).map((s) => (
            <li key={s.id} class={cx(FILA, 'flex items-start justify-between gap-3')}>
              <div class="min-w-0">
                {/* El nombre cede (`truncate`); la marca no: recortada con el nombre,
                    «Este dispositivo» era lo primero que se perdía en un teléfono. */}
                <p class="flex flex-wrap items-baseline gap-x-2 text-sm font-medium">
                  <span class="min-w-0 truncate">{s.device}</span>
                  {s.current && (
                    <span class="text-success-text shrink-0 text-xs">{t('sessions.current')}</span>
                  )}
                  {s === deAqui && !s.current && (
                    <span class="text-text-muted shrink-0 text-xs">{t('sessions.maybe_this')}</span>
                  )}
                </p>
                {/* El User-Agent completo en el title: el resumen legible basta
                    para reconocer el dispositivo, y el literal sirve cuando no. */}
                {/* Sin `truncate`: con una IPv6 delante, lo recortado era el cuándo. Si no
                    caben los dos, baja el cuándo ENTERO a su renglón. */}
                <p class="text-text-muted text-xs break-words" title={s.user_agent}>
                  {s.ip}
                  {s.ip && inicio(s.auth_time) ? ' · ' : ''}
                  <span class="whitespace-nowrap">{inicio(s.auth_time)}</span>
                </p>
                <Detalle
                  rotulo={t('common.details')}
                  nombre={s.device}
                  datos={[
                    [
                      t('sessions.how'),
                      (s.amr ?? [])
                        .map((m) => (Object.hasOwn(COMO, m) ? t(COMO[m]!) : m))
                        .filter((m, i, todos) => todos.indexOf(m) === i)
                        .join(' + '),
                    ],
                    [t('activity.kind.signin'), momento(s.auth_time)],
                    [t('sessions.expires'), momento(s.expires_at)],
                    [t('sessions.browser'), s.user_agent],
                  ]}
                />
              </div>
              {/* `IconButton` y no un `<button>` a pelo: trae el anillo de foco y la
                  diana de 24 px (44 con el dedo). El nombre lleva el dispositivo:
                  con un rótulo igual para todas, un lector de pantalla oía «Cerrar
                  esta sesión» tres veces sin saber cuál. */}
              {!s.current && (
                <IconButton
                  size="sm"
                  tone="danger"
                  label={t('sessions.close_named', { device: s.device })}
                  onClick={() => void cerrar(s)}
                >
                  <Icon name="close" />
                </IconButton>
              )}
            </li>
          ))}
        </ul>

        {sesiones ? (
          <CerrarDemas t={t} locale={locale} sesiones={sesiones} releer={releer} />
        ) : null}
        {otras > 0 && (
          <div>
            <Button
              variant="ghost"
              multilinea
              aria-describedby="sesiones-todas"
              onClick={() => void cerrar()}
            >
              {t('sessions.close_others')}
            </Button>
            <p id="sesiones-todas" class="text-text-muted text-xs">
              {t('sessions.close_others_note')}
            </p>
          </div>
        )}
      </div>
      {dialogo}
    </Card>
  );
}

export default SesionesCard;
