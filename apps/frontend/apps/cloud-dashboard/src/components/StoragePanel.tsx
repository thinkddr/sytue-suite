/**
 * StoragePanel — Sytue Storage del proyecto (bucket real vía API).
 *
 * Listaba objetos y enseñaba las credenciales, y ahí se acababa: para subir un
 * fichero había que sacar un cliente S3 aparte, aunque el control-plane firma URLs
 * de subida y descarga desde la Ola E+F. Ahora se sube, se descarga y se borra
 * desde aquí.
 *
 * Y se recorre por carpetas. El control-plane lista un nivel cada vez, así que lo que hay
 * dentro de una carpeta no salía en ninguna parte: la fila era `img/`, sin más.
 *
 * Solo @sytue/ui. §14.
 */
import { useEffect, useState } from 'preact/hooks';
import {
  Card,
  CardBody,
  CardHeader,
  CardTitle,
  Button,
  Badge,
  Icon,
  Input,
  Modal,
  Table,
  SectionHeader,
  EmptyState,
  useAvisoAlSalir,
  useToast,
  useConfirm,
  formatBytes,
  enTandas,
  Migas,
  Spinner,
  CopyField,
} from '@sytue/ui';
import Isla from './Isla.js';
import type { TableColumn } from '@sytue/ui';
import { contiene, type Locale } from '@sytue/i18n';
import type { StorageView } from '../lib/cloud.js';
import { useT } from '../i18n/index.js';
import {
  BffError,
  codigoDelBff,
  motivoDelFallo,
  postBff,
  notifyDemoIfNeeded,
  demoDesc,
} from '../lib/bff-client.js';
import {
  carpetaDe,
  conHallados,
  conSubido,
  esCarpeta,
  nombreDe,
  ordenar,
  rutaDe,
  sinBorrado,
  type Niveles,
  type Objeto,
} from '../lib/explorador.js';
import DemoBanner from './DemoBanner.js';
import { AltaServicio, BajaServicio, EsperaServicio } from './ServicioUnico.js';
import type { ManagedService } from '../lib/types.js';

/** Mismo tope que el BFF (lib/cloud.ts MAX_UPLOAD_BYTES), para decirlo antes. */
const MAX_UPLOAD_BYTES = 25 * 1024 * 1024;

/** De dos en dos: cada fichero pasa entero por la memoria del BFF, y son hasta 25 MB. */
const SUBIDAS_A_LA_VEZ = 2;

/** Un fichero que no se subió. `repetible` si tiene sentido intentarlo otra vez tal cual. */
interface NoSubido {
  file: File;
  motivo: string;
  repetible: boolean;
}

interface Props {
  project: string;
  /** Lo que hay en el bucket; solo con el almacenamiento en marcha. */
  storage?: StorageView;
  /** El almacenamiento del proyecto, si lo tiene. */
  service?: ManagedService;
  live: boolean;
  /** Idioma ya negociado en el servidor (llega por props, nunca se detecta aquí). */
  locale: Locale;
  /** Error REAL del control-plane, si lo hubo: manda sobre `live` (Sourced.error). */
  error?: { status: number; code: string } | undefined;
}

export default function StoragePanel({ storage, service, ...props }: Props) {
  const t = useT(props.locale);
  const { project, error } = props;
  return (
    <Isla locale={props.locale}>
      <DemoBanner live={props.live} locale={props.locale} error={error} />
      <SectionHeader
        level={1}
        icon={<Icon name="bucket" size={20} />}
        title={t('nav.storage')}
        {...(storage?.bucket
          ? { subtitle: t('storage.subtitle', { bucket: storage.bucket, region: storage.region }) }
          : {})}
      />
      <div class="cloud-content">
        {storage ? (
          <Inner {...props} storage={storage} />
        ) : service && service.status !== 'running' ? (
          <EsperaServicio project={project} service={service} t={t} />
        ) : error ? null : (
          <AltaServicio project={project} kind="storage" t={t} />
        )}
        {service ? <BajaServicio service={service} kind="storage" t={t} /> : null}
      </div>
    </Isla>
  );
}

/** Lo que empieza así, hasta el tope del servidor. */
async function pedir(
  project: string,
  principio: string,
): Promise<{ objects: Objeto[]; truncated?: boolean }> {
  const res = await fetch(
    `/api/storage?project=${encodeURIComponent(project)}&prefix=${encodeURIComponent(principio)}`,
  );
  if (!res.ok) throw new BffError(res.status, codigoDelBff(await res.json().catch(() => null)));
  return (await res.json()) as { objects: Objeto[]; truncated?: boolean };
}

/** Código HTTP embebido por postBff en el mensaje del error (bff_<status>). */
function statusOf(e: unknown): number {
  const m = /bff_(\d+)/.exec(e instanceof Error ? e.message : String(e));
  return m ? Number(m[1]) : 0;
}

function Inner({
  project,
  storage,
  live,
  locale,
  error,
}: Omit<Props, 'storage' | 'service'> & { storage: StorageView }) {
  const t = useT(locale);
  const toast = useToast();
  const { confirmar, dialogo } = useConfirm();
  const [niveles, setNiveles] = useState<Niveles>(error ? {} : { '': storage.objects });
  /** Las carpetas de las que solo se ha traído el principio. */
  const [cortadas, setCortadas] = useState<readonly string[]>(storage.truncated ? [''] : []);
  /** La carpeta abierta, acabada en `/`; '' es la raíz. */
  const [carpeta, setCarpeta] = useState('');
  /** La que se está pidiendo. */
  const [abriendo, setAbriendo] = useState<string | null>(null);
  const [busca, setBusca] = useState('');
  const [prefix, setPrefix] = useState('');
  /** Cuántos van de cuántos, mientras se sube. */
  const [subida, setSubida] = useState<{ van: number; total: number } | null>(null);
  // Dejar la página a medias corta lo que está subiendo.
  useAvisoAlSalir(subida !== null);
  const [noSubidos, setNoSubidos] = useState<NoSubido[]>([]);
  const [encima, setEncima] = useState(false);
  const [pendingDelete, setPendingDelete] = useState<Objeto | null>(null);
  const [deleting, setDeleting] = useState(false);

  const objects = ordenar(niveles[carpeta] ?? [], carpeta);
  const visibles = busca.trim() ? objects.filter((o) => contiene(nombreDe(o.key), busca)) : objects;

  /** Lo que hay en una carpeta: lo ya visto, o lo que conteste el servidor. */
  async function nivelDe(
    destino: string,
  ): Promise<{ objects: readonly Objeto[]; truncated: boolean }> {
    const visto = niveles[destino];
    if (visto) return { objects: visto, truncated: cortadas.includes(destino) };
    const { objects: lista, truncated = false } = await pedir(project, destino);
    setNiveles((prev) => ({ ...prev, [destino]: lista }));
    if (truncated) setCortadas((prev) => [...prev, destino]);
    return { objects: lista, truncated };
  }

  // Lo que no cupo en la carpeta se encuentra escribiendo cómo empieza.
  const cortada = cortadas.includes(carpeta);
  const principio = cortada ? busca.trim() : '';
  useEffect(() => {
    if (!principio) return;
    let vigente = true;
    const espera = setTimeout(() => {
      pedir(project, carpeta + principio)
        .then(({ objects: lista }) => {
          if (vigente) setNiveles((prev) => conHallados(prev, carpeta, lista));
        })
        .catch(() => undefined); // se queda lo que ya se veía
    }, 300);
    return () => {
      vigente = false;
      clearTimeout(espera);
    };
  }, [project, carpeta, principio]);

  /** Las claves de `files` que ya están en el bucket. */
  async function yaEstan(files: File[]): Promise<Set<string>> {
    const { objects: lista, truncated } = await nivelDe(carpetaDe(destinoDe('x')));
    const hay = new Set(lista.map((o) => o.key));
    if (!truncated) return hay;
    const dudosas = files.map((f) => destinoDe(f.name)).filter((k) => !hay.has(k));
    const { fallidos, errores } = await enTandas(
      dudosas,
      async (key) => {
        if ((await pedir(project, key)).objects.some((o) => o.key === key)) hay.add(key);
      },
      SUBIDAS_A_LA_VEZ,
    );
    if (fallidos.length > 0) throw errores[0];
    return hay;
  }

  async function abrir(destino: string) {
    if (abriendo !== null) return;
    if (!niveles[destino]) {
      setAbriendo(destino);
      try {
        await nivelDe(destino);
      } catch (err) {
        // Se queda en la carpeta en la que estaba.
        toast.notify({
          tone: 'danger',
          title: t('demo.loadError', { error: motivoDelFallo(t, err) }),
        });
        return;
      } finally {
        setAbriendo(null);
      }
    }
    setCarpeta(destino);
    setBusca('');
  }

  /** Dónde va a caer un fichero: la carpeta abierta, más la que se haya escrito. */
  function destinoDe(nombre: string): string {
    const dentro = prefix.trim().replace(/^\/+|\/+$/g, '');
    return `${carpeta}${dentro ? `${dentro}/` : ''}${nombre}`;
  }

  async function subirUno(file: File): Promise<boolean> {
    const form = new FormData();
    form.set('project', project);
    form.set('file', file);
    const donde = carpetaDe(destinoDe(file.name));
    if (donde) form.set('prefix', donde);
    // FormData va con fetch directo: postBff serializa JSON, y aquí lo que
    // viaja es el fichero.
    const res = await fetch('/api/storage', { method: 'POST', body: form });
    if (!res.ok) throw new BffError(res.status, codigoDelBff(await res.json().catch(() => null)));
    const data = (await res.json()) as { live: boolean; key: string };
    // La fila se pinta con lo que sabemos ahora; el tamaño y la fecha exactos
    // los trae la recarga, y fingirlos aquí sería inventar el estado del bucket.
    setNiveles((prev) =>
      conSubido(prev, {
        key: data.key,
        size: formatBytes(locale, file.size),
        modified: t('storage.justNow'),
      }),
    );
    return data.live;
  }

  async function upload(files: File[]) {
    if (files.length === 0 || subida) return;
    // La carpeta escrita a mano puede no haberse abierto: se mira, porque sustituir sin
    // avisar es perder un fichero. Si no se puede mirar, no se sube.
    let hay = new Set<string>();
    if (live) {
      try {
        hay = await yaEstan(files);
      } catch (err) {
        const motivo = motivoDelFallo(t, err);
        setNoSubidos(files.map((file) => ({ file, motivo, repetible: true })));
        return;
      }
    }
    const pisa = files.filter((f) => hay.has(destinoDe(f.name)));
    // El bucket no guarda versiones: el que había se pierde.
    if (
      pisa.length > 0 &&
      !(await confirmar({
        mensaje: t('storage.replace.body', { names: pisa.map((f) => f.name).join(', ') }),
        confirmLabel: t('storage.replace.action'),
      }))
    ) {
      return;
    }
    const grandes = files.filter((f) => f.size > MAX_UPLOAD_BYTES);
    const caben = files.filter((f) => f.size <= MAX_UPLOAD_BYTES);
    setNoSubidos([]);
    setSubida({ van: 0, total: caben.length });
    let vivo = true;
    const { hechos, fallidos, errores } = await enTandas(
      caben,
      async (f) => {
        try {
          vivo = (await subirUno(f)) && vivo;
        } finally {
          setSubida((s) => (s ? { ...s, van: s.van + 1 } : s));
        }
      },
      SUBIDAS_A_LA_VEZ,
    );
    setSubida(null);
    setNoSubidos([
      ...grandes.map((file) => ({ file, motivo: t('storage.upload.limit'), repetible: false })),
      ...fallidos.map((file, i) => ({
        file,
        motivo:
          // Vacío, o una carpeta arrastrada entera, que el navegador da como fichero.
          file.size === 0
            ? t('storage.upload.empty')
            : statusOf(errores[i]) === 413
              ? t('storage.upload.limit')
              : motivoDelFallo(t, errores[i]),
        repetible: file.size > 0 && statusOf(errores[i]) !== 413,
      })),
    ]);
    if (hechos.length === 0) return;
    notifyDemoIfNeeded(t, toast, vivo);
    toast.notify({
      tone: 'success',
      title:
        hechos.length === 1
          ? t('storage.upload.done', { key: hechos[0]!.name })
          : t('storage.upload.doneMany', { count: hechos.length }),
      ...demoDesc(t, vivo),
    });
  }

  async function download(row: Objeto) {
    try {
      const res = await postBff<{ ok: boolean; live: boolean; url?: string }>('/api/storage', {
        project,
        key: row.key,
        download: true,
      });
      if (!res.url) {
        notifyDemoIfNeeded(t, toast, res.live);
        return;
      }
      // Enlace prefirmado (15 min): lo abre el navegador y el fichero va directo
      // del almacenamiento a su disco, sin pasar por el panel.
      window.open(res.url, '_blank', 'noopener');
    } catch {
      toast.notify({ tone: 'danger', title: t('storage.download.fail') });
    }
  }

  async function confirmDelete() {
    const target = pendingDelete;
    if (!target) return;
    setDeleting(true);
    try {
      const res = await postBff<{ ok: boolean; live: boolean }>('/api/storage', {
        project,
        key: target.key,
        delete: true,
      });
      setNiveles((prev) => sinBorrado(prev, target.key));
      setPendingDelete(null);
      notifyDemoIfNeeded(t, toast, res.live);
      toast.notify({
        tone: 'success',
        title: t('storage.delete.done', { key: target.key }),
        ...demoDesc(t, res.live),
      });
    } catch (err) {
      toast.notify({
        tone: 'danger',
        title: statusOf(err) === 403 ? t('storage.delete.forbidden') : t('storage.delete.fail'),
      });
    } finally {
      setDeleting(false);
    }
  }

  const columns: TableColumn<Objeto>[] = [
    {
      key: 'key',
      header: t('storage.col.object'),
      cell: (o) =>
        esCarpeta(o.key) ? (
          <Button
            variant="ghost"
            size="sm"
            class="font-mono"
            leadingIcon={<Icon name="bucket" size={16} />}
            loading={abriendo === o.key}
            aria-label={t('storage.open', { name: nombreDe(o.key) })}
            onClick={() => void abrir(o.key)}
          >
            {nombreDe(o.key)}
          </Button>
        ) : (
          <span class="block min-w-[9rem] font-mono text-sm break-all" title={o.key}>
            {nombreDe(o.key)}
          </span>
        ),
    },
    { key: 'size', header: t('storage.col.size'), align: 'end', cell: (o) => o.size },
    { key: 'modified', header: t('storage.col.modified'), cell: (o) => o.modified },
    {
      key: 'actions',
      header: t('storage.col.actions'),
      align: 'end',
      cell: (o) =>
        esCarpeta(o.key) ? null : (
          <span class="flex justify-end gap-1">
            <Button
              variant="ghost"
              class="text-sm"
              onClick={() => void download(o)}
              aria-label={t('storage.download.aria', { key: o.key })}
            >
              {t('storage.download')}
            </Button>
            <Button
              variant="danger-ghost"
              class="text-sm"
              disabled={deleting}
              onClick={() => setPendingDelete(o)}
              aria-label={t('storage.delete.aria', { key: o.key })}
            >
              {t('common.delete')}
            </Button>
          </span>
        ),
    },
  ];

  return (
    <>
      {storage.endpoint ? (
        <Card class="mb-4">
          <CardHeader>
            <CardTitle as="h2">{t('storage.access')}</CardTitle>
            <Badge tone="accent">{t('storage.injected')}</Badge>
          </CardHeader>
          <CardBody class="grid gap-4 sm:grid-cols-2">
            <CopyField
              labelWidth="stacked"
              label={t('storage.endpoint')}
              value={storage.endpoint}
            />
            {/* Las claves no salen por aquí: se copiaba «SCW1••••». Las recibe la app. */}
            <p class="text-text-muted text-sm">
              {t('apps.injects')}{' '}
              <code class="text-text font-mono break-words">
                S3_ENDPOINT, S3_REGION, S3_BUCKET, S3_ACCESS_KEY, S3_SECRET_KEY
              </code>
            </p>
          </CardBody>
        </Card>
      ) : null}

      {/* Soltar es un atajo del campo de abajo, que hace lo mismo con el teclado. */}
      <Card
        class={`mb-4 ${encima ? 'border-primary ring-primary/20 ring-2' : ''}`}
        onDragOver={(e: DragEvent) => {
          if (!e.dataTransfer?.types.includes('Files')) return;
          e.preventDefault();
          setEncima(true);
        }}
        onDragLeave={() => setEncima(false)}
        onDrop={(e: DragEvent) => {
          if (!e.dataTransfer?.types.includes('Files')) return;
          e.preventDefault();
          setEncima(false);
          void upload([...e.dataTransfer.files]);
        }}
      >
        <CardHeader>
          <CardTitle as="h2">{t('storage.upload.many')}</CardTitle>
        </CardHeader>
        <CardBody class="cloud-fila">
          <div class="w-56">
            <label for="storage-prefix" class="text-text mb-1 block text-sm font-semibold">
              {t('storage.upload.prefix')}
            </label>
            <Input
              id="storage-prefix"
              value={prefix}
              placeholder="assets/img"
              class="font-mono"
              onInput={(e) => setPrefix(e.currentTarget.value)}
            />
          </div>
          <div class="min-w-[15rem] flex-1">
            <label for="storage-file" class="text-text mb-1 block text-sm font-semibold">
              {t('storage.upload.file')}
            </label>
            {/* Input nativo: el navegador ya sabe elegir ficheros, y envolverlo
                  en un botón propio solo quita el teclado y el arrastrar-soltar
                  que trae de fábrica. */}
            <input
              id="storage-file"
              type="file"
              multiple
              disabled={subida !== null}
              class="text-text file:border-border file:bg-bg-subtle file:text-text hover:file:bg-bg-subtle block w-full text-sm file:mr-3 file:rounded-md file:border file:px-3 file:py-1.5 file:text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--sytue-focus-ring)]"
              onChange={(e) => {
                const files = [...(e.currentTarget.files ?? [])];
                // Se limpia el input para poder volver a elegir EL MISMO
                // fichero: sin esto, corregir y reintentar no dispara el evento.
                e.currentTarget.value = '';
                void upload(files);
              }}
            />
          </div>
          <p class="text-text-subtle w-full text-sm">{t('storage.upload.limit')}</p>
          <div class="w-full" aria-live="polite">
            {subida ? (
              <p class="text-text flex items-center gap-2 text-sm">
                <Spinner size={16} />
                {t('storage.upload.progress', { done: subida.van, total: subida.total })}
              </p>
            ) : null}
            {noSubidos.length > 0 ? (
              <div class="flex flex-col items-start gap-2">
                <p class="text-danger-text text-sm font-semibold">{t('storage.upload.failed')}</p>
                <ul class="text-sm">
                  {noSubidos.map((n, i) => (
                    <li key={`${n.file.name}-${i}`} class="text-text-muted">
                      <span class="text-text font-mono break-all">{n.file.name}</span> · {n.motivo}
                    </li>
                  ))}
                </ul>
                {noSubidos.some((n) => n.repetible) ? (
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() =>
                      void upload(noSubidos.filter((n) => n.repetible).map((n) => n.file))
                    }
                  >
                    {t('common.tryAgain')}
                  </Button>
                ) : null}
              </div>
            ) : null}
          </div>
        </CardBody>
      </Card>

      <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
        <Migas
          label={t('storage.path')}
          class="min-w-0 flex-1"
          migas={rutaDe(carpeta).map((c) => ({
            clave: c || '/',
            nombre: c ? nombreDe(c) : storage.bucket || t('nav.storage'),
            onIr: () => void abrir(c),
          }))}
        />
        {objects.length > 0 ? (
          <Input
            type="search"
            value={busca}
            class="w-full min-w-0 sm:w-64"
            leadingIcon={<Icon name="search" size={16} />}
            placeholder={t('storage.search')}
            aria-label={t('storage.search')}
            onInput={(e) => setBusca(e.currentTarget.value)}
          />
        ) : null}
      </div>
      {cortada ? (
        <p class="text-text-muted mb-3 text-sm" role="status">
          {t('storage.truncated', { count: niveles[carpeta]?.length ?? 0 })}
        </p>
      ) : null}
      {/* Sin el nivel —el servicio contestó un error, y arriba se dice— no hay «vacío» que
            enseñar: el bucket puede estar lleno. */}
      {!niveles[carpeta] ? null : objects.length === 0 ? (
        <Card>
          <CardBody class="p-0">
            <EmptyState
              icon="bucket"
              title={t(carpeta ? 'storage.folder.empty' : 'storage.empty.title')}
              {...(carpeta ? {} : { description: t('storage.empty.desc') })}
            />
          </CardBody>
        </Card>
      ) : (
        <Table
          columns={columns}
          rows={visibles}
          rowKey={(o) => o.key}
          caption={t('storage.caption')}
          emptyContent={t('storage.search.empty')}
        />
      )}
      {dialogo}

      <Modal
        open={pendingDelete !== null}
        onClose={() => setPendingDelete(null)}
        title={t('storage.delete.title')}
        size="sm"
        footer={
          <>
            <Button variant="ghost" onClick={() => setPendingDelete(null)} disabled={deleting}>
              {t('common.cancel')}
            </Button>
            <Button variant="danger" loading={deleting} onClick={() => void confirmDelete()}>
              {t('common.delete')}
            </Button>
          </>
        }
      >
        <p class="text-text-muted text-base">
          {t('storage.delete.body', { key: pendingDelete?.key ?? '' })}
        </p>
      </Modal>
    </>
  );
}
