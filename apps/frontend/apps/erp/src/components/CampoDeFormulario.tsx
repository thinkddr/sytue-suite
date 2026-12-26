/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El control de un campo del catálogo y el valor que sale de él. Lo usan la ficha, el alta
 * rápida y el filtro de la lista: el mismo campo se rellena igual en los tres sitios.
 */
import type { InputHTMLAttributes, JSX } from 'preact';
import { Checkbox } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { aCentimos } from './formato.js';
import { SelectorRelacion } from './SelectorRelacion.js';
import type { Campo } from './tipos.js';

/**
 * Un campo. El control sale del TIPO declarado, no de código por módulo, y en
 * cuanto se puede es el nativo del navegador: `<input type="date">` trae el
 * calendario, el teclado correcto en el móvil y la accesibilidad hecha. Ninguna
 * biblioteca de selectores hace eso mejor en cinco idiomas.
 */
export function CampoDeFormulario({
  prefijo = 'campo',
  campo,
  valor,
  etiquetas,
  error,
  onCambio,
  t,
}: {
  prefijo?: string;
  campo: Campo;
  valor: string;
  etiquetas: Record<string, string>;
  /** Lo que el servicio (o la comprobación previa) dice de ESTE campo. */
  error?: string | undefined;
  /** `rotulo` solo llega desde el selector de relaciones. */
  onCambio: (v: string, rotulo?: string) => void;
  t: T;
}): JSX.Element {
  const id = `${prefijo}-${campo.clave}`;
  const comun =
    'sytue-focus-ring border-border bg-bg text-text w-full rounded-md border px-3 py-2 text-sm pointer-coarse:min-h-[max(44px,2.75rem)]';

  const control = (): JSX.Element => {
    switch (campo.tipo) {
      case 'texto_largo':
        return (
          <textarea
            id={id}
            rows={3}
            value={valor}
            required={campo.requerido}
            onInput={(e) => onCambio((e.target as HTMLTextAreaElement).value)}
            class={comun}
          />
        );
      case 'seleccion':
        return (
          <select
            id={id}
            value={valor}
            required={campo.requerido}
            onChange={(e) => onCambio((e.target as HTMLSelectElement).value)}
            class={comun}
          >
            <option value="" />
            {campo.opciones?.map((o) => (
              <option key={o.valor} value={o.valor}>
                {o.etiqueta}
              </option>
            ))}
          </select>
        );
      case 'booleano':
        return (
          <Checkbox
            id={id}
            checked={valor === 'true'}
            onChange={(e) => onCambio(String((e.target as HTMLInputElement).checked))}
            class="size-4 rounded"
          />
        );
      case 'relacion':
        // Una relación se ELIGE, no se teclea: el valor es un identificador y
        // nadie lo acierta escribiendo. El selector busca contra el modelo
        // apuntado, así que no hay que traerse el catálogo de clientes entero
        // para poder elegir uno.
        return (
          <SelectorRelacion
            id={id}
            modelo={campo.modelo ?? ''}
            valor={valor}
            etiqueta={etiquetas[valor] ?? ''}
            requerido={campo.requerido ?? false}
            onCambio={onCambio}
            t={t}
          />
        );
      default:
        return (
          <input
            id={id}
            {...({ type: tipoDeInput(campo.tipo) } as InputHTMLAttributes<HTMLInputElement>)}
            inputMode={campo.tipo === 'dinero' ? 'decimal' : undefined}
            step={campo.tipo === 'dinero' ? '0.01' : undefined}
            value={valor}
            required={campo.requerido}
            onInput={(e) => onCambio((e.target as HTMLInputElement).value)}
            class={comun}
          />
        );
    }
  };

  return (
    <div>
      <label for={id} class="text-text-muted mb-1 block text-xs font-medium">
        {campo.etiqueta}
        {campo.requerido ? (
          // `title` y `aria-label` sobre el asterisco: sin ellos un lector de
          // pantalla anuncia «Cliente» a secas —o «Cliente asterisco»— y quien
          // no ve el color no sabe que el campo es obligatorio hasta que el
          // formulario se niega a enviarse.
          <span
            class="text-danger-text ml-0.5"
            title={t('form.required')}
            aria-label={t('form.required')}
          >
            *
          </span>
        ) : null}
      </label>
      {control()}
      {error ? (
        // `role="alert"` para que un lector de pantalla lo anuncie al aparecer:
        // el color rojo no lo oye nadie.
        <p id={`${id}-error`} role="alert" class="text-danger-text mt-1 text-xs">
          {error}
        </p>
      ) : null}
    </div>
  );
}

function tipoDeInput(
  tipo: Campo['tipo'],
): 'date' | 'datetime-local' | 'email' | 'tel' | 'url' | 'number' | 'text' {
  switch (tipo) {
    case 'fecha':
      return 'date';
    case 'fechahora':
      return 'datetime-local';
    case 'correo':
      return 'email';
    case 'telefono':
      return 'tel';
    case 'url':
      return 'url';
    case 'entero':
    case 'decimal':
    case 'dinero':
      return 'number';
    default:
      return 'text';
  }
}

/**
 * Lo escrito en un campo, como lo espera el servicio; null si está vacío o no vale.
 *
 * Los importes salen en CÉNTIMOS enteros y los decimales como cadena: es el mismo contrato
 * que aplica el servicio, y respetarlo aquí evita que el navegador sea el sitio donde se
 * pierde el céntimo.
 */
export function valorDeCampo(campo: Campo, texto: string): string | number | boolean | null {
  const bruto = texto.trim();
  if (bruto === '') return null;
  switch (campo.tipo) {
    case 'dinero':
      return aCentimos(bruto);
    case 'entero': {
      const n = Number.parseInt(bruto, 10);
      return Number.isNaN(n) ? null : n;
    }
    case 'decimal':
      return bruto.replace(',', '.');
    case 'booleano':
      return bruto === 'true';
    case 'fechahora': {
      // El servicio quiere RFC3339; `datetime-local` da hora local sin zona.
      const d = new Date(bruto);
      return Number.isNaN(d.getTime()) ? null : d.toISOString();
    }
    default:
      return bruto;
  }
}

/**
 * Un instante RFC 3339 como lo pide `datetime-local`: la hora LOCAL, sin zona. Recortar el
 * texto daba la hora de UTC, y guardar la ficha sin tocar nada la movía una o dos horas.
 */
export function aFechaHoraLocal(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 16);
}
