/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que comparten los paneles que leen algo del documento y lo señalan en su página: «Imprenta»
 * y «Acciones y guiones».
 */
import { useUltimo } from '@sytue/ui';
import { useCallback, useEffect, useLayoutEffect, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { mensajeDeError } from './errores';
import type { SitioDeImprenta } from './imprenta';

/** Enseña ese sitio en su página; sin nada, deja de señalarlo. */
export type VerSitio = (sitio: SitioDeImprenta | null) => void;

/** Lee al abrir el panel, cuando cambia `leer` y cuando el documento es otro. */
export function useLeidoDelDocumento<T>(leer: () => Promise<T>, documento: unknown, t: DocsT) {
  const [estado, setEstado] = useState<{ leido: T | null; leyendo: boolean; fallo: string }>({
    leido: null,
    leyendo: true,
    fallo: '',
  });
  const [intento, setIntento] = useState(0);
  const conT = useUltimo(t);
  useEffect(() => {
    let vale = true;
    setEstado((e) => ({ ...e, leyendo: true, fallo: '' }));
    leer().then(
      (leido) => {
        if (vale) setEstado({ leido, leyendo: false, fallo: '' });
      },
      (e: unknown) => {
        if (!vale) return;
        const fallo = mensajeDeError(e, conT.current, 'pdf.error.open');
        setEstado({ leido: null, leyendo: false, fallo });
      },
    );
    return () => {
      vale = false;
    };
  }, [leer, documento, intento, conT]);
  const otraVez = useCallback(() => setIntento((n) => n + 1), []);
  return { ...estado, otraVez };
}

/**
 * Lo señalado es de lo que se ha leído y de este panel. Se quita antes de pintar lo siguiente:
 * después, borraría lo que ya se haya elegido en él.
 */
export function useDejarDeSenalar(onVer: VerSitio, leido: unknown): void {
  const ver = useUltimo(onVer);
  const dejar = useCallback(() => ver.current(null), [ver]);
  useLayoutEffect(() => dejar, [leido, dejar]);
}
