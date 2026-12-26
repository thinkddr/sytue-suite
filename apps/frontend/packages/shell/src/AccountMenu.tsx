/**
 * Menú de cuenta de la shell — avatar con presencia, datos del usuario,
 * selector de presencia, conmutador de tema claro/oscuro y cierre de sesión
 * (logout SSO vía BFF). docs/CONVENTIONS.md §11, docs/design.md §8.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import {
  Avatar,
  Button,
  Dropdown,
  Icon,
  LanguageSelect,
  MenuItem,
  MenuSeparator,
  SegmentedControl,
  THEME_COLORS,
  Tooltip,
  TopBarButton,
  THEME_FORMAS,
  themeColorSwatch,
  useTheme,
  useToast,
  claseBotonCircular,
} from '@sytue/ui';
import { cambiarDeOrganizacion, logout } from '@sytue/auth/client';
import { appDomains } from '@sytue/config';
import { formatDateTime, formatTime } from '@sytue/i18n';
import { useI18n } from '@sytue/i18n/preact';
import type { PresenceState } from '@sytue/api-clients';
import { useShell } from './context.js';
import {
  anunciarEstado,
  decidirEstado,
  EVENTO_ESTADO,
  EXPIRY_OPTIONS,
  expiryAt,
  guardarEstado,
  leerEstado,
  recortarEstado,
  type CambioDeEstado,
  type EstadoAnunciado,
  type StatusExpiry,
} from './estado.js';

/** Orden de presentacion; la etiqueta sale del catalogo (`presence.<estado>`). */
const PRESENCE_OPTIONS: PresenceState[] = ['online', 'away', 'dnd', 'offline'];

/** Cada cuánto se renueva la presencia mientras hay un mensaje puesto: el Hub la suelta a
 *  los 45 s. Sin mensaje no se late, como hasta ahora. */
const LATIDO_MS = 22_000;

/** Una de MIS organizaciones, tal y como la sirve `/auth/organizations`. */
interface MyOrg {
  id: string;
  slug: string;
  name: string;
  active: boolean;
}

/** Sistema primero: es el valor por defecto y el que la mayoría no toca. */
const APARIENCIAS = ['light', 'translucent', 'dark', 'system'] as const;

/**
 * Un grupo de opciones excluyentes con su etiqueta: la apariencia, el color y la forma.
 * El grupo es el `SegmentedControl` pequeño de `@sytue/ui` (radios con flechas).
 */
function Segmentado<T extends string>({
  etiqueta,
  opciones,
  valor,
  elegir,
  rotulo,
  muestra,
}: {
  etiqueta: string;
  opciones: readonly T[];
  valor: T;
  elegir: (opcion: T) => void;
  rotulo: (opcion: T) => string;
  /** Color CSS del círculo que acompaña al rótulo, si la opción es un color. */
  muestra?: (opcion: T) => string;
}): JSX.Element {
  return (
    <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
      <span class="text-text text-sm">{etiqueta}</span>
      <SegmentedControl
        size="sm"
        aria-label={etiqueta}
        opciones={opciones.map((o) => ({
          valor: o,
          rotulo: rotulo(o),
          muestra: muestra?.(o),
        }))}
        valor={valor}
        onChange={elegir}
      />
    </div>
  );
}

/** La opción de un eje que no elige nada: seguir a la organización. */
const SEGUIR = 'org';

/**
 * El selector de un eje que la organización puede fijar por defecto: sus valores y,
 * delante, «la organización», que es NO elegir. Sin ella, quien eligió una vez ya no
 * podía volver a seguirla. Una cuenta personal no tiene quien fije nada (`conOrg`).
 */
function SegmentadoDeEje<T extends string>({
  etiqueta,
  valores,
  elegido,
  deLaOrg,
  elegir,
  rotulo,
  rotuloOrg,
  muestra,
  conOrg,
}: {
  etiqueta: string;
  valores: readonly T[];
  /** Lo que la persona eligió; `null` si sigue a su organización. */
  elegido: T | null;
  deLaOrg: T;
  elegir: (valor: T | null) => void;
  rotulo: (valor: T) => string;
  rotuloOrg: string;
  muestra?: (valor: T) => string;
  conOrg: boolean;
}): JSX.Element {
  const opciones: readonly (T | typeof SEGUIR)[] = conOrg ? [SEGUIR, ...valores] : valores;
  return (
    <Segmentado
      etiqueta={etiqueta}
      opciones={opciones}
      valor={elegido ?? (conOrg ? SEGUIR : deLaOrg)}
      elegir={(o) => elegir(o === SEGUIR ? null : o)}
      rotulo={(o) => (o === SEGUIR ? rotuloOrg : rotulo(o))}
      {...(muestra
        ? { muestra: (o: T | typeof SEGUIR) => muestra(o === SEGUIR ? deLaOrg : o) }
        : {})}
    />
  );
}

/**
 * La presencia propia con su mensaje: qué se publica al abrir la app, cuándo se renueva y
 * cómo se quita al caducar. La regla de quién manda es `decidirEstado`.
 */
function useEstadoPropio(
  presence: PresenceState,
  setPresence: (p: PresenceState) => void,
): {
  mensaje: string;
  caduca: number | null;
  ponerMensaje: (texto: string, caduca: number | null) => Promise<boolean>;
  publicar: (state: PresenceState, texto: string) => Promise<boolean>;
} {
  const { user, hub, currentApp } = useShell();
  const [estado, setEstado] = useState<{ texto: string; caduca: number | null }>({
    texto: '',
    caduca: null,
  });
  const previo = useRef<EstadoAnunciado | null>(null);
  const presencia = useRef(presence);
  presencia.current = presence;
  const enRooms = currentApp === 'rooms';

  /** Un latido: mira lo que hay, decide y publica. */
  const latir = useCallback(async () => {
    const vivo = await hub.miPresencia().catch(() => null);
    const viva = vivo !== null && vivo.state !== 'offline';
    const propio = leerEstado(user.id);
    const nuevo = decidirEstado(vivo && { viva, mensaje: vivo.message }, propio, previo.current);
    // Al abrir se respeta lo elegido en otra app: antes cada página volvía a «En línea».
    const state = previo.current === null && viva ? vivo.state : presencia.current;
    if (nuevo.olvidar) guardarEstado(user.id, null);
    setPresence(state);
    setEstado({
      texto: nuevo.texto,
      caduca: propio && !nuevo.olvidar && !nuevo.adoptado ? propio.caduca : null,
    });
    // En Rooms late Rooms; aquí se enseña lo que hay y no se publica dos veces.
    if (enRooms) return;
    previo.current = nuevo;
    await hub.setPresence(state, nuevo.texto).catch(() => undefined);
  }, [hub, user.id, enRooms, setPresence]);

  useEffect(() => {
    void latir();
  }, [latir]);

  // Con un mensaje puesto aquí se renueva; al llegar su hora, `leerEstado` ya no lo da y
  // ese mismo latido publica el vacío.
  const renovar = estado.texto !== '' && !enRooms;
  const caduca = estado.caduca;
  useEffect(() => {
    if (!renovar) return;
    const cada = setInterval(() => void latir(), LATIDO_MS);
    // `setTimeout` no pasa de 2^31 ms; con plazos más largos basta el latido.
    const falta = caduca === null ? Infinity : caduca - Date.now();
    const alCaducar =
      falta < LATIDO_MS * 100 ? setTimeout(() => void latir(), Math.max(0, falta)) : undefined;
    return () => {
      clearInterval(cada);
      clearTimeout(alCaducar);
    };
  }, [renovar, caduca, latir]);

  // Lo que se cambie en la cabecera de Rooms se ve también aquí.
  useEffect(() => {
    const alCambiar = (e: Event): void => {
      const { presencia: p, texto } = (e as CustomEvent<CambioDeEstado>).detail;
      setPresence(p);
      setEstado({ texto, caduca: leerEstado(user.id)?.caduca ?? null });
    };
    document.addEventListener(EVENTO_ESTADO, alCambiar);
    return () => document.removeEventListener(EVENTO_ESTADO, alCambiar);
  }, [user.id, setPresence]);

  const publicar = async (state: PresenceState, texto: string): Promise<boolean> => {
    // En Rooms publica su propio latido, que se entera por el evento.
    if (enRooms) {
      anunciarEstado({ presencia: state, texto });
      return true;
    }
    try {
      await hub.setPresence(state, texto);
      previo.current = { texto, adoptado: previo.current?.adoptado === true && texto !== '' };
      return true;
    } catch {
      return false;
    }
  };

  const ponerMensaje = async (escrito: string, hasta: number | null): Promise<boolean> => {
    const texto = recortarEstado(escrito);
    // Elegir «Desconectado» y dejar un mensaje no casan: nadie lo vería.
    const state = presencia.current === 'offline' ? 'online' : presencia.current;
    if (!(await publicar(state, texto))) return false;
    previo.current = { texto, adoptado: false };
    guardarEstado(user.id, texto ? { texto, caduca: hasta } : null);
    setPresence(state);
    setEstado({ texto, caduca: texto ? hasta : null });
    return true;
  };

  return { mensaje: estado.texto, caduca, ponerMensaje, publicar };
}

/** «Estado personalizado» del menú: el texto y cuándo se quita solo. */
function MensajeDeEstado({
  mensaje,
  hasta,
  guardar,
}: {
  mensaje: string;
  /** «Hasta 18:30», ya escrito; vacío si no caduca. */
  hasta: string;
  guardar: (texto: string, plazo: StatusExpiry) => Promise<boolean>;
}): JSX.Element {
  const { t } = useI18n();
  const [borrador, setBorrador] = useState(mensaje);
  const [plazo, setPlazo] = useState<StatusExpiry>('never');
  const [guardando, setGuardando] = useState(false);
  // Plegado: desplegado siempre, «Cerrar sesión» se iba de la vista a 1280×800.
  const [abierto, setAbierto] = useState(false);
  // El mensaje puede llegar con el menú ya abierto (la consulta al Hub).
  useEffect(() => setBorrador(mensaje), [mensaje]);

  const enviar = async (texto: string): Promise<void> => {
    setGuardando(true);
    if (await guardar(texto, plazo)) setAbierto(false);
    setGuardando(false);
  };
  const campo =
    'border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-2 py-1.5 text-sm outline-none pointer-coarse:min-h-[max(44px,2.75rem)]';

  return (
    <>
      <MenuItem
        icon={<Icon name="pen" size={18} />}
        aria-expanded={abierto}
        onClick={() => setAbierto((v) => !v)}
      >
        <span class="min-w-0 flex-1">
          <span class="block truncate">{mensaje || t('account.status')}</span>
          {hasta ? <span class="sytue-meta block truncate">{hasta}</span> : null}
        </span>
        <Icon name="chevronDown" size={16} class={abierto ? 'rotate-180' : undefined} />
      </MenuItem>
      {abierto ? (
        <form
          class="px-3 pt-1.5 pb-2"
          onSubmit={(e) => {
            e.preventDefault();
            void enviar(borrador);
          }}
        >
          <label class="sytue-label mb-1 block font-medium" for="sytue-estado-texto">
            {t('account.status')}
          </label>
          <input
            id="sytue-estado-texto"
            type="text"
            value={borrador}
            maxLength={100}
            autocomplete="off"
            placeholder={t('account.status.placeholder')}
            onInput={(e) => setBorrador(e.currentTarget.value)}
            class={campo}
          />
          <label class="sytue-label mt-2 mb-1 block font-medium" for="sytue-estado-plazo">
            {t('account.status.clearAfter')}
          </label>
          <select
            id="sytue-estado-plazo"
            value={plazo}
            onChange={(e) => setPlazo(e.currentTarget.value as StatusExpiry)}
            class={campo}
          >
            {EXPIRY_OPTIONS.map((o) => (
              <option key={o} value={o}>
                {t(`account.status.expiry.${o}`)}
              </option>
            ))}
          </select>
          <div class="mt-2 flex items-center justify-end gap-2">
            {mensaje ? (
              <Button
                size="sm"
                variant="ghost"
                disabled={guardando}
                onClick={() => void enviar('')}
              >
                {t('account.status.clear')}
              </Button>
            ) : null}
            <Button size="sm" type="submit" disabled={guardando || !borrador.trim()}>
              {t('ui.save')}
            </Button>
          </div>
        </form>
      ) : null}
    </>
  );
}

export function AccountMenu({ circular = false }: { circular?: boolean } = {}): JSX.Element {
  const { user, hub, currentApp } = useShell();
  const { mode, setMode, colorChoice, orgColor, setColor, formaChoice, orgForma, setForma } =
    useTheme();
  // Una cuenta personal no tiene organización que fije nada: no se le ofrece seguirla.
  const conOrg = user.orgKind !== 'personal';
  const { notify } = useToast();
  const { t, locale } = useI18n();
  const [presence, setPresence] = useState<PresenceState>('online');
  // En Rooms el mensaje se pone en su cabecera y es Rooms quien late: aquí solo se lee.
  const enRooms = currentApp === 'rooms';
  const { mensaje, caduca, ponerMensaje, publicar } = useEstadoPropio(presence, setPresence);
  // Las organizaciones de esta persona. `null` = todavía no se sabe; con una
  // sola o con ninguna no se pinta selector, porque un desplegable con una
  // opción es una pregunta sin respuesta alternativa.
  const [orgs, setOrgs] = useState<MyOrg[] | null>(null);
  const [cambiandoOrg, setCambiandoOrg] = useState('');

  // Desconexión al cerrar la pestaña o el navegador. `pagehide` y no
  // `beforeunload`: este último no dispara en iOS Safari al cerrar pestaña (solo
  // al navegar dentro de la misma), y `pagehide` cubre los dos casos. Mejor
  // esfuerzo con `keepalive` (ver el SDK): perderlo no rompe nada, la presencia
  // sigue expirando sola por TTL como hasta ahora.
  useEffect(() => {
    const onPageHide = () => void hub.offline().catch(() => undefined);
    window.addEventListener('pagehide', onPageHide);
    return () => window.removeEventListener('pagehide', onPageHide);
  }, [hub]);

  // Se piden una vez al montar. Un fallo deja la lista vacía y el menú
  // exactamente como estaba: esto no puede romper la shell de diez apps.
  useEffect(() => {
    let vivo = true;
    void (async () => {
      try {
        const res = await fetch('/auth/organizations');
        if (!res.ok) throw new Error('http');
        const body = (await res.json()) as { organizations?: MyOrg[] };
        if (vivo) setOrgs(Array.isArray(body.organizations) ? body.organizations : []);
      } catch {
        if (vivo) setOrgs([]);
      }
    })();
    return () => {
      vivo = false;
    };
  }, []);

  // Cambiar de organización y rehacer el login SSO: el `tenant` va firmado
  // dentro del token que este navegador tiene, así que sin ese viaje la
  // aplicación seguiría trabajando con la organización anterior. Con la sesión
  // de Sytue ID viva es una redirección, no volver a escribir la contraseña.
  const cambiarOrg = async (org: MyOrg) => {
    if (org.active || cambiandoOrg) return;
    setCambiandoOrg(org.id);
    // `cambiarDeOrganizacion` rehace el login con el prefijo de la app: la shell vive en
    // todas, y en el dominio de organización `/auth/login` a pelo era un 404 de Traefik.
    if (await cambiarDeOrganizacion(org.id)) return;
    setCambiandoOrg('');
    notify({
      tone: 'danger',
      title: t('account.switchOrgFailed'),
      description: t('error.connection'),
    });
  };

  // Cambio optimista; si el Hub falla, revierte y avisa.
  const changePresence = async (state: PresenceState) => {
    const previous = presence;
    setPresence(state);
    if (!(await publicar(state, mensaje))) {
      setPresence(previous);
      notify({
        tone: 'danger',
        title: t('account.presenceFailed'),
        description: t('error.connection'),
      });
    }
  };

  /** Pone el mensaje (vacío, lo quita). Si el Hub falla, el campo conserva lo escrito. */
  const guardarMensaje = async (texto: string, plazo: StatusExpiry): Promise<boolean> => {
    const ok = await ponerMensaje(texto, expiryAt(plazo));
    if (!ok) {
      notify({
        tone: 'danger',
        title: t('account.presenceFailed'),
        description: t('error.connection'),
      });
    }
    return ok;
  };

  return (
    <Dropdown
      label={t('account.menu')}
      trigger={({ onClick, ...aria }) =>
        circular ? (
          <Tooltip label={t('account.menuFor', { name: user.name })} placement="bottom">
            <button
              type="button"
              aria-label={t('account.menuFor', { name: user.name })}
              onClick={onClick}
              class={claseBotonCircular(Boolean(aria['aria-expanded']))}
              {...aria}
            >
              <Avatar
                name={user.name}
                src={user.picture}
                size="xs"
                presence={presence}
                squircle={false}
              />
            </button>
          </Tooltip>
        ) : (
          // `TopBarButton`, como la campana y el candado. Era una copia a mano de sus
          // clases que se había quedado sin dos cosas: la PISTA —con el teclado, el avatar
          // era el único control de la barra que no decía qué era— y el anillo del cromo
          // (`sytue-focus-ring-chrome`). El nombre lleva a la persona, como en Fyne.
          <TopBarButton
            label={t('account.menuFor', { name: user.name })}
            onClick={onClick}
            class={`ml-0.5 ${aria['aria-expanded'] ? 'bg-chrome-hover' : ''}`}
            {...aria}
          >
            {/* `xs` (24px) y no `sm` (32): el botón mide 31,5px, así que el avatar
                grande LO DESBORDABA medio píxel y su borde quedaba pegado al del
                control. Con 24 queda el mismo aire dentro de la caja que tiene el
                logo en el otro extremo de la barra —medido: 24,5px del cristal a la
                izquierda contra 21 a la derecha, y ahora los dos a 24,x—. */}
            {/* `sytue-aro-carril`: cuando la barra es de color (en «Marco» siempre; en
                «Carril», en <768px), el disco de la persona va directo sobre él y puede ser
                de su mismo tono. El aro lo pone tokens/appearance.css, que es quien sabe
                cuándo la barra es de color. */}
            <Avatar
              name={user.name}
              src={user.picture}
              size="xs"
              presence={presence}
              squircle={false}
              class="sytue-aro-carril"
            />
          </TopBarButton>
        )
      }
    >
      {/* 272 px y no 256: con 16 más, las cuatro opciones de apariencia caben en una
          línea y el menú mide 24 px menos de alto. Junto con el idioma en una línea y
          las filas de preferencias a 8 px, deja ver «Cerrar sesión» a 1280×800 también
          con dos organizaciones (medido: de 780 px a los que da el arnés de capturas). */}
      <div class="w-68">
        <div class="flex items-center gap-3 px-3 pt-3 pb-2.5">
          <Avatar name={user.name} src={user.picture} size="md" presence={presence} />
          <div class="min-w-0">
            <p class="text-text truncate text-base font-semibold" title={user.name}>
              {user.name}
            </p>
            <p class="text-text-muted truncate text-sm" title={user.email}>
              {user.email}
            </p>
            {user.tenant ? (
              <p
                class="sytue-meta truncate"
                title={t('account.organization', { tenant: user.tenant })}
              >
                {t('account.organization', { tenant: user.tenant })}
              </p>
            ) : null}
          </div>
        </div>
        {/* Con dos o más organizaciones, la línea de arriba dice cuál está
            activa y aquí se cambia. Antes no había forma: la activa era la
            membresía más antigua y quien era `member` en ella no podía
            administrar la otra aunque fuese su propietario. Con una sola
            organización —el caso normal— esto no aparece. */}
        {orgs && orgs.length > 1 ? (
          <>
            <MenuSeparator />
            <p class="sytue-overline text-text-subtle px-3 pt-2 pb-1">{t('account.switchOrg')}</p>
            {orgs.map((o) => (
              <MenuItem
                key={o.id}
                onClick={() => void cambiarOrg(o)}
                icon={<Icon name="building" size={18} />}
              >
                <span class="flex-1 truncate">{o.name}</span>
                {o.active ? <Icon name="check" size={16} /> : null}
              </MenuItem>
            ))}
          </>
        ) : null}
        <MenuSeparator />
        <p class="sytue-overline text-text-subtle px-3 pt-2 pb-1">{t('account.presence')}</p>
        {PRESENCE_OPTIONS.map((state) => (
          <MenuItem
            key={state}
            onClick={() => void changePresence(state)}
            icon={
              // Ancho fijo de 18px para alinear el punto con los iconos del menú.
              <span class="inline-flex w-[18px] justify-center">
                <span
                  class="inline-block h-2.5 w-2.5 rounded-full"
                  style={{ backgroundColor: `var(--sytue-presence-${state})` }}
                  aria-hidden="true"
                />
              </span>
            }
          >
            <span class="flex-1">
              {t(`presence.${state}`)}
              {presence === state ? (
                <span class="sr-only">{t('account.presenceActive')}</span>
              ) : null}
            </span>
            {presence === state ? <Icon name="check" size={16} /> : null}
          </MenuItem>
        ))}
        {enRooms ? null : (
          <MensajeDeEstado
            mensaje={mensaje}
            hasta={
              caduca === null
                ? ''
                : t('account.status.until', {
                    when:
                      new Date(caduca).toDateString() === new Date().toDateString()
                        ? formatTime(locale, caduca)
                        : formatDateTime(locale, caduca),
                  })
            }
            guardar={guardarMensaje}
          />
        )}
        <MenuSeparator />
        {/* Preferencias de la sesión: apariencia e idioma juntos, que es donde el
            usuario los busca. El idioma se guarda para toda la suite. */}
        <div class="flex flex-col gap-2 px-2.5 py-2">
          {/* Tres opciones y no un interruptor: el interruptor solo sabía claro u
              oscuro, y en cuanto se tocaba se perdía «como el sistema», que es lo
              que espera quien cambia el tema del Mac o del iPhone por la noche. */}
          {/* ENVUELVE, PORQUE EL MENÚ TIENE ANCHO FIJO (entonces 256px, hoy 272) Y EL
              TEXTO NO ES EL MISMO EN TODOS LOS IDIOMAS. En alemán, «Erscheinungsbild» junto a
              «System · Hell · Dunkel» pide unos 267px: se salía 15px y sacaba
              barra de scroll horizontal a TODA la página —el barrido de
              escritorio lo cazó en 79 combinaciones de 123, en las cuatro
              resoluciones, porque el ancho del menú es fijo y no depende de la
              ventana—.

              Con `flex-wrap` los botones bajan a su propia línea solo cuando no
              caben: en español y en inglés se quedan al lado, como estaban. */}
          <Segmentado
            etiqueta={t('account.appearance')}
            opciones={APARIENCIAS}
            valor={mode}
            elegir={setMode}
            rotulo={(m) => t(`account.appearance.${m}`)}
          />
          {/* El color es un eje aparte del modo (ADR 0071). La muestra sale de la
              hoja y no del primario en vigor: tiene que enseñar también el color
              que NO está pintado. */}
          <SegmentadoDeEje
            etiqueta={t('account.color')}
            valores={THEME_COLORS}
            elegido={colorChoice}
            deLaOrg={orgColor}
            elegir={setColor}
            rotulo={(c) => t(`account.color.${c}`)}
            rotuloOrg={t('account.followOrg')}
            muestra={themeColorSwatch}
            conOrg={conOrg}
          />
          {/* Y la forma, el tercer eje: «Marco», la de la casa, o «Carril»
              (docs/design.md §1.0.1, «forma-marco»). */}
          <SegmentadoDeEje
            etiqueta={t('account.forma')}
            valores={THEME_FORMAS}
            elegido={formaChoice}
            deLaOrg={orgForma}
            elegir={setForma}
            rotulo={(f) => t(`account.forma.${f}`)}
            rotuloOrg={t('account.followOrg')}
            conOrg={conOrg}
          />
          <LanguageSelect />
        </div>
        <MenuItem
          icon={<Icon name="user" size={18} />}
          onClick={() => window.location.assign(`${appDomains.id}/account`)}
        >
          {t('account.myAccount')}
        </MenuItem>
        {/* La baja, a un toque y sin rodeos: la página de Sytue ID que la pide
            (`/account/delete`, ADR 0054), que reautentica y explica qué pasa. La
            App Store la exige fácil de encontrar dentro de la app (directriz
            5.1.1(v)); las apps nativas llevan la misma entrada en el mismo sitio. */}
        <MenuItem
          icon={<Icon name="trash" size={18} />}
          onClick={() => window.location.assign(`${appDomains.id}/account/delete`)}
        >
          {t('account.deleteAccount')}
        </MenuItem>
        <MenuSeparator />
        {/* Navega al BFF, que cierra la sesión SSO en Sytue ID; el IdP se encarga
            de que las demás superficies cierren la suya. La presencia se marca
            desconectada ANTES de navegar (mejor esfuerzo, sin esperar: `logout`
            navega de inmediato) — si no, queda «en línea» hasta que expire el
            TTL del último latido, pese a que aquí SÍ se sabe que la sesión
            termina. */}
        <MenuItem
          danger
          icon={<Icon name="logout" size={18} />}
          onClick={() => {
            void hub.offline().catch(() => undefined);
            logout();
          }}
        >
          {t('account.signOut')}
        </MenuItem>
      </div>
    </Dropdown>
  );
}
