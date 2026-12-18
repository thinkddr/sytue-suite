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
    private static final String PHOTOS = "eu.sytue.photos";
    private static final String AMBITO_DRIVE = "v1.eyJ0ZW5hbnQiOiJhY21lIiwic3ViamVjdCI6ImFuYSIsInByb2R1Y3QiOiJkcml2ZSJ9";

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
        SesionTrabajo.Resumen cero = SesionTrabajo.resumir(Collections.emptyList(), A, "", "");
        SesionTrabajo.Trabajo noProtegido = new SesionTrabajo.Trabajo(A, "mail", AMBITO_A, MAIL, 1, Collections.emptySet(), "", false);
        SesionTrabajo.Resumen pendienteSinBit = SesionTrabajo.resumir(Arrays.asList(noProtegido), A, "", "");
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
        exigir(SesionTrabajo.resumir(Arrays.asList(reinicio), A, "", "").incierto, "broker restart erased dirty work");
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
        SesionTrabajo.Resumen pendientes = SesionTrabajo.resumir(Arrays.asList(mail), A, p.cicloCierre, p.revision);
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, cierre, pendientes, false), "logout ignored another UID's WAL");
        SesionTrabajo.Trabajo orden = SesionTrabajo.pedirDesecho(mail, CUENTA, p, proceso, cierre, p.cicloCierre);
        exigir(orden.pendientes == 4 && orden.incierto() && !orden.desechoAplicado, "discard request pretended another UID had erased its WAL");
        SesionTrabajo.Resumen ordenado = SesionTrabajo.resumir(Arrays.asList(orden), A, p.cicloCierre, p.revision);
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
        exigir(!SesionTrabajo.resumir(Arrays.asList(nuevo.trabajo), A, nuevaPausa.cicloCierre, nuevaPausa.revision).todoConDesecho,
                "an earlier discard authorized erasing newly created work");
        SesionTrabajo.Trabajo otraCuenta = new SesionTrabajo.Trabajo(B, "mail", AMBITO_B, MAIL, 9, Collections.emptySet(), "", false);
        exigir(SesionTrabajo.resumir(Arrays.asList(confirmado, otraCuenta), A, "", "").limpio(), "another account's work leaked into this close");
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
        SesionTrabajo.Resumen solo = SesionTrabajo.resumir(Arrays.asList(huerfano), A, p.cicloCierre, p.revision);
        exigir(solo.limpio(), "an orphan record of a product without its Matrix journal still blocks the logout");
        SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, cierre, solo, false);
        SesionTrabajo.Trabajo mail = new SesionTrabajo.Trabajo(A, "mail", AMBITO_A, MAIL, 3, Collections.emptySet(), "", false);
        SesionTrabajo.Resumen conMail = SesionTrabajo.resumir(Arrays.asList(huerfano, mail), A, p.cicloCierre, p.revision);
        exigir(conMail.pendientes == 3 && !conMail.limpio(), "Mail's Matrix journal stopped counting or the orphan was added to it");
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, proceso, cierre, conMail, false),
                "logout ignored Mail's pending Matrix journal");
        exigir(SesionTrabajo.diarioCuenta("mail") && SesionTrabajo.diarioCuenta("rooms") && SesionTrabajo.diarioCuenta("drive")
                && !SesionTrabajo.diarioCuenta("calendar") && !SesionTrabajo.diarioCuenta("photos"),
                "the products whose journal counts are not Drive, Mail and Rooms");
    }

    // Las subidas pendientes de la bóveda de Drive de otra app (aquí Photos, que guarda
    // el trabajo de Drive con su propio paquete) retienen la salida desde cualquier app,
    // como el correo en cola de Mail: hasta D10 el intermediario no las contaba, se salía
    // sin avisar y «Descartar» no las quitaba. Descartar deja la orden en su registro, y
    // solo Photos, con su propio permiso, la confirma después de borrar lo suyo.
    // VISTO EN ROJO (2026-12-14), con la lista de antes: AssertionError: Photos' pending vault uploads did not hold a logout from another app
    private static void subidasDeLaBovedaDeOtraApp() {
        Object hub = new Object(), photos = new Object();
        SesionTrabajo.Marca a = activa();
        SesionTrabajo.Marca p = pausada(SesionTrabajo.proteger(a, a, false));
        SesionTrabajo.Exclusiva cierre = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, hub, "eu.sytue.one", n(50));
        SesionTrabajo.Trabajo fotos = new SesionTrabajo.Trabajo(A, "drive", AMBITO_DRIVE, PHOTOS, 2, Collections.emptySet(), "", false);
        SesionTrabajo.Resumen pendientes = SesionTrabajo.resumir(Arrays.asList(fotos), A, p.cicloCierre, p.revision);
        exigir(pendientes.pendientes == 2 && !pendientes.limpio(), "Photos' pending vault uploads did not hold a logout from another app");
        rechaza(() -> SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, hub, cierre, pendientes, false),
                "a logout from another app ignored Photos' pending vault uploads");
        SesionTrabajo.Trabajo orden = SesionTrabajo.pedirDesecho(fotos, CUENTA, p, hub, cierre, p.cicloCierre);
        SesionTrabajo.Resumen ordenado = SesionTrabajo.resumir(Arrays.asList(orden), A, p.cicloCierre, p.revision);
        exigir(ordenado.todoConDesecho, "the explicit discard did not cover Photos' vault uploads");
        SesionTrabajo.permitirGuardado(CUENTA, p, 1, p.revision, true, hub, cierre, ordenado, true);
        rechaza(() -> SesionTrabajo.confirmarDesecho(orden, CUENTA, p, hub, cierre, p.cicloCierre, 0, false),
                "the Hub acknowledged a discard of Photos' sandbox, which it cannot see");
        SesionTrabajo.Exclusiva propio = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, photos, PHOTOS, n(51));
        SesionTrabajo.Trabajo borrado = SesionTrabajo.confirmarDesecho(orden, CUENTA, p, photos, propio, p.cicloCierre, 0, false);
        exigir(borrado.desechoAplicado && borrado.pendientes == 0 && !borrado.incierto(), "Photos could not acknowledge its own discard");
    }

    // Lo que descartó una salida que llegó a cerrarse no vuelve a retener la salida. Solo
    // la app dueña puede borrarlo (las demás no ven su carpeta), y lo hace al volver a abrir
    // ese ámbito; hasta entonces su registro seguía contando, y cada salida desde otra app
    // volvía a avisar de «cambios sin enviar» ya descartados. Tampoco se vuelve a pedir su
    // descarte: ya está pedido, y no debe pasar a depender de cómo acabe la salida nueva.
    // Lo de una salida que falló (la revocación sin red) sí cuenta: el testigo sigue en la
    // misma revisión, la app no borrará la bóveda por ese descarte y esas subidas siguen
    // pendientes. Solo el descarte de una salida cerrada le dice a la app que la borre.
    // VISTO EN ROJO (2026-12-14), saltando como en 4649f9b05 todo descarte de otro cierre:
    // AssertionError: a discard of a close that failed hid its uploads from the next logout
    // Y volviendo a pedir el de una salida cerrada: AssertionError: a later close
    // re-requested a discard that a completed close already made
    private static void desechoDeUnCierreAnterior() {
        Object hub = new Object(), photos = new Object();
        SesionTrabajo.Marca a = activa();
        SesionTrabajo.Marca p = pausada(SesionTrabajo.proteger(a, a, false));
        SesionTrabajo.Exclusiva cierre = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, hub, "eu.sytue.one", n(60));
        SesionTrabajo.Trabajo fotos = new SesionTrabajo.Trabajo(A, "drive", AMBITO_DRIVE, PHOTOS, 2,
                Collections.singleton(n(61)), "", false);
        SesionTrabajo.Trabajo orden = SesionTrabajo.pedirDesecho(fotos, CUENTA, p, hub, cierre, p.cicloCierre);
        SesionTrabajo.Resumen mismo = SesionTrabajo.resumir(Arrays.asList(orden), A, p.cicloCierre, p.revision);
        exigir(mismo.pendientes == 2 && mismo.incierto && mismo.todoConDesecho,
                "the close that requested the discard stopped seeing what it discards");
        exigir(!SesionTrabajo.desechoAvisado(orden, p), "a discard counted as done before its close completed");

        // La revocación falla: el cierre se abandona y el testigo sigue en la misma revisión.
        SesionTrabajo.Marca reabierta = SesionTrabajo.pausar(p, a, false, "");
        rechaza(() -> SesionTrabajo.empezar(orden, reabierta, a, photos, PHOTOS, n(63)),
                "new work joined a discard that Photos has not applied");
        SesionTrabajo.Marca siguiente = SesionTrabajo.pausar(reabierta, a, true, n(62));
        SesionTrabajo.Resumen fallido = SesionTrabajo.resumir(Arrays.asList(orden), A, siguiente.cicloCierre, siguiente.revision);
        exigir(fallido.pendientes == 2 && !fallido.todoConDesecho, "a discard of a close that failed hid its uploads from the next logout");
        exigir(!SesionTrabajo.desechoAvisado(orden, siguiente), "Photos would erase its vault after a close that failed");
        exigir(SesionTrabajo.pideDesecho(orden, siguiente), "a new discard did not cover the uploads of a close that failed");

        // La salida se completa (cerrar la sesión cambia la revisión) y ana vuelve a entrar.
        SesionTrabajo.Marca cerrada = SesionTrabajo.publicar(p, "", false, true, n(64));
        SesionTrabajo.Marca vuelta = SesionTrabajo.publicar(cerrada, A, true, true, n(65));
        SesionTrabajo.Marca otraSalida = SesionTrabajo.pausar(vuelta, vuelta, true, n(66));
        SesionTrabajo.Resumen despues = SesionTrabajo.resumir(Arrays.asList(orden), A, otraSalida.cicloCierre, otraSalida.revision);
        exigir(despues.limpio(), "an already discarded record held a later logout");
        exigir(!SesionTrabajo.pideDesecho(orden, otraSalida), "a later close re-requested a discard that a completed close already made");
        exigir(SesionTrabajo.desechoAvisado(orden, vuelta), "Photos would keep uploads whose discard a completed close warned about");
        SesionTrabajo.Trabajo mail = new SesionTrabajo.Trabajo(A, "mail", AMBITO_A, MAIL, 1, Collections.emptySet(), "", false);
        SesionTrabajo.Resumen conMail = SesionTrabajo.resumir(Arrays.asList(orden, mail), A, otraSalida.cicloCierre, otraSalida.revision);
        exigir(conMail.pendientes == 1 && !conMail.todoConDesecho, "skipping the old discard hid new pending work of another app");
        SesionTrabajo.Exclusiva propio = SesionTrabajo.confirmarExclusiva(CUENTA, vuelta, vuelta, photos, PHOTOS, n(67));
        SesionTrabajo.Trabajo borrado = SesionTrabajo.confirmarDesecho(orden, CUENTA, vuelta, photos, propio, p.cicloCierre, 0, false);
        exigir(borrado.desechoAplicado && !SesionTrabajo.desechoAvisado(borrado, vuelta)
                && SesionTrabajo.resumir(Arrays.asList(borrado), A, "", vuelta.revision).limpio(),
                "Photos could not apply the discard of a completed close");
    }

    // El descarte guarda con qué revisión del testigo se pidió, si se avisaba de ese
    // producto (D10): sin eso, la app no puede saber si la salida que lo pidió se cerró, ni
    // si avisó de su bóveda. Lo pidió un intermediario anterior, o de un producto del que no
    // se avisa, no lo lleva y nunca borra la bóveda. Un registro guardado antes de D10 se
    // sigue leyendo.
    // VISTO EN ROJO (2026-12-14), sin guardar la revisión en el registro: AssertionError:
    // the durable record lost the login its discard was requested under
    private static void revisionDelDesecho() {
        Object hub = new Object();
        SesionTrabajo.Marca a = activa();
        SesionTrabajo.Marca p = pausada(SesionTrabajo.proteger(a, a, false));
        SesionTrabajo.Exclusiva cierre = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, hub, "eu.sytue.one", n(70));
        SesionTrabajo.Trabajo fotos = new SesionTrabajo.Trabajo(A, "drive", AMBITO_DRIVE, PHOTOS, 2, Collections.emptySet(), "", false);
        SesionTrabajo.Trabajo orden = SesionTrabajo.pedirDesecho(fotos, CUENTA, p, hub, cierre, p.cicloCierre);
        exigir(orden.desechoRevision.equals(p.revision) && SesionTrabajo.avisa(orden),
                "the discard did not record the login it was requested under");
        SesionTrabajo.Trabajo leido = SesionTrabajo.trabajoDesdeMapa(SesionTrabajo.trabajoEnMapa(orden));
        exigir(leido.desechoRevision.equals(p.revision), "the durable record lost the login its discard was requested under");
        java.util.Map<String, Object> anterior = SesionTrabajo.trabajoEnMapa(orden);
        anterior.remove("discard_revision");
        SesionTrabajo.Trabajo viejo = SesionTrabajo.trabajoDesdeMapa(anterior);
        SesionTrabajo.Marca vuelta = SesionTrabajo.publicar(SesionTrabajo.publicar(p, "", false, true, n(71)), A, true, true, n(72));
        exigir(viejo.desechoRevision.isEmpty() && !SesionTrabajo.desechoAvisado(viejo, vuelta),
                "a discard recorded before D10 would erase the vault");
        SesionTrabajo.Trabajo calendario = new SesionTrabajo.Trabajo(A, "calendar", AMBITO_CALENDAR, CALENDAR, 1, Collections.emptySet(), "", false);
        SesionTrabajo.Trabajo sinAviso = SesionTrabajo.pedirDesecho(calendario, CUENTA, p, hub, cierre, p.cicloCierre);
        exigir(!SesionTrabajo.avisa(sinAviso) && !SesionTrabajo.desechoAvisado(sinAviso, vuelta),
                "a discard of a product nobody warned about would erase its vault");
        rechaza(() -> new SesionTrabajo.Trabajo(A, "drive", AMBITO_DRIVE, PHOTOS, 0, Collections.emptySet(), "", false, p.revision),
                "a discard revision without a discard was accepted");
    }

    // Residuo de un aparato compartido: ana sale desde el Hub con «Descartar», la salida se
    // completa y entra bea. Lo de ana en Photos se quedaba cifrado en la carpeta de Photos
    // hasta que ana volviera a abrirla, porque confirmar el descarte exigía la marca vigente
    // de ana. Ahora Photos, con la sesión de bea, lo aplica y lo confirma. Solo lo de una
    // salida que llegó a cerrarse, solo en su propio paquete, y nunca lo de quien está
    // dentro, lo de quien no lo descartó ni lo que comparta dueño con eso.
    // VISTO EN ROJO (2026-12-14), quitando a mano cada guarda: sin mirar la identidad,
    // AssertionError: ana's own discard was offered to her as someone else's; sin el
    // paquete, AssertionError: another app was offered Photos' residue, which it cannot
    // see; con cualquier descarte sin aplicar en vez de desechoCerrado, AssertionError: work
    // nobody discarded, or a discard nobody warned about, was offered; sin mirar el dueño
    // compartido, AssertionError: a discard was offered over another login's pending work
    // with the same owner; sin mismaPersona, AssertionError: the residue of the person who
    // is signed in, under another login, was offered; sin exigir que no quede nada,
    // AssertionError: a cleanup that left work behind was acknowledged.
    private static void desechoDeQuienSalio() {
        Object hub = new Object(), photos = new Object();
        java.util.function.Predicate<SesionTrabajo.Trabajo> nadie = t -> false;
        SesionTrabajo.Marca a = activa();
        SesionTrabajo.Marca p = pausada(SesionTrabajo.proteger(a, a, false));
        SesionTrabajo.Exclusiva cierre = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, hub, "eu.sytue.one", n(80));
        SesionTrabajo.Trabajo fotos = new SesionTrabajo.Trabajo(A, "drive", AMBITO_DRIVE, PHOTOS, 2, Collections.singleton(n(81)), "", false);
        SesionTrabajo.Trabajo orden = SesionTrabajo.pedirDesecho(fotos, CUENTA, p, hub, cierre, p.cicloCierre);
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(orden), p, PHOTOS, "drive", nadie, 8).isEmpty(),
                "the residue of whoever is still signed in was offered as someone else's");

        // La salida se completa (cerrar cambia la revisión) y entra bea.
        SesionTrabajo.Marca cerrada = SesionTrabajo.publicar(p, "", false, true, n(82));
        SesionTrabajo.Marca b = SesionTrabajo.publicar(cerrada, B, true, true, n(83));
        java.util.List<SesionTrabajo.Trabajo> ajenos = SesionTrabajo.desechosAjenos(Arrays.asList(orden), b, PHOTOS, "drive", nadie, 8);
        exigir(ajenos.size() == 1 && ajenos.get(0) == orden, "Photos was not offered the discard a completed close left in its sandbox");
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(orden), b, DRIVE, "drive", nadie, 8).isEmpty(),
                "another app was offered Photos' residue, which it cannot see");
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(orden), b, PHOTOS, "mail", nadie, 8).isEmpty(),
                "another product's scope was offered");
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(orden), b, PHOTOS, "drive", t -> true, 8).isEmpty(),
                "the residue of the person who is signed in, under another login, was offered");
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(orden, orden), b, PHOTOS, "drive", nadie, 1).size() == 1,
                "the offer ignored its limit");
        // Si quien vuelve es ana, es lo suyo: lo aplica su app por confirmarDesecho.
        SesionTrabajo.Marca anaVuelve = SesionTrabajo.publicar(cerrada, A, true, true, n(91));
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(orden), anaVuelve, PHOTOS, "drive", nadie, 8).isEmpty(),
                "ana's own discard was offered to her as someone else's");
        SesionTrabajo.Exclusiva deAnaVuelta = SesionTrabajo.confirmarExclusiva(CUENTA, anaVuelve, anaVuelve, photos, PHOTOS, n(92));
        rechaza(() -> SesionTrabajo.confirmarDesechoAjeno(orden, CUENTA, anaVuelve, photos, deAnaVuelta, p.cicloCierre, 0, false),
                "ana acknowledged her own discard as someone else's");

        // Lo que comparte dueño con trabajo de otra identidad que no se descartó no se
        // ofrece: borrar por ese dueño se lo llevaría.
        String c = "c".repeat(64);
        SesionTrabajo.Trabajo vivo = new SesionTrabajo.Trabajo(c, "drive", AMBITO_DRIVE, PHOTOS, 1, Collections.emptySet(), "", false);
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(orden, vivo), b, PHOTOS, "drive", nadie, 8).isEmpty(),
                "a discard was offered over another login's pending work with the same owner");
        SesionTrabajo.Trabajo vacio = SesionTrabajo.vacio(c, "drive", AMBITO_DRIVE, PHOTOS);
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(orden, vacio), b, PHOTOS, "drive", nadie, 8).size() == 1,
                "an empty record of another login blocked the cleanup");

        // Ni lo pendiente sin descartar de quien salió, ni un descarte sin revisión (de un
        // intermediario anterior a D10 o de un producto del que no se avisaba).
        SesionTrabajo.Trabajo sinDescartar = new SesionTrabajo.Trabajo(A, "drive", AMBITO_DRIVE, PHOTOS, 2, Collections.emptySet(), "", false);
        SesionTrabajo.Trabajo sinRevision = new SesionTrabajo.Trabajo(A, "drive", AMBITO_DRIVE, PHOTOS, 2, Collections.emptySet(), p.cicloCierre, false);
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(sinDescartar, sinRevision), b, PHOTOS, "drive", nadie, 8).isEmpty(),
                "work nobody discarded, or a discard nobody warned about, was offered");

        // Confirmar: solo Photos, con su EX, la misma generación y nada que quede.
        SesionTrabajo.Exclusiva dePhotos = SesionTrabajo.confirmarExclusiva(CUENTA, b, b, photos, PHOTOS, n(84));
        SesionTrabajo.Exclusiva delHub = SesionTrabajo.confirmarExclusiva(CUENTA, b, b, hub, "eu.sytue.one", n(85));
        rechaza(() -> SesionTrabajo.confirmarDesechoAjeno(orden, CUENTA, b, hub, delHub, p.cicloCierre, 0, false),
                "the Hub acknowledged a cleanup of Photos' sandbox");
        rechaza(() -> SesionTrabajo.confirmarDesechoAjeno(orden, CUENTA, b, photos, dePhotos, n(86), 0, false),
                "a discard of another generation was acknowledged");
        rechaza(() -> SesionTrabajo.confirmarDesechoAjeno(orden, CUENTA, b, photos, dePhotos, p.cicloCierre, 1, false),
                "a cleanup that left work behind was acknowledged");
        rechaza(() -> SesionTrabajo.confirmarDesechoAjeno(sinDescartar, CUENTA, b, photos, dePhotos, p.cicloCierre, 0, false),
                "work nobody discarded was acknowledged as discarded");
        rechaza(() -> SesionTrabajo.confirmarDesechoAjeno(sinRevision, CUENTA, b, photos, dePhotos, p.cicloCierre, 0, false),
                "a discard nobody warned about was acknowledged");
        SesionTrabajo.Exclusiva deAna = SesionTrabajo.confirmarExclusiva(CUENTA, p, a, photos, PHOTOS, n(87));
        rechaza(() -> SesionTrabajo.confirmarDesechoAjeno(orden, CUENTA, p, photos, deAna, p.cicloCierre, 0, false),
                "the login that is still in acknowledged its own discard as someone else's");
        exigir(SesionTrabajo.confirmarDesechoAjeno(orden, CUENTA, b, photos, dePhotos, p.cicloCierre, 0, true) == orden,
                "a failed local delete became acknowledged");
        SesionTrabajo.Trabajo borrado = SesionTrabajo.confirmarDesechoAjeno(orden, CUENTA, b, photos, dePhotos, p.cicloCierre, 0, false);
        exigir(borrado.desechoAplicado && borrado.pendientes == 0 && !borrado.incierto() && borrado.identidad.equals(A),
                "Photos could not acknowledge the discard of a login that left");
        exigir(SesionTrabajo.desechosAjenos(Arrays.asList(borrado), b, PHOTOS, "drive", nadie, 8).isEmpty(),
                "an applied discard was offered again");

        // ana vuelve: lo suyo ya está aplicado, ni retiene su salida ni se vuelve a pedir.
        SesionTrabajo.Marca vuelta = SesionTrabajo.publicar(SesionTrabajo.publicar(b, "", false, true, n(88)), A, true, true, n(89));
        exigir(SesionTrabajo.resumir(Arrays.asList(borrado), A, "", vuelta.revision).limpio()
                && !SesionTrabajo.pideDesecho(borrado, SesionTrabajo.pausar(vuelta, vuelta, true, n(90))),
                "the discard applied for ana while she was away held her next logout");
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

    // D19: deshacer la pausa es de quien la sostiene. Hasta ahora cualquier app de la
    // cuenta con el testigo vigente la deshacía, y una que abría mientras otra cerraba
    // sesión reanudaba el trabajo en mitad del cierre. Una huérfana, en cambio, la deshace
    // cualquiera: un cierre que ya no está no deja a nadie sin apps.
    // VISTO EN ROJO (2026-12-13), sin exigir que la sostenga: AssertionError: another app undid the pause of a live close
    private static void soloQuienSostieneDeshace() {
        final long inicio = 1_000;
        final long plazo = SesionTrabajo.Arriendos.PLAZO_MS;
        final SesionTrabajo.Marca a = activa();
        final SesionTrabajo.Marca p = pausada(a);
        final Object cierre = new Object();
        final Object otraApp = new Object();

        SesionTrabajo.Arriendos vivo = new SesionTrabajo.Arriendos(inicio);
        vivo.pausada(CUENTA, p, cierre);
        rechaza(() -> SesionTrabajo.reanudar(vivo, CUENTA, p, a, otraApp, inicio + 1),
                "another app undid the pause of a live close");
        SesionTrabajo.Marca deshecha = SesionTrabajo.reanudar(vivo, CUENTA, p, a, cierre, inicio + 1);
        exigir(!deshecha.pausada && deshecha.activa && deshecha.revision.equals(p.revision)
                && deshecha.cicloCierre.isEmpty(), "the close could not undo its own pause");
        exigir(SesionTrabajo.reanudar(vivo, CUENTA, a, a, otraApp, inicio + 1) == a, "undoing touched a login without a pause");

        // Quien se suma a la pausa (Salir con una huérfana, u otro Salir a la vez) también
        // la sostiene, y la puede deshacer: el primer cierre ya no confirmará y se repite.
        SesionTrabajo.Arriendos sumada = new SesionTrabajo.Arriendos(inicio);
        sumada.pausada(CUENTA, p, cierre);
        sumada.pausada(CUENTA, p, otraApp);
        exigir(!SesionTrabajo.reanudar(sumada, CUENTA, p, a, otraApp, inicio + 1).pausada, "a joined close could not undo the pause");

        // Huérfana: su cierre murió, dejó de renovar o el intermediario se reinició y
        // nadie la renovó en el plazo. Entonces sí la deshace cualquiera.
        SesionTrabajo.Arriendos muerto = new SesionTrabajo.Arriendos(inicio);
        muerto.pausada(CUENTA, p, cierre);
        muerto.murio(cierre);
        exigir(!SesionTrabajo.reanudar(muerto, CUENTA, p, a, otraApp, inicio + 1).pausada, "a dead close's pause could not be undone");
        SesionTrabajo.Arriendos parado = new SesionTrabajo.Arriendos(inicio);
        parado.pausada(CUENTA, p, cierre);
        parado.renovar(CUENTA, p, cierre, inicio);
        rechaza(() -> SesionTrabajo.reanudar(parado, CUENTA, p, a, otraApp, inicio + plazo - 1),
                "another app undid the pause of a renewing close");
        exigir(!SesionTrabajo.reanudar(parado, CUENTA, p, a, otraApp, inicio + plazo).pausada, "a close that stopped renewing kept its pause");
        SesionTrabajo.Arriendos reinicio = new SesionTrabajo.Arriendos(inicio);
        rechaza(() -> SesionTrabajo.reanudar(reinicio, CUENTA, p, a, otraApp, inicio + plazo - 1),
                "a restarted broker let another app undo a pause before its close could renew it");
        exigir(!SesionTrabajo.reanudar(reinicio, CUENTA, p, a, otraApp, inicio + plazo).pausada, "an unclaimed pause after a broker restart was never undone");
        // El abort de su cierre dentro de ese plazo: renueva, con lo que la vuelve a hacer
        // suya, y la deshace (ajustes.suspender). Sin eso, sus obras seguían en pausa.
        // VISTO EN ROJO (2026-12-13), con renovar sin reclamar una pausa sin arriendo: AssertionError: the close could not reclaim its pause after a broker restart
        SesionTrabajo.Arriendos reclamada = new SesionTrabajo.Arriendos(inicio);
        rechaza(() -> SesionTrabajo.reanudar(reclamada, CUENTA, p, a, cierre, inicio + 1),
                "a restarted broker let a close undo a pause it had not reclaimed");
        exigir(reclamada.renovar(CUENTA, p, cierre, inicio + 1), "the close could not reclaim its pause after a broker restart");
        exigir(!SesionTrabajo.reanudar(reclamada, CUENTA, p, a, cierre, inicio + 2).pausada, "the close could not undo its reclaimed pause");

        // El cierre de un ciclo anterior no sostiene la pausa del siguiente.
        SesionTrabajo.Marca segunda = SesionTrabajo.pausar(SesionTrabajo.pausar(p, a, false, ""), a, true, n(34));
        SesionTrabajo.Arriendos relevo = new SesionTrabajo.Arriendos(inicio);
        relevo.pausada(CUENTA, p, cierre);
        relevo.soltar(CUENTA);
        relevo.pausada(CUENTA, segunda, otraApp);
        rechaza(() -> SesionTrabajo.reanudar(relevo, CUENTA, segunda, a, cierre, inicio + 1),
                "a stale close undid a later close's pause");

        // Y el testigo sigue mandando: el de otro inicio de sesión no deshace nada.
        SesionTrabajo.Marca b = SesionTrabajo.publicar(a, B, true, true, n(35));
        SesionTrabajo.Marca pb = SesionTrabajo.pausar(b, b, true, n(36));
        SesionTrabajo.Arriendos ajena = new SesionTrabajo.Arriendos(inicio);
        ajena.pausada(CUENTA, pb, cierre);
        rechaza(() -> SesionTrabajo.reanudar(ajena, CUENTA, pb, a, cierre, inicio + 1),
                "an earlier login's witness undid another session's pause");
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
        subidasDeLaBovedaDeOtraApp();
        desechoDeUnCierreAnterior();
        revisionDelDesecho();
        desechoDeQuienSalio();
        arriendosDePausa();
        soloQuienSostieneDeshace();
        System.out.println("SESSION_WORK_RULES_PASS");
    }
    private SesionTrabajoPrueba() {}
}
