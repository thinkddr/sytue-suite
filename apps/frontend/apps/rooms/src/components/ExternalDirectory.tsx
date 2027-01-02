/* SPDX-License-Identifier: Apache-2.0 */
import { ServiceMark } from './ServiceMark.js';
import { useEffect, useRef, useState } from 'preact/hooks';
import { contiene } from '@sytue/i18n';
import { useT as useCommonT } from '@sytue/i18n/preact';
import type {
  ExternalChannelSelection,
  ExternalContact,
  ExternalChatChannel,
} from '@sytue/api-clients';
import {
  Avatar,
  Badge,
  Checkbox,
  EmptyState,
  Icon,
  Button,
  Input,
  Spinner,
  InlineHelp,
} from '@sytue/ui';
import { externalConversations as api } from '../client/externalConversations.js';
import type { T } from '../i18n/index.js';

/** Keyed by account. Opening a directory is the only action that reads it. */
export function ExternalDirectory({
  instance,
  t,
  onOpen,
  onAuthorize,
  invitation,
}: {
  instance: string;
  t: T;
  onOpen?: (channel: ExternalChatChannel) => void;
  invitation?: string;
  onAuthorize?: () => void;
}) {
  const common = useCommonT();
  const [open, setOpen] = useState(false);
  const [items, setItems] = useState<ExternalContact[]>([]);
  const [query, setQuery] = useState('');
  const [cursor, setCursor] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  const life = useRef(new AbortController());
  useEffect(() => () => life.current.abort(), []);
  async function load(next = '') {
    if (busy) return;
    setBusy(true);
    setError(false);
    try {
      const page = await api.contacts(instance, next, life.current.signal);
      if (life.current.signal.aborted) return;
      setItems((prev) => [
        ...new Map([...(next ? prev : []), ...page.items].map((x) => [x.id, x])).values(),
      ]);
      setCursor(page.next_cursor ?? '');
    } catch {
      if (!life.current.signal.aborted) setError(true);
    } finally {
      if (!life.current.signal.aborted) setBusy(false);
    }
  }
  async function start(contact: ExternalContact) {
    if (!onOpen || busy) return;
    setBusy(true);
    setError(false);
    try {
      const channel = await api.direct(instance, contact.id);
      if (!life.current.signal.aborted) onOpen({ ...channel, name: contact.name });
    } catch {
      if (!life.current.signal.aborted) setError(true);
    } finally {
      if (!life.current.signal.aborted) setBusy(false);
    }
  }
  const filtered = items.filter((c) => !query || contiene(c.name + ' ' + (c.email ?? ''), query));
  const row =
    'sytue-focus-ring hover:bg-bg-subtle flex min-h-11 w-full items-center gap-3 rounded-md px-2 py-1.5 text-left';
  return (
    <section class="space-y-2">
      <Button
        size="sm"
        variant="secondary"
        disabled={busy}
        aria-expanded={open}
        onClick={() => {
          setOpen(!open);
          if (!open && !items.length) void load();
        }}
      >
        <Icon name="users" size={16} /> {common('dataflow.item.contacts')}
      </Button>
      {open && (
        <div class="border-border-subtle rounded-lg border p-2">
          <Input
            type="search"
            aria-label={common('dataflow.item.contacts')}
            placeholder={t('dm.searchPlaceholder')}
            value={query}
            onInput={(e) => setQuery(e.currentTarget.value)}
          />
          <ul class="mt-1 max-h-[30dvh] overflow-y-auto" aria-busy={busy}>
            {filtered.map((c) => {
              const label = (
                <>
                  <Avatar name={c.name} size="sm" />
                  <span class="min-w-0 flex-1">
                    <span class="text-text block truncate text-sm font-medium">{c.name}</span>
                    {c.email && c.email !== c.name && (
                      <span class="sytue-meta block truncate">{c.email}</span>
                    )}
                  </span>
                </>
              );
              return (
                <li key={c.id}>
                  {onOpen ? (
                    <button type="button" class={row} disabled={busy} onClick={() => void start(c)}>
                      {label}
                      <span class="text-primary-text text-xs">{t('external.open')}</span>
                    </button>
                  ) : c.email ? (
                    <a
                      class={row}
                      href={
                        'mailto:' +
                        encodeURIComponent(c.email) +
                        '?body=' +
                        encodeURIComponent(invitation ?? '')
                      }
                    >
                      {label}
                      <span class="text-primary-text text-xs">
                        {t(invitation ? 'meetings.invite' : 'meetings.share.email')}
                      </span>
                    </a>
                  ) : (
                    <span class={row}>{label}</span>
                  )}
                </li>
              );
            })}
          </ul>
          {busy ? (
            <Spinner />
          ) : error ? (
            <div role="alert">
              <InlineHelp tone="warning">{t('appConnection.failed')}</InlineHelp>
              <Button size="sm" variant="ghost" onClick={() => void load(cursor)}>
                {t('action.retry')}
              </Button>
              {onAuthorize && (
                <Button size="sm" variant="secondary" onClick={onAuthorize}>
                  {t('appConnection.authorize')}
                </Button>
              )}
            </div>
          ) : (
            <>
              {!filtered.length && (
                <div role="status">
                  <EmptyState compact title={t('search.noResults')} />
                </div>
              )}
              {cursor && (
                <Button size="sm" variant="ghost" onClick={() => void load(cursor)}>
                  {t('action.loadMore')}
                </Button>
              )}
            </>
          )}
        </div>
      )}
    </section>
  );
}

// In all mode, IDs are exclusions. This keeps future pages and new channels
// selected without enumerating the workspace or requesting any history.
export function ChannelList({
  service,
  instance,
  t,
  channels,
  initial,
  busy,
  onOpen,
  onSave,
  more,
}: {
  service: string;
  instance: string;
  t: T;
  channels: ExternalChatChannel[];
  initial: ExternalChannelSelection;
  busy: boolean;
  onSave: (item: ExternalChannelSelection) => void;
  onOpen: (item: ExternalChatChannel) => void;
  more: (() => void) | undefined;
}) {
  const [saved, setSaved] = useState(initial);
  const [draft, setDraft] = useState<ExternalChannelSelection | null>(null);
  const [query, setQuery] = useState('');
  const [saving, setSaving] = useState(false);
  const [failed, setFailed] = useState(false);
  const mode = draft ?? saved;
  const ids = new Set(mode.ids);
  const includes = (id: string) => mode.all !== ids.has(id);
  const all = mode.all && !ids.size;
  const shown = channels.filter(
    (item) => (draft || includes(item.id)) && (!query || contiene(item.name, query)),
  );
  const count = channels.filter((item) => includes(item.id)).length;
  function toggle(id: string) {
    if (ids.has(id)) ids.delete(id);
    else ids.add(id);
    setDraft({ all: mode.all, ids: [...ids] });
  }
  async function save() {
    if (!draft || saving) return;
    setSaving(true);
    setFailed(false);
    try {
      const result = await api.saveChannels(instance, draft);
      setSaved(result);
      onSave(result);
      setDraft(null);
      setQuery('');
    } catch {
      setFailed(true);
    } finally {
      setSaving(false);
    }
  }
  return (
    <section class="space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="text-text text-sm font-semibold" aria-live="polite">
          {all
            ? t('external.allChannels')
            : t('select.count', { count: mode.all ? count : ids.size })}
        </div>
        {draft ? (
          <div class="flex items-center gap-1">
            <Button
              size="sm"
              variant="ghost"
              disabled={saving}
              onClick={() => {
                setDraft(null);
                setFailed(false);
              }}
            >
              {t('action.cancel')}
            </Button>
            <Button
              size="sm"
              variant="primary"
              loading={saving}
              disabled={busy || saving || (!mode.all && !ids.size)}
              onClick={() => void save()}
            >
              {t('action.save')}
            </Button>
          </div>
        ) : (
          <Button size="sm" variant="ghost" disabled={busy} onClick={() => setDraft(saved)}>
            {t('action.edit')}
          </Button>
        )}
      </div>
      <Input
        type="search"
        aria-label={t('browse.searchPlaceholder')}
        placeholder={t('browse.searchPlaceholder')}
        value={query}
        onInput={(e) => setQuery(e.currentTarget.value)}
      />
      {failed && (
        <div role="alert">
          <InlineHelp tone="danger">{t('appConnection.failed')}</InlineHelp>
        </div>
      )}
      <div class="border-border overflow-hidden rounded-xl border">
        {draft && (
          <label class="bg-bg-subtle flex min-h-11 cursor-pointer items-center gap-3 px-3 py-2 text-sm font-semibold">
            <Checkbox
              checked={all}
              disabled={saving}
              indeterminate={ids.size > 0}
              onChange={() => setDraft({ all: !all, ids: [] })}
            />
            {t('external.allChannels')}
          </label>
        )}
        <ul
          class="divide-border max-h-[34dvh] divide-y overflow-y-auto overscroll-contain"
          aria-busy={busy}
        >
          {([false, true] as const).map((direct) => {
            const group = shown
              .filter((item) => (item.kind === 'direct') === direct)
              .sort((a, b) => a.name.localeCompare(b.name));
            if (!group.length) return null;
            return (
              <li key={String(direct)}>
                <h4 class="bg-bg-subtle text-text-muted sticky top-0 px-3 py-1.5 text-xs font-semibold">
                  {t(direct ? 'sidebar.directMessages' : 'sidebar.channels')}
                </h4>
                <ul class="divide-border divide-y">
                  {group.map((item) => {
                    const name = (
                      <>
                        <ServiceMark name={service} size={22} />
                        <span class="min-w-0 flex-1 truncate text-sm font-medium">
                          {!direct && (
                            <span class="text-text-muted" aria-hidden="true">
                              #{' '}
                            </span>
                          )}
                          {item.name}
                        </span>
                      </>
                    );
                    const row =
                      'hover:bg-bg-subtle text-text flex min-h-11 w-full cursor-pointer items-center gap-3 px-3 py-2 text-left';
                    return (
                      <li key={item.id}>
                        {draft ? (
                          <label class={row}>
                            <Checkbox
                              checked={includes(item.id)}
                              disabled={saving}
                              onChange={() => toggle(item.id)}
                            />
                            {name}
                          </label>
                        ) : (
                          <button
                            class={'sytue-focus-ring-inset ' + row}
                            type="button"
                            disabled={busy}
                            onClick={() => onOpen(item)}
                          >
                            {name}
                            <Icon name="chevronRight" size={16} class="text-text-muted shrink-0" />
                          </button>
                        )}
                      </li>
                    );
                  })}
                </ul>
              </li>
            );
          })}
        </ul>
        {!shown.length && !busy && (
          <div role="status">
            <EmptyState compact title={t(query ? 'search.noResults' : 'sidebar.noChannelsYet')} />
          </div>
        )}
        {more && (
          <Button variant="ghost" disabled={busy || saving} onClick={more}>
            {t('action.loadMore')}
          </Button>
        )}
      </div>
    </section>
  );
}

export function ServiceHeading({
  name,
  detail,
  connected,
  review = false,
  t,
}: {
  name: string;
  detail: string;
  connected: boolean;
  review?: boolean;
  t: T;
}) {
  return (
    <div class="bg-bg-subtle flex items-start gap-3 rounded-xl p-4">
      <ServiceMark name={name} size={44} decorative />
      <div class="min-w-0 flex-1 space-y-1">
        <div class="flex flex-wrap items-center gap-2">
          <h3 class="text-text text-base font-semibold">{name}</h3>
          {connected && (
            <Badge tone={review ? 'warning' : 'neutral'}>
              {review ? t('appConnection.review') : t('external.linked')}
            </Badge>
          )}
        </div>
        <p class="text-text-muted text-sm leading-relaxed">{detail}</p>
      </div>
    </div>
  );
}
