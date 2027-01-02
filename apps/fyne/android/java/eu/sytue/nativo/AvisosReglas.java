// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

/** Lo que se decide en AvisosSistema sin Android, para probarlo en la JVM (AvisosReglasPrueba). */
final class AvisosReglas {
    static final int ARMAR = 0;
    static final int AVISAR_YA = 1;
    static final int SOLTAR = 2;

    /** Un recordatorio de hace más de un día ya no recuerda nada. */
    static final long UN_DIA = 24L * 60 * 60 * 1000;

    private AvisosReglas() {}

    /** Qué hacer con un aviso programado para {@code cuando} al volver a encender el teléfono. */
    static int alArrancar(long cuando, long ahora) {
        if (cuando > ahora) {
            return ARMAR;
        }
        return ahora - cuando < UN_DIA ? AVISAR_YA : SOLTAR;
    }

    /** Si ya no hace falta recordar que un aviso salió en {@code puesto}. */
    static boolean olvidar(long puesto, long ahora) {
        // Uno «del futuro» es de antes de retrasar el reloj: también se suelta.
        return ahora - puesto >= UN_DIA || puesto > ahora + UN_DIA;
    }
}
