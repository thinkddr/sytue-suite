/**
 * ApiPanel — API auto-generada y credenciales de Sytue DB Studio. Muestra el
 * endpoint REST automático (PostgREST) y la cadena de conexión Postgres, con
 * ejemplos de uso (cURL / JS). Estilo Supabase con diseño Sytue.
 *
 * No hay clave «anon» ni «service» que enseñar: enseñaba dos que no existen, con un
 * enlace a unas variables donde no estaban y un cURL que la API rechazaba. Sin firmar se
 * lee lo que el cliente publique, y la aplicación firma sola (packages/cloud/token.ts).
 * docs/CONVENTIONS.md §10, §14.
 */
import { useState } from 'preact/hooks';
import {
  Card,
  CardBody,
  CardHeader,
  CardTitle,
  Badge,
  Button,
  ConfirmDialog,
  InlineHelp,
  useToast,
  CopyField,
  copiarAlPortapapeles,
} from '@sytue/ui';
import { descargarTexto } from '@sytue/ui/browser/descargar';
import type { DbApiInfo, DbTable, ManagedService } from '../../lib/types.js';
import type { T } from '../../i18n/index.js';
import { motivoDelFallo, notifyDemoIfNeeded, postBff } from '../../lib/bff-client.js';
import { tiposDelEsquema } from '../../lib/tiposDelEsquema.js';

export default function ApiPanel({
  project,
  api,
  service,
  tables: leidas,
  t,
}: {
  project: string;
  api: DbApiInfo;
  service?: ManagedService | undefined;
  /** Sin ellas, es que no se han podido pedir. */
  tables?: DbTable[] | undefined;
  /** `t` ya atada al locale de la página (llega por props desde DbStudio). */
  t: T;
}) {
  const tables = leidas ?? [];
  // `tbl`, no `t`: `t` es la función de traducción y ensombrecerla en este filtro
  // es exactamente el fallo que deja un panel entero sin traducir sin avisar.
  const exposed = tables.filter((tbl) => tbl.apiExposed);
  // Sin `public_rest` la dirección es la de dentro del clúster: desde fuera no contesta.
  const interna = api.restUrl.includes('.svc.cluster.local');
  const [example] = useState(exposed[0]?.name ?? 'clientes');

  const curl = `# ${t('db.tab.sql')}: GRANT SELECT ON "${example.replaceAll('"', '""')}" TO web_anon;\ncurl '${api.restUrl}/${encodeURIComponent(example)}?limit=10'`;
  // El ejemplo NO lleva URL ni clave a propósito: desde una app desplegada en
  // Sytue DevX no hacen falta —el control-plane ya las inyecta al desplegar—, y
  // enseñar aquí un `createClient(url, key)` empujaba a copiarlas a un fichero,
  // que es justo como acaban en un commit. Ver packages/cloud/README.md.
  const js = `import { sytue } from '@sytue/cloud';\n\nconst filas = await sytue.table('${example}').newest().limit(10).all();`;

  return (
    <div class="flex flex-col gap-4">
      <Card>
        <CardHeader>
          <CardTitle>{t('db.api.title')}</CardTitle>
          <Badge tone="accent" class="tabular-nums">
            {t('db.api.exposed', { count: exposed.length })}
          </Badge>
        </CardHeader>
        <CardBody class="flex flex-col gap-4">
          <p class="text-text-muted max-w-2xl text-base">{t('db.api.desc')}</p>
          <CopyField labelWidth="stacked" label={t('db.api.restUrl')} value={api.restUrl} />
          {interna ? <p class="text-text-muted text-sm">{t('db.api.internalNote')}</p> : null}
          {service?.id ? <AccesoDesdeInternet service={service} tables={leidas} t={t} /> : null}
          <ConnectionString project={project} masked={api.connectionString} t={t} />
        </CardBody>
      </Card>

      {tables.length > 0 ? <TiposCard project={project} tables={tables} t={t} /> : null}

      <Card>
        <CardHeader>
          <CardTitle>{t('db.api.examples')}</CardTitle>
        </CardHeader>
        <CardBody class="flex flex-col gap-4">
          <div>
            <p class="text-text mb-1 text-sm font-semibold">cURL</p>
            <pre class="overflow-x-auto rounded-md bg-[var(--sytue-neutral-950)] p-3 font-mono text-sm leading-relaxed text-white/90">
              <code>{curl}</code>
            </pre>
          </div>
          <div>
            <p class="text-text mb-1 text-sm font-semibold">JavaScript</p>
            <pre class="overflow-x-auto rounded-md bg-[var(--sytue-neutral-950)] p-3 font-mono text-sm leading-relaxed text-white/90">
              <code>{js}</code>
            </pre>
          </div>
          <p class="text-text-muted text-sm">{t('db.api.signNote')}</p>
        </CardBody>
      </Card>
    </div>
  );
}

/** El control-plane introspecciona 200 tablas como mucho: con la lista llena puede faltar alguna. */
const TOPE_DE_TABLAS = 200;

/** Qué puede hacer con los datos quien llega a la API sin firmar, y qué quien tiene la clave. */
function LoQueQuedaAbierto({ tables, t }: { tables: DbTable[] | undefined; t: T }) {
  const nombres = (acceso: DbTable['publicAccess']) =>
    (tables ?? [])
      .filter((tbl) => tbl.publicAccess === acceso)
      .map((tbl) => tbl.name)
      .join(', ');
  const [leer, cambiar] = [nombres('read'), nombres('write')];
  const ninguna = tables && tables.length < TOPE_DE_TABLAS && !leer && !cambiar;
  return (
    <>
      {cambiar ? <p>{t('db.public.write', { tables: cambiar })}</p> : null}
      {leer ? <p>{t('db.public.read', { tables: leer })}</p> : null}
      {ninguna ? <p>{t('db.public.closed')}</p> : null}
      <p>{t('db.public.more')}</p>
      <p>{t('db.public.key')}</p>
    </>
  );
}

/**
 * Abrir la API a Internet, o volver a cerrarla. Se dice ANTES qué queda a la vista, y
 * con los nombres de las tablas: un `GRANT … TO web_anon` de hace meses no se recuerda.
 * Mientras esté abierta, se sigue diciendo.
 */
function AccesoDesdeInternet({
  service,
  tables,
  t,
}: {
  service: ManagedService;
  tables: DbTable[] | undefined;
  t: T;
}) {
  const toast = useToast();
  const [preguntando, setPreguntando] = useState(false);
  const [busy, setBusy] = useState(false);

  async function cambiar(abrir: boolean) {
    setBusy(true);
    try {
      const res = await postBff<{ ok: boolean; live: boolean }>('/api/services/update', {
        service: service.id,
        config: { public_rest: String(abrir) },
      });
      notifyDemoIfNeeded(t, toast, res.live);
      setPreguntando(false);
      // La dirección cambia, y la pone el aprovisionamiento: la página espera a que acabe.
      if (res.live) window.location.reload();
    } catch (err) {
      toast.notify({
        tone: 'danger',
        title: t('db.public.fail'),
        description: motivoDelFallo(t, err),
      });
    } finally {
      setBusy(false);
    }
  }

  if (service.publicRest) {
    return (
      <InlineHelp tone="warning" title={t('db.public.on')}>
        <LoQueQuedaAbierto tables={tables} t={t} />
        <div class="mt-3">
          <Button variant="secondary" size="sm" loading={busy} onClick={() => void cambiar(false)}>
            {t('db.public.close')}
          </Button>
        </div>
      </InlineHelp>
    );
  }
  return (
    <div>
      <Button variant="secondary" size="sm" onClick={() => setPreguntando(true)}>
        {t('db.public.open')}
      </Button>
      <ConfirmDialog
        open={preguntando}
        onClose={() => (busy ? undefined : setPreguntando(false))}
        onConfirm={() => void cambiar(true)}
        title={t('db.public.open')}
        confirmLabel={t('db.public.open')}
        tone="danger"
        busy={busy}
      >
        <div class="flex flex-col gap-3">
          <p>{t('db.public.warn')}</p>
          <LoQueQuedaAbierto tables={tables} t={t} />
        </div>
      </ConfirmDialog>
    </div>
  );
}

/** Los tipos TypeScript de las tablas, para llevárselos a la aplicación. */
function TiposCard({ project, tables, t }: { project: string; tables: DbTable[]; t: T }) {
  const toast = useToast();
  const tipos = tiposDelEsquema(tables);

  async function copiar() {
    const ok = await copiarAlPortapapeles(tipos);
    toast.notify({
      tone: ok ? 'success' : 'danger',
      title: t(ok ? 'db.types.copied' : 'common.error'),
    });
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t('db.types.title')}</CardTitle>
        <div class="flex gap-2">
          <Button variant="secondary" size="sm" onClick={() => void copiar()}>
            {t('copy.copy')}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => descargarTexto(`${project}.database.ts`, tipos)}
          >
            {t('logs.download')}
          </Button>
        </div>
      </CardHeader>
      <CardBody class="flex flex-col gap-3">
        <p class="text-text-muted text-sm">{t('db.types.desc')}</p>
        <pre
          // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- un cuadro con desplazamiento propio necesita el foco para recorrerse con las flechas
          tabIndex={0}
          role="region"
          aria-label={t('db.types.title')}
          class="sytue-focus-ring-inset max-h-80 overflow-auto rounded-md bg-[var(--sytue-neutral-950)] p-3 font-mono text-sm leading-relaxed text-white/90"
        >
          <code>{tipos}</code>
        </pre>
      </CardBody>
    </Card>
  );
}

/**
 * La cadena de conexión, enmascarada hasta que se pide verla.
 *
 * Antes solo existía la máscara, y la contraseña únicamente dentro del clúster:
 * la base del cliente no se podía abrir con `psql`, ni con un cliente gráfico, ni
 * volcar con `pg_dump`. Son SUS datos, así que puede verlos; lo que se controla
 * es quién (admin/owner, solo humanos) y con qué rastro (queda en la auditoría).
 *
 * Se pide al pulsar y no al cargar la pantalla: así la contraseña no viaja —ni
 * acaba en una captura— cada vez que alguien entra a mirar sus tablas.
 */
function ConnectionString({ project, masked, t }: { project: string; masked: string; t: T }) {
  const toast = useToast();
  const [dsn, setDsn] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function reveal() {
    setBusy(true);
    try {
      const res = await fetch(`/api/db/credentials?project=${encodeURIComponent(project)}`);
      if (!res.ok) throw new Error(`bff_${res.status}`);
      const data = (await res.json()) as { connection_string: string };
      setDsn(data.connection_string);
    } catch (err) {
      const status = /bff_(\d+)/.exec(err instanceof Error ? err.message : '')?.[1];
      toast.notify({
        tone: 'danger',
        title: status === '403' ? t('db.api.reveal.forbidden') : t('db.api.reveal.fail'),
      });
    } finally {
      setBusy(false);
    }
  }

  // Revelada: es un valor real, así que se copia como cualquier otro campo (y ya
  // no se ofrece «gestionar en Secretos», que aquí no viene a cuento).
  if (dsn) {
    return <CopyField labelWidth="stacked" label={t('db.api.connectionString')} value={dsn} />;
  }
  return (
    <CopyField
      labelWidth="stacked"
      label={t('db.api.connectionString')}
      value={masked}
      secret
      action={
        <Button
          variant="secondary"
          size="sm"
          class="shrink-0"
          loading={busy}
          onClick={() => void reveal()}
        >
          {t('db.api.reveal')}
        </Button>
      }
    />
  );
}
