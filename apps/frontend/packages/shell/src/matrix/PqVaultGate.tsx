/* SPDX-License-Identifier: Apache-2.0 */
import type { ComponentChildren, JSX } from 'preact';
import { useCallback, useContext, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { MatrixStorageProduct } from '@sytue/config/matrix';
import { prefijoDeApp } from '@sytue/config/tokens';
import { registerLogoutCleanup } from '@sytue/auth/client';
import { createTranslate, type Locale } from '@sytue/i18n';
import { I18nProvider } from '@sytue/i18n/preact';
import {
  Button,
  Checkbox,
  cuandoAppLista,
  Icon,
  IconButton,
  Modal,
  Spinner,
  ToastProvider,
  useUltimo,
} from '@sytue/ui';
import {
  cancelPqVaultCopy,
  falloAjenoALoGuardado,
  fusionEnCurso,
  PqVault,
  PqVaultDisabledError,
  PqVaultError,
  parsePqVaultExpect,
  pqVaultProfile,
  readPqVaultCopy,
  takeUnlockSkip,
  vaciarArreglaDrive,
  vaultFailureCode,
  type PqVaultCopyOptions,
  type PqVaultExpect,
  type PqVaultOpenOptions,
  type PqVaultRelease,
} from '@sytue/offline/vault';
import type { MatrixGateMessage } from './MatrixDeviceGate.js';
import { buildSignInUrl, normalizeBase } from './entrar-para-desbloquear.js';
import { mailSourceRetired, sourceReleaseClient, type FrozenSource } from './source-release.js';
import {
  releaseFor,
  rememberPendingEmpty,
  takePendingEmpty,
  type SourceReleaser,
} from './source-release-empty.js';
import { MatrixStorageFixtureContext } from './storage-fixture-context.js';
import {
  VaultStatusContext,
  VaultStatusSinkContext,
  type VaultIndicatorState,
  type VaultStatus,
} from './vault-status.js';

/**
 * Mensajes de la puerta: los generales de Matrix (título, desbloqueo, inicio de
 * sesión) más los propios de la bóveda directa. Los de «verifica desde otro
 * dispositivo» no aplican aquí: en ADR 0086 la clave vive en Sytue ID, no en
 * otro dispositivo, así que lo que se ofrece es volver a entrar o vaciar.
 */
export type PqVaultGateMessage =
  | MatrixGateMessage
  | 'vault.wrongKey'
  | 'vault.signInAgain'
  | 'vault.empty'
  | 'vault.emptyTitle'
  | 'vault.emptyBody'
  | 'vault.emptyUnderstood'
  | 'vault.emptyMailBody'
  | 'vault.emptyMailUnderstood'
  | 'vault.emptyMailLostBody'
  | 'vault.emptyMailLostUnderstood'
  | 'vault.releaseUnderstood'
  | 'vault.releaseMerging'
  | 'vault.failed'
  | 'vault.failedMail'
  | 'vault.copyInProgress'
  | 'vault.copyCancel'
  | 'vault.copyCancelHint'
  | 'vault.moreInfo'
  | 'vault.attention';

/**
 * «Vaciar» que pidió identificarse antes de tocar la bóveda (a este navegador le
 * faltaba la clave de desbloqueo con la que sellar la nueva). La marca, de esta
 * pestaña y esta cuenta, dice a la vuelta que la persona ya confirmó vaciar: sin
 * ella, la puerta abría la bóveda de antes, volvía a fallar y había que vaciar otra
 * vez. Solo se pone si la bóveda no se llegó a vaciar: nunca se vacía dos veces.
 * Lleva lo que se vio de la bóveda, si se vio: la vuelta vacía esa, no la que haya.
 */
const resetIntentKey = (product: string) => 'sytue.vault-reset.' + product;
const resetIntentLifetime = 10 * 60 * 1000;

function rememberResetIntent(
  product: string,
  actor: string,
  tenant: string | undefined,
  expect: PqVaultExpect | undefined,
): void {
  try {
    sessionStorage.setItem(
      resetIntentKey(product),
      JSON.stringify({
        actor,
        tenant: tenant ?? '',
        ...(expect ? { expect } : {}),
        at: Date.now(),
      }),
    );
  } catch {
    // Sin almacenamiento de sesión, a la vuelta se pide vaciar otra vez.
  }
}

// La vuelta automática a Sytue ID (`autoSignIn`) se hace una vez por pestaña y
// producto en este rato: si a la vuelta la bóveda sigue sin abrir, ir otra vez sería
// un bucle, y la persona ve el botón y lo que pasa.
const AUTO_SIGN_IN_WINDOW = 3 * 60 * 1000;
// La persona eligió «Seguir sin desbloquear» en Sytue ID (`takeUnlockSkip`): en esta
// pestaña y este producto no se vuelve sola hasta que pulse el botón. La ventana de
// arriba no bastaba: el alta de una passkey o leer el aviso pasan de tres minutos, y
// la vuelta automática llevaba a otro inicio de sesión y al mismo aviso, en bucle.
const AUTO_SIGN_IN_HELD = 'held';
function autoSignInKey(product: string): string {
  return `sytue.vault-auto-signin.${product}`;
}
function takeAutoSignIn(product: string, now: number): boolean {
  try {
    const raw = sessionStorage.getItem(autoSignInKey(product));
    if (raw === AUTO_SIGN_IN_HELD) return false;
    const at = raw ? Number(raw) : NaN;
    if (Number.isFinite(at) && now >= at && now - at < AUTO_SIGN_IN_WINDOW) return false;
    sessionStorage.setItem(autoSignInKey(product), String(now));
    return true;
  } catch {
    // Sin almacenamiento no hay cómo evitar el bucle: mejor el botón.
    return false;
  }
}
function holdAutoSignIn(product: string): void {
  try {
    sessionStorage.setItem(autoSignInKey(product), AUTO_SIGN_IN_HELD);
  } catch {
    // Sin almacenamiento, takeAutoSignIn ya no va sola.
  }
}
/**
 * Un viaje a Sytue ID que pide la persona (el botón, «Vaciar»): levanta la espera de
 * «Seguir sin desbloquear» y cuenta como el viaje de esta ventana, para que la vuelta
 * no se vaya sola enseguida otra vez.
 */
function rememberAutoSignIn(product: string, now: number): void {
  try {
    sessionStorage.setItem(autoSignInKey(product), String(now));
  } catch {
    // Nada que recordar.
  }
}
function forgetAutoSignIn(product: string): void {
  try {
    sessionStorage.removeItem(autoSignInKey(product));
  } catch {
    // Nada que olvidar.
  }
}

/** El vaciado confirmado, con lo visto si lo hubo; `null` si no hay (o no vale). */
function takeResetIntent(
  product: string,
  actor: string,
  tenant: string | undefined,
): { expect?: PqVaultExpect } | null {
  try {
    const raw = sessionStorage.getItem(resetIntentKey(product));
    sessionStorage.removeItem(resetIntentKey(product));
    if (!raw) return null;
    const value = JSON.parse(raw) as {
      actor?: unknown;
      tenant?: unknown;
      expect?: unknown;
      at?: unknown;
    };
    const age = typeof value.at === 'number' ? Date.now() - value.at : -1;
    if (
      value.actor !== actor ||
      value.tenant !== (tenant ?? '') ||
      age < 0 ||
      age > resetIntentLifetime
    )
      return null;
    if (value.expect === undefined) return {};
    // Lo visto deformado no vale: vaciar sin ello vaciaría otra bóveda.
    const expect = parsePqVaultExpect(value.expect);
    return expect ? { expect } : null;
  } catch {
    return null;
  }
}

/**
 * Si «Vaciar» puede arreglar un fallo genérico (`vault.failed`), con la regla de la
 * app nativa: vaciar solo cuando el fallo puede venir de lo guardado. Antes la puerta
 * lo ofrecía ante cualquiera, también uno pasajero, y vaciar no es reintentar: en Mail,
 * con la autoridad del correo en la bóveda, borra el correo recibido desde el traspaso;
 * en Drive, suelta la fuente (se pierde lo escrito desde que pasó a la bóveda) y estrena
 * la bóveda del Drive entero. Sin «Vaciar» queda «Reintentar», y volver a entrar.
 *
 * - Soltar la fuente o vaciar falló (`release`, o `open` con `vaciando`): la persona ya
 *   confirmó vaciar, no se tocó nada, y «Vaciar» es repetir lo que pidió, confirmándolo
 *   otra vez (el `vaciando` de la puerta nativa).
 * - Drive con la bóveda ya abierta (`prepare`): solo lo guardado que no cuadra
 *   (`vaciarArreglaDrive`, el `fallarAbierta` del Drive nativo).
 * - Todo lo demás —abrir la bóveda de cualquier app, Drive incluido, y preparar el
 *   correo—: todo menos la red, el servidor, la sesión, el acceso y el plazo
 *   (`falloAjenoALoGuardado`, como `BovedaFallo` y el `fallarAbierta` del correo nativo).
 *   Lo que no se reconoce cuenta como de lo guardado: nadie se queda sin salida.
 */
function vaciarPuedeArreglar(
  product: MatrixStorageProduct,
  stage: 'release' | 'open' | 'prepare',
  failure: unknown,
  vaciando: boolean,
): boolean {
  if (stage === 'release' || (stage === 'open' && vaciando)) return true;
  if (product === 'drive' && stage === 'prepare') return vaciarArreglaDrive(failure);
  return !falloAjenoALoGuardado(failure);
}

/**
 * Qué dice «Vaciar» en cada app. El texto común habla de «la clave perdida», y en Mail
 * casi nunca es eso: lo que no abre es lo guardado, y vaciar borra el correo recibido
 * desde el traspaso, la copia de lo enviado y los cambios, y cancela lo programado. Eso
 * hay que leerlo antes de marcar la casilla (D11). El aviso de fallo tampoco promete
 * vaciar «si la clave se perdió»: dice que antes se verá qué se pierde. Las demás apps
 * siguen con el común. La app nativa elige igual (`clavesVaciar` en apps/fyne/cifrado).
 *
 * `retirada`: el servidor de Mail ya no tiene la copia de cuando el correo pasó a la bóveda
 * (`mailSourceRetired`), así que no se puede prometer que vuelva: se pierde para siempre.
 */
function textosVaciar(
  product: MatrixStorageProduct,
  retirada = false,
): {
  cuerpo: PqVaultGateMessage;
  casilla: PqVaultGateMessage;
  fallo: PqVaultGateMessage;
} {
  if (product === 'mail') {
    return {
      cuerpo: retirada ? 'vault.emptyMailLostBody' : 'vault.emptyMailBody',
      casilla: retirada ? 'vault.emptyMailLostUnderstood' : 'vault.emptyMailUnderstood',
      fallo: 'vault.failedMail',
    };
  }
  return { cuerpo: 'vault.emptyBody', casilla: 'vault.emptyUnderstood', fallo: 'vault.failed' };
}

async function closeThenDrain(closing: Promise<void> | undefined, vault: PqVault): Promise<void> {
  try {
    await closing;
  } finally {
    await vault.closeAndDrain();
  }
}

export interface PqVaultGateProps {
  actor: string;
  tenant?: string | undefined;
  locale: Locale;
  product: MatrixStorageProduct;
  basePath?: string | undefined;
  prepare?: (vault: PqVault, signal: AbortSignal) => Promise<void>;
  activate?: (vault: PqVault) => void;
  detach?: (vault: PqVault) => void;
  close?: (vault: PqVault) => Promise<void>;
  /** Sustituible en pruebas unitarias de la puerta. */
  openVault?: (options: PqVaultOpenOptions) => Promise<PqVault>;
  resetVault?: (options: PqVaultOpenOptions) => Promise<PqVault>;
  /** Cancela la copia en curso de otro dispositivo (sustituible en pruebas). */
  cancelCopy?: (options: PqVaultCopyOptions) => Promise<void>;
  /**
   * La fuente del servidor que se suelta antes de vaciar (Drive). `null`, ninguna.
   * Por defecto, la de Drive: su bóveda nueva importa el Drive del servidor, y si la
   * fuente siguiera congelada no tendría de dónde (sustituible en pruebas).
   */
  sourceReleaser?: SourceReleaser | null;
  /**
   * Si la copia del correo en el servidor ya se retiró: se pregunta al pulsar «Vaciar» en
   * Mail, antes de enseñar qué se pierde (sustituible en pruebas).
   */
  sourceRetired?: () => Promise<boolean>;
  /** Navegación a Sytue ID (sustituible en pruebas). */
  navigate?: (url: string) => void;
  /**
   * Ir sola a Sytue ID cuando a este navegador le falta la clave (`signin`), tiene
   * una que no es la de la bóveda (`wrong`) o Sytue ID pide identificarse de nuevo
   * (`reauth`), en vez de enseñar «Iniciar sesión». Una vez por pestaña y producto
   * cada pocos minutos: si a la vuelta sigue igual, se enseña el botón. Y no tras
   * «Seguir sin desbloquear» en Sytue ID, hasta que la persona pulse el botón. Por
   * defecto, sí.
   */
  autoSignIn?: boolean;
  /**
   * Arranca el worker del núcleo a la vez que el bootstrap de la bóveda; devuelve cómo
   * soltarlo si nadie llega a usarlo. Por defecto no hace falta: lo hace la propia
   * apertura (`PqVault.open`), también para quien abre la bóveda sin puerta.
   */
  prewarm?: (() => () => void) | undefined;
  /**
   * La app no guarda nada en la bóveda: sus hijos (estáticos) nunca la reciben. Se
   * pintan YA, piden sus datos del servidor como sin puerta, y la bóveda se abre en
   * segundo plano cuando la app está lista (`marcarAppLista`). Su estado va al
   * candado de la barra de la suite; los fallos no tapan la app. Solo con hijos
   * estáticos: unos hijos que reciben la bóveda siguen esperándola.
   */
  background?: boolean | undefined;
  /**
   * Con hijos que reciben la bóveda (Mail, Drive): el armazón y su esqueleto mientras
   * se abre, en vez de la pantalla de la puerta. No debe leer nada de la bóveda: se
   * pinta antes de abrirla. Como función recibe la franja «Desbloqueando…» para
   * ponerla donde quiera; si no, va encima.
   */
  skeleton?: ComponentChildren | ((status: JSX.Element) => ComponentChildren);
  /**
   * Cuánto se espera antes de enseñar la franja «Desbloqueando…» sobre el esqueleto
   * (`defaultStripDelayMs` por defecto; 0, enseguida). Sustituible en pruebas.
   */
  stripDelayMs?: number;
  /** Cada cuánto se mira lo que lleva hecho la bóveda mientras abre. Sustituible en pruebas. */
  activityIntervalMs?: number;
  children: ComponentChildren | ((vault: PqVault) => ComponentChildren);
}

/**
 * Una bóveda que abre enseguida no enseña puerta ninguna: la app carga, como cualquier
 * otra. Antes, cada entrada en Drive o en Mail empezaba con «Desbloqueando tus datos
 * cifrados…» aunque durase un instante, y parecía que cada app tenía su propia puerta.
 * Si tarda más que esto, la franja dice qué pasa.
 */
const defaultStripDelayMs = 1200;

const defaultOpenVault = (options: PqVaultOpenOptions): Promise<PqVault> => PqVault.open(options);
const defaultResetVault = (options: PqVaultOpenOptions): Promise<PqVault> => PqVault.reset(options);
/** Cancela la marca que haya ahora (la que la persona tiene delante). */
const defaultCancelCopy = async (options: PqVaultCopyOptions): Promise<void> => {
  const marker = await readPqVaultCopy(options);
  if (marker) await cancelPqVaultCopy(options, marker.id);
};

/**
 * Puerta de cifrado post-cuántico directo (ADR 0086).
 *
 * Abre la bóveda `age-MLKEM768-X25519-v1` del usuario mediante el puente de
 * Sytue ID (`id.<dominio>`) y `services/drive` (`/api/pq-vault/*`), sin pasar
 * por Synapse ni cargar `matrix-js-sdk`.
 */
export function PqVaultGate({
  actor,
  tenant,
  locale,
  product,
  basePath,
  prepare,
  activate,
  detach,
  close,
  openVault = defaultOpenVault,
  resetVault = defaultResetVault,
  cancelCopy = defaultCancelCopy,
  sourceReleaser,
  sourceRetired,
  navigate = (url) => window.location.assign(url),
  autoSignIn = true,
  prewarm,
  background = false,
  skeleton,
  stripDelayMs = defaultStripDelayMs,
  activityIntervalMs = 2000,
  children,
}: PqVaultGateProps): JSX.Element {
  const fixture = useContext(MatrixStorageFixtureContext);
  // En segundo plano solo con hijos estáticos: los que reciben la bóveda la esperan.
  const enSegundoPlano = background && typeof children !== 'function';
  const resolvedBase = useMemo(
    () => normalizeBase(basePath ?? prefijoDeApp(product === 'hub' ? 'one' : product) ?? ''),
    [basePath, product],
  );
  // Solo Drive suelta su fuente al vaciar: es la app cuya bóveda importa del servidor.
  const releaseOwner = useMemo(
    () => (!fixture && tenant && product === 'drive' ? { actor, tenant, product } : null),
    [fixture, actor, tenant, product],
  );
  const releaser = useMemo<SourceReleaser | null>(
    () =>
      sourceReleaser !== undefined
        ? sourceReleaser
        : releaseOwner
          ? sourceReleaseClient({ ...releaseOwner, basePath: resolvedBase })
          : null,
    [sourceReleaser, releaseOwner, resolvedBase],
  );
  const releaserRef = useRef(releaser);
  useEffect(() => {
    releaserRef.current = releaser;
  });
  const translate = useMemo(() => createTranslate(locale), [locale]);
  const t = (key: PqVaultGateMessage): string => translate(key);

  const [vault, setVault] = useState<PqVault | null>(null);
  const [ready, setReady] = useState(false);
  const [disabled, setDisabled] = useState(false);
  const [busy, setBusy] = useState(!fixture);
  const [needSignIn, setNeedSignIn] = useState(false);
  // Sytue ID pide identificarse de nuevo (`reauth`): el inicio de sesión va con
  // `reauth=1` (`max_age=0`), que obliga a teclear la clave aunque haya sesión.
  const [needReauth, setNeedReauth] = useState(false);
  const [wrongKey, setWrongKey] = useState(false);
  // Otro dispositivo está pasando su Drive de Matrix a esta bóveda (ADR 0086).
  const [copying, setCopying] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  // «Vaciar» del Drive no soltó ni vació nada porque una fusión tiene cerrada la
  // organización (`merging`): basta con esperar. No es `error`, que se pinta en rojo.
  const [merging, setMerging] = useState(false);
  const [error, setError] = useState<PqVaultGateMessage | null>(null);
  // El código corto del último fallo genérico (`prepare/drive.import.row_heads`): va
  // en «Más información» y en la consola, para saber qué comprobación lo rechazó.
  const [failureCode, setFailureCode] = useState<string | null>(null);
  // Si «Vaciar» puede arreglar ese fallo genérico (`vaciarPuedeArreglar`); si no, la
  // puerta solo deja reintentar y volver a entrar.
  const [vaciable, setVaciable] = useState(true);
  const [show, setShow] = useState(false);
  const [resetting, setResetting] = useState(false);
  // Mail: preguntando si el servidor aún tiene su copia, y lo que contestó.
  const [asking, setAsking] = useState(false);
  const [retirada, setRetirada] = useState(false);
  const [understood, setUnderstood] = useState(false);
  // Vaciar que suelta la fuente (Drive): la casilla de lo que se pierde al soltarla.
  const [releaseUnderstood, setReleaseUnderstood] = useState(false);
  const [tick, setTick] = useState(0);
  const tickRef = useUltimo(tick);
  // La apertura lleva ya un rato: toca enseñar la franja sobre el esqueleto.
  const [tarda, setTarda] = useState(false);
  // Lo que la bóveda lleva leído y guardado mientras abre (`PqVault.activity`): con un
  // buzón grande son minutos, y sin esto la franja parecía colgada.
  const [actividad, setActividad] = useState<{ read: number; written: number } | null>(null);
  // En segundo plano, hasta que la app está lista la bóveda ni se empieza a abrir.
  const [aplazada, setAplazada] = useState(enSegundoPlano && !fixture);
  const esperaHechaRef = useRef(!enSegundoPlano);
  // Cuántas barras enseñan el candado: con alguna, no se pinta el flotante.
  const [reclamado, setReclamado] = useState(0);
  const calentar = prewarm;
  const calentarRef = useRef(calentar);

  const liveVaultRef = useRef<PqVault | null>(null);
  // La navegación por defecto es una función nueva en cada pintado: el efecto que
  // abre la bóveda no depende de ella. La última se apunta tras pintar (`useUltimo`),
  // no durante el pintado: escribir una ref ahí es lo que el lint rechaza.
  const navigateRef = useUltimo(navigate);
  const resetRequestedRef = useRef(false);
  // Lo que se vio de la bóveda cuando la clave no la abrió: vaciar solo vacía eso.
  const wrongExpectRef = useRef<PqVaultExpect | undefined>(undefined);
  // La fuente que suelta el mismo vaciado (Drive, D17): la época que se leyó al
  // pulsar «Vaciar», con la sesión comprobada. Sin ella (legacy), se vacía sin más.
  const releaseRef = useRef<PqVaultRelease | null>(null);
  const hasFunctionChildrenRef = useRef(typeof children === 'function');
  const prepareRef = useRef(prepare);
  const activateRef = useRef(activate);
  const detachRef = useRef(detach);
  const closeRef = useRef(close);
  useEffect(() => {
    hasFunctionChildrenRef.current = typeof children === 'function';
    prepareRef.current = prepare;
    activateRef.current = activate;
    detachRef.current = detach;
    closeRef.current = close;
    calentarRef.current = calentar;
  });

  const syntheticVault = useMemo<PqVault | null>(() => {
    if (!fixture) return null;
    return {
      scope: Object.freeze({ tenant: tenant ?? 'fixture', subject: actor, product }),
      profile: pqVaultProfile,
      idOrigin: 'https://id.fixture.invalid',
      vaultId: '!pq_fixture',
      keyId: 'fixture000000000000000000000000000000000000000000000000000000000',
      recipient: 'age1pq1fixture',
      isClosed: false,
      close: () => {},
      closeAndDrain: async () => {},
    } as unknown as PqVault;
  }, [fixture, actor, tenant, product]);

  useEffect(() => {
    if (syntheticVault) {
      setVault(syntheticVault);
      setReady(true);
      setBusy(false);
      setDisabled(false);
      setNeedSignIn(false);
      setWrongKey(false);
      setError(null);
      return;
    }

    const controller = new AbortController();
    let mounted = true;
    let opened: PqVault | null = null;
    // Si la bóveda no llegó a usar el worker precalentado, se termina.
    let soltarNucleo: (() => void) | undefined;
    let teardownStarted = false;

    const teardown = (instance: PqVault | null): Promise<void> => {
      if (!instance || teardownStarted) return Promise.resolve();
      teardownStarted = true;
      if (liveVaultRef.current === instance) liveVaultRef.current = null;
      detachRef.current?.(instance);
      instance.close();
      return closeThenDrain(closeRef.current?.(instance), instance);
    };

    const unregisterLogout = registerLogoutCleanup(async () => {
      controller.abort();
      const instance = opened ?? liveVaultRef.current;
      // Cerrar sesión olvida el desbloqueo de este equipo (ADR 0098). Sin la sesión ya no
      // lo abría nadie; esto además no deja el rastro.
      await instance?.forgetUnlock?.();
      await teardown(instance);
    });

    setVault(null);
    setReady(false);
    setDisabled(false);
    setBusy(true);
    setNeedSignIn(false);
    setNeedReauth(false);
    setWrongKey(false);
    setCopying(false);
    setMerging(false);
    setError(null);
    setFailureCode(null);

    // De vuelta de Sytue ID con «Seguir sin desbloquear»: esta pestaña no vuelve sola.
    if (takeUnlockSkip()) holdAutoSignIn(product);
    let shouldReset = resetRequestedRef.current;
    resetRequestedRef.current = false;
    let expect = shouldReset ? wrongExpectRef.current : undefined;
    wrongExpectRef.current = undefined;
    // De vuelta de identificarse tras un «vaciar» que no llegó a vaciar: contra lo
    // que se vio entonces, si se vio.
    if (!shouldReset) {
      const intent = takeResetIntent(product, actor, tenant);
      if (intent) {
        shouldReset = true;
        expect = intent.expect;
      }
    }
    let release = shouldReset ? releaseRef.current : null;
    releaseRef.current = null;
    // Un vaciado confirmado que no llegó al servidor porque había que volver a
    // entrar: a la vuelta se repite. Si soltaba la fuente, con su época: repetirlo
    // sin ella vaciaría la bóveda dejando la fuente congelada, y la bóveda nueva no
    // tendría de dónde importar el Drive.
    // Con lo visto de la bóveda (el `expect` del fallo, o el que ya traía este
    // vaciado): la vuelta vacía esa, no lo que otro dispositivo publique mientras.
    const rememberEmpty = (pending: PqVaultRelease | null, seen: PqVaultExpect | undefined) => {
      if (pending && releaseOwner) rememberPendingEmpty(releaseOwner, pending.epoch, seen);
      else rememberResetIntent(product, actor, tenant, seen);
    };
    // Dónde iba la apertura cuando falló: vaciar o soltar la fuente, abrir la
    // bóveda, o preparar la app sobre ella (la importación de Drive).
    let stage: 'release' | 'open' | 'prepare' = 'open';
    // Este vaciado ya es la vuelta de identificarse para soltar la fuente. Si el
    // servicio vuelve a pedirlo, no se manda otra vez a Sytue ID: con una
    // identificación que nunca le basta (una passkey sin verificación de usuario en
    // una cuenta con segundo factor, un reloj desfasado) cada vuelta repetía el viaje
    // y la pestaña no salía del bucle. Se para con el aviso y «Vaciar», como antes de
    // D17, y otro viaje es otro clic de la persona.
    let returnedFromReauth = false;
    void (async () => {
      try {
        // Una app que no guarda nada en la bóveda no reparte su primera carga con
        // el núcleo: se espera a que esté lista, una sola vez.
        if (!esperaHechaRef.current) {
          await cuandoAppLista(controller.signal);
          if (!mounted || controller.signal.aborted) return;
          esperaHechaRef.current = true;
          setAplazada(false);
        }
        // De vuelta de Sytue ID tras confirmar «vaciar»: se vacía soltando la época
        // que la persona vio, sin volver a preguntar. La sesión es la nueva (la de
        // haberse identificado): se lee otra vez con la fuente. Si otra pestaña ya la
        // soltó (legacy), se vacía sin más; si está en otra época, el servidor no
        // suelta ni vacía nada (`source_changed`).
        const pendingRelease = releaserRef.current;
        if (!shouldReset && pendingRelease && releaseOwner) {
          const confirmed = takePendingEmpty(releaseOwner);
          if (confirmed) {
            stage = 'release';
            const now = await pendingRelease.frozen(controller.signal);
            release = now ? releaseFor(pendingRelease, confirmed.epoch, now.session) : null;
            expect = confirmed.expect;
            shouldReset = true;
            returnedFromReauth = true;
            stage = 'open';
          }
        }
        controller.signal.throwIfAborted();
        // El núcleo empieza a bajar YA, en paralelo con el bootstrap, las claves y el
        // puente: lo arranca la propia apertura (`PqVault.open`). Un `prewarm` propio
        // (las pruebas) se arranca aquí, igual de pronto.
        soltarNucleo = calentarRef.current?.();
        const openFn = shouldReset ? resetVault : openVault;
        const instance = await openFn({
          actor,
          tenant,
          product,
          basePath: resolvedBase,
          signal: controller.signal,
          // Solo Mail firma acciones de entrada contra Sytue ID (ADR 0087, ADR 0095).
          registerSigningKey: product === 'mail',
          ...(expect ? { expect } : {}),
          ...(release ? { release } : {}),
        });
        opened = instance;
        if (!mounted || controller.signal.aborted) {
          await teardown(instance);
          return;
        }
        if (
          instance.scope.subject !== actor ||
          (tenant !== undefined && instance.scope.tenant !== tenant) ||
          instance.scope.product !== product
        ) {
          await teardown(instance);
          throw new PqVaultError('identity');
        }
        liveVaultRef.current = instance;
        if (prepareRef.current) {
          stage = 'prepare';
          await prepareRef.current(instance, controller.signal);
        }
        if (!mounted || controller.signal.aborted || instance.isClosed) {
          await teardown(instance);
          return;
        }
        forgetAutoSignIn(product);
        setVault(instance);
        setReady(true);
        setBusy(false);
        activateRef.current?.(instance);
      } catch (failure) {
        // La bóveda no llegó a abrirse (ni, con `shouldReset`, a vaciarse).
        const notOpened = opened === null;
        if (opened) {
          await teardown(opened).catch(() => {});
          opened = null;
        }
        if (!mounted || controller.signal.aborted) return;
        setBusy(false);
        if (failure instanceof PqVaultDisabledError) {
          if (!hasFunctionChildrenRef.current) {
            setDisabled(true);
            return;
          }
          setError('matrix.failed');
          return;
        }
        if (failure instanceof PqVaultError) {
          // Soltar la fuente al vaciar pide una identificación reciente: no se soltó
          // ni se vació nada. A la vuelta se repite con la MISMA época, sin volver a
          // preguntar (takePendingEmpty). Como antes de D17, sin esperar a autoSignIn:
          // la persona acaba de confirmar vaciar. Si ya es esa vuelta, no se va otra
          // vez (`returnedFromReauth`): sigue abajo, al aviso con «Vaciar».
          if (
            failure.reason === 'source_reauth' &&
            release &&
            releaseOwner &&
            notOpened &&
            !returnedFromReauth
          ) {
            rememberPendingEmpty(releaseOwner, release.epoch, failure.expect ?? expect);
            // Es un viaje que pidió la persona: levanta la espera de «Seguir sin
            // desbloquear» (D4) para que la vuelta pueda ir sola a por la clave.
            rememberAutoSignIn(product, Date.now());
            setBusy(true);
            navigateRef.current(
              buildSignInUrl(resolvedBase, window.location.pathname + window.location.search, {
                reauth: true,
              }),
            );
            return;
          }
          // La clave es de la cuenta y vive en Sytue ID: sin ella aquí, con una que
          // no es la de la bóveda o con Sytue ID pidiendo identificarse de nuevo, se
          // va a buscarla sin pedir nada a la persona (una vez; ver autoSignIn).
          // También en segundo plano (Calendar, Notes…): antes ahí se dejaba el
          // candado en «atención» y había que pulsarlo y volver a Sytue ID a mano;
          // con iniciar sesión tiene que bastar. La bóveda se abre en cuanto la app
          // está lista, así que el viaje es al entrar, no a mitad de algo.
          if (
            (failure.reason === 'signin' ||
              failure.reason === 'reauth' ||
              failure.reason === 'wrong') &&
            autoSignIn &&
            takeAutoSignIn(product, Date.now())
          ) {
            if (failure.reason === 'signin' && shouldReset && notOpened)
              rememberEmpty(release, failure.expect ?? expect);
            setBusy(true);
            navigateRef.current(
              buildSignInUrl(resolvedBase, window.location.pathname + window.location.search, {
                reauth: failure.reason === 'reauth',
              }),
            );
            return;
          }
          if (failure.reason === 'signin') {
            if (shouldReset && notOpened) rememberEmpty(release, failure.expect ?? expect);
            setNeedSignIn(true);
            return;
          }
          if (failure.reason === 'reauth') {
            setNeedReauth(true);
            setNeedSignIn(true);
            return;
          }
          if (failure.reason === 'wrong') {
            wrongExpectRef.current = failure.expect;
            setWrongKey(true);
            return;
          }
          if (failure.reason === 'copy') {
            setCopying(true);
            return;
          }
        }
        // La organización en plena fusión (503 `private_storage_admission_closed`): no
        // se escribió nada. Al vaciar soltando la fuente (D17), no se soltó ni se vació;
        // al abrir o preparar la app, no se congeló la fuente ni se publicó un registro.
        // Llega como `merging` de la bóveda, como el 503 del cliente HTTP (congelar el
        // Drive en `legacy`) o dentro del rechazo del núcleo de Mail (`fusionEnCurso`).
        // Se dice sin tono de error y NO se repite solo: la fusión puede durar, y vaciar
        // es algo que la persona confirma cada vez. «Vaciar» sigue ahí para cuando
        // acabe, contra lo mismo visto (`expect`) si este vaciado lo llevaba (la clave
        // que no abría): lo que otro dispositivo publique mientras no lo vio nadie al
        // confirmar. Solo si este paso ya era un vaciado (`vaciarPuedeArreglar`): la
        // fusión no es de lo guardado, y en una apertura que nadie pidió vaciar (crear
        // la bóveda escribe sus claves con el mismo PUT) «Vaciar» sería un borrado ante
        // nada que fallara (D14).
        if (fusionEnCurso(failure)) {
          wrongExpectRef.current = expect;
          setVaciable(vaciarPuedeArreglar(product, stage, failure, shouldReset));
          setMerging(true);
          return;
        }
        // Cualquier otro fallo (clave que no cuadra, bóveda corrupta, migración que
        // no entra) deja reintentar y volver a entrar; vaciar, solo si puede venir de
        // lo guardado (`vaciarPuedeArreglar`). Con su código: sin él, en producción
        // no había forma de saber qué comprobación fue.
        const code = `${stage}/${vaultFailureCode(failure)}`;
        console.warn(`[sytue] la bóveda de ${product} no abrió: ${code}`);
        setFailureCode(code);
        setVaciable(vaciarPuedeArreglar(product, stage, failure, shouldReset));
        setError('vault.failed');
      } finally {
        soltarNucleo?.();
      }
    })();

    return () => {
      mounted = false;
      unregisterLogout();
      soltarNucleo?.();
      controller.abort();
      void teardown(opened ?? liveVaultRef.current);
    };
  }, [
    actor,
    tenant,
    product,
    resolvedBase,
    syntheticVault,
    openVault,
    resetVault,
    releaseOwner,
    autoSignIn,
    enSegundoPlano,
    tick,
    // Estable (`useUltimo`): está para el lint, no vuelve a abrir la bóveda.
    navigateRef,
  ]);

  // «Vaciar»: con fuente en el servidor (Drive), se lee en qué época está la fuente
  // y el MISMO vaciado la suelta (D17): el servidor compara esa época y lo visto de la
  // bóveda en una transacción, y o suelta y vacía, o no toca nada. Si para soltarla
  // hay que identificarse otra vez, el efecto vuelve aquí a la vuelta.
  const emptyVault = async () => {
    const current = releaserRef.current;
    if (current && releaseOwner) {
      setBusy(true);
      setError(null);
      setWrongKey(false);
      setMerging(false);
      let frozen: FrozenSource | null;
      try {
        frozen = await current.frozen();
      } catch {
        setBusy(false);
        setFailureCode('release/failed');
        // No se tocó nada: «Vaciar» repite lo que la persona ya confirmó.
        setVaciable(true);
        setError('vault.failed');
        return;
      }
      releaseRef.current = frozen ? releaseFor(current, frozen.epoch, frozen.session) : null;
    }
    resetRequestedRef.current = true;
    setTick((value) => value + 1);
  };

  useEffect(() => {
    if (!busy) {
      setActividad(null);
      return undefined;
    }
    const mirar = (): void => {
      const abierta = liveVaultRef.current;
      const hecho = abierta && !abierta.isClosed ? abierta.activity : undefined;
      if (!hecho || hecho.read + hecho.written <= 0) return;
      setActividad((antes) =>
        antes && antes.read === hecho.read && antes.written === hecho.written
          ? antes
          : { read: hecho.read, written: hecho.written },
      );
    };
    const timer = setInterval(mirar, activityIntervalMs);
    return () => clearInterval(timer);
  }, [busy, activityIntervalMs]);

  const conEsqueleto = skeleton !== undefined;
  useEffect(() => {
    if (!busy || !conEsqueleto) {
      setTarda(false);
      return undefined;
    }
    if (stripDelayMs <= 0) {
      setTarda(true);
      return undefined;
    }
    const timer = setTimeout(() => setTarda(true), stripDelayMs);
    return () => clearTimeout(timer);
  }, [busy, conEsqueleto, stripDelayMs]);

  const bound =
    vault !== null &&
    ready &&
    !vault.isClosed &&
    vault.scope.subject === actor &&
    (tenant === undefined || vault.scope.tenant === tenant) &&
    vault.scope.product === product;

  // El estado para el candado de la barra: nada mientras la bóveda ni se ha empezado
  // a abrir (segundo plano) o si no hay cifrado en este despliegue.
  const estado: VaultIndicatorState | null =
    aplazada || disabled ? null : bound ? 'abierta' : busy ? 'abriendo' : 'atencion';
  const abrirDetalles = useCallback(() => setShow(true), []);
  const reclamar = useCallback(() => {
    setReclamado((value) => value + 1);
    return () => setReclamado((value) => value - 1);
  }, []);
  const status = useMemo<VaultStatus | null>(
    () => (estado ? { estado, abrirDetalles, reclamar } : null),
    [estado, abrirDetalles, reclamar],
  );
  // Dentro de la shell (Drive, Docs): la barra de arriba enseña este estado.
  const sink = useContext(VaultStatusSinkContext);
  useEffect(() => {
    sink?.(status);
  }, [sink, status]);
  useEffect(() => () => sink?.(null), [sink]);
  const enLaBarra = sink !== null || reclamado > 0;

  if (disabled && typeof children !== 'function' && !enSegundoPlano) {
    return <>{children}</>;
  }

  // Con `reauth` (Sytue ID pide identificarse de nuevo), con `max_age=0`: si no,
  // el relevo entrega el código con la sesión de antes y vuelve el 403.
  const signIn = (): void => {
    rememberAutoSignIn(product, Date.now());
    navigate(
      buildSignInUrl(resolvedBase, window.location.pathname + window.location.search, {
        reauth: needReauth && needSignIn,
      }),
    );
  };

  // Un fallo genérico que vaciar no arregla (`vaciarPuedeArreglar`): «Reintentar» va
  // primero y el aviso es el de la app nativa en ese caso (`matrix.failed`), que no
  // promete un «Vaciar» que no está.
  const soloReintentar = error === 'vault.failed' && !vaciable && !wrongKey;
  const retry = (): void => setTick((value) => value + 1);
  // En Mail, qué se pierde depende de si el servidor guarda aún su copia: se pregunta ahora
  // y no al abrir. Si mientras tanto se reintentó, el diálogo ya no viene a cuento.
  const pedirVaciar = async (): Promise<void> => {
    setUnderstood(false);
    setReleaseUnderstood(false);
    if (product === 'mail' && !fixture) {
      setAsking(true);
      const perdida = await (
        sourceRetired ??
        (() =>
          tenant
            ? mailSourceRetired({ actor, tenant, basePath: resolvedBase })
            : Promise.resolve(true))
      )().catch(() => true);
      setAsking(false);
      if (tickRef.current !== tick) return;
      setRetirada(perdida);
    }
    setResetting(true);
  };
  // Lo destructivo, aparte y sin relleno: no puede leerse como «Reintentar».
  const botonVaciar = (
    <div class="border-border-subtle border-t pt-3">
      <Button
        variant="ghost"
        size="sm"
        leadingIcon={<Icon name="trash" size={16} />}
        loading={asking}
        onClick={() => void pedirVaciar()}
      >
        {t('vault.empty')}
      </Button>
    </div>
  );

  // La jerga (algoritmos, perfil, huella de la clave) va en «Más información»: la
  // pantalla dice qué pasa y qué hacer. El barrido de pantallas reconoce la puerta
  // por `data-sytue-boveda`, no por este texto (`test/e2e/tests/puerta-cifrado.ts`).
  const contents = (
    <div class="flex flex-col gap-4">
      <h1 class="sytue-h3">{t('matrix.title')}</h1>
      <p class="text-text-muted text-sm">{t('matrix.subtitle')}</p>
      {error ? (
        <p class="text-danger-text text-sm" role="alert">
          {t(
            soloReintentar
              ? 'matrix.failed'
              : error === 'vault.failed'
                ? textosVaciar(product).fallo
                : error,
          )}
        </p>
      ) : null}
      {busy ? (
        <p class="flex items-center gap-2" role="status">
          <Spinner size={18} />
          {t('matrix.unlocking')}
        </p>
      ) : null}
      {!busy && needSignIn ? (
        <div class="flex flex-col gap-3">
          <p class="text-text-muted text-sm">{t('matrix.signInBody')}</p>
          <Button onClick={signIn}>{t('matrix.signIn')}</Button>
        </div>
      ) : null}
      {!busy && (wrongKey || error === 'vault.failed') ? (
        <div class="flex flex-col gap-3">
          {wrongKey ? <p class="text-text-muted text-sm">{t('vault.wrongKey')}</p> : null}
          {soloReintentar ? (
            <div class="flex flex-wrap gap-2">
              <Button onClick={retry}>{t('action.retry')}</Button>
              <Button variant="secondary" onClick={signIn}>
                {t('vault.signInAgain')}
              </Button>
            </div>
          ) : (
            <div class="flex flex-wrap gap-2">
              <Button onClick={signIn}>{t('vault.signInAgain')}</Button>
              <Button variant="secondary" onClick={retry}>
                {t('action.retry')}
              </Button>
            </div>
          )}
          {soloReintentar ? null : botonVaciar}
        </div>
      ) : null}
      {!busy && merging ? (
        <div class="flex flex-col gap-3">
          {/* Un aviso, no un error: la fusión no es culpa de nadie y basta con esperar. */}
          <p class="text-text-muted text-sm" role="status">
            {t('vault.releaseMerging')}
          </p>
          <div class="flex flex-wrap gap-2">
            <Button variant="secondary" onClick={retry}>
              {t('action.retry')}
            </Button>
          </div>
          {vaciable ? botonVaciar : null}
        </div>
      ) : null}
      {!busy && copying ? (
        <div class="flex flex-col gap-3">
          <p class="text-text-muted text-sm" role="status">
            {t('vault.copyInProgress')}
          </p>
          <p class="text-text-muted text-sm">{t('vault.copyCancelHint')}</p>
          <div class="flex flex-wrap gap-2">
            <Button onClick={() => setTick((value) => value + 1)}>{t('action.retry')}</Button>
            <Button
              variant="secondary"
              disabled={cancelling}
              onClick={() => {
                setCancelling(true);
                void cancelCopy({ actor, tenant, product, basePath: resolvedBase })
                  .catch(() => {})
                  .finally(() => {
                    setCancelling(false);
                    setTick((value) => value + 1);
                  });
              }}
            >
              {t('vault.copyCancel')}
            </Button>
          </div>
        </div>
      ) : null}
      {bound ? <p class="text-success-text">{t('matrix.trusted')}</p> : null}
      {!busy &&
      !bound &&
      !needSignIn &&
      !wrongKey &&
      !copying &&
      !merging &&
      error !== 'vault.failed' ? (
        <Button variant="secondary" onClick={() => setTick((value) => value + 1)}>
          {t('action.retry')}
        </Button>
      ) : null}
      <details class="text-text-muted text-sm">
        <summary class="w-fit cursor-pointer select-none">{t('vault.moreInfo')}</summary>
        <p class="mt-2 font-mono text-xs break-all">
          ML-KEM-768 + X25519 · {pqVaultProfile}
          {bound && vault ? ` · ${vault.keyId.slice(0, 16)}` : ''}
        </p>
        {!bound && error === 'vault.failed' && failureCode ? (
          <p class="mt-1 font-mono text-xs break-all" data-sytue-boveda-fallo={failureCode}>
            {failureCode}
          </p>
        ) : null}
      </details>
    </div>
  );

  // El candado de reserva, solo si ninguna barra de la suite lo enseña (la shell
  // nativa no tiene barra). Abierta o pidiendo atención; nunca mientras abre. Sube
  // por encima del botón flotante de la app cuando lo hay, en vez de taparlo.
  const candado =
    status && !enLaBarra && status.estado !== 'abriendo' ? (
      <IconButton
        label={t(status.estado === 'atencion' ? 'vault.attention' : 'matrix.title')}
        size="lg"
        class="sytue-popover-surface border-border-subtle fixed right-[max(0.75rem,var(--sytue-safe-right,0px))] bottom-[max(0.75rem,var(--sytue-safe-bottom,0px))] z-40 border shadow-[var(--shadow-sm)] [body:has([data-sytue-fab])_&]:bottom-[calc(max(1rem,var(--sytue-safe-bottom,0px))+4.5rem)]"
        onClick={abrirDetalles}
      >
        <>
          <Icon name="lock" size={16} />
          {status.estado === 'atencion' ? (
            <span
              class="bg-danger absolute top-1.5 right-1.5 h-2 w-2 rounded-full"
              aria-hidden="true"
            />
          ) : null}
        </>
      </IconButton>
    ) : null;

  const detalles = (
    <Modal open={show} onClose={() => setShow(false)} title={t('matrix.title')}>
      {contents}
    </Modal>
  );

  // Con fuente en el servidor (Drive), vaciar la suelta antes (`emptyVault`): se
  // vuelve a la copia de cuando pasó al cifrado y se pierde lo escrito después,
  // también lo que no era de Matrix. Lo dice la casilla de soltar (ADR 0091), la
  // misma que la de la fuente retenida; la de vaciar solo habla de la clave.
  const sueltaFuente = releaser !== null && releaseOwner !== null;
  const confirmado = understood && (!sueltaFuente || releaseUnderstood);
  const vaciar = (
    <Modal open={resetting} onClose={() => setResetting(false)} title={t('vault.emptyTitle')}>
      <div class="flex flex-col gap-4">
        <p class="text-text-muted text-sm">{t(textosVaciar(product, retirada).cuerpo)}</p>
        <Checkbox
          checked={understood}
          onChange={(event) => setUnderstood(event.currentTarget.checked)}
          label={t(textosVaciar(product, retirada).casilla)}
        />
        {sueltaFuente ? (
          <Checkbox
            checked={releaseUnderstood}
            onChange={(event) => setReleaseUnderstood(event.currentTarget.checked)}
            label={t('vault.releaseUnderstood')}
          />
        ) : null}
        <Button
          variant="danger"
          disabled={!confirmado || busy}
          onClick={() => {
            if (!confirmado) return;
            setResetting(false);
            setUnderstood(false);
            setReleaseUnderstood(false);
            void emptyVault();
          }}
        >
          {t('vault.empty')}
        </Button>
      </div>
    </Modal>
  );

  // En segundo plano, el árbol de la app es SIEMPRE el mismo: que la bóveda abra,
  // falle o no exista no la vuelve a montar (perdería su estado y repetiría sus
  // peticiones). Lo que no esté abierto se enseña en el candado, no encima de la app.
  if (enSegundoPlano) {
    return (
      <I18nProvider locale={locale}>
        <VaultStatusContext.Provider value={status}>
          <ToastProvider isolated>{children}</ToastProvider>
        </VaultStatusContext.Provider>
        {candado}
        {detalles}
        {vaciar}
      </I18nProvider>
    );
  }

  // La franja discreta «Desbloqueando…» del esqueleto. Nada de la bóveda: solo dice
  // que se está abriendo. No sale hasta que la apertura tarda (ver `tarda`).
  const franja = (
    <p
      class="text-text-muted border-border-subtle bg-surface flex items-center gap-2 border-b px-4 py-2 text-sm"
      role="status"
    >
      <Spinner size={14} />
      <span>{t('matrix.unlocking')}</span>
      {actividad ? (
        <span class="tabular-nums" data-sytue-boveda-actividad="true">
          {translate('vault.working', { read: actividad.read, written: actividad.written })}
        </span>
      ) : null}
    </p>
  );

  let pantalla: ComponentChildren;
  if (bound && vault) {
    pantalla = (
      <>
        <VaultStatusContext.Provider value={status}>
          <ToastProvider isolated>
            {typeof children === 'function' ? children(vault) : children}
          </ToastProvider>
        </VaultStatusContext.Provider>
        {candado}
        {detalles}
      </>
    );
  } else if (skeleton !== undefined && busy) {
    // Abriendo, con esqueleto: el armazón de la app, sin nada descifrado. El barrido
    // de pantallas lo cuenta como puerta abriéndose.
    pantalla = (
      <div class="contents" data-sytue-boveda="abriendo" aria-busy="true">
        <VaultStatusContext.Provider value={status}>
          {typeof skeleton === 'function' ? (
            skeleton(tarda ? franja : <></>)
          ) : (
            <>
              {tarda ? franja : null}
              {skeleton}
            </>
          )}
        </VaultStatusContext.Provider>
      </div>
    );
  } else {
    pantalla = (
      <main
        class="mx-auto flex w-full max-w-xl flex-col p-6"
        data-sytue-boveda={busy ? 'abriendo' : 'cerrada'}
      >
        {contents}
      </main>
    );
  }

  return (
    <I18nProvider locale={locale}>
      {pantalla}
      {vaciar}
    </I18nProvider>
  );
}
