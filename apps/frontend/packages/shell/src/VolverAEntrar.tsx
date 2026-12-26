/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El aviso de «vuelve a entrar»: el motivo y el botón que lo arregla, igual en toda la
 * suite.
 *
 * Dos casos, con el mismo aviso:
 * - Lo que pide haberse identificado hace poco (`pideVolverAEntrar`: passkeys, segundo
 *   factor, contraseñas de aplicación). `reautenticar` (por defecto): Sytue ID pide
 *   identificarse aunque la sesión SSO siga viva, que es justo lo que falta; sin él, el
 *   login volvería al instante con la misma identificación vieja.
 * - La sesión caída (`sesionCaida`, D25), con `reautenticar={false}`: no falta
 *   identificarse otra vez, falta una sesión, y si la de Sytue ID sigue viva basta con
 *   volver sin escribir nada.
 *
 * Y dos formas de volver. En esta misma pestaña, de vuelta a esta página: es lo que
 * sirve cuando no hay nada a medio escribir. Con `enOtraPestana`, un ENLACE de verdad a
 * una pestaña nueva: el formulario de aquí se queda como estaba y, con la sesión ya de
 * vuelta (la cookie es la misma para las dos pestañas), basta con repetir la acción.
 * Es la salida de un formulario con algo escrito, como la lista de organizaciones de
 * confianza de la consola: mandar a entrar en esta pestaña lo habría tirado, y por eso
 * antes no se ofrecía nada y se decía «No se pudo guardar».
 *
 * En la app móvil (Capacitor) no hay pestaña nueva: el WebView abre el enlace en su
 * misma vista (Android) o en Safari, que no comparte la cookie (iOS). Ahí `enOtraPestana`
 * se queda en esta vista y el aviso de `useSesionCaida` lo dice: al entrar se recarga la
 * página, así que lo escrito hay que copiarlo antes.
 *
 * Vivía en Mi cuenta (`apps/account`). Está aquí y no en @sytue/ui porque navega con
 * `login` de @sytue/auth, y @sytue/auth ya depende de @sytue/ui: la shell es el paquete
 * que junta los dos, como el menú de la cuenta. Los textos son del catálogo común.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useState } from 'preact/hooks';
import { login, urlDeLogin } from '@sytue/auth/client';
import { isNativeShell } from '@sytue/offline';
import { Button, InlineHelp } from '@sytue/ui';
import { translate, type Locale, type MessageKey } from '@sytue/i18n';
import { useT } from '@sytue/i18n/preact';
import {
  escucharSesion,
  estadoDeLaSesion,
  hayAvisoLocal,
  mandarConLaPagina,
  registrarAvisoLocal,
  type EstadoDeSesion,
} from './sesionDeLaPagina.js';

export interface VolverAEntrarProps {
  /** Qué no se puede hacer sin volver a entrar, ya traducido. */
  motivo: string;
  /** Si Sytue ID debe pedir identificarse aunque su sesión siga viva. */
  reautenticar?: boolean;
  /**
   * Entrar en una pestaña nueva para no perder lo escrito en esta. En la app móvil no
   * hay pestaña nueva y se entra en esta misma vista.
   */
  enOtraPestana?: boolean;
  /**
   * El idioma, si la isla lo recibe por props (la consola: «nunca se detecta el idioma
   * dentro de la isla»). Sin él, el del contexto o el del `<html lang>`.
   */
  locale?: Locale;
  class?: string;
}

/** Esta misma página: a donde se vuelve después de entrar. */
function aqui(): string {
  return typeof window === 'undefined' ? '/' : window.location.pathname + window.location.search;
}

/** Los textos de esta pieza, del idioma de la isla si lo da o del contexto si no. */
function useTexto(locale: Locale | undefined): (clave: MessageKey) => string {
  const delContexto = useT();
  return (clave) => (locale ? translate(locale, clave) : delContexto(clave));
}

export function VolverAEntrar({
  motivo,
  reautenticar = true,
  enOtraPestana = false,
  locale,
  class: clase,
}: VolverAEntrarProps): JSX.Element {
  const t = useTexto(locale);
  const boton =
    enOtraPestana && !isNativeShell() ? (
      // `noopener`: la pestaña nueva no tiene por qué poder tocar esta. Un `<a>` y no
      // `window.open` en un clic: el navegador no lo trata como una ventana emergente, y
      // se puede abrir también con el botón central o desde el teclado.
      <Button
        size="sm"
        href={urlDeLogin(aqui(), { reauth: reautenticar })}
        target="_blank"
        rel="noopener"
      >
        {t('session.signInNewTab')}
      </Button>
    ) : (
      <Button size="sm" onClick={() => login(aqui(), { reauth: reautenticar })}>
        {t('session.signInAgain')}
      </Button>
    );
  return (
    <InlineHelp tone="warning" live="alert" {...(clase ? { class: clase } : {})} action={boton}>
      {motivo}
    </InlineHelp>
  );
}

/**
 * El aviso de un estado de la sesión que no es `bien`. Con `otra`, ni volver a entrar ni
 * reintentar: la página es de la cuenta u organización anterior y no se manda nada; se
 * copia lo que haga falta y se recarga (o se vuelve a entrar con la de antes en la otra
 * pestaña, y entonces reintentar sí sale).
 */
function AvisoDelEstado({
  estado,
  enOtraPestana,
  locale,
}: {
  estado: Exclude<EstadoDeSesion, 'bien'>;
  enOtraPestana: boolean;
  locale: Locale | undefined;
}): JSX.Element {
  const t = useTexto(locale);
  if (estado === 'otra')
    return (
      <InlineHelp
        tone="warning"
        live="alert"
        action={
          <Button size="sm" onClick={() => window.location.reload()}>
            {t('session.reload')}
          </Button>
        }
      >
        {t('session.otherAccount')}
      </InlineHelp>
    );
  const clave: MessageKey = !enOtraPestana
    ? 'session.ended'
    : isNativeShell()
      ? 'session.endedNative'
      : 'session.endedKeepWork';
  return (
    <VolverAEntrar
      motivo={t(clave)}
      reautenticar={false}
      enOtraPestana={enOtraPestana}
      {...(locale ? { locale } : {})}
    />
  );
}

/**
 * El aviso de un estado ya sabido —`mandarConLaPagina` devolvió `caida` u `otra`—, en el
 * sitio donde iría el error (la ventana del resumen de Rooms). Mientras está en pantalla,
 * el de la página (`AvisoDeSesion`) se calla, como con el de `useSesionCaida`.
 */
export function AvisoDeSesionAqui({
  estado,
  enOtraPestana = true,
  locale,
}: {
  estado: Exclude<EstadoDeSesion, 'bien'>;
  enOtraPestana?: boolean;
  locale?: Locale;
}): JSX.Element {
  useEffect(() => registrarAvisoLocal(), []);
  return <AvisoDelEstado estado={estado} enOtraPestana={enOtraPestana} locale={locale} />;
}

/** Lo que devuelve `useSesionCaida`. */
export interface SesionCaida {
  /**
   * `fetch` para lo que este formulario manda. Antes de mandar, si la página ha visto
   * caerse la sesión, comprueba que la que hay ahora es la misma cuenta y organización
   * con la que se cargó (`antesDeMandar`). Devuelve `null`, sin mandar nada o con la
   * sesión caída en la respuesta, cuando lo que hay que decir lo dice `aviso`: quien
   * llama se sale sin «No se pudo…». Si `fetch` lanza, el aviso se quita y lo lanza.
   */
  mandar: (input: RequestInfo | URL, init?: RequestInit) => Promise<Response | null>;
  /** Quita el aviso: al cerrar el diálogo, o al empezar otra cosa. */
  olvidar: () => void;
  /** El aviso con su botón, para pintarlo donde iría el error; `null` si no hace falta. */
  aviso: JSX.Element | null;
}

/**
 * La sesión caída de un formulario de la suite, para no repetir en cada uno el estado, la
 * lectura y el aviso. Por defecto, en una pestaña nueva: es para lo que tiene algo escrito,
 * que mandar a entrar aquí tiraría.
 */
export function useSesionCaida(
  opciones: { enOtraPestana?: boolean; locale?: Locale } = {},
): SesionCaida {
  const { enOtraPestana = true, locale } = opciones;
  const [estado, setEstado] = useState<EstadoDeSesion>('bien');
  // Con la sesión de vuelta (otra isla o el sondeo lo han comprobado), el aviso sobra.
  useEffect(
    () =>
      escucharSesion(() => {
        if (estadoDeLaSesion() === 'bien') setEstado('bien');
      }),
    [],
  );
  // Mientras este aviso está en pantalla, el de la página (`AvisoDeSesion`) se calla.
  useEffect(() => (estado === 'bien' ? undefined : registrarAvisoLocal()), [estado]);
  const mandar = useCallback(
    async (input: RequestInfo | URL, init?: RequestInit): Promise<Response | null> => {
      try {
        const res = await mandarConLaPagina(input, init);
        if (typeof res === 'string') {
          setEstado(res);
          return null;
        }
        setEstado('bien');
        return res;
      } catch (e) {
        // La red: lo dice quien llama («Reintenta»), y «tu sesión ha terminado» ya no
        // sería verdad o no se sabe.
        setEstado('bien');
        throw e;
      }
    },
    [],
  );
  const olvidar = useCallback(() => setEstado('bien'), []);
  const aviso =
    estado === 'bien' ? null : (
      <AvisoDelEstado estado={estado} enOtraPestana={enOtraPestana} locale={locale} />
    );
  return { mandar, olvidar, aviso };
}

/**
 * El aviso de sesión de TODA la página, para la app que no pregunta formulario a
 * formulario sino desde su cliente (`client/chatApi.ts` de Rooms): sale cuando el cliente
 * apunta la caída (`caidaEn`) y se va cuando vuelve la sesión. Se calla mientras un
 * formulario enseña el suyo, para no decir lo mismo dos veces.
 */
export function AvisoDeSesion({
  locale,
  class: clase,
}: {
  locale?: Locale;
  class?: string;
}): JSX.Element | null {
  const leer = (): EstadoDeSesion =>
    typeof window === 'undefined' || hayAvisoLocal() ? 'bien' : estadoDeLaSesion();
  const [estado, setEstado] = useState<EstadoDeSesion>(leer);
  useEffect(() => {
    setEstado(leer());
    return escucharSesion(() => setEstado(leer()));
  }, []);
  if (estado === 'bien') return null;
  return (
    <div {...(clase ? { class: clase } : {})}>
      <AvisoDelEstado estado={estado} enOtraPestana locale={locale} />
    </div>
  );
}
