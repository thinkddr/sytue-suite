/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */

/**
 * Abre el calendario del sistema de un `<input type="date">`. `showPicker` es lo que lo
 * despliega desde un botón; donde no está, el foco en el campo deja escribirla.
 */
export function abrirSelectorDeDia(campo: HTMLInputElement | null): void {
  if (!campo) return;
  try {
    if (typeof campo.showPicker === 'function') {
      campo.showPicker();
      return;
    }
  } catch {
    // Sin gesto del usuario o en un marco ajeno: se cae al foco.
  }
  campo.focus();
}
