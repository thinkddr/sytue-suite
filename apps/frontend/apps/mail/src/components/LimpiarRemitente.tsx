/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Limpiar lo de este remitente»: cuántos mensajes suyos hay en Recibidos y a dónde van, al
 * Archivo o a la papelera, nunca borrados del todo. Solo los suyos: en una conversación con
 * más gente, lo que escribieron los demás se queda.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, Checkbox, Modal, Spinner } from '@sytue/ui';
import type { EmailSummary } from '../client/mailApi.js';
import type { T } from '../i18n/index.js';
import { usePrivateMailApi } from '../client/privateMailApi.js';
import { idsDelRemitente } from '../lib/conversacion.js';
import { AvisoConReintento } from './AvisoConReintento.js';
import { OPCIONES_BUSQUEDA_VACIAS, componerConsulta } from './utils.js';

const PAGINA = 50;
const PAGINAS = 20;

export function LimpiarRemitente({
  t,
  direccion,
  entradaId,
  onArchivar,
  onTirar,
  onClose,
}: {
  t: T;
  /** De quién; null, cerrado. */
  direccion: string | null;
  /** El id de Recibidos. */
  entradaId: string;
  /** null: no hay esa carpeta a la que mover. */
  onArchivar: ((ids: string[]) => void) | null;
  onTirar: ((ids: string[]) => void) | null;
  onClose: () => void;
}): JSX.Element {
  const { searchEmails } = usePrivateMailApi();
  const [mensajes, setMensajes] = useState<EmailSummary[] | null>(null);
  const [hayMas, setHayMas] = useState(false);
  const [fallo, setFallo] = useState(false);
  const [intento, setIntento] = useState(0);
  const [conservar, setConservar] = useState(true);

  useEffect(() => {
    setConservar(true);
  }, [direccion]);
  useEffect(() => {
    if (!direccion) return;
    let vigente = true;
    setMensajes(null);
    setFallo(false);
    const consulta = componerConsulta({ ...OPCIONES_BUSQUEDA_VACIAS, de: direccion });
    void (async () => {
      const vistos = new Map<string, EmailSummary>();
      let llena = true;
      for (let p = 0; p < PAGINAS && llena; p++) {
        const { emails } = await searchEmails(consulta, { limit: PAGINA, position: p * PAGINA });
        if (!vigente) return;
        for (const e of emails) vistos.set(e.id, e);
        llena = emails.length === PAGINA;
      }
      setHayMas(llena);
      setMensajes([...vistos.values()]);
    })().catch(() => vigente && setFallo(true));
    return () => {
      vigente = false;
    };
  }, [direccion, intento, searchEmails]);

  const ids = (dejarUno: boolean): string[] =>
    idsDelRemitente(
      (mensajes ?? []).map((m) => ({
        id: m.id,
        de: m.from[0]?.email ?? '',
        buzon: m.mailboxId ?? '',
        fecha: m.receivedAt,
      })),
      direccion ?? '',
      entradaId,
      dejarUno,
    );
  const suyos = ids(false).length;
  const elegidos = ids(conservar);
  const boton = (rotulo: string, mover: ((ids: string[]) => void) | null, principal: boolean) =>
    mover ? (
      <Button
        variant={principal ? 'primary' : 'secondary'}
        disabled={elegidos.length === 0}
        onClick={() => {
          onClose();
          mover(elegidos);
        }}
      >
        {rotulo}
      </Button>
    ) : null;
  return (
    <Modal
      open={direccion !== null}
      onClose={onClose}
      title={t('cleanup.title', { sender: direccion ?? '' })}
      size="sm"
      footer={
        <>
          {boton(t('action.trash'), onTirar, false)}
          {boton(t('action.archive'), onArchivar, true)}
        </>
      }
    >
      <div class="flex flex-col gap-4">
        {fallo ? (
          <AvisoConReintento
            t={t}
            texto={t('list.errorTitle')}
            alReintentar={() => setIntento((n) => n + 1)}
          />
        ) : (
          <p class="text-text flex items-center gap-2 text-sm" role="status">
            {mensajes === null ? <Spinner size={16} label="" /> : null}
            {mensajes === null
              ? t('cleanup.counting')
              : suyos === 0
                ? t('cleanup.none')
                : t('cleanup.found', { count: hayMas ? `${suyos}+` : suyos })}
          </p>
        )}
        <Checkbox
          label={t('cleanup.keepLatest')}
          checked={conservar}
          disabled={mensajes === null || suyos === 0}
          onChange={(e) => setConservar(e.currentTarget.checked)}
        />
      </div>
    </Modal>
  );
}
