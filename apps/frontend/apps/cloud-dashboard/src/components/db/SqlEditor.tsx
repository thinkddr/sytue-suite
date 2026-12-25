/**
 * SqlEditor — editor SQL de Sytue DB Studio (estilo Supabase con diseño Sytue).
 * Editor de texto monoespaciado con resaltado básico de palabras clave (overlay),
 * snippets rápidos, ejecución (Ctrl/Cmd+Enter) y tabla de resultados con tiempo
 * de ejecución. En demo evalúa SELECT contra el seed; en producción ejecuta en
 * la Sytue DevX API contra el Postgres del proyecto. docs/CONVENTIONS.md §14.
 */
import { useMemo, useRef, useState } from 'preact/hooks';
import { Badge, Button, Card, CardBody, Icon, InlineHelp, Kbd, Select, Table } from '@sytue/ui';
import type { TableColumn } from '@sytue/ui';
import { descargarTexto } from '@sytue/ui/browser/descargar';
import type { SqlResult } from '../../lib/types.js';
import type { T } from '../../i18n/index.js';
import { cellToString } from '../../lib/format.js';
import { BffError, codigoDelBff, motivoDelFallo } from '../../lib/bff-client.js';
import { anotar, type Dueno } from '../../lib/consultas.js';
import { resultadoEnCsv, resultadoEnJson } from '../../lib/descargas.js';
import MisConsultas from './MisConsultas.js';

/**
 * Consultas de ejemplo. La ETIQUETA se traduce; el SQL no, porque los nombres de
 * tabla son identificadores del esquema (los del seed de demostración), no prosa.
 */
function snippets(t: T): { label: string; sql: string }[] {
  return [
    {
      label: t('db.sql.snippet.customers'),
      sql: 'select id, email, nombre, creado_en\nfrom public.clientes\nlimit 20;',
    },
    {
      label: t('db.sql.snippet.orders'),
      sql: 'select id, cliente_id, total_cent, estado\nfrom public.pedidos\nlimit 20;',
    },
    {
      label: t('db.sql.snippet.products'),
      sql: 'select sku, nombre, precio_cent, stock\nfrom public.productos;',
    },
  ];
}

const fallido = (error: string): SqlResult => ({
  columns: [],
  rows: [],
  rowCount: 0,
  elapsedMs: 0,
  error,
});

export default function SqlEditor({
  project,
  dueno,
  t,
}: {
  project: string;
  /** De quién son el historial y las consultas guardadas. */
  dueno: Dueno;
  t: T;
}) {
  const SNIPPETS = snippets(t);
  const [sql, setSql] = useState(SNIPPETS[0]!.sql);
  const [result, setResult] = useState<(SqlResult & { live?: boolean }) | null>(null);
  /** El plan de la última consulta explicada. Se quita al ejecutar otra. */
  const [plan, setPlan] = useState<SqlResult | null>(null);
  const [running, setRunning] = useState(false);
  const [explaining, setExplaining] = useState(false);
  const [mias, setMias] = useState(false);
  const taRef = useRef<HTMLTextAreaElement>(null);

  async function execute() {
    if (running || explaining) return;
    setRunning(true);
    setPlan(null);
    // BFF: POST /api/db/query -> Sytue DevX API /projects/:slug/db/query (rol
    // acotado, solo lectura por defecto). Fallback a demo en el servidor si no
    // hay backend vivo. El token nunca viaja al cliente.
    try {
      const res = await fetch('/api/db/query', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ project, sql }),
      });
      if (!res.ok) {
        const code = codigoDelBff(await res.json().catch(() => null));
        const motivo = motivoDelFallo(t, new BffError(res.status, code));
        setResult(fallido(`${t('db.sql.fail')} ${motivo}`));
        return;
      }
      setResult((await res.json()) as SqlResult & { live?: boolean });
      // También la que da error de sintaxis: es la que se quiere volver a traer.
      anotar(dueno, sql);
    } catch {
      setResult(fallido(t('db.sql.networkFail')));
    } finally {
      setRunning(false);
    }
  }

  /** Pide el plan. Lo decide el servidor: aquí no se antepone nada a la consulta. */
  async function explain() {
    if (running || explaining) return;
    setExplaining(true);
    setPlan(null);
    try {
      const res = await fetch('/api/db/explain', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ project, sql }),
      });
      if (!res.ok) {
        const code = codigoDelBff(await res.json().catch(() => null));
        setPlan(
          fallido(
            // Los dos fallos que son propios de explicar: la consulta no tiene plan, o el
            // servicio es anterior a esta función y no conoce la ruta.
            res.status === 400
              ? t('db.explain.invalid')
              : res.status === 404 || res.status === 503
                ? t('db.explain.unavailable')
                : motivoDelFallo(t, new BffError(res.status, code)),
          ),
        );
        return;
      }
      setPlan((await res.json()) as SqlResult);
    } catch {
      setPlan(fallido(t('db.sql.networkFail')));
    } finally {
      setExplaining(false);
    }
  }

  function onKeyDown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
      e.preventDefault();
      void execute();
      return;
    }
    // Vía de escape del teclado (WCAG 2.1.2): Escape saca el foco del textarea,
    // así el siguiente Tab mueve el foco fuera en vez de insertar indentación.
    if (e.key === 'Escape') {
      taRef.current?.blur();
      return;
    }
    // Solo el Tab simple inserta indentación (y mantiene el foco). Shift+Tab NO
    // se intercepta: debe poder salir hacia atrás, o el editor sería una trampa.
    if (e.key === 'Tab' && !e.shiftKey) {
      e.preventDefault();
      const ta = taRef.current;
      if (!ta) return;
      const start = ta.selectionStart ?? 0;
      const end = ta.selectionEnd ?? 0;
      const next = `${sql.slice(0, start)}  ${sql.slice(end)}`;
      setSql(next);
      requestAnimationFrame(() => {
        ta.selectionStart = ta.selectionEnd = start + 2;
      });
    }
  }

  const resultColumns: TableColumn<Record<string, unknown>>[] = useMemo(() => {
    if (!result) return [];
    return result.columns.map((c) => ({
      key: c,
      header: c,
      cell: (row) => {
        const v = row[c];
        if (v === null || v === undefined) return <span class="text-text-subtle italic">NULL</span>;
        return <span class="font-mono text-sm">{cellToString(v)}</span>;
      },
    }));
  }, [result]);

  return (
    <div class="flex flex-col gap-3">
      {/* Barra de snippets */}
      <div class="flex flex-wrap items-center gap-2">
        <Select
          aria-label={t('db.sql.insertLabel')}
          class="w-56"
          value=""
          onChange={(e) => {
            const idx = Number(e.currentTarget.value);
            if (!Number.isNaN(idx) && SNIPPETS[idx]) setSql(SNIPPETS[idx].sql);
          }}
        >
          <option value="" disabled>
            {t('db.sql.insert')}
          </option>
          {SNIPPETS.map((s, i) => (
            <option key={s.label} value={i}>
              {s.label}
            </option>
          ))}
        </Select>
        <Button
          variant="ghost"
          leadingIcon={<Icon name="clock" size={16} />}
          onClick={() => setMias(true)}
        >
          {t('db.saved.title')}
        </Button>
        <div class="ml-auto flex flex-wrap items-center gap-3">
          {/* Pista visual: las teclas van escondidas al lector (`Kbd`), y «para ejecutar»
              suelto no diría nada; el atajo se anuncia en el botón con `aria-keyshortcuts`. */}
          <span
            aria-hidden="true"
            class="text-text-subtle hidden items-center gap-1 text-sm sm:inline-flex"
          >
            <Kbd>Ctrl/Cmd</Kbd>
            <span>+</span>
            <Kbd>Enter</Kbd>
            <span class="ml-1">{t('db.sql.runHint')}</span>
          </span>
          <Button
            variant="secondary"
            loading={explaining}
            disabled={!sql.trim()}
            onClick={() => void explain()}
          >
            {t('db.explain')}
          </Button>
          <Button
            variant="primary"
            leadingIcon={<Icon name="chevronRight" size={16} />}
            loading={running}
            onClick={() => void execute()}
            aria-keyshortcuts="Control+Enter Meta+Enter"
          >
            {t('common.run')}
          </Button>
        </div>
      </div>

      {/* Editor */}
      <div class="border-border overflow-hidden rounded-lg border bg-[var(--sytue-neutral-950)]">
        <div class="flex items-center gap-2 border-b border-white/15 px-3 py-1.5 text-xs text-white/60">
          <Icon name="code" size={16} />
          {t('db.sql.file')}
        </div>
        <textarea
          ref={taRef}
          value={sql}
          spellcheck={false}
          autocomplete="off"
          autocapitalize="off"
          onKeyDown={onKeyDown}
          onInput={(e) => setSql(e.currentTarget.value)}
          aria-label={t('db.sql.editorLabel')}
          class="block h-56 w-full resize-y bg-transparent px-4 py-3 font-mono text-sm leading-relaxed text-white/90 outline-none placeholder:text-white/30"
          placeholder={t('db.sql.placeholder')}
        />
      </div>

      {mias ? (
        <MisConsultas
          de={dueno}
          sql={sql}
          t={t}
          onElegir={(q) => {
            setSql(q);
            setMias(false);
          }}
          onClose={() => setMias(false)}
        />
      ) : null}

      {plan ? (
        <Card>
          <CardBody class="flex flex-col gap-3">
            <div>
              <h2 class="text-text font-semibold">{t('db.explain.title')}</h2>
              <p class="text-text-muted text-sm">{t('db.explain.note')}</p>
            </div>
            {plan.error ? (
              <InlineHelp tone="danger">
                <span class="text-danger-text break-words">{plan.error}</span>
              </InlineHelp>
            ) : (
              <pre
                // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- un cuadro con desplazamiento propio necesita el foco para recorrerse con las flechas
                tabIndex={0}
                role="region"
                aria-label={t('db.explain.title')}
                class="sytue-focus-ring-inset overflow-x-auto rounded-md bg-[var(--sytue-neutral-950)] p-3 font-mono text-sm leading-relaxed text-white/90"
              >
                {plan.rows.map((f) => cellToString(f[plan.columns[0] ?? ''])).join('\n')}
              </pre>
            )}
          </CardBody>
        </Card>
      ) : null}

      {/* Resultados */}
      {result ? (
        <Card>
          <CardBody class="flex flex-col gap-3">
            <div class="flex flex-wrap items-center gap-2">
              {result.error ? (
                <Badge tone="danger">{t('common.error')}</Badge>
              ) : (
                <Badge tone="success" class="tabular-nums">
                  {t('db.rows', { count: result.rowCount })}
                </Badge>
              )}
              <Badge tone="neutral" class="tabular-nums">
                {t('common.ms', { count: result.elapsedMs })}
              </Badge>
              {result.live === false ? (
                <Badge tone="warning">{t('toast.demoMode.title')}</Badge>
              ) : null}
              {result.notice ? <span class="text-text-muted text-sm">{result.notice}</span> : null}
              {result.truncated ? (
                <span class="text-text-muted text-sm">{t('db.sql.truncated')}</span>
              ) : null}
              {!result.error && result.rows.length > 0 ? (
                <div class="ml-auto flex flex-wrap items-center gap-2">
                  <span class="text-text-muted text-sm">{t('db.sql.download.note')}</span>
                  <Button
                    variant="ghost"
                    size="sm"
                    aria-label={t('storage.download.aria', { key: 'CSV' })}
                    onClick={() =>
                      descargarTexto(`${project}-sql.csv`, resultadoEnCsv(result), 'text/csv')
                    }
                  >
                    CSV
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    aria-label={t('storage.download.aria', { key: 'JSON' })}
                    onClick={() =>
                      descargarTexto(
                        `${project}-sql.json`,
                        resultadoEnJson(result),
                        'application/json',
                      )
                    }
                  >
                    JSON
                  </Button>
                </div>
              ) : null}
            </div>
            {result.error ? (
              // El error de la base de datos es monoespaciado (cita la consulta y la
              // columna): va por `children` en su color de error, sin forzar la caja.
              <InlineHelp tone="danger">
                {result.timedOut ? <span class="block">{t('db.sql.timedOut')}</span> : null}
                <span class="text-danger-text font-mono break-words">{result.error}</span>
              </InlineHelp>
            ) : result.columns.length > 0 ? (
              <Table
                columns={resultColumns}
                rows={result.rows}
                // Por posición: la primera columna se puede repetir, y con la misma clave se mezclaban
                // las celdas de dos filas.
                rowKey={(_, i) => `row-${i}`}
                caption={t('db.sql.caption')}
                emptyContent={t('db.sql.noRows')}
              />
            ) : null}
          </CardBody>
        </Card>
      ) : (
        <p class="text-text-muted text-sm">{t('db.sql.idle')}</p>
      )}
    </div>
  );
}
