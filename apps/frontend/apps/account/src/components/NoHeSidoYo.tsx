/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «NO HE SIDO YO»: qué hacer, y en qué orden, cuando algo de la actividad no se reconoce.
 *
 * El orden no es de gravedad, es de lo que se puede seguir haciendo después:
 *
 *   1. las demás sesiones, que es echar a quien esté dentro, dejando esta abierta;
 *   2. los dispositivos de confianza, que se saltan el segundo paso;
 *   3. las contraseñas de aplicación, que entran en el correo sin él y que cambiar la
 *      contraseña NO revoca;
 *   4. el segundo paso y con qué se recupera la cuenta;
 *   5. la contraseña, la última: cambiarla cierra todas las sesiones, también esta. De
 *      primera —que es lo que pide el cuerpo— dejaba fuera a la persona con las otras
 *      cuatro cosas sin hacer.
 *
 * Ningún paso se hace solo ni es obligatorio, y todos releen lo suyo al abrir: lo que
 * cargó la página puede ser de hace una hora. El segundo paso se configura aquí mismo;
 * quitar una clave de acceso o cambiar la recuperación, en su tarjeta, y el asistente
 * vuelve por donde iba (`paso` lo guarda quien lo abre).
 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  EmptyState,
  InlineHelp,
  Modal,
  Wizard,
  type WizardStep,
} from '@sytue/ui';
import { formatDate, type Locale } from '@sytue/i18n';
import type { AccountMessageKey, T } from '../i18n/index.js';
import { pareceEste } from '../lib/esteNavegador.js';
import { soportaPasskeys } from '../lib/passkeys.js';
import { useRecurso, type Recurso } from '../lib/recurso.js';
import { leerPolitica } from '../lib/requisitosPassword.js';
import type { Yo } from '../lib/yo.js';
import { LISTA_DE_CONTRASENAS, type AppPassword } from './AppPasswordsCard.js';
import { CerrarDemas, inicioDeSesion, type Sesion } from './CerrarDemas.js';
import { ConfirmarLista, type FilaDeLista } from './ConfirmarLista.js';
import type { Dispositivo } from './DispositivosCard.js';
import { DosPasosWizard } from './DosPasosWizard.js';
import { detallePasskey, type Passkey } from './FilaPasskey.js';
import { FilasCargando } from './FilasCargando.js';
import { FILA, LISTA } from './filas.js';
import { ContrasenaCambiada, FormContrasena } from './FormContrasena.js';
import { AvisoDeLimpieza, useLimpieza } from './Limpieza.js';
import { VolverAEntrar } from '@sytue/shell';

/**
 * Lo que se ve de una lista: cargando, sin llegar, vacía o ella. Lo de dentro sigue montado
 * con la lista vacía y con una relectura fallida: es quien dice cuántas se han quitado o
 * que no se sabe.
 */
function Lista<V>({
  t,
  recurso,
  fallo,
  vacio,
  children,
}: {
  t: T;
  recurso: Recurso<V[]>;
  fallo: AccountMessageKey;
  vacio: AccountMessageKey;
  children: (lista: V[]) => ComponentChildren;
}): JSX.Element {
  const { valor, error, releer } = recurso;
  return (
    <div class="flex flex-col gap-3">
      {error ? (
        <div role="alert" class="flex items-center justify-between gap-3">
          <p class="text-danger-text text-sm">{t(fallo)}</p>
          <Button variant="ghost" onClick={() => void releer()}>
            {t('common.retry')}
          </Button>
        </div>
      ) : !valor ? (
        <FilasCargando etiqueta={t('common.loading')} />
      ) : null}
      {valor?.length === 0 ? <EmptyState compact headingLevel={4} title={t(vacio)} /> : null}
      {valor ? children(valor) : null}
    </div>
  );
}

function Filas({ filas }: { filas: readonly FilaDeLista[] }): JSX.Element | null {
  if (filas.length === 0) return null;
  return (
    <ul class={LISTA}>
      {filas.map((f) => (
        <li key={f.id} class={FILA}>
          <p class="text-sm font-medium break-words">{f.nombre}</p>
          {f.detalle ? <p class="text-text-muted text-xs break-words">{f.detalle}</p> : null}
        </li>
      ))}
    </ul>
  );
}

/** Marcar las que no se reconocen y quitarlas de una vez. Ninguna viene marcada. */
function ElegirYQuitar({
  t,
  filas,
  rotulo,
  mensaje,
  borrar,
  releer,
}: {
  t: T;
  filas: readonly FilaDeLista[];
  rotulo: string;
  mensaje: (cuantas: number) => string;
  borrar: (id: string) => Promise<Response>;
  releer: () => Promise<readonly { id: string }[] | null>;
}): JSX.Element {
  const [elegidas, setElegidas] = useState<ReadonlySet<string>>(new Set());
  const [preguntando, setPreguntando] = useState(false);
  const limpieza = useLimpieza(borrar, releer);
  // Las que ya no están no cuentan: la lista se relee tras cada tanda.
  const marcadas = filas.filter((f) => elegidas.has(f.id));

  return (
    <div class="flex flex-col gap-3">
      {filas.length > 0 ? (
        <>
          <ul class={LISTA}>
            {filas.map((f) => (
              <li key={f.id} class={FILA}>
                <Checkbox
                  label={f.nombre}
                  aria-describedby={f.detalle ? `quitar-${f.id}` : undefined}
                  checked={elegidas.has(f.id)}
                  disabled={limpieza.ocupada}
                  onChange={(e) => {
                    const si = e.currentTarget.checked;
                    setElegidas((v) => {
                      const n = new Set(v);
                      if (si) n.add(f.id);
                      else n.delete(f.id);
                      return n;
                    });
                  }}
                />
                {f.detalle ? (
                  <p id={`quitar-${f.id}`} class="text-text-muted ps-6 text-xs break-words">
                    {f.detalle}
                  </p>
                ) : null}
              </li>
            ))}
          </ul>
          <div>
            <Button
              variant="secondary"
              disabled={limpieza.ocupada || marcadas.length === 0}
              onClick={() => setPreguntando(true)}
            >
              {rotulo}
            </Button>
          </div>
        </>
      ) : null}
      <AvisoDeLimpieza t={t} limpieza={limpieza} />
      <ConfirmarLista
        abierta={preguntando}
        titulo={rotulo}
        mensaje={mensaje(marcadas.length)}
        filas={marcadas}
        onConfirmar={() => {
          setPreguntando(false);
          void limpieza.limpiar(marcadas.map((f) => f.id));
        }}
        onCerrar={() => setPreguntando(false)}
      />
    </div>
  );
}

export function NoHeSidoYo({
  t,
  locale,
  paso,
  onPaso,
  onCerrar,
}: {
  t: T;
  locale: Locale;
  paso: number;
  onPaso: (paso: number) => void;
  onCerrar: () => void;
}): JSX.Element {
  const [pie, setPie] = useState<HTMLDivElement | null>(null);
  const [configurando, setConfigurando] = useState(false);
  const [cambiada, setCambiada] = useState(false);
  const [sinSesion, setSinSesion] = useState(false);
  const sesiones = useRecurso<Sesion[]>('/api/sessions', 'sessions');
  const dispositivos = useRecurso<Dispositivo[]>('/api/devices', 'devices');
  const contrasenas = useRecurso<AppPassword[]>(...LISTA_DE_CONTRASENAS);
  const passkeys = useRecurso<Passkey[]>('/api/passkeys', 'credentials');
  const yo = useRecurso<Yo>('/api/me');

  useEffect(() => {
    for (const r of [sesiones, dispositivos, contrasenas, passkeys, yo]) void r.releer();
    // Solo al abrir.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const fecha = (iso: string): string => {
    const d = new Date(iso);
    return Number.isNaN(d.getTime()) ? '' : formatDate(locale, d);
  };
  const con = (...partes: string[]): string => partes.filter(Boolean).join(' · ');
  const me = yo.valor;
  const caida =
    sinSesion || [sesiones, dispositivos, contrasenas, passkeys, yo].some((r) => r.sinSesion);

  const pasos: WizardStep[] = [
    {
      id: 'sesiones',
      title: t('sessions.title'),
      description: t('notme.sessions'),
      content: (
        <Lista t={t} recurso={sesiones} fallo="sessions.failed" vacio="sessions.empty">
          {(lista) => (
            <div class="flex flex-col gap-3">
              <Filas
                filas={lista.map((s) => ({
                  id: s.id,
                  nombre: s.device,
                  detalle: con(s.ip, inicioDeSesion(t, locale, s.auth_time)),
                }))}
              />
              <CerrarDemas t={t} locale={locale} sesiones={lista} releer={sesiones.releer} />
            </div>
          )}
        </Lista>
      ),
    },
    {
      id: 'dispositivos',
      title: t('devices.title'),
      description: t('notme.devices'),
      content: (
        <Lista t={t} recurso={dispositivos} fallo="devices.failed" vacio="devices.empty">
          {(lista) => (
            <ElegirYQuitar
              t={t}
              filas={lista.map((d) => ({
                id: d.id,
                nombre: d.name,
                detalle: con(
                  d.trusted ? t('devices.trusted') : '',
                  d.last_ip,
                  fecha(d.last_seen),
                  pareceEste(d.user_agent) ? t('sessions.maybe_this') : '',
                ),
              }))}
              rotulo={t('notme.remove')}
              mensaje={(count) => t('devices.forget_old_confirm', { count })}
              borrar={(id) => fetch(`/api/devices/${encodeURIComponent(id)}`, { method: 'DELETE' })}
              releer={dispositivos.releer}
            />
          )}
        </Lista>
      ),
    },
    {
      id: 'contrasenas-app',
      title: t('app_passwords.title'),
      description: t('notme.apps'),
      content: (
        <Lista t={t} recurso={contrasenas} fallo="app_passwords.failed" vacio="app_passwords.empty">
          {(lista) => (
            <ElegirYQuitar
              t={t}
              filas={lista.map((p) => ({
                id: p.id,
                nombre: p.label || t('app_passwords.unnamed'),
                detalle: p.last_used_at
                  ? t('app_passwords.last_used', { date: fecha(p.last_used_at) })
                  : t('app_passwords.never_used'),
              }))}
              rotulo={t('notme.remove')}
              mensaje={(count) => t('app_passwords.revoke_old_confirm', { count })}
              borrar={(id) =>
                fetch(`/api/app-passwords/${encodeURIComponent(id)}`, { method: 'DELETE' })
              }
              releer={contrasenas.releer}
            />
          )}
        </Lista>
      ),
    },
    {
      id: 'dos-pasos',
      title: t('security.mfa.title'),
      description: t('notme.second'),
      content: yo.error ? (
        <div role="alert" class="flex items-center justify-between gap-3">
          <p class="text-danger-text text-sm">{t('security.failed')}</p>
          <Button variant="ghost" onClick={() => void yo.releer()}>
            {t('common.retry')}
          </Button>
        </div>
      ) : !me ? (
        <FilasCargando etiqueta={t('common.loading')} />
      ) : (
        <div class="flex flex-col gap-4">
          <div class="flex flex-col gap-2">
            {me.mfa_enabled ? (
              <p class="text-success-text text-sm">
                {t(me.totp_enabled === false ? 'security.mfa.on_passkeys' : 'security.mfa.on')}
              </p>
            ) : (
              <InlineHelp tone="warning" live="off">
                {t('security.mfa.off')}
              </InlineHelp>
            )}
            {!me.mfa_enabled || me.totp_enabled === false ? (
              <div>
                <Button variant="secondary" onClick={() => setConfigurando(true)}>
                  {t('security.mfa.enable')}
                </Button>
              </div>
            ) : null}
          </div>
          {(passkeys.valor?.length ?? 0) > 0 ? (
            <div class="flex flex-col gap-2">
              <h4 class="text-sm font-semibold">{t('security.passkeys.title')}</h4>
              <Filas
                filas={(passkeys.valor ?? []).map((k) => ({
                  id: k.id,
                  nombre: k.name || t('security.passkeys.unnamed'),
                  detalle: detallePasskey(t, locale, k),
                }))}
              />
            </div>
          ) : null}
          {me.recovery_email || me.phone ? (
            <div class="flex flex-col gap-2">
              <h4 class="text-sm font-semibold">{t('recovery.title')}</h4>
              <Filas
                filas={[
                  { id: 'correo', nombre: me.recovery_email ?? '', detalle: t('recovery.email') },
                  { id: 'movil', nombre: me.phone ?? '', detalle: t('recovery.phone') },
                ].filter((f) => f.nombre)}
              />
            </div>
          ) : null}
          <p class="text-text-muted text-xs">{t('notme.elsewhere')}</p>
          {/* Enlaces de verdad: el ancla la resuelve el índice, que enfoca la sección. El
              diálogo se cierra o la taparía. */}
          <div class="flex flex-wrap gap-2">
            <Button variant="secondary" size="sm" href="#seguridad" onClick={onCerrar}>
              {t('security.title')}
            </Button>
            <Button variant="secondary" size="sm" href="#recuperacion" onClick={onCerrar}>
              {t('recovery.title')}
            </Button>
          </div>
        </div>
      ),
    },
    {
      id: 'contrasena',
      title: t('security.password.title'),
      ...(cambiada || me?.has_password === false ? {} : { description: t('notme.password') }),
      nextLabel: t('security.mfa.close'),
      onNext: onCerrar,
      done: cambiada,
      content: cambiada ? (
        <ContrasenaCambiada t={t} />
      ) : me?.has_password === false ? (
        <p class="text-sm">{t('password.unset')}</p>
      ) : (
        <FormContrasena
          t={t}
          prefijo="no-he-sido-yo"
          politica={me ? leerPolitica(me) : null}
          sujeto={me?.id ?? ''}
          onCambiada={() => setCambiada(true)}
          onSinSesion={() => setSinSesion(true)}
        />
      ),
    },
  ];

  return (
    <Modal
      open
      onClose={onCerrar}
      title={t('notme.open')}
      size="lg"
      // Con algo a medio hacer, un clic fuera no lo cierra: «Cancelar», la «×» o Escape.
      dismissable={false}
      footer={configurando ? undefined : <div ref={setPie} class="w-full" />}
    >
      <div class="flex flex-col gap-4">
        {caida && !cambiada ? (
          <VolverAEntrar motivo={t('security.session_expired')} reautenticar={false} />
        ) : null}
        {configurando ? (
          <DosPasosWizard
            t={t}
            cuenta={me?.email ?? ''}
            hayWebAuthn={soportaPasskeys()}
            onActivada={() => void yo.releer()}
            onCerrar={() => setConfigurando(false)}
          />
        ) : (
          <Wizard
            steps={pasos}
            current={paso}
            onCurrentChange={onPaso}
            footerTarget={pie}
            {...(cambiada ? {} : { onCancel: onCerrar })}
          />
        )}
      </div>
    </Modal>
  );
}
