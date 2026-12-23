/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El nombre visible del proyecto. El identificador (el slug) no se toca: de él sale la
 * dirección pública, y cambiarlo rompería enlaces, dominios y credenciales.
 */
import { useState } from 'preact/hooks';
import {
  Button,
  Card,
  CardBody,
  CardHeader,
  CardTitle,
  FieldGroup,
  Input,
  ToastProvider,
  useToast,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import {
  postBff,
  notifyDemoIfNeeded,
  demoDesc,
  motivoDelFallo,
  type BffOk,
} from '../lib/bff-client.js';

/** El mismo tope que /api/project-runtime. */
const MAX_NOMBRE = 120;

interface Props {
  project: string;
  name: string;
  live: boolean;
  /** Idioma ya negociado en el servidor (llega por props, nunca se detecta aquí). */
  locale: Locale;
}

export default function NombreCard(props: Props) {
  return (
    <ToastProvider>
      <Inner {...props} />
    </ToastProvider>
  );
}

function Inner({ project, name, live, locale }: Props) {
  const t = useT(locale);
  const toast = useToast();
  const [saved, setSaved] = useState(name);
  const [draft, setDraft] = useState(name);
  const [busy, setBusy] = useState(false);
  const limpio = draft.trim();

  async function save(e: Event) {
    e.preventDefault();
    if (!limpio || limpio === saved || busy) return;
    setBusy(true);
    try {
      const res = await postBff<BffOk>('/api/project-runtime', { project, name: limpio });
      if (res.live) setSaved(limpio);
      setDraft(limpio);
      notifyDemoIfNeeded(t, toast, res.live);
      toast.notify({ tone: 'success', title: t('runtime.saved'), ...demoDesc(t, res.live) });
    } catch (err) {
      // Lo escrito se queda en el campo.
      toast.notify({
        tone: 'danger',
        title: t('env.save.fail'),
        description: motivoDelFallo(t, err),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card class="mb-6">
      <CardHeader>
        <CardTitle as="h2">{t('name.title')}</CardTitle>
      </CardHeader>
      <CardBody>
        <form class="flex flex-wrap items-end gap-3" onSubmit={(e) => void save(e)}>
          <FieldGroup
            label={t('common.name')}
            htmlFor="project-name"
            class="min-w-0 flex-1 max-sm:basis-full"
            help={t('name.help', { slug: project })}
          >
            <Input
              id="project-name"
              value={draft}
              required
              maxLength={MAX_NOMBRE}
              onInput={(e) => setDraft(e.currentTarget.value)}
            />
          </FieldGroup>
          <Button
            type="submit"
            variant="primary"
            class="shrink-0"
            loading={busy}
            disabled={!live || !limpio || limpio === saved}
          >
            {t('common.save')}
          </Button>
        </form>
      </CardBody>
    </Card>
  );
}
