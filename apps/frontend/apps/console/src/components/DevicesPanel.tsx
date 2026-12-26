/**
 * DevicesPanel — Dispositivos de confianza (paridad Entra device-based Conditional
 * Access). Dos vistas: MIS dispositivos (marcar de confianza el actual, revocar) y los
 * dispositivos de la ORGANIZACIÓN (admin: revocar). Un dispositivo de confianza exime al
 * login de una política de Acceso Condicional con «requiere dispositivo de confianza».
 * El registro/identificación vive en el login de Sytue ID; esto es su plano self-service
 * y admin. Todo vía el BFF (cookie httpOnly, el token nunca está aquí). Solo @sytue/ui,
 * Graphite & Brass, denso, oscuro, WCAG AA.
 */
import { useMemo, useState } from 'preact/hooks';
import {
  Badge,
  Button,
  Checkbox,
  EmptyState,
  Icon,
  InlineHelp,
  Input,
  SectionHeader,
  Select,
  ToastProvider,
  useToast,
  ConfirmDialog,
  enTandas,
} from '@sytue/ui';
import { useSesionCaida } from '@sytue/shell';
import { formatList, type Locale } from '@sytue/i18n';
import { useT, type T } from '../i18n/index.js';
import type { Device } from '../lib/types.js';
import { formatWhen } from '../lib/format.js';
import { useTGestion } from '../i18n/gestion/index.js';
import { filtrarDispositivos, sinUsoDesde, type FiltroConfianza } from '../lib/gestion.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import { descargarCsv } from '../lib/csv.js';
import { ErrorHttp, pedirJson, statusDe } from '../lib/useCarga.js';
import { FallosPorPersona, type FalloDePersona } from './EstadoDeCarga.js';

/** Los plazos de «sin uso». 0 = todos. */
const SIN_USO = [0, 30, 60, 90];

/** A cuántas personas se nombra antes de «y N más». */
const NOMBRADAS = 5;

interface DevicesPanelProps {
  /** Idioma negociado en el servidor; llega por props desde el `.astro`. */
  locale: Locale;
  myDevices: Device[];
  orgDevices: Device[];
  /** false = Sytue ID no accesible; el panel avisa y no edita. */
  live: boolean;
}

// Confirmación de revocado pendiente: distingue el ámbito (mío / admin) para el endpoint.
interface PendingRevoke {
  device: Device;
  scope: 'me' | 'admin';
}

function trustedBadge(d: Device, t: T) {
  return d.trusted ? (
    <Badge tone="success">{t('devices.trusted')}</Badge>
  ) : (
    <Badge tone="neutral">{t('devices.untrusted')}</Badge>
  );
}

function Inner({ locale, myDevices, orgDevices, live }: DevicesPanelProps) {
  const t = useT(locale);
  const toast = useToast();
  const [mine, setMine] = useState<Device[]>(myDevices);
  const [org, setOrg] = useState<Device[]>(orgDevices);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [pending, setPending] = useState<PendingRevoke | null>(null);
  // Con la sesión caída, confiar o revocar no es «No se pudo»: es volver a entrar. Aquí
  // no hay nada escrito, así que en esta misma pestaña (useSesionCaida).
  const sesion = useSesionCaida({ locale, enOtraPestana: false });
  const tg = useTGestion(locale);
  // Con cien personas y tres dispositivos cada una, encontrar «el portátil de
  // Marta» o todo lo que entra desde una IP sospechosa era hacer scroll a ojo.
  const [q, setQ] = useState('');
  const [confianza, setConfianza] = useState<FiltroConfianza>('');
  const [sinUso, setSinUso] = useState(0);
  const orgVisibles = useMemo(
    () => sinUsoDesde(filtrarDispositivos(org, q, confianza), sinUso, Date.now()),
    [org, q, confianza, sinUso],
  );
  const filtrando = q.trim() !== '' || confianza !== '' || sinUso !== 0;
  const th = useTHerramientas(locale);
  const [marcados, setMarcados] = useState<ReadonlySet<string>>(new Set());
  // Solo cuentan los que se ven: cambiar el filtro con algo marcado no puede revocar un
  // dispositivo que ya no está en pantalla.
  const elegidos = orgVisibles.filter((d) => marcados.has(d.id));
  const [confirmandoVarios, setConfirmandoVarios] = useState(false);
  const [revocandoVarios, setRevocandoVarios] = useState(false);
  const [resultado, setResultado] = useState<{
    /** Los que ya no están al releer; `null` = no se ha podido releer. */
    revocados: number | null;
    total: number;
    fallos: FalloDePersona[];
  } | null>(null);

  const deQuien = (d: Device) => d.userEmail || d.userName || d.userId || t('devices.fallbackUser');

  async function revocarVarios() {
    if (revocandoVarios) return;
    setRevocandoVarios(true);
    const lista = elegidos;
    const { hechos, fallidos, errores } = await enTandas(lista, async (d) => {
      const res = await fetch(`/api/admin/devices/${encodeURIComponent(d.id)}`, {
        method: 'DELETE',
      });
      // 404: ya no estaba, que es lo que se pedía.
      if (!res.ok && res.status !== 404) throw new ErrorHttp(res.status);
    });
    const ahora = await pedirJson<{ devices?: Device[] }>('/api/admin/devices').then(
      (r) => r.devices ?? [],
      () => null,
    );
    const quedan = new Set(ahora?.map((d) => d.id));
    setOrg((prev) => ahora ?? prev.filter((d) => !hechos.includes(d)));
    setMarcados(new Set(fallidos.map((d) => d.id)));
    setResultado({
      revocados: ahora ? lista.filter((d) => !quedan.has(d.id)).length : null,
      total: lista.length,
      fallos: fallidos.map((d, i) => ({
        nombre: `${deQuien(d)} · ${d.name}`,
        status: statusDe(errores[i]),
      })),
    });
    setConfirmandoVarios(false);
    setRevocandoVarios(false);
  }

  function exportar() {
    descargarCsv('dispositivos', [
      ['email', 'name', 'device', 'trusted', 'first_seen', 'last_seen', 'last_ip'],
      ...orgVisibles.map((d) => [
        d.userEmail ?? '',
        d.userName ?? '',
        d.name,
        d.trusted ? 'yes' : 'no',
        d.firstSeen,
        d.lastSeen,
        d.lastIp,
      ]),
    ]);
  }

  const afectadas = [...new Set(elegidos.map(deQuien))];

  async function trust(d: Device) {
    setBusyId(d.id);
    try {
      const res = await sesion.mandar(`/api/me/devices/${encodeURIComponent(d.id)}/trust`, {
        method: 'POST',
      });
      if (!res) return;
      if (!res.ok) throw new Error(String(res.status));
      const saved = (await res.json()) as Device;
      setMine((prev) => prev.map((x) => (x.id === d.id ? { ...x, trusted: saved.trusted } : x)));
      setOrg((prev) => prev.map((x) => (x.id === d.id ? { ...x, trusted: saved.trusted } : x)));
      toast.notify({ tone: 'success', title: t('devices.toast.trusted'), description: d.name });
    } catch (err) {
      const code = err instanceof Error ? err.message : '';
      toast.notify({
        tone: 'danger',
        title: t('devices.toast.trustFailed'),
        description:
          code === '400' || code === '403'
            ? t('devices.toast.trustOnlyCurrent')
            : t('common.tryAgain'),
      });
    } finally {
      setBusyId(null);
    }
  }

  async function revoke(p: PendingRevoke) {
    setBusyId(p.device.id);
    try {
      const url =
        p.scope === 'admin'
          ? `/api/admin/devices/${encodeURIComponent(p.device.id)}`
          : `/api/me/devices/${encodeURIComponent(p.device.id)}`;
      const res = await sesion.mandar(url, { method: 'DELETE' });
      if (!res) {
        // Se cierra la confirmación: el aviso de volver a entrar está en la página.
        setPending(null);
        return;
      }
      if (!res.ok) throw new Error(String(res.status));
      if (p.scope === 'admin') setOrg((prev) => prev.filter((x) => x.id !== p.device.id));
      else setMine((prev) => prev.filter((x) => x.id !== p.device.id));
      setPending(null);
      toast.notify({
        tone: 'success',
        title: t('devices.toast.revoked'),
        description: p.device.name,
      });
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('devices.toast.revokeFailed'),
        description: p.device.name,
      });
    } finally {
      setBusyId(null);
    }
  }

  return (
    <div>
      <SectionHeader level={1} title={t('page.devices')} subtitle={t('devices.subtitle')} />
      {sesion.aviso ? <div class="mx-4 mt-3">{sesion.aviso}</div> : null}

      {!live ? <p class="text-warning-text px-4 pt-3 text-xs">{t('devices.offline')}</p> : null}

      {/* --- Mis dispositivos --- */}
      <div class="px-4 py-4">
        <h2 class="text-text mb-2 text-sm font-semibold">{t('devices.mine.title')}</h2>
        {mine.length === 0 ? (
          <EmptyState
            title={t('devices.mine.emptyTitle')}
            description={t('devices.mine.emptyDescription')}
            icon="lock"
          />
        ) : (
          <div class="border-border bg-surface overflow-hidden rounded-lg border">
            <ul>
              {mine.map((d) => (
                <li
                  key={d.id}
                  class="border-border hover:bg-bg-subtle flex items-center gap-3 border-b px-3 py-2.5 last:border-b-0"
                >
                  <span class="min-w-0 flex-1">
                    <span class="text-text flex items-center gap-2 font-medium">
                      <span class="truncate" title={d.userAgent}>
                        {d.name}
                      </span>
                      {d.current ? <Badge tone="info">{t('devices.thisDevice')}</Badge> : null}
                    </span>
                    <span class="sytue-meta block truncate">
                      {d.lastIp ? `IP ${d.lastIp} · ` : ''}
                      {t('devices.lastActivity', { when: formatWhen(locale, d.lastSeen) })}
                    </span>
                  </span>
                  <span class="shrink-0">{trustedBadge(d, t)}</span>
                  <span class="flex shrink-0 items-center gap-1">
                    {d.current && !d.trusted ? (
                      <Button
                        variant="secondary"
                        size="sm"
                        disabled={!live || busyId === d.id}
                        leadingIcon={<Icon name="check" size={14} />}
                        onClick={() => void trust(d)}
                      >
                        {t('devices.trust')}
                      </Button>
                    ) : null}
                    <Button
                      variant="ghost"
                      size="sm"
                      disabled={!live || busyId === d.id}
                      aria-label={t('devices.revokeAria', { name: d.name })}
                      onClick={() => setPending({ device: d, scope: 'me' })}
                    >
                      {t('devices.revoke')}
                    </Button>
                  </span>
                </li>
              ))}
            </ul>
          </div>
        )}
      </div>

      {/* --- Dispositivos de la organización (admin) --- */}
      <div class="px-4 pb-4">
        <div class="mb-2 flex flex-wrap items-center gap-2">
          <h2 class="text-text text-sm font-semibold">{t('devices.org.title')}</h2>
          {org.length > 0 ? (
            <>
              <Input
                type="search"
                value={q}
                class="w-full sm:ml-auto sm:w-60"
                leadingIcon={<Icon name="search" size={16} />}
                placeholder={tg('gestion.dispositivos.buscar')}
                aria-label={tg('gestion.dispositivos.buscar')}
                onInput={(e) => setQ(e.currentTarget.value)}
              />
              <Select
                value={confianza}
                class="w-full sm:w-44"
                aria-label={tg('gestion.dispositivos.confianza')}
                onChange={(e) => setConfianza(e.currentTarget.value as FiltroConfianza)}
              >
                <option value="">{tg('gestion.dispositivos.todos')}</option>
                <option value="trusted">{t('devices.trusted')}</option>
                <option value="untrusted">{t('devices.untrusted')}</option>
              </Select>
              <Select
                value={String(sinUso)}
                class="w-full sm:w-52"
                aria-label={th('herr.dispositivos.cualquierUso')}
                onChange={(e) => setSinUso(Number(e.currentTarget.value))}
              >
                {SIN_USO.map((dias) => (
                  <option key={dias} value={dias}>
                    {dias === 0
                      ? th('herr.dispositivos.cualquierUso')
                      : th('herr.dispositivos.sinUso', { days: dias })}
                  </option>
                ))}
              </Select>
              {filtrando ? (
                <span class="text-text-muted text-sm tabular-nums" aria-live="polite">
                  {tg('gestion.dispositivos.recuento', {
                    count: orgVisibles.length,
                    total: org.length,
                  })}
                </span>
              ) : null}
            </>
          ) : null}
        </div>
        {live && orgVisibles.length > 0 ? (
          <div class="mb-2 flex flex-wrap items-center gap-2">
            <Checkbox
              label={th('herr.dispositivos.todos', { count: orgVisibles.length })}
              checked={elegidos.length === orgVisibles.length}
              disabled={revocandoVarios}
              onChange={(e) =>
                setMarcados(
                  e.currentTarget.checked ? new Set(orgVisibles.map((d) => d.id)) : new Set(),
                )
              }
            />
            {elegidos.length > 0 ? (
              <Button size="sm" variant="danger-ghost" onClick={() => setConfirmandoVarios(true)}>
                {th('herr.dispositivos.revocar', { count: elegidos.length })}
              </Button>
            ) : null}
            <Button size="sm" variant="secondary" class="sm:ml-auto" onClick={exportar}>
              {tg('gestion.directorio.exportar')}
            </Button>
            <p class="text-text-muted w-full text-sm">{th('herr.avisoCsv')}</p>
          </div>
        ) : null}
        {resultado ? (
          <div class="mb-3 flex flex-col gap-2">
            <InlineHelp
              tone={
                resultado.revocados !== null && resultado.revocados === resultado.total
                  ? 'success'
                  : 'warning'
              }
            >
              {resultado.revocados === null
                ? th('herr.sinComprobar')
                : th('herr.hechos', {
                    count: resultado.revocados,
                    total: resultado.total,
                  })}
            </InlineHelp>
            <FallosPorPersona fallos={resultado.fallos} locale={locale} />
          </div>
        ) : null}
        {org.length > 0 && orgVisibles.length === 0 ? (
          <p class="text-text-muted py-4 text-sm">{tg('gestion.dispositivos.sinResultados')}</p>
        ) : org.length === 0 ? (
          <EmptyState
            title={t('devices.org.emptyTitle')}
            description={t('devices.org.emptyDescription')}
            icon="users"
          />
        ) : (
          <div class="border-border bg-surface overflow-hidden rounded-lg border">
            <div
              aria-hidden="true"
              class="border-border bg-surface-sunken text-text-muted sytue-overline flex items-center gap-3 border-b px-3 py-2.5"
            >
              <span class="min-w-0 flex-1">{t('devices.col.userDevice')}</span>
              <span class="w-32 shrink-0 text-center">{t('devices.col.trust')}</span>
              <span class="w-24 shrink-0 text-right">{t('devices.col.manage')}</span>
            </div>
            <ul>
              {orgVisibles.map((d) => (
                <li
                  key={d.id}
                  class="border-border hover:bg-bg-subtle flex items-center gap-3 border-b px-3 py-2.5 last:border-b-0"
                >
                  {live ? (
                    <Checkbox
                      label=""
                      aria-label={th('herr.dispositivos.marcar', {
                        name: d.name,
                        user: deQuien(d),
                      })}
                      checked={marcados.has(d.id)}
                      disabled={revocandoVarios}
                      class="shrink-0"
                      onChange={(e) => {
                        const s = new Set(marcados);
                        if (e.currentTarget.checked) s.add(d.id);
                        else s.delete(d.id);
                        setMarcados(s);
                      }}
                    />
                  ) : null}
                  <span class="min-w-0 flex-1">
                    <span class="text-text block truncate font-medium">{deQuien(d)}</span>
                    <span class="sytue-meta block truncate" title={d.userAgent}>
                      {d.name} ·{' '}
                      {t('devices.lastActivity', { when: formatWhen(locale, d.lastSeen) })}
                    </span>
                  </span>
                  <span class="w-32 shrink-0 text-center">{trustedBadge(d, t)}</span>
                  <span class="flex w-24 shrink-0 items-center justify-end">
                    <Button
                      variant="ghost"
                      size="sm"
                      disabled={!live || busyId === d.id}
                      aria-label={t('devices.revokeOfAria', {
                        user: d.userEmail || d.userName || t('devices.fallbackUser'),
                      })}
                      onClick={() => setPending({ device: d, scope: 'admin' })}
                    >
                      {t('devices.revoke')}
                    </Button>
                  </span>
                </li>
              ))}
            </ul>
          </div>
        )}
      </div>

      {/* Confirmar revocado */}
      <ConfirmDialog
        open={Boolean(pending)}
        onClose={() => setPending(null)}
        onConfirm={() => {
          if (pending) void revoke(pending);
        }}
        title={t('devices.revokeTitle')}
        confirmLabel={t('devices.revoke')}
        tone="danger"
        busy={pending ? busyId === pending.device.id : false}
      >
        {pending ? (
          <p class="text-text-muted text-sm">
            {t('devices.revokeConfirm', { name: pending.device.name })}
          </p>
        ) : null}
      </ConfirmDialog>

      <ConfirmDialog
        open={confirmandoVarios}
        onClose={() => setConfirmandoVarios(false)}
        onConfirm={() => void revocarVarios()}
        title={th('herr.dispositivos.titulo', { count: elegidos.length })}
        confirmLabel={t('devices.revoke')}
        tone="danger"
        busy={revocandoVarios}
      >
        <p class="text-text-muted text-sm leading-relaxed">
          {th('herr.dispositivos.cuerpo', {
            people: formatList(locale, [
              ...afectadas.slice(0, NOMBRADAS),
              ...(afectadas.length > NOMBRADAS
                ? [th('herr.yMas', { count: afectadas.length - NOMBRADAS })]
                : []),
            ]),
          })}
        </p>
      </ConfirmDialog>
    </div>
  );
}

export default function DevicesPanel(props: DevicesPanelProps) {
  return (
    <ToastProvider>
      <Inner {...props} />
    </ToastProvider>
  );
}
