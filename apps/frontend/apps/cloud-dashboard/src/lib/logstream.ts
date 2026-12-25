/**
 * Desenvoltura del stream de logs en vivo (sin DOM: corre en la isla Preact y se
 * comprueba con `bun test`).
 *
 * EL FORMATO DE ARRIBA es SSE de manual: el control-plane emite UNA LÍNEA DE LOG
 * POR EVENTO, `data: <línea>\n\n`. Aquí solo hay que recomponer los eventos que la
 * red parta entre dos lecturas, que es lo único que TCP no garantiza.
 *
 * Hubo una época en que el servidor troceaba por BYTES (bloques de 4 KiB envueltos
 * de una pieza) y este módulo cargaba con un despiece a medida para recomponer las
 * líneas partidas. Se arregló en el servidor, que es donde estaba el fallo: aquel
 * marcado incumplía la especificación —y el contrato publicado en el OpenAPI— y
 * cualquier cliente estricto, como el `EventSource` de api-clients, se comía casi
 * todo el log en silencio.
 */
import type { LogLevel, LogLine } from './types.js';

/** Separador de eventos SSE. */
const FRAME_SEP = '\n\n';
/** Prefijo del campo de datos. */
const FRAME_HEAD = 'data: ';

/**
 * Líneas completas del stream; el evento que aún no ha llegado entero vuelve como
 * `carry` para el trozo siguiente.
 */
export function takeLines(carry: string, chunk: string): { lines: string[]; carry: string } {
  const frames = (carry + chunk).split(FRAME_SEP);
  // El último trozo nunca está cerrado por un separador: sigue en vuelo.
  const rest = frames.pop() ?? '';
  const lines: string[] = [];
  for (const f of frames) {
    // Todo lo que no sea un campo `data:` se ignora, como manda la especificación:
    // así los comentarios de keep-alive (`: ping`) no se cuelan como líneas de log.
    if (f.startsWith(FRAME_HEAD)) lines.push(f.slice(FRAME_HEAD.length));
  }
  return { lines, carry: rest };
}

/** Nivel por heurística sobre el texto — mismo criterio que el log de build del servidor. */
export function levelOf(message: string): LogLevel {
  if (/\b(error|fatal|failed|panic)\b/i.test(message)) return 'error';
  if (/\bwarn/i.test(message)) return 'warn';
  return 'info';
}

/** Línea de runtime lista para el visor (el control-plane no marca nivel ni hora). */
export function runtimeLine(message: string): LogLine {
  return { ts: '', level: levelOf(message), source: 'runtime', message };
}

/**
 * Añade líneas al buffer conservando solo las últimas `max`: un servicio con
 * tráfico real escupe miles de líneas por minuto y el buffer no puede crecer sin
 * límite en la pestaña del navegador.
 */
export function appendCapped(prev: LogLine[], incoming: LogLine[], max: number): LogLine[] {
  if (incoming.length === 0) return prev;
  const next = prev.concat(incoming);
  return next.length > max ? next.slice(next.length - max) : next;
}

/** Cuántas líneas repite el control-plane de CADA copia de la app al conectar. */
const COLA_AL_CONECTAR = 200;
/** Con más de una copia, cada línea empieza diciendo de cuál es: `[x7k2p] `. */
const COPIA = /^\[[a-z0-9]{1,16}\] /;

function partir(message: string): { copia: string; texto: string } {
  const copia = COPIA.exec(message)?.[0] ?? '';
  return { copia, texto: message.slice(copia.length) };
}

/**
 * Al volver a conectar, el control-plane manda otra vez el final del registro de cada
 * copia. Devuelve qué líneas de la conexión nueva ya estaban en pantalla.
 *
 * Se cuentan las repeticiones (una app que late escribe la misma línea muchas veces) y
 * solo se mira ese final: pasadas sus líneas, lo que llega es nuevo aunque diga lo mismo.
 * Se compara sin el nombre de la copia, que aparece o se va al cambiar cuántas hay.
 */
export function yaVistas(previas: readonly LogLine[]): (message: string) => boolean {
  const quedan = new Map<string, number>();
  const tomadas = new Map<string, number>();
  for (let i = previas.length - 1; i >= 0; i--) {
    const { copia, texto } = partir(previas[i]!.message);
    const n = tomadas.get(copia) ?? 0;
    if (n >= COLA_AL_CONECTAR) continue;
    tomadas.set(copia, n + 1);
    quedan.set(texto, (quedan.get(texto) ?? 0) + 1);
  }
  const llegadas = new Map<string, number>();
  return (message) => {
    const { copia, texto } = partir(message);
    const n = (llegadas.get(copia) ?? 0) + 1;
    llegadas.set(copia, n);
    const veces = quedan.get(texto) ?? 0;
    if (n > COLA_AL_CONECTAR || veces === 0) return false;
    quedan.set(texto, veces - 1);
    return true;
  };
}

/**
 * Cuánto esperar (ms) antes del intento `n` (desde 0) de volver a conectar: 2, 4, 8, 16 y
 * luego cada 30 s. El flujo se corta por cosas de lo más normal —la app se reinicia, la
 * sesión se renueva, el móvil cambia de red— y ninguna pide que alguien pulse un botón.
 */
export function esperaParaReconectar(n: number): number {
  return Math.min(2000 * 2 ** n, 30_000);
}

/** ¿Tiene sentido insistir? Un 4xx dice que no (sin permiso, no existe); lo demás se pasa. */
export function seReintenta(status: number): boolean {
  return status >= 500 || status === 429 || status === 408;
}
