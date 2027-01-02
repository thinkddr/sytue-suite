// SPDX-License-Identifier: Apache-2.0
import type { Note } from '@sytue/api-clients';

export const nota = (id: string, title: string, extra: Partial<Note> = {}): Note => ({
  id,
  notebook_id: 'nb',
  owner_sub: 'owner',
  kind: 'text',
  title,
  content: `<p>about ${title}</p>`,
  x: 0,
  y: 0,
  col: 0,
  position: 0,
  width: 320,
  collapsed: false,
  checked: false,
  pinned: false,
  visibility: 'personal',
  indexable: false,
  created_at: '2026-10-20T12:00:00Z',
  updated_at: '2026-10-20T12:00:00Z',
  ...extra,
});
