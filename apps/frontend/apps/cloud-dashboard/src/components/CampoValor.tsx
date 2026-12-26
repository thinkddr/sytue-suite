/**
 * El valor de una variable: un campo de una línea que admite varias.
 *
 * Con un `<input>`, el navegador quita los saltos al pegar y no avisa: una clave privada
 * llegaba en una sola línea, que ninguna biblioteca sabe leer. Uno secreto se ve en puntos,
 * como en un campo de contraseña.
 */
import { Textarea, cx, type TextareaProps } from '@sytue/ui';

interface Props extends Omit<TextareaProps, 'value' | 'class'> {
  value: string;
  secreto: boolean;
  class?: string;
}

export default function CampoValor({ value, secreto, class: cls, ...rest }: Props) {
  const lineas = value.split('\n').length;
  return (
    <Textarea
      rows={Math.min(lineas, 8)}
      value={value}
      autoComplete="off"
      autocapitalize="off"
      spellcheck={false}
      class={cx(
        'min-h-9 py-[7px] font-mono leading-5 whitespace-pre pointer-coarse:min-h-[max(44px,2.75rem)]',
        lineas > 1 ? 'overflow-auto' : 'resize-none overflow-hidden',
        secreto && '[-webkit-text-security:disc]',
        cls,
      )}
      // De una línea se comporta como el campo que parece: Intro envía.
      onKeyDown={(e) => {
        if (e.key !== 'Enter' || e.shiftKey || lineas > 1) return;
        e.preventDefault();
        e.currentTarget.form?.requestSubmit();
      }}
      {...rest}
    />
  );
}
