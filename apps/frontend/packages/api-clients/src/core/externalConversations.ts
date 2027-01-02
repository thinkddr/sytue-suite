/* SPDX-License-Identifier: Apache-2.0 */
import type { HttpClient } from './http.js';
import { providerAuthorizationURL } from './appConsent.js';

export const EXTERNAL_CHAT_PROVIDERS = {
  slack: { name: 'Slack', host: 'slack.com' },
  'microsoft-teams': { name: 'Microsoft Teams', host: 'login.microsoftonline.com' },
  zoom: { name: 'Zoom', host: 'zoom.us' },
  'google-chat': { name: 'Google Chat', host: 'accounts.google.com' },
} as const;
export type ExternalChatProvider = keyof typeof EXTERNAL_CHAT_PROVIDERS;
export interface ExternalChatCapabilities {
  read: boolean;
  send: boolean;
  threads: boolean;
  edit: boolean;
  delete: boolean;
  attachments: boolean;
  e2ee: boolean;
}
export interface ExternalChatAccount {
  pending_consent?: boolean;
  instance_id: string;
  provider: ExternalChatProvider;
  name: string;
  connected: boolean;
  workspace_name?: string;
  account_id?: string;
}
/** Personal video meeting account (Google Meet, Teams or Zoom), connected by consent like a chat. */
export interface ExternalMeetingAccount {
  pending_consent?: boolean;
  provider: 'google-meet' | 'microsoft-teams' | 'zoom';
  name?: string;
  available: boolean;
  disabled_by_org?: boolean;
  connected?: boolean;
  instance_id?: string;
  account_id?: string;
  e2ee_required?: boolean;
}
export interface ExternalMeetingResult {
  provider: string;
  meeting_id: string;
  url: string;
  e2ee: boolean;
  official_client_required: boolean;
}

export function teamsMeetingAppURL(raw: string): string {
  const url = new URL(raw);
  if (
    url.origin !== 'https://teams.microsoft.com' ||
    url.username ||
    url.password ||
    url.hash ||
    !(
      (url.pathname.startsWith('/l/meetup-join/') &&
        url.pathname.length > '/l/meetup-join/'.length) ||
      (url.pathname.startsWith('/meet/') && url.pathname.length > '/meet/'.length)
    )
  )
    throw new Error('invalid_protected_teams_url');
  return `msteams://${url.host}${url.pathname}${url.search}`;
}
export interface ExternalChatAccounts {
  items: ExternalChatAccount[];
  meetings?: ExternalMeetingAccount[];
  providers: {
    provider: ExternalChatProvider;
    disabled_by_org?: boolean;
    available: boolean;
    capabilities: ExternalChatCapabilities;
  }[];
}
export interface ExternalContact {
  id: string;
  name: string;
  email?: string;
}
export interface ExternalChatChannel {
  id: string;
  name: string;
  kind: string;
  capabilities: ExternalChatCapabilities;
}
export interface ExternalChatMessage {
  files?: { id?: string; name: string }[];
  id: string;
  remote_id: string;
  author_id: string;
  author_name?: string;
  text: string;
  created_at: string;
  thread_id?: string;
  reply_count?: number;
  edited?: boolean;
  owned: boolean;
}
export interface ExternalChannelSelection {
  all: boolean;
  ids: string[];
}
export interface ExternalChatPage<T> {
  items: T[];
  next_cursor?: string;
}
export interface ExternalChatMessages extends ExternalChatPage<ExternalChatMessage> {
  capabilities: ExternalChatCapabilities;
}

/** Personal provider conversations. Content never enters a native Rooms channel. */
export class ExternalConversationsClient {
  constructor(private readonly client: HttpClient) {}
  accounts(signal?: AbortSignal): Promise<ExternalChatAccounts> {
    return this.client.json({
      path: '/external-conversations/accounts',
      ...(signal ? { signal } : {}),
    });
  }
  async connect(
    provider: ExternalChatProvider | ExternalMeetingAccount['provider'],
    instance?: string,
    returnTo: 'rooms' | 'native-rooms' = 'rooms',
    purpose?: 'meeting' | 'channels' | 'chat',
  ): Promise<{ instance_id: string; authorize_url: string; scopes: string[] }> {
    const result = await this.client.postJson<{
      instance_id: string;
      authorize_url: string;
      scopes: string[];
    }>('/external-conversations/connect', {
      provider,
      return_to: returnTo,
      ...(instance ? { instance_id: instance } : {}),
      ...(purpose ? { purpose } : {}),
    });
    const url = providerAuthorizationURL(
      result.authorize_url,
      provider === 'google-meet'
        ? 'accounts.google.com'
        : provider === 'zoom'
          ? 'zoom.us'
          : EXTERNAL_CHAT_PROVIDERS[provider].host,
      'external',
    );
    return { ...result, authorize_url: url.href };
  }
  connectMeeting(provider: ExternalMeetingAccount['provider'], instance?: string) {
    return this.connect(
      provider,
      instance,
      'rooms',
      provider === 'microsoft-teams' ? 'meeting' : undefined,
    );
  }

  async protectedTeamsMeeting(
    instance: string,
    account: string,
    meeting?: string,
  ): Promise<ExternalMeetingResult> {
    if (!instance || !account) throw new Error('meeting_account_required');
    const result = await this.client.json<ExternalMeetingResult>({
      method: meeting ? 'PATCH' : 'POST',
      path: '/external-conversations/meeting',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({
        provider: 'microsoft-teams',
        instance_id: instance,
        expected_account_id: account,
        e2ee: true,
        ...(meeting ? { meeting_id: meeting } : {}),
      }),
    });
    if (
      result.provider !== 'microsoft-teams' ||
      !result.e2ee ||
      !result.official_client_required ||
      !result.meeting_id ||
      (meeting && result.meeting_id !== meeting)
    )
      throw new Error('invalid_protected_teams_confirmation');
    teamsMeetingAppURL(result.url);
    return result;
  }
  /** Zoom requires an explicit account. Legacy Meet clients may omit it. */
  async meeting(
    instance?: string,
    provider: 'google-meet' | 'zoom' = 'google-meet',
  ): Promise<{ url: string }> {
    if (provider === 'zoom' && !instance) throw new Error('meeting_account_required');
    const result = await this.client.postJson<{ url: string }>('/external-conversations/meeting', {
      provider,
      ...(instance ? { instance_id: instance } : {}),
    });
    const url = new URL(result.url);
    if (
      url.protocol !== 'https:' ||
      url.username ||
      url.password ||
      url.port ||
      (provider === 'zoom'
        ? !/(^|\.)zoom\.(us|com)$/.test(url.hostname) ||
          !/^\/j\/\d+\/?$/.test(url.pathname) ||
          url.hash ||
          [...url.searchParams.keys()].some((key) => key.toLowerCase() === 'zak')
        : url.hostname !== 'meet.google.com')
    )
      throw new Error('invalid_meeting_url');
    return result;
  }
  contacts(
    instance: string,
    cursor = '',
    signal?: AbortSignal,
  ): Promise<ExternalChatPage<ExternalContact>> {
    return this.client.json({
      path: this.path(instance, 'contacts'),
      query: { cursor },
      ...(signal ? { signal } : {}),
    });
  }
  direct(instance: string, id: string): Promise<ExternalChatChannel> {
    return this.client.postJson(this.path(instance, 'direct'), { contact_id: id });
  }
  saveChannels(
    instance: string,
    selection: ExternalChannelSelection,
  ): Promise<ExternalChannelSelection> {
    return this.client.postJson(this.path(instance, 'channels'), selection);
  }
  activity(
    instance: string,
    since: number,
    offset: number,
    signal: AbortSignal,
  ): Promise<{
    at: number;
    incoming: boolean;
    unread?: Record<string, number>;
    offset?: number;
  }> {
    return this.client.json({
      path: this.path(instance, 'activity'),
      query: { since: String(since), offset: String(offset) },
      signal,
    });
  }
  channels(
    instance: string,
    cursor = '',
    signal?: AbortSignal,
  ): Promise<ExternalChatPage<ExternalChatChannel> & { selection?: ExternalChannelSelection }> {
    return this.client.json({
      path: this.path(instance, 'channels'),
      query: { cursor },
      ...(signal ? { signal } : {}),
    });
  }
  messages(
    instance: string,
    remote: string,
    options: { cursor?: string; thread?: string; signal?: AbortSignal } = {},
  ): Promise<ExternalChatMessages> {
    return this.client.json({
      path: this.path(instance, 'messages'),
      query: { remote_id: remote, cursor: options.cursor, thread_id: options.thread },
      ...(options.signal ? { signal: options.signal } : {}),
    });
  }
  downloadURL(
    instance: string,
    remote: string,
    message: string,
    file: string,
    thread?: string,
  ): string {
    return this.client.buildUrl({
      path: this.path(instance, 'files'),
      query: { remote_id: remote, message_id: message, file_id: file, thread_id: thread },
    });
  }
  upload(
    instance: string,
    remote: string,
    text: string,
    files: File[],
    thread?: string,
  ): Promise<ExternalChatMessage> {
    const body = new FormData();
    body.append('remote_id', remote);
    if (text) body.append('text', text);
    if (thread) body.append('thread_id', thread);
    for (const file of files) body.append('file', file);
    return this.client.json({ method: 'POST', path: this.path(instance, 'files'), body });
  }
  send(
    instance: string,
    remote: string,
    text: string,
    thread?: string,
  ): Promise<ExternalChatMessage> {
    return this.client.postJson(this.path(instance, 'messages'), {
      remote_id: remote,
      text,
      ...(thread ? { thread_id: thread } : {}),
    });
  }
  action(
    instance: string,
    action: 'edit' | 'delete',
    remote: string,
    message: string,
    text?: string,
    thread?: string,
  ): Promise<void> {
    return this.client.postJson(this.path(instance, 'actions'), {
      action,
      remote_id: remote,
      message_id: message,
      ...(text !== undefined ? { text } : {}),
      ...(thread ? { thread_id: thread } : {}),
    });
  }
  async disconnect(instance: string): Promise<void> {
    await this.client.request({ method: 'DELETE', path: this.path(instance) });
  }
  private path(instance: string, suffix?: string): string {
    return `/external-conversations/${encodeURIComponent(instance)}${suffix ? `/${suffix}` : ''}`;
  }
}
