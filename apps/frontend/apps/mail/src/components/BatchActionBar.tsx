/**
 * BatchActionBar — barra de acciones en lote para la multiselección de la lista
 * (patrón Gmail). Sobria: iconos densos, sin relleno de color,
 * con etiquetas accesibles. Anuncia el conteo por aria-live (no roba foco). Las
 * acciones (leído/no leído, archivar, papelera, spam, etiquetar) operan sobre TODA
 * la selección en una sola llamada en lote del backend (id = ANY). docs/design-system §3.17.
 */
import type { JSX } from 'preact';
import {
  Button,
  Dropdown,
  FlechasTira,
  mascaraScrollX,
  Icon,
  Toolbar,
  cx,
  useScrollRestante,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import type { Label, Mailbox } from '../client/mailApi.js';
import { Glyph } from './glyphs.js';
import { MenuDeCarpetas, MenuDeEtiquetas, type EstadoDeEtiqueta } from './MenusDeDestino.js';

/** El selector del menú de la barra que abre un atajo con algo marcado («v» o «l»). */
export const disparadorDelLote = (tecla: 'v' | 'l'): string =>
  `[data-atajo-lote="${tecla === 'v' ? 'mover' : 'etiquetar'}"]`;

interface Props {
  /** Idioma ya negociado en el servidor; llega por props desde la isla raíz. */
  locale: Locale;
  count: number;
  onRead: () => void;
  onUnread: () => void;
  /** Destaca todas o, si ya lo están todas (`destacadas`), les quita el destacado. */
  onStar: () => void;
  destacadas: boolean;
  /** null oculta la acción (no hay carpeta destino o ya estamos en ella). */
  onArchive: (() => void) | null;
  onTrash: (() => void) | null;
  onSpam: (() => void) | null;
  /** Borrado definitivo (solo en papelera/spam): pide confirmación al padre. */
  onPurge: (() => void) | null;
  onClear: () => void;
  /** Las carpetas a las que puede ir la selección; sin ninguna, no se ofrece mover. */
  destinos: readonly Mailbox[];
  onMove: (carpeta: Mailbox) => void;
  labels: Label[];
  estadoDeEtiqueta: (labelId: string) => EstadoDeEtiqueta;
  /** Pone la etiqueta en toda la selección, o la quita. */
  onLabel: (labelId: string, poner: boolean) => void;
  /** Un ZIP con los originales; null si de aquí no se pueden pedir. */
  onDownload: (() => void) | null;
  /** Por cuál va esa descarga: mientras dura, el aspa la cancela. */
  descarga: { hechos: number; total: number } | null;
}

/** Botón de acción de la barra: icon-only, denso, con etiqueta accesible. */
function BarAction({
  label,
  onAct,
  children,
}: {
  label: string;
  onAct: () => void;
  children: JSX.Element;
}): JSX.Element {
  return (
    <Button
      size="sm"
      variant="ghost"
      iconOnly
      aria-label={label}
      title={label}
      leadingIcon={children}
      onClick={onAct}
    />
  );
}

export function BatchActionBar({
  locale,
  count,
  onRead,
  onUnread,
  onStar,
  destacadas,
  onArchive,
  onTrash,
  onSpam,
  onPurge,
  onClear,
  destinos,
  onMove,
  labels,
  estadoDeEtiqueta,
  onLabel,
  onDownload,
  descarga,
}: Props): JSX.Element {
  const t = useT(locale);
  // NUNCA envuelve y nada se encoge: con nueve acciones y el recuento, en un
  // teléfono la fila entera se desplaza de lado (ver scrollX.ts) — sin scroll,
  // el botón que no cabía simplemente desaparecía.
  const barra = useScrollRestante<HTMLDivElement>();
  return (
    <div class="relative flex min-w-0 flex-1">
      <Toolbar
        aria-label={t('batch.toolbar')}
        ref={barra.ref}
        data-scroll-x
        class={cx(
          'flex min-w-0 flex-1 items-center gap-0.5 overflow-x-auto [&>*]:shrink-0',
          mascaraScrollX(barra.antes, barra.queda),
        )}
      >
        <span class="text-text mr-1 text-sm font-medium tabular-nums" aria-live="polite">
          {descarga
            ? t('batch.downloading', { done: descarga.hechos, total: descarga.total })
            : t('batch.selected', { count })}
        </span>
        <span class="bg-border mx-1 h-5 w-px shrink-0" aria-hidden="true" />
        <BarAction label={t('action.markRead')} onAct={onRead}>
          <Glyph name="read" />
        </BarAction>
        <BarAction label={t('action.markUnread')} onAct={onUnread}>
          <Glyph name="unread" />
        </BarAction>
        <BarAction label={t(destacadas ? 'action.unstar' : 'action.star')} onAct={onStar}>
          <Glyph name="star" filled={destacadas} />
        </BarAction>
        {onArchive ? (
          <BarAction label={t('action.archive')} onAct={onArchive}>
            <Glyph name="archive" />
          </BarAction>
        ) : null}
        {onTrash ? (
          <BarAction label={t('action.trash')} onAct={onTrash}>
            <Glyph name="trash" />
          </BarAction>
        ) : null}
        {onSpam ? (
          <BarAction label={t('action.spam')} onAct={onSpam}>
            <Glyph name="spam" />
          </BarAction>
        ) : null}
        {/* En la papelera «mover a la papelera» no significa nada: lo que hace
          falta ahí es sacarlo de en medio de verdad, que además es lo único que
          devuelve espacio. La confirmación la pide el padre. */}
        {onPurge ? (
          <BarAction label={t('action.purge')} onAct={onPurge}>
            <Glyph name="trash" />
          </BarAction>
        ) : null}
        {destinos.length > 0 ? (
          <Dropdown
            cierraAlElegir
            label={t('batch.moveSelection')}
            align="end"
            trigger={(p) => (
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                aria-label={t('batch.moveSelection')}
                title={t('batch.moveSelection')}
                leadingIcon={<Glyph name="folder" />}
                data-atajo-lote="mover"
                {...p}
              />
            )}
          >
            {(cerrar) => (
              <MenuDeCarpetas
                t={t}
                carpetas={destinos}
                onElegir={(carpeta) => {
                  cerrar();
                  onMove(carpeta);
                }}
              />
            )}
          </Dropdown>
        ) : null}
        {labels.length > 0 ? (
          <Dropdown
            label={t('batch.labelSelection')}
            align="end"
            trigger={(p) => (
              <Button
                size="sm"
                variant="ghost"
                iconOnly
                aria-label={t('batch.labelSelection')}
                title={t('action.label')}
                leadingIcon={<Glyph name="tag" />}
                data-atajo-lote="etiquetar"
                {...p}
              />
            )}
          >
            {(cerrar) => (
              <MenuDeEtiquetas
                t={t}
                etiquetas={labels}
                estado={estadoDeEtiqueta}
                onAlternar={(id, poner) => {
                  cerrar();
                  onLabel(id, poner);
                }}
              />
            )}
          </Dropdown>
        ) : null}
        {onDownload ? (
          <Button
            size="sm"
            variant="ghost"
            iconOnly
            aria-label={t('batch.download')}
            title={t('batch.download')}
            leadingIcon={<Glyph name="download" />}
            loading={descarga !== null}
            disabled={descarga !== null}
            onClick={onDownload}
          />
        ) : null}
        <span class="flex-1" />
        <Button
          size="sm"
          variant="ghost"
          iconOnly
          aria-label={t(descarga ? 'common.cancel' : 'batch.clear')}
          title={t(descarga ? 'common.cancel' : 'batch.clear')}
          leadingIcon={<Icon name="close" size={16} />}
          onClick={onClear}
        />
      </Toolbar>
      <FlechasTira tira={barra.ref} antes={barra.antes} queda={barra.queda} fondo="bg-bg-subtle" />
    </div>
  );
}
