/**
 * useRefCombinado — une una ref interna (`RefObject`) con la `ref` opcional que recibe un
 * componente de función en Preact 11 (reenvío nativo sin `forwardRef` ni `innerRef`).
 * Respeta tanto `RefObject` como `RefCallback`, incluida la función de limpieza de Preact 11.
 */
import type { Ref, RefObject } from 'preact';
import { useCallback } from 'preact/hooks';

export function useRefCombinado<T>(
  local: RefObject<T | null>,
  externa: Ref<T> | undefined,
): (el: T | null) => void | (() => void) {
  return useCallback(
    (el: T | null): void | (() => void) => {
      local.current = el;
      if (!externa) return;
      if (typeof externa === 'function') {
        const limpiar = externa(el);
        if (typeof limpiar === 'function') {
          return () => {
            local.current = null;
            limpiar();
          };
        }
        return;
      }
      externa.current = el;
    },
    [local, externa],
  );
}
