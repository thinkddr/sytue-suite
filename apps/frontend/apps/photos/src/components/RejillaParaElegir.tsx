/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La galería dentro de un diálogo, para elegir fotos de ella: el buscador, las filas y la
 * página siguiente. Qué hace cada tesela lo pone quien la usa.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, EmptyState, Icon, Input, moverFocoEnRejilla, Spinner } from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import { CAMPO_TACTIL } from '../lib/tactil.js';
import { textoDeFallo } from '../lib/fallo.js';
import type { T } from '../i18n/index.js';

export function useFotosParaElegir<F>(
  locale: Locale,
  buscar: (texto: string, cursor?: string) => Promise<{ items: F[]; nextCursor?: string }>,
) {
  const [fotos, setFotos] = useState<F[]>([]);
  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const [cargando, setCargando] = useState(true);
  // Qué falló y cómo se repite: la página que no llegó, o lo que se hacía con las elegidas.
  const [error, setError] = useState<{ texto: string; repetir?: () => void } | null>(null);
  const [texto, setTexto] = useState('');
  // Una página que llega después de haber escrito otra cosa es de otra búsqueda.
  const vuelta = useRef(0);

  const fallar = (e: unknown, repetir?: () => void) =>
    setError({ texto: textoDeFallo(locale, e), ...(repetir ? { repetir } : {}) });
  const cargar = async (desdeElPrincipio: boolean, consulta: string) => {
    const mia = ++vuelta.current;
    setCargando(true);
    setError(null);
    try {
      const p = await buscar(consulta, desdeElPrincipio ? undefined : cursor);
      if (mia !== vuelta.current) return;
      setFotos((l) => (desdeElPrincipio ? p.items : [...l, ...p.items]));
      setCursor(p.nextCursor);
    } catch (e) {
      if (mia === vuelta.current) fallar(e, () => void cargar(desdeElPrincipio, consulta));
    } finally {
      if (mia === vuelta.current) setCargando(false);
    }
  };
  useEffect(() => {
    const id = setTimeout(() => void cargar(true, texto), texto ? 250 : 0);
    return () => clearTimeout(id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [texto]);

  return {
    fotos,
    texto,
    setTexto,
    cargando,
    error,
    setError,
    fallar,
    /** La página siguiente, si la hay. */
    mas: cursor === undefined ? undefined : () => void cargar(false, texto),
  };
}

export function RejillaParaElegir<F>({
  t,
  locale,
  de,
  ocupada = false,
  children,
}: {
  t: T;
  locale: Locale;
  de: ReturnType<typeof useFotosParaElegir<F>>;
  /** Se está haciendo algo con las elegidas: no se repite nada mientras. */
  ocupada?: boolean;
  children: (f: F, i: number) => JSX.Element;
}): JSX.Element {
  const { fotos, texto, cargando, error, mas } = de;
  return (
    <div class="flex flex-col gap-3">
      <Input
        type="search"
        value={texto}
        aria-label={t('gallery.search')}
        placeholder={t('gallery.search')}
        leadingIcon={<Icon name="search" size={16} />}
        onInput={(e) => de.setTexto((e.target as HTMLInputElement).value)}
        class={CAMPO_TACTIL}
      />
      {error ? (
        <p role="alert" class="text-danger-text flex flex-wrap items-center gap-2 text-sm">
          {error.texto}
          {error.repetir ? (
            <Button
              variant="secondary"
              size="sm"
              disabled={ocupada || cargando}
              onClick={error.repetir}
            >
              {translate(locale, 'action.retry')}
            </Button>
          ) : null}
        </p>
      ) : null}
      {!cargando && !error && fotos.length === 0 ? (
        <EmptyState
          compact
          title={
            texto.trim()
              ? t('gallery.noResults.title', { query: texto.trim() })
              : t('gallery.empty.title')
          }
        />
      ) : null}
      {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- las teselas son los botones y las paradas de Tab; la lista solo recoge sus flechas */}
      <ul
        class="filas"
        style={{ '--fila-escala': 0.65 }}
        onKeyDown={(e) =>
          moverFocoEnRejilla(e, [
            ...e.currentTarget.querySelectorAll<HTMLElement>('[data-foto-tesela]'),
          ])
        }
      >
        {fotos.map(children)}
      </ul>
      <div class="flex min-h-10 items-center justify-center">
        {cargando ? (
          <Spinner />
        ) : mas ? (
          <Button variant="secondary" size="sm" onClick={mas}>
            {translate(locale, 'notifications.loadMore')}
          </Button>
        ) : null}
      </div>
    </div>
  );
}
