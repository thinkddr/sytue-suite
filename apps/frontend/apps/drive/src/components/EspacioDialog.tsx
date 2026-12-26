/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué ocupa más y qué está repetido. Se calcula aquí con las filas de la bóveda (tamaño y
 * huella): ni se descifra un fichero ni sale nada de este dispositivo. Nada se borra solo:
 * lo repetido viene marcado, siempre queda uno de cada grupo, y a la papelera va tras
 * preguntar. Pareja de `espacio_dialogo.go`.
 */
import { useEffect, useMemo, useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  EmptyState,
  Modal,
  ProgressBar,
  SegmentedControl,
  Spinner,
  formatBytes,
} from '@sytue/ui';
import type { DriveResource } from '@sytue/api-clients';
import { useI18n } from '@sytue/i18n/preact';
import { usePrivateDrive } from '../client/private-browser.js';
import { useT, type DriveMessageKey } from '../i18n';
import { duplicadosDe, repartoDe, type Ocupante, type TipoArchivo } from '../lib/espacio.js';
import { ubicacionLegible } from './DetailsDialog.js';
import { FileIcon, formatDate } from './FileBrowser.js';

const ROTULO: Record<TipoArchivo, DriveMessageKey> = {
  carpetas: 'files.type.folders',
  documentos: 'files.type.documents',
  pdf: 'files.type.pdf',
  imagenes: 'files.type.images',
  media: 'files.type.media',
  otros: 'files.type.other',
};

export type VistaEspacio = 'espacio' | 'duplicados';

export function EspacioDialog({
  inicial,
  revision,
  onClose,
  onMostrar,
  onPapelera,
}: {
  inicial: VistaEspacio;
  /** Cambia cuando cambia la bóveda: se vuelve a mirar. */
  revision: number;
  onClose: () => void;
  onMostrar: (item: DriveResource) => void;
  onPapelera: (items: DriveResource[]) => void;
}) {
  const data = usePrivateDrive(),
    { locale } = useI18n(),
    t = useT(locale);
  const [vista, setVista] = useState(inicial),
    [ficheros, setFicheros] = useState<Ocupante[] | null>(null),
    [fallo, setFallo] = useState(false),
    [intento, setIntento] = useState(0);
  const [marcados, setMarcados] = useState<ReadonlySet<string>>(() => new Set());
  useEffect(() => {
    const controller = new AbortController();
    setFallo(false);
    setFicheros(null);
    void data
      .ficheros(controller.signal)
      .then((x) => {
        if (controller.signal.aborted) return;
        setFicheros(x);
        setMarcados(new Set(duplicadosDe(x).flatMap((g) => g.slice(1).map((f) => f.id!))));
      })
      .catch(() => {
        if (!controller.signal.aborted) setFallo(true);
      });
    return () => controller.abort();
  }, [data, revision, intento]);
  const reparto = useMemo(() => repartoDe(ficheros ?? []), [ficheros]),
    grupos = useMemo(() => duplicadosDe(ficheros ?? []), [ficheros]);
  const elegidos = grupos.flat().filter((f) => f.id && marcados.has(f.id)),
    bytes = elegidos.reduce((n, f) => n + (f.size ?? 0), 0);
  const fila = (f: Ocupante, antes?: preact.ComponentChildren) => (
    <li key={f.id} class="flex items-center gap-3 py-2">
      {antes}
      <FileIcon resource={f} size={32} />
      <span class="min-w-0 flex-1">
        <button
          type="button"
          class="text-text sytue-focus-ring block max-w-full truncate rounded-sm text-left text-base font-medium hover:underline pointer-coarse:min-h-[max(44px,2.75rem)]"
          title={f.name}
          onClick={() => onMostrar(f)}
        >
          {f.name}
        </button>
        <span class="sytue-meta block truncate" title={ubicacionLegible(t, f.path)}>
          {[ubicacionLegible(t, f.path), formatDate(locale, f.modifiedAt)]
            .filter(Boolean)
            .join(' · ')}
        </span>
      </span>
      <span class="text-text-muted shrink-0 text-sm tabular-nums">
        {formatBytes(locale, f.size ?? 0)}
      </span>
    </li>
  );
  return (
    <Modal
      open
      size="lg"
      onClose={onClose}
      title={t(vista === 'espacio' ? 'files.menu.space' : 'files.menu.duplicates')}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('details.close')}
          </Button>
          {vista === 'duplicados' && grupos.length > 0 ? (
            <Button
              variant="danger"
              disabled={elegidos.length === 0}
              onClick={() => onPapelera(elegidos)}
            >
              {t('files.duplicates.trash', { count: elegidos.length })}
            </Button>
          ) : null}
        </>
      }
    >
      <SegmentedControl
        aria-label={t('files.menu.space')}
        rejilla={2}
        opciones={[
          { valor: 'espacio', rotulo: t('files.menu.space') },
          { valor: 'duplicados', rotulo: t('files.menu.duplicates') },
        ]}
        valor={vista}
        onChange={setVista}
      />
      {fallo ? (
        <EmptyState
          class="py-6"
          tone="error"
          title={t('files.space.failed')}
          action={
            <Button variant="secondary" size="sm" onClick={() => setIntento((n) => n + 1)}>
              {t('files.retry')}
            </Button>
          }
        />
      ) : !ficheros ? (
        <p class="text-text-muted flex items-center gap-2 py-8" role="status">
          <Spinner size={18} />
          {t('files.space.loading')}
        </p>
      ) : ficheros.length === 0 ? (
        <EmptyState class="py-6" spot="emptyDrive" title={t('files.space.empty')} />
      ) : vista === 'espacio' ? (
        <>
          <p class="text-text mt-4 text-lg font-semibold tabular-nums">
            {t('files.space.total', { size: formatBytes(locale, reparto.total) })}
          </p>
          <h3 class="sytue-overline text-text-subtle mt-4">{t('files.space.byType')}</h3>
          <ul class="mt-2 space-y-3">
            {reparto.tipos.map((r) => (
              <li key={r.tipo}>
                <p class="text-text flex justify-between gap-3 text-sm">
                  <span>
                    {t(ROTULO[r.tipo])}{' '}
                    <span class="text-text-subtle">
                      · {t('details.files', { count: r.cuantos })}
                    </span>
                  </span>
                  <span class="tabular-nums">{formatBytes(locale, r.bytes)}</span>
                </p>
                <ProgressBar
                  class="mt-1"
                  label={t(ROTULO[r.tipo])}
                  value={reparto.total > 0 ? r.bytes / reparto.total : 0}
                />
              </li>
            ))}
          </ul>
          {reparto.mayores.length > 0 ? (
            <>
              <h3 class="sytue-overline text-text-subtle mt-6">{t('files.space.largest')}</h3>
              <ul class="divide-border divide-y">{reparto.mayores.map((f) => fila(f))}</ul>
            </>
          ) : null}
        </>
      ) : grupos.length === 0 ? (
        <EmptyState class="py-6" spot="emptySearch" title={t('files.duplicates.empty')} />
      ) : (
        <>
          <p class="text-text-muted mt-4 text-base leading-relaxed">{t('files.duplicates.body')}</p>
          <p class="text-text mt-2 text-base font-semibold tabular-nums" role="status">
            {t('files.duplicates.savings', { size: formatBytes(locale, bytes) })}
          </p>
          {grupos.map((g) => {
            const sueltos = g.filter((f) => !marcados.has(f.id!)).length;
            return (
              <section key={g[0]!.checksum} class="mt-4" data-drive-duplicados>
                <h3 class="sytue-overline text-text-subtle">
                  {t('files.duplicates.group', {
                    count: g.length,
                    size: formatBytes(locale, g[0]!.size ?? 0),
                  })}
                </h3>
                <ul class="divide-border divide-y">
                  {g.map((f) =>
                    fila(
                      f,
                      <Checkbox
                        aria-label={t('files.select', { name: f.path })}
                        checked={marcados.has(f.id!)}
                        // El último que queda no se puede marcar: siempre se conserva uno.
                        disabled={sueltos === 1 && !marcados.has(f.id!)}
                        class="border-border-strong accent-primary h-4 w-4 shrink-0 cursor-pointer rounded-sm disabled:cursor-default pointer-coarse:h-6 pointer-coarse:w-6"
                        onChange={() =>
                          setMarcados((antes) => {
                            const next = new Set(antes);
                            if (!next.delete(f.id!)) next.add(f.id!);
                            return next;
                          })
                        }
                      />,
                    ),
                  )}
                </ul>
              </section>
            );
          })}
        </>
      )}
    </Modal>
  );
}
