/**
 * Shell — isla raiz de Sytue Docs. Envuelve <SytueShell> inyectando el proveedor
 * de access token del cliente. Recibe solo props serializables desde el SSR.
 */
import type { ComponentChildren } from 'preact';
import { useRef } from 'preact/hooks';
import { SytueShell } from '@sytue/shell';
import { MatrixStorageGate } from '@sytue/shell/vault';
import { IndicadorRefrescoTactil, usePullToRefresh } from '@sytue/ui';
import type { SytueUser } from '@sytue/auth';
import type { Locale } from '@sytue/i18n';
import { getAccessToken } from '@sytue/auth/client';
import type { ProductoDocs } from '../lib/producto';

interface ShellProps {
  user: SytueUser;
  hubBaseUrl: string;
  /** Idioma negociado en el servidor (middleware). Sin él la shell hidrataría en inglés. */
  locale: Locale;
  /** Docus, Calcus, Diapos o CertiPDF: nombre e icono del selector de apps. */
  producto?: ProductoDocs;
  children?: ComponentChildren;
}

export function Shell({ user, hubBaseUrl, locale, producto = 'docs', children }: ShellProps) {
  const mainRef = useRef<HTMLElement>(null);
  const refresco = usePullToRefresh(mainRef);
  return (
    <SytueShell
      currentApp={producto}
      user={user}
      hubBaseUrl={hubBaseUrl}
      accessToken={getAccessToken}
      locale={locale}
    >
      {/* Landmark main + destino del skip-link de la shell. */}
      <main
        ref={mainRef}
        id="contenido"
        tabIndex={-1}
        class="sytue-safe-workspace focus-visible:outline-none"
      >
        <IndicadorRefrescoTactil estado={refresco} fijo />
        <MatrixStorageGate actor={user.id} tenant={user.tenant} locale={locale} product={producto}>
          {children}
        </MatrixStorageGate>
      </main>
    </SytueShell>
  );
}
