/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cambiar una tarea programada, una función o un proceso permanente que ya existe.
 *
 * Había que retirarlos y crearlos de nuevo, y con eso una función perdía su dirección y una
 * tarea su registro. Se manda solo lo que cambia: el control-plane mezcla lo que llega con lo
 * que ya tenía y lo aplica sin volver a desplegar.
 *
 * La dirección pública de una función también se llama `url` en su configuración, y la pone
 * el aprovisionamiento: aquí `url` solo viaja en una tarea programada.
 */
import { useState } from 'preact/hooks';
import { Button, FieldGroup, Input, Modal, Select, useToast } from '@sytue/ui';
import type { BuiltImage } from '../lib/cloud.js';
import type { ManagedService } from '../lib/types.js';
import type { T } from '../i18n/index.js';
import {
  postBff,
  notifyDemoIfNeeded,
  demoDesc,
  motivoDelFallo,
  type BffOk,
} from '../lib/bff-client.js';
import { PRESETS, validSchedule, type PresetId } from '../lib/programacion.js';

export default function EditarServicio({
  service,
  images,
  t,
  onClose,
  onSaved,
}: {
  service: ManagedService;
  images: BuiltImage[];
  t: T;
  onClose: () => void;
  onSaved: (next: ManagedService) => void;
}) {
  const toast = useToast();
  const esCron = service.kind === 'cron';
  const antes = {
    schedule: service.schedule ?? '',
    url: esCron ? (service.targetUrl ?? '') : '',
    image: service.image ?? '',
    command: service.command ?? '',
  };
  const [preset, setPreset] = useState<PresetId>(
    PRESETS.find((p) => p.expr !== '' && p.expr === antes.schedule)?.id ?? 'custom',
  );
  const [custom, setCustom] = useState(antes.schedule);
  const [mode, setMode] = useState<'url' | 'image'>(antes.url ? 'url' : 'image');
  const [url, setUrl] = useState(antes.url);
  const [image, setImage] = useState(antes.image || (images[0]?.ref ?? ''));
  const [command, setCommand] = useState(antes.command);
  const [errors, setErrors] = useState<{ schedule?: string; url?: string }>({});
  const [busy, setBusy] = useState(false);

  const schedule =
    preset === 'custom' ? custom.trim() : (PRESETS.find((p) => p.id === preset)?.expr ?? '');
  const conUrl = esCron && mode === 'url';
  const ahora = conUrl
    ? { ...antes, schedule, url: url.trim() }
    : { schedule: esCron ? schedule : '', url: '', image, command: command.trim() };
  // Quitar la dirección (`url: ''`) es lo que hace que la tarea pase a correr la imagen.
  const config = Object.fromEntries(
    (Object.keys(antes) as (keyof typeof antes)[])
      .filter((k) => ahora[k] !== antes[k])
      .map((k) => [k, ahora[k]]),
  );
  const dirty = Object.keys(config).length > 0;

  async function save(e: Event) {
    e.preventDefault();
    if (!dirty || busy || !service.id) return;
    const next: typeof errors = {};
    if (esCron && !validSchedule(schedule)) next.schedule = t('tasks.error.schedule');
    if (conUrl) {
      // Forma nada más: que no sea una dirección interna lo decide el control-plane.
      const protocolo = URL.canParse(ahora.url) ? new URL(ahora.url).protocol : '';
      if (protocolo !== 'https:' && protocolo !== 'http:') next.url = t('tasks.error.url');
    }
    setErrors(next);
    if (Object.keys(next).length > 0) return;
    setBusy(true);
    try {
      const res = await postBff<BffOk>('/api/services/update', { service: service.id, config });
      notifyDemoIfNeeded(t, toast, res.live);
      toast.notify({
        tone: 'success',
        title: t('runtime.saved'),
        ...demoDesc(t, res.live, t('runtime.live')),
      });
      const { targetUrl: _antigua, ...resto } = service;
      onSaved({
        ...resto,
        status: res.live ? 'provisioning' : service.status,
        ...(esCron ? { schedule } : {}),
        ...(ahora.url ? { targetUrl: ahora.url } : {}),
        ...(ahora.image ? { image: ahora.image } : {}),
        command: ahora.command,
      });
    } catch (err) {
      // El formulario sigue abierto con lo escrito.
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
    <Modal
      open
      onClose={onClose}
      title={t('env.editVar', { key: service.name })}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button
            type="submit"
            form="editar-servicio"
            variant="primary"
            loading={busy}
            disabled={!dirty}
          >
            {t('common.saveChanges')}
          </Button>
        </>
      }
    >
      <form id="editar-servicio" class="flex flex-col gap-4" onSubmit={(e) => void save(e)}>
        {esCron ? (
          <>
            <FieldGroup label={t('tasks.field.frequency')} htmlFor="editar-frecuencia">
              <Select
                id="editar-frecuencia"
                value={preset}
                onChange={(e) => setPreset(e.currentTarget.value as PresetId)}
              >
                {PRESETS.map((p) => (
                  <option key={p.id} value={p.id}>
                    {t(`tasks.freq.${p.id}`)}
                  </option>
                ))}
              </Select>
            </FieldGroup>
            {preset === 'custom' ? (
              <FieldGroup
                label={t('tasks.field.expression')}
                htmlFor="editar-expresion"
                help={t('tasks.field.expression.help')}
                {...(errors.schedule ? { error: errors.schedule } : {})}
              >
                <Input
                  id="editar-expresion"
                  value={custom}
                  placeholder="0 3 * * *"
                  class="font-mono"
                  invalid={Boolean(errors.schedule)}
                  onInput={(e) => setCustom(e.currentTarget.value)}
                />
              </FieldGroup>
            ) : null}
            <FieldGroup label={t('tasks.field.what')} htmlFor="editar-que">
              <Select
                id="editar-que"
                value={mode}
                onChange={(e) => setMode(e.currentTarget.value as 'url' | 'image')}
              >
                <option value="url">{t('tasks.mode.url')}</option>
                <option value="image" disabled={images.length === 0 && !antes.image}>
                  {t('tasks.mode.image')}
                </option>
              </Select>
            </FieldGroup>
          </>
        ) : null}
        {conUrl ? (
          <FieldGroup
            label={t('tasks.field.url')}
            htmlFor="editar-url"
            help={t('tasks.field.url.help')}
            {...(errors.url ? { error: errors.url } : {})}
          >
            <Input
              id="editar-url"
              inputMode="url"
              value={url}
              class="font-mono"
              invalid={Boolean(errors.url)}
              onInput={(e) => setUrl(e.currentTarget.value)}
            />
          </FieldGroup>
        ) : (
          <>
            <FieldGroup label={t('functions.field.image')} htmlFor="editar-imagen">
              <Select
                id="editar-imagen"
                value={image}
                onChange={(e) => setImage(e.currentTarget.value)}
              >
                {/* La que corre puede haberse caído de la lista de recientes: se enseña
                    igual, o abrir el formulario y guardar la cambiaría sin querer. */}
                {image && !images.some((i) => i.ref === image) ? (
                  <option value={image}>{image}</option>
                ) : null}
                {images.map((img) => (
                  <option key={img.ref} value={img.ref}>
                    {t('functions.image.option', {
                      commit: img.commit,
                      ref: img.gitRef,
                      date: img.createdAt.slice(0, 10),
                    })}
                  </option>
                ))}
              </Select>
            </FieldGroup>
            <FieldGroup label={t('tasks.field.command')} htmlFor="editar-comando">
              <Input
                id="editar-comando"
                value={command}
                class="font-mono"
                onInput={(e) => setCommand(e.currentTarget.value)}
              />
            </FieldGroup>
          </>
        )}
      </form>
    </Modal>
  );
}
