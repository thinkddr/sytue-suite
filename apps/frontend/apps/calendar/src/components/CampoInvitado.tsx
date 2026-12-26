/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El campo de «Personas invitadas»: se escribe un correo, se pega una lista entera o se
 * elige a alguien de Contactos. Solo rellena el campo: invitar es guardar el evento.
 *
 * El desplegable es el de «Para» en Mail (`AddressField`): espera 200 ms, tira las
 * respuestas que llegan tarde, y se maneja con las flechas, Intro y Escape. Sin Contactos
 * (o sin red) es el campo de siempre.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { cx, Input, useMobileBack } from '@sytue/ui';
import { searchContacts, type ContactSuggestion } from '../client/calendarApi.js';
import { isEmail } from '../lib/invitados.js';
import type { T } from '../i18n/index.js';

interface Props {
  t: T;
  id: string;
  value: string;
  /** Los que ya están en la lista: no se vuelven a sugerir. */
  yaEstan: readonly string[];
  invalid: boolean;
  describedby?: string | undefined;
  onValue: (v: string) => void;
  /** Añade lo escrito (o lo pegado) a la lista; lo que no valga vuelve por `value`. */
  onAnadir: (texto: string) => void;
}

export function CampoInvitado({
  t,
  id,
  value,
  yaEstan,
  invalid,
  describedby,
  onValue,
  onAnadir,
}: Props): JSX.Element {
  const [sugeridos, setSugeridos] = useState<ContactSuggestion[]>([]);
  const [activo, setActivo] = useState(-1);
  const [enfocado, setEnfocado] = useState(false);
  const seqRef = useRef(0);
  const buscado = value.trim();

  useEffect(() => {
    const mia = ++seqRef.current;
    // Un correo ya entero no pide sugerencia, y con una letra saldría media libreta.
    if (!enfocado || buscado.length < 2 || isEmail(buscado)) {
      setSugeridos([]);
      return;
    }
    const id = setTimeout(() => {
      void searchContacts(buscado).then((lista) => {
        if (mia !== seqRef.current) return;
        const estan = new Set(yaEstan.map((e) => e.toLowerCase()));
        setSugeridos(lista.filter((c) => !estan.has(c.email.toLowerCase())));
        setActivo(-1);
      });
    }, 200);
    return () => clearTimeout(id);
    // `yaEstan` es una lista nueva en cada render: solo se lee al llegar la respuesta.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [buscado, enfocado]);

  const abierto = sugeridos.length > 0;
  useMobileBack(abierto, () => setSugeridos([]));

  function elegir(c: ContactSuggestion): void {
    setSugeridos([]);
    onAnadir(c.email);
  }

  function onKeyDown(e: KeyboardEvent): void {
    if (abierto && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
      e.preventDefault();
      const paso = e.key === 'ArrowDown' ? 1 : -1;
      setActivo((a) => Math.min(sugeridos.length - 1, Math.max(0, a + paso)));
      return;
    }
    if (abierto && e.key === 'Escape') {
      // Cierra la lista y no el formulario entero.
      e.stopPropagation();
      setSugeridos([]);
      return;
    }
    if (e.key !== 'Enter' && e.key !== ',' && e.key !== ';') return;
    e.preventDefault();
    const c = e.key === 'Enter' ? sugeridos[activo] : undefined;
    if (c) elegir(c);
    else onAnadir(value);
  }

  const lista = `${id}-sugerencias`;
  return (
    <div class="relative">
      <Input
        id={id}
        // No `type="email"`: ahí el navegador borra los saltos de línea de una lista
        // pegada y da por malo «Ana <ana@x.eu>» antes de que se pueda leer.
        type="text"
        inputMode="email"
        autocomplete="off"
        spellcheck={false}
        role="combobox"
        aria-expanded={abierto}
        aria-controls={abierto ? lista : undefined}
        aria-autocomplete="list"
        aria-activedescendant={abierto && activo >= 0 ? `${lista}-${activo}` : undefined}
        aria-describedby={describedby}
        value={value}
        placeholder={t('event.guestPlaceholder')}
        invalid={invalid}
        onInput={(e) => onValue(e.currentTarget.value)}
        onPaste={(e) => {
          const texto = e.clipboardData?.getData('text/plain') ?? '';
          // Una sola dirección se pega como siempre, para poder retocarla.
          if (!/[,;\r\n\t]/.test(texto.trim())) return;
          e.preventDefault();
          onAnadir(`${value},${texto}`);
        }}
        onKeyDown={onKeyDown}
        onFocus={() => setEnfocado(true)}
        onBlur={() => {
          setEnfocado(false);
          setSugeridos([]);
          onAnadir(value);
        }}
      />
      {abierto ? (
        <ul
          id={lista}
          role="listbox"
          aria-label={t('event.guestSuggestions')}
          class="sytue-menu-surface border-border absolute mt-1 max-h-60 w-full overflow-y-auto rounded-lg border py-1 shadow-[var(--shadow-md)]"
          style={{ zIndex: 'var(--z-dropdown)' }}
        >
          {sugeridos.map((c, i) => (
            // El teclado lo lleva el campo (combobox): la opción no recibe el foco.
            // oxlint-disable-next-line jsx-a11y/click-events-have-key-events
            <li
              key={c.email}
              id={`${lista}-${i}`}
              role="option"
              aria-selected={i === activo}
              // Sin esto el campo perdería el foco antes del clic y añadiría lo tecleado.
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => elegir(c)}
              onMouseEnter={() => setActivo(i)}
              class={cx(
                'flex cursor-pointer flex-col px-3 py-1.5 text-sm pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:justify-center',
                i === activo && 'bg-bg-subtle',
              )}
            >
              <span class="text-text truncate">{c.name || c.email}</span>
              {c.name ? <span class="sytue-meta truncate">{c.email}</span> : null}
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  );
}
