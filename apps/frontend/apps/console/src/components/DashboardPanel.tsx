/**
 * DashboardPanel — panel de administración de Sytue Admin: métricas de
 * identidad, organizaciones recientes y últimos eventos de auditoría. Solo
 * @sytue/ui. docs/CONVENTIONS.md §8.
 */
import { useEffect } from 'preact/hooks';
import {
  Button,
  Card,
  CardBody,
  CardHeader,
  CardTitle,
  Badge,
  EmptyState,
  Icon,
  SectionHeader,
  Stat,
  marcarAppLista,
} from '@sytue/ui';
import type { IconName } from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import { useT, type ConsoleMessageKey } from '../i18n/index.js';
import type { AuditEvent, ConsoleMetric, Tenant } from '../lib/types.js';
import type { OrgInsights } from '../lib/admin.js';
import { r } from '../lib/rutas.js';
import type { FiltroUsuarios } from '../lib/filtros-usuarios.js';
import type { SetupStep } from '../lib/primeros-pasos.js';
import { SetupGuideCard } from './SetupGuideCard.js';

// Tonos con par claro/oscuro completo (tokens *-bg/*-text; «primary» del Badge
// no se reasigna en oscuro, «info» sí y en claro rinde idéntico).
const planTone = { starter: 'neutral', business: 'info', enterprise: 'info' } as const;

/**
 * Un aviso accionable: qué pasa, cuántos, y a dónde se va a arreglarlo.
 *
 * Solo se pinta si el número es > 0. Una lista fija de avisos donde la mitad
 * dicen «0 pendientes» enseña a no mirarla, y entonces el día que uno de ellos
 * sube a 40 tampoco se mira.
 */
function Aviso({
  icon,
  texto,
  href,
  cta,
  tone,
}: {
  icon: IconName;
  texto: string;
  href: string;
  cta: string;
  tone: 'warning' | 'neutral';
}) {
  return (
    <li class="border-border flex items-center gap-3 border-b px-4 py-2.5 last:border-0">
      <Icon
        name={icon}
        size={16}
        class={tone === 'warning' ? 'text-warning-text shrink-0' : 'text-text-subtle shrink-0'}
        aria-hidden="true"
      />
      <span class="text-text min-w-0 flex-1 text-sm">{texto}</span>
      <a href={href} class="text-primary-text shrink-0 text-sm font-semibold hover:underline">
        {cta}
      </a>
    </li>
  );
}

/**
 * Usuarios con el filtro de estado del aviso puesto. «Revisar» tiene que llevar a
 * las personas que el aviso cuenta, no al directorio entero: con cuatrocientas
 * filas, encontrar a las tres sin segundo factor era otra tarea más.
 */
function usuariosCon(filtro: FiltroUsuarios): string {
  return `${r('/users')}?filter=${filtro}`;
}

export default function DashboardPanel({
  metrics,
  tenants,
  events,
  insights,
  setupSteps,
  locale,
}: {
  metrics: ConsoleMetric[];
  tenants: Tenant[];
  events: AuditEvent[];
  insights?: OrgInsights;
  /** Primeros pasos de la organización; la tarjeta se esconde sola al completarlos. */
  setupSteps?: SetupStep[];
  locale: Locale;
}) {
  const t = useT(locale);
  // `sytue:app-ready`: el panel llega con sus datos del servidor; pintado e hidratado,
  // la consola está lista. Lo que se presupuesta en vez del LCP.
  useEffect(() => marcarAppLista(), []);

  // Se construyen aquí y no en el JSX para poder preguntar cuántos hay antes de
  // decidir si la tarjeta existe siquiera.
  const i = insights;
  const avisos = !i
    ? []
    : [
        i.without_mfa > 0 && (
          <Aviso
            key="mfa"
            icon="shield"
            tone="warning"
            texto={t('dashboard.todo.withoutMfa', { count: i.without_mfa })}
            href={usuariosCon('without_mfa')}
            cta={t('dashboard.todo.review')}
          />
        ),
        i.invitations_expired > 0 && (
          <Aviso
            key="inv"
            icon="userCheck"
            tone="warning"
            texto={t('dashboard.todo.invitationsExpired', { count: i.invitations_expired })}
            href={r('/users')}
            cta={t('dashboard.todo.reinvite')}
          />
        ),
        i.unverified_email > 0 && (
          <Aviso
            key="mail"
            icon="info"
            tone="neutral"
            texto={t('dashboard.todo.unverified', { count: i.unverified_email })}
            href={usuariosCon('unverified_email')}
            cta={t('dashboard.todo.review')}
          />
        ),
        i.suspended > 0 && (
          <Aviso
            key="susp"
            icon="user"
            tone="neutral"
            texto={t('dashboard.todo.suspended', { count: i.suspended })}
            href={usuariosCon('suspended')}
            cta={t('dashboard.todo.review')}
          />
        ),
      ].filter(Boolean);

  return (
    <div>
      <SectionHeader
        level={1}
        title={t('page.dashboard')}
        subtitle={t('dashboard.subtitle', { realm: 'sytue' })}
      />
      <div class="px-4 py-4">
        {/* Tres cifras, tres columnas: en una rejilla de cuatro dejaban la última
            vacía y el canto derecho no casaba con el de las tarjetas de debajo.
            En el teléfono van de dos en dos y la impar ocupa la fila entera. */}
        <div class="mb-4 grid grid-cols-2 gap-4 sm:grid-cols-3">
          {metrics.map((m) => (
            <Stat
              key={m.labelKey}
              class="min-w-0 max-sm:last:odd:col-span-2"
              label={t(m.labelKey as ConsoleMessageKey)}
              value={m.value}
              {...(m.hintKey ? { hint: t(m.hintKey as ConsoleMessageKey) } : {})}
            />
          ))}
        </div>

        {/*
          Qué hay que mirar hoy. Va ARRIBA del todo y solo con avisos de verdad:
          las métricas de abajo dicen cuánta gente hay, que no cambia nada de lo
          que uno vaya a hacer al abrir esto.
        */}
        {setupSteps && <SetupGuideCard locale={locale} steps={setupSteps} />}

        {avisos.length > 0 && (
          // La lista va SUELTA en la tarjeta, sin `CardBody`. Llevaba
          // `<CardBody class="p-0">`, y ese `p-0` no hacía nada: `cx` no fusiona
          // clases y el `px-4 py-4` del componente va después en la hoja. Cada fila
          // trae su propio `px-4`, así que salía con el relleno DOBLE —16 px más
          // adentro que el título de su tarjeta— y con los filetes cortados antes
          // de llegar al canto. `overflow-hidden` para que el velo del hover de la
          // última fila no asome por la esquina redonda.
          <Card class="mb-4 overflow-hidden">
            <CardHeader>
              <CardTitle>{t('dashboard.todo.title')}</CardTitle>
            </CardHeader>
            <ul>{avisos}</ul>
          </Card>
        )}

        <div class="grid gap-4 lg:grid-cols-2">
          <Card class="overflow-hidden">
            <CardHeader>
              <CardTitle>{t('dashboard.tenants.title')}</CardTitle>
              <a
                href={r('/tenants')}
                class="text-primary-text text-sm font-semibold hover:underline"
              >
                {t('dashboard.tenants.viewAll')}
              </a>
            </CardHeader>
            {tenants.length === 0 ? (
              <CardBody>
                <EmptyState
                  title={t('dashboard.tenants.emptyTitle')}
                  description={t('dashboard.tenants.emptyDescription')}
                  icon="building"
                  action={
                    <a href={r('/tenants')}>
                      <Button
                        variant="primary"
                        size="sm"
                        leadingIcon={<Icon name="plus" size={14} />}
                      >
                        {t('dashboard.tenants.newTenant')}
                      </Button>
                    </a>
                  }
                />
              </CardBody>
            ) : (
              <ul>
                {tenants.map((org) => (
                  <li
                    key={org.slug}
                    class="border-border hover:bg-bg-subtle flex items-center gap-3 border-b px-4 py-2.5 transition-colors last:border-0"
                  >
                    {/* Icono suelto, sin tesela: el mismo dibujo se repetía
                          idéntico en todas las filas, así que no distinguía, no
                          agrupaba y no indicaba estado — y encima usaba un token
                          de estado (`info-bg`) para decorar. Mismo criterio que
                          EmptyState en @sytue/ui. */}
                    <Icon name="building" size={16} class="text-text-subtle shrink-0" />
                    <a
                      href={r(`/tenants/${org.slug}`)}
                      class="text-text min-w-0 flex-1 truncate font-medium hover:underline"
                      title={org.name}
                    >
                      {org.name}
                    </a>
                    <Badge tone={planTone[org.plan]} class="shrink-0">
                      {org.plan}
                    </Badge>
                    {/* El recuento de usuarios se retira en <640px: con el nombre
                          de la organización y el plan, la fila pedía más de 412px y
                          era ella la que estiraba la tarjeta. El dato completo está
                          a un toque, en la ficha de la organización. */}
                    <span class="text-text-muted shrink-0 text-sm tabular-nums max-sm:hidden">
                      {t('dashboard.tenants.userCount', { count: org.userCount })}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </Card>

          <Card class="overflow-hidden">
            <CardHeader>
              <CardTitle>{t('dashboard.activity.title')}</CardTitle>
              <a href={r('/audit')} class="text-primary-text text-sm font-semibold hover:underline">
                {t('dashboard.activity.viewAudit')}
              </a>
            </CardHeader>
            {events.length === 0 ? (
              <CardBody>
                <EmptyState
                  title={t('dashboard.activity.emptyTitle')}
                  description={t('dashboard.activity.emptyDescription')}
                  icon="audit"
                />
              </CardBody>
            ) : (
              <ul>
                {events.slice(0, 6).map((e) => (
                  <li
                    key={e.id}
                    class="border-border hover:bg-bg-subtle flex items-center gap-3 border-b px-4 py-2.5 transition-colors last:border-0"
                  >
                    {/* Estado con icono además del color (WCAG 1.4.1: no solo-color). */}
                    <Badge tone={e.ok ? 'success' : 'danger'}>
                      <Icon
                        name={e.ok ? 'check' : 'danger'}
                        size={12}
                        class="mr-1"
                        aria-hidden="true"
                      />
                      {e.source}
                      <span class="sr-only">
                        {e.ok ? t('dashboard.activity.ok') : t('dashboard.activity.failed')}
                      </span>
                    </Badge>
                    <span
                      class="text-text min-w-0 flex-1 truncate text-base"
                      title={e.target ? `${e.type} · ${e.target}` : e.type}
                    >
                      <span class="font-mono text-sm">{e.type}</span>
                      {e.target ? <span class="text-text-muted"> · {e.target}</span> : null}
                    </span>
                    <span class="text-text-muted shrink-0 text-sm tabular-nums">
                      {formatDateTime(locale, e.at)}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>
      </div>
    </div>
  );
}
