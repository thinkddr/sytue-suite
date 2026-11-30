/**
 * El marco de Sytue Photos: la Sytue Shell (barra superior con el conmutador de
 * aplicaciones, la búsqueda global y la cuenta) y, debajo, el AppShell con la
 * vista. El editor NO lo usa: es un espacio de trabajo a pantalla completa.
 */
import type { ComponentChildren, JSX } from 'preact';
import { AppShell } from '@sytue/ui';
import { SytueShell } from '@sytue/shell';
import type { SytueUser } from '@sytue/auth';
import type { Locale } from '@sytue/i18n';
import { getAccessToken } from '@sytue/auth/client';

/**
 * La caja de contenido de TODAS las vistas: el mismo tope y el mismo canalón. La
 * galería iba a `max-w-screen-2xl px-4 lg:px-8` y las otras ocho a `max-w-7xl px-4`,
 * así que la tira de pestañas —que es la misma— saltaba 16 px de lado al pasar de
 * «Fotos» a «Álbumes» a 1280, y más en una pantalla ancha, donde cada tope centra en
 * un sitio distinto. Quien necesite más (`flex h-full flex-col`) lo añade con `cx`.
 */
export const PAGINA = 'mx-auto w-full max-w-screen-2xl px-4 py-6 lg:px-8';

export interface MarcoProps {
  user: SytueUser;
  hubBaseUrl: string;
  locale: Locale;
  title: string;
  children: ComponentChildren;
  /** El «+» flotante de la vista (`BotonFlotante`): «Añadir fotos» en la galería. */
  flotante?: ComponentChildren;
}

export function Marco({
  user,
  hubBaseUrl,
  locale,
  title,
  children,
  flotante,
}: MarcoProps): JSX.Element {
  return (
    <SytueShell
      currentApp="photos"
      user={user}
      hubBaseUrl={hubBaseUrl}
      accessToken={getAccessToken}
      locale={locale}
    >
      {/* La topbar global la pinta la Sytue Shell: el AppShell ocupa el resto. */}
      <AppShell topbar={null} class="h-[calc(100dvh-var(--spacing-topbar))]!" title={title}>
        {/* `relative`: el que desplaza es este panel, no el `main` del AppShell; lo que
            lleva dentro (un `sr-only`) se ancla a él y no un piso más arriba. Con el «+»
            flotante, acaba con su hueco (`sytue-reserva-flotante`, que sin él no hace
            nada): la última fila de fotos se baja por encima. */}
        <div class="sytue-reserva-flotante relative h-full min-h-0 overflow-y-auto">{children}</div>
      </AppShell>
      {/* FUERA del AppShell, como en las demás apps: es `fixed`. */}
      {flotante}
    </SytueShell>
  );
}
