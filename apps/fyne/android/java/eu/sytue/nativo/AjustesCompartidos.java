// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.ProviderInfo;
import android.database.Cursor;
import android.net.Uri;
import android.os.Binder;
import android.os.Bundle;
import android.os.ParcelFileDescriptor;
import java.io.File;
import java.io.FileNotFoundException;
import java.io.IOException;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.TreeSet;

/**
 * Los ajustes de Sytue Office compartidos entre sus apps en Android (perfil, IA, cuentas y
 * sus secretos): en iOS viven una vez en el App Group; aquí cada app guarda una copia y, al
 * abrirse, se trae de las demás lo más nuevo (apps/nucleo/local/espacio/compartir.go, que
 * llama a los métodos estáticos de abajo). Este proveedor sirve la copia de ESTA app,
 * aunque su Go no esté cargado: el estado (`call`) y cada fichero (`openFile`, en solo
 * lectura, por descriptor: sin el límite de una transacción de Binder).
 *
 * Seguridad. Lo declara empaquetar.sh exportado y protegido con
 * `eu.sytue.office.permission.AJUSTES`, de `protectionLevel="signature"`, que el sistema
 * solo concede a apps firmadas con la misma clave que la que define el permiso. Pero
 * `ContentProvider.call` NO aplica ese permiso (solo `query`, `openFile`…): por eso aquí se
 * comprueba en las dos entradas el llamante —el paquete que da el framework, el UID de
 * Binder y TODOS los paquetes de ese UID— y que su firma es la de esta app
 * (AjustesReglas.llamanteValido). En la otra dirección, antes de pedirle nada a otra app se
 * comprueba que su proveedor es este, de ese paquete, con el permiso de firma y con la misma
 * clave (AjustesReglas.destinoValido): los secretos no salen hacia una app que haya cogido
 * la autoridad de otra. Nada se escribe fuera del almacenamiento privado: el estado viaja
 * en el Bundle y el fichero, por un descriptor abierto aquí.
 *
 * Por qué el permiso es de firma y no como RelevoWidgets (exportado sin permiso): aquel
 * pasa una señal sin datos entre quince apps con quince certificados de Play; este pasa
 * secretos, y solo debe poder entre apps de la misma clave. Por eso las quince apps de
 * Sytue Office se firman en Play con la misma clave de firma de apps (lo que tiene que
 * hacer el dueño, SYTUE-OFFICE.md); con claves distintas, la segunda en instalarse
 * chocaría con el permiso (INSTALL_FAILED_DUPLICATE_PERMISSION).
 */
public final class AjustesCompartidos extends ContentProvider {
    static final String METODO = "estado";
    static final String CLAVE = "estado";

    @Override
    public boolean onCreate() {
        return true;
    }

    @Override
    public Bundle call(String metodo, String argumento, Bundle extras) {
        if (!METODO.equals(metodo) || argumento != null || (extras != null && !extras.isEmpty())) {
            throw new SecurityException("Llamada a los ajustes compartidos no admitida");
        }
        Context ctx = getContext();
        exigirLlamante(ctx, getCallingPackage());
        try {
            Bundle salida = new Bundle();
            salida.putString(CLAVE, AjustesReglas.estado(raiz(ctx), System.currentTimeMillis()));
            return salida;
        } catch (IOException fallo) {
            throw new IllegalStateException("Ajustes no disponibles: " + fallo.getMessage());
        }
    }

    @Override
    public ParcelFileDescriptor openFile(Uri uri, String modo) throws FileNotFoundException {
        if (!"r".equals(modo)) {
            throw new SecurityException("Los ajustes compartidos son de solo lectura");
        }
        Context ctx = getContext();
        exigirLlamante(ctx, getCallingPackage());
        List<String> segmentos = uri.getPathSegments();
        String ruta = uri.getQueryParameter("r");
        if (segmentos.size() != 1 || !"f".equals(segmentos.get(0)) || ruta == null) {
            throw new FileNotFoundException("No es un ajuste compartido");
        }
        try {
            return ParcelFileDescriptor.open(AjustesReglas.fichero(raiz(ctx), ruta), ParcelFileDescriptor.MODE_READ_ONLY);
        } catch (FileNotFoundException falta) {
            throw falta;
        } catch (IOException fallo) {
            throw new FileNotFoundException("No es un ajuste compartido");
        }
    }

    // La raíz de la app en Fyne (`app.Storage().RootURI()`), que en Android es
    // `<FILESDIR>/fyne` sin el ID de la app (preferences_android.go del fork: el
    // almacenamiento ya es suyo), y FILESDIR es getFilesDir() (android.c). Go comprueba que
    // es la misma que usa (método `carpeta`): si el fork la cambiara, no se compartiría nada.
    private static File raiz(Context ctx) {
        return new File(ctx.getFilesDir(), "fyne");
    }

    private static Set<String> firmantes(Context ctx, String paquete) {
        SesionConfianza.Instalada app = SesionAndroid.instalada(ctx, paquete);
        return app == null ? Collections.<String>emptySet() : app.firmantes;
    }

    private static void exigirLlamante(Context ctx, String nombre) {
        String propio = ctx.getPackageName();
        String[] delUid = ctx.getPackageManager().getPackagesForUid(Binder.getCallingUid());
        // Sin paquete del framework, uno solo para el UID es igual de inequívoco.
        if (nombre == null && delUid != null && delUid.length == 1) {
            nombre = delUid[0];
        }
        Map<String, Set<String>> firmas = new HashMap<>();
        firmas.put(propio, firmantes(ctx, propio));
        if (delUid != null) {
            for (String paquete : delUid) {
                firmas.put(paquete, firmantes(ctx, paquete));
            }
        }
        if (!AjustesReglas.llamanteValido(nombre, propio, delUid, firmas)) {
            throw new SecurityException("Llamante de los ajustes compartidos no fiable");
        }
    }

    private static boolean destino(Context ctx, String paquete) {
        if (!AjustesReglas.paqueteValido(paquete)) {
            return false;
        }
        ProviderInfo proveedor = ctx.getPackageManager().resolveContentProvider(paquete + AjustesReglas.SUFIJO, 0);
        if (proveedor == null) {
            return false;
        }
        String propio = ctx.getPackageName();
        return AjustesReglas.destinoValido(paquete, propio, proveedor.packageName, proveedor.name,
                proveedor.readPermission, proveedor.exported, firmantes(ctx, paquete), firmantes(ctx, propio));
    }

    // --- Lo que llama Go (espacio/compartir_android.go) ---------------------------------

    /** La carpeta de ajustes que sirve este proveedor: Go la compara con la suya. */
    public static String carpeta(Context ctx) {
        return new File(raiz(ctx), AjustesReglas.CARPETA).getAbsolutePath();
    }

    /**
     * Las otras apps de la edición instaladas cuyo proveedor es este y que están firmadas
     * con la misma clave, una por línea. Ve las quince por los `<queries>` del manifiesto.
     */
    @SuppressWarnings("deprecation") // getInstalledPackages(int): la de PackageInfoFlags es de la API 33
    public static String pares(Context ctx) {
        if (!AjustesReglas.paqueteValido(ctx.getPackageName())) {
            return "";
        }
        TreeSet<String> candidatos = new TreeSet<>();
        for (PackageInfo info : ctx.getPackageManager().getInstalledPackages(0)) {
            if (AjustesReglas.paqueteValido(info.packageName) && !info.packageName.equals(ctx.getPackageName())) {
                candidatos.add(info.packageName);
            }
        }
        StringBuilder salida = new StringBuilder();
        for (String paquete : candidatos) {
            if (destino(ctx, paquete)) {
                salida.append(paquete).append('\n');
            }
        }
        return salida.toString();
    }

    /** El estado de otra app (AjustesReglas.estado), si es de fiar. */
    public static String estado(Context ctx, String paquete) {
        if (!destino(ctx, paquete)) {
            throw new SecurityException("Proveedor de ajustes compartidos no fiable");
        }
        Bundle salida = ctx.getContentResolver().call(
                Uri.parse("content://" + paquete + AjustesReglas.SUFIJO), METODO, null, null);
        String estado = salida == null ? null : salida.getString(CLAVE);
        if (estado == null) {
            throw new IllegalStateException("Sin estado de los ajustes");
        }
        return estado;
    }

    /** Un fichero de los ajustes de otra app, abierto en solo lectura; Go se queda el descriptor. */
    public static int abrir(Context ctx, String paquete, String ruta) throws FileNotFoundException {
        if (!AjustesReglas.rutaValida(ruta) || !destino(ctx, paquete)) {
            throw new SecurityException("Proveedor de ajustes compartidos no fiable");
        }
        Uri uri = new Uri.Builder().scheme("content").authority(paquete + AjustesReglas.SUFIJO)
                .appendPath("f").appendQueryParameter("r", ruta).build();
        ParcelFileDescriptor descriptor = ctx.getContentResolver().openFileDescriptor(uri, "r");
        if (descriptor == null) {
            throw new FileNotFoundException("No es un ajuste compartido");
        }
        return descriptor.detachFd();
    }

    @Override
    public Cursor query(Uri u, String[] p, String s, String[] a, String o) {
        throw new SecurityException("Los ajustes compartidos no son una tabla");
    }

    @Override
    public String getType(Uri u) {
        return null;
    }

    @Override
    public Uri insert(Uri u, ContentValues v) {
        throw new SecurityException("Los ajustes compartidos son de solo lectura");
    }

    @Override
    public int delete(Uri u, String s, String[] a) {
        throw new SecurityException("Los ajustes compartidos son de solo lectura");
    }

    @Override
    public int update(Uri u, ContentValues v, String s, String[] a) {
        throw new SecurityException("Los ajustes compartidos son de solo lectura");
    }
}
