/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Importar un .ics de un fichero: se elige, se ve cuántos eventos trae, se dice a qué
 * calendario van y se guardan. No es «Suscribirse»: son eventos propios, que luego se
 * editan. Lo que ya estaba (mismo UID en ese calendario) no se pisa ni se duplica, así
 * que repetir una importación que se cortó a medias la termina.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, FieldGroup, Icon, Modal, Select, enTandas, useToast } from '@sytue/ui';
import { HttpError } from '@sytue/api-clients';
import { restoreEvent, type Calendar } from '../client/calendarApi.js';
import { MAX_ICS_IMPORTADO, eventosDeFichero, type EventoDeFichero } from '../lib/importarIcs.js';
import type { T } from '../i18n/index.js';

export function ImportarIcs({
  t,
  open,
  calendars,
  porDefecto,
  onClose,
  onImported,
}: {
  t: T;
  open: boolean;
  /** Los calendarios en los que se puede escribir. */
  calendars: readonly Calendar[];
  /** La URL del que sale elegido. */
  porDefecto?: string | undefined;
  onClose: () => void;
  onImported: () => void;
}): JSX.Element {
  const toast = useToast();
  const ficheroRef = useRef<HTMLInputElement | null>(null);
  const [nombre, setNombre] = useState('');
  const [eventos, setEventos] = useState<EventoDeFichero[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [destino, setDestino] = useState('');
  const [hechos, setHechos] = useState<number | null>(null);
  const importando = hechos !== null;

  useEffect(() => {
    if (!open) return;
    setNombre('');
    setEventos(null);
    setError(null);
    setHechos(null);
    setDestino(porDefecto ?? calendars[0]?.url ?? '');
    // Solo al abrir: si llegan calendarios nuevos no se le cambia el destino a nadie.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  async function leer(input: HTMLInputElement): Promise<void> {
    const f = input.files?.[0];
    // Vacío otra vez: elegir el mismo fichero tras corregirlo vuelve a leerlo.
    input.value = '';
    if (!f) return;
    setNombre(f.name);
    setEventos(null);
    if (f.size > MAX_ICS_IMPORTADO) {
      setError(t('import.tooBig'));
      return;
    }
    const leidos = eventosDeFichero(await f.text().catch(() => ''));
    setError(leidos.length ? null : t('import.empty'));
    setEventos(leidos.length ? leidos : null);
  }

  async function importar(): Promise<void> {
    if (!eventos || !destino || importando) return;
    setHechos(0);
    const base = destino.replace(/\/$/, '');
    let yaEstaban = 0;
    const { hechos: nuevos, fallidos } = await enTandas(eventos, async (ev) => {
      try {
        await restoreEvent(`${base}/${encodeURIComponent(ev.uid)}.ics`, ev.ical);
      } catch (e) {
        // El PUT va con `If-None-Match: *`: 409 o 412 es que ese evento ya está aquí.
        if (!(e instanceof HttpError) || (e.status !== 409 && e.status !== 412)) throw e;
        yaEstaban++;
      } finally {
        setHechos((n) => (n ?? 0) + 1);
      }
    });
    setHechos(null);
    const importados = nuevos.length - yaEstaban;
    const detalle = [
      yaEstaban ? t('import.skipped', { count: yaEstaban }) : '',
      fallidos.length ? t('import.failed', { count: fallidos.length }) : '',
    ].filter(Boolean);
    toast.notify({
      tone: fallidos.length ? 'warning' : 'success',
      title: t('import.done', { count: importados }),
      ...(detalle.length ? { description: detalle.join(' · ') } : {}),
    });
    if (importados) onImported();
    // Con fallos se queda abierto con los que faltan: «Importar» los reintenta.
    if (fallidos.length) setEventos(fallidos);
    else onClose();
  }

  return (
    <Modal
      open={open}
      // A medias no se cierra: dejaría de verse cuántos van.
      onClose={() => !importando && onClose()}
      title={t('import.title')}
      size="sm"
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={importando}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            disabled={!eventos || !destino}
            loading={importando}
            onClick={() => void importar()}
          >
            {t('import.action')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4">
        <input
          ref={ficheroRef}
          type="file"
          accept=".ics,.ical,text/calendar"
          class="hidden"
          aria-hidden="true"
          tabindex={-1}
          onChange={(e) => void leer(e.currentTarget)}
        />
        <div class="flex min-w-0 flex-wrap items-center gap-3">
          <Button
            variant="secondary"
            disabled={importando}
            leadingIcon={<Icon name="upload" size={16} />}
            onClick={() => ficheroRef.current?.click()}
          >
            {t('import.choose')}
          </Button>
          {nombre ? <span class="text-text-muted min-w-0 truncate text-sm">{nombre}</span> : null}
        </div>
        {error ? (
          <p role="alert" class="text-danger-text text-sm">
            {error}
          </p>
        ) : null}
        {eventos ? (
          <>
            <p role="status" class="text-text text-sm font-medium tabular-nums">
              {importando
                ? `${hechos} / ${eventos.length}`
                : t('import.found', { count: eventos.length })}
            </p>
            <FieldGroup label={t('import.target')} htmlFor="import-destino">
              <Select
                id="import-destino"
                value={destino}
                disabled={importando}
                onChange={(e) => setDestino(e.currentTarget.value)}
              >
                {calendars.map((c) => (
                  <option key={c.url} value={c.url}>
                    {c.displayName}
                  </option>
                ))}
              </Select>
            </FieldGroup>
          </>
        ) : null}
        <p class="sytue-meta">{t('import.noGuests')}</p>
      </div>
    </Modal>
  );
}
