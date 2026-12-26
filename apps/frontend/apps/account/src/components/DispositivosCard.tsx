/*
 * Dispositivos reconocidos. Lista lo que devuelve `GET /api/v1/me/devices`,
 * permite olvidar cualquiera y marcar de confianza el actual.
 *
 * «De confianza» es solo para el dispositivo desde el que se está mirando: Sytue ID
 * exige prueba de posesión de SU cookie firmada. Esta app no la ve ni la reenvía
 * (docs/security.md#riesgo-aceptado-mi-cuenta-en-el-origen-del-idp), así que el
 * navegador pide a Go directamente, `POST /account/devices/trust`, y la cookie va
 * sola. Como la lista llega sin ella, cuál es «este dispositivo» se sabe al
 * marcarlo: el servicio devuelve cuál era. Un dispositivo robado no se marca a
 * distancia; se olvida.
 *
 * Los que llevan 90 días sin verse se pueden olvidar de una vez: son los mismos que cuenta
 * la revisión de seguridad (`dispositivoDormido`). Como no se sabe cuál es este, el que se
 * parezca a este navegador se queda fuera de la tanda y se dice.
 *
 * Olvidar es irreversible (quita la confianza y el dispositivo vuelve a ser un
 * desconocido), así que se confirma nombrándolo, y si el servicio lo rechaza la
 * tarjeta lo dice.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { Button, Card, EmptyState, Icon, IconButton, cx, useConfirm } from '@sytue/ui';
import { dispositivoDormido } from '@sytue/shell';
import type { T } from '../i18n/index.js';
import { pareceEste } from '../lib/esteNavegador.js';
import { useRecurso } from '../lib/recurso.js';
import { ConfirmarLista } from './ConfirmarLista.js';
import { Detalle } from './Detalle.js';
import { FilasCargando } from './FilasCargando.js';
import { FILA, LISTA } from './filas.js';
import { AvisoDeLimpieza, useLimpieza } from './Limpieza.js';

export interface Dispositivo {
  id: string;
  name: string;
  user_agent: string;
  trusted: boolean;
  first_seen?: string;
  last_seen: string;
  last_ip: string;
  current: boolean;
}

export function DispositivosCard({ t, locale }: { t: T; locale: string }): JSX.Element {
  const { valor: equipos, error, releer } = useRecurso<Dispositivo[]>('/api/devices', 'devices');
  const [actual, setActual] = useState<string | null>(null);
  // Confiar y olvidar comparten aviso: los dos dicen «no se ha podido» con el
  // mismo texto y nunca ocurren a la vez.
  const [falloAccion, setFalloAccion] = useState(false);
  const { confirmar, dialogo } = useConfirm();

  const [preguntando, setPreguntando] = useState(false);
  const limpieza = useLimpieza(
    (id) => fetch(`/api/devices/${encodeURIComponent(id)}`, { method: 'DELETE' }),
    releer,
  );

  // Se relee en vez de tocar la lista en memoria, por lo mismo que en sesiones: si
  // el servicio rechaza la operación, lo que se ve sigue siendo lo que hay.
  async function olvidar(d: Dispositivo): Promise<void> {
    const ok = await confirmar({
      mensaje: t('devices.forget_confirm', { device: d.name }),
      confirmLabel: t('devices.forget'),
      tone: 'danger',
    });
    if (!ok) return;
    setFalloAccion(false);
    try {
      const res = await fetch(`/api/devices/${d.id}`, { method: 'DELETE' });
      if (!res.ok) setFalloAccion(true);
    } catch {
      setFalloAccion(true);
    }
    await releer();
  }

  // Ruta de Go, no del BFF: absoluta a propósito, sin el prefijo de la app. Es de
  // Sytue ID en `id.<dominio>`, que es donde se sirve esta app (ingress del chart
  // de `id`, `rutasDeCuenta`).
  async function confiar(): Promise<void> {
    try {
      const res = await fetch('/account/devices/trust', { method: 'POST' });
      setFalloAccion(!res.ok);
      if (res.ok) setActual(((await res.json()) as { id?: string }).id ?? null);
    } catch {
      setFalloAccion(true);
    }
    await releer();
  }

  const fecha = (iso: string): string => {
    const d = new Date(iso);
    return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString(locale, { dateStyle: 'medium' });
  };

  const [ahora] = useState(() => new Date());
  const esEste = (d: Dispositivo): boolean => d.current || d.id === actual;
  const dormidos = (equipos ?? []).filter((d) => dispositivoDormido(d, ahora) && !esEste(d));
  const parecidos = dormidos.filter((d) => pareceEste(d.user_agent));
  const olvidables = dormidos.filter((d) => !pareceEste(d.user_agent));

  return (
    <Card id="dispositivos">
      <div class="flex flex-col gap-4 p-4 sm:p-5">
        <h2 class="text-lg font-semibold">{t('devices.title')}</h2>

        {error && (
          <div role="alert" class="flex items-center justify-between gap-3">
            <p class="text-danger-text text-sm">{t('devices.failed')}</p>
            <Button variant="ghost" onClick={() => void releer()}>
              {t('common.retry')}
            </Button>
          </div>
        )}
        {!error && equipos === null && <FilasCargando etiqueta={t('common.loading')} />}
        {!error && equipos?.length === 0 && <EmptyState title={t('devices.empty')} />}

        {!(equipos ?? []).some((d) => d.id === actual && d.trusted) && (
          <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
            <p class="text-sm">{t('devices.current')}</p>
            <Button variant="ghost" multilinea onClick={() => void confiar()}>
              {t('devices.trust')}
            </Button>
          </div>
        )}
        {falloAccion && (
          <p role="alert" class="text-danger-text text-sm">
            {t('security.failed')}
          </p>
        )}

        <ul class={LISTA}>
          {(equipos ?? []).map((d) => (
            <li key={d.id} class={cx(FILA, 'flex items-start justify-between gap-3')}>
              <div class="min-w-0">
                {/* Como en las sesiones: el nombre cede y las marcas bajan enteras. */}
                <p
                  class="flex flex-wrap items-baseline gap-x-2 text-sm font-medium"
                  title={d.user_agent}
                >
                  <span class="min-w-0 truncate">{d.name}</span>
                  {esEste(d) && (
                    <span class="text-success-text shrink-0 text-xs">{t('devices.current')}</span>
                  )}
                  {d.trusted && (
                    <span class="text-text-muted shrink-0 text-xs">{t('devices.trusted')}</span>
                  )}
                </p>
                <p class="text-text-muted text-xs break-words">
                  {d.last_ip}
                  {d.last_ip && fecha(d.last_seen) ? ' · ' : ''}
                  <span class="whitespace-nowrap">{fecha(d.last_seen)}</span>
                </p>
                <Detalle
                  rotulo={t('common.details')}
                  nombre={d.name}
                  datos={[
                    [t('devices.first_seen'), fecha(d.first_seen ?? '')],
                    [t('devices.last_seen'), fecha(d.last_seen)],
                    [t('sessions.browser'), d.user_agent],
                  ]}
                />
              </div>
              <div class="flex shrink-0 items-center gap-1">
                <IconButton
                  size="sm"
                  tone="danger"
                  label={t('devices.forget_named', { device: d.name })}
                  onClick={() => void olvidar(d)}
                >
                  <Icon name="close" />
                </IconButton>
              </div>
            </li>
          ))}
        </ul>

        {dormidos.length > 0 && (
          <div class="flex flex-col gap-2">
            <p class="text-text-muted text-sm">
              {t('checkup.dispositivos', { count: dormidos.length })}
            </p>
            {olvidables.length > 0 && (
              <div>
                <Button
                  variant="secondary"
                  multilinea
                  disabled={limpieza.ocupada}
                  onClick={() => setPreguntando(true)}
                >
                  {t('devices.forget_old')}
                </Button>
              </div>
            )}
          </div>
        )}
        <AvisoDeLimpieza t={t} limpieza={limpieza} />
      </div>
      {dialogo}
      <ConfirmarLista
        abierta={preguntando}
        titulo={t('devices.forget_old')}
        mensaje={t('devices.forget_old_confirm', { count: olvidables.length })}
        filas={olvidables.map((d) => ({
          id: d.id,
          nombre: d.name,
          detalle: [d.last_ip, fecha(d.last_seen)].filter(Boolean).join(' · '),
        }))}
        nota={
          parecidos.length > 0
            ? t('devices.forget_old_kept', { device: parecidos.map((d) => d.name).join(', ') })
            : undefined
        }
        onConfirmar={() => {
          setPreguntando(false);
          void limpieza.limpiar(olvidables.map((d) => d.id));
        }}
        onCerrar={() => setPreguntando(false)}
      />
    </Card>
  );
}

export default DispositivosCard;
