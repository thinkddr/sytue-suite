/* SPDX-License-Identifier: Apache-2.0 */
import { externalAccess, externalAccountsFor } from '../lib/externalAccess.js';
import { ServiceMark } from './ServiceMark.js';
import type { JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  EXTERNAL_CHAT_PROVIDERS,
  HttpError,
  type ExternalChannelSelection,
  type ExternalChatAccount,
  type ExternalChatAccounts,
  type ExternalChatChannel,
  type ExternalChatMessage,
  type ExternalChatProvider,
  type ExternalMeetingAccount,
} from '@sytue/api-clients';
import { useT as useCommonT } from '@sytue/i18n/preact';
import {
  Badge,
  Button,
  ChoiceCard,
  ConfirmDialog,
  FieldGroup,
  Icon,
  InlineHelp,
  Modal,
  Spinner,
  Textarea,
  Wizard,
  type WizardStep,
  EmptyState,
} from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { ExternalDirectory, ChannelList, ServiceHeading } from './ExternalDirectory.js';
import { ZoomHelp } from './ZoomHelp.js';
import { MeetingLinkCard } from './LinkPreview.js';
import { invitaciones } from '../lib/enlacesExternos.js';
import {
  ExternalMeetings,
  videoProviders,
  videoName,
  type MeetingScope,
  type MeetingChannel,
} from './ExternalMeetings.js';
import { externalConversations as api } from '../client/externalConversations.js';

interface Conversation {
  account: ExternalChatAccount;
  channel: ExternalChatChannel;
}
const EMPTY: ExternalChatAccounts = { items: [], providers: [] };
function accountLabel(account: ExternalChatAccount, accounts: ExternalChatAccount[] = []): string {
  const name = [account.name || account.provider, account.workspace_name]
    .filter(Boolean)
    .join(' · ');
  const matches = accounts.filter(
    (item) =>
      item.provider === account.provider &&
      item.workspace_name === account.workspace_name &&
      item.name === account.name,
  );
  const position = matches.findIndex((item) => item.instance_id === account.instance_id);
  return matches.length > 1 && position >= 0 ? name + ' · ' + (position + 1) : name;
}
function mergeMessages(
  previous: ExternalChatMessage[],
  next: ExternalChatMessage[],
): ExternalChatMessage[] {
  const all = new Map(previous.map((message) => [message.id, message]));
  for (const message of next) all.set(message.id, message);
  return [...all.values()].sort(
    (a, b) => Date.parse(a.created_at) - Date.parse(b.created_at) || a.id.localeCompare(b.id),
  );
}

/** Personal external channels have their own reader; native E2E messages never enter it. */
export function ExternalConversations({
  requestedService,
  onClose,
  t,
  meetingChannels = [],
  activeChannelId,
  captureMeetingScope,
}: {
  requestedService?: ExternalChatProvider | undefined;
  onClose: () => void;
  t: T;
  meetingChannels?: MeetingChannel[];
  activeChannelId?: string | undefined;
  captureMeetingScope?: (() => MeetingScope) | undefined;
}): JSX.Element {
  const [data, setData] = useState<ExternalChatAccounts>(EMPTY);
  const [loading, setLoading] = useState(true);
  const [reload, setReload] = useState(0);
  const [checks, setChecks] = useState(new Map<string, boolean>());
  const [reloadChannels, setReloadChannels] = useState(0);
  const returnedAppliedRef = useRef(false);
  const [step, setStep] = useState(0);
  const [provider, setProvider] = useState<ExternalChatProvider>('slack');
  const [meetingProvider, setMeetingProvider] = useState<'' | ExternalMeetingAccount['provider']>(
    '',
  );
  const [instance, setInstance] = useState('');
  const [channels, setChannels] = useState<ExternalChatChannel[]>([]);
  const [cursor, setCursor] = useState('');
  const commonT = useCommonT();
  const [selection, setSelection] = useState<ExternalChannelSelection | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  const [conversation, setConversation] = useState<Conversation | null>(null);
  const [footer, setFooter] = useState<HTMLDivElement | null>(null);
  const [disconnecting, setDisconnecting] = useState<ExternalChatAccount | null>(null);
  const [returned] = useState(() =>
    requestedService
      ? new URLSearchParams({ 'connect-external': '1', service: requestedService })
      : new URLSearchParams(window.location.search),
  );
  const selected = data.items.find(
    (account) => account.instance_id === instance && account.provider === provider,
  );
  const awaitingReturnedAccount = Boolean(
    returned.get('instance') === instance &&
    !returned.get('oauth_error') &&
    selected &&
    !selected.connected,
  );
  const name = EXTERNAL_CHAT_PROVIDERS[provider].name;
  const available = data.providers.some((item) => item.provider === provider && item.available);
  const connectionEpochRef = useRef(0);
  const aliveRef = useRef(true);
  useEffect(
    () => () => {
      aliveRef.current = false;
      connectionEpochRef.current++;
    },
    [],
  );

  useEffect(() => {
    const url = new URL(window.location.href);
    if (url.searchParams.get('connect-external') !== '1') return;
    for (const key of ['connect-external', 'instance', 'oauth_error', 'meeting', 'service'])
      url.searchParams.delete(key);
    window.history.replaceState(
      window.history.state,
      '',
      `${url.pathname}${url.search}${url.hash}`,
    );
  }, []);
  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(false);
    void api
      .accounts(controller.signal)
      .then((result) => {
        setData(result);
        const account =
          !returnedAppliedRef.current &&
          result.items.find((item) => item.instance_id === returned.get('instance'));
        if (account) {
          setProvider(account.provider);
          setInstance(account.instance_id);
          setStep(account.connected ? 2 : 1);
        }
        if (
          !returnedAppliedRef.current &&
          !returned.has('instance') &&
          returned.get('connect-external') === '1'
        ) {
          const service = returned.get('service');
          if (returned.get('meeting') === '1') {
            const video = videoProviders.find((key) => key === service);
            if (
              video &&
              result.meetings?.some(
                (m) => m.provider === video && !m.disabled_by_org && (m.available || m.connected),
              )
            ) {
              setMeetingProvider(video);
              setStep(1);
            }
          } else {
            const source = result.providers.find((item) => item.provider === service);
            if (
              source &&
              !source.disabled_by_org &&
              (source.available ||
                result.items.some((a) => a.provider === source.provider && a.connected))
            ) {
              openChat(result, source.provider);
            }
          }
        }
        const meeting =
          !returnedAppliedRef.current &&
          result.meetings?.find((item) => item.instance_id === returned.get('instance'));
        if (meeting && (!account || returned.get('meeting') === '1')) {
          setMeetingProvider(meeting.provider);
          setStep(1);
        }
        if (!returnedAppliedRef.current && returned.get('oauth_error')) setError(true);
        if (
          !returned.get('instance') ||
          (account && account.connected) ||
          (meeting && meeting.connected) ||
          returned.get('oauth_error')
        )
          returnedAppliedRef.current = true;
      })
      .catch(() => {
        if (!controller.signal.aborted) setError(true);
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [reload, returned]);
  useEffect(() => {
    const epoch = ++connectionEpochRef.current;
    setChannels([]);
    setCursor('');
    setSelection(null);
    setBusy(false);
    if (!instance || !selected?.connected || step !== 2 || meetingProvider) return;
    const controller = new AbortController();
    setBusy(true);
    void api
      .channels(instance, '', controller.signal)
      .then((page) => {
        if (connectionEpochRef.current !== epoch) return;
        setChecks((prev) => new Map(prev).set(instance, true));
        setChannels(page.items);
        setCursor(page.next_cursor ?? '');
        setSelection(page.selection ?? { all: true, ids: [] });
      })
      .catch(() => {
        if (!controller.signal.aborted && connectionEpochRef.current === epoch)
          setChecks((prev) => new Map(prev).set(instance, false));
      })
      .finally(() => {
        if (!controller.signal.aborted && connectionEpochRef.current === epoch) setBusy(false);
      });
    return () => controller.abort();
  }, [instance, selected?.connected, reloadChannels, step, meetingProvider]);

  // The guide, a notification and the picker use the same account rules.
  // Opening a link is navigation only. OAuth always waits for a user action.
  function openChat(result: ExternalChatAccounts, key: ExternalChatProvider) {
    const choices = externalAccountsFor(result.items, key);
    const connected = choices.filter((item) => item.connected);
    const candidates = connected.length ? connected : choices;
    setMeetingProvider('');
    setProvider(key);
    setInstance(candidates.length === 1 ? candidates[0]!.instance_id : '');
    setStep(connected.length === 1 ? 2 : 1);
    setError(false);
  }

  async function connect(account?: ExternalChatAccount, purpose?: 'channels'): Promise<void> {
    setBusy(true);
    setError(false);
    try {
      const result = await api.connect(
        provider,
        account?.instance_id,
        'rooms',
        provider === 'zoom' ? 'chat' : purpose,
      );
      if (aliveRef.current) window.location.assign(result.authorize_url);
    } catch {
      setError(true);
      setBusy(false);
    }
  }
  async function moreChannels(): Promise<void> {
    const epoch = connectionEpochRef.current;
    setBusy(true);
    setError(false);
    try {
      const page = await api.channels(instance, cursor);
      if (epoch !== connectionEpochRef.current) return;
      setChannels((previous) => [
        ...new Map([...previous, ...page.items].map((item) => [item.id, item])).values(),
      ]);
      setCursor(page.next_cursor ?? '');
    } catch {
      if (epoch === connectionEpochRef.current) setError(true);
    } finally {
      if (epoch === connectionEpochRef.current) setBusy(false);
    }
  }
  const accounts = externalAccountsFor(data.items, provider);
  const needsChoice = !selected && accounts.length > 0;
  function service(
    label: string,
    status: ReturnType<typeof externalAccess>,
    available: boolean,
    choose: () => void,
  ) {
    return (
      <button
        key={label}
        type="button"
        class="sytue-focus-ring-inset hover:bg-bg-subtle flex min-h-14 w-full items-center gap-3 px-3 py-3 text-left transition-colors disabled:opacity-70"
        disabled={busy || !available}
        onClick={choose}
      >
        <ServiceMark name={label} size={36} decorative />
        <span class="min-w-0 flex-1">
          <span class="text-text block font-medium">{label}</span>
          {!available && (
            <span class="sytue-meta block">{t('external.unavailable', { provider: label })}</span>
          )}
        </span>
        {status && available && (
          <Badge
            tone={status === 'review' ? 'warning' : status === 'ready' ? 'success' : 'neutral'}
          >
            {status === 'review'
              ? t('appConnection.review')
              : status === 'ready'
                ? t('meet.connected')
                : t('external.linked')}
          </Badge>
        )}
        {available && <Icon name="chevronRight" class="text-text-muted shrink-0" size={16} />}
      </button>
    );
  }
  const choices = (
    <div class="space-y-5">
      <section class="space-y-2">
        <h3 class="text-text-muted px-1 text-sm font-semibold">{t('sidebar.directMessages')}</h3>
        <div class="divide-border border-border divide-y overflow-hidden rounded-xl border">
          {(Object.keys(EXTERNAL_CHAT_PROVIDERS) as ExternalChatProvider[]).map((key) => {
            const info = data.providers.find((p) => p.provider === key);
            const own = data.items.filter((a) => a.provider === key && a.connected);
            return service(
              EXTERNAL_CHAT_PROVIDERS[key].name,
              externalAccess(
                own.map((a) => a.instance_id),
                checks,
              ),
              Boolean(!info?.disabled_by_org && (info?.available || own.length)),
              () => openChat(data, key),
            );
          })}
        </div>
        <p class="sytue-meta px-1">{t('external.body')}</p>
      </section>
      {data.meetings?.length ? (
        <section class="space-y-2">
          <h3 class="text-text-muted px-1 text-sm font-semibold">{t('external.meet.title')}</h3>
          <div class="divide-border border-border divide-y overflow-hidden rounded-xl border">
            {videoProviders.map((key) => {
              const sources = data.meetings?.filter((m) => m.provider === key) ?? [];
              if (!sources.length) return null;
              return service(
                videoName(key),
                sources.some((s) => s.connected) ? 'linked' : null,
                sources.some((s) => !s.disabled_by_org && (s.available || s.connected)),
                () => {
                  setMeetingProvider(key);
                  setInstance('');
                  setStep(1);
                  setError(false);
                },
              );
            })}
          </div>
        </section>
      ) : null}
    </div>
  );
  const steps: WizardStep[] = [
    { id: 'provider', title: t('appConnection.choose'), content: choices },
    {
      id: 'account',
      title: t('appConnection.authorize'),

      content: (
        <div class="space-y-3">
          <ServiceHeading
            name={name}
            connected={Boolean(selected?.connected)}
            review={checks.get(instance) === false}
            detail={
              selected?.connected
                ? t('external.protection', { provider: name })
                : t('appConnection.authorizeBody', { provider: name })
            }
            t={t}
          />
          <div class="text-text-muted flex flex-wrap items-center gap-2 px-1 text-sm">
            <Icon name="users" size={16} />
            {commonT('dataflow.item.contacts')} · {t('sidebar.directMessages')} ·{' '}
            {t('sidebar.channels')}
            {provider === 'zoom' && <> · {t('external.meet.title')}</>}
          </div>
          {provider === 'zoom' && <ZoomHelp t={t} />}
          {accounts.length > 0 && (
            <fieldset class="space-y-2">
              <legend class="sr-only">{t('appConnection.authorize')}</legend>
              {accounts.map((account) => (
                <div key={account.instance_id} class="flex items-center gap-2">
                  <ChoiceCard
                    disabled={busy}
                    class="min-w-0 flex-1"
                    name="external-account"
                    title={
                      checks.get(account.instance_id) === false
                        ? accountLabel(account, accounts) + ' · ' + t('appConnection.review')
                        : accountLabel(account, accounts)
                    }
                    selected={account.instance_id === instance}
                    onSelect={() => setInstance(account.instance_id)}
                  />
                  <Button
                    variant="ghost"
                    size="xs"
                    disabled={busy}
                    onClick={() => setDisconnecting(account)}
                  >
                    {t('integrations.bridgeDisconnect')}
                  </Button>
                </div>
              ))}
            </fieldset>
          )}
          {accounts.length > 0 && (
            <Button
              variant="secondary"
              disabled={busy || !available}
              onClick={() => void connect()}
            >
              {t('external.addAccount')}
            </Button>
          )}
          {!available ? (
            <InlineHelp>{t('external.unavailable', { provider: name })}</InlineHelp>
          ) : null}
        </div>
      ),
      canContinue:
        !needsChoice && (awaitingReturnedAccount || Boolean(selected?.connected) || available),
      ...(!needsChoice && !selected?.connected
        ? {
            nextLabel: t(awaitingReturnedAccount ? 'action.retry' : 'appConnection.continue', {
              provider: name,
            }),
          }
        : {}),
      onNext: () => {
        if (needsChoice) return;
        if (awaitingReturnedAccount) setReload((value) => value + 1);
        else if (selected?.connected) setStep(2);
        else return connect(selected);
      },
    },
    {
      id: 'channel',
      title: t('sidebar.channels'),
      content: selected?.connected ? (
        <div class="space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex min-w-0 items-center gap-2">
              <ServiceMark name={name} size={28} />
              <span class="text-text truncate font-semibold">
                {accountLabel(selected, accounts)}
              </span>
            </div>
            <ExternalDirectory
              onAuthorize={() => void connect(selected)}
              key={instance}
              instance={instance}
              t={t}
              onOpen={(channel) => setConversation({ account: selected, channel })}
            />
          </div>
          {!selection && provider === 'zoom' && <ZoomHelp t={t} />}
          {!busy && !selection && checks.get(instance) === false && (
            <div class="space-y-2" role="alert">
              <InlineHelp tone="warning">
                {t('external.chatUnavailable', { provider: name })}
              </InlineHelp>
              <div class="flex flex-wrap gap-2">
                <Button
                  size="sm"
                  variant="secondary"
                  onClick={() => setReloadChannels((n) => n + 1)}
                >
                  {t('action.retry')}
                </Button>
                {available && (
                  <Button size="sm" variant="ghost" onClick={() => void connect()}>
                    {t('external.addAccount')}
                  </Button>
                )}
              </div>
            </div>
          )}
          {provider === 'microsoft-teams' &&
            channels.some((ch) => ch.kind === 'channel' && !ch.capabilities.read) && (
              <Button
                size="sm"
                variant="secondary"
                disabled={busy}
                onClick={() => void connect(selected, 'channels')}
              >
                {t('external.readChannels')}
              </Button>
            )}
          {selection ? (
            <ChannelList
              service={name}
              key={instance}
              t={t}
              instance={instance}
              initial={selection}
              onSave={setSelection}
              channels={channels}
              busy={busy}
              more={cursor ? () => void moreChannels() : undefined}
              onOpen={(channel) => setConversation({ account: selected, channel })}
            />
          ) : busy ? (
            <Spinner />
          ) : null}
          <p class="sytue-meta">{t('external.protection', { provider: name })}</p>
        </div>
      ) : null,
      nextLabel: t('action.close'),
      onNext: onClose,
    },
  ];
  const visibleSteps: WizardStep[] = meetingProvider
    ? [
        steps[0]!,
        {
          id: 'meeting',
          title: t('external.meet.title'),
          content: (
            <ExternalMeetings
              chatInstances={data.items
                .filter((item) => item.connected)
                .map((item) => item.instance_id)}
              onlyProvider={meetingProvider}
              t={t}
              meetings={data.meetings ?? []}
              returnedInstance={returned.get('instance') ?? ''}
              returnedError={Boolean(returned.get('oauth_error'))}
              onReload={() => setReload((value) => value + 1)}
              channels={meetingChannels}
              activeChannelId={activeChannelId}
              captureScope={captureMeetingScope}
            />
          ),
          nextLabel: t('action.close'),
          onNext: onClose,
        },
      ]
    : steps;
  return (
    <>
      <Modal
        open
        onClose={onClose}
        title={conversation?.channel.name ?? t('external.title')}
        size="lg"
        footer={
          !conversation && step > 0 ? <div ref={setFooter} class="w-full min-w-0" /> : undefined
        }
      >
        {loading ? (
          <div class="grid min-h-48 place-items-center">
            <Spinner />
          </div>
        ) : conversation ? (
          <ExternalConversation
            key={`${conversation.account.instance_id}:${conversation.channel.id}`}
            conversation={conversation}
            t={t}
            onAuthorize={() => void connect(conversation.account)}
            onBack={() => setConversation(null)}
          />
        ) : (
          <>
            {error ? (
              <div role="alert" class="mb-3">
                <InlineHelp tone="danger">{t('appConnection.failed')}</InlineHelp>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => {
                    setReload((value) => value + 1);
                    setReloadChannels((value) => value + 1);
                  }}
                >
                  {t('action.retry')}
                </Button>
              </div>
            ) : null}
            {step === 0 ? (
              choices
            ) : (
              <Wizard
                current={step}
                onCurrentChange={setStep}
                steps={visibleSteps}
                busy={busy}
                onCancel={onClose}
                footerTarget={footer}
              />
            )}
          </>
        )}
      </Modal>
      <ConfirmDialog
        open={Boolean(disconnecting)}
        onClose={() => setDisconnecting(null)}
        title={t('integrations.bridgeDisconnect')}
        tone="danger"
        confirmLabel={t('integrations.bridgeDisconnect')}
        busy={busy}
        onConfirm={() => {
          if (!disconnecting) return;
          setBusy(true);
          void api
            .disconnect(disconnecting.instance_id)
            .then(() => {
              if (instance === disconnecting.instance_id) setInstance('');
              setDisconnecting(null);
              setReload((value) => value + 1);
            })
            .catch(() => setError(true))
            .finally(() => setBusy(false));
        }}
      >
        <p>{t('external.disconnectBody', { provider: disconnecting?.name ?? name })}</p>
      </ConfirmDialog>
    </>
  );
}

function ExternalConversation({
  conversation: { account, channel },
  t,
  onBack,
  onAuthorize,
}: {
  onAuthorize: () => void;
  conversation: Conversation;
  t: T;
  onBack: () => void;
}): JSX.Element {
  const [messages, setMessages] = useState<ExternalChatMessage[]>([]);
  const [capabilities, setCapabilities] = useState(channel.capabilities);
  const [cursor, setCursor] = useState('');
  const [thread, setThread] = useState('');
  const [draft, setDraft] = useState('');
  const [files, setFiles] = useState<File[]>([]);
  const [fileError, setFileError] = useState('');
  const picker = useRef<HTMLInputElement>(null);
  function addFiles(picked: FileList | null) {
    if (!picked?.length) return;
    const batch = [...files, ...Array.from(picked)];
    if (batch.length > 5) {
      setFileError(t('composer.maxAttachments', { count: 5 }));
      return;
    }
    if (batch.some((f) => !f.size || /[\\/\r\n]/.test(f.name))) {
      setFileError(t('appConnection.failed'));
      return;
    }
    if (batch.reduce((n, f) => n + f.size, 0) > 20 * 1024 * 1024) {
      setFileError(t('composer.fileTooLarge', { name: t('composer.attachments'), max: 20 }));
      return;
    }
    setFileError('');
    setFiles(batch);
  }
  const hasDraft = files.length > 0 || Boolean(draft.trim());

  const [editing, setEditing] = useState<ExternalChatMessage | null>(null);
  const [deleting, setDeleting] = useState<ExternalChatMessage | null>(null);
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);
  const [uncertain, setUncertain] = useState(false);
  const [reload, setReload] = useState(0);
  const generationRef = useRef(0);
  const name = EXTERNAL_CHAT_PROVIDERS[account.provider].name;
  const sorted = useMemo(() => mergeMessages([], messages), [messages]);
  useEffect(() => {
    setDraft('');
    setEditing(null);
    setUncertain(false);
  }, [thread]);
  useEffect(() => {
    const epoch = ++generationRef.current;
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    let initialized = false;
    const interval = account.provider === 'slack' ? 60000 : 15000;
    setMessages([]);
    setCursor('');
    setBusy(false);
    setError(false);
    setLoading(true);
    // While hidden only the account monitor runs. If a scheduled read was
    // skipped, resume it on return, respecting the existing retry interval.
    function resume() {
      if (document.visibilityState !== 'hidden') {
        document.removeEventListener('visibilitychange', resume);
        void read();
      }
    }
    async function read(): Promise<void> {
      if (controller.signal.aborted || epoch !== generationRef.current) return;
      if (document.visibilityState === 'hidden') {
        document.addEventListener('visibilitychange', resume);
        return;
      }
      let delay = interval;
      try {
        const page = await api.messages(account.instance_id, channel.id, {
          ...(thread ? { thread } : {}),
          signal: controller.signal,
        });
        if (epoch !== generationRef.current || controller.signal.aborted) return;
        // The first page is authoritative for its recent time range, including external deletions.
        const ascending = account.provider === 'slack' && Boolean(thread);
        const times = page.items.map((message) => Date.parse(message.created_at));
        const boundary = ascending ? Math.max(...times) : Math.min(...times);
        // Without read access the page is always empty: keep what was sent from here.
        if (page.capabilities.read)
          setMessages((previous) =>
            mergeMessages(
              page.next_cursor
                ? previous.filter((message) =>
                    ascending
                      ? Date.parse(message.created_at) > boundary
                      : Date.parse(message.created_at) < boundary,
                  )
                : [],
              page.items,
            ),
          );
        setCapabilities(page.capabilities);
        if (!initialized) {
          setCursor(page.next_cursor ?? '');
          initialized = true;
        }
        setError(false);
        setUncertain(false);
      } catch (err) {
        if (err instanceof HttpError) delay = Math.max(interval, err.retryAfterMs);
        if (!controller.signal.aborted && epoch === generationRef.current) setError(true);
      } finally {
        if (!controller.signal.aborted && epoch === generationRef.current) {
          setLoading(false);
          timer = setTimeout(() => void read(), delay);
        }
      }
    }
    void read();
    return () => {
      // oxlint-disable-next-line react-hooks/exhaustive-deps
      generationRef.current++;
      controller.abort();
      document.removeEventListener('visibilitychange', resume);
      clearTimeout(timer);
    };
  }, [account.instance_id, account.provider, channel.id, thread, reload]);
  async function older(): Promise<void> {
    const epoch = generationRef.current;
    setBusy(true);
    try {
      const page = await api.messages(account.instance_id, channel.id, {
        cursor,
        ...(thread ? { thread } : {}),
      });
      if (epoch !== generationRef.current) return;
      setMessages((previous) => mergeMessages(previous, page.items));
      setCursor(page.next_cursor ?? '');
    } catch {
      if (epoch === generationRef.current) setError(true);
    } finally {
      if (epoch === generationRef.current) setBusy(false);
    }
  }
  async function send(event: Event): Promise<void> {
    event.preventDefault();
    if (
      busy ||
      loading ||
      uncertain ||
      !hasDraft ||
      !capabilities.send ||
      (files.length > 0 && (!capabilities.attachments || editing))
    )
      return;
    const epoch = generationRef.current;
    setBusy(true);
    setError(false);
    try {
      if (editing) {
        await api.action(
          account.instance_id,
          'edit',
          channel.id,
          editing.id,
          draft,
          thread || undefined,
        );
        if (epoch === generationRef.current) {
          setMessages((previous) =>
            previous.map((message) =>
              message.id === editing.id ? { ...message, text: draft, edited: true } : message,
            ),
          );
          setEditing(null);
        }
      } else {
        const message = files.length
          ? await api.upload(account.instance_id, channel.id, draft, files, thread || undefined)
          : await api.send(account.instance_id, channel.id, draft, thread || undefined);
        if (epoch === generationRef.current)
          setMessages((previous) => mergeMessages(previous, [message]));
      }
      if (epoch === generationRef.current) {
        setDraft('');
        setFiles([]);
        setFileError('');
      }
    } catch {
      if (epoch === generationRef.current) {
        setError(true);
        setUncertain(true);
      }
    } finally {
      if (epoch === generationRef.current) setBusy(false);
    }
  }
  return (
    <div class="flex min-h-0 flex-col gap-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <Button variant="ghost" size="sm" disabled={busy || uncertain || hasDraft} onClick={onBack}>
          <Icon name="chevronLeft" size={16} />
          {t('appConnection.channels')}
        </Button>
        <span class="flex items-center gap-2">
          <ServiceMark name={name} size={22} />
          <Badge>{name}</Badge>
        </span>
      </div>
      <p class="text-text-muted text-xs">{accountLabel(account)}</p>
      <InlineHelp>{t('external.protection', { provider: name })}</InlineHelp>
      {capabilities.read ? null : (
        <InlineHelp>{t('external.sendOnly', { provider: name })}</InlineHelp>
      )}
      {thread ? (
        <div class="flex items-center justify-between">
          <span class="text-text text-sm font-semibold">{t('thread.title')}</span>
          <Button
            size="sm"
            variant="ghost"
            disabled={busy || uncertain || hasDraft}
            onClick={() => setThread('')}
          >
            {t('thread.close')}
          </Button>
        </div>
      ) : null}
      {error ? (
        <div role="alert">
          <InlineHelp tone="danger">
            {t(uncertain ? 'external.sendUnconfirmed' : 'message.loadFailed')}
          </InlineHelp>
          <Button
            size="sm"
            variant="ghost"
            disabled={busy}
            onClick={() => setReload((value) => value + 1)}
          >
            {t('action.retry')}
          </Button>
        </div>
      ) : null}
      <div
        class="border-border-subtle max-h-[48dvh] min-h-48 overflow-auto rounded-md border p-3"
        aria-label={t('message.listAria')}
        aria-busy={loading}
      >
        {cursor ? (
          <Button size="sm" variant="ghost" disabled={busy} onClick={() => void older()}>
            {t('action.loadMore')}
          </Button>
        ) : null}
        {loading ? (
          <Spinner />
        ) : !messages.length ? (
          <EmptyState compact icon="comment" title={t('message.noneYet')} />
        ) : null}
        <ol class="space-y-4">
          {sorted.map((message) => (
            <li key={message.id}>
              <div class="text-text-muted flex flex-wrap items-baseline gap-2 text-xs">
                <span class="text-text font-semibold">
                  {message.owned ? t('meet.you') : message.author_name || message.author_id}
                </span>
                <time dateTime={message.created_at}>
                  {new Date(message.created_at).toLocaleString()}
                </time>
                {message.edited ? <span>{t('message.edited')}</span> : null}
              </div>
              <p class="text-text mt-1 text-sm break-words whitespace-pre-wrap">{message.text}</p>
              {message.files?.map((file, index) =>
                file.id ? (
                  <a
                    key={file.id}
                    class="sytue-focus-ring text-primary bg-bg-subtle mt-2 inline-flex max-w-full items-center gap-2 rounded-lg px-3 py-2 text-sm"
                    download={file.name}
                    href={api.downloadURL(
                      account.instance_id,
                      channel.id,
                      message.id,
                      file.id,
                      thread || undefined,
                    )}
                    aria-label={t('attachment.download', { name: file.name })}
                  >
                    <Icon name="download" size={16} />
                    <span class="truncate">{file.name}</span>
                  </a>
                ) : (
                  <span key={index} class="sytue-meta block truncate">
                    {file.name}
                  </span>
                ),
              )}
              {invitaciones(message.text).map((url) => (
                <MeetingLinkCard key={url} url={url} t={t} />
              ))}
              <div class="mt-1 flex flex-wrap gap-1">
                {capabilities.threads && !thread && !message.id.startsWith('upload-') ? (
                  <Button
                    variant="ghost"
                    size="xs"
                    disabled={busy || uncertain || hasDraft}
                    onClick={() => setThread(message.thread_id || message.id)}
                  >
                    {t('message.replyInThread')}
                    {message.reply_count ? ` · ${message.reply_count}` : ''}
                  </Button>
                ) : null}
                {message.owned &&
                capabilities.edit &&
                !message.id.startsWith('upload-') &&
                !hasDraft ? (
                  <Button
                    variant="ghost"
                    size="xs"
                    disabled={busy || uncertain}
                    onClick={() => {
                      setEditing(message);
                      setDraft(message.text);
                    }}
                  >
                    {t('action.edit')}
                  </Button>
                ) : null}
                {message.owned && capabilities.delete && !message.id.startsWith('upload-') ? (
                  <Button
                    variant="ghost"
                    size="xs"
                    disabled={busy || uncertain}
                    onClick={() => setDeleting(message)}
                  >
                    {t('action.delete')}
                  </Button>
                ) : null}
              </div>
            </li>
          ))}
        </ol>
      </div>
      <form onSubmit={(event) => void send(event)} class="space-y-2">
        <FieldGroup
          htmlFor="external-message"
          label={t(editing ? 'message.edit' : 'composer.writeInAria', { channel: channel.name })}
        >
          <Textarea
            id="external-message"
            name="message"
            value={draft}
            maxLength={40000}
            required={!files.length}
            disabled={busy || loading || uncertain || !capabilities.send}
            onInput={(event) => setDraft(event.currentTarget.value)}
            rows={3}
          />
        </FieldGroup>
        {fileError && (
          <div role="alert">
            <InlineHelp tone="danger">{fileError}</InlineHelp>
          </div>
        )}
        {files.length > 0 && (
          <ul class="flex flex-wrap gap-1">
            {files.map((file, i) => (
              <li
                class="bg-bg-subtle flex max-w-full items-center gap-2 rounded-lg px-2 py-1 text-sm"
                key={i}
              >
                <span class="truncate">{file.name}</span>
                <Button
                  variant="ghost"
                  size="xs"
                  aria-label={t('action.removeItem', { name: file.name })}
                  disabled={busy || uncertain}
                  onClick={() => {
                    setFiles(files.filter((_, idx) => idx !== i));
                    setFileError('');
                  }}
                >
                  {t('action.remove')}
                </Button>
              </li>
            ))}
          </ul>
        )}
        <div class="flex flex-wrap items-center justify-end gap-2">
          {!editing && (
            <div class="mr-auto flex flex-wrap items-center gap-2">
              {capabilities.attachments ? (
                <>
                  <input
                    ref={picker}
                    type="file"
                    class="hidden"
                    multiple
                    onChange={(e) => {
                      addFiles(e.currentTarget.files);
                      e.currentTarget.value = '';
                    }}
                  />
                  <Button
                    type="button"
                    size="sm"
                    variant="secondary"
                    disabled={busy || uncertain || loading || files.length >= 5}
                    onClick={() => picker.current?.click()}
                  >
                    {t('composer.uploadFile')}
                  </Button>
                  <span class="sytue-meta">5 · 20 MB</span>
                </>
              ) : (
                <Button
                  type="button"
                  size="sm"
                  variant="ghost"
                  disabled={busy || uncertain || hasDraft}
                  onClick={onAuthorize}
                >
                  {t('appConnection.authorize')} · {t('composer.attachments')}
                </Button>
              )}
            </div>
          )}
          {editing ? (
            <Button
              variant="ghost"
              disabled={busy}
              onClick={() => {
                setEditing(null);
                setDraft('');
              }}
            >
              {t('action.cancel')}
            </Button>
          ) : null}
          <Button
            type="submit"
            disabled={
              busy ||
              loading ||
              uncertain ||
              !capabilities.send ||
              !hasDraft ||
              (files.length > 0 && !capabilities.attachments)
            }
          >
            {t(editing ? 'action.save' : 'composer.send')}
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={Boolean(deleting)}
        onClose={() => setDeleting(null)}
        title={t('action.delete')}
        tone="danger"
        confirmLabel={t('action.delete')}
        busy={busy}
        onConfirm={() => {
          if (!deleting) return;
          const epoch = generationRef.current;
          setBusy(true);
          void api
            .action(
              account.instance_id,
              'delete',
              channel.id,
              deleting.id,
              undefined,
              thread || undefined,
            )
            .then(() => {
              if (epoch === generationRef.current) {
                setMessages((previous) => previous.filter((message) => message.id !== deleting.id));
                setDeleting(null);
              }
            })
            .catch(() => {
              if (epoch === generationRef.current) setError(true);
            })
            .finally(() => {
              if (epoch === generationRef.current) setBusy(false);
            });
        }}
      >
        <p>{t('message.confirmDelete')}</p>
      </ConfirmDialog>
    </div>
  );
}
