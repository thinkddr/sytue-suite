/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los servicios de los que un proyecto tiene como mucho uno —la base de datos y el
 * almacenamiento—, antes y después de estar listos: crearlo, esperar a que arranque y
 * retirarlo. Lo que se hace con ellos en marcha es de cada pantalla.
 *
 * La base se podía crear y retirar; el almacenamiento, ninguna de las dos: sin bucket, su
 * pantalla decía que «ese recurso ya no existe» y enseñaba unas credenciales de muestra
 * «inyectadas en el proyecto».
 */
import { useState } from 'preact/hooks';
import {
  Button,
  Card,
  CardBody,
  CardHeader,
  CardTitle,
  EmptyState,
  Icon,
  InlineHelp,
  Input,
  Modal,
  useSondeo,
  useToast,
} from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { motivoDelFallo, notifyDemoIfNeeded, postBff } from '../lib/bff-client.js';
import type { ManagedService } from '../lib/types.js';
import EstadoServicio, { ProblemaServicio } from './EstadoServicio.js';

/** Cada cuánto se mira si ya arrancó. Tarda minutos: más deprisa no se entera antes. */
const SONDEO_MS = 5000;

type Kind = 'postgres' | 'storage';

const ALTA = {
  postgres: {
    icon: 'database',
    title: 'db.provision.title',
    desc: 'db.provision.desc',
    cta: 'db.provision.cta',
    fail: 'db.provision.fail',
  },
  storage: {
    icon: 'bucket',
    title: 'storage.provision.title',
    desc: 'storage.provision.desc',
    cta: 'storage.provision.cta',
    fail: 'storage.provision.fail',
  },
} as const;

const BAJA = {
  postgres: {
    title: 'db.drop.title',
    desc: 'db.drop.desc',
    fail: 'db.drop.fail',
    body: 'db.drop.confirm.body',
  },
  storage: {
    title: 'storage.drop.title',
    desc: 'storage.drop.desc',
    fail: 'storage.drop.fail',
    body: 'storage.drop.confirm.body',
  },
} as const;

/** El proyecto no lo tiene: se ofrece crearlo. */
export function AltaServicio({ project, kind, t }: { project: string; kind: Kind; t: T }) {
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const texto = ALTA[kind];

  async function crear() {
    setBusy(true);
    try {
      const res = await postBff<{ ok: boolean; live: boolean }>('/api/services/create', {
        project,
        kind,
      });
      notifyDemoIfNeeded(t, toast, res.live);
      // Lo monta el control-plane en segundo plano: la pantalla se vuelve a pedir para
      // enseñar su estado REAL y no uno que quizá aún no tiene.
      if (res.live) window.location.reload();
    } catch (err) {
      toast.notify({ tone: 'danger', title: t(texto.fail), description: motivoDelFallo(t, err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card>
      <CardBody class="p-0">
        <EmptyState
          icon={texto.icon}
          title={t(texto.title)}
          description={t(texto.desc)}
          action={
            <Button
              variant="primary"
              loading={busy}
              leadingIcon={<Icon name="plus" size={16} />}
              onClick={() => void crear()}
            >
              {t(texto.cta)}
            </Button>
          }
        />
      </CardBody>
    </Card>
  );
}

/** Existe y aún no se puede usar: se dice en qué está y la pantalla se refresca al cambiar. */
export function EsperaServicio({
  project,
  service,
  t,
}: {
  project: string;
  service: ManagedService;
  t: T;
}) {
  useSondeo(() => {
    void fetch(`/api/services/status?${new URLSearchParams({ project, kind: service.kind })}`)
      .then(async (r) => (r.ok ? ((await r.json()) as { status: string }) : undefined))
      .then((r) => {
        if (r && r.status !== service.status) window.location.reload();
      })
      // Un corte de red no es una noticia: se vuelve a mirar en la siguiente.
      .catch(() => {});
  }, SONDEO_MS);

  return (
    <Card>
      <CardBody class="flex flex-col items-start gap-1">
        <span class="flex items-center gap-2">
          <span class="text-text font-medium">{service.name}</span>
          <EstadoServicio t={t} service={service} />
        </span>
        <ProblemaServicio service={service} />
        {service.status === 'deleting' ? null : (
          <p class="text-text-muted text-sm">{t('service.preparing')}</p>
        )}
      </CardBody>
    </Card>
  );
}

/**
 * Retirarlo con todo lo que lleva dentro.
 *
 * Escribir el nombre no es fricción decorativa —los datos se van con él y no hay deshacer—,
 * y es la misma confirmación en dos pasos que ya pide restaurar una copia.
 */
export function BajaServicio({ service, kind, t }: { service: ManagedService; kind: Kind; t: T }) {
  const toast = useToast();
  const [open, setOpen] = useState(false);
  const [typed, setTyped] = useState('');
  const [busy, setBusy] = useState(false);
  const texto = BAJA[kind];
  const confirmed = typed.trim() === service.name;
  const cerrar = () => {
    setOpen(false);
    setTyped('');
  };

  if (!service.id || service.status === 'deleting') return null;

  async function retirar() {
    if (!confirmed) return;
    setBusy(true);
    try {
      const res = await postBff<{ ok: boolean; live: boolean }>('/api/services/delete', {
        service: service.id,
      });
      notifyDemoIfNeeded(t, toast, res.live);
      if (res.live) window.location.reload();
      else cerrar();
    } catch (err) {
      toast.notify({ tone: 'danger', title: t(texto.fail), description: motivoDelFallo(t, err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <Card class="border-danger mt-6">
        <CardHeader>
          <CardTitle as="h2">
            <span class="flex items-center gap-2">
              <Icon name="warning" size={18} />
              {t('danger.title')}
            </span>
          </CardTitle>
        </CardHeader>
        <CardBody class="flex flex-wrap items-center justify-between gap-4">
          <div class="min-w-0">
            <p class="text-text font-medium">{t(texto.title)}</p>
            <p class="text-text-muted mt-1 text-sm">{t(texto.desc)}</p>
          </div>
          <Button variant="danger" class="shrink-0" onClick={() => setOpen(true)}>
            {t('common.delete')}
          </Button>
        </CardBody>
      </Card>

      <Modal
        open={open}
        onClose={cerrar}
        title={t(texto.title)}
        size="sm"
        footer={
          <>
            <Button variant="ghost" onClick={cerrar} disabled={busy}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="danger"
              loading={busy}
              disabled={!confirmed || busy}
              onClick={() => void retirar()}
            >
              {t('danger.confirm.action')}
            </Button>
          </>
        }
      >
        <InlineHelp tone="danger" title={t('danger.confirm.warning')}>
          {t(texto.body)}
        </InlineHelp>
        <label for={`baja-${kind}`} class="text-text mt-4 mb-1 block text-sm font-semibold">
          {t('danger.confirm.label', { slug: service.name })}
        </label>
        <Input
          id={`baja-${kind}`}
          value={typed}
          class="font-mono"
          autocomplete="off"
          placeholder={service.name}
          onInput={(e) => setTyped(e.currentTarget.value)}
        />
      </Modal>
    </>
  );
}
