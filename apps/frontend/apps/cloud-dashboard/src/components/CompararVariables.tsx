/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué variables le faltan a este proyecto, comparado con otro o con un `.env.example`.
 *
 * Solo se comparan nombres. Del otro proyecto el servidor no manda más que las claves, y lo
 * que se pega aquí se lee en el navegador y no sale de él.
 */
import { useState } from 'preact/hooks';
import { Button, FieldGroup, InlineHelp, Modal, Select, Textarea } from '@sytue/ui';
import type { ProjectRef } from '../lib/cloud.js';
import type { EnvVar } from '../lib/types.js';
import type { T } from '../i18n/index.js';
import { BffError, codigoDelBff, motivoDelFallo } from '../lib/bff-client.js';
import { clavesDeEnv, clavesQueFaltan } from '../lib/variables.js';

export default function CompararVariables({
  vars,
  projects,
  t,
  onAnadir,
  onClose,
}: {
  vars: readonly EnvVar[];
  /** Los otros proyectos de la organización. */
  projects: readonly Pick<ProjectRef, 'slug' | 'name'>[];
  t: T;
  /** Lleva la clave al formulario de alta; el valor lo escribe la persona. */
  onAnadir: (clave: string) => void;
  onClose: () => void;
}) {
  const [slug, setSlug] = useState('');
  const [delOtro, setDelOtro] = useState<string[] | null>(null);
  const [texto, setTexto] = useState('');
  const [cargando, setCargando] = useState(false);
  const [error, setError] = useState<string | undefined>(undefined);

  async function elegir(otro: string) {
    setSlug(otro);
    setDelOtro(null);
    setError(undefined);
    if (!otro) return;
    setCargando(true);
    try {
      const res = await fetch(`/api/env?project=${encodeURIComponent(otro)}`);
      if (!res.ok) {
        throw new BffError(res.status, codigoDelBff(await res.json().catch(() => null)));
      }
      setDelOtro(((await res.json()) as { keys: string[] }).keys);
    } catch (err) {
      setError(motivoDelFallo(t, err));
    } finally {
      setCargando(false);
    }
  }

  const otras = slug ? delOtro : texto.trim() ? clavesDeEnv(texto) : null;
  const faltan = otras ? clavesQueFaltan(vars, otras) : [];

  return (
    <Modal
      open
      onClose={onClose}
      title={t('env.compare.title')}
      footer={
        <Button variant="ghost" onClick={onClose}>
          {t('common.close')}
        </Button>
      }
    >
      <div class="flex flex-col gap-4">
        {projects.length > 0 ? (
          <FieldGroup
            label={t('env.compare.project')}
            htmlFor="comparar-proyecto"
            {...(error ? { error } : {})}
          >
            <Select
              id="comparar-proyecto"
              value={slug}
              disabled={cargando}
              onChange={(e) => void elegir(e.currentTarget.value)}
            >
              <option value="">{t('env.compare.paste')}</option>
              {projects.map((p) => (
                <option key={p.slug} value={p.slug}>
                  {p.name}
                </option>
              ))}
            </Select>
          </FieldGroup>
        ) : null}
        {slug ? null : (
          <FieldGroup
            label={t('env.compare.paste')}
            htmlFor="comparar-texto"
            help={t('env.compare.paste.help')}
          >
            <Textarea
              id="comparar-texto"
              rows={6}
              class="font-mono text-sm"
              value={texto}
              onInput={(e) => setTexto(e.currentTarget.value)}
            />
          </FieldGroup>
        )}
        <div aria-live="polite">
          {otras === null ? null : otras.length === 0 ? (
            <p class="text-text-muted text-sm">{t('env.import.nothing')}</p>
          ) : faltan.length === 0 ? (
            <InlineHelp tone="success">{t('env.compare.none')}</InlineHelp>
          ) : (
            <>
              <p class="text-text text-sm font-semibold">
                {t('env.compare.missing', { count: faltan.length })}
              </p>
              <ul class="mt-1">
                {faltan.map((clave) => (
                  <li
                    key={clave}
                    class="border-border flex items-center justify-between gap-3 border-b py-1.5 last:border-0"
                  >
                    <code class="text-text min-w-0 font-mono text-sm break-all">{clave}</code>
                    <Button
                      variant="secondary"
                      size="sm"
                      aria-label={t('env.compare.add', { key: clave })}
                      onClick={() => onAnadir(clave)}
                    >
                      {t('common.add')}
                    </Button>
                  </li>
                ))}
              </ul>
            </>
          )}
        </div>
      </div>
    </Modal>
  );
}
