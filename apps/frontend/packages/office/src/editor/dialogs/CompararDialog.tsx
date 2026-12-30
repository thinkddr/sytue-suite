/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Comparar documentos» de Docus: el documento abierto contra una versión suya, otro documento o un
 * fichero. La comparación la hace el servicio (`comparar.go`, la misma función que la app nativa) y
 * lo que devuelve es este documento con las diferencias como cambios pendientes: se aceptan o se
 * rechazan en el panel de revisión, con lo de siempre, y Ctrl+Z lo deja como estaba.
 *
 * El gemelo de Fyne es `Contexto.AbrirComparar` (apps/fyne/editor/comparar.go).
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import {
  Button,
  EmptyState,
  FieldGroup,
  Input,
  Modal,
  SegmentedControl,
  Select,
  Switch,
  useToast,
} from '@sytue/ui';
import { formatDateTime } from '@sytue/i18n';
import { stripEmbedLive } from '../canvas/embedDom';
import { currentAuthor, getEditorRoot, ponerComparacion } from '../canvas/exec';
import { quitarTabulaciones } from '../canvas/tabulaciones';
import { readTrackFlag } from '../trackchanges';
import type { EditorContext } from '../types';

type Con = 'version' | 'document' | 'file';

/** Lo que importa el servicio como documento de texto (`office/model/import.go`). */
const DE_TEXTO = '.docx,.dotx,.odt,.ott,.txt,.md,.markdown,.html,.htm,.pages';

interface OtroDocumento {
  id: string;
  title: string;
}

async function leer<T>(respuesta: Promise<Response>): Promise<T> {
  const r = await respuesta;
  if (!r.ok) throw new Error(`compare ${r.status}`);
  return (await r.json()) as T;
}

async function contenidoDeDocumento(id: string): Promise<string> {
  const { state } = await leer<{ state: { registers: Record<string, { value?: unknown }> } }>(
    fetch(`/api/state?id=${encodeURIComponent(id)}`),
  );
  const valor = state.registers['doc:html']?.value;
  return typeof valor === 'string' ? readTrackFlag(valor).html : '';
}

async function contenidoDeFichero(fichero: File): Promise<string> {
  const { kind, content } = await leer<{ kind: string; content: string }>(
    fetch(`/api/import?name=${encodeURIComponent(fichero.name)}`, {
      method: 'POST',
      headers: { 'content-type': 'application/octet-stream' },
      body: fichero,
    }),
  );
  if (kind !== 'document') throw new Error('compare kind');
  return readTrackFlag(content).html;
}

/** Los documentos de texto con los que comparar, sin el abierto. */
function useDocumentos(pedir: boolean, busca: string, menos: string): OtroDocumento[] {
  const [lista, setLista] = useState<OtroDocumento[]>([]);
  useEffect(() => {
    if (!pedir) return;
    const corte = new AbortController();
    const espera = window.setTimeout(() => {
      const q = busca.trim() ? `&q=${encodeURIComponent(busca.trim())}` : '';
      leer<{ documents?: OtroDocumento[] | null }>(
        fetch(`/api/documents?kind=document${q}`, { signal: corte.signal }),
      )
        .then((r) => setLista((r.documents ?? []).filter((d) => d.id !== menos)))
        .catch(() => undefined); // sin red se queda la lista que hubiera
    }, 200);
    return () => {
      window.clearTimeout(espera);
      corte.abort();
    };
  }, [pedir, busca, menos]);
  return lista;
}

export function CompararDialog({
  ctx,
  onClose,
}: {
  ctx: EditorContext;
  onClose: () => void;
}): JSX.Element {
  const t = ctx.t;
  const toast = useToast();
  const [con, setCon] = useState<Con>('version');
  const [version, setVersion] = useState('');
  const [busca, setBusca] = useState('');
  const [documento, setDocumento] = useState('');
  const [fichero, setFichero] = useState<File | null>(null);
  // Sin tocarlos, lo que suele querer decir cada caso: una versión es de antes y otro documento
  // trae los cambios; de un fichero no se mira el formato, que al ir y volver siempre cambia algo.
  const [esOriginal, setEsOriginal] = useState<boolean | null>(null);
  const [conFormato, setConFormato] = useState<boolean | null>(null);
  const [ocupado, setOcupado] = useState(false);
  const documentos = useDocumentos(con === 'document', busca, ctx.doc.id);
  const original = esOriginal ?? con !== 'version';
  const formato = conFormato ?? con !== 'file';

  useEffect(() => {
    void ctx.loadVersions().catch(() => undefined);
    // Una vez, al abrir.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const laVersion = version || (ctx.versions[0]?.id ?? '');
  const elDocumento = documentos.some((d) => d.id === documento)
    ? documento
    : (documentos[0]?.id ?? '');
  const listo = { version: laVersion !== '', document: elDocumento !== '', file: fichero !== null }[
    con
  ];

  const comparar = async (): Promise<void> => {
    const root = getEditorRoot();
    if (!root) return;
    const otro =
      con === 'version'
        ? { version_id: laVersion }
        : {
            other: await (con === 'document'
              ? contenidoDeDocumento(elDocumento)
              : contenidoDeFichero(fichero!)),
          };
    const { html, changes } = await leer<{ html: string; changes: number }>(
      fetch(`/api/versions?id=${encodeURIComponent(ctx.doc.id)}&compare=1`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({
          html: quitarTabulaciones(stripEmbedLive(root.innerHTML)),
          ...otro,
          open_is_original: original,
          formatting: formato,
          author: currentAuthor().name,
        }),
      }),
    );
    onClose();
    if (changes === 0) {
      toast.notify({ tone: 'info', title: t('compare.none') });
      return;
    }
    ponerComparacion(html);
    ctx.setUi({ panel: 'revision' });
    toast.notify({ tone: 'success', title: t('compare.done', { count: changes }) });
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={t('compare.title')}
      size="md"
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('action.cancel')}
          </Button>
          <Button
            disabled={!listo || ocupado || ctx.connection === 'offline'}
            onClick={() => {
              setOcupado(true);
              comparar()
                .catch(() => toast.notify({ tone: 'danger', title: t('compare.error') }))
                .finally(() => setOcupado(false));
            }}
          >
            {t('compare.run')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4" aria-busy={ocupado}>
        <p class="text-text-muted text-sm">{t('compare.hint')}</p>
        <div class="flex flex-col gap-1.5">
          <span id="sytue-comparar-con" class="text-sm font-medium">
            {t('compare.with')}
          </span>
          <SegmentedControl<Con>
            etiquetadoPor="sytue-comparar-con"
            valor={con}
            onChange={setCon}
            opciones={[
              { valor: 'version', rotulo: t('compare.version') },
              { valor: 'document', rotulo: t('compare.document') },
              { valor: 'file', rotulo: t('compare.file') },
            ]}
          />
        </div>
        {con === 'version' &&
          (ctx.versions.length === 0 ? (
            <EmptyState compact title={t('versions.empty')} />
          ) : (
            <Select
              aria-label={t('compare.version')}
              value={laVersion}
              onChange={(e) => setVersion(e.currentTarget.value)}
            >
              {ctx.versions.map((v) => (
                <option key={v.id} value={v.id}>
                  {`${v.label || t('versions.untitled')} — ${formatDateTime(
                    ctx.locale,
                    v.created_at,
                    {
                      dateStyle: 'short',
                      timeStyle: 'short',
                    },
                  )}`}
                </option>
              ))}
            </Select>
          ))}
        {con === 'document' && (
          <div class="flex flex-col gap-2">
            <Input
              type="search"
              aria-label={t('compare.search')}
              placeholder={t('compare.search')}
              value={busca}
              onInput={(e) => setBusca(e.currentTarget.value)}
            />
            <Select
              aria-label={t('compare.document')}
              value={elDocumento}
              disabled={documentos.length === 0}
              onChange={(e) => setDocumento(e.currentTarget.value)}
            >
              {documentos.map((d) => (
                <option key={d.id} value={d.id}>
                  {d.title}
                </option>
              ))}
            </Select>
          </div>
        )}
        {con === 'file' && (
          <Input
            type="file"
            aria-label={t('compare.file')}
            accept={DE_TEXTO}
            onChange={(e) => setFichero(e.currentTarget.files?.[0] ?? null)}
          />
        )}
        <FieldGroup htmlFor="sytue-comparar-es" label={t('compare.thisIs')}>
          <Select
            id="sytue-comparar-es"
            value={original ? 'original' : 'revisado'}
            onChange={(e) => setEsOriginal(e.currentTarget.value === 'original')}
          >
            <option value="revisado">{t('compare.revised')}</option>
            <option value="original">{t('compare.original')}</option>
          </Select>
        </FieldGroup>
        <Switch
          label={t('compare.formatting')}
          checked={formato}
          onChange={(e) => setConFormato(e.currentTarget.checked)}
        />
      </div>
    </Modal>
  );
}
