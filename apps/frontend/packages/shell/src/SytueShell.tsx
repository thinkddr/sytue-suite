/**
 * SytueShell — la Sytue Shell montable en CUALQUIER app Astro+Preact. Compone
 * la TopBar global (logo de la suite + busqueda global + app switcher de 9
 * puntos + notificaciones + presencia + menu de cuenta) y provee el contexto de
 * shell (Hub, usuario, app actual). Toda app de la suite la monta para lograr
 * experiencia unica. docs/CONVENTIONS.md §11, docs/design.md §2.
 *
 * Uso (isla Preact en Astro):
 *   <SytueShell client:load currentApp="mail" user={user} hubBaseUrl="https://hub.sytue.eu" accessToken={token} />
 *
 * El token de acceso lo entrega el BFF (nunca se persiste en el cliente fuera
 * de memoria); para refresco transparente, pasar un getter.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useCallback, useContext, useEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Avatar,
  BarraUnicaContext,
  CLASE_DISCO_LIMPIO,
  CLASE_TITULO_LIMPIO,
  ThemeProvider,
  ToastProvider,
  TopBar,
  SkipLink,
  nombreCorto,
  type DestinosBarra,
} from '@sytue/ui';
import { HubClient, bearer } from '@sytue/api-clients';
import { activateNativeOffline } from '@sytue/offline';
import { useConnectivity } from '@sytue/offline/preact';
import type { SytueUser } from '@sytue/auth';
import type { Locale } from '@sytue/i18n';
import { I18nProvider, useT } from '@sytue/i18n/preact';
import { appDomains, type ProductKey, appUrl } from '@sytue/config';
import { listenForDeepLinks, inNativeShell } from './openInApp.js';
import { publicarViewportVisual } from './viewportVisual.js';
import { fotoConVersion } from './avisos.js';
import { ShellContext, useShell } from './context.js';
import { tokenTieneOrganizacion } from './tenantClaim.js';
import { GlobalSearch } from './GlobalSearch.js';
import { AppSwitcher } from './AppSwitcher.js';
import { NotificationCenter } from './NotificationCenter.js';
import { AccountMenu } from './AccountMenu.js';
import { ProveedorDePaleta } from './PaletaDeLaSuite.js';
import { HojaDeAtajosDeLaSuite } from './HojaDeAtajos.js';
import { publicarIdentidad } from './sesionDeLaPagina.js';
import {
  VaultStatusButton,
  VaultStatusContext,
  VaultStatusSinkContext,
  type VaultStatus,
} from './matrix/vault-status.js';

export interface SytueShellProps {
  /** App actual (resalta su icono en el app switcher). */
  currentApp: ProductKey;
  /** Usuario autenticado (de /auth/session). */
  user: SytueUser;
  /** URL base del Hub (por defecto el Hub del apex actual: dev localhost / prod .eu). */
  hubBaseUrl?: string;
  /** Token de acceso o getter (lo provee el BFF). */
  accessToken: string | (() => string | Promise<string>);
  /** Si se muestra la barra de busqueda global (por defecto true). */
  showSearch?: boolean;
  /**
   * Idioma ya negociado en el servidor (`negotiateLocale` de @sytue/i18n con las
   * cabeceras de la peticion). Si se omite, la shell lo deduce del `<html lang>`
   * al hidratar. docs/CONVENTIONS.md §13.1.
   */
  locale?: Locale;
  /**
   * Cabecera móvil limpia (referencia Mail): por debajo de 768 px funde la barra de la
   * suite y `BarraMovil` en una sola barra sobre `bg-surface` con botón circular de
   * menú/volver, título limpio, selector de aplicaciones con el icono del producto y
   * avatar de cuenta. Por defecto `true` en todas las apps de la suite.
   */
  cabeceraMovilLimpia?: boolean;
  /** Contenido renderizado bajo la topbar (la propia app). */
  children?: ComponentChildren;
}

const OFFLINE_PRODUCTS = new Set<ProductKey>([
  'mail',
  'drive',
  'calendar',
  'contacts',
  'docs',
  'sheets',
  'slides',
  'rooms',
]);

const ONBOARDING_URL = appUrl('one', 'bienvenida');

/**
 * Aviso de organización sin derecho de uso.
 *
 * Cuando Sytue ID emite el token en modo bootstrap —sesión SIN organización,
 * porque la suscripción de esa organización no está activa— los diez servicios
 * responden 403 `no_active_organization` a TODA petición de datos. Cada app lo
 * enseñaba como lo que parecía desde dentro: «no se pudieron cargar las
 * carpetas», «no se pudieron cargar los canales». Diez mensajes distintos, la
 * misma causa, y ninguno la nombraba ni decía adónde ir.
 *
 * Va en la shell porque es lo único que está en las diez superficies, y se lee
 * del propio token: no hace ninguna petición, así que aparece incluso cuando
 * todas las demás están fallando.
 */
function SinOrganizacion(): JSX.Element | null {
  const { accessToken } = useShell();
  const t = useT();
  const [token, setToken] = useState<string | undefined>(
    typeof accessToken === 'string' ? accessToken : undefined,
  );
  useEffect(() => {
    if (typeof accessToken === 'string') return;
    let vivo = true;
    void Promise.resolve(accessToken()).then((v) => {
      if (vivo) setToken(v);
    });
    return () => {
      vivo = false;
    };
  }, [accessToken]);

  if (token === undefined || tokenTieneOrganizacion(token)) return null;
  return (
    <div
      class="border-warning/40 bg-warning/10 text-text flex flex-wrap items-center gap-x-3 gap-y-1 border-b px-4 py-2.5 text-sm"
      role="status"
    >
      <span class="font-semibold">{t('noOrg.title')}</span>
      <span class="text-text-muted">{t('noOrg.description')}</span>
      <a class="font-semibold underline underline-offset-2" href={ONBOARDING_URL}>
        {t('noOrg.action')}
      </a>
    </div>
  );
}

function OfflineStatus({
  compacto = false,
  superficie = false,
  class: cls,
}: {
  compacto?: boolean;
  superficie?: boolean;
  class?: string;
}): JSX.Element | null {
  const connectivity = useConnectivity();
  const t = useT();
  if (connectivity === 'online') return null;
  if (compacto) {
    // Con la barra del teléfono plegada: el punto ámbar en una pastilla del alto de los
    // botones, y el rótulo para el lector de pantalla (y al pasar por encima). Cabe a 320
    // junto al mes, «Hoy» y «+», que el rótulo entero no.
    return (
      <span
        class={[
          superficie
            ? CLASE_DISCO_LIMPIO
            : 'border-chrome-border bg-chrome-hover inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border',
          cls,
        ]
          .filter(Boolean)
          .join(' ')}
        role="status"
        aria-live="polite"
        title={t('offline.description')}
      >
        <span class="bg-warning h-2 w-2 rounded-full" aria-hidden="true" />
        <span class="sr-only">{t('offline.status')}</span>
      </span>
    );
  }
  return (
    <span
      // Más apretado en <640px: con el aviso puesto, la fila de acciones de la
      // topbar se salía 3px de un iPhone SE. Se recorta el aire, no el rótulo:
      // «sin conexión» es justo lo que hay que poder leer yendo por la calle.
      class={[
        'border-chrome-border bg-chrome-hover text-header-fg inline-flex h-8 items-center gap-2 rounded-md border px-2.5 text-sm font-semibold max-sm:gap-1.5 max-sm:px-1.5',
        cls,
      ]
        .filter(Boolean)
        .join(' ')}
      role="status"
      aria-live="polite"
      title={t('offline.description')}
    >
      <span class="bg-warning h-2 w-2 rounded-full" aria-hidden="true" />
      {t('offline.status')}
    </span>
  );
}

// La marca de la suite ya no es un componente aparte: el logo ES el disparador
// del selector de aplicaciones y vive en AppSwitcher.tsx, que la topbar monta
// como `brand`, sobre la cabecera del carril (`rail`): la barra es clara y el
// color de marca vive en esa esquina y en el menú lateral. marker-a1

/**
 * La topbar de la suite. En el teléfono es la barra ÚNICA: acoge la barra de la app
 * (`BarraMovil` de @sytue/ui, que la porta aquí) y pliega la suite tras la entrada de la
 * derecha, el avatar de la cuenta. Ver TopBar.tsx.
 */
function BarraDeLaSuite({
  showSearch,
  boveda,
  class: cls,
}: {
  showSearch: boolean;
  /** El estado de la bóveda de la puerta de la app (ADR 0086), si la hay. */
  boveda: VaultStatus | null;
  class?: string | undefined;
}): JSX.Element {
  const { currentApp, user } = useShell();
  const producto = nombreCorto(currentApp) ?? 'Sytue';
  return (
    <TopBar
      rail
      {...(cls ? { class: cls } : {})}
      brand={<AppSwitcher />}
      center={showSearch ? <GlobalSearch /> : undefined}
      actions={
        <>
          <OfflineStatus class="max-md:hidden" />
          <OfflineStatus compacto class="md:hidden" />
          <VaultStatusButton status={boveda} />
          <NotificationCenter />
          <span class="bg-chrome-divider marco:invisible mx-1 h-6 w-px" aria-hidden="true" />
          <AccountMenu />
        </>
      }
      movil={{
        titulo: producto,
        entrada: <Avatar name={user.name} src={user.picture} size="xs" class="sytue-aro-carril" />,
        alDestinos: () => undefined,
      }}
    />
  );
}

/**
 * Cabecera única móvil limpia (referencia Mail para toda la suite): sobre `bg-surface`
 * sin filete, con botón circular de menú/volver a la izquierda, título limpio (o nombre
 * corto del producto si la app no monta `BarraMovil`), selector de aplicaciones circular
 * con el icono del producto actual y avatar de cuenta circular a la derecha.
 */
function BarraMovilLimpia({
  boveda,
  alDestinos,
}: {
  boveda: VaultStatus | null;
  alDestinos: (d: DestinosBarra | null) => void;
}): JSX.Element {
  const { currentApp } = useShell();
  const producto = nombreCorto(currentApp) ?? 'Sytue';
  const inicioRef = useRef<HTMLDivElement>(null);
  const medioRef = useRef<HTMLDivElement>(null);
  const accionesRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (inicioRef.current && medioRef.current && accionesRef.current) {
      alDestinos({
        inicio: inicioRef.current,
        medio: medioRef.current,
        acciones: accionesRef.current,
      });
    }
    return () => alDestinos(null);
  }, [alDestinos]);

  return (
    <header
      role="banner"
      class="sytue-topbar-limpia bg-surface text-text sticky top-0 flex items-center gap-3 px-4 md:hidden"
      style={{
        height: 'var(--spacing-topbar)',
        zIndex: 'var(--z-topbar)',
        paddingTop: 'var(--sytue-safe-top, 0px)',
      }}
    >
      <div ref={inicioRef} class="flex shrink-0 items-center empty:hidden" />
      <div class="flex min-w-0 flex-1 items-center">
        <div ref={medioRef} class="peer flex min-w-0 flex-1 items-center empty:hidden" />
        <span class={`${CLASE_TITULO_LIMPIO} hidden peer-empty:block`}>{producto}</span>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <div ref={accionesRef} class="flex shrink-0 items-center gap-1 empty:hidden" />
        <OfflineStatus compacto superficie />
        <VaultStatusButton status={boveda} compacto />
        <AppSwitcher circular />
        <AccountMenu circular />
      </div>
    </header>
  );
}

export function SytueShell({
  currentApp,
  user,
  hubBaseUrl = appDomains.hub,
  accessToken,
  showSearch = true,
  locale,
  cabeceraMovilLimpia = true,
  children,
}: SytueShellProps): JSX.Element {
  const hub = useMemo(
    () => new HubClient({ baseUrl: hubBaseUrl, auth: bearer(accessToken) }),
    [hubBaseUrl, accessToken],
  );

  // La foto de la barra se cambia EN VIVO: al llegar `event: avatar` por el flujo de
  // la campana (Sytue ID lo manda al cambiarla), con la versión nueva en la URL para
  // que el navegador no pinte la de su caché. Sin esto, solo se veía al entrar.
  const [foto, setFoto] = useState(user.picture);
  useEffect(() => setFoto(user.picture), [user.picture]);
  const cambiarFoto = useCallback(
    (version: string) =>
      setFoto((antes) =>
        fotoConVersion(antes, version, new URL(appUrl(currentApp, 'auth/avatar')).pathname),
      ),
    [currentApp],
  );
  const usuario = useMemo(() => ({ ...user, picture: foto }), [user, foto]);

  // Deep links entrantes en las apps móviles: el webview arranca en la raíz de la suite y
  // la URL pedida llega aparte, por el bridge de Capacitor. Aquí, en la shell, porque la
  // monta cada app: la que esté cargada atiende el enlace. No-op en navegador y escritorio.
  useEffect(() => listenForDeepLinks(), []);

  // Con quién se pintó la página: después de una caída de la sesión, lo que se escribió
  // aquí no se manda si se ha vuelto con otra cuenta u organización (sesionDeLaPagina.ts).
  // En el render y no en un efecto: tiene que estar antes de que ninguna isla mande nada.
  if (typeof window !== 'undefined') publicarIdentidad(user);

  // Teclado virtual de iOS: altura visual en `--sytue-vvh` y vuelta al origen al
  // retirarse (ver viewportVisual.ts). Aquí por lo mismo que los deep links: una vez.
  useEffect(() => publicarViewportVisual(), []);

  // Un solo punto de activación para todas las apps capaces de trabajar sin
  // conexión. El service worker y su caché quedan aislados por origen, usuario, organización y producto.
  useEffect(() => {
    if (!OFFLINE_PRODUCTS.has(currentApp)) return;
    return activateNativeOffline({
      ownerId: user.id,
      tenantId: user.tenant ?? '',
      product: currentApp,
    });
  }, [currentApp, user.id, user.tenant]);

  const nativo = inNativeShell();
  const [destinosMovil, setDestinosMovil] = useState<DestinosBarra | null>(null);
  // Por defecto (`cabeceraMovilLimpia = true`) todas las apps funden en <768 px su barra
  // móvil dentro de la cabecera limpia de 56 px con selector de apps y cuenta circulares.
  const barraUnica = useMemo(
    () => (cabeceraMovilLimpia && !nativo ? { destinos: destinosMovil } : null),
    [cabeceraMovilLimpia, nativo, destinosMovil],
  );
  // El estado de la bóveda (ADR 0086): de la puerta que envuelve a la shell o de la
  // que va dentro. Sin barra (nativo) no se recoge: la puerta pinta su candado.
  const bovedaDeFuera = useContext(VaultStatusContext);
  const [bovedaDeDentro, setBovedaDeDentro] = useState<VaultStatus | null>(null);
  const boveda = bovedaDeFuera ?? bovedaDeDentro;

  return (
    <I18nProvider locale={locale}>
      <ThemeProvider>
        <ToastProvider>
          <ShellContext.Provider
            value={{ currentApp, hub, hubBaseUrl, user: usuario, accessToken, cambiarFoto }}
          >
            {/* Sin barra de la suite se reserva solo la zona segura superior. El
                contenido resta ese mismo alto, y no una segunda banda de 56 px. */}
            <div
              class="sytue-shell contents"
              style={nativo ? { '--spacing-topbar': 'var(--sytue-safe-top, 0px)' } : undefined}
            >
              <SkipLink />
              <SinOrganizacion />
              {nativo ? (
                <div class="sytue-native-safe-top sytue-topbar-carril" aria-hidden="true" />
              ) : cabeceraMovilLimpia ? (
                <>
                  <BarraDeLaSuite showSearch={showSearch} boveda={boveda} class="max-md:hidden" />
                  <BarraMovilLimpia boveda={boveda} alDestinos={setDestinosMovil} />
                </>
              ) : (
                <BarraDeLaSuite showSearch={showSearch} boveda={boveda} />
              )}
              {/* ⌘K: la paleta de la suite, con las capas que registre la app. */}
              <ProveedorDePaleta hub={hub}>
                <BarraUnicaContext.Provider value={barraUnica}>
                  <VaultStatusSinkContext.Provider value={nativo ? null : setBovedaDeDentro}>
                    {children}
                  </VaultStatusSinkContext.Provider>
                </BarraUnicaContext.Provider>
              </ProveedorDePaleta>
              {/* «?» en todas las apps: la hoja con los atajos de la app y los de la suite. */}
              <HojaDeAtajosDeLaSuite />
            </div>
          </ShellContext.Provider>
        </ToastProvider>
      </ThemeProvider>
    </I18nProvider>
  );
}
