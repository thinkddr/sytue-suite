// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import android.graphics.Insets;
import android.graphics.Point;
import android.graphics.Rect;
import android.os.Build;
import android.view.DisplayCutout;
import android.view.RoundedCorner;
import android.view.View;
import android.view.WindowInsets;

/** La misma geometría para el lienzo de GoNativeActivity y la reserva del menú. */
public final class AreaSegura {
    private AreaSegura() {}

    @SuppressWarnings("deprecation")
    public static Rect margenes(View vista, WindowInsets insets) {
        Margenes m = new Margenes();
        if (Build.VERSION.SDK_INT >= 30) {
            Insets barras = insets.getInsetsIgnoringVisibility(WindowInsets.Type.systemBars()
                    | WindowInsets.Type.displayCutout() | WindowInsets.Type.mandatorySystemGestures());
            m.incluir(barras.left, barras.top, barras.right, barras.bottom);
            DisplayCutout corte = insets.getDisplayCutout();
            if (corte != null) {
                Insets curva = corte.getWaterfallInsets();
                m.incluir(curva.left, curva.top, curva.right, curva.bottom);
            }
        } else {
            m.incluir(insets.getStableInsetLeft(), insets.getStableInsetTop(),
                    insets.getStableInsetRight(), insets.getStableInsetBottom());
            if (Build.VERSION.SDK_INT >= 28) {
                DisplayCutout corte = insets.getDisplayCutout();
                if (corte != null) {
                    m.incluir(corte.getSafeInsetLeft(), corte.getSafeInsetTop(),
                            corte.getSafeInsetRight(), corte.getSafeInsetBottom());
                }
            }
            if (Build.VERSION.SDK_INT >= 29) {
                Insets gestos = insets.getMandatorySystemGestureInsets();
                m.incluir(gestos.left, gestos.top, gestos.right, gestos.bottom);
            }
        }
        if (Build.VERSION.SDK_INT >= 31 && vista.getWidth() > 0 && vista.getHeight() > 0) {
            esquina(m, vista, insets, RoundedCorner.POSITION_TOP_LEFT, true, true);
            esquina(m, vista, insets, RoundedCorner.POSITION_TOP_RIGHT, false, true);
            esquina(m, vista, insets, RoundedCorner.POSITION_BOTTOM_LEFT, true, false);
            esquina(m, vista, insets, RoundedCorner.POSITION_BOTTOM_RIGHT, false, false);
        }
        // Conservar lo que ya descontaba la actividad (incluido el teclado
        // cuando el sistema lo comunica). No sumarlo a la barra de gestos.
        m.incluir(insets.getSystemWindowInsetLeft(), insets.getSystemWindowInsetTop(),
                insets.getSystemWindowInsetRight(), insets.getSystemWindowInsetBottom());
        return new Rect(m.izquierda, m.arriba, m.derecha, m.abajo);
    }

    private static void esquina(Margenes m, View vista, WindowInsets insets,
            int posicion, boolean izq, boolean superior) {
        RoundedCorner esquina = insets.getRoundedCorner(posicion);
        if (esquina == null) {
            return;
        }
        Point centro = esquina.getCenter();
        m.esquina(izq, superior, izq ? centro.x : vista.getWidth() - centro.x,
                superior ? centro.y : vista.getHeight() - centro.y, esquina.getRadius());
    }
}
