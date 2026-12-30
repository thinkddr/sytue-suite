// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.content.pm.ProviderInfo;
import android.database.Cursor;
import android.net.Uri;
import android.os.Bundle;

/**
 * Lo que las demás apps de la suite pueden hacer con los recordatorios que Calendar y Notepads
 * dejan programados en el teléfono (AvisosSistema):
 *
 * <ul>
 *   <li>{@code tiene}: el Hub, que avisa por toda la suite, pregunta si ese ya lo ponen ellas,
 *       para que no suene dos veces. Contesta sí o no a una clave que es un resumen SHA-256
 *       (del evento, su inicio y su hora de aviso): no sale de aquí ningún dato, ni una lista.
 *       Y solo contesta a Sytue Hub con su certificado, como RelevoWidgets.
 *   <li>{@code quitar}: se ha salido de la cuenta en otra app, y con esta cerrada nadie más los
 *       quitaría. Lo puede pedir cualquiera de la suite con su certificado, que son las que
 *       comparten la sesión; no lleva ni devuelve nada.
 * </ul>
 */
public final class AvisosPuestos extends ContentProvider {
    static final String SUFIJO = ".sytue.avisos";
    static final String METODO = "tiene";
    static final String QUITAR = "quitar";

    @Override
    public boolean onCreate() {
        return true;
    }

    @Override
    public Bundle call(String metodo, String clave, Bundle extras) {
        Context ctx = getContext();
        if (QUITAR.equals(metodo) && clave == null && (extras == null || extras.isEmpty())) {
            SesionAndroid.llamante(ctx, getCallingPackage()); // lanza si no es de la suite
            AvisosSistema.vaciar(ctx);
            return null;
        }
        if (!METODO.equals(metodo) || clave == null || clave.length() > 64 || (extras != null && !extras.isEmpty())) {
            throw new SecurityException("Unsupported notification query");
        }
        if (!RefrescoReglas.llamanteValido(SesionAndroid.llamante(ctx, getCallingPackage()), ctx.getPackageName())) {
            throw new SecurityException("Only Sytue One asks for scheduled notifications");
        }
        Bundle b = new Bundle();
        b.putBoolean(METODO, AvisosSistema.tiene(ctx, clave));
        return b;
    }

    /** Lo llama Go en el Hub: si la app {@code paquete} ya avisa ella de {@code clave}. */
    public static boolean tiene(Context ctx, String paquete, String clave) {
        Bundle r = llamar(ctx, paquete, METODO, clave);
        return r != null && r.getBoolean(METODO);
    }

    /** Lo llama Go al salir de la cuenta: que la app {@code paquete} quite los suyos. */
    public static boolean quitar(Context ctx, String paquete) {
        return llamar(ctx, paquete, QUITAR, null) != null;
    }

    // La respuesta de la otra app (vacía si no dice nada), o null si no se le ha podido pedir.
    private static Bundle llamar(Context ctx, String paquete, String metodo, String clave) {
        if (!RefrescoReglas.destinoValido(paquete, ctx.getPackageName(), SesionFirmas.PAQUETES.keySet())) {
            return null;
        }
        String autoridad = paquete + SUFIJO;
        try {
            ProviderInfo proveedor = ctx.getPackageManager().resolveContentProvider(autoridad, 0);
            if (proveedor == null || !paquete.equals(proveedor.packageName)
                    || !AvisosPuestos.class.getName().equals(proveedor.name)) {
                return null;
            }
            SesionConfianza.Instalada destino = SesionAndroid.instalada(ctx, paquete);
            if (destino == null || !SesionConfianza.permite(paquete, destino.firmantes)) {
                return null;
            }
            Bundle r = ctx.getContentResolver().call(Uri.parse("content://" + autoridad), metodo, clave, null);
            return r != null ? r : new Bundle();
        } catch (RuntimeException fallo) { // no instalada, proceso muerto, rechazo
            return null;
        }
    }

    @Override
    public Cursor query(Uri u, String[] p, String s, String[] a, String o) {
        throw new SecurityException("No data here");
    }

    @Override
    public String getType(Uri u) {
        return null;
    }

    @Override
    public Uri insert(Uri u, ContentValues v) {
        throw new SecurityException("No data here");
    }

    @Override
    public int delete(Uri u, String s, String[] a) {
        throw new SecurityException("No data here");
    }

    @Override
    public int update(Uri u, ContentValues v, String s, String[] a) {
        throw new SecurityException("No data here");
    }
}
