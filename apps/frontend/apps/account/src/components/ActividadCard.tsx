/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Actividad reciente»: los inicios de sesión y los cambios de seguridad de la
 * cuenta, con su fecha y la dirección desde la que se hicieron.
 *
 * Es la pantalla a la que lleva un aviso de seguridad («se ha cambiado la
 * contraseña de tu cuenta»): quien lo recibe quiere saber CUÁNDO y DESDE DÓNDE, y
 * hasta ahora la cuenta no se lo podía decir. Lo sirve Sytue ID desde su log de
 * auditoría (`GET /api/v1/me/activity`), ya filtrado a lo que es de la cuenta y con
 * una clase pública por suceso; aquí solo se traduce y se pinta.
 *
 * Diez a la vista y el resto tras «Ver todo»: lo que se viene a mirar es lo
 * último, y cincuenta filas empujarían el resto de Mi cuenta muy abajo. Y debajo,
 * qué hacer si algo no cuadra: el asistente «No he sido yo» (`NoHeSidoYo`), que lleva los
 * pasos en orden, y los enlaces a las dos secciones que más lo arreglan.
 *
 * Se filtra por tipo con los grupos que hay de verdad en la lista, y se baja como CSV
 * diciendo antes qué lleva. Un inicio de sesión desde una dirección que no sale antes en
 * la lista se marca con esas palabras y ninguna más: es lo único que se sabe.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Badge, Button, Card, EmptyState, FieldGroup, Icon, Select, cx } from '@sytue/ui';
import { formatDateTime, formatTimeAgo, type Locale } from '@sytue/i18n';
import type { AccountMessageKey, T } from '../i18n/index.js';
import {
  csvDeActividad,
  entradasDesdeIpNueva,
  grupoDe,
  gruposPresentes,
  type Grupo,
  type Suceso,
} from '../lib/actividad.js';
import { descargarTexto, fechaCorta } from '../lib/codigosRecuperacion.js';
import { NoHeSidoYo } from './NoHeSidoYo.js';
import { FilasCargando } from './FilasCargando.js';
import { FILA, LISTA } from './filas.js';

/** La clase pública de Sytue ID → su rótulo. Una clase nueva que aún no esté aquí
 *  sale como «Cambio en la cuenta» en vez de desaparecer. */
const ROTULO: Record<string, AccountMessageKey> = {
  signin: 'activity.kind.signin',
  signin_locked: 'activity.kind.signin_locked',
  password_changed: 'activity.kind.password_changed',
  mfa_enabled: 'activity.kind.mfa_enabled',
  mfa_disabled: 'activity.kind.mfa_disabled',
  recovery_codes: 'activity.kind.recovery_codes',
  passkey_added: 'activity.kind.passkey_added',
  passkey_removed: 'activity.kind.passkey_removed',
  passkey_renamed: 'activity.kind.passkey_renamed',
  app_password_created: 'activity.kind.app_password_created',
  app_password_revoked: 'activity.kind.app_password_revoked',
  sessions_closed: 'activity.kind.sessions_closed',
  device_trusted: 'activity.kind.device_trusted',
  device_removed: 'activity.kind.device_removed',
  recovery_changed: 'activity.kind.recovery_changed',
  username_changed: 'activity.kind.username_changed',
};

export function rotuloDeSuceso(kind: string): AccountMessageKey {
  return ROTULO[kind] ?? 'activity.kind.other';
}

/** Los rótulos de los grupos del filtro: los de las secciones, que ya se conocen. */
const ROTULO_DE_GRUPO: Record<Grupo, AccountMessageKey> = {
  entradas: 'activity.kind.signin',
  credenciales: 'recovery.title',
  dos_pasos: 'security.mfa.title',
  apps: 'app_passwords.title',
  equipos: 'devices.title',
  otros: 'activity.kind.other',
};

/** Lo que se ve antes de «Ver todo». */
export const A_LA_VISTA = 10;
/** La ventana del servicio, por si una respuesta antigua no la trae. */
const DIAS_POR_DEFECTO = 90;

export function ActividadCard({ t, locale }: { t: T; locale: Locale }): JSX.Element {
  const [sucesos, setSucesos] = useState<Suceso[] | null>(null);
  const [dias, setDias] = useState(DIAS_POR_DEFECTO);
  const [error, setError] = useState(false);
  const [todo, setTodo] = useState(false);
  const [filtro, setFiltro] = useState<Grupo | ''>('');
  const [asistente, setAsistente] = useState(false);
  // Aquí y no dentro del asistente: al ir a otra sección a quitar una clave de acceso se
  // cierra, y al volver sigue por donde iba.
  const [paso, setPaso] = useState(0);

  async function cargar(): Promise<void> {
    setError(false);
    try {
      const res = await fetch('/api/activity');
      if (!res.ok) throw new Error(String(res.status));
      const datos = (await res.json()) as { events?: Suceso[]; days?: number };
      setSucesos(datos.events ?? []);
      if (typeof datos.days === 'number' && datos.days > 0) setDias(datos.days);
    } catch {
      setError(true);
    }
  }

  useEffect(() => {
    void cargar();
  }, []);

  const grupos = gruposPresentes(sucesos ?? []);
  // Tras releer puede no quedar ninguno del grupo elegido: entonces se enseña todo, que
  // una lista vacía bajo un filtro que ya no está en el menú no se sabe quitar.
  const elegido = grupos.some((g) => g.grupo === filtro) ? filtro : '';
  const filtrados = (sucesos ?? []).filter((s) => !elegido || grupoDe(s.kind) === elegido);
  const visibles = filtrados.slice(0, todo ? undefined : A_LA_VISTA);
  const hayMas = !todo && filtrados.length > A_LA_VISTA;
  // Sobre la lista ENTERA, no la filtrada: lo «visto antes» no depende del filtro.
  const conIpNueva = entradasDesdeIpNueva(sucesos ?? []);

  function exportar(): void {
    descargarTexto(
      `sytue-activity-${fechaCorta(new Date())}.csv`,
      csvDeActividad([t('activity.csv.date'), t('activity.csv.event'), 'IP'], filtrados, (kind) =>
        t(rotuloDeSuceso(kind)),
      ),
      'text/csv',
    );
  }

  return (
    <Card id="actividad">
      <div class="flex flex-col gap-4 p-4 sm:p-5">
        <h2 class="text-lg font-semibold">{t('activity.title')}</h2>
        <p class="text-text-muted -mt-2 text-xs">{t('activity.hint', { days: dias })}</p>

        {error && (
          <div role="alert" class="flex items-center justify-between gap-3">
            <p class="text-danger-text text-sm">{t('activity.failed')}</p>
            <Button variant="ghost" onClick={() => void cargar()}>
              {t('common.retry')}
            </Button>
          </div>
        )}
        {!error && sucesos === null && <FilasCargando etiqueta={t('common.loading')} />}
        {!error && sucesos?.length === 0 && (
          <EmptyState title={t('activity.empty', { days: dias })} />
        )}

        {grupos.length > 1 && (
          <FieldGroup label={t('activity.filter')} htmlFor="actividad-filtro">
            <Select
              id="actividad-filtro"
              value={elegido}
              onChange={(e) => setFiltro(e.currentTarget.value as Grupo | '')}
            >
              <option value="">
                {t('activity.filter.all')} ({sucesos?.length ?? 0})
              </option>
              {grupos.map(({ grupo, cuantos }) => (
                <option key={grupo} value={grupo}>
                  {t(ROTULO_DE_GRUPO[grupo])} ({cuantos})
                </option>
              ))}
            </Select>
          </FieldGroup>
        )}

        {visibles.length > 0 && (
          <ul class={LISTA}>
            {visibles.map((s) => {
              const cuando = new Date(s.at);
              const valida = !Number.isNaN(cuando.getTime());
              return (
                <li key={s.id} class={cx(FILA, 'flex flex-col')}>
                  <p class="text-sm font-medium">{t(rotuloDeSuceso(s.kind))}</p>
                  {/* La fecha exacta en el `title`: «hace 3 días» basta para
                      reconocerlo, y la exacta es la que se compara con un aviso. */}
                  <p
                    class="text-text-muted text-xs break-words"
                    title={
                      valida
                        ? formatDateTime(locale, cuando, { dateStyle: 'full', timeStyle: 'short' })
                        : undefined
                    }
                  >
                    {[valida ? formatTimeAgo(locale, cuando) : '', s.ip ?? '']
                      .filter(Boolean)
                      .join(' · ')}
                  </p>
                  {conIpNueva.has(s.id) && (
                    <p class="mt-1">
                      <Badge tone="info">{t('activity.new_ip')}</Badge>
                    </p>
                  )}
                </li>
              );
            })}
          </ul>
        )}
        {hayMas && (
          <div>
            <Button variant="ghost" onClick={() => setTodo(true)}>
              {t('activity.more')}
            </Button>
          </div>
        )}

        {filtrados.length > 0 && (
          <div class="flex flex-col gap-1">
            <div>
              <Button
                id="actividad-exportar"
                variant="ghost"
                multilinea
                leadingIcon={<Icon name="download" size={16} />}
                aria-describedby="actividad-csv"
                onClick={exportar}
              >
                {t('activity.export')}
              </Button>
            </div>
            <p id="actividad-csv" class="text-text-muted text-xs">
              {t('activity.export_hint', { count: filtrados.length })}
            </p>
          </div>
        )}

        {!error && (sucesos?.length ?? 0) > 0 && (
          <div class="border-border flex flex-col gap-2 border-t pt-3">
            <p class="text-text-muted text-xs">{t('activity.not_you')}</p>
            {/* El mismo botón-enlace que la revisión de seguridad: lleva al ancla
                pública de la sección, que el índice resuelve y enfoca. */}
            <div class="flex flex-wrap gap-2">
              <Button id="actividad-no-he-sido-yo" size="sm" onClick={() => setAsistente(true)}>
                {t('notme.open')}
              </Button>
              <Button variant="secondary" size="sm" href="#seguridad">
                {t('activity.change_password')}
              </Button>
              <Button variant="secondary" size="sm" href="#sesiones">
                {t('activity.see_sessions')}
              </Button>
            </div>
          </div>
        )}
      </div>
      {asistente && (
        <NoHeSidoYo
          t={t}
          locale={locale}
          paso={paso}
          onPaso={setPaso}
          onCerrar={() => setAsistente(false)}
        />
      )}
    </Card>
  );
}

export default ActividadCard;
