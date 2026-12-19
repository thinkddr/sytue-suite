/**
 * Badge / Tag — etiquetas de estado o conteo (no leidos, roles, presencia).
 * Comunica con texto + color (no solo color). docs/design.md §9.
 */
import type { HTMLAttributes, JSX } from 'preact';
import { cx } from '../lib/cx.js';

export type BadgeTone =
  'neutral' | 'primary' | 'accent' | 'success' | 'warning' | 'danger' | 'info';

export interface BadgeProps extends HTMLAttributes<HTMLSpanElement> {
  tone?: BadgeTone;
  /**
   * Píldora. Por defecto NO: la insignia es un rectángulo de esquina corta, como el
   * resto de controles (ADR 0092). Queda para el caso en que la forma redonda ES el
   * dato —una presencia, un contador con texto—.
   */
  pill?: boolean;
  /** Variante de conteo: circulo compacto para numeros (no leidos). */
  count?: boolean;
}

/*
 * Tokens SEMÁNTICOS, no escalones crudos. `primary` y `accent` eran los dos
 * únicos tonos que usaban `-50`/`-700` directamente, y son justo los escalones
 * que el bloque oscuro no reasigna: en tema oscuro salían como manchas claras
 * casi blancas con texto marrón encima. Los otros cinco tonos ya iban por
 * `-bg`/`-text`, que conmutan por tema.
 *
 * `accent` usa violeta suave para distinguir las etiquetas de recursos de los
 * tonos neutros y las acciones azules; sus roles también cambian en oscuro.
 */
const tones: Record<BadgeTone, string> = {
  neutral: 'bg-bg-subtle text-text-muted',
  primary: 'bg-selected text-primary-text',
  accent: 'bg-violet-bg text-violet-text',
  success: 'bg-success-bg text-success-text',
  warning: 'bg-warning-bg text-warning-text',
  danger: 'bg-danger-bg text-danger-text',
  info: 'bg-info-bg text-info-text',
};

export function Badge({
  tone = 'neutral',
  pill = false,
  count = false,
  class: cls,
  children,
  ...rest
}: BadgeProps): JSX.Element {
  return (
    <span
      class={cx(
        'inline-flex items-center justify-center align-middle leading-none whitespace-nowrap',
        count
          ? cx(
              'rounded-pill h-[18px] min-w-[18px] px-1 text-xs font-semibold tabular-nums',
              // El relleno es el ROL primario con SU rótulo (`on-primary`), que conmutan
              // juntos: el primario con blanco en claro y el primario claro con
              // rótulo oscuro en oscuro (8,9:1). Fue `primary-text` —un token de TINTA,
              // que en oscuro se aclara y dejaba el blanco de encima en 2,11:1— y después
              // el escalón 600 fijo, que no sigue al tema. El de peligro lleva blanco: su
              // rojo es el mismo en los tres temas (5,1:1).
              tone === 'danger' ? 'bg-danger text-white' : 'bg-primary text-on-primary',
            )
          : cx(
              // `max-w-full`: una insignia no es más ancha que su caja. Con un estado
              // largo —un «Zugriff nur mit Bearbeitungsrechten» en la celda de una tabla
              // o en la fila de un teléfono— se salía de ella, porque no parte línea ni
              // tenía por dónde recortar; ahora su texto acaba en «…» (ver abajo). En
              // Fyne, `ui.Insignia` ya recortaba así.
              'max-w-full px-1.5 py-1 text-xs font-medium',
              'sytue-badge-ring',
              pill ? 'rounded-pill' : 'rounded-sm',
              tones[tone],
            ),
        cls,
      )}
      {...rest}
    >
      {typeof children === 'string' && !count ? (
        // El texto a secas va en su `<span>`: `text-overflow` no actúa sobre el texto
        // suelto de un flex. `py-1 -my-1` le devuelve por arriba y por abajo el relleno
        // de la insignia: con `leading-none` la caja del renglón mide lo que la letra, y
        // el `overflow: hidden` del recorte se comería el rabo de la «g» y la «y».
        <span class="-my-1 min-w-0 truncate py-1">{children}</span>
      ) : (
        children
      )}
    </span>
  );
}
