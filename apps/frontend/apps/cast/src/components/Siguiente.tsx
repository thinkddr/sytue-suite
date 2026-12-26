/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «A continuación»: al acabar un vídeo con más en «Ver después», cuenta atrás y pasa al
 * siguiente. Va pintado DENTRO del reproductor, que a pantalla completa es lo único que
 * se ve, y con «Cancelar» a la vista: nada empieza a sonar sin tiempo de impedirlo.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button } from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import { CUENTA_ATRAS_S } from '../lib/despues.js';

export function Siguiente({
  t,
  locale,
  titulo,
  seguir,
  cancelar,
}: {
  t: T;
  locale: Locale;
  titulo: string;
  seguir: () => void;
  cancelar: () => void;
}): JSX.Element {
  const [quedan, setQuedan] = useState(CUENTA_ATRAS_S);
  const botonRef = useRef<HTMLButtonElement>(null);
  useEffect(() => botonRef.current?.focus(), []);
  useEffect(() => {
    if (quedan <= 0) {
      seguir();
      return undefined;
    }
    const id = setTimeout(() => setQuedan(quedan - 1), 1000);
    return () => clearTimeout(id);
    // Solo la cuenta: `seguir` se rehace en cada render.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [quedan]);
  return (
    <div
      role="group"
      aria-label={t('later.next', { title: titulo })}
      class="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-black/85 px-6 text-center text-white"
    >
      <p class="line-clamp-2 max-w-full text-base font-semibold break-words">
        {t('later.next', { title: titulo })}
      </p>
      <p class="text-sm text-white/80 tabular-nums">{t('later.countdown', { count: quedan })}</p>
      <div class="flex flex-wrap justify-center gap-2">
        <Button ref={botonRef} variant="primary" size="sm" onClick={seguir}>
          {t('later.playNow')}
        </Button>
        <Button variant="secondary" size="sm" onClick={cancelar}>
          {translate(locale, 'ui.cancel')}
        </Button>
      </div>
    </div>
  );
}
