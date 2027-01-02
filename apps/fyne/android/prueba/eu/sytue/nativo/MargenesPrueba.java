// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

public final class MargenesPrueba {
    private static void exigir(boolean ok, String caso) {
        if (!ok) {
            throw new AssertionError(caso);
        }
    }

    public static void main(String[] args) {
        Margenes m = new Margenes();
        m.incluir(0, 60, 0, 30);
        m.incluir(6, 48, 12, 24);
        m.esquina(true, true, 48, 48, 48);
        m.esquina(false, false, 36, 36, 36);
        exigir(m.izquierda == 6 && m.arriba == 60 && m.derecha == 12 && m.abajo == 30,
                "barras, cámara y cascada ya salvan las curvas");
        m.incluir(0, 0, 0, 720);
        exigir(m.abajo == 720, "el teclado no se suma a la navegación");

        m = new Margenes();
        m.esquina(false, true, 100, 100, 100);
        exigir(m.arriba == 30 && m.derecha == 30 && m.abajo == 0 && m.izquierda == 0,
                "sólo los dos bordes de la esquina afectada");
        m.esquina(true, false, 12, 100, 100);
        exigir(m.izquierda == 0 && m.abajo == 1, "centro desplazado de una ventana dividida");

        for (int radio = 1; radio <= 180; radio++) {
            for (int barra = 0; barra <= radio; barra++) {
                m = new Margenes();
                m.incluir(0, barra, 0, 0);
                m.esquina(true, true, radio, radio, radio);
                int dx = radio - m.izquierda, dy = radio - m.arriba;
                exigir(dx * dx + dy * dy <= radio * radio, "el vértice cae fuera del arco");
                exigir(m.arriba >= barra && m.izquierda <= Math.ceil(radio * (1 - Math.sqrt(0.5))),
                        "se pierde espacio útil");
                m.esquina(true, true, radio, radio, radio);
                exigir(dx == radio - m.izquierda && dy == radio - m.arriba, "margen acumulativo");
            }
        }
    }
}
