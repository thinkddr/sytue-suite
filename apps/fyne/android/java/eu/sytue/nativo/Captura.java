// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import android.Manifest;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.net.Uri;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.os.ParcelFileDescriptor;
import android.provider.MediaStore;
import android.provider.OpenableColumns;
import java.io.File;
import java.io.FileNotFoundException;
import java.io.IOException;
import java.util.Locale;
import java.util.UUID;
import java.util.concurrent.LinkedBlockingQueue;
import java.util.concurrent.TimeUnit;

/**
 * La cámara directa de «Escanear» (el `capture="environment"` de la web): la app de
 * cámara del sistema guarda la foto en la caché PRIVADA de esta app a través de este
 * proveedor, y no en la galería del teléfono, que en muchos se copia sola a la nube de
 * otro. {@link #fotografiar} ESPERA a que la cámara cierre el fichero, como Certificados:
 * Go la llama desde un hilo suyo y nada llama a Go desde aquí.
 */
public final class Captura extends ContentProvider {
    private static final String PREFIJO = "sytue-captura-";
    private static final LinkedBlockingQueue<String> ESCRITAS = new LinkedBlockingQueue<>();

    /**
     * Abre la cámara para que deje la foto en `nombre` (que empieza por el prefijo) y
     * espera: devuelve la ruta de la foto, o "" si no hay cámara o no se hizo. Que no se
     * hizo se sabe porque la app vuelve a tener el foco tres segundos sin foto: Android
     * no avisa de otra forma a una NativeActivity, que no ve `onActivityResult`.
     */
    private static final int PETICION_CAMARA = 7418;

    private static boolean declaraPermisoCamara(Context ctx) {
        try {
            PackageInfo info = ctx.getPackageManager().getPackageInfo(
                    ctx.getPackageName(), PackageManager.GET_PERMISSIONS);
            if (info.requestedPermissions != null) {
                for (String p : info.requestedPermissions) {
                    if (Manifest.permission.CAMERA.equals(p)) {
                        return true;
                    }
                }
            }
        } catch (Exception ignored) {
        }
        return false;
    }

    private static boolean asegurarPermisoCamaraSiDeclarado(Context ctx) throws InterruptedException {
        if (Build.VERSION.SDK_INT < 23 || !declaraPermisoCamara(ctx)) {
            return true;
        }
        if (ctx.checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) {
            return true;
        }
        if (!(ctx instanceof Activity)) {
            return false;
        }
        final Activity a = (Activity) ctx;
        a.runOnUiThread(new Runnable() {
            @Override
            public void run() {
                a.requestPermissions(new String[] { Manifest.permission.CAMERA }, PETICION_CAMARA);
            }
        });
        boolean fuera = false;
        int dentro = 0;
        for (int n = 0; n < 240; n++) { // hasta 2 minutos esperando el diálogo de permiso
            Thread.sleep(500);
            if (ctx.checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) {
                return true;
            }
            if (!a.hasWindowFocus()) {
                fuera = true;
                dentro = 0;
            } else if (fuera && ++dentro >= 3) {
                return false;
            }
        }
        return ctx.checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED;
    }

    public static String fotografiar(Context ctx, String nombre) throws InterruptedException {
        ESCRITAS.clear();
        // Si la app declara CAMERA (p. ej. Sytue One con Cast + CertiPDF), Android lanza
        // SecurityException en ACTION_IMAGE_CAPTURE si no se concede CAMERA en tiempo de ejecución.
        if (!asegurarPermisoCamaraSiDeclarado(ctx)) {
            return "";
        }
        Uri uri = new Uri.Builder()
                .scheme("content")
                .authority(ctx.getPackageName() + ".sytue.captura")
                .appendPath(nombre)
                .build();
        Intent i = new Intent(MediaStore.ACTION_IMAGE_CAPTURE)
                .putExtra(MediaStore.EXTRA_OUTPUT, uri)
                .addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION | Intent.FLAG_GRANT_READ_URI_PERMISSION);
        i.setClipData(ClipData.newRawUri("", uri));
        if (!(ctx instanceof Activity)) {
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        }
        try {
            ctx.startActivity(i);
        } catch (ActivityNotFoundException | SecurityException e) {
            return "";
        }
        Activity a = ctx instanceof Activity ? (Activity) ctx : null;
        boolean fuera = false;
        int dentro = 0;
        for (int n = 0; n < 1200; n++) { // medio segundo cada vuelta: diez minutos
            String ruta = ESCRITAS.poll(500, TimeUnit.MILLISECONDS);
            if (ruta != null) {
                return ruta;
            }
            if (a == null) {
                continue;
            }
            if (!a.hasWindowFocus()) {
                fuera = true;
                dentro = 0;
            } else if (fuera && ++dentro >= 6) {
                return "";
            }
        }
        return "";
    }

    private static final java.util.concurrent.ConcurrentHashMap<String, File> COMPARTIDOS = new java.util.concurrent.ConcurrentHashMap<>();

    private static String mimeDeNombre(String nom) {
        if (nom != null) {
            int idx = nom.lastIndexOf('.');
            if (idx >= 0 && idx + 1 < nom.length()) {
                String ext = nom.substring(idx + 1).toLowerCase(Locale.ROOT);
                String t = android.webkit.MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext);
                if (t != null && !t.isEmpty()) {
                    return t;
                }
            }
        }
        return "application/octet-stream";
    }

    private static Uri registrarCompartido(Context ctx, String prefijo, File f) {
        String id = prefijo + "-" + UUID.randomUUID().toString();
        COMPARTIDOS.put(id, f);
        return new Uri.Builder()
                .scheme("content")
                .authority(ctx.getPackageName() + ".sytue.captura")
                .appendPath(id)
                .build();
    }

    /**
     * Comparte un fichero local con otras aplicaciones (Intent.ACTION_VIEW o ACTION_SEND).
     * Si soloVer es true, abre el visor asociado. Si es false, abre la hoja de compartir.
     */
    public static void compartir(Context ctx, String ruta, boolean soloVer) {
        File f = new File(ruta);
        if (!f.exists()) {
            return;
        }
        Uri uri = registrarCompartido(ctx, "share", f);
        String mime = mimeDeNombre(f.getName());
        Intent intent;
        if (soloVer) {
            intent = new Intent(Intent.ACTION_VIEW)
                    .setDataAndType(uri, mime)
                    .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        } else {
            intent = new Intent(Intent.ACTION_SEND)
                    .setType(mime)
                    .putExtra(Intent.EXTRA_STREAM, uri)
                    .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            intent.setClipData(ClipData.newRawUri(f.getName(), uri));
        }
        if (!(ctx instanceof Activity)) {
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        }
        Intent chooser = Intent.createChooser(intent, null);
        if (!(ctx instanceof Activity)) {
            chooser.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        }
        try {
            ctx.startActivity(chooser);
        } catch (Exception ignored) {
        }
    }

    /**
     * Copia una imagen local al portapapeles del sistema como URI con permisos de lectura.
     */
    public static void copiarImagen(Context ctx, String ruta) {
        File f = new File(ruta);
        if (!f.exists()) {
            return;
        }
        Uri uri = registrarCompartido(ctx, "clip", f);
        android.content.ClipboardManager cm = (android.content.ClipboardManager) ctx.getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm != null) {
            ClipData cd = ClipData.newUri(ctx.getContentResolver(), "Imagen", uri);
            cm.setPrimaryClip(cd);
        }
    }

    @Override
    public ParcelFileDescriptor openFile(Uri uri, String modo) throws FileNotFoundException {
        String nombre = uri.getLastPathSegment();
        if (nombre == null || nombre.contains("/") || nombre.contains("..")) {
            throw new FileNotFoundException(String.valueOf(uri));
        }
        File compartido = COMPARTIDOS.get(nombre);
        if (compartido != null && compartido.exists()) {
            return ParcelFileDescriptor.open(compartido, ParcelFileDescriptor.MODE_READ_ONLY);
        }
        // Solo los ficheros que ha pedido `fotografiar`: el proveedor no sirve nada más.
        if (!nombre.startsWith(PREFIJO)) {
            throw new FileNotFoundException(String.valueOf(uri));
        }
        final File f = new File(getContext().getCacheDir(), nombre);
        try {
            return ParcelFileDescriptor.open(f, ParcelFileDescriptor.parseMode(modo),
                    new Handler(Looper.getMainLooper()), new ParcelFileDescriptor.OnCloseListener() {
                        @Override
                        public void onClose(IOException e) {
                            if (e == null && f.length() > 0) {
                                ESCRITAS.offer(f.getAbsolutePath());
                            }
                        }
                    });
        } catch (IOException e) {
            throw new FileNotFoundException(e.getMessage());
        }
    }

    @Override
    public boolean onCreate() {
        return true;
    }

    @Override
    public String getType(Uri uri) {
        String nombre = uri.getLastPathSegment();
        if (nombre != null) {
            File f = COMPARTIDOS.get(nombre);
            if (f != null) {
                return mimeDeNombre(f.getName());
            }
            int idx = nombre.lastIndexOf('.');
            if (idx >= 0) {
                String ext = nombre.substring(idx + 1).toLowerCase(Locale.ROOT);
                String t = android.webkit.MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext);
                if (t != null) {
                    return t;
                }
            }
        }
        return "image/jpeg";
    }

    @Override
    public Cursor query(Uri uri, String[] projection, String s, String[] a, String o) {
        String nombre = uri.getLastPathSegment();
        if (nombre == null || nombre.contains("/") || nombre.contains("..")) {
            return null;
        }
        File f = COMPARTIDOS.get(nombre);
        if (f == null && nombre.startsWith(PREFIJO) && getContext() != null) {
            f = new File(getContext().getCacheDir(), nombre);
        }
        if (f == null || !f.exists()) {
            return null;
        }
        String[] cols = (projection != null && projection.length > 0)
                ? projection
                : new String[] { OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE };
        Object[] vals = new Object[cols.length];
        for (int i = 0; i < cols.length; i++) {
            if (OpenableColumns.DISPLAY_NAME.equals(cols[i])) {
                vals[i] = f.getName();
            } else if (OpenableColumns.SIZE.equals(cols[i])) {
                vals[i] = f.length();
            }
        }
        MatrixCursor cursor = new MatrixCursor(cols, 1);
        cursor.addRow(vals);
        return cursor;
    }

    @Override
    public Uri insert(Uri uri, ContentValues v) {
        return null;
    }

    @Override
    public int delete(Uri uri, String s, String[] a) {
        return 0;
    }

    @Override
    public int update(Uri uri, ContentValues v, String s, String[] a) {
        return 0;
    }
}
