// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import android.app.Activity;
import android.app.AlarmManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.graphics.drawable.Icon;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import android.util.AtomicFile;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * Los avisos del sistema en Android (apps/nucleo/sistema/escritorio, escritorio_android.go):
 * ponerlos, quitarlos y dejarlos programados para que salgan con la app cerrada. Qué se
 * avisa, con qué texto y con qué botones lo decide Go; aquí solo se ejecuta.
 *
 * <p>Cada aviso tiene una clave estable y va por ella ({@code notify(tag, …)}): ponerlo otra
 * vez lo sustituye sin volver a sonar, y se puede quitar aunque lo pusiera otro proceso.
 *
 * <p>Los programados van con AlarmManager y se apuntan en la carpeta que Android NO copia a
 * la nube ({@code getNoBackupFilesDir}): su título puede ser el de un evento. Las alarmas se
 * pierden al reiniciar el teléfono y al actualizar la app; con BOOT_COMPLETED y
 * MY_PACKAGE_REPLACED se vuelven a poner. «Posponer» también lo hace esta clase, sin Go.
 */
public final class AvisosSistema extends BroadcastReceiver {
    private static final String AVISAR = "eu.sytue.nativo.AVISAR";
    private static final String BOTON = "eu.sytue.nativo.BOTON";
    private static final String POSPONER = "eu.sytue.nativo.POSPONER";
    private static final String FICHERO = "sytue-avisos.json";
    /** Todos llevan el mismo número: los distingue su clave, que va de etiqueta. */
    private static final int NUMERO = 0x5348;
    private static final Object CERROJO = new Object();

    /**
     * La entrada de Go para un botón (avisos_android.go): hace lo que dice el enlace si el
     * aviso lo puso ESTE proceso. Sin Go cargado, UnsatisfiedLinkError.
     */
    static native boolean boton(String enlace);

    // --- Lo que llama Go ------------------------------------------------------------------

    /**
     * Crea los canales y, desde Android 13, pide el permiso. Son dos caminos al mismo
     * diálogo: con objetivo 32 o menos el sistema pregunta solo al crear el primer canal (y
     * por eso se crean aquí y no con el primer aviso, que se perdería); con 33 o más, solo si
     * se pide. Si se negó dos veces, Android ya no vuelve a preguntar.
     */
    public static void preparar(Context ctx, String canales) throws JSONException {
        JSONArray lista = new JSONArray(canales);
        for (int i = 0; i < lista.length(); i++) {
            canal(ctx, lista.getJSONObject(i));
        }
        String permiso = "android.permission.POST_NOTIFICATIONS";
        if (Build.VERSION.SDK_INT >= 33 && ctx instanceof Activity && ctx.checkSelfPermission(permiso) != 0) {
            // La sesión puede haberse abierto en una goroutine de trabajo.
            Activity actividad = (Activity) ctx;
            actividad.runOnUiThread(() -> {
                if (!actividad.isFinishing() && !actividad.isDestroyed() && actividad.checkSelfPermission(permiso) != 0) {
                    actividad.requestPermissions(new String[] {permiso}, 7413);
                }
            });
        }
    }

    /** Pone el aviso ya. */
    public static void poner(Context ctx, String aviso) throws JSONException {
        mostrar(ctx, new JSONObject(aviso));
    }

    /** Quita de la bandeja los avisos de esas claves (una lista JSON), estén o no. */
    public static void retirar(Context ctx, String claves) throws JSONException {
        NotificationManager m = ctx.getSystemService(NotificationManager.class);
        JSONArray lista = new JSONArray(claves);
        for (int i = 0; i < lista.length(); i++) {
            m.cancel(lista.getString(i), NUMERO);
        }
    }

    /** Deja el aviso para {@code cuando} (milisegundos). Con la misma clave, sustituye. */
    public static void programar(Context ctx, String aviso, long cuando) throws JSONException, IOException {
        JSONObject a = new JSONObject(aviso).put("cuando", cuando);
        String clave = a.getString("clave");
        synchronized (CERROJO) {
            JSONObject guardado = leer(ctx);
            guardado.getJSONObject("programados").put(clave, a);
            guardar(ctx, guardado);
        }
        armar(ctx, a);
    }

    /** Quita los programados de esas claves (una lista JSON). Los que ya salieron se quedan. */
    public static void desprogramar(Context ctx, String claves) throws JSONException, IOException {
        JSONArray lista = new JSONArray(claves);
        AlarmManager m = ctx.getSystemService(AlarmManager.class);
        synchronized (CERROJO) {
            JSONObject guardado = leer(ctx);
            for (int i = 0; i < lista.length(); i++) {
                guardado.getJSONObject("programados").remove(lista.getString(i));
                m.cancel(alarma(ctx, lista.getString(i)));
            }
            guardar(ctx, guardado);
        }
    }

    /** Si la persona deja que esta app avise. */
    public static boolean permitidos(Context ctx) {
        return ctx.getSystemService(NotificationManager.class).areNotificationsEnabled();
    }

    /** Abre los ajustes de avisos de esta app. */
    public static void abrirAjustes(Context ctx) {
        Intent i;
        if (Build.VERSION.SDK_INT >= 26) {
            i = new Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS)
                    .putExtra(Settings.EXTRA_APP_PACKAGE, ctx.getPackageName());
        } else {
            i = new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", ctx.getPackageName(), null));
        }
        ctx.startActivity(i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
    }

    // --- Lo que llama Android --------------------------------------------------------------

    @Override
    public void onReceive(Context ctx, Intent i) {
        String accion = i.getAction() == null ? "" : i.getAction();
        try {
            switch (accion) {
                case AVISAR:
                    vencido(ctx, i.getData().getSchemeSpecificPart());
                    break;
                case BOTON:
                    pulsado(ctx, new JSONObject(i.getStringExtra("aviso")), i.getDataString());
                    break;
                case POSPONER:
                    JSONObject a = new JSONObject(i.getStringExtra("aviso"));
                    retirar(ctx, new JSONArray().put(a.getString("clave")).toString());
                    programar(ctx, a.toString(), System.currentTimeMillis() + a.getLong("minutos") * 60000L);
                    break;
                case Intent.ACTION_BOOT_COMPLETED:
                case Intent.ACTION_MY_PACKAGE_REPLACED:
                    rearmar(ctx);
                    break;
                default:
            }
        } catch (JSONException | IOException | RuntimeException fallo) {
            // Un aviso ilegible no puede tumbar la app; sin el texto, que es de la persona.
            android.util.Log.w("SytueAvisos", "aviso no atendido: " + fallo.getClass().getSimpleName());
        }
    }

    private static void vencido(Context ctx, String clave) throws JSONException, IOException {
        JSONObject a;
        synchronized (CERROJO) {
            JSONObject guardado = leer(ctx);
            a = (JSONObject) guardado.getJSONObject("programados").remove(clave);
            if (a == null) {
                return; // se quitó mientras la alarma estaba en camino
            }
            guardado.getJSONObject("puestos").put(clave, System.currentTimeMillis());
            guardar(ctx, guardado);
        }
        mostrar(ctx, a);
    }

    // Un botón que no abre la app. Lo hace Go si el proceso que puso el aviso sigue vivo; si
    // no, desde aquí no se puede abrir la app (Android 12 lo prohíbe), y se dejan el aviso y
    // su toque, sin botones que no harían nada.
    private static void pulsado(Context ctx, JSONObject a, String enlace) throws JSONException {
        boolean hecho;
        try {
            hecho = boton(enlace);
        } catch (UnsatisfiedLinkError sinGo) {
            hecho = false;
        }
        if (hecho) {
            retirar(ctx, new JSONArray().put(a.getString("clave")).toString());
            return;
        }
        a.remove("botones");
        mostrar(ctx, a);
    }

    private static void rearmar(Context ctx) throws JSONException, IOException {
        long ahora = System.currentTimeMillis();
        List<JSONObject> futuros = new ArrayList<>();
        List<String> vencidos = new ArrayList<>();
        synchronized (CERROJO) {
            JSONObject guardado = leer(ctx);
            JSONObject programados = guardado.getJSONObject("programados");
            List<String> viejos = new ArrayList<>();
            for (Iterator<String> claves = programados.keys(); claves.hasNext();) {
                String clave = claves.next();
                switch (AvisosReglas.alArrancar(programados.getJSONObject(clave).getLong("cuando"), ahora)) {
                    case AvisosReglas.ARMAR:
                        futuros.add(programados.getJSONObject(clave));
                        break;
                    case AvisosReglas.AVISAR_YA:
                        vencidos.add(clave);
                        break;
                    default:
                        viejos.add(clave);
                }
            }
            for (String clave : viejos) {
                programados.remove(clave);
            }
            guardar(ctx, guardado);
        }
        for (JSONObject a : futuros) {
            armar(ctx, a);
        }
        for (String clave : vencidos) { // sonó con el teléfono apagado
            vencido(ctx, clave);
        }
    }

    // --- Por dentro ------------------------------------------------------------------------

    /**
     * Si el aviso de esa clave está programado aquí, o salió hace menos de un día. Con los
     * avisos de esta app negados, no: que lo ponga quien pregunta.
     */
    static boolean tiene(Context ctx, String clave) {
        if (!permitidos(ctx)) {
            return false;
        }
        synchronized (CERROJO) {
            try {
                JSONObject guardado = leer(ctx);
                return guardado.getJSONObject("programados").has(clave) || guardado.getJSONObject("puestos").has(clave);
            } catch (JSONException ilegible) {
                return false;
            }
        }
    }

    /**
     * Quita TODOS los programados: se ha salido de la cuenta en otra app (AvisosPuestos). Borra
     * también la lista que lleva Go (sesion/recordatorios.go), que si no los daría por puestos
     * al volver a entrar.
     */
    static void vaciar(Context ctx) {
        AlarmManager m = ctx.getSystemService(AlarmManager.class);
        synchronized (CERROJO) {
            try {
                JSONObject guardado = leer(ctx);
                for (Iterator<String> claves = guardado.getJSONObject("programados").keys(); claves.hasNext();) {
                    m.cancel(alarma(ctx, claves.next()));
                }
                guardado.put("programados", new JSONObject());
                guardar(ctx, guardado);
            } catch (IOException | JSONException fallo) {
                throw new IllegalStateException("Scheduled notifications not cleared", fallo);
            }
        }
        File[] listas = new File(ctx.getFilesDir(), ".config/sytue").listFiles();
        for (int i = 0; listas != null && i < listas.length; i++) {
            if (listas[i].getName().startsWith("recordatorios-")) {
                listas[i].delete();
            }
        }
    }

    private static PendingIntent alarma(Context ctx, String clave) {
        Intent i = new Intent(ctx, AvisosSistema.class).setAction(AVISAR).setData(Uri.fromParts("sytue-aviso", clave, null));
        return PendingIntent.getBroadcast(ctx, 0, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    // Exacta solo si Go lo pide (un evento a su hora) y Android la concede; la otra la puede
    // retrasar unos minutos con el teléfono en reposo, que a una nota le da igual.
    private static void armar(Context ctx, JSONObject a) throws JSONException {
        AlarmManager m = ctx.getSystemService(AlarmManager.class);
        PendingIntent pi = alarma(ctx, a.getString("clave"));
        long cuando = a.getLong("cuando");
        if (a.optBoolean("exacto") && (Build.VERSION.SDK_INT < 31 || m.canScheduleExactAlarms())) {
            m.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, cuando, pi);
        } else {
            m.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, cuando, pi);
        }
    }

    private static String canal(Context ctx, JSONObject c) throws JSONException {
        String id = c.getString("canal");
        if (Build.VERSION.SDK_INT >= 26) {
            // Crearlo otra vez solo le cambia el nombre: lo que la persona eligió se respeta.
            NotificationChannel nuevo = new NotificationChannel(id, c.getString("nombre"), c.optBoolean("alta")
                    ? NotificationManager.IMPORTANCE_HIGH : NotificationManager.IMPORTANCE_DEFAULT);
            nuevo.setLockscreenVisibility(Notification.VISIBILITY_PRIVATE);
            ctx.getSystemService(NotificationManager.class).createNotificationChannel(nuevo);
        }
        return id;
    }

    @SuppressWarnings("deprecation") // Notification.Builder(Context), el único antes de Android 8
    private static Notification.Builder base(Context ctx, JSONObject a) throws JSONException {
        String canal = canal(ctx, a);
        Notification.Builder b;
        if (Build.VERSION.SDK_INT >= 26) {
            b = new Notification.Builder(ctx, canal);
        } else {
            b = new Notification.Builder(ctx).setDefaults(Notification.DEFAULT_ALL)
                    .setPriority(a.optBoolean("alta") ? Notification.PRIORITY_HIGH : Notification.PRIORITY_DEFAULT);
        }
        return b.setSmallIcon(ctx.getApplicationInfo().icon).setShowWhen(true)
                .setWhen(a.optLong("cuando", System.currentTimeMillis()));
    }

    private static void mostrar(Context ctx, JSONObject a) throws JSONException {
        String clave = a.getString("clave");
        String cuerpo = a.optString("cuerpo");
        Notification.Builder b = base(ctx, a).setContentTitle(a.getString("titulo")).setContentText(cuerpo)
                .setStyle(new Notification.BigTextStyle().bigText(cuerpo)).setAutoCancel(true).setOnlyAlertOnce(true)
                // En la pantalla bloqueada, a quien esconde el contenido se le enseña solo de
                // qué app es.
                .setVisibility(Notification.VISIBILITY_PRIVATE)
                .setPublicVersion(base(ctx, a).setContentTitle(a.getString("nombre")).build());
        if (a.optBoolean("alta")) {
            b.setCategory(Notification.CATEGORY_REMINDER);
        }
        String enlace = a.optString("enlace");
        if (!enlace.isEmpty()) {
            b.setContentIntent(abrir(ctx, enlace));
        }
        JSONArray botones = a.optJSONArray("botones");
        for (int i = 0; botones != null && i < botones.length(); i++) {
            JSONObject boton = botones.getJSONObject(i);
            PendingIntent pi = boton.optBoolean("abre") ? abrir(ctx, boton.getString("enlace"))
                    : suceso(ctx, BOTON, Uri.parse(boton.getString("enlace")), a);
            b.addAction(accion(boton.getString("titulo"), pi));
        }
        if (a.optInt("minutos") > 0) {
            b.addAction(accion(a.getString("posponer"), suceso(ctx, POSPONER, Uri.fromParts("sytue-aviso", clave, null), a)));
        }
        ctx.getSystemService(NotificationManager.class).notify(clave, NUMERO, b.build());
    }

    private static PendingIntent abrir(Context ctx, String enlace) {
        Intent i = new Intent(Intent.ACTION_VIEW, Uri.parse(enlace)).setPackage(ctx.getPackageName());
        return PendingIntent.getActivity(ctx, 0, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    private static PendingIntent suceso(Context ctx, String accion, Uri datos, JSONObject a) {
        Intent i = new Intent(ctx, AvisosSistema.class).setAction(accion).setData(datos).putExtra("aviso", a.toString());
        return PendingIntent.getBroadcast(ctx, 0, i, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    // Con el teléfono bloqueado se pide desbloquear: archivar o posponer por otra persona no
    // puede valer con coger su teléfono de la mesa.
    private static Notification.Action accion(String titulo, PendingIntent pi) {
        Notification.Action.Builder b = new Notification.Action.Builder((Icon) null, titulo, pi);
        if (Build.VERSION.SDK_INT >= 31) {
            b.setAuthenticationRequired(true);
        }
        return b.build();
    }

    private static AtomicFile fichero(Context ctx) {
        return new AtomicFile(new File(ctx.getNoBackupFilesDir(), FICHERO));
    }

    private static JSONObject leer(Context ctx) throws JSONException {
        JSONObject g;
        try {
            g = new JSONObject(new String(fichero(ctx).readFully(), StandardCharsets.UTF_8));
        } catch (IOException | JSONException vacioORoto) {
            g = new JSONObject();
        }
        if (g.optJSONObject("programados") == null) {
            g.put("programados", new JSONObject());
        }
        if (g.optJSONObject("puestos") == null) {
            g.put("puestos", new JSONObject());
        }
        return g;
    }

    private static void guardar(Context ctx, JSONObject g) throws IOException, JSONException {
        long ahora = System.currentTimeMillis();
        JSONObject puestos = g.getJSONObject("puestos");
        for (Iterator<String> claves = puestos.keys(); claves.hasNext();) {
            if (AvisosReglas.olvidar(puestos.getLong(claves.next()), ahora)) {
                claves.remove();
            }
        }
        AtomicFile f = fichero(ctx);
        FileOutputStream s = f.startWrite();
        try {
            s.write(g.toString().getBytes(StandardCharsets.UTF_8));
            f.finishWrite(s);
        } catch (IOException fallo) {
            f.failWrite(s);
            throw fallo;
        }
    }
}
