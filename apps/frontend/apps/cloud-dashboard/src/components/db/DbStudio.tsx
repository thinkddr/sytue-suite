/**
 * DbStudio — Sytue DB Studio: explorador de tablas + editor SQL + API
 * auto-generada/credenciales, en tres pestañas. Estilo Supabase con diseño
 * Sytue, embebido en el dashboard del proyecto. Provee ToastProvider local para
 * las acciones de copiar/ejecutar. docs/CONVENTIONS.md §14.
 */
import { useState } from 'preact/hooks';
import {
  Icon,
  SectionHeader,
  Card,
  CardBody,
  CardHeader,
  CardTitle,
  Button,
  Input,
  useToast,
  EmptyState,
} from '@sytue/ui';
import Isla from '../Isla.js';
import { Tabs } from '@sytue/ui';
import TableBrowser from './TableBrowser.js';
import SqlEditor from './SqlEditor.js';
import ApiPanel from './ApiPanel.js';
import RestorePanel from './RestorePanel.js';
import DemoBanner from '../DemoBanner.js';
import { AltaServicio, BajaServicio, EsperaServicio } from '../ServicioUnico.js';
import type { Locale } from '@sytue/i18n';
import { useT } from '../../i18n/index.js';
import { postBff, notifyDemoIfNeeded } from '../../lib/bff-client.js';
import type { Dueno } from '../../lib/consultas.js';
import type { DbApiInfo, DbRows, DbTable, ManagedService } from '../../lib/types.js';

interface DbStudioProps {
  /** Slug del proyecto (para las consultas al BFF de datos y SQL). */
  project: string;
  /** Persona y proyecto, para guardar en este navegador sus consultas y no las de otro. */
  dueno: Dueno;
  /** Sus tablas; sin ellas, es que no se han podido pedir. */
  tables?: DbTable[];
  rowsByTable: Record<string, DbRows>;
  /** Direcciones y credenciales; solo con la base en marcha. */
  api?: DbApiInfo;
  live: boolean;
  /**
   * La base de datos del proyecto. Cuando no la tiene esta pantalla no puede enseñar
   * tablas de nadie: ofrece crearla, que es lo que hace honesto que «Base de datos» esté
   * en el menú.
   */
  service?: ManagedService;
  /** Idioma ya negociado en el servidor (llega por props, nunca se detecta aquí). */
  locale: Locale;
  /** Error REAL del control-plane, si lo hubo: manda sobre `live` (Sourced.error). */
  error?: { status: number; code: string } | undefined;
}

export default function DbStudio({
  project,
  dueno,
  tables,
  rowsByTable,
  api,
  live,
  service,
  locale,
  error,
}: DbStudioProps) {
  const t = useT(locale);
  const serviceId = service?.id ?? '';
  return (
    <Isla locale={locale}>
      <DemoBanner live={live} locale={locale} error={error} />
      <SectionHeader
        level={1}
        icon={<Icon name="database" size={20} />}
        title="Sytue DB Studio"
        subtitle={t('db.subtitle')}
        actions={
          service && api ? (
            <RestorePanel serviceId={serviceId} serviceName={service.name} locale={locale} />
          ) : null
        }
      />
      <div class="cloud-content">
        {service && api ? (
          <Tabs
            items={[
              {
                id: 'tables',
                label: t('db.tab.tables'),
                icon: <Icon name="table" size={16} />,
                content: tables?.length ? (
                  <TableBrowser
                    project={project}
                    tables={tables}
                    rowsByTable={rowsByTable}
                    t={t}
                    locale={locale}
                  />
                ) : tables ? (
                  <EmptyState
                    icon="table"
                    title={t('db.noTables.title')}
                    headingLevel={2}
                    description={t('db.noTables.desc')}
                  />
                ) : (
                  <EmptyState
                    tone="error"
                    title={t('db.rowsFail.title')}
                    headingLevel={2}
                    description={t('db.rowsFail.desc')}
                  />
                ),
              },
              {
                id: 'sql',
                label: t('db.tab.sql'),
                icon: <Icon name="code" size={16} />,
                content: <SqlEditor project={project} dueno={dueno} t={t} />,
              },
              {
                id: 'api',
                label: t('db.tab.api'),
                icon: <Icon name="lock" size={16} />,
                content: (
                  <ApiPanel project={project} api={api} service={service} tables={tables} t={t} />
                ),
              },
            ]}
          />
        ) : service && service.status !== 'running' ? (
          <EsperaServicio project={project} service={service} t={t} />
        ) : error ? null : (
          <AltaServicio project={project} kind="postgres" t={t} />
        )}
        {api && serviceId ? (
          <BackupSchedule
            serviceId={serviceId}
            schedule={service?.backupSchedule ?? ''}
            locale={locale}
          />
        ) : null}
        {service ? <BajaServicio service={service} kind="postgres" t={t} /> : null}
      </div>
    </Isla>
  );
}

/**
 * Cuándo se hace la copia diaria.
 *
 * Estaba escrito a mano en el provisioner —las 3:00 para todo el mundo—, así que
 * una app con tráfico nocturno se llevaba el `pg_dump` en su hora punta. Ahora se
 * elige aquí, con las mismas frecuencias que las tareas programadas y campo libre
 * para quien sepa cron.
 */
function BackupSchedule({
  serviceId,
  schedule,
  locale,
}: {
  serviceId: string;
  schedule: string;
  locale: Locale;
}) {
  const t = useT(locale);
  const toast = useToast();
  const [value, setValue] = useState(schedule || '0 3 * * *');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | undefined>(undefined);

  async function save(e: Event) {
    e.preventDefault();
    const cron = value.trim();
    // Mismo criterio superficial que el panel de tareas y que el control-plane:
    // macro conocida o cinco campos. El parser de verdad es el de Kubernetes.
    const ok = cron.startsWith('@')
      ? ['@hourly', '@daily', '@midnight', '@weekly', '@monthly', '@yearly', '@annually'].includes(
          cron,
        )
      : cron.split(/\s+/).length === 5;
    if (!ok) {
      setError(t('db.backup.schedule.invalid'));
      return;
    }
    setError(undefined);
    setBusy(true);
    try {
      const res = await postBff<{ ok: boolean; live: boolean }>('/api/services/update', {
        service: serviceId,
        config: { backup_schedule: cron },
      });
      notifyDemoIfNeeded(t, toast, res.live);
      toast.notify({ tone: 'success', title: t('db.backup.schedule.saved') });
    } catch {
      toast.notify({ tone: 'danger', title: t('db.backup.schedule.fail') });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card class="mt-6">
      <CardHeader>
        <CardTitle as="h2">{t('db.backup.schedule.title')}</CardTitle>
      </CardHeader>
      <CardBody>
        <form class="flex flex-wrap items-end gap-3" onSubmit={(e) => void save(e)}>
          <div class="w-56">
            <label for="backup-schedule" class="text-text mb-1 block text-sm font-semibold">
              {t('db.backup.schedule.label')}
            </label>
            <Input
              id="backup-schedule"
              value={value}
              class="font-mono"
              invalid={Boolean(error)}
              onInput={(e) => setValue(e.currentTarget.value)}
            />
          </div>
          <Button type="submit" variant="secondary" class="shrink-0" loading={busy}>
            {t('common.save')}
          </Button>
          <p class="text-text-subtle w-full text-sm">{error ?? t('db.backup.schedule.help')}</p>
        </form>
      </CardBody>
    </Card>
  );
}
