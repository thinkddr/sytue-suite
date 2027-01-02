// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

/** Las reglas de los avisos programados (la corre empaquetar.sh en la JVM). */
public final class AvisosReglasPrueba {
    private AvisosReglasPrueba() {}

    public static void main(String[] args) {
        long ahora = 1_800_000_000_000L;
        long hora = 60L * 60 * 1000;
        igual("mañana", AvisosReglas.ARMAR, AvisosReglas.alArrancar(ahora + 24 * hora, ahora));
        igual("sonó con el teléfono apagado", AvisosReglas.AVISAR_YA, AvisosReglas.alArrancar(ahora - 2 * hora, ahora));
        igual("justo ahora", AvisosReglas.AVISAR_YA, AvisosReglas.alArrancar(ahora, ahora));
        igual("de la semana pasada", AvisosReglas.SOLTAR, AvisosReglas.alArrancar(ahora - 7 * 24 * hora, ahora));
        igual("puesto hace una hora", 0, AvisosReglas.olvidar(ahora - hora, ahora) ? 1 : 0);
        igual("puesto hace dos días", 1, AvisosReglas.olvidar(ahora - 48 * hora, ahora) ? 1 : 0);
        igual("puesto con el reloj adelantado", 1, AvisosReglas.olvidar(ahora + 48 * hora, ahora) ? 1 : 0);
        System.out.println("AvisosReglas: bien");
    }

    private static void igual(String que, int quiero, int tengo) {
        if (quiero != tengo) {
            throw new AssertionError(que + ": quiero " + quiero + " y sale " + tengo);
        }
    }
}
