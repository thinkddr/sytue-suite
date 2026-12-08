/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuándo lo que contesta Sytue ID se arregla volviendo a entrar.
 *
 * Cambiar con qué se entra en la cuenta pide haberse identificado hace poco, y cada
 * cosa lo dice con su código: `passkey_reauth` al añadir o quitar una passkey,
 * `mfa_reauth` al activar el segundo factor o sacar códigos de recuperación. Para
 * la interfaz son lo mismo: no es «no se ha podido», es «vuelve a entrar» con un
 * botón (`VolverAEntrar`). Repetir la acción sin entrar otra vez daría lo mismo.
 */
import { leerCodigo } from './accesoCuenta.js';

const PIDEN_VOLVER_A_ENTRAR: ReadonlySet<string> = new Set(['passkey_reauth', 'mfa_reauth']);

/**
 * Si Sytue ID ha rechazado la petición porque la identificación es vieja (403 con
 * uno de los códigos de arriba). Lee una copia: quien llama puede seguir leyendo el
 * cuerpo para enseñar otro motivo.
 */
export async function pideVolverAEntrar(res: Response): Promise<boolean> {
  return res.status === 403 && PIDEN_VOLVER_A_ENTRAR.has(await leerCodigo(res.clone()));
}
