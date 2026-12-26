/**
 * Launcher — cara del portal Sytue One. Saludo personalizado, rejilla de
 * lanzadores hacia TODOS los productos de la suite (tarjetas grandes con icono y
 * color de marca), accesos rápidos cross-app y actividad reciente del Hub
 * (búsqueda federada). Lenguaje visual Sytue, claro/oscuro.
 *
 * Es una isla autónoma: la actividad reciente se obtiene del BFF del portal
 * (/api/recent) autorizado por cookie; el access token JAMÁS se maneja en el
 * cliente. No gestiona credenciales (identidad federada por Sytue ID).
 */
import type { JSX } from 'preact';
import type { Locale } from '@sytue/i18n';
import { formatDate } from '@sytue/i18n';
import { useT } from '../i18n/index.js';
import { r } from '../lib/rutas.js';
import { ALTAS, appsDelLanzador, type QuienMira, type Sustitutas } from '../lib/lanzador.js';
import { guardarOrden, leerOrden, ordenarApps, type OrdenDeApps } from '../lib/personal.js';
import { Almacenamiento } from './Almacenamiento.js';
import { Hoy } from './Hoy.js';
import { PersonalizarApps } from './PersonalizarApps.js';
import { Reciente } from './Reciente.js';
import { Relojes } from './Relojes.js';
import {
  TeselaConectada,
  TeselaProducto,
  navegarProducto,
  type AppConectada,
} from './TeselaProducto.js';
import { PrimerosPasos } from './PrimerosPasos.js';
import type { PasoPendiente } from '../lib/primeros-pasos.js';
import { useEffect, useMemo, useState } from 'preact/hooks';
import {
  Button,
  Dropdown,
  MenuItem,
  Card,
  CardIcon,
  type CardTone,
  cardTone,
  SectionHeader,
  Icon,
  type SuiteApp,
  type ThemeForma,
  cx,
  Glifo,
  ToastProvider,
} from '@sytue/ui';
import { alLlegarAviso, appsRecordadas, EVENTO_LEIDOS, recordarApps } from '@sytue/shell';
import { appUrl, orgActual, suiteApex } from '@sytue/config';
import { Saludo } from './Saludo.js';

/**
 * Glifos de los accesos rápidos que aún no existen en el set de cromo de
 * @sytue/ui (mismo lenguaje visual: rejilla 24, envoltorio `Glifo`, currentColor,
 * decorativos). Mismo patrón local que DocList (docs) y glyphs (mail/drive).
 */
const GLYPHS = {
  mail: 'M4 5h16a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1Zm-1 2 9 6 9-6',
  file: 'M13.5 3.5H7A1.5 1.5 0 0 0 5.5 5v14A1.5 1.5 0 0 0 7 20.5h10a1.5 1.5 0 0 0 1.5-1.5V8.5ZM13.5 3.5V8.5h5',
  upload: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 8l5-5 5 5M12 3v12',
  calendar:
    'M8 2v4M16 2v4M3 10h18M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Z',
  download: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3',
  phone: 'M7 2h10a1 1 0 0 1 1 1v18a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V3a1 1 0 0 1 1-1Zm4 16h2',
  archive: 'M21 8v12a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V8M2 3h20v5H2zM10 12h4',
} as const;

function Glyph({ name, size = 16 }: { name: keyof typeof GLYPHS; size?: number }): JSX.Element {
  return <Glifo d={GLYPHS[name]} size={size} />;
}

/** Accesos rápidos cross-app (intents típicos estilo Google Workspace).
 *  Chip neutro: la página tiene UN acento (el del portal), no un arcoíris.
 *
 *  Los que llevan a otra app (`product`) toman la ruta de `ALTAS`, la misma tabla que usa
 *  la paleta. Si la organización ha elegido que ese producto lo sirva otra aplicación, la
 *  ruta de Sytue no se puede pegar detrás de la suya: el acceso lleva a la aplicación
 *  elegida, sin más.
 *
 *  El icono se pinta llamando a `icon()` y no se guarda ya construido: así cada render
 *  crea el suyo, sin que dos filas compartan el mismo nodo. Y es una función y no un
 *  nombre de glifo porque la lupa YA existe en el set de cromo (`Icon name="search"`):
 *  copiar su trazado aquí sería la segunda copia del mismo dibujo, y las copias
 *  divergen. */
/** Los colores de grupo de los accesos rápidos, por turno: los cuatro de la tarjeta de
 *  recurso (azul, violeta, verde y ámbar). No dicen nada del acceso; lo separan
 *  del de al lado. */
const TONOS_ACCESO: CardTone[] = ['blue', 'violet', 'mint', 'amber'];

const QUICK_ACTIONS: {
  /** Clave del catálogo, no el texto: el rótulo se traduce al pintarlo. */
  labelKey:
    | 'quick.search'
    | 'quick.compose'
    | 'quick.newDoc'
    | 'quick.upload'
    | 'quick.newEvent'
    | 'quick.newContact'
    | 'quick.newNote'
    | 'quick.newChannel'
    | 'quick.download'
    | 'quick.devices'
    | 'quick.data';
  icon: () => JSX.Element;
  href?: string;
  /** La app cuya portada abre. Las que abren un alta salen de `ALTAS`. */
  product?: SuiteApp['key'];
}[] = [
  // La búsqueda federada tenía su página entera (/buscar: todos los resultados,
  // agrupados por producto, con URL compartible) y NADIE enlazaba a ella: solo se
  // llegaba escribiendo la ruta a mano. El popover de la topbar no ofrece salida
  // a la vista completa, así que en la práctica no existía.
  { labelKey: 'quick.search', href: r('/buscar'), icon: () => <Icon name="search" size={16} /> },
  { labelKey: 'quick.compose', icon: () => <Glyph name="mail" /> },
  // Sin ruta: Sytue Docs NO tiene un `/new/document` —solo `/` y `/edit`—, así que
  // apuntaba a un 404. Su portada es la lista de documentos, con el botón de crear.
  { labelKey: 'quick.newDoc', product: 'docs', icon: () => <Glyph name="file" /> },
  // También sin ruta: un navegador no abre el selector de ficheros sin que la persona
  // pulse en la página, así que lleva a Drive, donde está el botón.
  { labelKey: 'quick.upload', product: 'drive', icon: () => <Glyph name="upload" /> },
  { labelKey: 'quick.newEvent', icon: () => <Glyph name="calendar" /> },
  { labelKey: 'quick.newContact', icon: () => <Icon name="user" size={16} /> },
  { labelKey: 'quick.newNote', icon: () => <Icon name="pen" size={16} /> },
  { labelKey: 'quick.newChannel', icon: () => <Icon name="comment" size={16} /> },
  {
    labelKey: 'quick.download',
    href: `https://www.${suiteApex}/downloads`,
    icon: () => <Glyph name="download" />,
  },
  { labelKey: 'quick.devices', href: r('/dispositivos'), icon: () => <Glyph name="phone" /> },
  // Llevarse una copia de todo (RGPD art. 20): sin pedírselo a nadie y a un clic.
  { labelKey: 'quick.data', href: r('/datos'), icon: () => <Glyph name="archive" /> },
];

/** Fecha larga del subtítulo (p. ej. «martes, 1 de julio» / «Tuesday, 1 July»). */
function todayLabel(locale: Locale): string {
  return formatDate(locale, new Date(), { weekday: 'long', day: 'numeric', month: 'long' });
}

/**
 * La forma en vigor, leída de donde se APLICA: `data-forma` en `<html>` (ausente es
 * «Marco»). El lanzador es una isla aparte de la `Shell`, así que el `ThemeProvider` de
 * esta no lo envuelve y `useTheme()` aquí no existe; el atributo sí, y cambia en el
 * momento en que alguien elige otra forma en el menú de la cuenta.
 */
function useForma(): ThemeForma {
  const [forma, setForma] = useState<ThemeForma>('marco');
  useEffect(() => {
    const raiz = document.documentElement;
    const leer = (): void => setForma(raiz.dataset.forma === 'carril' ? 'carril' : 'marco');
    leer();
    const vigia = new MutationObserver(leer);
    vigia.observe(raiz, { attributes: true, attributeFilter: ['data-forma'] });
    return () => vigia.disconnect();
  }, []);
  return forma;
}

/** Las píldoras de la portada en «Marco», en su orden: la primera es la principal. */
const ACCIONES_DEL_DIA = ['quick.compose', 'quick.newDoc', 'quick.upload', 'quick.newEvent'];
/** Lo que queda bajo «Más». */
const ACCIONES_EN_MAS = [
  'quick.newContact',
  'quick.newNote',
  'quick.newChannel',
  'quick.download',
  'quick.devices',
  'quick.data',
];
/** La píldora secundaria: superficie blanca con borde, del radio de control. */
const PILDORA = cx(
  'rounded-control border-border bg-surface text-text hover:bg-bg-subtle hover:border-border-strong active:bg-border sytue-focus-ring inline-flex h-8 items-center gap-1.5 border px-3 text-sm font-semibold shadow-[var(--shadow-xs)] transition-colors pointer-coarse:min-h-[max(44px,2.75rem)]',
  // En el teléfono, de dos en dos: a su ancho natural «Más» caía sola en una tercera línea.
  'justify-center whitespace-nowrap max-sm:grow max-sm:basis-2/5',
);

type Momento = 'morning' | 'afternoon' | 'evening';
/** De 5 a 12, mañana; de 12 a 20, tarde; lo demás, noche. */
export const momentoDelDia = (hora: number): Momento =>
  hora >= 5 && hora < 12 ? 'morning' : hora >= 12 && hora < 20 ? 'afternoon' : 'evening';

interface LauncherProps {
  locale: Locale;
  /** El nombre de pila, para el saludo de la forma «Marco». Sin él, el saludo solo. */
  nombre?: string | undefined;
  puedeAdmin: boolean;
  /** Resuelto en SSR contra Drive, para cuentas individuales y owner/admin. */
  puedeAlmacenamientoExterno?: boolean | undefined;
  desplegadasIniciales?: string[] | undefined;
  /**
   * Una cuenta personal —una persona cuya organización es su correo— no tiene
   * los productos solo de organizaciones (SyERP, Sytue Web) ni Sytue Admin. Lo decide el SERVIDOR (claim `org_kind`) y llega como
   * prop, igual que `puedeAdmin`: aquí no hay token que leer.
   */
  cuentaPersonal?: boolean | undefined;
  /**
   * La organización activa de la sesión (claim `tenant`), si la hay: es la que
   * llevan los enlaces a los productos compuestos aquí (ADR 0056). La página la
   * pasa desde la sesión —aquí no hay token que leer— y puede ser null en la
   * cuenta sin organización, para la que los enlaces siguen saliendo sin org.
   */
  org?: string | null | undefined;
  /**
   * Los «Primeros pasos» que le quedan, resueltos en SSR para que la tarjeta no
   * empuje las apps al hidratar; `undefined` si Sytue ID no contestó a tiempo.
   */
  primerosPasos?: PasoPendiente[] | undefined;
  /** Clave de `localStorage` de esta persona en esta organización; sin ella, no hay tarjeta. */
  clavePasos?: string | undefined;
  /** El `sub` de la sesión: de quién son el orden, los fijados y los relojes. */
  sujeto: string;
}

/** Con los avisos breves alrededor: «Enlace copiado», «Quitado» y su «Deshacer». */
export function Launcher(props: LauncherProps): JSX.Element {
  return (
    <ToastProvider>
      <Portada {...props} />
    </ToastProvider>
  );
}

function Portada({
  locale,
  puedeAdmin,
  puedeAlmacenamientoExterno = false,
  desplegadasIniciales,
  cuentaPersonal = false,
  org = null,
  nombre,
  primerosPasos,
  clavePasos,
  sujeto,
}: LauncherProps) {
  const t = useT(locale);
  // El saludo depende de la hora LOCAL de quien mira, que el servidor no conoce: se
  // decide al montar. Hasta entonces el título reserva su línea, sin texto que cambie.
  const [momento, setMomento] = useState<Momento | null>(null);
  useEffect(() => setMomento(momentoDelDia(new Date().getHours())), []);
  // El nombre va entero, sin partirlo con guion (ver `Saludo`).
  const saludo = momento ? (
    <Saludo texto={t(`launcher.greeting.${momento}`)} nombre={nombre} />
  ) : (
    '\u00a0'
  );
  // Qué productos levanta esta instalación (BFF → Hub). Si SSR ya los resolvió,
  // se usan directamente (cero desfase de hidratación). Si no, arranca con lo que
  // el Hub dijo la última vez (localStorage) o undefined (suite entera).
  const [desplegadas, setDesplegadas] = useState<string[] | undefined>(
    desplegadasIniciales ?? appsRecordadas,
  );
  const forma = useForma();
  const [connected, setConnected] = useState<AppConectada[]>([]);
  // Quién sirve cada producto en esta organización. Vacío ⇒ todo lo sirve Sytue, que es
  // la degradación correcta si la pasarela no contesta.
  const [productMap, setProductMap] = useState<Sustitutas>({});
  // La organización que llevan las teselas (ADR 0056): la de la URL ACTUAL —este
  // lanzador ES el Hub, así que `orgActual` mira el base de esta app— y, si la
  // URL no la lleva (forma transicional, o el HTML previo a la hidratación), la
  // org de la sesión que pasa la página: es a la que el middleware del destino
  // mandaría el enlace sin org con su 302, solo que así aterriza directo. Es la
  // misma con la que ya componen las quick actions de abajo.
  const orgTeselas = orgActual(import.meta.env.BASE_URL) ?? org;

  const quien = useMemo<QuienMira>(
    () => ({
      locale,
      desplegadas,
      sustitutas: productMap,
      puedeAdmin,
      cuentaPersonal,
      org: orgTeselas,
    }),
    [locale, desplegadas, productMap, puedeAdmin, cuentaPersonal, orgTeselas],
  );
  const apps = useMemo(() => appsDelLanzador(quien), [quien]);
  const hrefDeApp = (key: SuiteApp['key']): string => apps.find((a) => a.key === key)?.href ?? '';

  // El orden y las que no quiere ver, de esta persona en esta organización. Al montar y no
  // al pintar: el servidor no sabe qué tiene guardado este navegador.
  const dueno = useMemo(() => ({ sujeto, org }), [sujeto, org]);
  const [orden, setOrden] = useState<OrdenDeApps>({ orden: [], ocultas: [] });
  const [personalizando, setPersonalizando] = useState(false);
  useEffect(() => setOrden(leerOrden(dueno)), [dueno]);
  const enOrden = ordenarApps(
    apps.map((a) => a.key),
    orden.orden,
  ).map((k) => apps.find((a) => a.key === k)!);
  const visibles = enOrden.filter((a) => !orden.ocultas.includes(a.key));
  const ocultas = enOrden.length - visibles.length;

  // Un acceso rápido sobre un producto sustituido NO puede concatenar la ruta de Sytue
  // (Google Docs no tiene «/new/document»): las acciones del día llevan a la aplicación
  // elegida sin la ruta, y las demás altas, que ahí no abrirían nada, no salen. Tampoco
  // sale lo que esta instalación no levanta.
  const quickActions = useMemo(
    () =>
      QUICK_ACTIONS.flatMap(({ labelKey, icon, href, product }) => {
        const accion = (h: string) => [{ clave: labelKey, label: t(labelKey), icon, href: h }];
        if (href) return accion(href);
        const alta = ALTAS.find((x) => x.clave === labelKey);
        const app = product ?? alta?.app;
        if (!app || !apps.some((a) => a.key === app && !a.disabled)) return [];
        const sub = productMap[app];
        if (sub) return ACCIONES_DEL_DIA.includes(labelKey) ? accion(sub.href) : [];
        // Con la organización (ADR 0056): el destino aterriza ya en la canónica, sin el 302.
        return accion(appUrl(app, alta?.ruta ?? '', org ?? undefined));
      }),
    [productMap, t, org, apps],
  );
  // En «Marco», las acciones del día: cuatro píldoras y un «Más». Buscar no está: ya lo
  // tiene la barra de la suite a cualquier ancho.
  const delDia = ACCIONES_DEL_DIA.flatMap((c) => quickActions.filter((qa) => qa.clave === c));
  const enMas = ACCIONES_EN_MAS.flatMap((c) => quickActions.filter((qa) => qa.clave === c));
  // Con las apps en dos filas o menos (tres columnas), «Reciente» baja a la columna de
  // las apps y al lado queda solo «Hoy». Lo sabe el servidor: no se mueve al hidratar.
  const pocas = visibles.length <= 6;

  useEffect(() => {
    const controller = new AbortController();
    fetch('/api/product-map', { credentials: 'include', signal: controller.signal })
      .then((res) =>
        res.ok
          ? (res.json() as Promise<{ products?: Record<string, { name: string; href: string }> }>)
          : { products: {} },
      )
      .then((data) => setProductMap(data.products ?? {}))
      .catch(() => {
        /* silencio: sin mapa se abre el producto nativo, que siempre existe. */
      });
    return () => controller.abort();
  }, []);

  // Los avisos sin leer de cada app, en la esquina de su tesela: UNA petición, y luego lo
  // que llegue por el flujo que ya tiene abierto la campana. Sin sondeos: se vuelve a pedir
  // al regresar a la pestaña y al marcar algo como leído.
  const [sinLeer, setSinLeer] = useState<{ porProducto: Record<string, number>; hayMas: boolean }>({
    porProducto: {},
    hayMas: false,
  });
  useEffect(() => {
    let vivo = true;
    let pedida = 0;
    const pedir = (): void => {
      const esta = ++pedida;
      fetch('/api/sin-leer', { credentials: 'include' })
        .then((res) => (res.ok ? (res.json() as Promise<typeof sinLeer>) : null))
        .then((data) => {
          if (vivo && data && esta === pedida) setSinLeer(data);
        })
        .catch(() => {
          /* silencio: sin contestación se queda lo que había. */
        });
    };
    const alVolver = (): void => {
      if (!document.hidden) pedir();
    };
    pedir();
    const callar = alLlegarAviso((n) => {
      if (n.read) return;
      setSinLeer((v) => ({
        ...v,
        porProducto: { ...v.porProducto, [n.source]: (v.porProducto[n.source] ?? 0) + 1 },
      }));
    });
    document.addEventListener('visibilitychange', alVolver);
    window.addEventListener(EVENTO_LEIDOS, pedir);
    return () => {
      vivo = false;
      callar();
      document.removeEventListener('visibilitychange', alVolver);
      window.removeEventListener(EVENTO_LEIDOS, pedir);
    };
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    // Qué hay levantado, via BFF: el token no sale al cliente. Sin respuesta o
    // con lista vacía se presenta todo, que es el comportamiento de siempre.
    fetch('/api/apps', { credentials: 'include', signal: controller.signal })
      .then((res) => (res.ok ? (res.json() as Promise<{ apps?: string[] }>) : { apps: [] }))
      .then((data) => {
        if (Array.isArray(data.apps) && data.apps.length > 0) {
          setDesplegadas(data.apps);
          // Se recuerda también desde aquí: quien entra por el portal deja el
          // conmutador de la topbar ya enterado, y al revés.
          recordarApps(data.apps);
        }
      })
      .catch(() => {
        /* silencio: sin esto el lanzador es el de siempre. */
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    // Apps conectadas (integraciones) via BFF: el token nunca sale al cliente. Si el
    // gateway no responde, /api/my-apps degrada a [] y no mostramos la sección.
    fetch('/api/my-apps', { credentials: 'include', signal: controller.signal })
      .then((res) => (res.ok ? (res.json() as Promise<{ apps: AppConectada[] }>) : { apps: [] }))
      .then((data) => setConnected(data.apps ?? []))
      .catch(() => {
        /* silencio: sección opcional. */
      });
    return () => controller.abort();
  }, []);

  return (
    <div class="marco:py-5 mx-auto w-full max-w-[var(--container-content,1280px)] px-6 py-8">
      {/* Saludo (sobrio, sin hero recargado) */}
      {/* Un solo marcado para las dos formas (variantes `marco:` y `carril:` de
          theme.css). En «Carril», la portada de siempre. En «Marco», «Bienvenida y
          tablero»: saludo, las acciones del día en píldoras, las apps en teselas
          compactas a dos tercios del ancho y, al lado, «Hoy» y «Reciente». */}
      <header class="marco:lg:mb-3 mb-8">
        <p class="sytue-overline text-text-subtle">{todayLabel(locale)}</p>
        {/* El texto más grande de la portada ORIENTA: dice dónde estás. Antes saludaba
            por hora del día («Buenas tardes, Ana»), que es cordial pero no informa de
            nada y ocupa el sitio de más peso visual de la página. El nombre ya está en
            el menú de cuenta. */}
        <h1 class="sytue-h1 text-text mt-1.5">
          <span class="carril:hidden">{saludo}</span>
          <span class="marco:hidden">{t('launcher.heading')}</span>
        </h1>
        <Relojes locale={locale} dueno={dueno} />
        {/* Las acciones del día: los accesos rápidos de siempre, en su orden, con la
            primera como principal. En «Carril» siguen en su tarjeta, más abajo. */}
        <nav
          aria-label={t('launcher.quickActions')}
          class="carril:hidden mt-4 flex flex-wrap gap-2"
        >
          {delDia.map((qa, i) =>
            i === 0 ? (
              <Button
                key={qa.clave}
                href={qa.href}
                size="sm"
                leadingIcon={qa.icon()}
                class="max-sm:w-full"
              >
                {qa.label}
              </Button>
            ) : (
              <a key={qa.clave} href={qa.href} class={PILDORA}>
                <span class="text-text-muted shrink-0" aria-hidden="true">
                  {qa.icon()}
                </span>
                {qa.label}
              </a>
            ),
          )}
          {enMas.length > 0 ? (
            <Dropdown
              label={t('launcher.more')}
              align="start"
              class="grow max-sm:basis-2/5 sm:grow-0"
              trigger={(p) => (
                <button type="button" {...p} class={PILDORA}>
                  {t('launcher.more')}
                  <Icon name="chevronDown" size={14} />
                </button>
              )}
            >
              {(cerrar) =>
                enMas.map((qa) => (
                  <MenuItem key={qa.clave} href={qa.href} icon={qa.icon()} onClick={cerrar}>
                    {qa.label}
                  </MenuItem>
                ))
              }
            </Dropdown>
          ) : null}
        </nav>
      </header>

      {/* Lo que a esta persona le queda por dejar listo, encima de las apps. */}
      {clavePasos ? (
        <PrimerosPasos
          locale={locale}
          pasos={primerosPasos}
          clave={clavePasos}
          org={orgTeselas ?? null}
          recuperacionFija={cuentaPersonal}
        />
      ) : null}

      {puedeAlmacenamientoExterno ? (
        <Card class="mb-4">
          <a
            href={appUrl('drive', '/?connect-storage=1', orgTeselas ?? undefined)}
            aria-labelledby="connect-storage-title"
            aria-describedby="connect-storage-description"
            class="sytue-focus-ring hover:bg-bg-subtle focus-visible:bg-bg-subtle flex items-center gap-3 rounded-[inherit] p-4 transition-colors"
          >
            <Icon name="link" size={24} class="text-text-muted shrink-0" />
            <span class="min-w-0 flex-1">
              <span id="connect-storage-title" class="text-text block text-sm font-semibold">
                {t('storage.connectTitle')}
              </span>
              <span id="connect-storage-description" class="text-text-muted mt-1 block text-sm">
                {t('storage.connectDescription')}
              </span>
            </span>
            <Icon name="chevronRight" size={16} class="text-text-muted shrink-0" />
          </a>
        </Card>
      ) : null}

      {/* En «Marco», dos columnas desde 1024 px: lo principal y el lado. */}
      <div class="marco:lg:grid marco:lg:grid-cols-[minmax(0,1.9fr)_minmax(260px,1fr)] marco:lg:items-start marco:lg:gap-4">
        {/* Las flechas recorren las DOS rejillas, la propia y la de conectadas, como una
        sola galería: `navegarProducto` busca sus teselas desde aquí. */}
        <div
          data-hub-galeria
          class={cx('min-w-0', pocas && 'marco:lg:col-start-1 marco:lg:row-start-1')}
        >
          {/* Lanzadores de producto */}
          <section aria-labelledby="apps-heading" class="marco:lg:last:mb-0 mb-8">
            <div class="mb-4 flex items-center justify-between gap-3">
              <h2 id="apps-heading" class="sytue-overline text-text-muted">
                {t('launcher.apps')}
              </h2>
              {/* Siempre a la vista y con cuántas hay ocultas: es la vuelta atrás. */}
              <button
                type="button"
                onClick={() => setPersonalizando(true)}
                class="text-primary-text sytue-focus-ring -my-1 rounded-sm py-1 text-sm font-medium hover:underline pointer-coarse:-my-3.25 pointer-coarse:min-h-[max(44px,2.75rem)]"
              >
                {ocultas > 0
                  ? t('launcher.customizeHidden', { count: ocultas })
                  : t('launcher.customize')}
              </button>
            </div>
            {visibles.length === 0 ? (
              <p class="text-text-muted text-sm">{t('launcher.allHidden')}</p>
            ) : (
              <ul class="marco:grid-cols-[repeat(auto-fill,minmax(160px,1fr))] marco:gap-2.5 marco:lg:grid-cols-3 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
                {visibles.map((app) => (
                  <li key={app.key}>
                    <TeselaProducto
                      app={app}
                      locale={locale}
                      sinLeer={sinLeer.porProducto[app.key] ?? 0}
                      hayMas={sinLeer.hayMas}
                      onKeyDown={navegarProducto}
                    />
                  </li>
                ))}
              </ul>
            )}
            {personalizando ? (
              <PersonalizarApps
                locale={locale}
                apps={apps}
                orden={orden}
                onChange={(o) => {
                  setOrden(o);
                  guardarOrden(dueno, o);
                }}
                onClose={() => setPersonalizando(false)}
              />
            ) : null}
          </section>

          {/* Apps conectadas (integraciones): productos de terceros dados de alta por el
          admin, bajo las apps propias. Solo se muestra si hay alguna. */}
          {connected.length > 0 ? (
            <section aria-labelledby="connected-heading" class="marco:lg:last:mb-0 mb-8">
              <h2 id="connected-heading" class="sytue-overline text-text-muted mb-4">
                {t('launcher.connected')}
              </h2>
              <ul class="marco:grid-cols-[repeat(auto-fill,minmax(160px,1fr))] marco:gap-2.5 marco:lg:grid-cols-3 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
                {connected.map((app) => (
                  <li key={app.key}>
                    <TeselaConectada app={app} locale={locale} onKeyDown={navegarProducto} />
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
        </div>
        <div
          class={cx(
            'marco:gap-2.5 marco:lg:grid-cols-1 grid items-start gap-6 lg:grid-cols-3',
            // Con pocas apps el lado se deshace: «Hoy» ocupa la columna derecha entera
            // y «Reciente» baja a la de las apps. Solo en dos columnas (≥1024 px).
            pocas && 'marco:lg:contents',
          )}
        >
          {/* Hoy y Accesos rápidos, APILADAS en la primera columna, y lo reciente en las
            otras dos. Iban en fila, una columna cada una, con lo reciente debajo a lo
            ancho: la tercera columna quedaba vacía —un hueco de 420×433 px a 1280×800,
            medido contra producción el 2026-09-21— y «Reciente en toda la suite»
            empezaba en y=1045, fuera de la primera pantalla. Así era antes de que
            llegara «Hoy» (Accesos 1 + Reciente 2), y al añadirla se partió la fila.
            El orden del DOM no cambia: Hoy, Accesos, Reciente. */}
          <div
            class={cx(
              'flex min-w-0 flex-col gap-6',
              pocas && 'marco:lg:col-start-2 marco:lg:row-span-2 marco:lg:row-start-1',
            )}
          >
            <Hoy
              locale={locale}
              org={orgTeselas}
              sustitutas={productMap}
              hrefCalendario={hrefDeApp('calendar')}
              hrefCorreo={hrefDeApp('mail')}
            />

            {/* Accesos rápidos */}
            <section aria-label={t('launcher.quickActions')} class="marco:hidden min-w-0">
              <Card class="overflow-hidden">
                <SectionHeader title={t('launcher.quickActions')} />
                {/* `sytue-tiles` y `cardTone`: filas con el color en el icono en la forma
                  «Carril»; en «Marco», teselas de color pleno (tokens/appearance.css). */}
                {/* Un `div` y no `CardBody`, por lo mismo que «Hoy»: aquí el relleno
                    es `p-2`, y con el `px-4 py-4` de `CardBody` no llegaba a aplicarse. */}
                <div class="sytue-tiles flex flex-col gap-1 p-2">
                  {quickActions.map((qa, i) => (
                    <a
                      // Por rótulo y no por destino: si la organización sirve dos productos
                      // con la MISMA aplicación de terceros, dos accesos comparten href.
                      key={qa.label}
                      href={qa.href}
                      class={cx(
                        'text-text hover:bg-bg-subtle focus-visible:bg-bg-subtle active:bg-surface-sunken flex items-center gap-3 rounded-md px-3 py-2 text-base font-medium transition-colors',
                        cardTone(TONOS_ACCESO[i % TONOS_ACCESO.length]!).class,
                      )}
                      style={cardTone(TONOS_ACCESO[i % TONOS_ACCESO.length]!).style}
                    >
                      {/* Icono sobre relleno sólido, un color de grupo por acceso: es lo
                        que los distingue de un vistazo, sin teñir la fila. */}
                      <CardIcon tone={TONOS_ACCESO[i % TONOS_ACCESO.length]!}>{qa.icon()}</CardIcon>
                      <span class="min-w-0 truncate">{qa.label}</span>
                    </a>
                  ))}
                </div>
              </Card>
            </section>
          </div>

          {/* Actividad reciente (Hub) */}
          <section
            aria-label={t('launcher.recentAll')}
            class={cx(
              'marco:lg:col-span-1 min-w-0 lg:col-span-2',
              pocas && 'marco:lg:col-start-1 marco:lg:row-start-2',
            )}
          >
            <Reciente locale={locale} forma={forma} dueno={dueno} hrefDrive={hrefDeApp('drive')} />
            <div class="marco:mt-2.5 mt-6">
              <Almacenamiento locale={locale} href={hrefDeApp('drive')} />
            </div>
          </section>
        </div>
      </div>
    </div>
  );
}
