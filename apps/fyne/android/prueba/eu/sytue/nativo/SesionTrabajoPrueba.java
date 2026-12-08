// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package eu.sytue.nativo;

import java.util.Arrays;
import java.util.Collections;
import java.util.Map;
import java.util.LinkedHashMap;

public final class SesionTrabajoPrueba {
    private static final String A = "a".repeat(64);
    private static final String B = "b".repeat(64);
    private static final String CUENTA = "sesion-" + "1".repeat(32);
    private static final String MAIL = "eu.sytue.mail";
    private static final String DRIVE = "eu.sytue.drive";
    private static final String AMBITO_A = "v1.eyJ0ZW5hbnQiOiJhY21lIiwic3ViamVjdCI6ImFuYSIsInByb2R1Y3QiOiJtYWlsIn0";
    private static final String AMBITO_B = "v1.eyJ0ZW5hbnQiOiJhbm90aGVyIiwic3ViamVjdCI6ImFuYSIsInByb2R1Y3QiOiJtYWlsIn0";
    private static final String CALENDAR = "eu.sytue.calendar";
    private static final String AMBITO_CALENDAR = "v1.eyJ0ZW5hbnQiOiJhY21lIiwic3ViamVjdCI6ImFuYSIsInByb2R1Y3QiOiJjYWxlbmRhciJ9";

    private static String n(int valor) { return String.format("%032x", valor); }
    private static void exigir(boolean ok, String mensaje) {
        if (!ok) { throw new AssertionError(mensaje); }
    }
    private static void rechaza(Runnable accion, String mensaje) {
        try { accion.run(); } catch (SecurityException esperado) { return; }
        throw new AssertionError(mensaje);
    }
    private static SesionTrabajo.Marca activa() {
        return SesionTrabajo.publicar(SesionTrabajo.vacia(n(1)), A, true, true, n(2));
    }
    private static SesionTrabajo.Marca pausada(SesionTrabajo.Marca actual) {
        return SesionTrabajo.pausar(actual, actual, true, n(3));
    }

    private static void marcador() {
        SesionTrabajo.Marca inicial = SesionTrabajo.vacia(n(1));
        rechaza(() -> SesionTrabajo.publicar(inicial, A, true, false, n(2)), "unverified token context accepted");
        SesionTrabajo.Marca a = activa();
        SesionTrabajo.Marca p = pausada(a);
        exigir(SesionTrabajo.publicar(p, A, true, true, n(4)) == p, "refresh rotated the nonce or resumed paused work");
        rechaza(() -> SesionTrabajo.proteger(p, a, false), "paused login admitted new SH work");
        SesionTrabajo.Marca cerrado = SesionTrabajo.publicar(a, "", false, true, n(4));
        SesionTrabajo.Marca vuelto = SesionTrabajo.publicar(cerrado, A, true, true, n(5));
        rechaza(() -> SesionTrabajo.vigente(vuelto, a, true), "interactive A to A reused the old witness");
        SesionTrabajo.Marca b = SesionTrabajo.publicar(a, B, true, true, n(6));
        SesionTrabajo.Marca aba = SesionTrabajo.publicar(b, A, true, true, n(7));
        rechaza(() -> SesionTrabajo.vigente(aba, a, true), "A to B to A accepted old work");
        Object proceso = new Object();
        SesionTrabajo.Exclusiva ex = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, proceso, MAIL, n(8));
        SesionTrabajo.Marca otraPausa = SesionTrabajo.pausar(SesionTrabajo.pausar(p, a, false, ""), a, true, n(9));
        rechaza(() -> SesionTrabajo.exigirExclusiva(ex, CUENTA, otraPausa, proceso), "ticket survived another close cycle");
    }

    private static void clientesYRenovacion() {
        Object proceso = new Object();
        SesionTrabajo.Marca a = activa();
        SesionTrabajo.Marca protegida = SesionTrabajo.proteger(a, a, false);
        SesionTrabajo.Resumen cero = SesionTrabajo.resumir(Collections.emptyList(), A, "");
        SesionTrabajo.Trabajo noProtegido = new SesionTrabajo.Trabajo(A, "mail", AMBITO_A, MAIL, 1, Collections.emptySet(), "", false);
        SesionTrabajo.Resumen pendienteSinBit = SesionTrabajo.resumir(Arrays.asList(noProtegido), A, "");
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, a, 0, "", false, proceso, null, pendienteSinBit, false), "missing protection flag hid pending work from an old client");
        rechaza(() -> SesionTrabajo.empezar(SesionTrabajo.vacio(A, "mail", AMBITO_A, MAIL), a, a, proceso, MAIL, n(23)), "WAL admitted before broker protection was durable");
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, protegida, 0, "", true, proceso, null, cero, false), "old client closed protected login");
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, protegida, 0, "", false, proceso, null, cero, false), "old client replaced protected login");
        SesionTrabajo.Marca p = pausada(protegida);
        // OIDC refresh needs no SH lease: logout EX must not wait for a reporter
        // that tries to acquire SH again while the same account is paused.
        SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, false, proceso, null, cero, false);
        SesionTrabajo.Exclusiva ex = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, proceso, MAIL, n(10));
        SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, ex, cero, false);
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, new Object(), ex, cero, false), "another process used the close ticket");
    }

    private static void diarioDurable() {
        Object proceso = new Object();
        SesionTrabajo.Marca original = activa();
        SesionTrabajo.Marca a = SesionTrabajo.proteger(original, original, false);
        SesionTrabajo.Trabajo vacio = SesionTrabajo.vacio(A, "mail", AMBITO_A, MAIL);
        SesionTrabajo.Inicio uno = SesionTrabajo.empezar(vacio, a, a, proceso, MAIL, n(11));
        exigir(uno.trabajo.incierto(), "WAL IO could start without durable dirty state");
        SesionTrabajo.Trabajo otroTenant = new SesionTrabajo.Trabajo(A, "mail", AMBITO_B, MAIL, 0, uno.trabajo.operaciones, "", false);
        rechaza(() -> SesionTrabajo.terminar(otroTenant, a, uno.permiso, proceso, 0, false), "another tenant of the same session completed this work");
        SesionTrabajo.Inicio dos = SesionTrabajo.empezar(uno.trabajo, a, a, proceso, MAIL, n(12));
        SesionTrabajo.Trabajo fallo = SesionTrabajo.terminar(dos.trabajo, a, uno.permiso, proceso, 0, true);
        exigir(fallo == dos.trabajo && fallo.incierto(), "failed report became zero pending");
        SesionTrabajo.Trabajo parcial = SesionTrabajo.terminar(dos.trabajo, a, uno.permiso, proceso, 0, false);
        exigir(parcial.incierto(), "one completed lease hid another active operation");
        rechaza(() -> SesionTrabajo.terminar(parcial, a, dos.permiso, new Object(), 0, false), "foreign process reported pending work");
        SesionTrabajo.Marca b = SesionTrabajo.publicar(a, B, true, true, n(13));
        rechaza(() -> SesionTrabajo.terminar(parcial, b, dos.permiso, proceso, 0, false), "old nonce reported on another login");
        SesionTrabajo.Trabajo completo = SesionTrabajo.terminar(parcial, pausada(a), dos.permiso, proceso, 4, false);
        exigir(completo.pendientes == 4 && !completo.incierto(), "report under paused logout did not finish without a new SH lease");
        SesionTrabajo.Inicio lento = SesionTrabajo.empezar(completo, a, a, proceso, MAIL, n(26));
        SesionTrabajo.Inicio rapido = SesionTrabajo.empezar(lento.trabajo, a, a, proceso, MAIL, n(27));
        SesionTrabajo.Trabajo actualizado = SesionTrabajo.terminar(rapido.trabajo, a, rapido.permiso, proceso, 7, false);
        SesionTrabajo.Trabajo atrasado = SesionTrabajo.terminar(actualizado, a, lento.permiso, proceso, 0, false);
        exigir(atrasado.pendientes == 7 && !atrasado.incierto(), "late shared report erased another job's pending WAL");
        SesionTrabajo.Trabajo verificado = SesionTrabajo.reconciliar(atrasado, CUENTA, a, proceso,
                SesionTrabajo.confirmarExclusiva(CUENTA, a, a, proceso, MAIL, n(28)), 0);
        exigir(verificado.pendientes == 0 && !verificado.incierto(), "exclusive stable metadata could not clear completed work");
        // Recreate only durable state, as after broker/app process death.
        SesionTrabajo.Trabajo reinicio = new SesionTrabajo.Trabajo(A, "mail", AMBITO_A, MAIL, 0, uno.trabajo.operaciones, "", false);
        exigir(SesionTrabajo.resumir(Arrays.asList(reinicio), A, "").incierto, "broker restart erased dirty work");
        SesionTrabajo.Exclusiva ex = SesionTrabajo.confirmarExclusiva(CUENTA, a, a, proceso, MAIL, n(14));
        SesionTrabajo.Trabajo recuperado = SesionTrabajo.reconciliar(reinicio, CUENTA, a, proceso, ex, 3);
        exigir(recuperado.pendientes == 3 && !recuperado.incierto(), "exclusive metadata reconciliation did not preserve pending WAL");
        SesionTrabajo.Exclusiva ajena = SesionTrabajo.confirmarExclusiva(CUENTA, a, a, proceso, DRIVE, n(15));
        rechaza(() -> SesionTrabajo.reconciliar(reinicio, CUENTA, a, proceso, ajena, 0), "another UID's app reconciled this WAL to zero");
        rechaza(() -> SesionTrabajo.empezar(vacio, a, a, proceso, DRIVE, n(16)), "another app opened this scope's WAL");
    }

    private static void desechoEntreApps() {
        Object proceso = new Object();
        SesionTrabajo.Marca a = activa();
        SesionTrabajo.Marca p = pausada(SesionTrabajo.proteger(a, a, false));
        SesionTrabajo.Exclusiva cierre = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, proceso, DRIVE, n(17));
        SesionTrabajo.Trabajo mail = new SesionTrabajo.Trabajo(A, "mail", AMBITO_A, MAIL, 4, Collections.singleton(n(18)), "", false);
        SesionTrabajo.Resumen pendientes = SesionTrabajo.resumir(Arrays.asList(mail), A, p.cicloCierre);
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, cierre, pendientes, false), "logout ignored another UID's WAL");
        SesionTrabajo.Trabajo orden = SesionTrabajo.pedirDesecho(mail, CUENTA, p, proceso, cierre, p.cicloCierre);
        exigir(orden.pendientes == 4 && orden.incierto() && !orden.desechoAplicado, "discard request pretended another UID had erased its WAL");
        SesionTrabajo.Resumen ordenado = SesionTrabajo.resumir(Arrays.asList(orden), A, p.cicloCierre);
        exigir(ordenado.pendientes == 4 && ordenado.incierto && ordenado.todoConDesecho, "discard acknowledgement state was lost");
        SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, cierre, ordenado, true);
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, cierre, ordenado, false), "implicit discard accepted pending work");
        rechaza(() -> SesionTrabajo.confirmarDesecho(orden, CUENTA, p, proceso, cierre, p.cicloCierre, 0, false), "Drive acknowledged Mail's private UID cleanup");
        SesionTrabajo.Exclusiva propio = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, proceso, MAIL, n(19));
        rechaza(() -> SesionTrabajo.reconciliar(orden, CUENTA, p, proceso, propio, 0), "WAL opened before tombstone cleanup and acknowledgement");
        rechaza(() -> SesionTrabajo.confirmarDesecho(orden, CUENTA, p, proceso, propio, n(20), 0, false), "wrong discard generation acknowledged");
        rechaza(() -> SesionTrabajo.confirmarDesecho(orden, CUENTA, p, proceso, propio, p.cicloCierre, 1, false), "remaining staged data acknowledged as discarded");
        exigir(SesionTrabajo.confirmarDesecho(orden, CUENTA, p, proceso, propio, p.cicloCierre, 0, true) == orden, "failed local delete became acknowledged");
        SesionTrabajo.Trabajo confirmado = SesionTrabajo.confirmarDesecho(orden, CUENTA, p, proceso, propio, p.cicloCierre, 0, false);
        exigir(confirmado.desechoAplicado && !confirmado.incierto() && confirmado.pendientes == 0, "verified cleanup did not acknowledge the tombstone");
        SesionTrabajo.Marca reabierta = SesionTrabajo.pausar(p, a, false, "");
        SesionTrabajo.Inicio nuevo = SesionTrabajo.empezar(confirmado, reabierta, a, proceso, MAIL, n(21));
        SesionTrabajo.Marca nuevaPausa = SesionTrabajo.pausar(reabierta, a, true, n(22));
        exigir(!SesionTrabajo.resumir(Arrays.asList(nuevo.trabajo), A, nuevaPausa.cicloCierre).todoConDesecho,
                "an earlier discard authorized erasing newly created work");
        SesionTrabajo.Trabajo otraCuenta = new SesionTrabajo.Trabajo(B, "mail", AMBITO_B, MAIL, 9, Collections.emptySet(), "", false);
        exigir(SesionTrabajo.resumir(Arrays.asList(confirmado, otraCuenta), A, "").limpio(), "another account's work leaked into this close");
    }

    // Un registro de un producto que ya no abre diario de Matrix (ADR 0091) lo dejó
    // su app antes de dejar Matrix: pendientes, una operación sin informe o un
    // desecho de un cierre anterior que nadie aplicará, porque su app ya no llama a
    // PrepararAmbito y solo ella puede reconciliarlo. Si contara, cada cierre de
    // sesión pediría «Descartar», y descartar se lleva también lo pendiente de
    // verdad (la bóveda, las capturas de Notepads). Mail sigue contando.
    // VISTO EN ROJO (2026-12-06): AssertionError: an orphan record of a product without its Matrix journal still blocks the logout
    private static void registrosDeProductosSinDiario() {
        Object proceso = new Object();
        SesionTrabajo.Marca a = activa();
        SesionTrabajo.Marca p = pausada(SesionTrabajo.proteger(a, a, false));
        SesionTrabajo.Exclusiva cierre = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, proceso, MAIL, n(40));
        SesionTrabajo.Trabajo huerfano = new SesionTrabajo.Trabajo(A, "calendar", AMBITO_CALENDAR, CALENDAR, 2,
                Collections.singleton(n(41)), n(42), false);
        exigir(huerfano.incierto(), "the orphan fixture is not dirty");
        SesionTrabajo.Resumen solo = SesionTrabajo.resumir(Arrays.asList(huerfano), A, p.cicloCierre);
        exigir(solo.limpio(), "an orphan record of a product without its Matrix journal still blocks the logout");
        SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, cierre, solo, false);
        SesionTrabajo.Trabajo mail = new SesionTrabajo.Trabajo(A, "mail", AMBITO_A, MAIL, 3, Collections.emptySet(), "", false);
        SesionTrabajo.Resumen conMail = SesionTrabajo.resumir(Arrays.asList(huerfano, mail), A, p.cicloCierre);
        exigir(conMail.pendientes == 3 && !conMail.limpio(), "Mail's Matrix journal stopped counting or the orphan was added to it");
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, cierre, conMail, false),
                "logout ignored Mail's pending Matrix journal");
        exigir(SesionTrabajo.diarioCuenta("mail") && SesionTrabajo.diarioCuenta("rooms")
                && !SesionTrabajo.diarioCuenta("calendar") && !SesionTrabajo.diarioCuenta("drive"),
                "the products whose journal counts are not Mail and Rooms");
    }

    // Una pausa de cierre cuyo dueño ya no vive se levanta; la de un cierre vivo y la de
    // otra sesión, nunca (ADR 0091). El cierre pausa el trabajo del dispositivo para
    // vaciarlo, y solo él la deshacía: si su proceso moría a medias, ninguna app de la
    // bóveda ni Mail volvía a abrir. En escritorio lo resuelve un cerrojo de fichero; aquí
    // la pausa vive en el intermediario, y la sostiene un arriendo.
    // VISTO EN ROJO (2026-12-06): AssertionError: a pause whose closing process died was never lifted
    // VISTO EN ROJO (2026-12-06), con huerfana devolviendo siempre true: AssertionError: lifted the pause of a live close
    // VISTO EN ROJO (2026-12-06), sin vigente en levantarHuerfana: AssertionError: an earlier login's witness lifted another session's pause
    private static void arriendosDePausa() {
        final long inicio = 1_000;
        final long plazo = SesionTrabajo.Arriendos.PLAZO_MS;
        final SesionTrabajo.Marca a = activa();
        final SesionTrabajo.Marca p = pausada(a);
        final Object cierre = new Object();
        final String otraCuenta = "sesion-" + "2".repeat(32);

        // Muere el proceso que pausó: Binder lo avisa y la pausa se levanta sin esperar.
        SesionTrabajo.Arriendos muerto = new SesionTrabajo.Arriendos(inicio);
        muerto.pausada(CUENTA, p, cierre);
        exigir(!muerto.huerfana(CUENTA, p, inicio + 1), "lifted the pause of a live close");
        muerto.murio(cierre);
        exigir(muerto.huerfana(CUENTA, p, inicio + 1), "a pause whose closing process died was never lifted");
        SesionTrabajo.Marca levantada = SesionTrabajo.levantarHuerfana(muerto, CUENTA, p, a, inicio + 1);
        exigir(!levantada.pausada && levantada.activa && levantada.identidad.equals(p.identidad)
                && levantada.revision.equals(p.revision) && levantada.cicloCierre.isEmpty() && levantada.protegida == p.protegida,
                "lifting an orphan pause rotated the witness or kept the pause");
        exigir(SesionTrabajo.levantarHuerfana(muerto, CUENTA, a, a, inicio + 1) == a, "lifting touched a login without a pause");

        // Un cierre que renueva la sostiene mientras renueva. Si deja de hacerlo (congelado
        // en segundo plano, colgado), caduca: un cierre parado no deja el equipo sin apps.
        SesionTrabajo.Arriendos vivo = new SesionTrabajo.Arriendos(inicio);
        vivo.pausada(CUENTA, p, cierre);
        exigir(vivo.renovar(CUENTA, p, cierre, inicio), "the close could not renew its own pause");
        exigir(!vivo.huerfana(CUENTA, p, inicio + plazo - 1), "lifted the pause of a live close");
        exigir(SesionTrabajo.levantarHuerfana(vivo, CUENTA, p, a, inicio + plazo - 1) == p, "lifted the pause of a live close");
        exigir(vivo.renovar(CUENTA, p, cierre, inicio + plazo - 1), "a renewal inside the lease was refused");
        exigir(!vivo.huerfana(CUENTA, p, inicio + 2 * plazo - 2), "a renewal did not extend the lease");
        exigir(vivo.huerfana(CUENTA, p, inicio + 2 * plazo - 1), "a close that stopped renewing kept the device paused");

        // Una app anterior a esto no renueva: su cierre la sostiene mientras viva su
        // proceso, como hasta ahora, y deja de hacerlo al morir.
        SesionTrabajo.Arriendos antigua = new SesionTrabajo.Arriendos(inicio);
        antigua.pausada(CUENTA, p, cierre);
        exigir(!antigua.huerfana(CUENTA, p, inicio + 1000 * plazo), "an older app's live close lost its pause for not renewing");
        antigua.murio(cierre);
        exigir(antigua.huerfana(CUENTA, p, inicio + 1000 * plazo), "an older app's dead close kept the device paused");

        // Dos cierres en la misma pausa (dos apps que salen a la vez): muere uno y el otro
        // la sigue sosteniendo. Y la muerte del cierre de otra cuenta no toca esta.
        Object otro = new Object();
        SesionTrabajo.Arriendos dos = new SesionTrabajo.Arriendos(inicio);
        dos.pausada(CUENTA, p, cierre);
        dos.pausada(CUENTA, p, otro);
        dos.pausada(otraCuenta, p, new Object());
        dos.murio(cierre);
        exigir(!dos.huerfana(CUENTA, p, inicio + 1), "the death of one close lifted the pause another live close holds");
        dos.soltar(otraCuenta);
        exigir(!dos.huerfana(CUENTA, p, inicio + 1), "releasing another account's pause lifted this one");

        // El intermediario se reinició con la pausa puesta y no sabe quién la puso: espera
        // un plazo a que su cierre, si vive, la renueve. Si nadie lo hace, es huérfana.
        SesionTrabajo.Arriendos reinicio = new SesionTrabajo.Arriendos(inicio);
        exigir(!reinicio.huerfana(CUENTA, p, inicio + plazo - 1), "a restarted broker lifted a pause before its close could renew it");
        exigir(reinicio.huerfana(CUENTA, p, inicio + plazo), "a pause nobody renews after a broker restart was never lifted");
        SesionTrabajo.Arriendos adoptada = new SesionTrabajo.Arriendos(inicio);
        exigir(adoptada.renovar(CUENTA, p, cierre, inicio + plazo - 1), "a live close could not renew its pause after a broker restart");
        exigir(!adoptada.huerfana(CUENTA, p, inicio + 2 * plazo - 2), "a renewed pause was lifted after a broker restart");

        // Un cierre antiguo, cuya pausa ya caducó y se levantó, no hace suya la pausa de un
        // cierre posterior: ni la renueva ni impide que se levante cuando ese muera.
        SesionTrabajo.Arriendos relevo = new SesionTrabajo.Arriendos(inicio);
        relevo.pausada(CUENTA, p, cierre);
        relevo.soltar(CUENTA);
        SesionTrabajo.Marca segunda = SesionTrabajo.pausar(SesionTrabajo.pausar(p, a, false, ""), a, true, n(31));
        relevo.pausada(CUENTA, segunda, otro);
        exigir(!relevo.renovar(CUENTA, segunda, cierre, inicio + 1), "a stale close took over a later close's pause");
        relevo.murio(otro);
        exigir(relevo.huerfana(CUENTA, segunda, inicio + 2), "a stale close kept a dead close's pause alive");
        exigir(!relevo.huerfana(CUENTA, a, inicio + plazo), "a login without a pause was reported orphaned");
        exigir(!relevo.renovar(CUENTA, a, cierre, inicio + 3), "a renewal invented a pause");

        // Misma sesión: el testigo de otro inicio de sesión (A→B) no levanta la pausa de B.
        SesionTrabajo.Marca b = SesionTrabajo.publicar(a, B, true, true, n(32));
        SesionTrabajo.Marca pb = SesionTrabajo.pausar(b, b, true, n(33));
        rechaza(() -> SesionTrabajo.levantarHuerfana(new SesionTrabajo.Arriendos(inicio), CUENTA, pb, a, inicio + plazo),
                "an earlier login's witness lifted another session's pause");
    }

    private static void formatoDurable() {
        SesionTrabajo.Marca protegida = pausada(SesionTrabajo.proteger(activa(), activa(), false));
        Map<String, Object> mapa = SesionTrabajo.marcaEnMapa(protegida);
        SesionTrabajo.Marca vuelto = SesionTrabajo.marcaDesdeMapa(mapa);
        exigir(vuelto.protegida && vuelto.pausada && vuelto.identidad.equals(protegida.identidad)
                && vuelto.revision.equals(protegida.revision) && vuelto.cicloCierre.equals(protegida.cicloCierre),
                "persisted marker lost its protection or close cycle");
        for (String campo : Arrays.asList("version", "identity_hash", "revision", "active", "paused", "protected", "close_cycle")) {
            Map<String, Object> malo = new LinkedHashMap<>(mapa);
            malo.remove(campo);
            rechaza(() -> SesionTrabajo.marcaDesdeMapa(malo), "missing persisted marker field was accepted: " + campo);
        }
        SesionTrabajo.Trabajo dirty = new SesionTrabajo.Trabajo(A, "mail", AMBITO_A, MAIL, 4, Collections.singleton(n(24)), n(25), false);
        Map<String, Object> trabajo = SesionTrabajo.trabajoEnMapa(dirty);
        SesionTrabajo.Trabajo recuperado = SesionTrabajo.trabajoDesdeMapa(trabajo);
        exigir(recuperado.incierto() && recuperado.pendientes == 4 && recuperado.operaciones.equals(dirty.operaciones)
                && recuperado.desecho.equals(dirty.desecho) && !recuperado.desechoAplicado,
                "persisted dirty work or unapplied tombstone became clean");
        for (String campo : Arrays.asList("v", "identity_hash", "product", "scope_header", "package", "pending", "operations", "discard", "discard_applied")) {
            Map<String, Object> malo = new LinkedHashMap<>(trabajo);
            malo.remove(campo);
            rechaza(() -> SesionTrabajo.trabajoDesdeMapa(malo), "missing dirty record field became zero: " + campo);
        }
        Map<String, Object> duplicado = new LinkedHashMap<>(trabajo);
        duplicado.put("operations", Arrays.asList(n(24), n(24)));
        rechaza(() -> SesionTrabajo.trabajoDesdeMapa(duplicado), "duplicate durable operation silently collapsed");
        Map<String, Object> fraccion = new LinkedHashMap<>(trabajo);
        fraccion.put("pending", 4.5);
        rechaza(() -> SesionTrabajo.trabajoDesdeMapa(fraccion), "fractional pending count was rounded");
        Map<String, Object> texto = new LinkedHashMap<>(mapa);
        texto.put("protected", "true");
        rechaza(() -> SesionTrabajo.marcaDesdeMapa(texto), "text protection flag was coerced");
    }

    public static void main(String[] args) {
        formatoDurable();
        marcador();
        clientesYRenovacion();
        diarioDurable();
        desechoEntreApps();
        registrosDeProductosSinDiario();
        arriendosDePausa();
        System.out.println("SESSION_WORK_RULES_PASS");
    }
    private SesionTrabajoPrueba() {}
}
