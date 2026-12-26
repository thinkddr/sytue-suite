/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un campo de contraseña de Mi cuenta: con el botón de mostrar lo escrito y el aviso de
 * Bloq Mayús. Las dos cosas evitan lo mismo: gastar intentos —hay tope— con una errata que
 * los puntitos no dejan ver.
 *
 * Lo escrito se vuelve a ocultar al vaciarse el campo (tras enviarlo). `sugerida`: la
 * contraseña que se acaba de generar se enseña sin pedirlo, porque hay que poder leerla
 * para guardarla; en cuanto se teclea encima deja de ser esa y se oculta.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { FieldGroup, FieldHint, Icon, IconButton, Input } from '@sytue/ui';
import type { T } from '../i18n/index.js';

export function CampoContrasena({
  t,
  id,
  etiqueta,
  ayuda,
  valor,
  onValor,
  autocomplete = 'current-password',
  sugerida = false,
  descritoPor,
  obligatorio = false,
}: {
  t: T;
  id: string;
  etiqueta: string;
  ayuda?: string;
  valor: string;
  onValor: (v: string) => void;
  autocomplete?: 'current-password' | 'new-password';
  sugerida?: boolean;
  descritoPor?: string | undefined;
  obligatorio?: boolean;
}): JSX.Element {
  const [visible, setVisible] = useState(false);
  const [mayus, setMayus] = useState(false);
  const vacio = valor === '';
  useEffect(() => setVisible(sugerida), [sugerida]);
  useEffect(() => {
    if (vacio) setVisible(false);
  }, [vacio]);

  // Bloq Mayús no tiene evento propio: se sabe en cada tecla y en cada clic. En macOS la
  // propia tecla avisa al encenderse y al soltarse, así que se miran las dos.
  const mirarMayus = (e: KeyboardEvent | MouseEvent): void =>
    setMayus(e.getModifierState?.('CapsLock') ?? false);

  const idMayus = `${id}-mayus`;
  return (
    <FieldGroup
      label={etiqueta}
      htmlFor={id}
      required={obligatorio}
      {...(ayuda ? { help: ayuda } : {})}
    >
      <div class="relative">
        <Input
          id={id}
          type={visible ? 'text' : 'password'}
          autocomplete={autocomplete}
          autocapitalize="none"
          spellcheck={false}
          // Sitio para el botón: 28 px y su margen, o 44 con el dedo.
          class="pr-10 pointer-coarse:pr-12"
          value={valor}
          onInput={(e) => onValor(e.currentTarget.value)}
          onKeyDown={mirarMayus}
          onKeyUp={mirarMayus}
          onMouseDown={mirarMayus}
          onBlur={() => setMayus(false)}
          aria-describedby={
            [descritoPor, ayuda ? `${id}-help` : '', mayus ? idMayus : '']
              .filter(Boolean)
              .join(' ') || undefined
          }
          required={obligatorio}
        />
        <span class="absolute inset-y-0 right-1 flex items-center pointer-coarse:right-0">
          <IconButton
            label={t('password.show', { field: etiqueta })}
            pressed={visible}
            onClick={() => setVisible((v) => !v)}
          >
            <Icon name={visible ? 'ojoOff' : 'ojo'} size={16} />
          </IconButton>
        </span>
      </div>
      {/* Siempre montada: una región que nace con el texto no la anuncian todos. */}
      <div role="status">
        {mayus ? (
          <FieldHint id={idMayus} tone="warning">
            {t('password.caps')}
          </FieldHint>
        ) : null}
      </div>
    </FieldGroup>
  );
}
