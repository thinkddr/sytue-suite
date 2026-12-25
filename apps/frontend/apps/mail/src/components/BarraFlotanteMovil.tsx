/**
 * BarraFlotanteMovil — barra flotante inferior de la lista en móvil (<768 px),
 * estilo modernized: píldora «No leídos [99+]» a la izquierda para alternar el
 * filtro de no leídos y botones circulares de búsqueda y redactar a la derecha.
 */
import type { JSX } from 'preact';
import { Icon, cx } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { formatoContadorNoLeidos } from './categorias.js';
import { Glyph } from './glyphs.js';

export interface BarraFlotanteMovilProps {
  locale: Locale;
  unreadCount: number;
  unreadActive: boolean;
  onToggleUnread: () => void;
  onSearch: () => void;
  onCompose: () => void;
}

export function BarraFlotanteMovil({
  locale,
  unreadCount,
  unreadActive,
  onToggleUnread,
  onSearch,
  onCompose,
}: BarraFlotanteMovilProps): JSX.Element {
  const t = useT(locale);
  const badge = formatoContadorNoLeidos(unreadCount);

  return (
    <div
      class="sytue-mail-modernized-dock pointer-events-none fixed inset-x-0 bottom-0 z-20 flex items-center justify-between gap-3 px-4 md:hidden"
      data-sytue-modernized-dock=""
    >
      <button
        type="button"
        aria-pressed={unreadActive}
        onClick={onToggleUnread}
        class={cx(
          'sytue-focus-ring pointer-events-auto inline-flex h-12 items-center gap-2.5 rounded-full pr-3 pl-4 text-[15px] font-medium transition-colors duration-150',
          unreadActive
            ? 'bg-primary text-on-primary border-primary border shadow-[var(--shadow-lg)]'
            : 'sytue-modernized-surface text-text',
        )}
      >
        <span>{t('filter.unread')}</span>
        {unreadCount > 0 ? (
          <span
            class={cx(
              'inline-flex h-7 min-w-[2.25rem] items-center justify-center rounded-full px-2.5 text-[13px] leading-none font-semibold tabular-nums',
              unreadActive ? 'bg-on-primary/20 text-on-primary' : 'bg-primary text-on-primary',
            )}
          >
            <span aria-hidden="true">{badge}</span>
            <span class="sr-only">{t('list.unreadCount', { count: unreadCount })}</span>
          </span>
        ) : null}
      </button>

      <div class="pointer-events-auto flex items-center gap-2.5">
        <button
          type="button"
          aria-label={t('list.openSearch')}
          title={t('list.openSearch')}
          onClick={onSearch}
          class="sytue-modernized-surface sytue-focus-ring text-text inline-flex h-12 w-12 items-center justify-center rounded-full transition-colors duration-150 active:scale-95"
        >
          <Icon name="search" size={20} />
        </button>
        <button
          type="button"
          aria-label={t('nav.compose')}
          title={t('nav.compose')}
          onClick={onCompose}
          class="sytue-modernized-surface sytue-focus-ring text-text inline-flex h-12 w-12 items-center justify-center rounded-full transition-colors duration-150 active:scale-95"
        >
          <Glyph name="compose" size={20} />
        </button>
      </div>
    </div>
  );
}
