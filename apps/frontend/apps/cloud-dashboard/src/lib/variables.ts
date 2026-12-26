/**
 * Lógica de la pantalla de variables que no depende del DOM: filtrar la lista y
 * componer la plantilla `.env.example`. Se prueba en Bun (test/variables.test.ts).
 */
import { contiene } from '@sytue/i18n';
import type { EnvScope as ApiEnvScope } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import type { EnvScope, EnvVar } from './types.js';

/** Ámbito por el que se filtra: '' son todos; 'managed', las que pone un servicio. */
export type FiltroAmbito = '' | EnvScope | 'managed';

/**
 * Filtra por nombre (sin acentos ni mayúsculas) y por ámbito.
 *
 * Con veinte variables la lista se lee entera; con ochenta —un monorepo con tres
 * servicios gestionados— encontrar `STRIPE_WEBHOOK_SECRET` era hacer scroll a ojo.
 */
export function filtrarVariables(vars: EnvVar[], q: string, ambito: FiltroAmbito): EnvVar[] {
  const texto = q.trim();
  if (!texto && !ambito) return vars;
  return vars.filter((v) => {
    if (ambito === 'managed' && v.source === 'manual') return false;
    if (ambito && ambito !== 'managed' && !llegaA(v).includes(ambito)) return false;
    return !texto || contiene(v.key, texto);
  });
}

/**
 * Los entornos que RECIBEN la variable. Un secreto para todo no llega a las previews: el
 * código sin revisar no ve lo de producción (CLOUD-01, `ResolveEnvForDeploy`).
 */
export const llegaA = (v: Pick<EnvVar, 'scopes' | 'secret'>): EnvScope[] =>
  v.secret && ambitoApi(v) === 'all' ? ['production'] : v.scopes;

/** Qué significa el ámbito elegido, para quien no lo sabe de antemano. */
export const pistaDeAmbito = (t: T, scope: ApiEnvScope, secreto: boolean): string =>
  t(scope === 'all' && secreto ? 'env.scopeField.help.allSecret' : `env.scopeField.help.${scope}`);

/** Rótulos ya traducidos que la plantilla escribe como comentarios. */
export interface RotulosPlantilla {
  /** Primera línea: qué es el fichero y que no lleva valores. */
  cabecera: string;
  /** «Solo producción» / «Solo previews», para las acotadas a un entorno. */
  soloProduccion: string;
  soloPreview: string;
  /** Rótulo de la sección de las que inyecta un servicio gestionado. */
  gestionadas: string;
}

/**
 * La plantilla `.env.example` del proyecto: las CLAVES, nunca los valores.
 *
 * Es lo que se sube al repositorio para que quien clone sepa qué tiene que
 * rellenar. La descarga del `.env` completo revela los secretos y por eso es de
 * admin/owner; esta no revela nada —ni siquiera los valores no secretos, que
 * suelen ser de un entorno concreto y no deben acabar como «defecto» en el código—,
 * así que la puede bajar cualquiera que vea la pantalla.
 *
 * Primero las propias, por orden alfabético; después las que inyecta un servicio
 * gestionado, aparte, porque en local hay que levantar ese servicio y no inventar
 * su valor.
 */
export function plantillaEnvExample(vars: EnvVar[], r: RotulosPlantilla): string {
  const porClave = (a: EnvVar, b: EnvVar) => a.key.localeCompare(b.key);
  const propias = vars.filter((v) => v.source === 'manual').sort(porClave);
  const gestionadas = vars.filter((v) => v.source !== 'manual').sort(porClave);

  const nota = { all: '', production: r.soloProduccion, preview: r.soloPreview };
  const linea = (v: EnvVar, i: number, lista: EnvVar[]) => {
    // La misma clave con un valor por entorno es una sola línea, la primera, y sin nota.
    if (lista.findIndex((o) => o.key === v.key) !== i) return [];
    const solo = lista.some((o) => o.key === v.key && o !== v)
      ? ''
      : nota[ambitoApi({ scopes: llegaA(v) })];
    return [solo ? `${v.key}= # ${solo}` : `${v.key}=`];
  };

  const out = [`# ${r.cabecera}`, ''];
  out.push(...propias.flatMap(linea));
  if (gestionadas.length > 0) {
    if (propias.length > 0) out.push('');
    out.push(`# ${r.gestionadas}`);
    out.push(...gestionadas.flatMap(linea));
  }
  return `${out.join('\n')}\n`;
}

export interface ParsedVar {
  key: string;
  value: string;
}

// Una asignación y, detrás, lo que puede ir en su sitio: un texto entre comillas —que ocupa
// las líneas que haga falta—, una clave PEM a pelo, o el resto de la línea.
const ASIGNACION = /[ \t]*(?:export[ \t]+)?([A-Za-z_]\w*)[ \t]*=/y;
const COLA = String.raw`[ \t]*(?:#[^\n]*)?(?=\n|$)`;
const DOBLES = new RegExp(String.raw`[ \t]*"((?:\\[\s\S]|[^"\\])*)"` + COLA, 'y');
const SIMPLES = new RegExp(`[ \\t]*(['\`])([\\s\\S]*?)\\1` + COLA, 'y');
const PEM = /[ \t]*-----BEGIN [\s\S]*?-----END [^\n]*/y;
const RESTO = /[^\n]*/y;
const ESCAPES: Record<string, string> = { n: '\n', r: '\r', t: '\t' };

/**
 * Lee un `.env` línea a línea: las asignaciones, con lo repetido y lo vacío, y cuántas
 * líneas no se entienden.
 *
 * Como cualquier cargador: el comentario del final no es del valor, y entre comillas dobles
 * se deshacen los escapes —es como escribe el fichero la descarga del panel—. Sin comillas
 * el valor viaja tal cual, y `$OTRA` no se expande en ningún caso.
 */
function leerEnv(texto: string): { vars: ParsedVar[]; ilegibles: number } {
  const s = texto.replace(/\r\n?/g, '\n');
  const vars: ParsedVar[] = [];
  let ilegibles = 0;
  let i = 0;
  const lee = (re: RegExp) => {
    re.lastIndex = i;
    const m = re.exec(s);
    if (m) i = re.lastIndex;
    return m;
  };
  while (i < s.length) {
    const key = lee(ASIGNACION)?.[1];
    if (key) {
      const dobles = lee(DOBLES)?.[1];
      const value =
        dobles?.replace(/\\([\s\S])/g, (todo, c: string) =>
          c in ESCAPES ? ESCAPES[c]! : /["'\\$`\n]/.test(c) ? c : todo,
        ) ??
        lee(SIMPLES)?.[2] ??
        lee(PEM)?.[0].trim() ??
        lee(RESTO)![0]
          .replace(/\s#.*$/, '')
          .trim();
      vars.push({ key, value });
    } else {
      const linea = lee(RESTO)![0].trim();
      if (linea && !linea.startsWith('#')) ilegibles++;
    }
    i++; // el salto de línea
  }
  return { vars, ilegibles };
}

/** Las variables que se van a importar: la última repetida gana, y las vacías no entran. */
export function parseDotenv(texto: string): { vars: ParsedVar[]; skipped: number } {
  const { vars, ilegibles } = leerEnv(texto);
  const ultimas = new Map<string, string>();
  for (const v of vars) {
    if (!v.value) continue;
    ultimas.delete(v.key); // detrás de las demás, donde está la que vale
    ultimas.set(v.key, v.value);
  }
  return {
    vars: [...ultimas].map(([key, value]) => ({ key, value })),
    skipped: ilegibles + vars.filter((v) => !v.value).length,
  };
}

/**
 * Las CLAVES que nombra un `.env` o un `.env.example`. Los valores se descartan al leer: el
 * texto pegado puede ser el fichero de verdad, y para comparar no hace falta ninguno.
 */
export function clavesDeEnv(texto: string): string[] {
  return [...new Set(leerEnv(texto).vars.map((v) => v.key))];
}

const MASK = '••••••••••••';

/** El ámbito de una fila como lo llama la API. */
export function ambitoApi(v: Pick<EnvVar, 'scopes'>): ApiEnvScope {
  const [uno, ...mas] = v.scopes;
  return mas.length === 0 && (uno === 'production' || uno === 'preview') ? uno : 'all';
}

/** La fila de una variable recién guardada en la demostración, donde nadie la devuelve. */
export function vistaDeAmbito(
  key: string,
  value: string,
  secret: boolean,
  scope: ApiEnvScope,
): EnvVar {
  return {
    id: `${key}:${scope}`,
    key,
    preview: secret ? MASK : value,
    secret,
    scopes: scope === 'all' ? ['production', 'preview'] : [scope],
    source: 'manual',
    updatedAt: '',
  };
}

/**
 * La lista con `fila` ya guardada: en el sitio de la que se editaba (`antes`) o de la que ha
 * pisado, y arriba si es nueva. La misma clave con otro ámbito es otra variable y se queda.
 */
export function ponerVariable(items: EnvVar[], fila: EnvVar, antes = fila.id): EnvVar[] {
  const sin = items.filter((v) => v.id !== fila.id || v.id === antes);
  const i = sin.findIndex((v) => v.id === antes);
  return i < 0 ? [fila, ...items.filter((v) => v.id !== fila.id)] : sin.with(i, fila);
}

/** Las de `otras` que este proyecto no tiene, por orden alfabético. */
export function clavesQueFaltan(vars: readonly EnvVar[], otras: readonly string[]): string[] {
  const tengo = new Set(vars.map((v) => v.key));
  return [...new Set(otras)].filter((k) => !tengo.has(k)).sort((a, b) => a.localeCompare(b));
}
