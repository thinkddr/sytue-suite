/**
 * RoomsPanel — administración de los canales de Sytue Rooms de la organización.
 *
 * QUÉ RESUELVE. Rooms era el único producto de la suite sin administración: lo
 * que uno ve son los canales públicos y aquellos de los que es miembro, así que
 * un canal privado archivado por error no lo podía deshacer nadie de fuera, y no
 * había forma de responder «cuántos canales hay» sin abrir la base de datos.
 *
 * Los MENSAJES DIRECTOS no salen aquí, y no es un olvido: enseñarían con quién
 * habla cada cual —y cuándo— sin abrir un solo mensaje. Lo que un litigio
 * necesita se pide por Cumplimiento, con su retención legal y su traza de acceso.
 *
 * Y lo único que se puede cambiar es archivar/restaurar. El nombre, el tema y el
 * propósito los lleva el equipo dueño del canal, que es quien sabe de qué va.
 */
import { useMemo, useState } from 'preact/hooks';
import {
  Badge,
  Button,
  Card,
  CardBody,
  EmptyState,
  Icon,
  Input,
  SectionHeader,
  Switch,
  Table,
  ToastProvider,
  useToast,
  Stat,
} from '@sytue/ui';
import { useSesionCaida } from '@sytue/shell';
import type { Locale } from '@sytue/i18n';
import { useT, type T } from '../i18n/index.js';
import type { AdminChannel, RoomsStats } from '../lib/rooms.js';
import { formatWhen } from '../lib/format.js';
import { contiene } from '@sytue/i18n';

interface Props {
  locale: Locale;
  channels: AdminChannel[];
  stats: RoomsStats | null;
  /** Motivo por el que no hay datos: 403 sin rol, 502 si Rooms no contesta. */
  problema?: number | undefined;
}

function Inner({ channels, stats, problema, locale, t }: Props & { t: T }) {
  const toast = useToast();
  const [items, setItems] = useState(channels);
  const [verArchivados, setVerArchivados] = useState(false);
  const [filtro, setFiltro] = useState('');
  const [guardando, setGuardando] = useState<string | null>(null);
  // Con la sesión caída, archivar no es «No se pudo»: es volver a entrar. Aquí no hay
  // nada escrito, así que en esta misma pestaña (useSesionCaida).
  const sesion = useSesionCaida({ locale, enOtraPestana: false });

  // El filtro mira nombre, slug y equipo: quien busca «ventas» no sabe si es el
  // nombre del canal o el del equipo, y probar las dos cosas es trabajo suyo.
  const visibles = useMemo(() => {
    const q = filtro.trim().toLowerCase();
    return items.filter((c) => {
      if (!verArchivados && c.archived) return false;
      if (!q) return true;
      return contiene(c.name, q) || contiene(c.slug, q) || contiene(c.team_name, q);
    });
  }, [items, filtro, verArchivados]);

  if (problema !== undefined) {
    return (
      <div class="p-4">
        <Card>
          <CardBody>
            <EmptyState
              title={t(problema === 403 ? 'rooms.error.forbidden' : 'rooms.error.unavailable')}
              description={t(
                problema === 403 ? 'rooms.error.forbiddenBody' : 'rooms.error.unavailableBody',
              )}
            />
          </CardBody>
        </Card>
      </div>
    );
  }

  async function alternarArchivado(c: AdminChannel) {
    setGuardando(c.id);
    const res = await sesion.mandar('/api/admin/rooms-channels', {
      method: 'PATCH',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ id: c.id, archived: !c.archived }),
    });
    setGuardando(null);
    if (!res) return;
    if (!res.ok) {
      toast.notify({ title: t('rooms.toast.failed'), tone: 'danger' });
      return;
    }
    // Se actualiza en memoria en vez de recargar: la lista puede ser larga y
    // volver a pedirla mueve el scroll justo después de tocar una fila.
    setItems((prev) => prev.map((x) => (x.id === c.id ? { ...x, archived: !c.archived } : x)));
    toast.notify({
      title: t(c.archived ? 'rooms.toast.restored' : 'rooms.toast.archived'),
      tone: 'success',
    });
  }

  // La pantalla se arma como sus hermanas (Organizaciones, Personas, Grupos):
  // cabecera de página a sangre, barra de filtros y contenido con su aire. Antes
  // no tenía ninguno de los tres —las cifras y la tarjeta iban pegadas al canto
  // del área de trabajo— y la cabecera vivía DENTRO de la tarjeta, 16 px hacia
  // dentro y con el filete cortado: el patrón que design.md §4 ya señalaba en Cloud.
  return (
    <div>
      <SectionHeader
        level={1}
        title={t('rooms.channels.title')}
        subtitle={t('rooms.channels.subtitle')}
      />
      {sesion.aviso ? <div class="px-4 pt-3">{sesion.aviso}</div> : null}
      <div class="border-border bg-surface flex flex-wrap items-center gap-x-4 gap-y-2 border-b px-4 py-2.5">
        {/* El ancho va en el envoltorio: `Input` es `w-full` y un `max-w-*` en el
            mismo elemento depende del orden de la hoja. */}
        <div class="w-full sm:w-72">
          <Input
            type="search"
            value={filtro}
            placeholder={t('rooms.filter.placeholder')}
            aria-label={t('rooms.filter.placeholder')}
            leadingIcon={<Icon name="search" size={16} />}
            onInput={(e) => setFiltro((e.target as HTMLInputElement).value)}
          />
        </div>
        <Switch
          label={t('rooms.showArchived')}
          checked={verArchivados}
          onChange={() => setVerArchivados((v) => !v)}
        />
      </div>

      <div class="flex flex-col gap-4 p-4">
        {stats && (
          <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <Stat label={t('rooms.stat.channels')} value={stats.channels} />
            <Stat label={t('rooms.stat.private')} value={stats.private} />
            <Stat label={t('rooms.stat.archived')} value={stats.archived} />
            <Stat label={t('rooms.stat.teams')} value={stats.teams} />
          </div>
        )}

        {visibles.length === 0 ? (
          <Card>
            <CardBody>
              <EmptyState title={t('rooms.empty')} description={t('rooms.emptyBody')} />
            </CardBody>
          </Card>
        ) : (
          <Table<AdminChannel>
            rowKey={(c) => c.id}
            rows={visibles}
            caption={t('rooms.channels.title')}
            columns={[
              {
                key: 'name',
                header: t('rooms.col.channel'),
                cell: (c) => (
                  <div class="flex flex-col">
                    {/* Candado del catálogo y no el emoji: el emoji lo pinta cada
                        sistema con su dibujo y su color (amarillo en casi todos),
                        y era el único del cromo de la consola. Sin salto entre la
                        marca y el nombre: en un teléfono salía «#» en un renglón
                        y «general» en el siguiente. */}
                    <span class="inline-flex items-center gap-1 font-medium whitespace-nowrap">
                      {c.kind === 'private' ? (
                        <Icon name="lock" size={14} class="text-text-muted shrink-0" />
                      ) : (
                        <span class="text-text-muted" aria-hidden="true">
                          #
                        </span>
                      )}
                      {c.name}
                    </span>
                    <span class="text-text-muted text-xs">{c.team_name}</span>
                  </div>
                ),
              },
              {
                key: 'kind',
                header: t('rooms.col.kind'),
                cell: (c) => (
                  <Badge tone={c.kind === 'private' ? 'warning' : 'neutral'}>
                    {t(c.kind === 'private' ? 'rooms.kind.private' : 'rooms.kind.public')}
                  </Badge>
                ),
              },
              {
                key: 'members',
                header: t('rooms.col.members'),
                cell: (c) => <span class="tabular-nums">{c.members}</span>,
              },
              {
                key: 'activity',
                header: t('rooms.col.lastActivity'),
                cell: (c) => (
                  <span class="text-text-muted text-sm">
                    {formatWhen(locale, c.last_message_at)}
                  </span>
                ),
              },
              {
                key: 'state',
                header: t('rooms.col.state'),
                cell: (c) =>
                  c.archived ? (
                    <Badge tone="neutral">{t('rooms.state.archived')}</Badge>
                  ) : (
                    <Badge tone="success">{t('rooms.state.active')}</Badge>
                  ),
              },
              {
                key: 'actions',
                header: '',
                cell: (c) => (
                  <Button
                    variant="ghost"
                    disabled={guardando === c.id}
                    onClick={() => void alternarArchivado(c)}
                  >
                    {t(c.archived ? 'rooms.action.restore' : 'rooms.action.archive')}
                  </Button>
                ),
              },
            ]}
          />
        )}
      </div>
    </div>
  );
}

export default function RoomsPanel(props: Props) {
  const t = useT(props.locale);
  return (
    <ToastProvider>
      <Inner {...props} t={t} />
    </ToastProvider>
  );
}
