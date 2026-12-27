/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CerrarCuenta — dar de baja a una persona desde su ficha.
 *
 * La consola sabía restaurar una baja y no sabía hacerla: había que pedirla a la
 * plataforma o quedarse en suspender, que deja la cuenta viva para siempre. No es
 * «quitar de la organización»: cierra la cuenta ENTERA. Por eso Sytue ID solo la admite
 * si la persona no está en ninguna otra organización, y aquí se explica qué hacer si no.
 */
import type { ComponentChildren } from 'preact';
import { useState } from 'preact/hooks';
import { Button, FieldGroup, Textarea, useToast } from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import { useSesionCaida } from '@sytue/shell';
import { useT } from '../i18n/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import { MAX_MOTIVO_BAJA } from '../lib/gestion.js';
import { pedirReautenticacion } from '../lib/reautenticar.js';
import { motivoSinRooms, type CuerpoSinRooms } from '../lib/sin-rooms.js';
import type { DirectoryUser } from '../lib/types.js';
import { motivoDeStatus } from './EstadoDeCarga.js';

export default function CerrarCuenta({
  persona,
  ultimaPropietaria,
  locale,
  onCerrada,
  children,
}: {
  persona: DirectoryUser;
  /** Es la única propietaria: Sytue ID lo rechazará, y se dice antes. */
  ultimaPropietaria: boolean;
  locale: Locale;
  onCerrada: () => void;
  /** Lo que se lleva por delante, con los números del servidor. */
  children: ComponentChildren;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const toast = useToast();
  const [abierto, setAbierto] = useState(false);
  const [motivo, setMotivo] = useState('');
  const [cerrando, setCerrando] = useState(false);
  const [fallo, setFallo] = useState('');
  // Con la sesión caída, entrar en otra pestaña para no perder el motivo escrito (D25).
  const sesion = useSesionCaida({ locale });

  async function cerrar() {
    if (cerrando || !motivo.trim()) return;
    setCerrando(true);
    setFallo('');
    try {
      const res = await sesion.mandar(`/api/admin/users/${encodeURIComponent(persona.id)}/close`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ reason: motivo.trim() }),
      });
      if (!res) return;
      if (await pedirReautenticacion(res)) return;
      if (!res.ok) {
        const cuerpo = (await res.json().catch(() => ({}))) as CuerpoSinRooms;
        setFallo(
          motivoSinRooms(cuerpo, t, 'persona') ??
            (cuerpo.code === 'in_other_organization'
              ? th('herr.baja.otraOrg')
              : res.status === 409
                ? th(ultimaPropietaria ? 'herr.baja.ultima' : 'herr.baja.yaCerrada')
                : motivoDeStatus(res.status, th)),
        );
        return;
      }
      const { restorable_until } = (await res.json()) as { restorable_until?: string };
      toast.notify({
        tone: 'success',
        title: th('herr.baja.hecha', { email: persona.email }),
        ...(restorable_until
          ? {
              description: th('herr.baja.hasta', {
                when: formatDateTime(locale, restorable_until),
              }),
            }
          : {}),
      });
      onCerrada();
    } catch {
      setFallo(motivoDeStatus(0, th));
    } finally {
      setCerrando(false);
    }
  }

  if (!abierto) {
    return (
      <Button
        variant="danger-ghost"
        size="sm"
        onClick={() => {
          setAbierto(true);
          requestAnimationFrame(() => document.getElementById('cerrar-motivo')?.focus());
        }}
      >
        {th('herr.baja.accion')}
      </Button>
    );
  }
  return (
    <div role="group" aria-labelledby="cerrar-titulo" class="flex flex-col gap-2">
      <p id="cerrar-titulo" class="text-text text-sm font-medium">
        {th('herr.baja.pregunta', { email: persona.email })}
      </p>
      <p class="text-text-muted text-sm">{th('herr.baja.explica')}</p>
      {children}
      <FieldGroup
        label={th('herr.baja.motivo')}
        htmlFor="cerrar-motivo"
        help={th('herr.baja.motivoAyuda')}
        required
      >
        <Textarea
          id="cerrar-motivo"
          rows={2}
          maxLength={MAX_MOTIVO_BAJA}
          value={motivo}
          onInput={(e) => setMotivo(e.currentTarget.value)}
        />
      </FieldGroup>
      {sesion.aviso}
      {fallo ? (
        <p class="text-danger-text text-sm" role="alert">
          {fallo}
        </p>
      ) : null}
      <div class="flex gap-2">
        <Button
          variant="danger"
          size="sm"
          loading={cerrando}
          disabled={!motivo.trim()}
          onClick={() => void cerrar()}
        >
          {th('herr.baja.accion')}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          disabled={cerrando}
          onClick={() => {
            setAbierto(false);
            setFallo('');
            sesion.olvidar();
          }}
        >
          {t('common.cancel')}
        </Button>
      </div>
    </div>
  );
}
