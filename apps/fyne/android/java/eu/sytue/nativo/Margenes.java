// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

/** Distancias físicas desde cada borde de la ventana hasta el rectángulo utilizable. */
final class Margenes {
    int izquierda, arriba, derecha, abajo;

    void incluir(int izq, int sup, int der, int inf) {
        izquierda = Math.max(izquierda, izq);
        arriba = Math.max(arriba, sup);
        derecha = Math.max(derecha, der);
        abajo = Math.max(abajo, inf);
    }

    // Centro medido DESDE la esquina en cuestión. En ventana dividida no tiene
    // por qué estar a un radio de los dos bordes. Si una barra ya salva la
    // curva, no estrechar las listas ni desplazar el menú un solo píxel.
    void esquina(boolean izq, boolean superior, int x, int y, int radio) {
        int dx = x - (izq ? izquierda : derecha);
        int dy = y - (superior ? arriba : abajo);
        if (dx <= 0 || dy <= 0 || radio <= 0) {
            return;
        }
        double rr = (double) radio * radio;
        if ((double) dx * dx + (double) dy * dy <= rr) {
            return;
        }
        // El vértice sobre la diagonal reparte el recorte entre ambos ejes.
        // Si uno ya está más adentro, basta acercar el otro hasta el arco.
        int diagonal = (int) Math.sqrt(rr / 2);
        int horizontal = x - (dy <= diagonal ? (int) Math.sqrt(rr - (double) dy * dy) : diagonal);
        int vertical = y - (dx <= diagonal ? (int) Math.sqrt(rr - (double) dx * dx) : diagonal);
        incluir(izq ? horizontal : 0, superior ? vertical : 0,
                izq ? 0 : horizontal, superior ? 0 : vertical);
    }
}
