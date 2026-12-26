/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pegar un fichero `_redirects` y ver, antes de añadir nada, qué reglas salen de él y qué
 * líneas no se entienden y por qué.
 */
import { useMemo, useState } from 'preact/hooks';
import { Button, FieldGroup, Modal, Textarea } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import {
  leerRedirects,
  MAX_REGLAS,
  type FilaRedireccion,
  type MotivoDescarte,
} from '../lib/reglasHttp.js';

function motivo(t: T, m: MotivoDescarte): string {
  switch (m) {
    case 'formato':
      return t('rules.paste.bad.format');
    case 'codigo':
      return t('rules.paste.bad.code');
    case 'comodin':
      return t('rules.paste.bad.wildcard');
    case 'repetida':
      return t('rules.paste.bad.repeated');
    case 'tope':
      return t('rules.paste.bad.limit', { max: MAX_REGLAS });
  }
}

export default function PegarRedirects({
  actuales,
  t,
  onAnadir,
  onClose,
}: {
  actuales: readonly FilaRedireccion[];
  t: T;
  onAnadir: (nuevas: FilaRedireccion[]) => void;
  onClose: () => void;
}) {
  const [texto, setTexto] = useState('');
  const { nuevas, descartadas } = useMemo(() => leerRedirects(texto, actuales), [texto, actuales]);

  return (
    <Modal
      open
      onClose={onClose}
      title={t('rules.paste')}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button variant="primary" disabled={nuevas.length === 0} onClick={() => onAnadir(nuevas)}>
            {t('rules.paste.add', { count: nuevas.length })}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4">
        <FieldGroup label="_redirects" htmlFor="pegar-redirects" help={t('rules.paste.help')}>
          <Textarea
            id="pegar-redirects"
            rows={7}
            class="font-mono text-sm"
            placeholder={'/viejo  /nuevo  301\n/blog/*  /noticias/:splat'}
            value={texto}
            onInput={(e) => setTexto(e.currentTarget.value)}
          />
        </FieldGroup>
        <div aria-live="polite" class="flex flex-col gap-3">
          {nuevas.length > 0 ? (
            <section>
              <h3 class="text-text text-sm font-semibold">{t('rules.paste.preview')}</h3>
              <ul class="mt-1 font-mono text-sm">
                {nuevas.map((n) => (
                  <li key={n.from} class="text-text break-all">
                    {n.from} → {n.to} ({n.status})
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
          {descartadas.length > 0 ? (
            <section>
              <h3 class="text-warning-text text-sm font-semibold">{t('rules.paste.skipped')}</h3>
              <ul class="mt-1 text-sm">
                {descartadas.map((d) => (
                  <li key={d.linea} class="text-text-muted">
                    <span class="tabular-nums">{d.linea}.</span>{' '}
                    <code class="font-mono break-all">{d.texto}</code> · {motivo(t, d.motivo)}
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
        </div>
      </div>
    </Modal>
  );
}
