// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import android.app.AlarmManager;
import android.app.KeyguardManager;
import android.app.PendingIntent;
import android.appwidget.AppWidgetManager;
import android.appwidget.AppWidgetProvider;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.res.Configuration;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.RectF;
import android.graphics.Typeface;
import android.graphics.drawable.Icon;
import android.icu.text.PluralRules;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.text.Layout;
import android.text.StaticLayout;
import android.text.TextPaint;
import android.text.TextUtils;
import android.text.format.DateUtils;
import android.util.DisplayMetrics;
import android.util.TypedValue;
import android.view.View;
import android.widget.RemoteViews;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.text.DateFormat;
import java.text.DateFormatSymbols;
import java.text.NumberFormat;
import java.text.SimpleDateFormat;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Calendar;
import java.util.Collections;
import java.util.Date;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Iterator;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import java.util.TimeZone;
import java.util.regex.Pattern;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;
import org.json.JSONTokener;

/** Widget visual del lanzador: renderiza cuadrícula mensual y tarjetas saneadas sin abrir llavero ni red. */
public final class Widgets extends AppWidgetProvider {
    private static final Set<String> REQUIRED_SNAPSHOT_KEYS = keys("version", "product", "generation",
            "updated_at", "expires_at", "active", "counters");
    private static final Set<String> ALLOWED_SNAPSHOT_KEYS = keys("version", "product", "generation",
            "updated_at", "expires_at", "active", "counters", "items", "calendar", "calendar_next",
            "app_only");
    private static final Set<String> COUNTER_KEYS = keys("kind", "value");
    private static final Set<String> ALLOWED_ITEM_KEYS = keys("title", "subtitle", "badge", "color",
            "start_at", "end_at", "all_day", "unread", "done", "route", "ref", "action");
    private static final Set<String> REQUIRED_CALENDAR_KEYS = keys("year", "month");
    private static final Set<String> ALLOWED_CALENDAR_KEYS = keys("year", "month", "busy_days", "day_colors");
    /** Los píxeles de las imágenes de un widget que pasan por Binder como mapas de bits. */
    private static final int MAX_BITMAP_PIXELS = 135_000;
    /** Y los de las que van en PNG (mostrarImagen), que ocupan mucho menos: el grande, nítido. */
    private static final int MAX_PNG_PIXELS = 400_000;
    /**
     * El repintado programado (AlarmManager RTC). El receptor no se exporta: solo esta app
     * puede mandarlo, y no lleva nada más que la acción.
     */
    private static final String REPINTAR = "eu.sytue.nativo.widgets.REPINTAR";
    /**
     * La casilla de una tarea (ADR 0096). Como REPINTAR, solo la mandan los PendingIntent de
     * este widget: el receptor no se exporta.
     */
    private static final String ACCION = "eu.sytue.nativo.widgets.ACCION";
    /** Con el dispositivo bloqueado no se pinta: se vuelve a intentar a los 5 min. */
    private static final long REINTENTO_BLOQUEADO = 5 * 60;

    @Override
    public void onUpdate(Context ctx, AppWidgetManager manager, int[] ignored) {
        // Un broadcast de otra app no puede elegir los IDs de widgets que actualizamos.
        actualizar(ctx);
        // Con un widget puesto, su refresco en segundo plano (RefrescoWidgets) está
        // encolado: también tras reiniciar el teléfono, que es cuando Android vuelve a
        // llamar aquí, y tras una actualización que cambie su modo.
        RefrescoWidgets.programar(ctx);
    }

    @Override
    public void onReceive(Context ctx, Intent intent) {
        if (intent != null && (REPINTAR.equals(intent.getAction())
                || WidgetSnapshot.cambiaLoPintado(intent.getAction()))) {
            actualizar(ctx);
            return;
        }
        if (intent != null && ACCION.equals(intent.getAction())) {
            pedirAccion(ctx, intent.getStringExtra("ref"), intent.getStringExtra("action"));
            return;
        }
        super.onReceive(ctx, intent);
    }

    @Override
    public void onDisabled(Context ctx) {
        cancelarRepintado(ctx);
        RefrescoWidgets.cancelar(ctx);
    }

    /** Los widgets de esta app que hay puestos. */
    static int[] ids(Context ctx) {
        return AppWidgetManager.getInstance(ctx).getAppWidgetIds(new ComponentName(ctx, Widgets.class));
    }

    /**
     * El catálogo del widget de esta APK (assets/sytue-widget.json, de tools/android-widgets)
     * si es el suyo y está bien formado; si no, null y no se pinta ni se refresca nada.
     */
    static JSONObject configuracion(Context ctx) {
        try {
            JSONObject config;
            try (InputStream in = ctx.getAssets().open("sytue-widget.json")) {
                config = object(read(in, 256 * 1024));
            }
            String pkg = ctx.getPackageName();
            String product = config.getString("product");
            String scheme = config.getString("scheme");
            if (config.getInt("version") != 1 || !pkg.equals(config.getString("id"))
                    || !pkg.matches("eu\\.sytue\\.[a-z][a-z0-9]*")
                    || !scheme.equals("sytue-" + product) || !product.matches("[a-z][a-z0-9]*")) {
                return null;
            }
            return config;
        } catch (IOException | JSONException roto) {
            return null;
        }
    }

    private static void cancelarRepintado(Context ctx) {
        AlarmManager alarmas = ctx.getSystemService(AlarmManager.class);
        if (alarmas != null) {
            alarmas.cancel(repintado(ctx));
        }
    }

    private static PendingIntent repintado(Context ctx) {
        Intent intent = new Intent(REPINTAR).setClass(ctx, Widgets.class);
        return PendingIntent.getBroadcast(ctx, 0, intent, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
    }

    /**
     * Pide repintar en `cuando` (segundos) sin despertar el dispositivo ni pedir permiso:
     * RTC inexacto, que llega en cuanto el teléfono está despierto. Es lo que hace que el
     * widget quite un evento que ya terminó, cambie de día a medianoche y se oculte al
     * caducar aunque la app no publique. Sustituye a la alarma anterior.
     */
    private static void programar(Context ctx, long cuando) {
        AlarmManager alarmas = ctx.getSystemService(AlarmManager.class);
        if (alarmas != null) {
            alarmas.set(AlarmManager.RTC, cuando * 1000L, repintado(ctx));
        }
    }

    /** El widget sin datos: sin contadores, sin insignia, sin imagen y sin rótulo. */
    private static void enBlanco(Context ctx, AppWidgetManager manager, int id) {
        int layout = resource(ctx, "layout", "sytue_widget");
        int countsId = resource(ctx, "id", "sytue_widget_counts");
        int badgeId = resource(ctx, "id", "sytue_widget_badge");
        int visualId = resource(ctx, "id", "sytue_widget_visual");
        int updatedId = resource(ctx, "id", "sytue_widget_updated");
        RemoteViews blank = new RemoteViews(ctx.getPackageName(), layout);
        blank.setViewVisibility(countsId, View.GONE);
        if (badgeId != 0) {
            blank.setTextViewText(badgeId, "");
            blank.setViewVisibility(badgeId, View.GONE);
        }
        if (visualId != 0) {
            blank.setImageViewBitmap(visualId, null);
            blank.setViewVisibility(visualId, View.GONE);
        }
        apagarCuerpo(ctx, blank);
        if (updatedId != 0) {
            blank.setTextViewText(updatedId, "");
            blank.setViewVisibility(updatedId, View.GONE);
        }
        manager.updateAppWidget(id, blank);
    }

    /**
     * «Actualizado: 14:05», o «Actualizado: jue 23:10» si no es de hoy. Hora ABSOLUTA, y no
     * «hace 20 min»: la vista se queda con el texto con que se pintó, y con el teléfono
     * bloqueado no se repinta (WidgetSnapshot.pintado) ni nada garantiza hacerlo al
     * desbloquear, así que una antigüedad relativa mentiría. Por lo mismo se enseña
     * siempre que hay datos, no solo cuando ya son rancios.
     */
    private static String rotuloActualizado(Context ctx, WidgetSnapshot snapshot, JSONObject labels)
            throws JSONException {
        long cuando = snapshot.updatedAt * 1000L;
        int formato = DateUtils.FORMAT_SHOW_TIME;
        if (!DateUtils.isToday(cuando)) {
            formato |= DateUtils.FORMAT_SHOW_WEEKDAY | DateUtils.FORMAT_ABBREV_WEEKDAY;
        }
        return labels.getString("updated_at").replace("{time}", DateUtils.formatDateTime(ctx, cuando, formato));
    }

    @Override
    public void onAppWidgetOptionsChanged(Context ctx, AppWidgetManager manager, int id, Bundle options) {
        actualizar(ctx);
    }

    /** La llama Go tras escribir/borrar el snapshot, con el cerrojo ya liberado. */
    public static void actualizar(Context ctx) {
        AppWidgetManager manager = AppWidgetManager.getInstance(ctx);
        int[] ids = ids(ctx);
        if (ids.length == 0) {
            cancelarRepintado(ctx);
            return;
        }
        long now = System.currentTimeMillis() / 1000L;
        KeyguardManager pantalla = ctx.getSystemService(KeyguardManager.class);
        boolean bloqueado = pantalla == null || pantalla.isDeviceLocked();
        if (bloqueado) {
            // Ni se lee ni se repinta la pantalla de inicio (no se ve); la de bloqueo, en
            // blanco. Y se vuelve a intentar: al desbloquear nadie avisa.
            for (int id : ids) {
                Bundle opts = manager.getAppWidgetOptions(id);
                int categoria = opts != null ? opts.getInt(AppWidgetManager.OPTION_APPWIDGET_HOST_CATEGORY, 1) : 1;
                if (WidgetSnapshot.pintado(true, categoria) == WidgetSnapshot.Pintado.EN_BLANCO) {
                    enBlanco(ctx, manager, id);
                }
            }
            programar(ctx, now + REINTENTO_BLOQUEADO);
            return;
        }
        try {
            JSONObject config = configuracion(ctx);
            if (config == null) {
                return;
            }
            String pkg = ctx.getPackageName();
            String product = config.getString("product");
            String scheme = config.getString("scheme");
            Configuration sysCfg = ctx.getResources().getConfiguration();
            Locale locale = sysCfg.getLocales().get(0);
            boolean night = (sysCfg.uiMode & Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES;
            JSONObject translations = config.getJSONObject("locales");
            JSONObject labels = translations.optJSONObject(locale.getLanguage());
            if (labels == null) {
                labels = translations.getJSONObject("en");
            }
            TimeZone zona = TimeZone.getDefault();
            WidgetSnapshot snapshot = load(ctx, product);
            if (snapshot != null) {
                // Lo ya pedido desde el widget sale hecho hasta que la app publique.
                snapshot = snapshot.conVigentes(now, zona).conPendientes(pedidas(ctx, snapshot.generation));
            }
            String actualizado = snapshot != null ? rotuloActualizado(ctx, snapshot, labels) : "";
            // Un dato rancio del repositorio privado: solo se relee con la app abierta.
            if (snapshot != null && snapshot.pideAbrir(now)) {
                actualizado += " · " + labels.getString("open_to_update");
            }
            DisplayMetrics metrics = ctx.getResources().getDisplayMetrics();
            // La hora como la tiene el teléfono (12 o 24 h), y el mismo «ahora» para todo.
            Textos textos = new Textos(labels, locale, android.text.format.DateFormat.getTimeFormat(ctx),
                    new Date(now * 1000L), ctx.getResources().getConfiguration().fontScale);
            long repintar = WidgetSnapshot.proximoRepintado(snapshot, now, zona);
            List<String> superficies = new ArrayList<>();

            for (int id : ids) {
                Bundle opts = manager.getAppWidgetOptions(id);
                // En vertical, un widget mide el ancho mínimo por el alto máximo, y en horizontal
                // al revés. Con los dos mínimos, un 4x2 de un teléfono salía medio vacío.
                int minW = opts != null ? opts.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH, 250) : 250;
                int minH = opts != null ? opts.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_HEIGHT, 120) : 120;
                int maxW = Math.max(minW, opts != null ? opts.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_WIDTH, 0) : 0);
                int maxH = Math.max(minH, opts != null ? opts.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT, 0) : 0);
                RemoteViews vertical = vista(ctx, id, config, snapshot, textos, actualizado, night, minW, maxH);
                RemoteViews views = vertical;
                RemoteViews horizontal = vertical;
                // Dos tamaños son el doble de imágenes: solo donde van en PNG (mostrarImagen).
                if (Build.VERSION.SDK_INT >= 31 && (maxW != minW || maxH != minH)) {
                    horizontal = vista(ctx, id, config, snapshot, textos, actualizado, night, maxW, minH);
                    views = new RemoteViews(horizontal, vertical);
                }

                // El lienzo que la app pintó con Fyne (ADR 0096) solo en vertical, que es el
                // tamaño para el que se pidió: en horizontal sus zonas no caerían en su sitio.
                // Colocarlas desde RemoteViews existe desde Android 12.
                int ancho = opts != null ? opts.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH, 0) : 0;
                int alto = opts != null ? opts.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT, 0) : 0;
                if (Build.VERSION.SDK_INT >= 31 && ancho >= 110 && ancho <= 1200 && alto >= 90 && alto <= 1200) {
                    superficies.add(String.format(Locale.ROOT,
                            "{\"family\":\"android%d\",\"width\":%d,\"height\":%d,\"scale\":%.2f}",
                            id, ancho, alto, escala((float) ancho * alto, metrics.density, false)));
                    Lienzo lienzo = snapshot == null ? null
                            : leerLienzo(ctx, snapshot, id, ancho, alto, night, config.getJSONArray("actions"), now);
                    if (lienzo != null) {
                        repintar = Math.min(repintar, lienzo.validoHasta);
                        views = new RemoteViews(horizontal, vistaDelLienzo(ctx, lienzo, snapshot, scheme, id, actualizado,
                                brandColor(product, night)));
                    }
                }
                manager.updateAppWidget(id, views);
            }
            pedirSuperficies(ctx, superficies);
            programar(ctx, repintar);
        } catch (JSONException | RuntimeException ignored) {
            // Datos ausentes/corruptos nunca se convierten en datos de otra cuenta.
            // Borrar la vista anterior evita conservar números o píxeles si el fichero deja de ser legible.
            for (int id : ids) {
                enBlanco(ctx, manager, id);
            }
        }
    }

    /** La vista de un widget en una orientación, de `anchoDp` por `altoDp`: cabecera, cuerpo y pie. */
    private static RemoteViews vista(Context ctx, int id, JSONObject config, WidgetSnapshot snapshot, Textos t,
            String actualizado, boolean night, int anchoDp, int altoDp) throws JSONException {
        int ancho = clamp(anchoDp, 110, 520);
        int alto = clamp(altoDp, 90, 520);
        String product = config.getString("product");
        String scheme = config.getString("scheme");
        JSONObject labels = t.labels;
        Locale locale = t.locale;
        // En Calendar, tocar fuera de un evento abre hoy (C6); en los demás, la app.
        String abrir = "calendar".equals(product) ? destinoDeHoy(scheme, t) : scheme + ":/";
        RemoteViews views = new RemoteViews(ctx.getPackageName(), resource(ctx, "layout", "sytue_widget"));
        // Estrecho: sin sitio para la acción al lado de «Abrir».
        boolean estrecho = ancho < 195;

        int appIcon = ctx.getApplicationInfo().icon;
        int iconViewId = resource(ctx, "id", "sytue_widget_icon");
        if (iconViewId != 0 && appIcon != 0) {
            views.setImageViewResource(iconViewId, appIcon);
            views.setViewVisibility(iconViewId, View.VISIBLE);
        }

        int titleId = resource(ctx, "id", "sytue_widget_title");
        String titulo = config.getString("name");
        // H6: en One, del mediano para arriba y con datos, el saludo en vez del
        // nombre; proximoRepintado lo cambia en cada franja.
        if ("one".equals(product) && !estrecho && snapshot != null) {
            String saludo = saludo(t, TimeZone.getDefault());
            if (!saludo.isEmpty()) {
                titulo = saludo;
            }
        }
        views.setTextViewText(titleId, titulo);
        int updatedId = resource(ctx, "id", "sytue_widget_updated");
        if (updatedId != 0) {
            views.setTextViewText(updatedId, actualizado);
            views.setViewVisibility(updatedId, actualizado.isEmpty() ? View.GONE : View.VISIBLE);
        }
        // La raíz es @android:id/background: desde Android 12 el lanzador recorta con ella
        // las esquinas y la usa de origen al abrir la app.
        clickDestination(ctx, views, android.R.id.background, abrir, id, 0);

        // La insignia de la cabecera: lo sin leer o lo pendiente y, para TalkBack, de qué es.
        int badgeId = resource(ctx, "id", "sytue_widget_badge");
        // K7: en Cast, con directos, la cabecera dice cuántos («● 2») en rojo.
        int directos = "cast".equals(product) ? directos(snapshot) : 0;
        WidgetSnapshot.Counter cuenta = snapshot == null ? null : snapshot.insignia();
        String badgeText = cuenta == null ? "" : NumberFormat.getIntegerInstance(locale).format(cuenta.value);
        String badgeLeido = cuenta == null ? "" : rotuloContador(cuenta, labels, locale);
        if (directos > 0) {
            badgeText = "● " + NumberFormat.getIntegerInstance(locale).format(directos);
            badgeLeido = NumberFormat.getIntegerInstance(locale).format(directos) + " " + t.rotulo("live");
        }
        if (badgeId != 0) {
            if (!badgeText.isEmpty()) {
                views.setTextViewText(badgeId, badgeText);
                views.setContentDescription(badgeId, badgeLeido);
                if (directos > 0) {
                    views.setTextColor(badgeId, ROJO);
                } else {
                    colorDeMarca(views, badgeId, product, night);
                }
                views.setViewVisibility(badgeId, View.VISIBLE);
            } else {
                views.setTextViewText(badgeId, "");
                views.setViewVisibility(badgeId, View.GONE);
            }
        }

        // El pie: fuera del Calendar pequeño, para dar todo el alto a los eventos, y de uno
        // tan bajo (un teléfono en horizontal) que con él no quedan dos filas.
        int actionsRowId = resource(ctx, "id", "sytue_widget_actions");
        float letra = t.letra;
        boolean conFecha = !actualizado.isEmpty();
        boolean pie = !("calendar".equals(product) && estrecho && alto < 260)
                && WidgetSnapshot.cabeElPie(alto, conFecha, letra);
        if (actionsRowId != 0) {
            views.setViewVisibility(actionsRowId, pie ? View.VISIBLE : View.GONE);
        }

        action(ctx, views, "sytue_widget_open", labels.getString("open"), abrir, id, 0);
        colorDeMarca(views, resource(ctx, "id", "sytue_widget_open"), product, night);
        views.setViewVisibility(resource(ctx, "id", "sytue_widget_extra"), View.GONE);
        if (!estrecho) {
            JSONArray actions = config.getJSONArray("actions");
            for (int n = 0; n < actions.length(); n++) {
                String act = actions.getString(n);
                // Las únicas escrituras son formularios existentes que la persona debe confirmar.
                if (WidgetSnapshot.accionPermitida(product, act)) {
                    views.setViewVisibility(resource(ctx, "id", "sytue_widget_extra"), View.VISIBLE);
                    colorDeMarca(views, resource(ctx, "id", "sytue_widget_extra"), product, night);
                    action(ctx, views, "sytue_widget_extra", labels.getString(act),
                            scheme + ":/?action=" + act, id, 2);
                }
            }
        }

        pintarCuerpo(ctx, views, id, product, scheme, snapshot, t, night, Math.max(96, ancho - 24),
                WidgetSnapshot.altoDelCuerpo(alto, conFecha, pie, letra),
                ctx.getResources().getDisplayMetrics().density);
        return views;
    }

    /** El primer código de clic de las filas de debajo y el de las de al lado. */
    private static final int CLIC_FILA = 3;
    private static final int CLIC_LADO = 8;
    /** El rojo de lo urgente: el directo de Cast (K1, K2, K7) y «FIRMAR» de CertiPDF. */
    private static final int ROJO = Color.parseColor("#DC2626");
    /** El rosa del corazón de una foto favorita (P3). */
    private static final int CORAZON = Color.parseColor("#E11D48");
    /** El tinte (≈15 %) de la tarjeta de un evento de día completo (C7). */
    private static final int TINTE_DIA_COMPLETO = 38;
    /** El día pasado de la rejilla, atenuado (≈45 %, C1). */
    private static final int ALFA_PASADO = 115;
    /** La duración de un vídeo de Cast en la insignia: «m:ss» o «h:mm:ss» (K6). */
    private static final Pattern DURACION = Pattern.compile("[0-9]+:[0-9]{2}(:[0-9]{2})?");
    /** Los rótulos del saludo de One en el orden de WidgetSnapshot.FRANJAS_DEL_SALUDO (H6). */
    private static final String[] SALUDOS = {"greeting_morning", "greeting_afternoon", "greeting_evening"};

    /**
     * Lo que las filas necesitan para escribir: los rótulos del idioma, el idioma, la hora
     * como la tiene el teléfono (12 o 24 h) y el instante del pintado, el mismo para todas
     * las filas (y el que usó conVigentes).
     */
    private static final class Textos {
        final JSONObject labels;
        final Locale locale;
        final DateFormat hora;
        final Date now;
        final float letra;

        Textos(JSONObject labels, Locale locale, DateFormat hora, Date now, float letra) {
            this.letra = letra;
            this.labels = labels;
            this.locale = locale;
            this.hora = hora;
            this.now = now;
        }

        /** Un rótulo del widget («now», «live»…), o "" si el catálogo no lo trae: no se pinta. */
        String rotulo(String clave) {
            return labels.optString(clave, "");
        }

        long ahora() {
            return now.getTime() / 1000L;
        }
    }

    /** Todo el cuerpo apagado y sin imágenes: lo que no se enciende no enseña nada viejo. */
    private static void apagarCuerpo(Context ctx, RemoteViews views) {
        for (String nombre : new String[] {"sytue_widget_body", "sytue_widget_side"}) {
            int id = resource(ctx, "id", nombre);
            if (id != 0) {
                views.setViewVisibility(id, View.GONE);
            }
        }
        List<String> imagenes = new ArrayList<>(Arrays.asList("sytue_widget_visual", "sytue_widget_strip"));
        for (int i = 0; i < WidgetSnapshot.FILAS; i++) {
            imagenes.add("sytue_widget_row" + i);
            int casilla = resource(ctx, "id", "sytue_widget_check" + i);
            if (casilla != 0) {
                views.setViewVisibility(casilla, View.GONE);
            }
        }
        for (int i = 0; i < WidgetSnapshot.FILAS_AL_LADO; i++) {
            imagenes.add("sytue_widget_side" + i);
        }
        for (String nombre : imagenes) {
            int id = resource(ctx, "id", nombre);
            if (id != 0) {
                views.setImageViewBitmap(id, null);
                views.setViewVisibility(id, View.GONE);
            }
        }
    }

    /**
     * El cuerpo del widget. Con filas (formato 3), cada fila es SU imagen con SU enlace al
     * elemento (`sytue-<producto>:` + ruta; sin ruta, la app): las de un producto debajo de
     * su barra de almacenamiento; las de Calendar solas en el pequeño, al lado de la rejilla
     * en el mediano y debajo en el grande. Sin filas, una sola imagen (la rejilla con los
     * contadores, o los contadores) y, sin nada que dibujar, el texto: los contadores o la
     * descripción de la app, con «Abrir» debajo.
     */
    private static void pintarCuerpo(Context ctx, RemoteViews views, int widget, String product, String scheme,
            WidgetSnapshot snapshot, Textos t, boolean night,
            int dpW, int dpH, float density) throws JSONException {
        apagarCuerpo(ctx, views);
        int bodyId = resource(ctx, "id", "sytue_widget_body");
        int visualId = resource(ctx, "id", "sytue_widget_visual");
        int countsId = resource(ctx, "id", "sytue_widget_counts");
        boolean calendario = "calendar".equals(product);
        List<WidgetSnapshot.Item> items = snapshot != null ? snapshot.items : Collections.<WidgetSnapshot.Item>emptyList();
        // H7: en One sin nada en la agenda, una fila que lo dice antes de la actividad.
        WidgetSnapshot.Item aviso = avisoSinAgenda(product, snapshot, t);
        if (aviso != null) {
            List<WidgetSnapshot.Item> conAviso = new ArrayList<>(items.size() + 1);
            conAviso.add(aviso);
            conAviso.addAll(items);
            items = conAviso;
        }
        boolean hayContadores = snapshot != null && !snapshot.counters.isEmpty();
        if (bodyId == 0 || visualId == 0 || (!calendario && items.isEmpty() && !hayContadores)) {
            String texto = counters(snapshot, t.labels, t.locale);
            if (texto.isEmpty()) {
                texto = t.labels.optString("description", "");
            }
            views.setTextViewText(countsId, texto);
            views.setViewVisibility(countsId, texto.isEmpty() ? View.GONE : View.VISIBLE);
            return;
        }
        views.setTextViewText(countsId, "");
        views.setViewVisibility(countsId, View.GONE);
        views.setViewVisibility(bodyId, View.VISIBLE);
        // C6: en Calendar, la rejilla abre el día de hoy; en los demás, la app.
        String destinoVisual = calendario ? destinoDeHoy(scheme, t) : scheme + ":/";
        if (items.isEmpty()) {
            mostrarImagen(views, visualId, night, resumenLeido(product, snapshot, t),
                    oscuro -> renderVisualBitmap(product, snapshot, t, oscuro, dpW, dpH, density));
            clickDestination(ctx, views, "sytue_widget_visual", destinoVisual, widget, 0);
            return;
        }
        Long almacen = calendario ? null : findStoragePercent(snapshot);
        WidgetSnapshot.Reparto reparto = WidgetSnapshot.repartir(calendario, almacen != null, items.size(), dpW, dpH);
        boolean alLado = reparto.alLado;
        int altoFila = reparto.altoFila;
        int altoRejilla = reparto.altoRejilla;
        int anchoFila = alLado ? Math.max(80, (dpW - 8) / 2) : dpW;
        // Un solo presupuesto de píxeles para todas las imágenes, como con una sola.
        float area = reparto.filas * (float) anchoFila * altoFila;
        if (alLado || reparto.debajo) {
            area += anchoFila * (float) altoRejilla;
        }
        if (reparto.barra) {
            area += dpW * (float) WidgetSnapshot.ALTO_BARRA;
        }
        float s = escala(area, density, Build.VERSION.SDK_INT >= 31);

        if (alLado || reparto.debajo) {
            mostrarImagen(views, visualId, night, resumenLeido(product, snapshot, t),
                    oscuro -> renderGridBitmap(snapshot, t.locale, oscuro, anchoFila, altoRejilla, s, alLado));
            clickDestination(ctx, views, "sytue_widget_visual", destinoVisual, widget, 0);
        }
        if (reparto.barra) {
            String almacenamiento = t.labels.getString("storage_percent");
            mostrarImagen(views, resource(ctx, "id", "sytue_widget_strip"), night,
                    WidgetSnapshot.cuotaLeida(almacenamiento, almacen, t.locale), oscuro -> {
                Bitmap barra = lienzo(dpW, WidgetSnapshot.ALTO_BARRA - 2, s);
                drawStorageBar(new Canvas(barra), almacen, almacenamiento, t.locale, brandColor(product, oscuro),
                        oscuro, textoApagado(oscuro), 0f, 0f, barra.getWidth(), barra.getHeight(), s);
                return barra;
            });
        }
        if (alLado) {
            int sideId = resource(ctx, "id", "sytue_widget_side");
            if (sideId != 0) {
                views.setViewVisibility(sideId, View.VISIBLE);
            }
        }
        int siguiente = calendario ? indiceSiguiente(items, t.ahora()) : -1;
        for (int i = 0; i < reparto.filas; i++) {
            WidgetSnapshot.Item item = items.get(i);
            String nombre = (alLado ? "sytue_widget_side" : "sytue_widget_row") + i;
            boolean esSiguiente = i == siguiente;
            mostrarImagen(views, resource(ctx, "id", nombre), night, filaLeida(product, item, t), oscuro -> {
                Bitmap fila = lienzo(anchoFila, altoFila, s);
                Canvas lienzoFila = new Canvas(fila);
                int brand = brandColor(product, oscuro);
                if (item == aviso) {
                    drawAvisoRow(lienzoFila, item.title, textoApagado(oscuro), fila.getWidth(), fila.getHeight(), s);
                } else if (calendario) {
                    drawEventRow(lienzoFila, item, t, brand, oscuro, textoPrincipal(oscuro), textoApagado(oscuro),
                            0f, 0f, fila.getWidth(), fila.getHeight(), s, fila.getHeight() < 25f * s, esSiguiente);
                } else {
                    drawProductItemRow(lienzoFila, product, item, t, brand, oscuro, textoPrincipal(oscuro),
                            textoApagado(oscuro), 0f, 0f, fila.getWidth(), fila.getHeight(), s);
                }
                return fila;
            });
            clickDestination(ctx, views, nombre, WidgetSnapshot.destinoDeFila(scheme, item), widget,
                    (alLado ? CLIC_LADO : CLIC_FILA) + i);
            // La casilla, encima de la imagen de su fila: pulsarla no abre la app.
            int casilla = alLado || !item.seCompleta() ? 0 : resource(ctx, "id", "sytue_widget_check" + i);
            if (casilla != 0) {
                views.setContentDescription(casilla, t.rotulo("complete") + ": " + item.title);
                views.setViewVisibility(casilla, View.VISIBLE);
                clickAccion(ctx, views, casilla, item.ref, item.action);
            }
        }
    }

    /** Lo que se dibuja, con los colores del modo que se pide. */
    private interface Dibujo {
        Bitmap en(boolean oscuro) throws JSONException;
    }

    /**
     * Pone una imagen del cuerpo. El paso de claro a oscuro no avisa a un receptor, así que
     * el dibujo de antes se quedaba con su letra negra sobre el fondo ya oscuro hasta el
     * siguiente repintado. Desde Android 12 la vista lleva las dos versiones y el lanzador
     * elige; van en PNG, que ocupa una fracción del mapa de bits al pasar por Binder. Antes
     * de Android 12 va la del modo actual.
     */
    private static void mostrarImagen(RemoteViews views, int id, boolean night, String descripcion, Dibujo dibujo)
            throws JSONException {
        if (id == 0) {
            return;
        }
        if (Build.VERSION.SDK_INT >= 31) {
            views.setIcon(id, "setImageIcon", icono(dibujo.en(false)), icono(dibujo.en(true)));
        } else {
            views.setImageViewBitmap(id, dibujo.en(night));
        }
        views.setContentDescription(id, descripcion);
        views.setViewVisibility(id, View.VISIBLE);
    }

    private static Icon icono(Bitmap imagen) {
        ByteArrayOutputStream png = new ByteArrayOutputStream();
        imagen.compress(Bitmap.CompressFormat.PNG, 100, png);
        imagen.recycle();
        return Icon.createWithData(png.toByteArray(), 0, png.size());
    }

    /** El color de la marca en un texto del layout, también con sus dos versiones. */
    private static void colorDeMarca(RemoteViews views, int id, String product, boolean night) {
        if (Build.VERSION.SDK_INT >= 31) {
            views.setColorInt(id, "setTextColor", brandColor(product, false), brandColor(product, true));
        } else {
            views.setTextColor(id, brandColor(product, night));
        }
    }

    private static int textoPrincipal(boolean oscuro) {
        return Color.parseColor(oscuro ? "#F5F5F7" : "#1C1C1E");
    }

    private static int textoApagado(boolean oscuro) {
        return Color.parseColor(oscuro ? "#98989D" : "#6E6E73");
    }

    /** La escala de las imágenes: la densidad (como mucho 2,25; 3 en PNG) sin pasar del presupuesto. */
    private static float escala(float areaDp, float density, boolean png) {
        float cabe = (float) Math.sqrt((double) (png ? MAX_PNG_PIXELS : MAX_BITMAP_PIXELS) / Math.max(1f, areaDp));
        return Math.max(1.0f, Math.min(Math.min(density, png ? 3f : 2.25f), cabe));
    }

    private static Bitmap lienzo(int dpW, int dpH, float s) {
        return Bitmap.createBitmap(Math.max(1, Math.round(dpW * s)), Math.max(1, Math.round(dpH * s)),
                Bitmap.Config.ARGB_8888);
    }

    /** La rejilla del mes sola: al lado de las filas en el mediano y encima en el grande. */
    private static Bitmap renderGridBitmap(WidgetSnapshot snapshot, Locale locale, boolean night,
            int dpW, int dpH, float s, boolean compact) {
        Bitmap bmp = lienzo(dpW, dpH, s);
        int brand = brandColor("calendar", night);
        int textPrimary = textoPrincipal(night);
        int textMuted = textoApagado(night);
        Calendar cal = Calendar.getInstance(locale);
        drawMonthGrid(new Canvas(bmp), cal, cal.getTime(), cal.get(Calendar.YEAR), cal.get(Calendar.MONTH) + 1,
                cal.get(Calendar.DAY_OF_MONTH), snapshot, locale, brand, textPrimary, textMuted,
                0f, 0f, bmp.getWidth(), bmp.getHeight(), s, compact);
        return bmp;
    }

    private static void action(Context ctx, RemoteViews views, String view, String label,
            String destination, int widget, int action) {
        int id = resource(ctx, "id", view);
        if (id == 0) {
            return;
        }
        views.setTextViewText(id, label);
        clickDestination(ctx, views, view, destination, widget, action);
    }

    private static void clickDestination(Context ctx, RemoteViews views, String view,
            String destination, int widget, int action) {
        clickDestination(ctx, views, resource(ctx, "id", view), destination, widget, action);
    }

    private static void clickDestination(Context ctx, RemoteViews views, int id,
            String destination, int widget, int action) {
        if (id == 0) {
            return;
        }
        Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(destination));
        intent.setComponent(new ComponentName(ctx.getPackageName(), "org.golang.app.GoNativeActivity"));
        intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        // Un código por widget y por destino: 0 abrir, 2 la acción, 3-7 las filas de debajo
        // y 8-10 las de al lado (CLIC_FILA, CLIC_LADO).
        views.setOnClickPendingIntent(id, PendingIntent.getActivity(ctx, widget * 16 + action,
                intent, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT));
    }

    /**
     * Lo que lee TalkBack de la imagen entera: en Calendar, la rejilla —el día de hoy y si
     * tiene algo, o que no hay nada próximo; las filas ya llevan lo suyo—, y en los demás
     * los contadores.
     */
    private static String resumenLeido(String product, WidgetSnapshot snapshot, Textos t) throws JSONException {
        if (!"calendar".equals(product)) {
            return counters(snapshot, t.labels, t.locale).replace("\n", ", ");
        }
        boolean ocupado = snapshot != null && snapshot.hoyConEventos(t.ahora(), TimeZone.getDefault());
        return WidgetSnapshot.leido(DateFormat.getDateInstance(DateFormat.FULL, t.locale).format(t.now),
                ocupado ? t.rotulo("with_events") : "",
                snapshot != null && snapshot.items.isEmpty() ? t.rotulo("no_upcoming") : "");
    }

    /**
     * Lo que lee TalkBack de una fila: lo mismo que enseña su imagen. Delante, «En directo»,
     * «Ahora» o «Todo el día» (el lector no ve la pastilla ni el tinte); detrás, el título,
     * el subtítulo y cuándo.
     */
    private static String filaLeida(String product, WidgetSnapshot.Item item, Textos t) {
        String estado = enDirecto(item) ? t.rotulo("live")
                : enCurso(item, t.ahora()) ? t.rotulo("now")
                : item.allDay && !"erp".equals(product) ? t.rotulo("all_day") : "";
        String clave = WidgetSnapshot.marcador(item.badge);
        return WidgetSnapshot.leido(estado, item.title, item.subtitle, "to_sign".equals(clave) ? t.rotulo(clave) : "",
                cuando(product, item, t));
    }

    /**
     * Cuándo es una fila, en las palabras de su producto: la hora de un evento, hace cuánto
     * (Cast, la actividad de One), el día de lo que vence («Hoy», «Mañana», «6 dic») o la
     * fecha corta.
     */
    private static String cuando(String product, WidgetSnapshot.Item item, Textos t) {
        if ("calendar".equals(product)) {
            return formatEventTime(item, t);
        }
        if ("one".equals(product) && deRuta(item, "/agenda")) {
            // H3: la hora en el formato del teléfono o «Todo el día».
            return item.allDay ? t.rotulo("all_day")
                    : item.startAt > 0 ? t.hora.format(new Date(item.startAt * 1000L)) : "";
        }
        if ("cast".equals(product) || "one".equals(product) && deRuta(item, "/actividad")) {
            return tiempoRelativo(item.startAt, t);
        }
        if (item.allDay && item.startAt > 0) {
            Calendar dia = diaDelEvento(item, t.locale);
            int dias = diasDesdeHoy(dia, t.now);
            return dias == 0 ? t.rotulo("today") : diaRelativo(dia, dias, t);
        }
        return formatCompactTimestamp(item.startAt, t);
    }

    private static Bitmap renderVisualBitmap(String product, WidgetSnapshot snapshot, Textos t, boolean night,
            int dpW, int dpH, float density) throws JSONException {
        float scale = escala(dpW * (float) dpH, density, Build.VERSION.SDK_INT >= 31);
        int pxW = Math.max(96, Math.round(dpW * scale));
        int pxH = Math.max(54, Math.round(dpH * scale));
        Bitmap bmp = Bitmap.createBitmap(pxW, pxH, Bitmap.Config.ARGB_8888);
        Canvas canvas = new Canvas(bmp);

        if ("calendar".equals(product)) {
            drawCalendarWidget(canvas, snapshot, t, night, pxW, pxH, scale, dpW, dpH);
        } else {
            drawProductWidget(canvas, product, snapshot, t, night, pxW, pxH, scale, dpH);
        }
        return bmp;
    }

    private static void drawCalendarWidget(Canvas canvas, WidgetSnapshot snapshot, Textos t, boolean night,
            int w, int h, float s, int dpW, int dpH) throws JSONException {
        Locale locale = t.locale;
        int brand = brandColor("calendar", night);
        int textPrimary = textoPrincipal(night);
        int textMuted = textoApagado(night);
        int dividerCol = night ? Color.argb(38, 255, 255, 255) : Color.argb(26, 0, 0, 0);

        Calendar cal = Calendar.getInstance(locale);
        Date now = cal.getTime();
        int year = cal.get(Calendar.YEAR);
        int month = cal.get(Calendar.MONTH) + 1; // 1..12
        int today = cal.get(Calendar.DAY_OF_MONTH);

        boolean seLee = dpH >= WidgetSnapshot.ALTO_MINIMO_REJILLA;
        boolean wideSplit = dpW >= 215 && dpH < 195 && seLee;
        boolean tallStack = dpH >= 195;

        if (wideSplit) {
            float leftW = w * 0.48f;
            drawMonthGrid(canvas, cal, now, year, month, today, snapshot, locale, brand,
                    textPrimary, textMuted, 0f, 0f, leftW - 6f * s, h, s, true);
            Paint div = new Paint(Paint.ANTI_ALIAS_FLAG);
            div.setColor(dividerCol);
            div.setStrokeWidth(Math.max(1f, 1f * s));
            canvas.drawLine(leftW, 2f * s, leftW, h - 2f * s, div);

            float rightX = leftW + 8f * s;
            float rightW = w - rightX;
            drawCalendarEventsPane(canvas, snapshot, t, brand, night,
                    textPrimary, textMuted, rightX, 0f, rightW, h, s, 3);
        } else if (tallStack) {
            float gridH = Math.min(h * 0.56f, 148f * s);
            drawMonthGrid(canvas, cal, now, year, month, today, snapshot, locale, brand,
                    textPrimary, textMuted, 0f, 0f, w, gridH, s, false);
            Paint div = new Paint(Paint.ANTI_ALIAS_FLAG);
            div.setColor(dividerCol);
            div.setStrokeWidth(Math.max(1f, 1f * s));
            float divY = gridH + 3f * s;
            canvas.drawLine(0f, divY, w, divY, div);

            float eventsY = divY + 5f * s;
            drawCalendarEventsPane(canvas, snapshot, t, brand, night,
                    textPrimary, textMuted, 0f, eventsY, w, h - eventsY, s, 4);
        } else if (!seLee || snapshot != null && !snapshot.items.isEmpty()) {
            // Pequeño con algo próximo (2026-11-24): los eventos con su hora, no la rejilla.
            // Con la rejilla, el siguiente evento solo cabía desde 115 dp de alto y en un 2x2
            // de muchos lanzadores solo se veían los puntos de los días ocupados.
            drawCalendarEventsPane(canvas, snapshot, t, brand, night,
                    textPrimary, textMuted, 0f, 0f, w, h, s, 3);
        } else {
            drawMonthGrid(canvas, cal, now, year, month, today, snapshot, locale, brand,
                    textPrimary, textMuted, 0f, 0f, w, h, s, true);
        }
    }

    private static void drawMonthGrid(Canvas canvas, Calendar baseCal, Date now,
            int year, int month, int today, WidgetSnapshot snapshot, Locale locale,
            int brand, int textPrimary, int textMuted,
            float x, float y, float w, float h, float s, boolean compact) {
        SimpleDateFormat monthFmt = new SimpleDateFormat("LLLL", locale);
        String monthTitle = monthFmt.format(now).toUpperCase(locale);

        TextPaint monthPaint = textPaint(compact ? 10.5f * s : 11.5f * s, brand, true);
        float headerH = compact ? 14f * s : 16f * s;
        CharSequence monthEllipsized = TextUtils.ellipsize(monthTitle, monthPaint, Math.max(0f, w - 4f * s), TextUtils.TruncateAt.END);
        canvas.drawText(monthEllipsized, 0, monthEllipsized.length(), x + 2f * s, y + headerH - 3f * s, monthPaint);

        int firstDayOfWeek = baseCal.getFirstDayOfWeek(); // 1=Sun .. 7=Sat
        String[] shortWeekdays = DateFormatSymbols.getInstance(locale).getShortWeekdays();
        Calendar firstOfMonth = (Calendar) baseCal.clone();
        firstOfMonth.set(Calendar.DAY_OF_MONTH, 1);
        int firstDow = firstOfMonth.get(Calendar.DAY_OF_WEEK);
        int leadingEmpty = (firstDow - firstDayOfWeek + 7) % 7;
        int totalDays = WidgetSnapshot.daysInMonth(year, month);
        int totalCells = leadingEmpty + totalDays;
        int weekRows = Math.max(4, (totalCells + 6) / 7);

        Set<Integer> busyDays = new HashSet<>();
        Map<String, String> dayColors = new HashMap<>();
        if (snapshot != null && snapshot.calendar != null
                && snapshot.calendar.year == year && snapshot.calendar.month == month) {
            busyDays.addAll(snapshot.calendar.busyDays);
            dayColors.putAll(snapshot.calendar.dayColors);
        }

        float colW = w / 7f;
        float weekHdrY = y + headerH;
        float weekHdrH = compact ? 11f * s : 13f * s;
        TextPaint dowPaint = textPaint(compact ? 8.5f * s : 9.5f * s, textMuted, true);
        dowPaint.setTextAlign(Paint.Align.CENTER);
        float gridTop = weekHdrY + weekHdrH + 1f * s;
        float availH = Math.max(24f * s, h - (gridTop - y));
        float rowH = availH / weekRows;
        float dayFontPx = Math.min(compact ? 9.5f * s : 10.5f * s, Math.min(rowH * 0.62f, colW * 0.65f));
        NumberFormat dias = NumberFormat.getIntegerInstance(locale);

        // C2: sábado y domingo, con la columna sobre un fondo muy suave y los días apagados.
        boolean[] finDeSemana = new boolean[7];
        Paint columnaPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
        columnaPaint.setColor(withAlpha(textPrimary, 10));
        for (int col = 0; col < 7; col++) {
            int calDow = ((firstDayOfWeek - 1 + col) % 7) + 1;
            finDeSemana[col] = calDow == Calendar.SATURDAY || calDow == Calendar.SUNDAY;
            if (finDeSemana[col]) {
                RectF columna = new RectF(x + col * colW + 1f * s, weekHdrY,
                        x + (col + 1) * colW - 1f * s, gridTop + weekRows * rowH);
                canvas.drawRoundRect(columna, 4f * s, 4f * s, columnaPaint);
            }
            String sym = calDow < shortWeekdays.length && shortWeekdays[calDow] != null
                    ? shortWeekdays[calDow].trim() : "";
            String initial = sym.isEmpty() ? "" : WidgetSnapshot.inicial(sym, locale);
            canvas.drawText(initial, x + col * colW + colW * 0.5f, weekHdrY + weekHdrH - 2.5f * s, dowPaint);
        }

        TextPaint dayPaint = textPaint(dayFontPx, textPrimary, false);
        dayPaint.setTextAlign(Paint.Align.CENTER);
        TextPaint todayPaint = textPaint(dayFontPx, WidgetSnapshot.tintaSobre(brand), true);
        todayPaint.setTextAlign(Paint.Align.CENTER);
        Paint circlePaint = new Paint(Paint.ANTI_ALIAS_FLAG);
        Paint dotPaint = new Paint(Paint.ANTI_ALIAS_FLAG);

        Paint.FontMetrics fm = dayPaint.getFontMetrics();
        float textOffset = -(fm.ascent + fm.descent) * 0.5f;

        for (int day = 1; day <= totalDays; day++) {
            int idx = leadingEmpty + day - 1;
            int row = idx / 7;
            int col = idx % 7;
            float cx = x + col * colW + colW * 0.5f;
            float cy = gridTop + row * rowH + rowH * 0.46f;
            boolean isToday = day == today;
            boolean isBusy = busyDays.contains(day);
            // C1: lo ya pasado del mes, atenuado; hoy y lo que viene, como siempre.
            boolean pasado = day < today;

            if (isToday) {
                float radius = Math.min(colW, rowH) * 0.42f;
                circlePaint.setColor(brand);
                canvas.drawCircle(cx, cy, radius, circlePaint);
                canvas.drawText(dias.format(day), cx, cy + textOffset, todayPaint);
            } else {
                int color = finDeSemana[col] ? textMuted : textPrimary;
                dayPaint.setColor(pasado ? withAlpha(color, ALFA_PASADO) : color);
                dayPaint.setFakeBoldText(isBusy);
                canvas.drawText(dias.format(day), cx, cy + textOffset, dayPaint);
            }

            if (isBusy) {
                String hex = dayColors.get(Integer.toString(day));
                int dotColor = isToday ? WidgetSnapshot.tintaSobre(brand) : parseHexColor(hex, brand);
                if (pasado) {
                    dotColor = withAlpha(dotColor, ALFA_PASADO);
                }
                dotPaint.setColor(dotColor);
                float dotRadius = WidgetSnapshot.radioEvento(rowH, colW, s, compact);
                // El de hoy, pegado al borde de su círculo: más arriba pisaba el número.
                float circulo = Math.min(colW, rowH) * 0.42f;
                if (isToday) {
                    dotRadius = Math.min(dotRadius, circulo * 0.18f);
                }
                float dotY = isToday
                        ? cy + circulo - dotRadius * 1.4f
                        : Math.min(gridTop + (row + 1) * rowH - dotRadius, cy + dayFontPx * 0.66f);
                canvas.drawCircle(cx, dotY, dotRadius, dotPaint);
            }
        }
    }

    private static void drawCalendarEventsPane(Canvas canvas, WidgetSnapshot snapshot, Textos t,
            int brand, boolean night,
            int textPrimary, int textMuted, float x, float y, float w, float h, float s,
            int maxRows) throws JSONException {
        if (snapshot != null && !snapshot.items.isEmpty()) {
            int fit = Math.max(1, Math.min(maxRows, Math.min(snapshot.items.size(), (int) (h / (23f * s)))));
            float gap = 3.5f * s;
            float rowH = Math.min(34f * s, (h - gap * Math.max(0, fit - 1)) / fit);
            int siguiente = indiceSiguiente(snapshot.items, t.ahora());
            for (int i = 0; i < fit; i++) {
                float ry = y + i * (rowH + gap);
                drawEventRow(canvas, snapshot.items.get(i), t, brand, night,
                        textPrimary, textMuted, x, ry, w, rowH, s, rowH < 25f * s, i == siguiente);
            }
            return;
        }
        // Con datos y sin nada por delante se dice; un número de calendarios no lo decía.
        if (snapshot != null && !t.rotulo("no_upcoming").isEmpty()) {
            TextPaint avisoPaint = textPaint(11f * s, textMuted, false);
            String texto = t.rotulo("no_upcoming");
            StaticLayout lineas = StaticLayout.Builder.obtain(texto, 0, texto.length(), avisoPaint, Math.max(1, (int) w))
                    .setAlignment(Layout.Alignment.ALIGN_CENTER).setMaxLines(3)
                    .setEllipsize(TextUtils.TruncateAt.END).build();
            canvas.save();
            canvas.translate(x, y + Math.max(0f, (h - lineas.getHeight()) * 0.5f));
            lineas.draw(canvas);
            canvas.restore();
            return;
        }
        SimpleDateFormat dayFmt = new SimpleDateFormat("EEEE d", t.locale);
        TextPaint datePaint = textPaint(11.5f * s, textMuted, true);
        CharSequence line = TextUtils.ellipsize(dayFmt.format(t.now), datePaint, w, TextUtils.TruncateAt.END);
        canvas.drawText(line, 0, line.length(), x + 2f * s, y + h * 0.52f, datePaint);
    }

    /**
     * Una fila de Calendar: la barra de su color, el título y la hora (C4: «Mañana 10:00»,
     * «mié 10:00»). El de día completo, con la tarjeta tintada y «Todo el día» (C7); el que
     * está en curso, con la pastilla «Ahora» en su color en vez de la hora y lo transcurrido
     * al pie (C3); el siguiente, el único título en negrita y, si cabe, «Siguiente» (C5).
     */
    private static void drawEventRow(Canvas canvas, WidgetSnapshot.Item item, Textos t,
            int brand, boolean night, int textPrimary, int textMuted,
            float x, float y, float w, float h, float s, boolean singleLine, boolean siguiente) {
        int accent = parseHexColor(item.color, brand);
        boolean curso = enCurso(item, t.ahora());
        Paint cardPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
        cardPaint.setColor(item.allDay ? withAlpha(accent, TINTE_DIA_COMPLETO)
                : night ? Color.argb(26, 255, 255, 255) : Color.argb(14, 0, 0, 0));
        RectF card = new RectF(x, y, x + w, y + h);
        canvas.drawRoundRect(card, 6f * s, 6f * s, cardPaint);

        Paint barPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
        barPaint.setColor(accent);
        float barLeft = x + 3f * s;
        RectF bar = new RectF(barLeft, y + 3f * s, barLeft + 3f * s, y + h - 3f * s);
        canvas.drawRoundRect(bar, 1.5f * s, 1.5f * s, barPaint);

        float textLeft = bar.right + 5.5f * s;
        float textRight = x + w - 5f * s;
        // «Ahora», que sustituye a la hora, con poco título al lado; «Siguiente», solo en la
        // fila de dos líneas y si el título sigue teniendo sitio.
        String pastilla = curso ? t.rotulo("now") : siguiente && !singleLine ? t.rotulo("next") : "";
        boolean conPastilla = false;
        if (!pastilla.isEmpty()) {
            TextPaint pPaint = textPaint(8.5f * s, curso ? WidgetSnapshot.tintaSobre(accent) : accent, true);
            if (textRight - textLeft - pPaint.measureText(pastilla) > (curso ? 56f : 80f) * s) {
                int fondo = curso ? accent : withAlpha(accent, night ? 54 : 34);
                textRight = drawPastilla(canvas, pastilla, pPaint, fondo, textRight, y + h * 0.5f,
                        Math.min(15f * s, h - 6f * s), 58f * s, s) - 4f * s;
                conPastilla = true;
            }
        }
        if (curso) {
            drawProgreso(canvas, item, t.ahora(), accent, x, y, w, h, s);
        }
        // En curso con su pastilla, la hora sobra; sin sitio para ella, se queda la hora.
        String timeText = curso && conPastilla ? "" : formatEventTime(item, t);
        boolean dosLineas = !singleLine && !(timeText.isEmpty() && item.subtitle.isEmpty());
        float fuente = s * WidgetSnapshot.escalaTexto(t.letra, h / s, dosLineas);
        TextPaint titlePaint = textPaint(10.5f * fuente, textPrimary, true);
        if (!siguiente) {
            titlePaint.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        }

        if (!dosLineas) {
            if (!timeText.isEmpty() && (textRight - textLeft) > 88f * s) {
                TextPaint timePaint = textPaint(9.0f * s, textMuted, false);
                float tw = Math.min(timePaint.measureText(timeText), (textRight - textLeft) * 0.42f);
                CharSequence timeEl = TextUtils.ellipsize(timeText, timePaint, tw + 2f * s, TextUtils.TruncateAt.END);
                float tx = textRight - timePaint.measureText(timeEl, 0, timeEl.length());
                Paint.FontMetrics fmT = timePaint.getFontMetrics();
                canvas.drawText(timeEl, 0, timeEl.length(), tx, y + h * 0.5f - (fmT.ascent + fmT.descent) * 0.5f, timePaint);
                textRight = tx - 4f * s;
            }
            Paint.FontMetrics fm = titlePaint.getFontMetrics();
            CharSequence titleEl = TextUtils.ellipsize(item.title, titlePaint, Math.max(12f, textRight - textLeft), TextUtils.TruncateAt.END);
            canvas.drawText(titleEl, 0, titleEl.length(), textLeft, y + h * 0.5f - (fm.ascent + fm.descent) * 0.5f, titlePaint);
        } else {
            CharSequence titleEl = TextUtils.ellipsize(item.title, titlePaint, Math.max(12f, textRight - textLeft), TextUtils.TruncateAt.END);
            canvas.drawText(titleEl, 0, titleEl.length(), textLeft, y + h * 0.44f, titlePaint);

            String sub = !timeText.isEmpty() ? timeText : item.subtitle;
            TextPaint subPaint = textPaint(9.0f * fuente, textMuted, false);
            CharSequence subEl = TextUtils.ellipsize(sub, subPaint, Math.max(12f, textRight - textLeft), TextUtils.TruncateAt.END);
            canvas.drawText(subEl, 0, subEl.length(), textLeft, y + h * 0.82f, subPaint);
        }
    }

    private static void drawProductWidget(Canvas canvas, String product, WidgetSnapshot snapshot, Textos t,
            boolean night, int w, int h, float s, int dpH) throws JSONException {
        if (snapshot == null) {
            return;
        }
        int brand = brandColor(product, night);
        int textPrimary = textoPrincipal(night);
        int textMuted = textoApagado(night);

        float topY = 0f;
        Long storagePct = findStoragePercent(snapshot);
        boolean soloCuota = snapshot.counters.size() == 1 && snapshot.items.isEmpty();
        if (storagePct != null && WidgetSnapshot.mostrarCuota(h / s, soloCuota)) {
            float barBlockH = 20f * s;
            if (soloCuota) {
                topY = (h - barBlockH) / 2f;
            }
            drawStorageBar(canvas, storagePct, t.labels.getString("storage_percent"), t.locale,
                    brand, night, textMuted, 0f, topY, w, barBlockH, s);
            topY += barBlockH + 4f * s;
        }

        float remH = h - topY;
        if (remH < 18f * s) {
            return;
        }

        if (!snapshot.items.isEmpty()) {
            int maxRows = dpH >= 210 ? 5 : (dpH >= 150 ? 3 : 2);
            int fit = Math.max(1, Math.min(maxRows, Math.min(snapshot.items.size(), (int) (remH / (22f * s)))));
            float gap = 3.5f * s;
            float rowH = Math.min(36f * s, (remH - gap * Math.max(0, fit - 1)) / fit);
            for (int i = 0; i < fit; i++) {
                float ry = topY + i * (rowH + gap);
                drawProductItemRow(canvas, product, snapshot.items.get(i), t,
                        brand, night, textPrimary, textMuted, 0f, ry, w, rowH, s);
            }
        } else {
            List<WidgetSnapshot.Counter> nonStorage = new ArrayList<>();
            for (WidgetSnapshot.Counter c : snapshot.counters) {
                if (!"storage_percent".equals(c.kind)) {
                    nonStorage.add(c);
                }
            }
            if (!nonStorage.isEmpty()) {
                drawCounterCards(canvas, nonStorage, t.labels, t.locale, brand, night,
                        textPrimary, textMuted, 0f, topY, w, remH, s);
            }
        }
    }

    private static void drawStorageBar(Canvas canvas, long percent, String storageLabel,
            Locale locale, int brand, boolean night, int textMuted,
            float x, float y, float w, float h, float s) {
        long clamped = Math.max(0L, Math.min(100L, percent));
        int fillCol = clamped >= 95 ? Color.parseColor(night ? "#FCA5A5" : "#B91C1C")
                : (clamped >= 80 ? Color.parseColor(night ? "#FCD34D" : "#92400E") : brand);

        String pctText = NumberFormat.getPercentInstance(locale).format(clamped / 100.0);
        TextPaint pctPaint = textPaint(9.5f * s, fillCol, true);
        float pctW = pctPaint.measureText(pctText);
        canvas.drawText(pctText, x + w - pctW, y + 10f * s, pctPaint);

        TextPaint lblPaint = textPaint(9.5f * s, textMuted, false);
        CharSequence lblEl = TextUtils.ellipsize(storageLabel, lblPaint, Math.max(0f, w - pctW - 8f * s), TextUtils.TruncateAt.END);
        canvas.drawText(lblEl, 0, lblEl.length(), x, y + 10f * s, lblPaint);

        float trackTop = y + 13.5f * s;
        float trackH = Math.max(3f, 5.5f * s);
        Paint trackPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
        trackPaint.setColor(night ? Color.argb(38, 255, 255, 255) : Color.argb(26, 0, 0, 0));
        RectF track = new RectF(x, trackTop, x + w, trackTop + trackH);
        canvas.drawRoundRect(track, trackH * 0.5f, trackH * 0.5f, trackPaint);

        if (clamped > 0) {
            Paint fillPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
            fillPaint.setColor(fillCol);
            float fillW = Math.max(trackH, w * (clamped / 100f));
            RectF fill = new RectF(x, trackTop, x + Math.min(w, fillW), trackTop + trackH);
            canvas.drawRoundRect(fill, trackH * 0.5f, trackH * 0.5f, fillPaint);
        }
    }

    /**
     * Una fila de los demás productos: delante, el avatar, la casilla, el icono o la barra
     * de su color; a la derecha, la insignia o la hora. Según el principio de la ruta: en
     * Photos, el álbum con la tarjeta de la marca, su icono y el número (P6, P7) y la foto
     * con su icono, su fecha y, si es favorita, un corazón (P2, P3); en Cast, el directo en
     * rojo suave con un punto delante y «En directo» (K1, K2), la duración como en un
     * reproductor (K6) y, debajo, hace cuánto (K5); en One, la agenda con la hora del
     * teléfono o «Todo el día», «Ahora» en curso y lo terminado apagado (H3, H5), y la
     * actividad con el icono de su app y hace cuánto a la derecha (H2).
     */
    private static void drawProductItemRow(Canvas canvas, String product, WidgetSnapshot.Item item, Textos t,
            int brand, boolean night, int textPrimary, int textMuted,
            float x, float y, float w, float h, float s) {
        int accent = parseHexColor(item.color, brand);
        long ahora = t.ahora();
        boolean fotos = "photos".equals(product);
        boolean cast = "cast".equals(product);
        boolean one = "one".equals(product);
        boolean album = fotos && deRuta(item, "/album");
        boolean foto = fotos && deRuta(item, "/abrir");
        boolean agenda = one && deRuta(item, "/agenda");
        boolean actividad = one && deRuta(item, "/actividad");
        boolean directo = enDirecto(item);
        boolean curso = agenda && enCurso(item, ahora);
        boolean terminado = agenda && haTerminado(item, ahora);
        // El círculo, solo en una tarea: en una nota parecería una casilla que no lo es.
        boolean tareaDeNotas = "notes".equals(product) && ("○".equals(item.badge) || "✓".equals(item.badge));
        boolean tarea = tareaDeNotas || "erp".equals(product);

        Paint cardPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
        if (album) {
            cardPaint.setColor(withAlpha(brand, night ? 40 : 22));
        } else if (directo) {
            cardPaint.setColor(withAlpha(ROJO, night ? 46 : 26));
        } else {
            cardPaint.setColor(night ? Color.argb(26, 255, 255, 255) : Color.argb(14, 0, 0, 0));
        }
        canvas.drawRoundRect(new RectF(x, y, x + w, y + h), 7f * s, 7f * s, cardPaint);

        float cursorX = x + 6f * s;
        float centerY = y + h * 0.5f;

        if ("mail".equals(product) || "contacts".equals(product) || "rooms".equals(product)) {
            float r = Math.min(9.5f * s, h * 0.36f);
            float cx = cursorX + r;
            Paint avPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
            avPaint.setColor(withAlpha(accent, night ? 56 : 36));
            canvas.drawCircle(cx, centerY, r, avPaint);

            String glyph = "rooms".equals(product) ? "#" : WidgetSnapshot.inicial(
                    "contacts".equals(product) && !item.badge.isEmpty() ? item.badge : item.title, t.locale);
            TextPaint gPaint = textPaint(9.5f * s, accent, true);
            gPaint.setTextAlign(Paint.Align.CENTER);
            // Algunas mayúsculas ocupan dos letras (por ejemplo, ß).
            float anchoGlifo = gPaint.measureText(glyph);
            if (anchoGlifo > r * 1.6f) {
                gPaint.setTextSize(gPaint.getTextSize() * r * 1.6f / anchoGlifo);
            }
            Paint.FontMetrics fm = gPaint.getFontMetrics();
            canvas.drawText(glyph, cx, centerY - (fm.ascent + fm.descent) * 0.5f, gPaint);

            if (item.unread) {
                Paint dot = new Paint(Paint.ANTI_ALIAS_FLAG);
                dot.setColor(accent);
                canvas.drawCircle(cx + r * 0.72f, centerY - r * 0.72f, 2.8f * s, dot);
            }
            cursorX = cx + r + 6f * s;
        } else if (tarea) {
            float r = Math.min(6.5f * s, h * 0.28f);
            float cx = cursorX + r;
            Paint checkPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
            if (item.done || "✓".equals(item.badge)) {
                checkPaint.setStyle(Paint.Style.FILL);
                checkPaint.setColor(textMuted);
                canvas.drawCircle(cx, centerY, r, checkPaint);
                Paint marca = new Paint(Paint.ANTI_ALIAS_FLAG);
                marca.setColor(night ? Color.BLACK : Color.WHITE);
                marca.setStrokeWidth(1.4f * s);
                canvas.drawLine(cx - 0.45f * r, centerY + 0.05f * r, cx - 0.1f * r, centerY + 0.4f * r, marca);
                canvas.drawLine(cx - 0.1f * r, centerY + 0.4f * r, cx + 0.5f * r, centerY - 0.35f * r, marca);
            } else {
                checkPaint.setStyle(Paint.Style.STROKE);
                checkPaint.setStrokeWidth(Math.max(1.5f, 1.6f * s));
                checkPaint.setColor(accent);
                canvas.drawCircle(cx, centerY, r, checkPaint);
            }
            cursorX = cx + r + 6f * s;
        } else if (album || foto || actividad) {
            float lado = Math.min(16f * s, h * 0.62f);
            if (album) {
                drawIconoAlbum(canvas, cursorX, centerY, lado, accent);
            } else if (foto) {
                drawIconoFoto(canvas, cursorX, centerY, lado, accent);
            } else {
                drawIconoApp(canvas, cursorX, centerY, lado, accent,
                        WidgetSnapshot.inicial(item.badge.isEmpty() ? item.title : item.badge, t.locale));
            }
            cursorX += lado + 6f * s;
        } else if (directo) {
            // K2: un punto rojo delante, donde va la barra.
            float r = Math.max(2.5f, 3.2f * s);
            float cx = cursorX - 0.4f * s;
            Paint dot = new Paint(Paint.ANTI_ALIAS_FLAG);
            dot.setColor(ROJO);
            canvas.drawCircle(cx, centerY, r, dot);
            cursorX = cx + r + 4.5f * s;
        } else {
            Paint barPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
            barPaint.setColor(terminado ? withAlpha(accent, ALFA_PASADO) : accent);
            RectF bar = new RectF(cursorX - 2f * s, y + 4f * s, cursorX + 1.2f * s, y + h - 4f * s);
            canvas.drawRoundRect(bar, 1.6f * s, 1.6f * s, barPaint);
            cursorX += 5.5f * s;
        }

        float rightLimit = x + w - 6f * s;
        // P3: la foto favorita lleva un corazón a la derecha (antes, «★» en la insignia).
        if (foto && item.unread) {
            float lado = Math.min(10f * s, h * 0.42f);
            drawCorazon(canvas, rightLimit - lado * 0.5f, centerY, lado, CORAZON);
            rightLimit -= lado + 4f * s;
        }
        // K5: en Cast, debajo, de quién es (o en qué está) y hace cuánto.
        String linea2 = item.subtitle;
        if (cast) {
            String hace = cuando(product, item, t);
            linea2 = linea2.isEmpty() ? hace : hace.isEmpty() ? linea2 : linea2 + " · " + hace;
        }
        boolean twoLines = h >= 27f * s && !linea2.isEmpty();

        // A la derecha, una pastilla (la insignia, «En directo», la duración, «Ahora») o, si
        // no, un texto apagado (la hora, la fecha, hace cuánto).
        String pastilla = "";
        int pastillaFondo = 0;
        int pastillaTexto = Color.WHITE;
        boolean cifras = false;
        String derecha = "";
        String clave = WidgetSnapshot.marcador(item.badge);
        if (directo) {
            // K1: el marcador "LIVE" no se enseña: «En directo» en el idioma del teléfono.
            pastilla = t.rotulo("live");
            pastillaFondo = ROJO;
        } else if (cast && DURACION.matcher(item.badge).matches()) {
            // K6: la duración como en un reproductor, cifras blancas del mismo ancho.
            pastilla = item.badge;
            pastillaFondo = Color.argb(191, 0, 0, 0);
            cifras = true;
        } else if (agenda) {
            derecha = cuando(product, item, t);
            if (curso) {
                pastilla = t.rotulo("now");
                pastillaFondo = accent;
                pastillaTexto = WidgetSnapshot.tintaSobre(accent);
            }
        } else if (actividad) {
            // H2: hace cuánto, en vez de la pastilla con el nombre de la app (va en el icono).
            derecha = cuando(product, item, t);
        } else if (!item.badge.isEmpty() && !"".equals(clave) && !tareaDeNotas && !("contacts".equals(product) && item.badge.length() <= 2)) {
            boolean urgent = "to_sign".equals(clave);
            pastilla = clave == null ? item.badge : t.rotulo(clave);
            pastillaFondo = urgent ? ROJO : withAlpha(accent, night ? 54 : 34);
            pastillaTexto = urgent ? Color.WHITE : accent;
        } else if (!(cast && twoLines)) {
            derecha = cuando(product, item, t);
        }

        if (!pastilla.isEmpty() && (rightLimit - cursorX) > 76f * s) {
            TextPaint bPaint = textPaint(8.5f * s, pastillaTexto, true);
            if (cifras) {
                bPaint.setFontFeatureSettings("tnum");
            }
            rightLimit = drawPastilla(canvas, pastilla, bPaint, pastillaFondo, rightLimit, centerY,
                    Math.min(15f * s, h - 4f * s),
                    WidgetSnapshot.anchoInsignia(rightLimit - cursorX, s), s) - 5f * s;
        } else if (!derecha.isEmpty() && (rightLimit - cursorX) > 84f * s) {
            TextPaint tPaint = textPaint(8.8f * s, textMuted, false);
            float tw = Math.min(tPaint.measureText(derecha), Math.min(56f * s, (rightLimit - cursorX) / 3f));
            CharSequence tEl = TextUtils.ellipsize(derecha, tPaint, tw + 2f * s, TextUtils.TruncateAt.END);
            float tx = rightLimit - tPaint.measureText(tEl, 0, tEl.length());
            Paint.FontMetrics fm = tPaint.getFontMetrics();
            canvas.drawText(tEl, 0, tEl.length(), tx, centerY - (fm.ascent + fm.descent) * 0.5f, tPaint);
            rightLimit = tx - 5f * s;
        }
        if (curso) {
            drawProgreso(canvas, item, ahora, accent, x, y, w, h, s);
        }

        // H5: lo que ya terminó, apagado y sin negrita.
        int titleCol = item.done || terminado ? textMuted : textPrimary;
        float fuente = s * WidgetSnapshot.escalaTexto(t.letra, h / s, twoLines);
        TextPaint titlePaint = textPaint(10.5f * fuente, titleCol, !terminado && (item.unread || !item.done));
        float availW = Math.max(0f, rightLimit - cursorX);
        CharSequence titleEl = TextUtils.ellipsize(item.title, titlePaint, availW, TextUtils.TruncateAt.END);

        if (twoLines) {
            canvas.drawText(titleEl, 0, titleEl.length(), cursorX, y + h * 0.44f, titlePaint);
            TextPaint subPaint = textPaint(8.8f * fuente, textMuted, false);
            CharSequence subEl = TextUtils.ellipsize(linea2, subPaint, availW, TextUtils.TruncateAt.END);
            canvas.drawText(subEl, 0, subEl.length(), cursorX, y + h * 0.82f, subPaint);
        } else {
            Paint.FontMetrics fm = titlePaint.getFontMetrics();
            canvas.drawText(titleEl, 0, titleEl.length(), cursorX, centerY - (fm.ascent + fm.descent) * 0.5f, titlePaint);
        }
    }

    /**
     * Una pastilla de texto con su borde derecho en `derecha`, centrada en `centroY`; el
     * texto, como mucho de `maxAncho`. Devuelve su borde izquierdo.
     */
    private static float drawPastilla(Canvas canvas, String texto, TextPaint paint, int fondo,
            float derecha, float centroY, float alto, float maxAncho, float s) {
        CharSequence el = TextUtils.ellipsize(texto, paint, maxAncho, TextUtils.TruncateAt.END);
        if (el.length() == 0) {
            return derecha;
        }
        float ancho = paint.measureText(el, 0, el.length()) + 9f * s;
        RectF pill = new RectF(derecha - ancho, centroY - alto * 0.5f, derecha, centroY + alto * 0.5f);
        Paint fondoPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
        fondoPaint.setColor(fondo);
        canvas.drawRoundRect(pill, alto * 0.5f, alto * 0.5f, fondoPaint);
        Paint.FontMetrics fm = paint.getFontMetrics();
        canvas.drawText(el, 0, el.length(), pill.left + 4.5f * s, centroY - (fm.ascent + fm.descent) * 0.5f, paint);
        return pill.left;
    }

    /** C3/H5: lo transcurrido de un evento en curso, una barrita de su color al pie de la fila. */
    private static void drawProgreso(Canvas canvas, WidgetSnapshot.Item item, long ahora, int color,
            float x, float y, float w, float h, float s) {
        float hecho = Math.max(0f, Math.min(1f, (ahora - item.startAt) / (float) (item.endAt - item.startAt)));
        float alto = Math.max(1.5f, 2f * s);
        float izquierda = x + 7f * s;
        float derecha = x + w - 7f * s;
        RectF pista = new RectF(izquierda, y + h - 1.5f * s - alto, derecha, y + h - 1.5f * s);
        Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        paint.setColor(withAlpha(color, 56));
        canvas.drawRoundRect(pista, alto * 0.5f, alto * 0.5f, paint);
        if (hecho > 0f) {
            paint.setColor(color);
            pista.right = izquierda + Math.max(alto, (derecha - izquierda) * hecho);
            canvas.drawRoundRect(pista, alto * 0.5f, alto * 0.5f, paint);
        }
    }

    /** H7: la fila de «Nada en la agenda para hoy.», solo el texto apagado. */
    private static void drawAvisoRow(Canvas canvas, String texto, int textMuted, float w, float h, float s) {
        TextPaint paint = textPaint(9.5f * s, textMuted, false);
        CharSequence el = TextUtils.ellipsize(texto, paint, Math.max(12f, w - 12f * s), TextUtils.TruncateAt.END);
        Paint.FontMetrics fm = paint.getFontMetrics();
        canvas.drawText(el, 0, el.length(), 6f * s, h * 0.5f - (fm.ascent + fm.descent) * 0.5f, paint);
    }

    /** P6: un álbum, dos cuadrados redondeados desplazados (el de detrás, más claro). */
    private static void drawIconoAlbum(Canvas canvas, float x, float centroY, float lado, int color) {
        float q = lado * 0.8f;
        float r = q * 0.24f;
        float arriba = centroY - lado * 0.5f;
        Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        paint.setColor(withAlpha(color, 120));
        canvas.drawRoundRect(new RectF(x + lado - q, arriba, x + lado, arriba + q), r, r, paint);
        paint.setColor(color);
        canvas.drawRoundRect(new RectF(x, arriba + lado - q, x + q, arriba + lado), r, r, paint);
    }

    /** P6: una foto, un cuadrado redondeado con una montaña y un sol en blanco. */
    private static void drawIconoFoto(Canvas canvas, float x, float centroY, float lado, int color) {
        float arriba = centroY - lado * 0.5f;
        Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        paint.setColor(color);
        canvas.drawRoundRect(new RectF(x, arriba, x + lado, arriba + lado), lado * 0.22f, lado * 0.22f, paint);
        paint.setColor(Color.WHITE);
        canvas.drawCircle(x + lado * 0.70f, arriba + lado * 0.30f, lado * 0.10f, paint);
        Path montana = new Path();
        montana.moveTo(x + lado * 0.14f, arriba + lado * 0.82f);
        montana.lineTo(x + lado * 0.40f, arriba + lado * 0.40f);
        montana.lineTo(x + lado * 0.56f, arriba + lado * 0.62f);
        montana.lineTo(x + lado * 0.70f, arriba + lado * 0.50f);
        montana.lineTo(x + lado * 0.86f, arriba + lado * 0.82f);
        montana.close();
        canvas.drawPath(montana, paint);
    }

    /** H2: la app de una actividad, un cuadrado redondeado de su color con la inicial en blanco. */
    private static void drawIconoApp(Canvas canvas, float x, float centroY, float lado, int color, String inicial) {
        float arriba = centroY - lado * 0.5f;
        Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        paint.setColor(color);
        canvas.drawRoundRect(new RectF(x, arriba, x + lado, arriba + lado), lado * 0.24f, lado * 0.24f, paint);
        TextPaint letra = textPaint(lado * 0.58f, WidgetSnapshot.tintaSobre(color), true);
        letra.setTextAlign(Paint.Align.CENTER);
        Paint.FontMetrics fm = letra.getFontMetrics();
        canvas.drawText(inicial, x + lado * 0.5f, centroY - (fm.ascent + fm.descent) * 0.5f, letra);
    }

    /**
     * P3: un corazón de `ancho` centrado en (cx, cy): un cuadrado girado 45° con dos
     * círculos sobre sus lados de arriba (pintado: el glifo ♥ sale como emoji en algunos
     * teléfonos y no toma el color).
     */
    private static void drawCorazon(Canvas canvas, float cx, float cy, float ancho, int color) {
        float d = ancho / 2.414f; // del centro del cuadrado girado a cada vértice
        float centro = cy + d * 0.1035f; // para que el corazón entero quede centrado en cy
        Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        paint.setColor(color);
        Path rombo = new Path();
        rombo.moveTo(cx, centro - d);
        rombo.lineTo(cx + d, centro);
        rombo.lineTo(cx, centro + d);
        rombo.lineTo(cx - d, centro);
        rombo.close();
        canvas.drawPath(rombo, paint);
        float radio = d * 0.7071f;
        canvas.drawCircle(cx - d * 0.5f, centro - d * 0.5f, radio, paint);
        canvas.drawCircle(cx + d * 0.5f, centro - d * 0.5f, radio, paint);
    }

    private static void drawCounterCards(Canvas canvas, List<WidgetSnapshot.Counter> list,
            JSONObject labels, Locale locale, int brand, boolean night,
            int textPrimary, int textMuted, float x, float y, float w, float h, float s) throws JSONException {
        int cantidad = Math.min(3, list.size());
        int cols = WidgetSnapshot.columnas(cantidad, w / s, h / s);
        if (cols <= 0) {
            return;
        }
        float gap = 6f * s;
        float cardW = (w - gap * (cols - 1)) / cols;
        int filas = (cantidad + cols - 1) / cols;
        float cardH = Math.min((h - gap * (filas - 1)) / filas, 58f * s);
        float inicio = y + (h - filas * cardH - (filas - 1) * gap) * 0.5f;
        NumberFormat intFmt = NumberFormat.getIntegerInstance(locale);
        Paint bg = new Paint(Paint.ANTI_ALIAS_FLAG);
        bg.setColor(withAlpha(brand, night ? 40 : 22));

        for (int i = 0; i < cantidad; i++) {
            WidgetSnapshot.Counter c = list.get(i);
            float top = inicio + (i / cols) * (cardH + gap);
            int columnasFila = Math.min(cols, cantidad - (i / cols) * cols);
            float cx = x + ((i % cols) + (cols - columnasFila) * 0.5f) * (cardW + gap);
            canvas.drawRoundRect(new RectF(cx, top, cx + cardW, top + cardH), 8f * s, 8f * s, bg);

            String numText = "storage_percent".equals(c.kind)
                    ? NumberFormat.getPercentInstance(locale).format(c.value / 100.0)
                    : intFmt.format(c.value);
            String lblText;
            if ("unread".equals(c.kind)) {
                JSONObject forms = labels.getJSONObject("unread");
                String plural = PluralRules.forLocale(locale).select(c.value);
                String pattern = forms.optString(plural, forms.getString("other"));
                lblText = pattern.replace("{count}", intFmt.format(c.value));
            } else {
                lblText = labels.getString(c.kind);
            }

            TextPaint vPaint = textPaint(Math.min(18f * s, cardH * 0.42f), brand, true);
            vPaint.setFontFeatureSettings("tnum");
            float anchoNumero = vPaint.measureText(numText);
            if (anchoNumero > cardW - 12f * s) {
                vPaint.setTextSize(Math.max(vPaint.getTextSize() * 0.7f,
                        vPaint.getTextSize() * (cardW - 12f * s) / anchoNumero));
            }
            CharSequence vEl = TextUtils.ellipsize(numText, vPaint, Math.max(10f, cardW - 12f * s), TextUtils.TruncateAt.END);
            canvas.drawText(vEl, 0, vEl.length(), cx + 6f * s, top + cardH * 0.52f, vPaint);

            TextPaint lPaint = textPaint(9.0f * s, textMuted, false);
            CharSequence lEl = TextUtils.ellipsize(lblText, lPaint, Math.max(10f, cardW - 12f * s), TextUtils.TruncateAt.END);
            canvas.drawText(lEl, 0, lEl.length(), cx + 6f * s, top + cardH * 0.84f, lPaint);
        }
    }

    private static Long findStoragePercent(WidgetSnapshot snapshot) {
        if (snapshot == null) {
            return null;
        }
        for (WidgetSnapshot.Counter c : snapshot.counters) {
            if ("storage_percent".equals(c.kind)) {
                return c.value;
            }
        }
        return null;
    }

    /**
     * La hora de un evento de Calendar: hoy, «10:00–11:00» (o el inicio); otro día, el día
     * relativo delante («Mañana 10:00», «mié 10:00», «6 dic 10:00»). Uno de día completo,
     * «Todo el día» si es hoy (o empezó antes y sigue) y, si no, solo el día relativo (C4,
     * C7). La hora, en el formato del teléfono (12 o 24 h).
     */
    private static String formatEventTime(WidgetSnapshot.Item item, Textos t) {
        if (item.startAt <= 0) {
            return "";
        }
        Calendar dia = diaDelEvento(item, t.locale);
        int dias = diasDesdeHoy(dia, t.now);
        if (item.allDay) {
            return dias <= 0 ? t.rotulo("all_day") : diaRelativo(dia, dias, t);
        }
        Date start = new Date(item.startAt * 1000L);
        if (dias == 0) {
            if (item.endAt > item.startAt) {
                Date end = new Date(item.endAt * 1000L);
                if (isSameDay(end, start, t.locale)) {
                    return t.hora.format(start) + "–" + t.hora.format(end);
                }
            }
            return t.hora.format(start);
        }
        return diaRelativo(dia, dias, t) + " " + t.hora.format(start);
    }

    /**
     * C4: el día de un evento que no es hoy: «Mañana» (o, sin el rótulo, su día de la
     * semana), el día de la semana abreviado en los seis siguientes («mié») y, más lejos
     * o ya pasado, la fecha («6 dic»), como antes.
     */
    private static String diaRelativo(Calendar dia, int dias, Textos t) {
        if (dias == 1 && !t.rotulo("tomorrow").isEmpty()) {
            return t.rotulo("tomorrow");
        }
        if (dias >= 1 && dias <= 6) {
            return new SimpleDateFormat("EEE", t.locale).format(dia.getTime());
        }
        return new SimpleDateFormat("d MMM", t.locale).format(dia.getTime());
    }

    /**
     * El día de un evento en la zona del teléfono: el de su inicio o, en uno de día
     * completo, que es flotante (medianoche UTC), su fecha tal cual, sin pasarla a la zona
     * (WidgetSnapshot.finDeDiaCompleto).
     */
    private static Calendar diaDelEvento(WidgetSnapshot.Item item, Locale locale) {
        Calendar dia = Calendar.getInstance(locale);
        if (!item.allDay) {
            dia.setTimeInMillis(item.startAt * 1000L);
            return dia;
        }
        Calendar utc = Calendar.getInstance(TimeZone.getTimeZone("UTC"), Locale.ROOT);
        utc.setTimeInMillis(item.startAt * 1000L);
        dia.clear();
        dia.set(utc.get(Calendar.YEAR), utc.get(Calendar.MONTH), utc.get(Calendar.DAY_OF_MONTH));
        return dia;
    }

    /** Los días de calendario de hoy a `dia` (negativos si ya pasó); el cambio de hora no los descuadra. */
    private static int diasDesdeHoy(Calendar dia, Date now) {
        Calendar hoy = (Calendar) dia.clone();
        hoy.setTime(now);
        Calendar ese = (Calendar) dia.clone();
        for (Calendar c : new Calendar[] {hoy, ese}) {
            c.set(Calendar.HOUR_OF_DAY, 0);
            c.set(Calendar.MINUTE, 0);
            c.set(Calendar.SECOND, 0);
            c.set(Calendar.MILLISECOND, 0);
        }
        return (int) Math.round((ese.getTimeInMillis() - hoy.getTimeInMillis()) / (double) DateUtils.DAY_IN_MILLIS);
    }

    /** La fecha corta de una fila («6 dic»), o la hora del teléfono si es de hoy. */
    private static String formatCompactTimestamp(long epoch, Textos t) {
        if (epoch <= 0) {
            return "";
        }
        Date d = new Date(epoch * 1000L);
        if (isSameDay(d, t.now, t.locale)) {
            return t.hora.format(d);
        }
        return new SimpleDateFormat("d MMM", t.locale).format(d);
    }

    /** K5/H2: hace cuánto («hace 2 h»), en minutos como poco; "" sin fecha. */
    private static String tiempoRelativo(long epoch, Textos t) {
        if (epoch <= 0) {
            return "";
        }
        return DateUtils.getRelativeTimeSpanString(epoch * 1000L, t.now.getTime(),
                DateUtils.MINUTE_IN_MILLIS, DateUtils.FORMAT_ABBREV_RELATIVE).toString();
    }

    /** El tipo de una fila por su ruta (fuentes.RutaAlbum, RutaFoto, RutaAgenda, RutaActividad en Go). */
    private static boolean deRuta(WidgetSnapshot.Item item, String camino) {
        return item.route.equals(camino) || item.route.startsWith(camino + "?");
    }

    /** C3/H5: un evento con hora que ya empezó y aún no ha terminado. */
    private static boolean enCurso(WidgetSnapshot.Item item, long ahora) {
        return !item.allDay && item.startAt > 0 && item.startAt <= ahora && ahora < item.endAt;
    }

    /** H5: un evento con hora que ya terminó (One lo sigue mandando hasta publicar otra vez). */
    private static boolean haTerminado(WidgetSnapshot.Item item, long ahora) {
        return !item.allDay && item.endAt > 0 && item.endAt <= ahora;
    }

    /** Un directo de Cast: Go lo marca con la insignia "LIVE", que no se enseña tal cual (K1). */
    private static boolean enDirecto(WidgetSnapshot.Item item) {
        return "LIVE".equals(item.badge);
    }

    /** K7: cuántos directos hay entre las filas. */
    private static int directos(WidgetSnapshot snapshot) {
        int n = 0;
        if (snapshot != null) {
            for (WidgetSnapshot.Item item : snapshot.items) {
                if (enDirecto(item)) {
                    n++;
                }
            }
        }
        return n;
    }

    /** C5: el primer evento con hora que aún no ha empezado, o -1. */
    private static int indiceSiguiente(List<WidgetSnapshot.Item> items, long ahora) {
        for (int i = 0; i < items.size(); i++) {
            WidgetSnapshot.Item item = items.get(i);
            if (!item.allDay && item.startAt > ahora) {
                return i;
            }
        }
        return -1;
    }

    /**
     * H7: en One, con actividad y sin filas de agenda (el contador de eventos dice que hoy
     * no queda nada), una fila sin ruta que lo dice y abre la app. Sin el contador, el
     * calendario no respondió y no se sabe: no se dice nada.
     */
    private static WidgetSnapshot.Item avisoSinAgenda(String product, WidgetSnapshot snapshot, Textos t) {
        String texto = t.rotulo("no_events_today");
        if (!"one".equals(product) || snapshot == null || snapshot.items.isEmpty() || texto.isEmpty()) {
            return null;
        }
        for (WidgetSnapshot.Item item : snapshot.items) {
            if (deRuta(item, "/agenda")) {
                return null;
            }
        }
        for (WidgetSnapshot.Counter c : snapshot.counters) {
            if ("events".equals(c.kind)) {
                return new WidgetSnapshot.Item(texto, "", "", "", 0, 0, false, false, false, "");
            }
        }
        return null;
    }

    /** H6: el saludo de la franja en que está el teléfono, o "" si el catálogo no lo trae. */
    private static String saludo(Textos t, TimeZone zona) {
        Calendar ahora = Calendar.getInstance(zona, t.locale);
        ahora.setTime(t.now);
        int hora = ahora.get(Calendar.HOUR_OF_DAY);
        // Antes de la primera franja (de 0 a 5) sigue siendo de noche.
        int franja = SALUDOS.length - 1;
        for (int i = 0; i < WidgetSnapshot.FRANJAS_DEL_SALUDO.length; i++) {
            if (hora >= WidgetSnapshot.FRANJAS_DEL_SALUDO[i]) {
                franja = i;
            }
        }
        return t.rotulo(SALUDOS[franja]);
    }

    /** C6: el día de hoy en Calendar (`/?date=AAAA-MM-DD`, como fuentes.RutaDia en Go). */
    private static String destinoDeHoy(String scheme, Textos t) {
        String ruta = "/?date=" + new SimpleDateFormat("yyyy-MM-dd", Locale.ROOT).format(t.now);
        return WidgetSnapshot.validRoute(ruta) ? scheme + ":" + ruta : scheme + ":/";
    }

    private static boolean isSameDay(Date a, Date b, Locale locale) {
        Calendar ca = Calendar.getInstance(locale);
        ca.setTime(a);
        Calendar cb = Calendar.getInstance(locale);
        cb.setTime(b);
        return ca.get(Calendar.ERA) == cb.get(Calendar.ERA)
                && ca.get(Calendar.YEAR) == cb.get(Calendar.YEAR)
                && ca.get(Calendar.DAY_OF_YEAR) == cb.get(Calendar.DAY_OF_YEAR);
    }

    private static TextPaint textPaint(float px, int color, boolean bold) {
        TextPaint p = new TextPaint(Paint.ANTI_ALIAS_FLAG | Paint.SUBPIXEL_TEXT_FLAG);
        p.setTextSize(px);
        p.setColor(color);
        p.setTypeface(Typeface.create(bold ? "sans-serif-medium" : "sans-serif",
                bold ? Typeface.BOLD : Typeface.NORMAL));
        return p;
    }

    private static int brandColor(String product, boolean night) {
        switch (product) {
            case "calendar": return Color.parseColor(night ? "#C084FC" : "#953BE7");
            case "mail":     return Color.parseColor(night ? "#FB7185" : "#DC3450");
            case "drive":    return Color.parseColor(night ? "#34D399" : "#16734D");
            case "notes":    return Color.parseColor(night ? "#FACC15" : "#B5860F");
            case "rooms":    return Color.parseColor(night ? "#818CF8" : "#4338CA");
            case "contacts": return Color.parseColor(night ? "#22D3EE" : "#0E7490");
            case "docs":     return Color.parseColor(night ? "#60A5FA" : "#2968EC");
            case "sheets":   return Color.parseColor(night ? "#A3E635" : "#4D7C0F");
            case "slides":   return Color.parseColor(night ? "#FB923C" : "#B05321");
            case "pdf":      return Color.parseColor(night ? "#F87171" : "#D83B35");
            case "bases":    return Color.parseColor(night ? "#D69E72" : "#8A4B2A");
            case "erp":      return Color.parseColor(night ? "#FBBF24" : "#B45309");
            case "photos":   return Color.parseColor(night ? "#4ADE80" : "#2F8A2A");
            case "cast":     return Color.parseColor(night ? "#FB7185" : "#9F1239");
            default:         return Color.parseColor(night ? "#FB923C" : "#C2410C");
        }
    }

    private static int parseHexColor(String hex, int fallback) {
        if (!WidgetSnapshot.isHexColor(hex)) {
            return fallback;
        }
        try {
            return Color.parseColor(hex);
        } catch (IllegalArgumentException ignored) {
            return fallback;
        }
    }

    private static int withAlpha(int color, int alpha) {
        return Color.argb(clamp(alpha, 0, 255), Color.red(color), Color.green(color), Color.blue(color));
    }

    private static int clamp(int value, int min, int max) {
        return Math.max(min, Math.min(max, value));
    }

    private static String counters(WidgetSnapshot snapshot, JSONObject labels, Locale locale) throws JSONException {
        if (snapshot == null) {
            return "";
        }
        List<String> lines = new ArrayList<>();
        for (WidgetSnapshot.Counter c : snapshot.counters) {
            if (lines.size() == 3) {
                break;
            }
            lines.add(rotuloContador(c, labels, locale));
        }
        return TextUtils.join("\n", lines);
    }

    /** Un contador con su rótulo: «3 sin leer», «2 Pendientes», «42 % Almacenamiento». */
    private static String rotuloContador(WidgetSnapshot.Counter c, JSONObject labels, Locale locale)
            throws JSONException {
        String valor = NumberFormat.getIntegerInstance(locale).format(c.value);
        if ("unread".equals(c.kind)) {
            JSONObject forms = labels.getJSONObject("unread");
            String plural = PluralRules.forLocale(locale).select(c.value);
            return forms.optString(plural, forms.getString("other")).replace("{count}", valor);
        }
        if ("storage_percent".equals(c.kind)) {
            valor = NumberFormat.getPercentInstance(locale).format(c.value / 100.0);
        }
        return valor + " " + labels.getString(c.kind);
    }

    /**
     * Lo que el lector comprueba fuera del snapshot (formato 2). Con el broker, su estado en
     * una llamada: la marca de los widgets (de su época) y su generación, que es a la vez la
     * marca y la confirmación. Sin él, `sesion.epoca` (época y confirmación), `sesion.marca`
     * y el bloqueo de `ajustes.json`. En los dos, un `*.cerrada` en la carpeta lo oculta.
     *
     * Sin cuenta (ADR 0116), `equipo.epoca` y nada más: no hay sesión por la que preguntar al
     * broker. Una que no tiene su forma («?») no es la de nada publicado: no se enseña nada.
     */
    private static WidgetSnapshot.Entorno entorno(Context ctx, File dir) throws IOException, JSONException {
        File equipo = new File(dir, "equipo.epoca");
        if (equipo.exists()) {
            String epoca = file(equipo, 64);
            return WidgetSnapshot.Entorno.sinCuenta(epoca.matches("[0-9a-f]{32}\n") ? epoca.trim() : "?");
        }
        boolean cerrada = hayCierre(dir);
        Bundle broker = SesionCompartida.estadoWidgets(ctx);
        if (broker != null) {
            String generacion = broker.getString("generacion", "");
            return new WidgetSnapshot.Entorno(broker.getString("marca_widgets", ""), generacion, generacion,
                    cerrada, broker.getBoolean("bloqueo", true));
        }
        String marca = file(new File(dir, "sesion.marca"), 256);
        String[] epoca = file(new File(dir, "sesion.epoca"), 1024).split("\n", -1);
        File settingsFile = new File(dir, "ajustes.json");
        JSONObject settings = settingsFile.exists()
                ? object(file(settingsFile, WidgetSnapshot.MAX_BYTES)) : new JSONObject();
        Object locked = settings.opt("bloqueo");
        boolean bloqueo = locked != null && !Boolean.FALSE.equals(locked);
        if (epoca.length != 5 || epoca[0].length() != 32 || !epoca[4].isEmpty()) {
            return new WidgetSnapshot.Entorno("", "", marca, cerrada, true);
        }
        return new WidgetSnapshot.Entorno(epoca[0], epoca[3], marca, cerrada, bloqueo);
    }

    /** Algún `*.cerrada` (AlmacenSesion: un cierre de sesión). Sin poder listar, como si lo hubiera. */
    private static boolean hayCierre(File dir) {
        File[] ficheros = dir.listFiles();
        if (ficheros == null) {
            return true;
        }
        for (File f : ficheros) {
            if (f.isFile() && f.getName().endsWith(".cerrada")) {
                return true;
            }
        }
        return false;
    }

    private static boolean mismoEntorno(WidgetSnapshot.Entorno a, WidgetSnapshot.Entorno b) {
        return a.epoca.equals(b.epoca) && a.confirmada.equals(b.confirmada) && a.marca.equals(b.marca)
                && a.cerrada == b.cerrada && a.bloqueo == b.bloqueo && a.equipo.equals(b.equipo);
    }

    private static WidgetSnapshot load(Context ctx, String product) {
        try {
            KeyguardManager lock = ctx.getSystemService(KeyguardManager.class);
            if (lock == null || lock.isDeviceLocked()) {
                return null;
            }
            File dir = carpeta(ctx);
            WidgetSnapshot.Entorno before = entorno(ctx, dir);
            if (!before.permite()) {
                return null;
            }
            JSONObject json = object(file(new File(dir, "widgets/" + ctx.getPackageName() + ".json"),
                    WidgetSnapshot.MAX_BYTES));
            subsetKeys(json, REQUIRED_SNAPSHOT_KEYS, ALLOWED_SNAPSHOT_KEYS);

            JSONArray counters = json.getJSONArray("counters");
            if (counters.length() > 12) {
                return null;
            }
            List<WidgetSnapshot.Counter> values = new ArrayList<>();
            for (int n = 0; n < counters.length(); n++) {
                JSONObject c = counters.getJSONObject(n);
                exactKeys(c, COUNTER_KEYS);
                values.add(new WidgetSnapshot.Counter(string(c, "kind"), integer(c, "value")));
            }

            List<WidgetSnapshot.Item> parsedItems = new ArrayList<>();
            if (json.has("items")) {
                Object rawItems = json.get("items");
                if (!(rawItems instanceof JSONArray)) {
                    return null;
                }
                JSONArray itemArr = (JSONArray) rawItems;
                if (itemArr.length() > WidgetSnapshot.MAX_ITEMS) {
                    return null;
                }
                for (int n = 0; n < itemArr.length(); n++) {
                    Object rowObj = itemArr.get(n);
                    if (!(rowObj instanceof JSONObject)) {
                        return null;
                    }
                    JSONObject row = (JSONObject) rowObj;
                    subsetKeys(row, keys("title"), ALLOWED_ITEM_KEYS);
                    parsedItems.add(new WidgetSnapshot.Item(
                            string(row, "title"),
                            optionalString(row, "subtitle"),
                            optionalString(row, "badge"),
                            optionalString(row, "color"),
                            optionalInteger(row, "start_at"),
                            optionalInteger(row, "end_at"),
                            optionalBoolean(row, "all_day"),
                            optionalBoolean(row, "unread"),
                            optionalBoolean(row, "done"),
                            optionalString(row, "route"),
                            optionalString(row, "ref"),
                            optionalString(row, "action")));
                }
            }

            Object active = json.get("active");
            if (!(active instanceof Boolean)) {
                return null;
            }
            WidgetSnapshot snapshot = new WidgetSnapshot(integer(json, "version"), string(json, "product"),
                    string(json, "generation"), integer(json, "updated_at"), integer(json, "expires_at"),
                    (Boolean) active, values, parsedItems, rejilla(json, "calendar"), rejilla(json, "calendar_next"),
                    optionalBoolean(json, "app_only"));
            WidgetSnapshot.Entorno after = entorno(ctx, dir);
            if (!mismoEntorno(before, after) || !snapshot.visible(product, after, System.currentTimeMillis() / 1000)) {
                return null;
            }
            return snapshot;
        } catch (IOException | JSONException | RuntimeException ignored) {
            return null;
        }
    }

    /** La rejilla de un mes; null si no viene. Una que no tiene su forma tira el snapshot entero. */
    private static WidgetSnapshot.CalendarGrid rejilla(JSONObject json, String clave) throws JSONException {
        if (!json.has(clave)) {
            return null;
        }
        JSONObject cal = json.getJSONObject(clave);
        subsetKeys(cal, REQUIRED_CALENDAR_KEYS, ALLOWED_CALENDAR_KEYS);
        List<Integer> ocupados = new ArrayList<>();
        if (cal.has("busy_days")) {
            JSONArray dias = cal.getJSONArray("busy_days");
            for (int n = 0; n < dias.length(); n++) {
                Object dia = dias.get(n);
                if (n >= 31 || !(dia instanceof Integer)) {
                    throw new JSONException("busy_days");
                }
                ocupados.add((Integer) dia);
            }
        }
        Map<String, String> colores = new HashMap<>();
        if (cal.has("day_colors")) {
            JSONObject porDia = cal.getJSONObject("day_colors");
            for (Iterator<String> it = porDia.keys(); it.hasNext();) {
                String dia = it.next();
                colores.put(dia, string(porDia, dia));
            }
        }
        return new WidgetSnapshot.CalendarGrid(exactInt(cal, "year"), exactInt(cal, "month"), ocupados, colores);
    }

    // ---- Lo que se pide desde el widget (ADR 0096) ----

    private static File carpeta(Context ctx) {
        return new File(ctx.getFilesDir(), ".config/sytue");
    }

    private static File cola(Context ctx) {
        return new File(carpeta(ctx), WidgetSnapshot.CARPETA_ACCIONES + "/" + ctx.getPackageName() + ".json");
    }

    private static void clickAccion(Context ctx, RemoteViews views, int id, String ref, String action) {
        // El ref va también en `data`: sin él, todas las casillas serían el mismo PendingIntent.
        Intent intent = new Intent(ACCION).setClass(ctx, Widgets.class)
                .setData(Uri.fromParts("sytue-widget", ref, null))
                .putExtra("ref", ref).putExtra("action", action);
        views.setOnClickPendingIntent(id, PendingIntent.getBroadcast(ctx, 0, intent,
                PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT));
    }

    /**
     * La casilla pulsada: si el snapshot que se ve la ofrece, se APUNTA en la cola que toma la
     * app, se repinta con la tarea hecha y se pide el trabajo que la hace con su sesión, con o
     * sin ventana. El receptor sigue sin red y sin sesión.
     */
    private static void pedirAccion(Context ctx, String ref, String action) {
        JSONObject config = configuracion(ctx);
        try {
            WidgetSnapshot s = config == null ? null : load(ctx, config.getString("product"));
            if (s == null || !s.ofrece(ref, action)) {
                return;
            }
            List<WidgetSnapshot.Accion> acciones = WidgetSnapshot.anadir(leerCola(ctx, s.generation),
                    new WidgetSnapshot.Accion(ref, action, System.currentTimeMillis() / 1000L));
            escribir(cola(ctx), WidgetSnapshot.colaJson(s.generation, acciones));
        } catch (IOException | JSONException | RuntimeException sinApuntar) {
            return;
        }
        actualizar(ctx);
        RefrescoWidgets.relevo(ctx);
    }

    /** Lo ya pedido en esta época; vacío si no hay cola, es de otra o no se entiende. */
    private static List<WidgetSnapshot.Accion> leerCola(Context ctx, String generation) {
        List<WidgetSnapshot.Accion> acciones = new ArrayList<>();
        try {
            JSONObject json = object(file(cola(ctx), 4 * 1024));
            if (integer(json, "version") != WidgetSnapshot.VERSION_ANEJOS || !generation.equals(string(json, "generation"))) {
                return acciones;
            }
            JSONArray filas = json.getJSONArray("actions");
            for (int n = 0; n < Math.min(filas.length(), WidgetSnapshot.MAX_ACCIONES); n++) {
                JSONObject a = filas.getJSONObject(n);
                if (WidgetSnapshot.accionValida(string(a, "ref"), string(a, "action"))) {
                    acciones.add(new WidgetSnapshot.Accion(string(a, "ref"), string(a, "action"), integer(a, "at")));
                }
            }
        } catch (IOException | JSONException sinCola) {
            // Sin cola, o una que no se entiende: se empieza de cero.
        }
        return acciones;
    }

    private static Set<String> pedidas(Context ctx, String generation) {
        Set<String> refs = new HashSet<>();
        for (WidgetSnapshot.Accion a : leerCola(ctx, generation)) {
            refs.add(a.ref);
        }
        return refs;
    }

    /** Entero o nada: un temporal en la misma carpeta y un renombrado. */
    private static void escribir(File destino, String texto) throws IOException {
        File dir = destino.getParentFile();
        if (!dir.isDirectory() && !dir.mkdirs()) {
            throw new IOException("widgets dir");
        }
        File temporal = new File(dir, destino.getName() + ".tmp");
        try (FileOutputStream out = new FileOutputStream(temporal)) {
            out.write(texto.getBytes(StandardCharsets.UTF_8));
        }
        if (!temporal.renameTo(destino)) {
            throw new IOException("widgets rename");
        }
    }

    // ---- El lienzo diseñado con Fyne (ADR 0096) ----

    /** Lo que pintó la app para un widget y un tema: la imagen, sus zonas y hasta cuándo vale. */
    private static final class Lienzo {
        final Bitmap imagen;
        final List<WidgetSnapshot.Zona> zonas;
        final long validoHasta;

        Lienzo(Bitmap imagen, List<WidgetSnapshot.Zona> zonas, long validoHasta) {
            this.imagen = imagen;
            this.zonas = zonas;
            this.validoHasta = validoHasta;
        }
    }

    private static File carpetaLienzo(Context ctx) {
        return new File(carpeta(ctx), WidgetSnapshot.CARPETA_LIENZOS + "/" + ctx.getPackageName());
    }

    /**
     * Dice a la app cuánto mide cada widget puesto, para que lo pinte a su tamaño: uno por
     * widget (`android` y su número). Solo escribe si ha cambiado.
     */
    private static void pedirSuperficies(Context ctx, List<String> superficies) {
        if (superficies.isEmpty()) {
            return;
        }
        String json = "{\"version\":" + WidgetSnapshot.VERSION_ANEJOS + ",\"surfaces\":["
                + TextUtils.join(",", superficies.subList(0, Math.min(superficies.size(), WidgetSnapshot.MAX_SUPERFICIES))) + "]}";
        File destino = new File(carpetaLienzo(ctx), WidgetSnapshot.SUPERFICIES);
        try {
            if (!destino.isFile() || !json.equals(file(destino, 4 * 1024))) {
                escribir(destino, json);
            }
        } catch (IOException sinSuperficies) {
            // Sin ellas la app no pinta y el widget sigue en nativo.
        }
    }

    /**
     * El lienzo de este widget para este snapshot, o null, que es pintar en nativo: si es de
     * otro snapshot, ya no vale, no es de este tamaño, la imagen no es la del manifiesto o
     * alguna zona pide algo que el widget no ofrece.
     */
    private static Lienzo leerLienzo(Context ctx, WidgetSnapshot s, int widget, int ancho, int alto, boolean night,
            JSONArray acciones, long now) {
        try {
            File dir = carpetaLienzo(ctx);
            JSONObject m = object(file(new File(dir, WidgetSnapshot.MANIFIESTO), 32 * 1024));
            long validoHasta = integer(m, "valid_until");
            if (integer(m, "version") != WidgetSnapshot.VERSION_ANEJOS || !s.product.equals(string(m, "product"))
                    || !s.generation.equals(string(m, "generation")) || s.updatedAt != integer(m, "updated_at")
                    || now >= validoHasta) {
                return null;
            }
            Set<String> declaradas = new HashSet<>();
            for (int n = 0; n < acciones.length(); n++) {
                declaradas.add(acciones.getString(n));
            }
            String familia = "android" + widget;
            String tema = night ? "dark" : "light";
            JSONArray renders = m.getJSONArray("renders");
            for (int n = 0; n < renders.length(); n++) {
                JSONObject r = renders.getJSONObject(n);
                if (!familia.equals(string(r, "family")) || !tema.equals(string(r, "variant"))) {
                    continue;
                }
                double w = r.getDouble("width");
                double h = r.getDouble("height");
                if (Math.abs(w - ancho) > 1 || Math.abs(h - alto) > 1) {
                    return null;
                }
                List<WidgetSnapshot.Zona> zonas = new ArrayList<>();
                JSONArray filas = r.optJSONArray("zones");
                for (int i = 0; filas != null && i < filas.length(); i++) {
                    JSONObject z = filas.getJSONObject(i);
                    WidgetSnapshot.Zona zona = new WidgetSnapshot.Zona(z.getDouble("x"), z.getDouble("y"), z.getDouble("w"),
                            z.getDouble("h"), string(z, "kind"), optionalString(z, "route"), optionalString(z, "ref"),
                            optionalString(z, "action"), optionalString(z, "label"));
                    if (i >= WidgetSnapshot.MAX_ZONAS || !s.zonaValida(zona, w, h, declaradas)) {
                        return null;
                    }
                    zonas.add(zona);
                }
                byte[] png;
                try (InputStream in = new FileInputStream(new File(dir, familia + "." + tema + ".png"))) {
                    png = bytes(in, WidgetSnapshot.MAX_BYTES_IMAGEN);
                }
                Bitmap imagen = WidgetSnapshot.sha256(png).equals(string(r, "sha256"))
                        ? BitmapFactory.decodeByteArray(png, 0, png.length) : null;
                return imagen == null ? null : new Lienzo(imagen, zonas, validoHasta);
            }
        } catch (IOException | JSONException | RuntimeException sinLienzo) {
            // En nativo.
        }
        return null;
    }

    /**
     * La imagen a sangre con sus zonas encima, cada una en su sitio en dp. Las rutas salen del
     * snapshot y del catálogo de la APK, nunca del manifiesto. El «Actualizado» va en el margen
     * de abajo, que el diseño deja libre: con el teléfono bloqueado nadie quita la imagen.
     */
    private static RemoteViews vistaDelLienzo(Context ctx, Lienzo lienzo, WidgetSnapshot s, String scheme, int widget,
            String actualizado, int brand) {
        String pkg = ctx.getPackageName();
        RemoteViews views = new RemoteViews(pkg, resource(ctx, "layout", "sytue_widget_canvas"));
        clickDestination(ctx, views, android.R.id.background, scheme + ":/", widget, 0);
        views.setImageViewBitmap(resource(ctx, "id", "sytue_widget_canvas_image"), lienzo.imagen);
        views.setTextViewText(resource(ctx, "id", "sytue_widget_canvas_updated"), actualizado);
        int zonas = resource(ctx, "id", "sytue_widget_canvas_zones");
        int zonaId = resource(ctx, "id", "sytue_widget_zone");
        views.removeAllViews(zonas);
        for (WidgetSnapshot.Zona z : lienzo.zonas) {
            RemoteViews zona = new RemoteViews(pkg, resource(ctx, "layout", "sytue_widget_zone"));
            zona.setViewLayoutMargin(zonaId, RemoteViews.MARGIN_LEFT, (float) z.x, TypedValue.COMPLEX_UNIT_DIP);
            zona.setViewLayoutMargin(zonaId, RemoteViews.MARGIN_TOP, (float) z.y, TypedValue.COMPLEX_UNIT_DIP);
            zona.setViewLayoutWidth(zonaId, (float) z.w, TypedValue.COMPLEX_UNIT_DIP);
            zona.setViewLayoutHeight(zonaId, (float) z.h, TypedValue.COMPLEX_UNIT_DIP);
            zona.setContentDescription(zonaId, z.label);
            if ("action".equals(z.kind) && s.ofrece(z.ref, z.action)) {
                clickAccion(ctx, zona, zonaId, z.ref, z.action);
            } else if ("action".equals(z.kind)) {
                // Ya pedida: marcada hasta que la app publique.
                zona.setTextViewText(zonaId, "✓");
                zona.setTextColor(zonaId, brand);
            } else {
                String destino = "item".equals(z.kind) ? WidgetSnapshot.destinoDeFila(scheme, s.filaDeRuta(z.route))
                        : "route".equals(z.kind) ? scheme + ":/?action=" + z.route : scheme + ":/";
                clickDestination(ctx, zona, zonaId, destino, widget, 0);
            }
            views.addView(zonas, zona);
        }
        return views;
    }

    private static int resource(Context ctx, String type, String name) {
        return ctx.getResources().getIdentifier(name, type, ctx.getPackageName());
    }

    private static String file(File path, int limit) throws IOException {
        try (InputStream in = new FileInputStream(path)) {
            return read(in, limit);
        }
    }

    private static String read(InputStream in, int limit) throws IOException {
        return new String(bytes(in, limit), StandardCharsets.UTF_8);
    }

    private static byte[] bytes(InputStream in, int limit) throws IOException {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        byte[] buffer = new byte[4096];
        int n;
        while ((n = in.read(buffer)) != -1) {
            if (out.size() + n > limit) {
                throw new IOException("widget size");
            }
            out.write(buffer, 0, n);
        }
        return out.toByteArray();
    }

    private static JSONObject object(String text) throws JSONException {
        JSONTokener tokens = new JSONTokener(text);
        Object value = tokens.nextValue();
        if (!(value instanceof JSONObject) || tokens.nextClean() != 0) {
            throw new JSONException("widget object");
        }
        return (JSONObject) value;
    }

    private static String string(JSONObject obj, String key) throws JSONException {
        Object value = obj.get(key);
        if (!(value instanceof String)) {
            throw new JSONException("widget string");
        }
        return (String) value;
    }

    private static String optionalString(JSONObject obj, String key) throws JSONException {
        if (!obj.has(key)) {
            return "";
        }
        return string(obj, key);
    }

    private static long integer(JSONObject obj, String key) throws JSONException {
        Object value = obj.get(key);
        if (!(value instanceof Long) && !(value instanceof Integer)) {
            throw new JSONException("widget integer");
        }
        return ((Number) value).longValue();
    }

    private static int exactInt(JSONObject obj, String key) throws JSONException {
        long val = integer(obj, key);
        if (val < Integer.MIN_VALUE || val > Integer.MAX_VALUE) {
            throw new JSONException("widget int range");
        }
        return (int) val;
    }

    private static long optionalInteger(JSONObject obj, String key) throws JSONException {
        if (!obj.has(key)) {
            return 0L;
        }
        return integer(obj, key);
    }

    private static boolean optionalBoolean(JSONObject obj, String key) throws JSONException {
        if (!obj.has(key)) {
            return false;
        }
        Object value = obj.get(key);
        if (!(value instanceof Boolean)) {
            throw new JSONException("widget boolean");
        }
        return (Boolean) value;
    }

    private static Set<String> keys(String... values) {
        return new HashSet<>(Arrays.asList(values));
    }

    private static void exactKeys(JSONObject obj, Set<String> expected) throws JSONException {
        subsetKeys(obj, expected, expected);
    }

    private static void subsetKeys(JSONObject obj, Set<String> required, Set<String> allowed) throws JSONException {
        int foundRequired = 0;
        for (Iterator<String> it = obj.keys(); it.hasNext();) {
            String k = it.next();
            if (!allowed.contains(k) || JSONObject.NULL.equals(obj.get(k))) {
                throw new JSONException("widget key");
            }
            if (required.contains(k)) {
                foundRequired++;
            }
        }
        if (foundRequired != required.size()) {
            throw new JSONException("widget required keys");
        }
    }
}
