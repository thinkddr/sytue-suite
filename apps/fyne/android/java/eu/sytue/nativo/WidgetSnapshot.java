// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.Calendar;
import java.util.Arrays;
import java.util.Collections;
import java.util.HashMap;
import java.util.HashSet;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import java.util.TimeZone;
import java.util.regex.Pattern;

/**
 * Contrato de apps/nucleo/widgets (formato 3), sin dependencias de Android ni acceso a
 * secretos. Los mismos casos que Go y Swift: apps/nucleo/widgets/testdata/contrato.tsv.
 */
public final class WidgetSnapshot {
    /**
     * Solo el formato 3: `generation` es la época de identidad, no la marca de sesión, y
     * cada fila puede llevar su ruta dentro de la app (`route`, widgets.ValidRoute en Go).
     */
    public static final long VERSION = 3;
    /** Caducidad máxima, 24 h: pasado un día el «hoy» sería el de ayer (ADR 0078). */
    public static final long MAX_AGE = 86400;
    /** Por debajo de 15 min el dato se considera vivo (Snapshot.Rancio en Go). */
    public static final long FRESCO = 900;
    public static final int MAX_BYTES = 16 * 1024;
    public static final int MAX_ITEMS = 8;
    /** El tope de la ruta de una fila (widgets.MaxRouteBytes). */
    public static final int MAX_ROUTE_BYTES = 512;
    /** Lo que se pide desde el widget y lo que la app pinta con Fyne para él (ADR 0096). */
    public static final String CARPETA_ACCIONES = "widgets/acciones";
    public static final String CARPETA_LIENZOS = "widgets/lienzos";
    public static final String MANIFIESTO = "manifiesto.json";
    public static final String SUPERFICIES = "superficies.json";
    /** El formato de la cola, del manifiesto y de las superficies. */
    public static final int VERSION_ANEJOS = 1;
    public static final int MAX_ACCIONES = 16;
    public static final int MAX_ZONAS = 24;
    public static final int MAX_SUPERFICIES = 8;
    public static final int MAX_BYTES_IMAGEN = 2 * 1024 * 1024;
    /** refPattern de Go: un identificador opaco, nunca una URL ni una ruta. */
    private static final Pattern REF = Pattern.compile("[A-Za-z0-9][A-Za-z0-9._:-]{0,79}");
    private static final long MAX_TIMESTAMP = 10_000_000_000L;
    private static final Set<String> KINDS = new HashSet<>(Arrays.asList("unread", "files", "events", "documents",
            "contacts", "notes", "rows", "pending", "channels", "photos", "episodes", "apps", "calendars", "address_books", "storage_percent"));

    public static final class Counter {
        public final String kind;
        public final long value;

        public Counter(String kind, long value) {
            this.kind = kind;
            this.value = value;
        }
    }

    public static final class Item {
        public final String title;
        public final String subtitle;
        public final String badge;
        public final String color;
        public final long startAt;
        public final long endAt;
        public final boolean allDay;
        public final boolean unread;
        public final boolean done;
        /** Ruta dentro de la propia app (`/edit?id=…`), o "" si la fila no lleva a nada suyo. */
        public final String route;
        /** El id opaco y la acción que ofrece la fila («complete»), o "" las dos. */
        public final String ref;
        public final String action;

        public Item(String title, String subtitle, String badge, String color,
                long startAt, long endAt, boolean allDay, boolean unread, boolean done) {
            this(title, subtitle, badge, color, startAt, endAt, allDay, unread, done, "");
        }

        public Item(String title, String subtitle, String badge, String color,
                long startAt, long endAt, boolean allDay, boolean unread, boolean done, String route) {
            this(title, subtitle, badge, color, startAt, endAt, allDay, unread, done, route, "", "");
        }

        public Item(String title, String subtitle, String badge, String color,
                long startAt, long endAt, boolean allDay, boolean unread, boolean done, String route,
                String ref, String action) {
            this.title = title;
            this.subtitle = subtitle == null ? "" : subtitle;
            this.badge = badge == null ? "" : badge;
            this.color = color == null ? "" : color;
            this.startAt = startAt;
            this.endAt = endAt;
            this.allDay = allDay;
            this.unread = unread;
            this.done = done;
            this.route = route == null ? "" : route;
            this.ref = ref == null ? "" : ref;
            this.action = action == null ? "" : action;
        }

        /** La fila lleva una casilla que se puede pulsar. */
        public boolean seCompleta() {
            return "complete".equals(action) && !done;
        }
    }

    public static final class CalendarGrid {
        public final int year;
        public final int month;
        public final List<Integer> busyDays;
        public final Map<String, String> dayColors;

        public CalendarGrid(int year, int month, List<Integer> busyDays, Map<String, String> dayColors) {
            this.year = year;
            this.month = month;
            this.busyDays = busyDays == null ? Collections.emptyList()
                    : Collections.unmodifiableList(new ArrayList<>(busyDays));
            this.dayColors = dayColors == null ? Collections.emptyMap()
                    : Collections.unmodifiableMap(new HashMap<>(dayColors));
        }
    }

    /**
     * Lo que el lector comprueba FUERA del snapshot (widgets.Entorno en Go): la época
     * actual, la marca con que se confirmó, la marca de sesión actual, si hay un cierre
     * (`*.cerrada`) y el bloqueo de la suite. O, sin cuenta, la época de este equipo
     * (`equipo.epoca`): si la hay manda ella y lo de la sesión no cuenta.
     */
    public static final class Entorno {
        public final String epoca;
        public final String confirmada;
        public final String marca;
        public final boolean cerrada;
        public final boolean bloqueo;
        public final String equipo;

        /** El de un equipo sin cuenta: solo su época. */
        public static Entorno sinCuenta(String equipo) {
            return new Entorno("", "", "", false, false, equipo);
        }

        public Entorno(String epoca, String confirmada, String marca, boolean cerrada, boolean bloqueo) {
            this(epoca, confirmada, marca, cerrada, bloqueo, "");
        }

        public Entorno(String epoca, String confirmada, String marca, boolean cerrada, boolean bloqueo,
                String equipo) {
            this.epoca = epoca == null ? "" : epoca;
            this.confirmada = confirmada == null ? "" : confirmada;
            this.marca = marca == null ? "" : marca;
            this.cerrada = cerrada;
            this.bloqueo = bloqueo;
            this.equipo = equipo == null ? "" : equipo;
        }

        /** La única época cuyos snapshots se pueden enseñar; "" si ninguno. */
        public String generacion() {
            if (!equipo.isEmpty()) {
                return equipo;
            }
            return !bloqueo && !cerrada && !marca.isEmpty() && confirmada.equals(marca) ? epoca : "";
        }

        public boolean permite() {
            return !generacion().isEmpty();
        }
    }

    public final long version;
    public final String product;
    public final String generation;
    public final long updatedAt;
    public final long expiresAt;
    public final boolean active;
    public final List<Counter> counters;
    public final List<Item> items;
    public final CalendarGrid calendar;
    /** `calendar_next`: la rejilla del mes que viene, si el snapshot puede seguir a la vista en él. */
    public final CalendarGrid calendarNext;
    /**
     * `app_only`: lo publicado salió del repositorio privado, que solo se relee con la app
     * abierta (Snapshot.SoloConLaApp en Go). Ya rancio, el widget lo dice (pideAbrir).
     */
    public final boolean soloConLaApp;

    public WidgetSnapshot(long version, String product, String generation, long updatedAt,
            long expiresAt, boolean active, List<Counter> counters) {
        this(version, product, generation, updatedAt, expiresAt, active, counters, null, null);
    }

    public WidgetSnapshot(long version, String product, String generation, long updatedAt,
            long expiresAt, boolean active, List<Counter> counters, List<Item> items, CalendarGrid calendar) {
        this(version, product, generation, updatedAt, expiresAt, active, counters, items, calendar, false);
    }

    public WidgetSnapshot(long version, String product, String generation, long updatedAt,
            long expiresAt, boolean active, List<Counter> counters, List<Item> items, CalendarGrid calendar,
            boolean soloConLaApp) {
        this(version, product, generation, updatedAt, expiresAt, active, counters, items, calendar, null, soloConLaApp);
    }

    public WidgetSnapshot(long version, String product, String generation, long updatedAt,
            long expiresAt, boolean active, List<Counter> counters, List<Item> items, CalendarGrid calendar,
            CalendarGrid calendarNext, boolean soloConLaApp) {
        this.soloConLaApp = soloConLaApp;
        this.version = version;
        this.product = product;
        this.generation = generation;
        this.updatedAt = updatedAt;
        this.expiresAt = expiresAt;
        this.active = active;
        this.counters = counters == null ? Collections.emptyList()
                : Collections.unmodifiableList(new ArrayList<>(counters));
        this.items = items == null ? Collections.emptyList()
                : Collections.unmodifiableList(new ArrayList<>(items));
        this.calendar = calendar;
        this.calendarNext = calendarNext;
    }

    public static int daysInMonth(int year, int month) {
        switch (month) {
            case 1: case 3: case 5: case 7: case 8: case 10: case 12:
                return 31;
            case 4: case 6: case 9: case 11:
                return 30;
            case 2:
                boolean leap = (year % 4 == 0 && year % 100 != 0) || (year % 400 == 0);
                return leap ? 29 : 28;
            default:
                return 0;
        }
    }

    public static boolean isHexColor(String s) {
        if (s == null || s.length() != 7 || s.charAt(0) != '#') {
            return false;
        }
        for (int i = 1; i < 7; i++) {
            char ch = s.charAt(i);
            if (!((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f'))) {
                return false;
            }
        }
        return true;
    }

    private static boolean validText(String s, int maxBytes) {
        if (s == null || s.toLowerCase(Locale.ROOT).contains("enc:v1:")) {
            return false;
        }
        byte[] bytes = s.getBytes(StandardCharsets.UTF_8);
        if (bytes.length > maxBytes) {
            return false;
        }
        for (int i = 0; i < s.length(); i++) {
            char ch = s.charAt(i);
            if (ch < 0x20 || ch == 0x7f) {
                return false;
            }
        }
        return true;
    }

    /**
     * widgets.ValidRoute: vacía (sin ruta), o hasta MAX_ROUTE_BYTES bytes que empiezan por
     * UNA barra, solo con letras y cifras ASCII, `-._~/?=&` y escapes `%XX` en mayúsculas,
     * y sin el marcador de cifrado escapado. El receptor la abre como `sytue-<producto>:` +
     * ruta: no puede llevar a otra app, a la web ni a otra cuenta.
     */
    public static boolean validRoute(String r) {
        if (r == null) {
            return false;
        }
        if (r.isEmpty()) {
            return true;
        }
        if (r.length() > MAX_ROUTE_BYTES || r.charAt(0) != '/' || r.startsWith("//")
                || r.toUpperCase(Locale.ROOT).contains("ENC%3AV1%3A")) {
            return false;
        }
        for (int i = 0; i < r.length(); i++) {
            char c = r.charAt(i);
            if (sinReservar(c) || c == '/' || c == '?' || c == '=' || c == '&') {
                continue;
            }
            if (c == '%' && i + 2 < r.length() && hexMayuscula(r.charAt(i + 1)) && hexMayuscula(r.charAt(i + 2))) {
                i += 2;
                continue;
            }
            return false;
        }
        return true;
    }

    private static boolean sinReservar(char c) {
        return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
                || c == '-' || c == '.' || c == '_' || c == '~';
    }

    private static boolean hexMayuscula(char c) {
        return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F');
    }

    /**
     * A dónde lleva tocar una fila: su ruta dentro de esta app con el esquema del catálogo
     * firmado (el JSON no lo elige), o la app si no tiene. La ruta ya pasó validRoute al
     * leer el snapshot; se vuelve a mirar aquí.
     */
    public static String destinoDeFila(String scheme, Item item) {
        if (item == null || item.route.isEmpty() || !validRoute(item.route)) {
            return scheme + ":/";
        }
        return scheme + ":" + item.route;
    }

    /**
     * Las acciones rápidas de cada producto, además de «open»: abren un formulario, una
     * pregunta o el selector del sistema que la persona confirma; un enlace nunca escribe
     * nada solo. La misma tabla en tools/internal/catalogo, tools/android-widgets y Snapshot.swift.
     */
    public static boolean accionPermitida(String product, String action) {
        if (product == null || action == null) {
            return false;
        }
        switch (action) {
            case "compose":
                return "mail".equals(product);
            case "create":
                // Docus, Calcus y Diapos preguntan antes de crear (editor.Portada.PreguntarCrear).
                return "calendar".equals(product) || "contacts".equals(product) || "notes".equals(product)
                        || "docs".equals(product) || "sheets".equals(product) || "slides".equals(product);
            case "upload":
                return "photos".equals(product);
            default:
                return false;
        }
    }

    public boolean visible(String expectedProduct, Entorno entorno, long now) {
        if (entorno == null || !entorno.permite() || !active || version != VERSION || product == null
                || !product.equals(expectedProduct)
                || generation == null || generation.isEmpty() || generation.length() > 128
                || !generation.equals(entorno.generacion()) || updatedAt <= 0 || updatedAt > now + 5
                || expiresAt <= now || expiresAt <= updatedAt || expiresAt - updatedAt > MAX_AGE
                || counters.size() > 12 || items.size() > MAX_ITEMS) {
            return false;
        }
        Set<String> seen = new HashSet<>();
        for (Counter c : counters) {
            if (c == null || !KINDS.contains(c.kind) || !seen.add(c.kind)
                    || c.value < 0 || c.value > 1_000_000_000_000L
                    || "storage_percent".equals(c.kind) && c.value > 100) {
                return false;
            }
        }
        for (Item item : items) {
            if (item == null || item.title == null || item.title.trim().isEmpty()
                    || !validText(item.title, 120)
                    || !validText(item.subtitle, 160)
                    || !validText(item.badge, 24)
                    || (!item.color.isEmpty() && !isHexColor(item.color))
                    || item.startAt < 0 || item.startAt > MAX_TIMESTAMP
                    || item.endAt < 0 || item.endAt > MAX_TIMESTAMP
                    || (item.endAt > 0 && item.startAt > 0 && item.endAt < item.startAt)
                    || !validRoute(item.route)
                    || !(item.ref.isEmpty() && item.action.isEmpty()) && !accionValida(item.ref, item.action)) {
                return false;
            }
        }
        return rejillaValida(calendar) && rejillaValida(calendarNext);
    }

    private static boolean rejillaValida(CalendarGrid calendar) {
        if (calendar == null) {
            return true;
        }
        if (calendar.year < 1970 || calendar.year > 2200 || calendar.month < 1 || calendar.month > 12) {
            return false;
        }
        int maxDay = daysInMonth(calendar.year, calendar.month);
        if (calendar.busyDays.size() > 31 || calendar.dayColors.size() > 31) {
            return false;
        }
        int previous = 0;
        for (Integer day : calendar.busyDays) {
            if (day == null || day < 1 || day > maxDay || day <= previous) {
                return false;
            }
            previous = day;
        }
        for (Map.Entry<String, String> entry : calendar.dayColors.entrySet()) {
            String key = entry.getKey();
            String color = entry.getValue();
            if (key == null || !isHexColor(color)) {
                return false;
            }
            try {
                int day = Integer.parseInt(key);
                if (!Integer.toString(day).equals(key) || day < 1 || day > maxDay) {
                    return false;
                }
            } catch (NumberFormatException ignored) {
                return false;
            }
        }
        return true;
    }

    /** El lector dice de cuándo es el dato a partir de FRESCO (Snapshot.Rancio en Go). */
    public boolean rancio(long now) {
        return now - updatedAt >= FRESCO;
    }

    /**
     * «Se actualiza con la app abierta» (Snapshot.PideAbrir en Go): un dato ya rancio del
     * repositorio privado, que ni el refresco sin ventana puede releer sin la clave.
     */
    public boolean pideAbrir(long now) {
        return soloConLaApp && rancio(now);
    }

    /**
     * widgets.Vigentes: en Calendar, un evento con hora vale mientras no haya terminado (o
     * no haya empezado); uno de día completo es FLOTANTE —medianoche UTC— y vale hasta la
     * medianoche local que sigue a su último día, con el final exclusivo. Sin fechas, vale.
     */
    public static boolean vigente(Item item, long now, TimeZone zona) {
        if (item.startAt == 0 && item.endAt == 0) {
            return true;
        }
        if (!item.allDay) {
            return item.endAt > now || item.startAt >= now;
        }
        return now < finDeDiaCompleto(item, zona);
    }

    /** La medianoche local que sigue al último día (UTC) de un evento de día completo. */
    static long finDeDiaCompleto(Item item, TimeZone zona) {
        long ultimo = item.endAt > item.startAt ? item.endAt - 1 : item.startAt;
        Calendar utc = Calendar.getInstance(TimeZone.getTimeZone("UTC"), Locale.ROOT);
        utc.setTimeInMillis(ultimo * 1000L);
        Calendar local = Calendar.getInstance(zona, Locale.ROOT);
        local.clear();
        local.set(utc.get(Calendar.YEAR), utc.get(Calendar.MONTH), utc.get(Calendar.DAY_OF_MONTH));
        local.add(Calendar.DAY_OF_MONTH, 1);
        return local.getTimeInMillis() / 1000L;
    }

    /**
     * Lo que se enseña a `now`: los contadores que siguen valiendo (contadorVigente), la
     * rejilla del mes en curso (rejilla) y, en Calendar, los eventos que no han terminado, por
     * día y, dentro del día, primero lo que tiene hora (widgets.Vigentes en Go, donde está el
     * porqué). Lo que empezó antes de hoy cuenta como de hoy.
     */
    public WidgetSnapshot conVigentes(long now, TimeZone zona) {
        List<Counter> cuentas = new ArrayList<>();
        for (Counter c : counters) {
            if (contadorVigente(c.kind, updatedAt, now, zona)) {
                cuentas.add(c);
            }
        }
        List<Item> quedan = items;
        if ("calendar".equals(product)) {
            quedan = new ArrayList<>();
            for (Item item : items) {
                if (vigente(item, now, zona)) {
                    quedan.add(item);
                }
            }
            long hoy = diaCivil(now, zona);
            Collections.sort(quedan, (a, b) -> {
                int orden = Long.compare(Math.max(dia(a, zona), hoy), Math.max(dia(b, zona), hoy));
                orden = orden != 0 ? orden : Boolean.compare(largo(a), largo(b));
                orden = orden != 0 ? orden : Long.compare(a.startAt, b.startAt);
                return orden != 0 ? orden : Long.compare(a.endAt, b.endAt);
            });
        }
        return new WidgetSnapshot(version, product, generation, updatedAt, expiresAt, active, cuentas, quedan,
                rejilla(now, zona), soloConLaApp);
    }

    /**
     * Los avisos del sistema que cambian lo pintado sin que nadie publique: la hora, la zona
     * y el idioma. Los declara el receptor (tools/android-widgets) y están entre los pocos
     * que Android entrega a un manifiesto; el cambio de claro a oscuro, no (Widgets.pintar).
     */
    static boolean cambiaLoPintado(String accion) {
        return "android.intent.action.TIME_SET".equals(accion)
                || "android.intent.action.TIMEZONE_CHANGED".equals(accion)
                || "android.intent.action.LOCALE_CHANGED".equals(accion);
    }

    /**
     * El contador de la cabecera: solo lo que pide algo a quien mira (sin leer o pendiente).
     * Un total suelto —«12» en Calendar, «340» en Photos— no dice de qué es. null si no hay.
     */
    Counter insignia() {
        for (Counter c : counters) {
            if (("unread".equals(c.kind) || "pending".equals(c.kind)) && c.value > 0) {
                return c;
            }
        }
        return null;
    }

    /** Si la rejilla del mes de `now` dice que hoy hay algo. */
    boolean hoyConEventos(long now, TimeZone zona) {
        CalendarGrid mes = rejilla(now, zona);
        Calendar hoy = Calendar.getInstance(zona, Locale.ROOT);
        hoy.setTimeInMillis(now * 1000L);
        return mes != null && mes.busyDays.contains(hoy.get(Calendar.DAY_OF_MONTH));
    }

    /**
     * Las insignias que son un marcador y no un texto: la clave de su rótulo, "" si no se
     * enseña (la carpeta de Drive ya lleva su icono) o null si la insignia va tal cual.
     */
    static String marcador(String insignia) {
        switch (insignia) {
            case "LIVE":
                return "live";
            case "FIRMAR":
                return "to_sign";
            case "DIR":
                return "";
            default:
                return null;
        }
    }

    /** Con solo la cuota, hasta un cuerpo de una fila puede mostrar la barra completa. */
    static boolean mostrarCuota(float alto, boolean soloCuota) {
        return alto >= (soloCuota ? 20f : 44f);
    }

    static String cuotaLeida(String titulo, long porcentaje, Locale locale) {
        return leido(titulo, java.text.NumberFormat.getPercentInstance(locale).format(porcentaje / 100.0));
    }

    /** Un tercio del espacio corresponde a la etiqueta derecha como máximo.
     * Se descuenta también el relleno de la cápsula y el hueco delante de ella. */
    static float anchoInsignia(float disponible, float escala) {
        return Math.max(0f, Math.min(58f * escala, disponible / 3f - 14f * escala));
    }

    /** Conserva las marcas combinantes del nombre incluso si el contacto usa NFD. */
    static String inicial(String nombre, Locale idioma) {
        String texto = nombre == null ? "" : nombre.trim();
        if (texto.isEmpty()) {
            return "•";
        }
        java.text.BreakIterator letras = java.text.BreakIterator.getCharacterInstance(idioma);
        letras.setText(texto);
        return texto.substring(0, letras.next()).toUpperCase(idioma);
    }

    /** Reparte hasta tres contadores en dos pisos si el lanzador deja más alto que ancho. */
    static int columnas(int cuantos, float ancho, float alto) {
        int n = Math.min(3, cuantos);
        if (n <= 1) {
            return n;
        }
        int caben = Math.max(1, (int) ((ancho + 6) / 78));
        int filas = Math.max(1, (int) ((alto + 6) / 40));
        return Math.min(n, Math.max(caben, (n + filas - 1) / filas));
    }

    /** Las filas son imágenes. A diferencia del título en sp, necesitan
     * aplicar la preferencia del usuario sin sobrepasar su alto real. */
    static float escalaTexto(float letra, float altoFila, boolean dosLineas) {
        float limite = altoFila / (dosLineas ? 26f : 17f);
        return Math.max(1f, Math.min(letra, Math.min(1.5f, limite)));
    }

    /** En meses de seis semanas el punto debe dejar libre la cifra del día. */
    static float radioEvento(float altoFila, float anchoDia, float escala, boolean compacto) {
        float deseado = Math.max(1f, (compacto ? 1.5f : 1.9f) * escala);
        return Math.min(deseado, Math.min(altoFila * 0.095f, anchoDia * 0.16f));
    }

    /** Tinta legible sobre colores arbitrarios de agendas y aplicaciones.
     * Compara el contraste con blanco y negro en luminancia lineal sRGB. */
    static int tintaSobre(int color) {
        double luz = 0.2126 * canal(color >> 16) + 0.7152 * canal(color >> 8) + 0.0722 * canal(color);
        return luz > 0.179 ? 0xff000000 : 0xffffffff;
    }

    private static double canal(int valor) {
        double c = (valor & 255) / 255.0;
        return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
    }

    /** El texto que lee TalkBack: las partes que hay, sin repetir ninguna. */
    static String leido(String... partes) {
        StringBuilder texto = new StringBuilder();
        for (String parte : new LinkedHashSet<>(Arrays.asList(partes))) {
            if (parte != null && !parte.isEmpty()) {
                texto.append(texto.length() == 0 ? "" : ", ").append(parte);
            }
        }
        return texto.toString();
    }

    /** El hueco entre filas (`layout_marginTop` de cada una en sytue_widget.xml), en dp. */
    static final int HUECO_FILA = 3;
    /** El alto de la barra de almacenamiento encima de las filas, en dp. */
    static final int ALTO_BARRA = 22;
    /** Las imágenes de fila del layout: debajo (o solas) y al lado de la rejilla. */
    static final int FILAS = 5;
    static final int FILAS_AL_LADO = 3;
    /** Por debajo de este alto, los números de una rejilla del mes no se leen. */
    static final int ALTO_MINIMO_REJILLA = 80;

    /**
     * El alto que le queda al cuerpo en un widget de `alto` dp, según sytue_widget.xml: 24 de
     * relleno, la cabecera (el icono, 20, o el título de 14 sp), «Actualizado» (2 y una línea
     * de 11 sp), 8 de márgenes y el pie (32). Con 68 fijos, que era la cuenta de antes,
     * sobraba una fila y se encogía contra el pie.
     */
    static int altoDelCuerpo(int alto, boolean actualizado, boolean pie, float letra) {
        float fuera = 24 + Math.max(20f, 18.6f * letra) + (actualizado ? 2 + 14.6f * letra : 0) + 8 + (pie ? 32 : 0);
        return Math.max(24 + HUECO_FILA, (int) (alto - fuera));
    }

    /**
     * Si cabe el pie («Abrir» y la acción): no, si con él no quedan dos filas. Tocar el
     * widget ya abre la app.
     */
    static boolean cabeElPie(int alto, boolean actualizado, float letra) {
        return altoDelCuerpo(alto, actualizado, true, letra) >= 2 * (24 + HUECO_FILA);
    }

    /** Cómo se reparte el cuerpo entre la rejilla, la barra y las filas; todo en dp. */
    static final class Reparto {
        final boolean alLado, debajo, barra;
        final int altoFila, filas, altoRejilla;

        Reparto(boolean alLado, boolean debajo, boolean barra, int altoFila, int filas, int altoRejilla) {
            this.alLado = alLado;
            this.debajo = debajo;
            this.barra = barra;
            this.altoFila = altoFila;
            this.filas = filas;
            this.altoRejilla = altoRejilla;
        }
    }

    /**
     * En Calendar, la rejilla al lado de las filas en el mediano y encima en el grande; en el
     * pequeño, o si no se leería, solo filas. En los demás, la barra de almacenamiento, si la
     * hay y cabe, y filas. Tantas como quepan enteras, y al menos una.
     */
    static Reparto repartir(boolean calendario, boolean almacen, int cuantas, int ancho, int alto) {
        boolean alLado = calendario && ancho >= 215 && alto >= ALTO_MINIMO_REJILLA && alto < 195;
        boolean debajo = calendario && alto >= 195;
        boolean barra = !calendario && almacen && alto >= ALTO_BARRA + 24 + HUECO_FILA;
        int altoFila = alLado ? (alto >= 3 * 33 ? 30 : 26) : debajo ? 32 : alto < 80 ? 24 : !calendario && alto >= 150 ? 34 : 30;
        int disponible = alto - (debajo ? 96 : barra ? ALTO_BARRA : 0);
        int maximo = alLado ? FILAS_AL_LADO : debajo ? 4 : FILAS;
        int filas = Math.max(1, Math.min(Math.min(maximo, cuantas), disponible / (altoFila + HUECO_FILA)));
        return new Reparto(alLado, debajo, barra, altoFila, filas,
                alLado ? alto : debajo ? alto - filas * (altoFila + HUECO_FILA) : 0);
    }

    /** Snapshot.ContadoresVigentes: los eventos de hoy (`events`) solo valen el día en que se publicaron. */
    static boolean contadorVigente(String kind, long updatedAt, long now, TimeZone zona) {
        return !"events".equals(kind) || diaCivil(updatedAt, zona) == diaCivil(now, zona);
    }

    /** Snapshot.Rejilla: la del mes de `now`, sea la publicada o la siguiente; null si ninguna. */
    CalendarGrid rejilla(long now, TimeZone zona) {
        Calendar hoy = Calendar.getInstance(zona, Locale.ROOT);
        hoy.setTimeInMillis(now * 1000L);
        for (CalendarGrid g : new CalendarGrid[] {calendar, calendarNext}) {
            if (g != null && g.year == hoy.get(Calendar.YEAR) && g.month == hoy.get(Calendar.MONTH) + 1) {
                return g;
            }
        }
        return null;
    }

    /** Item.Largo: de día completo, de 24 h o más, o sin fecha. */
    static boolean largo(Item item) {
        return item.allDay || item.startAt == 0 || item.endAt - item.startAt >= 86400;
    }

    /** El día en que empieza, contado desde 1970; el de uno de día completo es flotante (UTC). */
    private static long dia(Item item, TimeZone zona) {
        return item.allDay ? Math.floorDiv(item.startAt, 86400L) : diaCivil(item.startAt, zona);
    }

    private static long diaCivil(long epoch, TimeZone zona) {
        return Math.floorDiv(epoch + zona.getOffset(epoch * 1000L) / 1000L, 86400L);
    }

    /**
     * Las horas en que cambia el saludo de One (hub.MomentoDelDia): «Buenos días» desde las
     * 5, «Buenas tardes» desde las 12 y «Buenas noches» desde las 20 hasta las 5.
     */
    static final int[] FRANJAS_DEL_SALUDO = {5, 12, 20};

    /**
     * Cuándo hay que volver a pintar aunque nadie publique: la caducidad, el próximo evento
     * que deja de valer y la medianoche local (la rejilla y el «hoy» cambian). En Calendar
     * y en One, también el INICIO de cada evento con hora (pasa a «Ahora» y el siguiente es
     * otro); en One, además, su final (se apaga, no desaparece) y el próximo cambio de
     * saludo. Sin snapshot, solo la medianoche: la rejilla de Calendar se pinta igual. Los
     * segundos después de la medianoche dan margen a un reloj que llega justo.
     */
    public static long proximoRepintado(WidgetSnapshot snapshot, long now, TimeZone zona) {
        Calendar manana = Calendar.getInstance(zona, Locale.ROOT);
        manana.setTimeInMillis(now * 1000L);
        manana.set(Calendar.HOUR_OF_DAY, 0);
        manana.set(Calendar.MINUTE, 0);
        manana.set(Calendar.SECOND, 0);
        manana.set(Calendar.MILLISECOND, 0);
        manana.add(Calendar.DAY_OF_MONTH, 1);
        long proximo = manana.getTimeInMillis() / 1000L + 5;
        if (snapshot == null) {
            return proximo;
        }
        if (snapshot.expiresAt > now) {
            proximo = Math.min(proximo, snapshot.expiresAt);
        }
        // Cuando un dato del repositorio privado se pone rancio, el rótulo cambia (pideAbrir).
        if (snapshot.soloConLaApp && snapshot.updatedAt + FRESCO > now) {
            proximo = Math.min(proximo, snapshot.updatedAt + FRESCO);
        }
        boolean calendario = "calendar".equals(snapshot.product);
        boolean one = "one".equals(snapshot.product);
        if (calendario || one) {
            for (Item item : snapshot.items) {
                if (calendario) {
                    long cambio = item.allDay ? finDeDiaCompleto(item, zona)
                            : item.endAt > now ? item.endAt : item.startAt >= now ? item.startAt + 1 : 0;
                    if (cambio > now) {
                        proximo = Math.min(proximo, cambio);
                    }
                }
                if (item.allDay) {
                    continue;
                }
                if (item.startAt > now) {
                    proximo = Math.min(proximo, item.startAt);
                }
                if (one && item.endAt > now) {
                    proximo = Math.min(proximo, item.endAt);
                }
            }
        }
        if (one) {
            proximo = Math.min(proximo, proximaFranja(now, zona));
        }
        return proximo;
    }

    /**
     * El próximo cambio de saludo de One (FRANJAS_DEL_SALUDO), a la hora en punto: si el
     * repintado llegara antes, el saludo sería aún el de antes y esto pediría otro.
     */
    private static long proximaFranja(long now, TimeZone zona) {
        Calendar dia = Calendar.getInstance(zona, Locale.ROOT);
        dia.setTimeInMillis(now * 1000L);
        dia.set(Calendar.MINUTE, 0);
        dia.set(Calendar.SECOND, 0);
        dia.set(Calendar.MILLISECOND, 0);
        while (true) {
            for (int hora : FRANJAS_DEL_SALUDO) {
                dia.set(Calendar.HOUR_OF_DAY, hora);
                long cambio = dia.getTimeInMillis() / 1000L;
                if (cambio > now) {
                    return cambio;
                }
            }
            // Pasadas las 20 h, la de las 5 de mañana.
            dia.add(Calendar.DAY_OF_MONTH, 1);
        }
    }

    // ---- Lo que se pide desde el widget (ADR 0096) ----

    /** widgets.accionValida: hoy, solo completar una tarea por su id opaco. */
    public static boolean accionValida(String ref, String action) {
        return "complete".equals(action) && ref != null && REF.matcher(ref).matches();
    }

    /** Una petición del widget, como la lee la app (widgets.Accion). */
    public static final class Accion {
        public final String ref;
        public final String action;
        public final long at;

        public Accion(String ref, String action, long at) {
            this.ref = ref;
            this.action = action;
            this.at = at;
        }
    }

    /** El snapshot enseña `ref` con esa acción y sin hacer: es lo único que se deja pedir. */
    public boolean ofrece(String ref, String action) {
        for (Item item : items) {
            if (accionValida(ref, action) && item.ref.equals(ref) && item.action.equals(action) && !item.done) {
                return true;
            }
        }
        return false;
    }

    /** La cola con `nueva` al final: sin repetir ref y como mucho MAX_ACCIONES. */
    public static List<Accion> anadir(List<Accion> previas, Accion nueva) {
        List<Accion> cola = new ArrayList<>(previas);
        for (Accion a : cola) {
            if (a.ref.equals(nueva.ref)) {
                return cola;
            }
        }
        if (cola.size() < MAX_ACCIONES) {
            cola.add(nueva);
        }
        return cola;
    }

    /**
     * La cola que toma la app (widgets.tomarAcciones), con los mismos bytes que Swift
     * (testdata/cola.json). Nada que escapar: el ref y la acción ya han pasado por
     * accionValida y la época son 32 cifras hexadecimales.
     */
    public static String colaJson(String generation, List<Accion> acciones) {
        StringBuilder b = new StringBuilder("{\"version\":").append(VERSION_ANEJOS)
                .append(",\"generation\":\"").append(generation).append("\",\"actions\":[");
        String coma = "";
        for (Accion a : acciones) {
            b.append(coma).append("{\"ref\":\"").append(a.ref).append("\",\"action\":\"").append(a.action)
                    .append("\",\"at\":").append(a.at).append('}');
            coma = ",";
        }
        return b.append("]}").toString();
    }

    /** El snapshot con lo ya pedido pintado como hecho, hasta que la app publique. */
    public WidgetSnapshot conPendientes(Set<String> refs) {
        if (refs.isEmpty()) {
            return this;
        }
        List<Item> filas = new ArrayList<>();
        for (Item it : items) {
            filas.add(!refs.contains(it.ref) ? it : new Item(it.title, it.subtitle, it.badge, it.color,
                    it.startAt, it.endAt, it.allDay, false, true, it.route, it.ref, it.action));
        }
        return new WidgetSnapshot(version, product, generation, updatedAt, expiresAt, active, counters, filas, calendar,
                calendarNext, soloConLaApp);
    }

    // ---- El lienzo diseñado con Fyne (ADR 0096) ----

    /** Un área pulsable de la imagen, en dp de su superficie. */
    public static final class Zona {
        public final double x, y, w, h;
        public final String kind, route, ref, action, label;

        public Zona(double x, double y, double w, double h, String kind, String route, String ref,
                String action, String label) {
            this.x = x;
            this.y = y;
            this.w = w;
            this.h = h;
            this.kind = kind;
            this.route = route;
            this.ref = ref;
            this.action = action;
            this.label = label;
        }
    }

    /**
     * zonaValida de Go: dentro de la imagen y pidiendo solo lo que el widget ofrece —la ruta
     * de una de sus filas, la acción de uno de sus elementos o una acción rápida declarada—.
     */
    public boolean zonaValida(Zona z, double ancho, double alto, Set<String> declaradas) {
        if (!(z.x >= 0 && z.y >= 0 && z.w > 0 && z.h > 0 && z.x + z.w <= ancho + 0.5 && z.y + z.h <= alto + 0.5)
                || !validText(z.label, 120)) {
            return false;
        }
        boolean sinAccion = z.ref.isEmpty() && z.action.isEmpty();
        switch (z.kind) {
            case "open":
                return z.route.isEmpty() && sinAccion;
            case "route":
                return declaradas.contains(z.route) && accionPermitida(product, z.route) && sinAccion;
            case "item":
                return !z.route.isEmpty() && sinAccion && filaDeRuta(z.route) != null;
            case "action":
                return z.route.isEmpty() && accionDeUnaFila(z.ref, z.action);
            default:
                return false;
        }
    }

    /** La fila que lleva a `route`, o null. */
    public Item filaDeRuta(String route) {
        for (Item item : items) {
            if (item.route.equals(route)) {
                return item;
            }
        }
        return null;
    }

    // También la de una ya pedida: su zona sigue ahí, con la marca puesta.
    private boolean accionDeUnaFila(String ref, String action) {
        for (Item item : items) {
            if (!ref.isEmpty() && item.ref.equals(ref) && item.action.equals(action)) {
                return true;
            }
        }
        return false;
    }

    public static String sha256(byte[] datos) {
        try {
            StringBuilder b = new StringBuilder();
            for (byte x : MessageDigest.getInstance("SHA-256").digest(datos)) {
                b.append(String.format(Locale.ROOT, "%02x", x & 0xff));
            }
            return b.toString();
        } catch (NoSuchAlgorithmException imposible) {
            return "";
        }
    }

    /** Qué hacer con un widget ya puesto según el dispositivo y su anfitrión (Widgets.java). */
    public enum Pintado { PINTAR, CONSERVAR, EN_BLANCO }

    /** AppWidgetProviderInfo.WIDGET_CATEGORY_KEYGUARD, sin depender de Android. */
    public static final int CATEGORIA_KEYGUARD = 2;

    /**
     * Con el dispositivo bloqueado el receptor no lee nada (los datos van tras el bloqueo
     * del sistema). En la pantalla de inicio, que con el teléfono bloqueado no se ve, se
     * CONSERVA la última imagen: borrarla dejaba el widget en blanco al desbloquear, porque
     * nada garantiza repintar entonces. Un anfitrión de la pantalla de bloqueo
     * (KEYGUARD), que sí se ve bloqueado, se pinta EN BLANCO.
     */
    public static Pintado pintado(boolean dispositivoBloqueado, int categoriaAnfitrion) {
        if (!dispositivoBloqueado) {
            return Pintado.PINTAR;
        }
        return (categoriaAnfitrion & CATEGORIA_KEYGUARD) != 0 ? Pintado.EN_BLANCO : Pintado.CONSERVAR;
    }
}
