/**
 * LogsPanel — registros y analítica del proyecto en lenguaje claro (estilo
 * Vercel). Dos pestañas que ya no se confunden: «Compilación» (el log del último
 * build, histórico, con búsqueda server-side ?q= sobre TODO el log) y «En vivo»
 * (los logs de RUNTIME del despliegue de producción, en streaming, con pausa y
 * auto-scroll). Filtro y resaltado compartidos. Solo @sytue/ui. docs/CONVENTIONS.md §14.
 */
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { VNode } from 'preact';
import {
  Badge,
  Button,
  Card,
  CardBody,
  Icon,
  InlineHelp,
  Input,
  SectionHeader,
  Select,
  Spinner,
  Tabs,
  useUltimo,
  VirtualList,
  withBase,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { LogLevel, LogLine, UsageMetric } from '../lib/types.js';
import type { T } from '../i18n/index.js';
import { useT } from '../i18n/index.js';
import {
  appendCapped,
  esperaParaReconectar,
  runtimeLine,
  seReintenta,
  takeLines,
  yaVistas,
} from '../lib/logstream.js';
import { r } from '../lib/rutas.js';
import { codigoDelBff } from '../lib/bff-client.js';
import DemoBanner from './DemoBanner.js';
import { contiene, rangos } from '@sytue/i18n';

/** Color del mensaje según nivel, derivado de los tokens sobre el fondo oscuro del visor. */
const levelTone: Record<LogLevel, string> = {
  info: 'text-white/85',
  // ≥ 4.5:1 sobre neutral-950 (AA texto pequeño); /50 se quedaba en ~3.5:1.
  debug: 'text-white/70',
  warn: 'text-[color-mix(in_srgb,var(--sytue-warning)_60%,white)]',
  error: 'text-[color-mix(in_srgb,var(--sytue-danger)_60%,white)]',
};

/** Techo del buffer en vivo: un servicio con tráfico escupe miles de líneas/minuto. */
const MAX_LIVE_LINES = 5000;
/** Cadencia de volcado del buffer a estado: agrupa ráfagas en un solo re-render. */
const FLUSH_MS = 300;
/** Una conexión que duró esto iba bien: si se corta, se vuelve enseguida. */
const CONEXION_SANA_MS = 10_000;

/**
 * Parte el mensaje en fragmentos resaltando cada coincidencia de `q`
 * (case-insensitive) con un <mark> de acento latón sobrio sobre el visor oscuro.
 * `q` vacío devuelve el texto tal cual. Todas las ocurrencias, sin regex.
 */
function highlightMatches(text: string, q: string): (string | VNode)[] {
  if (!q) return [text];
  const out: (string | VNode)[] = [];
  let i = 0;
  // Las mismas coincidencias que el filtro: sin mayúsculas ni acentos.
  for (const [idx, fin] of rangos(text, q)) {
    if (idx > i) out.push(text.slice(i, idx));
    out.push(
      <mark class="rounded-[2px] bg-[color-mix(in_srgb,var(--sytue-primary-400)_40%,transparent)] px-0.5 text-white">
        {text.slice(idx, fin)}
      </mark>,
    );
    i = fin;
  }
  if (i < text.length) out.push(text.slice(i));
  return out;
}

/**
 * Botón sobre el visor oscuro: el Button canónico asume superficie clara y no lee
 * ahí. Velos BLANCOS literales y no los del cromo: el visor es oscuro en los dos
 * temas, y los tokens del cromo son de tinta —se confundirían con el propio visor.
 * El foco visible lo aporta el anillo global (theme.css), que contrasta sobre el visor.
 */
function DarkButton({ children, onClick }: { children: string; onClick: () => void }) {
  return (
    <button
      type="button"
      class="rounded-control border border-white/15 px-3 py-1.5 font-sans text-sm font-semibold text-white/80 transition-colors hover:bg-white/10"
      onClick={onClick}
    >
      {children}
    </button>
  );
}

/**
 * Visor virtualizado compartido por las dos pestañas (build y runtime) y por el
 * log del primer build en el asistente de nuevo proyecto.
 */
export function LogViewer({
  lines,
  query,
  empty,
  stick,
  t,
}: {
  lines: LogLine[];
  query: string;
  empty: VNode | string;
  /** Ancla el scroll al final: solo tiene sentido en el stream en vivo. */
  stick?: boolean;
  t: T;
}) {
  return (
    <Card>
      <CardBody class="p-0">
        {lines.length === 0 ? (
          <div class="flex flex-col items-center gap-3 bg-[var(--sytue-neutral-950)] px-2 py-10 text-center font-mono text-sm">
            {typeof empty === 'string' ? <p class="text-white/50">{empty}</p> : empty}
          </div>
        ) : (
          /* Virtualizado (@sytue/ui): pinta solo la ventana visible — los logs
             reales llegan a decenas de miles de líneas. */
          <VirtualList
            items={lines}
            estimateSize={28}
            overscan={12}
            stickToBottom={stick ?? false}
            aria-label={t('logs.viewerLabel')}
            class="h-[460px] bg-[var(--sytue-neutral-950)] p-3 font-mono text-sm leading-relaxed"
            renderItem={(l) => (
              <div class="flex items-start gap-3 px-1 py-0.5">
                {l.ts ? <span class="shrink-0 text-white/60 tabular-nums">{l.ts}</span> : null}
                <Badge
                  tone={l.level === 'error' ? 'danger' : l.level === 'warn' ? 'warning' : 'neutral'}
                >
                  {l.source}
                </Badge>
                <span class={'min-w-0 flex-1 break-words ' + levelTone[l.level]}>
                  {query ? highlightMatches(l.message, query) : l.message}
                </span>
              </div>
            )}
          />
        )}
      </CardBody>
    </Card>
  );
}

type LiveStatus = 'connecting' | 'streaming' | 'ended' | 'error';

/** Mensaje honesto para cada fallo REAL del control-plane (nunca «modo demostración»). */
function failureText(t: T, f: { status: number; code: string }): string {
  if (f.status === 401) return t('error.unauthorized');
  if (f.status === 403) return t('logs.live.forbidden');
  if (f.status === 404) return t('logs.live.notFound');
  if (f.status === 503) return t('logs.live.unavailable');
  return t('error.unknown', { status: f.status, code: f.code });
}

/**
 * Logs de runtime en vivo. Lee el stream del BFF (/api/log-stream) con fetch +
 * lector de ReadableStream en vez de EventSource: EventSource no puede mandar la
 * cabecera de autorización (por eso la pone el BFF), no deja leer el status de la
 * respuesta —un 403 por falta de rol sería un error mudo— y reconecta solo en
 * bucle. Con fetch el fallo trae status y código reales y se cuentan tal cual.
 */
function LiveLogs({
  project,
  deployment,
  query,
  t,
}: {
  project: string;
  deployment: string;
  query: string;
  t: T;
}) {
  const [lines, setLines] = useState<LogLine[]>([]);
  const [status, setStatus] = useState<LiveStatus>('connecting');
  const [failure, setFailure] = useState<{ status: number; code: string } | null>(null);
  const [paused, setPaused] = useState(false);
  const [queued, setQueued] = useState(0);
  const [attempt, setAttempt] = useState(0);
  // Buffer intermedio: el stream escribe aquí (sin re-render) y un temporizador
  // vuelca por lotes. En pausa deja de volcarse pero la conexión sigue viva, así
  // que al reanudar no falta nada (salvo lo que rebase el techo del buffer).
  const pendingRef = useRef<LogLine[]>([]);
  // Evento SSE que la red partió entre dos lecturas (ver takeLines).
  const carryRef = useRef('');
  const pausedRef = useUltimo(paused);
  const linesRef = useUltimo(lines);
  // Cortes seguidos: cada uno espera más que el anterior (ver esperaParaReconectar).
  const cortesRef = useRef(0);

  useEffect(() => {
    const ctrl = new AbortController();
    let cancelled = false;
    let vuelta: ReturnType<typeof setTimeout> | undefined;
    const volver = () => {
      vuelta = setTimeout(
        () => setAttempt((n) => n + 1),
        esperaParaReconectar(cortesRef.current++),
      );
    };
    setStatus('connecting');
    setFailure(null);

    void (async () => {
      try {
        const params = new URLSearchParams({ project, deployment });
        const res = await fetch(`/api/log-stream?${params.toString()}`, { signal: ctrl.signal });
        if (!res.ok || !res.body) {
          const code = await res
            .json()
            .then(codigoDelBff)
            .catch(() => 'backend_error');
          if (!cancelled) {
            setFailure({ status: res.status, code });
            setStatus('error');
            if (seReintenta(res.status)) volver();
          }
          return;
        }
        if (!cancelled) setStatus('streaming');
        const abierto = Date.now();
        const repetida = yaVistas([...linesRef.current, ...pendingRef.current]);
        const reader = res.body.pipeThrough(new TextDecoderStream()).getReader();
        carryRef.current = '';
        for (;;) {
          const { value, done } = await reader.read();
          if (done || cancelled) break;
          const cut = takeLines(carryRef.current, value);
          carryRef.current = cut.carry;
          for (const raw of cut.lines) {
            if (!repetida(raw)) pendingRef.current.push(runtimeLine(raw));
          }
          // También en pausa: el buffer no puede crecer sin límite.
          if (pendingRef.current.length > MAX_LIVE_LINES) {
            pendingRef.current.splice(0, pendingRef.current.length - MAX_LIVE_LINES);
          }
        }
        if (!cancelled) {
          setStatus('ended');
          if (Date.now() - abierto > CONEXION_SANA_MS) cortesRef.current = 0;
          volver();
        }
      } catch {
        // El abort del cleanup también entra aquí: no es un fallo que contar.
        if (!cancelled) {
          setFailure(null);
          setStatus('error');
          volver();
        }
      }
    })();

    return () => {
      cancelled = true;
      clearTimeout(vuelta);
      ctrl.abort();
    };
  }, [project, deployment, attempt, linesRef]);

  useEffect(() => {
    const id = setInterval(() => {
      // No hace falta cerrar nada por silencio: el servidor cierra CADA LÍNEA con su
      // propio evento y hace flush, así que lo que quede en `carry` son bytes en
      // vuelo de milisegundos, no una línea esperando a que llegue la siguiente.
      //
      // En pausa solo se publica cuánto se está acumulando (el ref no re-renderiza).
      if (pausedRef.current) {
        setQueued(pendingRef.current.length);
        return;
      }
      if (pendingRef.current.length === 0) return;
      const batch = pendingRef.current;
      pendingRef.current = [];
      setQueued(0);
      setLines((prev) => appendCapped(prev, batch, MAX_LIVE_LINES));
    }, FLUSH_MS);
    return () => clearInterval(id);
  }, [pausedRef]);

  const q = query.toLowerCase();
  const shown = useMemo(
    () => (q ? lines.filter((l) => contiene(l.message, q)) : lines),
    [lines, q],
  );

  const reconnect = () => {
    cortesRef.current = 0;
    setAttempt((n) => n + 1);
  };

  return (
    <>
      <div class="mb-3 flex flex-wrap items-center gap-3">
        <Button
          variant="secondary"
          size="sm"
          aria-pressed={paused}
          disabled={status === 'error'}
          onClick={() => setPaused((p) => !p)}
        >
          {paused ? t('logs.resume') : t('logs.pause')}
        </Button>
        {status === 'error' || status === 'ended' ? (
          <Button variant="secondary" size="sm" onClick={reconnect}>
            {t('logs.reconnect')}
          </Button>
        ) : null}
        <span
          class="text-text-muted flex items-center gap-2 text-sm tabular-nums"
          role="status"
          aria-live="polite"
        >
          {status === 'connecting' ? (
            <>
              <Spinner size={16} /> {t('logs.connecting')}
            </>
          ) : status === 'streaming' ? (
            paused ? (
              <>
                <Badge tone="warning">{t('logs.paused')}</Badge>
                {t('logs.queued', { count: queued })}
              </>
            ) : (
              <>
                <Badge tone="success">{t('logs.streaming')}</Badge>
                {t('logs.lines', { count: lines.length })}
              </>
            )
          ) : status === 'ended' ? (
            <>
              <Badge tone="neutral">{t('logs.streamClosed')}</Badge>
              {t('logs.linesReceived', { count: lines.length })}
            </>
          ) : (
            <Badge tone="danger">{t('logs.offline')}</Badge>
          )}
        </span>
      </div>

      {status === 'error' ? (
        <InlineHelp tone="danger" class="mb-3">
          {failure ? failureText(t, failure) : t('logs.connectionLost')}
        </InlineHelp>
      ) : null}

      <LogViewer
        lines={shown}
        query={query}
        stick={!paused}
        t={t}
        empty={
          status === 'error'
            ? t('logs.empty.liveError')
            : query
              ? t('logs.empty.liveQuery')
              : t('logs.empty.liveWaiting')
        }
      />
    </>
  );
}

/** Lo que da un `datetime-local` (hora de quien mira) en ISO; '' si está vacío o a medias. */
function aIso(local: string): string {
  const ms = local ? Date.parse(local) : NaN;
  return Number.isFinite(ms) ? new Date(ms).toISOString() : '';
}

/** Una página de registros: las líneas, de la más nueva a la más vieja, y por dónde seguir. */
interface Pagina {
  /** El filtro que la produjo: con otro puesto, no vale. */
  clave: string;
  lines: LogLine[];
  cursor: string;
}

export default function LogsPanel({
  project,
  logs,
  nextCursor,
  usage,
  live,
  error,
  deployment,
  build,
  locale,
}: {
  /** Slug del proyecto — para pedir la búsqueda server-side al BFF. */
  project: string;
  logs: LogLine[];
  /** Por dónde siguen las anteriores a `logs`; ausente si no hay más. */
  nextCursor?: string | undefined;
  usage: UsageMetric[];
  live: boolean;
  /** Error REAL del control-plane en la carga SSR (403/500), si lo hubo. */
  error?: { status: number; code: string } | undefined;
  /** Despliegue cuyo runtime se sigue en vivo; ausente si el proyecto no tiene ninguno. */
  deployment?: { id: string; label: string } | undefined;
  /**
   * Compilación concreta cuyo log se está viendo (llegada desde una fila del
   * historial de despliegues). Ausente = los registros de siempre.
   */
  build?: { id: string; label: string } | undefined;
  /** Idioma ya negociado en el servidor (llega por props, nunca se detecta aquí). */
  locale: Locale;
}) {
  const t = useT(locale);
  const [query, setQuery] = useState('');
  const [source, setSource] = useState<'all' | LogLine['source']>('all');
  // Rango de fechas, tal cual lo da el campo (hora de quien mira).
  const [desde, setDesde] = useState('');
  const [hasta, setHasta] = useState('');
  // Resultado de la última consulta al servidor y las páginas anteriores que se le han
  // ido pidiendo. `null` = nada que valga para el filtro de ahora.
  const [result, setResult] = useState<Pagina | null>(null);
  const [anteriores, setAnteriores] = useState<Pagina | null>(null);
  const [status, setStatus] = useState<'idle' | 'searching' | 'error'>('idle');
  const [cargando, setCargando] = useState(false);
  const [falloAnteriores, setFalloAnteriores] = useState(false);

  const trimmed = query.trim();
  // El registro de compilación no se busca por fechas: es un texto, el de una compilación.
  const deCompilacion = build !== undefined || source === 'build';
  const since = deCompilacion ? '' : aIso(desde);
  const until = deCompilacion ? '' : aIso(hasta);
  const rangoMal = since !== '' && until !== '' && since >= until;
  const sinFiltro = !trimmed && !since && !until;
  // El origen elegido decide a qué registro se pregunta: «Build» al log de la
  // compilación, cualquier otro al de ejecución. Antes esta búsqueda iba SIEMPRE al
  // de compilación, así que preguntar por un error de producción devolvía el log de
  // cuando se construyó — dos cosas que se parecen lo justo para no notarlo.
  const clave = useMemo(() => {
    const params = new URLSearchParams({ project });
    if (trimmed) params.set('q', trimmed);
    if (since) params.set('since', since);
    if (until) params.set('until', until);
    if (deCompilacion) params.set('source', 'build');
    // Con una compilación fijada, la búsqueda es sobre SU log y no sobre el
    // último: es el que se está leyendo.
    if (build) params.set('build', build.id);
    return params.toString();
  }, [project, trimmed, since, until, deCompilacion, build]);

  /** Pide una página al servidor. La clave ES la consulta, así que no pueden no casar. */
  async function pedir(cursor = ''): Promise<Pagina> {
    const res = await fetch(
      `/api/logs?${clave}${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ''}`,
    );
    if (!res.ok) throw new Error('http');
    const body = (await res.json()) as { logs: LogLine[]; nextCursor?: string };
    return { clave, lines: body.logs, cursor: body.nextCursor ?? '' };
  }
  const pedirRef = useUltimo(pedir);

  // Búsqueda server-side con debounce: filtra sobre TODO el log, no solo el tramo
  // cargado por SSR. Sin filtro → sin búsqueda (se muestra el tail SSR).
  useEffect(() => {
    setFalloAnteriores(false);
    if (sinFiltro || rangoMal) {
      setResult(null);
      setStatus('idle');
      return;
    }
    let cancelled = false;
    setStatus('searching');
    const timer = setTimeout(() => {
      pedirRef
        .current()
        .then((pagina) => {
          if (cancelled) return;
          setResult(pagina);
          setStatus('idle');
        })
        .catch(() => {
          // Sin búsqueda server-side: caemos al filtrado cliente del tramo cargado
          // (estado honesto abajo). No dejamos la vista vacía por un fallo de red.
          if (!cancelled) setStatus('error');
        });
    }, 250);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [clave, sinFiltro, rangoMal, pedirRef]);

  // Lo del servidor que corresponde al filtro de ahora (null si no hay filtro o la
  // respuesta aún no ha llegado: entonces se filtra en cliente lo cargado).
  const matched = !sinFiltro && result?.clave === clave ? result : null;
  const mas = anteriores?.clave === clave ? anteriores : null;
  const cursor =
    mas?.cursor ?? matched?.cursor ?? (sinFiltro && !deCompilacion ? (nextCursor ?? '') : '');

  async function cargarAnteriores() {
    setCargando(true);
    setFalloAnteriores(false);
    try {
      const pagina = await pedir(cursor);
      setAnteriores((prev) =>
        prev?.clave === pagina.clave
          ? { ...pagina, lines: [...prev.lines, ...pagina.lines] }
          : pagina,
      );
    } catch {
      // Lo que ya se ve se queda; el botón sigue ahí para repetir.
      setFalloAnteriores(true);
    } finally {
      setCargando(false);
    }
  }

  const shown = useMemo(() => {
    const q = trimmed.toLowerCase();
    // Con resultado del servidor las líneas ya casan; si no, se filtra en cliente
    // sobre el tramo cargado (feedback inmediato).
    const casa = (l: LogLine) =>
      (!q || contiene(l.message, q)) &&
      (!since || Date.parse(l.ts) >= Date.parse(since)) &&
      (!until || Date.parse(l.ts) <= Date.parse(until));
    const base = matched ? matched.lines : logs.filter(casa);
    return [...base, ...(mas?.lines ?? [])].filter((l) => source === 'all' || l.source === source);
  }, [logs, matched, mas, trimmed, since, until, source]);

  const buildTab = (
    <>
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <Select
          aria-label={t('logs.sourceLabel')}
          value={source}
          class="w-44"
          onChange={(e) => setSource(e.currentTarget.value as typeof source)}
        >
          <option value="all">{t('logs.source.all')}</option>
          <option value="build">Build</option>
          <option value="runtime">Runtime</option>
          <option value="edge">Edge</option>
        </Select>
        {deCompilacion ? null : (
          <>
            <label class="text-text-muted flex items-center gap-2 text-sm">
              {t('audit.filter.since')}
              <Input
                type="datetime-local"
                value={desde}
                invalid={rangoMal}
                class="w-56"
                onInput={(e) => setDesde(e.currentTarget.value)}
              />
            </label>
            <label class="text-text-muted flex items-center gap-2 text-sm">
              {t('audit.filter.until')}
              <Input
                type="datetime-local"
                value={hasta}
                invalid={rangoMal}
                class="w-56"
                onInput={(e) => setHasta(e.currentTarget.value)}
              />
            </label>
          </>
        )}
        {rangoMal ? (
          <span class="text-danger-text text-sm" role="alert">
            {t('logs.range.invalid')}
          </span>
        ) : !sinFiltro ? (
          <span
            class="text-text-muted flex items-center gap-1.5 text-sm tabular-nums"
            role="status"
            aria-live="polite"
          >
            {status === 'searching' ? (
              <>
                <Spinner size={16} /> {t('logs.searching')}
              </>
            ) : status === 'error' ? (
              <span class="text-warning-text">{t('logs.searchDegraded')}</span>
            ) : (
              t('logs.matches', { count: shown.length })
            )}
          </span>
        ) : null}
      </div>
      <LogViewer
        lines={shown}
        query={trimmed}
        t={t}
        empty={
          !sinFiltro || source !== 'all' ? (
            <>
              <p class="text-white/50">{t('logs.empty.filtered')}</p>
              <DarkButton
                onClick={() => {
                  setQuery('');
                  setSource('all');
                  setDesde('');
                  setHasta('');
                }}
              >
                {t('logs.clearFilters')}
              </DarkButton>
            </>
          ) : (
            t('logs.empty.build')
          )
        }
      />
      {/* Lo más reciente va arriba, así que las anteriores se añaden debajo. */}
      {cursor && !rangoMal ? (
        <div class="mt-3 flex flex-wrap items-center gap-3">
          <Button
            variant="secondary"
            size="sm"
            loading={cargando}
            onClick={() => void cargarAnteriores()}
          >
            {t('logs.older')}
          </Button>
          {falloAnteriores ? (
            <span class="text-danger-text text-sm" role="alert">
              {t('common.retry')}
            </span>
          ) : null}
        </div>
      ) : null}
    </>
  );

  const liveTab = deployment ? (
    <LiveLogs project={project} deployment={deployment.id} query={query} t={t} />
  ) : (
    <p class="text-text-muted text-sm">{t('logs.noRuntime')}</p>
  );

  return (
    <>
      <DemoBanner live={live} locale={locale} error={error} />
      <SectionHeader
        level={1}
        icon={<Icon name="audit" size={20} />}
        title={t('logs.title')}
        subtitle={t('logs.subtitle')}
      />
      <div class="cloud-content">
        <div class="mb-4 grid grid-cols-2 gap-4 lg:grid-cols-4">
          {usage.map((m) => (
            <Card key={m.label} raised={false}>
              <CardBody>
                <p class="text-text-muted truncate text-sm">{m.label}</p>
                <p class="sytue-h4 text-text mt-1 tabular-nums">{m.value}</p>
              </CardBody>
            </Card>
          ))}
        </div>

        {/* La búsqueda es común a las dos pestañas: se queda escrita al cambiar. */}
        <div class="mb-3 flex flex-wrap items-center gap-2">
          <Input
            type="search"
            value={query}
            placeholder={t('logs.search')}
            aria-label={t('logs.search')}
            leadingIcon={<Icon name="search" size={16} />}
            class="w-full sm:w-72"
            onInput={(e) => setQuery(e.currentTarget.value)}
          />
          {/* Descarga lo MISMO que se está viendo (el filtro viaja en la URL), no
              «todo»: si alguien busca «timeout» y se lleva el log entero, el
              fichero no responde a la pregunta que hizo. Enlace normal y no
              fetch: el navegador ya sabe guardar una descarga, y así funciona
              también con el botón derecho. Sin atributo `download`: lo que
              fuerza el guardado es el `Content-Disposition` que manda el
              servidor, y el atributo no existe en un <button>. */}
          <Button
            variant="secondary"
            size="sm"
            href={withBase(
              import.meta.env.BASE_URL,
              `/api/logs?project=${encodeURIComponent(project)}&download=1${
                trimmed ? `&q=${encodeURIComponent(trimmed)}` : ''
              }${since ? `&since=${encodeURIComponent(since)}` : ''}${
                until ? `&until=${encodeURIComponent(until)}` : ''
              }`,
            )}
          >
            {t('logs.download')}
          </Button>
        </div>

        <Tabs
          items={[
            {
              id: 'build',
              label: t('logs.tab.build'),
              content: (
                <>
                  {build ? (
                    <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                      <p class="text-text-muted text-sm">
                        {t('logs.buildOf', { build: build.label })}
                      </p>
                      <Button
                        variant="ghost"
                        size="sm"
                        href={r(`/projects/${encodeURIComponent(project)}/logs`)}
                      >
                        {t('logs.buildOf.back')}
                      </Button>
                    </div>
                  ) : (
                    <p class="text-text-muted mb-3 text-sm">{t('logs.build.desc')}</p>
                  )}
                  {buildTab}
                </>
              ),
            },
            {
              id: 'live',
              label: t('logs.tab.live'),
              content: (
                <>
                  {/* Dos variantes completas, no una frase con un trozo opcional
                      cosido en medio: el paréntesis no cae en el mismo sitio en
                      todos los idiomas. */}
                  <p class="text-text-muted mb-3 text-sm">
                    {deployment
                      ? t('logs.live.desc', { deployment: deployment.label })
                      : t('logs.live.desc.noDeployment')}
                  </p>
                  {liveTab}
                </>
              ),
            },
          ]}
        />
      </div>
    </>
  );
}
