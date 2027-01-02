// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;
import java.util.TimeZone;

/**
 * El mismo contrato de privacidad que widgets_test.go, ejecutado en la JVM remota. El
 * primer argumento es apps/nucleo/widgets/testdata/contrato.tsv: los casos comunes con Go
 * y Swift no se copian aquí.
 */
public final class WidgetSnapshotPrueba {
    private static final long NOW = 1792500000L;
    private static int checks;

    private static void check(boolean ok, String message) {
        checks++;
        if (!ok) {
            throw new AssertionError(message);
        }
    }

    private static WidgetSnapshot make(long version, String product, String generation,
            long updated, long expires, boolean active, WidgetSnapshot.Counter... counters) {
        return new WidgetSnapshot(version, product, generation, updated, expires, active, Arrays.asList(counters));
    }

    private static final WidgetSnapshot.Entorno ENTORNO =
            new WidgetSnapshot.Entorno("generation-one", "marca", "marca", false, false);

    private static boolean visible(WidgetSnapshot s) {
        return s.visible("mail", ENTORNO, NOW);
    }

    private static String campo(String valor) {
        return "-".equals(valor) ? "" : valor;
    }

    /** Los casos de testdata/contrato.tsv, con la misma lectura que contrato_test.go. */
    private static void contrato(String fichero) throws IOException {
        int visibles = 0, rancios = 0, abrir = 0, vigentes = 0, rutas = 0, acciones = 0;
        int ordenes = 0, contadores = 0, meses = 0;
        for (String linea : Files.readAllLines(Paths.get(fichero), StandardCharsets.UTF_8)) {
            if (linea.isEmpty() || linea.startsWith("#")) {
                continue;
            }
            String[] c = linea.split("\t", -1);
            switch (c[0]) {
                case "visible": {
                    WidgetSnapshot.Entorno e = new WidgetSnapshot.Entorno(campo(c[2]), campo(c[3]), campo(c[4]),
                            "1".equals(c[5]), "1".equals(c[6]), campo(c[7]));
                    WidgetSnapshot s = new WidgetSnapshot(Long.parseLong(c[8]), "mail", campo(c[10]),
                            Long.parseLong(c[11]), Long.parseLong(c[12]), "1".equals(c[9]),
                            Collections.singletonList(new WidgetSnapshot.Counter("unread", 3)));
                    check(s.visible("mail", e, Long.parseLong(c[13])) == "1".equals(c[14]), "contrato visible: " + c[1]);
                    visibles++;
                    break;
                }
                case "rancio": {
                    WidgetSnapshot s = make(3, "mail", "g", Long.parseLong(c[2]), Long.parseLong(c[2]) + 60, true);
                    check(s.rancio(Long.parseLong(c[3])) == "1".equals(c[4]), "contrato rancio: " + c[1]);
                    rancios++;
                    break;
                }
                case "abrir": {
                    WidgetSnapshot s = new WidgetSnapshot(3, "drive", "g", Long.parseLong(c[3]), Long.parseLong(c[3]) + 60,
                            true, Collections.<WidgetSnapshot.Counter>emptyList(), null, null, "1".equals(c[2]));
                    check(s.pideAbrir(Long.parseLong(c[4])) == "1".equals(c[5]), "contrato abrir: " + c[1]);
                    check(s.conVigentes(Long.parseLong(c[4]), TimeZone.getTimeZone("UTC")).soloConLaApp == "1".equals(c[2]),
                            "conVigentes conserva app_only: " + c[1]);
                    abrir++;
                    break;
                }
                case "vigente": {
                    WidgetSnapshot.Item item = new WidgetSnapshot.Item("x", "", "", "", Long.parseLong(c[3]),
                            Long.parseLong(c[4]), "1".equals(c[5]), false, false);
                    TimeZone zona = TimeZone.getTimeZone(c[2]);
                    check(zona.getID().equals(c[2]), "zona conocida: " + c[2]);
                    check(WidgetSnapshot.vigente(item, Long.parseLong(c[6]), zona) == "1".equals(c[7]),
                            "contrato vigente: " + c[1] + " en " + c[2]);
                    vigentes++;
                    break;
                }
                case "ruta": {
                    boolean quiero = "1".equals(c[3]);
                    check(WidgetSnapshot.validRoute(campo(c[2])) == quiero, "contrato ruta: " + c[1]);
                    WidgetSnapshot s = new WidgetSnapshot(3, "notes", "e1", 1792500000L, 1792500120L, true,
                            Collections.<WidgetSnapshot.Counter>emptyList(),
                            Collections.singletonList(new WidgetSnapshot.Item("x", "", "", "", 0, 0, false, false, false,
                                    campo(c[2]))), null);
                    check(s.visible("notes", new WidgetSnapshot.Entorno("e1", "m1", "m1", false, false), 1792500000L) == quiero,
                            "contrato ruta, snapshot: " + c[1]);
                    rutas++;
                    break;
                }
                case "accion": {
                    WidgetSnapshot s = new WidgetSnapshot(3, "notes", "e1", 1792500000L, 1792500120L, true,
                            Collections.<WidgetSnapshot.Counter>emptyList(),
                            Collections.singletonList(new WidgetSnapshot.Item("x", "", "", "", 0, 0, false, false, false,
                                    "", campo(c[2]), campo(c[3]))), null);
                    check(s.visible("notes", new WidgetSnapshot.Entorno("e1", "m1", "m1", false, false), 1792500000L)
                            == "1".equals(c[4]), "contrato accion: " + c[1]);
                    acciones++;
                    break;
                }
                case "orden": {
                    List<WidgetSnapshot.Item> filas = new ArrayList<>();
                    for (String fila : c[4].split(",")) {
                        String[] v = fila.split(":");
                        filas.add(new WidgetSnapshot.Item(v[0], "", "", "", Long.parseLong(v[1]), Long.parseLong(v[2]),
                                "1".equals(v[3]), false, false));
                    }
                    WidgetSnapshot s = new WidgetSnapshot(3, "calendar", "g", NOW, NOW + 60, true, null, filas, null);
                    StringBuilder orden = new StringBuilder();
                    for (WidgetSnapshot.Item item : s.conVigentes(Long.parseLong(c[3]), TimeZone.getTimeZone(c[2])).items) {
                        orden.append(item.title);
                    }
                    check(orden.toString().equals(campo(c[5])), "contrato orden: " + c[1] + ": " + orden);
                    ordenes++;
                    break;
                }
                case "contador": {
                    WidgetSnapshot s = make(3, "one", "g", Long.parseLong(c[4]), Long.parseLong(c[4]) + 60, true,
                            new WidgetSnapshot.Counter(c[3], 3));
                    check((s.conVigentes(Long.parseLong(c[5]), TimeZone.getTimeZone(c[2])).counters.size() == 1)
                            == "1".equals(c[6]), "contrato contador: " + c[1]);
                    contadores++;
                    break;
                }
                case "mes": {
                    WidgetSnapshot s = new WidgetSnapshot(3, "calendar", "g", NOW, NOW + 60, true, null, null,
                            rejilla(c[4]), rejilla(c[5]), false);
                    WidgetSnapshot.CalendarGrid g = s.conVigentes(Long.parseLong(c[3]), TimeZone.getTimeZone(c[2])).calendar;
                    check((g == null ? "-" : String.format("%04d-%02d", g.year, g.month)).equals(c[6]), "contrato mes: " + c[1]);
                    meses++;
                    break;
                }
                default:
                    throw new AssertionError("tipo de caso desconocido: " + c[0]);
            }
        }
        check(visibles >= 15 && rancios >= 4 && abrir >= 4 && vigentes >= 10 && rutas >= 20 && acciones >= 15
                && ordenes >= 10 && contadores >= 4 && meses >= 6, "el contrato se ha quedado corto");
    }

    private static WidgetSnapshot.CalendarGrid rejilla(String mes) {
        return "-".equals(mes) ? null : new WidgetSnapshot.CalendarGrid(Integer.parseInt(mes.substring(0, 4)),
                Integer.parseInt(mes.substring(5)), null, null);
    }

    private static WidgetSnapshot.Zona zona(String kind, String route, String ref, String action) {
        return new WidgetSnapshot.Zona(0, 0, 10, 10, kind, route, ref, action, "Llamar");
    }

    /** La cola de acciones y las zonas del lienzo (ADR 0096). */
    private static void interactivo(String contrato) throws IOException {
        String uuid = "0b9f3c1e-6c55-4a0e-9a49-1f2b3c4d5e6f";
        WidgetSnapshot tareas = new WidgetSnapshot(3, "notes", "generation-one", NOW, NOW + 120, true,
                Collections.<WidgetSnapshot.Counter>emptyList(), Arrays.asList(
                        new WidgetSnapshot.Item("Llamar", "", "○", "", 0, 0, false, true, false, "/notebooks/c1?note=n1",
                                uuid, "complete"),
                        new WidgetSnapshot.Item("Nota", "", "", "", 0, 0, false, false, false, "/notebooks/c1?note=n2")),
                null, true);
        check(tareas.items.get(0).seCompleta() && !tareas.items.get(1).seCompleta(), "only an open task has a checkbox");
        check(tareas.ofrece(uuid, "complete") && !tareas.ofrece("zz", "complete") && !tareas.ofrece(uuid, "delete")
                && !tareas.ofrece("", ""), "only what the widget shows can be asked");
        WidgetSnapshot pedida = tareas.conPendientes(Collections.singleton(uuid));
        check(pedida.items.get(0).done && !pedida.items.get(0).seCompleta() && !pedida.ofrece(uuid, "complete")
                && !pedida.items.get(1).done && pedida.soloConLaApp, "a requested task is shown done, once");
        List<WidgetSnapshot.Accion> cola = WidgetSnapshot.anadir(new ArrayList<>(),
                new WidgetSnapshot.Accion(uuid, "complete", 1792500000L));
        cola = WidgetSnapshot.anadir(cola, new WidgetSnapshot.Accion("a7", "complete", 1792500030L));
        cola = WidgetSnapshot.anadir(cola, new WidgetSnapshot.Accion("a7", "complete", 1792500060L));
        check(new String(Files.readAllBytes(Paths.get(contrato).resolveSibling("cola.json")), StandardCharsets.UTF_8)
                .equals(WidgetSnapshot.colaJson("generation-one", cola)), "the queue is byte for byte the one Go reads and Swift writes");
        for (int i = 0; i < 20; i++) {
            cola = WidgetSnapshot.anadir(cola, new WidgetSnapshot.Accion("t" + i, "complete", 0));
        }
        check(cola.size() == WidgetSnapshot.MAX_ACCIONES && cola.get(0).ref.equals(uuid), "the queue is bounded");

        java.util.Set<String> declaradas = Collections.singleton("create");
        check(tareas.zonaValida(zona("open", "", "", ""), 158, 158, declaradas)
                && tareas.zonaValida(zona("route", "create", "", ""), 158, 158, declaradas)
                && tareas.zonaValida(zona("item", "/notebooks/c1?note=n2", "", ""), 158, 158, declaradas)
                && tareas.zonaValida(zona("action", "", uuid, "complete"), 158, 158, declaradas)
                && pedida.zonaValida(zona("action", "", uuid, "complete"), 158, 158, declaradas), "zones the widget offers");
        check(!tareas.zonaValida(zona("route", "compose", "", ""), 158, 158, declaradas), "no undeclared action");
        check(!tareas.zonaValida(zona("item", "/notebooks/c9", "", ""), 158, 158, declaradas), "no route no row has");
        check(!tareas.zonaValida(zona("action", "", "zz", "complete"), 158, 158, declaradas), "no id the widget does not show");
        check(!tareas.zonaValida(zona("action", "", "", ""), 158, 158, declaradas), "no empty action");
        check(!tareas.zonaValida(zona("open", "https://evil.example", "", ""), 158, 158, declaradas), "no extra field");
        check(!tareas.zonaValida(zona("url", "", "", ""), 158, 158, declaradas), "no unknown kind");
        check(!tareas.zonaValida(zona("open", "", "", ""), 158, 9, declaradas), "no zone outside the picture");
        check(!tareas.zonaValida(new WidgetSnapshot.Zona(Double.NaN, 0, 1, 1, "open", "", "", "", ""), 158, 158, declaradas),
                "no zone without a number");
        check(WidgetSnapshot.sha256("abc".getBytes(StandardCharsets.UTF_8))
                .equals("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"), "SHA-256");
    }

    public static void main(String[] args) throws IOException {
        check(args.length == 1, "uso: WidgetSnapshotPrueba apps/nucleo/widgets/testdata/contrato.tsv");
        contrato(args[0]);
        interactivo(args[0]);
        WidgetSnapshot.Counter unread = new WidgetSnapshot.Counter("unread", 7);
        WidgetSnapshot valid = make(3, "mail", "generation-one", NOW, NOW + 120, true, unread);
        check(visible(valid), "valid snapshot");
        for (String kind : Arrays.asList("calendars", "address_books")) {
            check(visible(make(3, "mail", "generation-one", NOW, NOW + 120, true,
                    new WidgetSnapshot.Counter(kind, 2))), "complete collection kind " + kind);
        }
        for (long percent : new long[] {0, 32, 100}) {
            check(visible(make(3, "mail", "generation-one", NOW, NOW + 120, true,
                    new WidgetSnapshot.Counter("storage_percent", percent))), "valid storage percentage");
        }
        check(!visible(make(3, "mail", "generation-one", NOW, NOW + 120, true,
                new WidgetSnapshot.Counter("storage_percent", 101))), "invalid storage percentage");
        check(!valid.visible("mail", new WidgetSnapshot.Entorno("generation-two", "marca", "marca", false, false), NOW), "late old account response");
        check(!valid.visible("mail", new WidgetSnapshot.Entorno("", "marca", "marca", false, false), NOW), "logout");
        check(!valid.visible("rooms", ENTORNO, NOW), "different product");
        check(!valid.visible("mail", new WidgetSnapshot.Entorno("generation-one", "marca", "marca", false, true), NOW), "session/OS lock");
        check(!valid.visible("mail", ENTORNO, NOW + 120), "expiry");
        check(!visible(make(2, "mail", "generation-one", NOW, NOW + 120, true)), "v2 snapshot");
        check(!visible(make(4, "mail", "generation-one", NOW, NOW + 120, true)), "future schema");
        check(!visible(make(3, "mail", "", NOW, NOW + 120, true)), "empty generation");
        check(!visible(make(3, "mail", "generation-one", 0, NOW + 120, true)), "zero timestamp");
        check(!visible(make(3, "mail", "generation-one", NOW + 6, NOW + 120, true)), "future timestamp");
        check(visible(make(3, "mail", "generation-one", NOW, NOW + 86400, true)), "one day TTL");
        check(!visible(make(3, "mail", "generation-one", NOW, NOW + 86401, true)), "excessive TTL");
        check(!visible(make(3, "mail", "generation-one", NOW, NOW, true)), "empty TTL");
        check(!visible(make(3, "mail", "generation-one", NOW, NOW + 120, false)), "inactive");
        check(!visible(make(3, "mail", "generation-one", NOW, NOW + 120, true,
                new WidgetSnapshot.Counter("subject", 1))), "no message content category");
        check(!visible(make(3, "mail", "generation-one", NOW, NOW + 120, true,
                new WidgetSnapshot.Counter("unread", -1))), "negative count");
        check(!visible(make(3, "mail", "generation-one", NOW, NOW + 120, true,
                new WidgetSnapshot.Counter("unread", 1_000_000_000_001L))), "count bound");
        check(!visible(make(3, "mail", "generation-one", NOW, NOW + 120, true, unread, unread)), "duplicate kind");
        List<WidgetSnapshot.Counter> values = new ArrayList<>(Collections.nCopies(13, unread));
        check(!visible(new WidgetSnapshot(3, "mail", "generation-one", NOW, NOW + 120, true, values)), "list bound");
        values.clear();
        values.add(unread);
        WidgetSnapshot detached = new WidgetSnapshot(3, "mail", "generation-one", NOW, NOW + 120, true, values);
        values.clear();
        check(detached.counters.size() == 1, "defensive copy");
        WidgetSnapshot.Item okItem = new WidgetSnapshot.Item(
                "Revisión trimestral", "Sala Norte", "10:00", "#953be7", NOW + 60, NOW + 3600, false, true, false);
        WidgetSnapshot.CalendarGrid okCal = new WidgetSnapshot.CalendarGrid(
                2026, 11, Arrays.asList(3, 14, 28), Collections.singletonMap("3", "#953be7"));
        WidgetSnapshot rich = new WidgetSnapshot(
                3, "calendar", "generation-one", NOW, NOW + 120, true,
                Collections.singletonList(new WidgetSnapshot.Counter("events", 2)),
                Collections.singletonList(okItem), okCal);
        check(rich.visible("calendar", ENTORNO, NOW), "rich calendar snapshot");
        check(!new WidgetSnapshot(3, "mail", "generation-one", NOW, NOW + 120, true, values,
                Collections.singletonList(new WidgetSnapshot.Item("enc:v1:secret", "", "", "", 0, 0, false, false, false)), null)
                .visible("mail", ENTORNO, NOW), "reject encrypted title");
        check(!new WidgetSnapshot(3, "mail", "generation-one", NOW, NOW + 120, true, values,
                Collections.singletonList(new WidgetSnapshot.Item("Title", "ENC:V1:secret", "", "", 0, 0, false, false, false)), null)
                .visible("mail", ENTORNO, NOW), "reject encrypted subtitle");
        check(new WidgetSnapshot(3, "docs", "generation-one", NOW, NOW + 120, true, values,
                Collections.singletonList(new WidgetSnapshot.Item("Plan", "", "", "", 0, 0, false, false, false,
                        "/edit?id=d1")), null)
                .visible("docs", ENTORNO, NOW), "a row with its own route");
        check(!new WidgetSnapshot(3, "docs", "generation-one", NOW, NOW + 120, true, values,
                Collections.singletonList(new WidgetSnapshot.Item("Plan", "", "", "", 0, 0, false, false, false,
                        "https://evil.example")), null)
                .visible("docs", ENTORNO, NOW), "reject a row that names a destination outside its app");
        check(!new WidgetSnapshot(3, "mail", "generation-one", NOW, NOW + 120, true, values,
                Collections.nCopies(9, okItem), null)
                .visible("mail", ENTORNO, NOW), "reject >8 items");
        check(!new WidgetSnapshot(3, "calendar", "generation-one", NOW, NOW + 120, true, values, null,
                new WidgetSnapshot.CalendarGrid(2026, 2, Collections.singletonList(29), null))
                .visible("calendar", ENTORNO, NOW), "reject non-leap Feb 29");
        check(!new WidgetSnapshot(3, "calendar", "generation-one", NOW, NOW + 120, true, values, null,
                new WidgetSnapshot.CalendarGrid(2026, 11, Arrays.asList(14, 3), null))
                .visible("calendar", ENTORNO, NOW), "reject unsorted busy days");
        check(!new WidgetSnapshot(3, "calendar", "generation-one", NOW, NOW + 120, true, values, null,
                new WidgetSnapshot.CalendarGrid(2026, 11, null, Collections.singletonMap("03", "#953be7")))
                .visible("calendar", ENTORNO, NOW), "reject non-canonical day key");
        check(!valid.visible("mail", new WidgetSnapshot.Entorno("generation-one", "vieja", "marca", false, false), NOW),
                "session changed by a build that does not know the epoch");
        check(!valid.visible("mail", new WidgetSnapshot.Entorno("generation-one", "marca", "marca", true, false), NOW),
                "closed session marker");
        check(!valid.visible("mail", null, NOW), "no environment");
        check(valid.visible("mail", WidgetSnapshot.Entorno.sinCuenta("generation-one"), NOW), "without account, this device");
        check(!valid.visible("mail", WidgetSnapshot.Entorno.sinCuenta("?"), NOW), "malformed device epoch");
        TimeZone madrid = TimeZone.getTimeZone("Europe/Madrid");
        // 2026-11-07 12:00 en Madrid: el próximo repintado es lo primero que cambia.
        long mediodia = 1794049200L;
        long medianoche = 1794092400L + 5; // 2026-11-08 00:00:05 en Madrid
        check(WidgetSnapshot.proximoRepintado(null, mediodia, madrid) == medianoche, "without snapshot, midnight");
        WidgetSnapshot.Item reunion = new WidgetSnapshot.Item("Reunión", "", "", "", mediodia - 600, mediodia + 1800,
                false, false, false);
        WidgetSnapshot.Item terminado = new WidgetSnapshot.Item("Antes", "", "", "", mediodia - 7200, mediodia - 3600,
                false, false, false);
        WidgetSnapshot agenda = new WidgetSnapshot(3, "calendar", "generation-one", mediodia, mediodia + 86400, true,
                Collections.<WidgetSnapshot.Counter>emptyList(), Arrays.asList(terminado, reunion), null);
        check(WidgetSnapshot.proximoRepintado(agenda, mediodia, madrid) == mediodia + 1800, "repaint when an event ends");
        check(WidgetSnapshot.proximoRepintado(agenda, mediodia + 1800, madrid) == medianoche, "then at midnight");
        WidgetSnapshot pronto = new WidgetSnapshot(3, "mail", "generation-one", mediodia, mediodia + 60, true,
                Collections.<WidgetSnapshot.Counter>emptyList(), Arrays.asList(reunion), null);
        check(WidgetSnapshot.proximoRepintado(pronto, mediodia, madrid) == mediodia + 60, "repaint at expiry; mail items never end");
        // El inicio de un evento con hora también: pasa a «Ahora» y el siguiente es otro.
        WidgetSnapshot.Item luego = new WidgetSnapshot.Item("Luego", "", "", "", mediodia + 900, mediodia + 4500,
                false, false, false);
        WidgetSnapshot conLuego = new WidgetSnapshot(3, "calendar", "generation-one", mediodia, mediodia + 86400, true,
                Collections.<WidgetSnapshot.Counter>emptyList(), Arrays.asList(terminado, reunion, luego), null);
        check(WidgetSnapshot.proximoRepintado(conLuego, mediodia, madrid) == mediodia + 900,
                "calendar repaints when the next event starts");
        check(WidgetSnapshot.proximoRepintado(conLuego, mediodia + 900, madrid) == mediodia + 1800,
                "then when the current one ends");
        check(WidgetSnapshot.proximoRepintado(conLuego, mediodia + 1800, madrid) == mediodia + 4500,
                "then when the last one ends");
        // Uno de día completo no cuenta su inicio (flotante, medianoche UTC: en Nueva York, las
        // 19:00 de la víspera): cambia a la medianoche local que sigue a su día.
        TimeZone nuevaYork = TimeZone.getTimeZone("America/New_York");
        long mediodiaNY = 1794070800L; // 2026-11-07 12:00 en Nueva York
        WidgetSnapshot.Item manana = new WidgetSnapshot.Item("Feria", "", "", "", 1794096000L, 1794182400L,
                true, false, false); // 2026-11-08
        WidgetSnapshot diaCompleto = new WidgetSnapshot(3, "calendar", "generation-one", mediodiaNY,
                mediodiaNY + 86400, true, Collections.<WidgetSnapshot.Counter>emptyList(),
                Collections.singletonList(manana), null);
        check(WidgetSnapshot.proximoRepintado(diaCompleto, mediodiaNY, nuevaYork) == 1794114000L + 5,
                "an all-day event adds no start moment");
        WidgetSnapshot correoFuturo = new WidgetSnapshot(3, "mail", "generation-one", mediodia, mediodia + 3600, true,
                Collections.<WidgetSnapshot.Counter>emptyList(), Collections.singletonList(luego), null);
        check(WidgetSnapshot.proximoRepintado(correoFuturo, mediodia, madrid) == mediodia + 3600,
                "other products do not repaint at an item's start");
        // One: el inicio y el final de lo de la agenda, y el próximo cambio de saludo (5, 12, 20 h).
        WidgetSnapshot.Item enCurso = new WidgetSnapshot.Item("Reunión", "", "", "", mediodia - 600, mediodia + 1800,
                false, true, false, "/agenda?date=2026-11-07");
        WidgetSnapshot.Item mas = new WidgetSnapshot.Item("Comida", "", "", "", mediodia + 2700, mediodia + 6300,
                false, true, false, "/agenda?date=2026-11-07");
        WidgetSnapshot.Item todoElDia = new WidgetSnapshot.Item("Feria", "", "", "", 1794009600L, 1794096000L,
                true, true, false, "/agenda?date=2026-11-07&all_day=1");
        WidgetSnapshot.Item hecho = new WidgetSnapshot.Item("Informe", "1 KB", "Docus", "#2968ec", mediodia - 7200, 0,
                false, false, false, "/actividad");
        WidgetSnapshot hub = new WidgetSnapshot(3, "one", "generation-one", mediodia, mediodia + 86400, true,
                Collections.singletonList(new WidgetSnapshot.Counter("events", 3)),
                Arrays.asList(todoElDia, enCurso, mas, hecho), null);
        check(WidgetSnapshot.proximoRepintado(hub, mediodia, madrid) == mediodia + 1800, "one repaints when an event ends");
        check(WidgetSnapshot.proximoRepintado(hub, mediodia + 1800, madrid) == mediodia + 2700,
                "one repaints when an event starts");
        check(WidgetSnapshot.proximoRepintado(hub, mediodia + 2700, madrid) == mediodia + 6300,
                "one repaints when the last event ends");
        long veinte = 1794078000L; // 2026-11-07 20:00 en Madrid
        check(WidgetSnapshot.proximoRepintado(hub, mediodia + 6300, madrid) == veinte,
                "then at the evening greeting");
        check(WidgetSnapshot.proximoRepintado(hub, 1794016800L, madrid) == 1794024000L,
                "at 03:00 the morning greeting comes at 05:00");
        check(WidgetSnapshot.proximoRepintado(hub, mediodia - 2, madrid) == mediodia,
                "just before noon, the afternoon greeting");
        check(WidgetSnapshot.proximoRepintado(hub, 1794081600L, madrid) == medianoche,
                "after 20:00 midnight comes first, before tomorrow's 05:00");
        WidgetSnapshot soloActividad = new WidgetSnapshot(3, "one", "generation-one", mediodia, mediodia + 86400, true,
                Collections.<WidgetSnapshot.Counter>emptyList(), Collections.singletonList(hecho), null);
        check(WidgetSnapshot.proximoRepintado(soloActividad, mediodia + 60, madrid) == veinte,
                "past activity adds nothing; the greeting does");
        WidgetSnapshot hubPronto = new WidgetSnapshot(3, "one", "generation-one", mediodia, mediodia + 120, true,
                Collections.<WidgetSnapshot.Counter>emptyList(), Arrays.asList(enCurso, mas), null);
        check(WidgetSnapshot.proximoRepintado(hubPronto, mediodia, madrid) == mediodia + 120, "the expiry still counts in one");
        check(agenda.conVigentes(mediodia, madrid).items.size() == 1
                && agenda.conVigentes(mediodia, madrid).items.get(0).title.equals("Reunión"), "only current calendar rows");
        check(pronto.conVigentes(mediodia + 3600, madrid).items.equals(pronto.items), "other products are not trimmed");
        check(WidgetSnapshot.accionPermitida("mail", "compose") && WidgetSnapshot.accionPermitida("calendar", "create")
                && WidgetSnapshot.accionPermitida("contacts", "create") && WidgetSnapshot.accionPermitida("notes", "create")
                && WidgetSnapshot.accionPermitida("photos", "upload") && WidgetSnapshot.accionPermitida("docs", "create")
                && WidgetSnapshot.accionPermitida("sheets", "create") && WidgetSnapshot.accionPermitida("slides", "create"),
                "each product keeps its quick action");
        check(!WidgetSnapshot.accionPermitida("docs", "upload") && !WidgetSnapshot.accionPermitida("mail", "create")
                && !WidgetSnapshot.accionPermitida("photos", "create") && !WidgetSnapshot.accionPermitida("drive", "upload")
                && !WidgetSnapshot.accionPermitida("mail", "search") && !WidgetSnapshot.accionPermitida(null, "open"),
                "no action outside the table");
        WidgetSnapshot.Item conRuta = new WidgetSnapshot.Item("x", "", "", "", 0, 0, false, false, false, "/edit?id=d1");
        check(WidgetSnapshot.destinoDeFila("sytue-docs", conRuta).equals("sytue-docs:/edit?id=d1"), "a row opens its element");
        check(WidgetSnapshot.destinoDeFila("sytue-docs", okItem).equals("sytue-docs:/"), "a row without route opens the app");
        check(WidgetSnapshot.cambiaLoPintado("android.intent.action.TIME_SET")
                && WidgetSnapshot.cambiaLoPintado("android.intent.action.TIMEZONE_CHANGED")
                && WidgetSnapshot.cambiaLoPintado("android.intent.action.LOCALE_CHANGED"),
                "a new time, zone or language repaints");
        check(!WidgetSnapshot.cambiaLoPintado("android.intent.action.BOOT_COMPLETED")
                && !WidgetSnapshot.cambiaLoPintado(null), "nothing else does");
        // La cabecera: solo lo sin leer o lo pendiente, y nunca un cero.
        check(conCuentas("unread", 3).insignia().value == 3 && conCuentas("pending", 1).insignia().value == 1,
                "the header counts what is waiting");
        for (String total : new String[] {"events", "calendars", "photos", "files", "storage_percent"}) {
            check(conCuentas(total, 12).insignia() == null, "the header has no bare total: " + total);
        }
        check(conCuentas("unread", 0).insignia() == null, "a zero is not a badge");
        WidgetSnapshot delMes = new WidgetSnapshot(3, "calendar", "generation-one", mediodia, mediodia + 3600, true,
                Collections.<WidgetSnapshot.Counter>emptyList(), null,
                new WidgetSnapshot.CalendarGrid(2026, 11, Arrays.asList(7, 9), Collections.<String, String>emptyMap()));
        check(delMes.hoyConEventos(mediodia, madrid) && !delMes.hoyConEventos(mediodia + 86400, madrid)
                && delMes.hoyConEventos(mediodia + 2 * 86400, madrid), "the grid says whether today is busy");
        check(!pronto.hoyConEventos(mediodia, madrid), "without a grid, today is not busy");
        check("live".equals(WidgetSnapshot.marcador("LIVE")) && "to_sign".equals(WidgetSnapshot.marcador("FIRMAR"))
                && "".equals(WidgetSnapshot.marcador("DIR")) && WidgetSnapshot.marcador("PNG") == null
                && WidgetSnapshot.marcador("") == null, "markers are never shown raw");
        check("Ahora, Reunión, 10:00–11:00".equals(WidgetSnapshot.leido("Ahora", "Reunión", "", null, "10:00–11:00"))
                && "Todo el día, Feria".equals(WidgetSnapshot.leido("Todo el día", "Feria", "Todo el día")),
                "a row is read with its time, once");
        // Lo que gasta sytue_widget.xml alrededor del cuerpo, y nada pintado fuera de él.
        check(WidgetSnapshot.altoDelCuerpo(200, true, true, 1f) == 99
                && WidgetSnapshot.altoDelCuerpo(200, false, false, 1f) == 148
                && WidgetSnapshot.altoDelCuerpo(200, true, true, 1.5f) < WidgetSnapshot.altoDelCuerpo(200, true, true, 1f),
                "the body is what the layout leaves, less with larger text");
        check(WidgetSnapshot.cabeElPie(200, true, 1f) && !WidgetSnapshot.cabeElPie(110, true, 1f), "no footer in a flat widget");
        check(WidgetSnapshot.mostrarCuota(27, true) && !WidgetSnapshot.mostrarCuota(27, false)
                && WidgetSnapshot.mostrarCuota(44, false), "a short storage-only widget is never blank");
        check("Storage, 42%".equals(WidgetSnapshot.cuotaLeida("Storage", 42, java.util.Locale.US)),
                "storage strip has a localized spoken value");
        check(WidgetSnapshot.anchoInsignia(90, 1) == 16 && WidgetSnapshot.anchoInsignia(180, 2) == 32
                && WidgetSnapshot.anchoInsignia(500, 1) == 58 && WidgetSnapshot.anchoInsignia(20, 1) == 0,
                "badges leave room for the title at every density");
        check("E\u0301".equals(WidgetSnapshot.inicial(" e\u0301va", java.util.Locale.ROOT))
                && "İ".equals(WidgetSnapshot.inicial("izmir", java.util.Locale.forLanguageTag("tr")))
                && "•".equals(WidgetSnapshot.inicial(null, java.util.Locale.ROOT)), "localized avatar initials");
        check(WidgetSnapshot.columnas(3, 100, 140) == 1 && WidgetSnapshot.columnas(3, 160, 90) == 2
                && WidgetSnapshot.columnas(3, 300, 90) == 3 && WidgetSnapshot.columnas(3, 100, 35) == 3
                && WidgetSnapshot.columnas(0, 100, 200) == 0, "counter grid adapts to both dimensions");
        check(WidgetSnapshot.escalaTexto(1, 34, true) == 1
                && WidgetSnapshot.escalaTexto(2, 34, false) == 1.5f
                && WidgetSnapshot.escalaTexto(2, 34, true) < 1.31f
                && WidgetSnapshot.escalaTexto(1.2f, 32, true) == 1.2f, "font scale is bounded by the row");
        check(WidgetSnapshot.radioEvento(9, 14, 1, true) < 1
                && WidgetSnapshot.radioEvento(32, 30, 1, false) == 1.9f,
                "calendar event dots fit a six-week month");
        check(WidgetSnapshot.tintaSobre(0xfffef08a) == 0xff000000
                && WidgetSnapshot.tintaSobre(0xff1e3a8a) == 0xffffffff
                && WidgetSnapshot.tintaSobre(0xff00ff00) == 0xff000000, "contrast follows the actual background");
        boolean cabe = true;
        for (int alto = 27; alto <= 500; alto++) {
            for (int cuantas = 1; cuantas <= WidgetSnapshot.MAX_ITEMS; cuantas++) {
                for (int ancho : new int[] {110, 306, 496}) {
                    for (int caso = 0; caso < 3; caso++) {
                        WidgetSnapshot.Reparto r = WidgetSnapshot.repartir(caso == 0, caso == 1, cuantas, ancho, alto);
                        int usado = r.filas * (r.altoFila + WidgetSnapshot.HUECO_FILA)
                                + (r.barra ? WidgetSnapshot.ALTO_BARRA : 0) + (r.debajo ? r.altoRejilla : 0);
                        cabe &= usado <= alto && r.filas <= cuantas && (!(r.alLado || r.debajo) || r.altoRejilla >= 80);
                    }
                }
            }
        }
        check(cabe, "every size keeps its rows inside the body");
        check(WidgetSnapshot.repartir(true, false, 8, 306, 98).alLado
                && WidgetSnapshot.repartir(true, false, 8, 306, 98).filas == 3
                && WidgetSnapshot.repartir(false, false, 8, 306, 99).filas == 3
                && WidgetSnapshot.repartir(true, false, 8, 306, 54).filas == 2
                && !WidgetSnapshot.repartir(true, false, 8, 306, 54).alLado, "rows fill the body");
        System.out.println("Widget snapshot: " + checks + " checks passed");
    }

    private static WidgetSnapshot conCuentas(String kind, long valor) {
        return new WidgetSnapshot(3, "calendar", "generation-one", 1, 2, true,
                Collections.singletonList(new WidgetSnapshot.Counter(kind, valor)));
    }
}
