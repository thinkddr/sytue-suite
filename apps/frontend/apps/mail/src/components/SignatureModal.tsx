/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las firmas (texto plano; se insertan al redactar). La de siempre se guarda con la cuenta,
 * así que su botón espera confirmación: el modal lo cierra quien llama, y solo cuando está
 * de verdad guardada. Las de más viven en este dispositivo (`enElDispositivo.ts`) y se
 * guardan al momento: por eso tienen su propio botón y no el del pie.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, FieldGroup, Icon, Input, Modal, Select, Textarea } from '@sytue/ui';
import { TOPE_FIRMAS, type Firma } from '../client/enElDispositivo.js';
import type { T } from '../i18n/index.js';

export function SignatureModal({
  t,
  open,
  value,
  saving,
  onSave,
  firmas,
  onFirmas,
  direcciones,
  onClose,
}: {
  t: T;
  open: boolean;
  value: string;
  saving: boolean;
  onSave: (v: string) => void;
  /** Las firmas de más, de este dispositivo. */
  firmas: readonly Firma[];
  onFirmas: (v: Firma[]) => void;
  /** Las direcciones «De» a las que se puede atar una firma. */
  direcciones: readonly string[];
  onClose: () => void;
}): JSX.Element | null {
  const [draft, setDraft] = useState(value);
  // La firma de más que se está escribiendo; null, se ve la lista.
  const [editando, setEditando] = useState<Firma | null>(null);
  useEffect(() => {
    if (!open) return;
    setDraft(value);
    setEditando(null);
  }, [open, value]);
  if (!open) return null;

  function guardarFirma(f: Firma): void {
    const limpia = { ...f, nombre: f.nombre.trim(), texto: f.texto.trimEnd() };
    // Una dirección, una firma: la nueva se la quita a la que la tuviera.
    const otras = firmas.map((o) =>
      o.id !== f.id && f.de && o.de === f.de ? { ...o, de: '' } : o,
    );
    onFirmas(
      otras.some((o) => o.id === f.id)
        ? otras.map((o) => (o.id === f.id ? limpia : o))
        : [...otras, limpia],
    );
    setEditando(null);
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('signature.title')}
      size="md"
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={saving}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            loading={saving}
            // Con una firma de más a medias, este botón la perdería sin decirlo.
            disabled={editando !== null}
            onClick={() => onSave(draft)}
          >
            {t('common.save')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-5">
        <FieldGroup
          label={t('signature.title')}
          htmlFor="signature-body"
          help={t('signature.help')}
        >
          <Textarea
            id="signature-body"
            rows={5}
            value={draft}
            // El servicio rechaza firmas de más de 8 KiB. 2000 caracteres son de
            // sobra para una firma corporativa y NO llegan a 8 KiB ni en el peor
            // caso UTF-8 (4 bytes/carácter), así que el rechazo del servidor queda
            // fuera del alcance de lo que se puede teclear aquí: el maxlength
            // nativo del navegador lo impide antes.
            maxLength={2000}
            placeholder={t('signature.placeholder')}
            onInput={(e) => setDraft(e.currentTarget.value)}
          />
        </FieldGroup>
        <section aria-labelledby="firmas-de-mas" class="flex flex-col gap-2">
          <h3 id="firmas-de-mas" class="text-text text-sm font-semibold">
            {t('signature.moreTitle')}
          </h3>
          <p class="text-text-subtle text-sm">{t('signature.moreHint')}</p>
          {editando ? (
            <EditorDeFirma
              t={t}
              firma={editando}
              direcciones={direcciones}
              onGuardar={guardarFirma}
              onCancelar={() => setEditando(null)}
            />
          ) : (
            <>
              {firmas.length > 0 ? (
                <ul class="divide-border border-border flex flex-col divide-y rounded-md border">
                  {firmas.map((f) => (
                    <li key={f.id} class="flex items-center gap-2 py-1.5 ps-3 pe-1.5">
                      <div class="min-w-0 flex-1">
                        <p class="text-text truncate text-sm font-medium">{f.nombre}</p>
                        {f.de ? <p class="sytue-meta truncate">{f.de}</p> : null}
                      </div>
                      <Button
                        size="sm"
                        variant="ghost"
                        aria-label={t('signature.editNamed', { name: f.nombre })}
                        onClick={() => setEditando(f)}
                      >
                        {t('settings.edit')}
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        iconOnly
                        aria-label={t('signature.removeNamed', { name: f.nombre })}
                        leadingIcon={<Icon name="close" size={16} />}
                        onClick={() => onFirmas(firmas.filter((o) => o.id !== f.id))}
                      />
                    </li>
                  ))}
                </ul>
              ) : null}
              {firmas.length < TOPE_FIRMAS ? (
                <Button
                  size="sm"
                  variant="secondary"
                  class="self-start"
                  leadingIcon={<Icon name="plus" />}
                  onClick={() =>
                    setEditando({ id: crypto.randomUUID(), nombre: '', texto: '', de: '' })
                  }
                >
                  {t('signature.add')}
                </Button>
              ) : null}
            </>
          )}
        </section>
      </div>
    </Modal>
  );
}

function EditorDeFirma({
  t,
  firma,
  direcciones,
  onGuardar,
  onCancelar,
}: {
  t: T;
  firma: Firma;
  direcciones: readonly string[];
  onGuardar: (f: Firma) => void;
  onCancelar: () => void;
}): JSX.Element {
  const [f, setF] = useState(firma);
  // La que ya tuviera, aunque esa dirección hoy no esté (un alias quitado): no se pierde
  // solo por abrir la firma.
  const opciones = [...new Set([...direcciones.map((d) => d.toLowerCase()), f.de])].filter(Boolean);
  useEffect(() => document.getElementById('firma-nombre')?.focus(), []);
  return (
    <div class="border-border flex flex-col gap-3 rounded-md border p-3">
      <FieldGroup label={t('signature.name')} htmlFor="firma-nombre">
        <Input
          id="firma-nombre"
          type="text"
          maxLength={60}
          value={f.nombre}
          onInput={(e) => setF({ ...f, nombre: e.currentTarget.value })}
        />
      </FieldGroup>
      <FieldGroup label={t('signature.text')} htmlFor="firma-texto">
        <Textarea
          id="firma-texto"
          rows={4}
          maxLength={2000}
          value={f.texto}
          onInput={(e) => setF({ ...f, texto: e.currentTarget.value })}
        />
      </FieldGroup>
      <FieldGroup label={t('signature.forAddress')} htmlFor="firma-de">
        <Select
          id="firma-de"
          value={f.de}
          onChange={(e) => setF({ ...f, de: e.currentTarget.value })}
        >
          <option value="">{t('signature.noAddress')}</option>
          {opciones.map((d) => (
            <option key={d} value={d}>
              {d}
            </option>
          ))}
        </Select>
      </FieldGroup>
      <div class="flex justify-end gap-2">
        <Button size="sm" variant="ghost" onClick={onCancelar}>
          {t('common.cancel')}
        </Button>
        <Button
          size="sm"
          variant="primary"
          disabled={!f.nombre.trim() || !f.texto.trim()}
          onClick={() => onGuardar(f)}
        >
          {t('signature.saveOne')}
        </Button>
      </div>
    </div>
  );
}
