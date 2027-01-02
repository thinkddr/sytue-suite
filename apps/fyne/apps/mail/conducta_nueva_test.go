// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// Lo que hacen las funciones nuevas con el buzón delante. Los casos que la web decide igual
// están en `funciones_nuevas_test.go`.

// servicioBoveda es el buzón en la bóveda, con las reglas de su núcleo: cada una lleva la
// revisión de la que parte y se aplica en el dispositivo.
type servicioBoveda struct {
	*privateOutgoingUIService
	aplicada    api.MailFilterApplied
	errAplicada error
	// otros son los hilos que se leen aparte del de siempre.
	otros map[string][]api.MailMessage
}

func (s *servicioBoveda) Thread(ctx context.Context, hilo string) ([]api.MailMessage, error) {
	if ms, hay := s.otros[hilo]; hay {
		return ms, nil
	}
	return s.servicioFalso.Thread(ctx, hilo)
}

func (s *servicioBoveda) ApplyFilter(_ context.Context, id string) (api.MailFilterApplied, error) {
	s.apuntar("ApplyFilter", id)
	return s.aplicada, s.errAplicada
}

func (s *servicioBoveda) UpdateFilter(ctx context.Context, f api.MailFilter) error {
	i := slices.IndexFunc(s.reglas, func(x api.MailFilter) bool { return x.ID == f.ID })
	if i < 0 || s.reglas[i].PrivateRevision != f.PrivateRevision {
		return errors.New("conflicto: la regla ha cambiado")
	}
	f.PrivateRevision += "+"
	return s.servicioFalso.UpdateFilter(ctx, f)
}

func enBoveda(base *servicioFalso) (*servicioBoveda, *outgoingUIProbe) {
	sale := &outgoingUIProbe{}
	return &servicioBoveda{privateOutgoingUIService: &privateOutgoingUIService{
		privateDraftService: &privateDraftService{servicioFalso: base, port: &draftRevisionUIProbe{}}, outbox: sale,
	}}, sale
}

// ofrece dice si a la vista hay un botón con ese nombre accesible.
func ofrece(w fyne.Window, rotulo string) *ui.Boton {
	raices := append(slices.Clone(w.Canvas().Overlays().List()), w.Content())
	for _, raiz := range raices {
		if xs := recorrido.Buscar(raiz, func(o fyne.CanvasObject) bool {
			x, es := o.(*ui.Boton)
			return es && x.AccessibilityLabel() == rotulo
		}); len(xs) > 0 {
			return xs[0].(*ui.Boton)
		}
	}
	return nil
}

func mensajeAbierto(t *testing.T, b *Buzon, hilo string) Mensaje {
	t.Helper()
	i := slices.IndexFunc(b.P.Bandeja.Conversaciones, func(c Conversacion) bool { return c.HiloID == hilo })
	if i < 0 {
		t.Fatalf("no está el hilo %q", hilo)
	}
	b.Abrir(b.P.Bandeja.Conversaciones[i])
	return b.P.Lector.Conversacion.Mensajes[0]
}

// ---- Darse de baja con la bóveda ----

const conBaja = "From: boletin@lista.eu\r\nTo: ada@example.org\r\nSubject: Boletín\r\nList-Unsubscribe: "

func TestLaBajaPorCorreoSoloSaleAlConfirmar(t *testing.T) {
	base := servicioConTodas()
	base.crudo["m2"] = conBaja + "<mailto:baja@lista.eu?subject=fuera>\r\n\r\nHola\r\n"
	s, sale := enBoveda(base)
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	m := mensajeAbierto(t, b, "h2")
	if !b.P.Lector.Baja {
		t.Fatal("con la bóveda no se ofrece darse de baja")
	}
	b.darseDeBaja(m)
	if !hayDialogo(w.Canvas(), b.P.T.T("reader.unsubscribeTitle", nil)) || len(sale.inputs) != 0 {
		t.Fatalf("no pregunta antes de escribir: %d envíos", len(sale.inputs))
	}
	if texto := parrafosDe(w.Canvas().Overlays().Top()); !strings.Contains(texto, "baja@lista.eu") || !strings.Contains(texto, "ada@example.org") {
		t.Errorf("la pregunta no dice a quién se escribe y desde dónde: %q", texto)
	}
	tapPrivateConsent(t, b, w, "common.cancel")
	if len(sale.inputs) != 0 {
		t.Fatal("cancelar ha escrito igual")
	}
	// Sale una vez aunque se pierda la respuesta: el reintento es la misma operación.
	sale.loseACK = true
	b.darseDeBaja(m)
	tapPrivateConsent(t, b, w, "reader.unsubscribeSend")
	if !hayDialogo(w.Canvas(), b.P.T.T("reader.unsubscribeTitle", nil)) {
		t.Fatal("con el fallo se cierra la pregunta y no se puede repetir")
	}
	tapPrivateConsent(t, b, w, "reader.unsubscribeSend")
	if len(sale.inputs) != 1 || len(sale.commits) != 2 || sale.commits[0] != sale.commits[1] {
		t.Fatalf("el reintento es otro envío: %d preparados, %d entregas", len(sale.inputs), len(sale.commits))
	}
	in := sale.inputs[0]
	if x, _ := eml.Leer(bytes.NewReader(in.MIME)); in.From != "ada@example.org" || !slices.Equal(in.Recipients, []string{"baja@lista.eu"}) || x.Asunto != "fuera" {
		t.Errorf("escribe desde %q a %q con asunto %q", in.From, in.Recipients, x.Asunto)
	}
	if b.P.Lector.Baja || base.pidio("DoUnsubscribe")+base.pidio("Unsubscribe") != 0 {
		t.Errorf("tras darse de baja se sigue ofreciendo, o se ha preguntado al servicio: %v", base.llamadas)
	}
}

func TestLaBajaPorWebAbreElNavegadorYNoPideNada(t *testing.T) {
	base := servicioConTodas()
	base.crudo["m2"] = conBaja + "<https://lista.eu/baja?u=1>, <mailto:baja@lista.eu>\r\nList-Unsubscribe-Post: List-Unsubscribe=One-Click\r\n\r\nHola\r\n"
	s, sale := enBoveda(base)
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	a := &abridorFalso{}
	b.Abridor = a
	b.darseDeBaja(mensajeAbierto(t, b, "h2"))
	if len(a.abiertas) != 0 {
		t.Fatal("abre la página sin preguntar")
	}
	tapPrivateConsent(t, b, w, "reader.unsubscribeOpen")
	if !slices.Equal(a.abiertas, []string{"https://lista.eu/baja?u=1"}) || len(sale.inputs) != 0 || base.pidio("DoUnsubscribe") != 0 {
		t.Errorf("abiertas %q, envíos %d, llamadas %v", a.abiertas, len(sale.inputs), base.llamadas)
	}
}

func parrafosDe(o fyne.CanvasObject) string {
	var out strings.Builder
	for _, x := range recorrido.Buscar(o, func(o fyne.CanvasObject) bool { _, es := o.(*ui.Parrafo); return es }) {
		out.WriteString(x.(*ui.Parrafo).Texto + "\n")
	}
	return out.String()
}

// ---- Adjuntos, reenviar y usar como nuevo ----

func TestElZipLlevaTodosSinPisarseNiSalirse(t *testing.T) {
	vis := func(nombre, datos string) AdjuntoVisible {
		return AdjuntoVisible{Adjunto: eml.Adjunto{Nombre: nombre, Datos: []byte(datos)}}
	}
	crudo, err := zipDeAdjuntos([]AdjuntoVisible{vis("a.txt", "uno"), vis("a.txt", "dos"), vis("../../b.txt", "tres")}, hace)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(crudo), int64(len(crudo)))
	if err != nil {
		t.Fatal(err)
	}
	visto, dentro := map[string]bool{}, make([]string, 0, len(z.File))
	for _, f := range z.File {
		if visto[f.Name] || strings.ContainsAny(f.Name, `/\`) {
			t.Errorf("nombre repetido o con carpeta: %q", f.Name)
		}
		visto[f.Name] = true
		r, _ := f.Open()
		datos, _ := io.ReadAll(r)
		dentro = append(dentro, string(datos))
	}
	if !slices.Equal(dentro, []string{"uno", "dos", "tres"}) {
		t.Errorf("contenido: %q", dentro)
	}
}

func TestReenviarComoAdjuntoLlevaElOriginalEntero(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.reenviarComoAdjunto(mensajeAbierto(t, b, "h1"))
	br := b.redaccion.r.B
	if br.Asunto != "Fwd: Calendario" || br.Para != "" || len(br.Adjuntos) != 1 {
		t.Fatalf("borrador: %+v", br)
	}
	a := br.Adjuntos[0]
	if a.Nombre != "Calendario.eml" || a.Tipo != "application/octet-stream" || string(a.Datos) != "Subject: Calendario\r\n\r\nHola:\r\n\r\nOs paso las ventanas.\r\n" {
		t.Errorf("adjunto %q (%s): %q", a.Nombre, a.Tipo, a.Datos)
	}
}

func TestUsarComoNuevoNoGuardaEncimaNiSigueElHilo(t *testing.T) {
	s := servicioConTodas()
	s.crudo["m1"] = "From: ada@example.org\r\nTo: luis@example.org\r\nSubject: Acta\r\nIn-Reply-To: <x@example.org>\r\nReferences: <x@example.org>\r\n\r\nTexto del acta\r\n"
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.usarComoNuevo(mensajeAbierto(t, b, "h1"))
	br := b.redaccion.r.B
	if br.ID != "" || br.EnRespuestaA != "" || len(br.Referencias) != 0 || br.Responde != "" {
		t.Errorf("sigue atado al original: %+v", br)
	}
	if br.Para != "luis@example.org" || br.Asunto != "Acta" || !strings.Contains(br.Cuerpo, "Texto del acta") {
		t.Errorf("no lleva lo escrito: %+v", br)
	}
}

// El saneado quita los píxeles de 1×1, y con ellos se iba el aviso de que los había.
func TestSoloRastreadoresTambienSeDicen(t *testing.T) {
	b, _ := buzonDePrueba(t, &servicioFalso{})
	b.ConFormato()
	l := b.P.Lector
	l.AlVerImagenes = func(Mensaje, bool) {}
	const crudo = `<p>Hola</p><img src="https://p.example/a.gif" width="1" height="1">`
	l.Cuerpo = func(string) (Cuerpo, bool) {
		return Cuerpo{Texto: "Hola", HTML: SanearHTMLLectura(crudo), ConFormato: true, Hallazgos: hallazgosDe("", "Hola", crudo)}, true
	}
	c := nuevaTarjetaMensaje(l, MensajeDe(api.MailMessage{ID: "m1", From: "a@example.org"}), true)
	aviso, _, _, _, _ := c.medidaCuerpo(600)
	if !strings.Contains(strings.Join(aviso, " "), l.T.T("reader.trackers", map[string]any{"count": 1})) {
		t.Errorf("no se dice que había un rastreador: %q", aviso)
	}
	if c.conFormato().ver != nil {
		t.Error("ofrece «Mostrar imágenes» y no hay ninguna que mostrar")
	}
}

// ---- Fijar, avisar y buscar ----

func TestFijarPoneDelanteYSoltarDevuelveASuSitio(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	b.Preferencias = almacenAjustesFalso{}
	b.fijar("h2")
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Equal(got, []string{"h2", "h1", "h4"}) {
		t.Fatalf("fijada no va delante: %q", got)
	}
	b.fijar("h2")
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Equal(got, []string{"h1", "h2", "h4"}) {
		t.Fatalf("al soltarla no vuelve a su sitio: %q", got)
	}
}

// La que no venía en la primera página se trae; la que ya no está en Recibidos se suelta.
func TestLaFijadaQueNoVeniaSeTraeYLaArchivadaSeSuelta(t *testing.T) {
	s := servicioConTodas()
	s.hilo = []api.MailMessage{sobre("m9", "h9", "in", "Antigua", true, 900*time.Hour)}
	b, _ := buzonDePrueba(t, s)
	b.Preferencias = almacenAjustesFalso{ClaveFijadas: `["h9"]`}
	b.Arrancar(context.Background())
	if got := hilos(b.P.Bandeja.Conversaciones); len(got) == 0 || got[0] != "h9" {
		t.Fatalf("la fijada antigua no se ha traído: %q", got)
	}
	s.hilo[0].MailboxID = "ar"
	b.Refrescar()
	if got := b.fijadas(); len(got) != 0 {
		t.Errorf("archivada, sigue apuntada como fijada: %q", got)
	}
}

func TestAvisaDeLoEnviadoSinRespuestaYLoOlvidaAlContestar(t *testing.T) {
	s := servicioConTodas()
	enviado := sobre("e1", "h7", "se", "Presupuesto", true, 5*24*time.Hour)
	enviado.From = "ada@example.org"
	s.hilo = []api.MailMessage{enviado}
	b, _ := buzonDePrueba(t, s)
	guardado := almacenAjustesFalso{}
	b.Preferencias = guardado
	b.Arrancar(context.Background())
	b.seguir(Mensaje{ID: "e1", HiloID: "h7", Recibido: enviado.ReceivedAt}, 7)
	b.Refrescar()
	if len(b.P.Bandeja.SinRespuesta) != 0 {
		t.Fatal("avisa antes de tiempo")
	}
	b.seguir(Mensaje{ID: "e1", HiloID: "h7", Recibido: enviado.ReceivedAt}, 3)
	b.Refrescar()
	if xs := b.P.Bandeja.SinRespuesta; len(xs) != 1 || xs[0].Asunto != "Presupuesto" {
		t.Fatalf("no avisa de lo que nadie ha contestado: %+v", xs)
	}
	if strings.Contains(guardado[ClaveSeguimiento], "Presupuesto") {
		t.Error("el asunto queda en claro en el dispositivo")
	}
	s.hilo = append(s.hilo, sobre("r1", "h7", "in", "Re: Presupuesto", true, time.Hour))
	b.Refrescar()
	if len(b.P.Bandeja.SinRespuesta) != 0 || len(b.seguimientos()) != 0 {
		t.Errorf("contestado, sigue avisando: %+v %+v", b.P.Bandeja.SinRespuesta, b.seguimientos())
	}
}

func TestUnaBusquedaSeRecuerdaCuandoSeQuedaQuieta(t *testing.T) {
	s := servicioConTodas()
	s.buscados = []api.MailMessage{sobre("m1", "h1", "in", "Factura", true, 0)}
	b, pendientes := buzonDePrueba(t, s)
	b.Preferencias = almacenAjustesFalso{}
	b.Arrancar(context.Background())
	gastar := func() {
		for _, f := range *pendientes {
			f()
		}
		*pendientes = nil
	}
	*pendientes = nil
	b.buscarYa("fac")
	b.buscarYa("factura")
	gastar()
	if got := b.busquedas().Recientes; !slices.Equal(got, []string{"factura"}) {
		t.Errorf("recientes %q: solo la que se quedó", got)
	}
}

// ---- Densidad ----

func TestLaFilaCompactaEsMasBajaYCabeEnElla(t *testing.T) {
	// `py-1!` + 22 + 18 + `border-b`: 49, medidos en Chromium.
	if AltoFilaCompacta != 49 {
		t.Fatalf("la fila compacta mide %v y las clases de la web dan 49", AltoFilaCompacta)
	}
	b, _, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 800))
	guardado := almacenAjustesFalso{}
	b.Preferencias = guardado
	b.cambiarDensidad(DensidadCompacta)
	if !b.P.Bandeja.Compacta || !strings.Contains(guardado[ClaveDensidad], DensidadCompacta) {
		t.Errorf("la densidad no se aplica o no se guarda: %v %q", b.P.Bandeja.Compacta, guardado)
	}
	b.Refrescar()
	if !b.P.Bandeja.Compacta {
		t.Error("recargar la lista la devuelve a cómoda")
	}
}

// ---- Firmas ----

func bloques(texto string) []notes.Bloque { return notes.Leer(HTMLDeTexto(texto)).ParaEditar().Bloques }

func puntero(s string) *string { return &s }

// Cambiar de firma no puede tocar lo escrito: son los casos de `firmas.test.ts`.
func TestCambiarFirmaNoTocaLoEscrito(t *testing.T) {
	const cita = "\n> -- \n> Ana"
	html := func(texto string) string { return htmlDeBloques(bloques(texto)) }
	for _, c := range []struct {
		nombre, cuerpo string
		anterior       *string
		nueva          string
		elegida        bool
		quiero         string // vacío: no se toca
	}{
		{"cambia la puesta y deja la cita", ConFirma("Hola", "Yo", false) + cita, puntero("Yo"), "Ventas\nAcme", false, ConFirma("Hola", "Ventas\nAcme", false) + cita},
		{"la quita", ConFirma("Hola", "Yo", false), puntero("Yo"), "", true, "Hola"},
		{"sin firma al abrir, entra al final", "Hola", puntero(""), "Yo", false, ConFirma("Hola", "Yo", false)},
		{"retocada, no se toca", ConFirma("Hola", "Yo mismo", false), puntero("Yo"), "Ventas", false, ""},
		{"retocada y elegida, se añade", ConFirma("Hola", "Yo mismo", false), puntero("Yo"), "Ventas", true, ConFirma(ConFirma("Hola", "Yo mismo", false), "Ventas", false)},
		{"de un borrador reabierto no se sabe", ConFirma("Hola", "Yo", false), nil, "Ventas", false, ""},
		{"más larga que el cuerpo", "Hola", puntero("a\nb\nc"), "Ventas", false, ""},
	} {
		got, cambia := cambiarFirma(bloques(c.cuerpo), c.anterior, c.nueva, c.elegida)
		if !cambia && c.quiero == "" {
			continue
		}
		if got != html(c.quiero) || c.quiero == "" {
			t.Errorf("%s:\n  sale %q\n  es   %q", c.nombre, got, html(c.quiero))
		}
	}
}

func TestLaFirmaDeCadaDireccionEntraSola(t *testing.T) {
	s := servicioConTodas()
	s.firma, s.alias = "Ada", []string{"ventas@example.org"}
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 900))
	b.Preferencias = almacenAjustesFalso{}
	// Se escribe en el diálogo de «Firma», sin tocar la de siempre.
	g := b.editarFirma()
	g.escribir(FirmaExtra{ID: "f1"})
	if !g.guardar.Inerte {
		t.Error("con una firma a medias, el botón del pie la perdería")
	}
	g.nombre.PonerTexto("Ventas")
	g.texto.PonerTexto("Equipo de ventas\nAcme")
	g.editando.De = "ventas@example.org"
	ofrece(w, b.P.T.T("signature.saveOne", nil)).Tapped(nil)
	if fs := b.firmasExtra(); len(fs) != 1 || fs[0].Nombre != "Ventas" || fs[0].De != "ventas@example.org" || s.pidio("SetSignature") != 0 {
		t.Fatalf("firmas %+v, llamadas %v", fs, s.llamadas)
	}
	g.d.Cerrar()

	b.Redactar()
	r := b.redaccion.r
	if !strings.HasSuffix(r.B.Cuerpo, "\n-- \nAda") {
		t.Fatalf("abre sin la de siempre: %q", r.B.Cuerpo)
	}
	escribir(r, "Buenos días")
	r.B.De = "ventas@example.org"
	r.AlCambiarDe()
	if !strings.HasPrefix(r.B.Cuerpo, "Buenos días\n") || !strings.HasSuffix(r.B.Cuerpo, "\n-- \nEquipo de ventas\nAcme") || strings.Contains(r.B.Cuerpo, "Ada") {
		t.Fatalf("al cambiar de dirección: %q", r.B.Cuerpo)
	}
	// Se sigue escribiendo en el editor nuevo, y lo escrito llega al borrador.
	escribir(r, "Ah, y ")
	if !strings.HasPrefix(r.B.Cuerpo, "Ah, y Buenos días") {
		t.Errorf("lo escrito después no llega: %q", r.B.Cuerpo)
	}
	r.PonerFirma("", true)
	if strings.Contains(r.B.Cuerpo, "-- ") || !strings.HasPrefix(r.B.Cuerpo, "Ah, y Buenos días") {
		t.Errorf("«Sin firma» deja %q", r.B.Cuerpo)
	}
}

func TestUnaDireccionTieneUnaSolaFirma(t *testing.T) {
	antes := []FirmaExtra{{ID: "1", Nombre: "A", Texto: "a", De: "x@e.eu"}, {ID: "2", Nombre: "B", Texto: "b"}}
	got := conFirma(antes, FirmaExtra{ID: "2", Nombre: " B ", Texto: "b\n\n", De: "x@e.eu"})
	want := []FirmaExtra{{ID: "1", Nombre: "A", Texto: "a"}, {ID: "2", Nombre: "B", Texto: "b", De: "x@e.eu"}}
	if !slices.Equal(got, want) || antes[0].De != "x@e.eu" {
		t.Errorf("queda %+v (y la de partida, %+v)", got, antes)
	}
}

// ---- Destinatarios de fuera ----

func TestAvisaUnaVezPorDominioDeFuera(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.Preferencias = almacenAjustesFalso{}
	titulo := b.P.T.T("compose.externalTitle", nil)
	abrir := func(para string) {
		b.abrirRedactor(Borrador{Para: para, Cc: "luis@example.org", Asunto: "Hola", Cuerpo: "Qué tal."})
	}
	abrir("ana@otra.eu")
	b.enviar(b.redaccion, avisosVistos{})
	if !hayDialogo(w.Canvas(), titulo) || s.pidio("Send") != 0 {
		t.Fatalf("no avisa de otra.eu: %v", s.llamadas)
	}
	if texto := parrafosDe(w.Canvas().Overlays().Top()); !strings.Contains(texto, "otra.eu") || strings.Contains(texto, "example.org") {
		t.Errorf("no dice el dominio de fuera, y solo ese: %q", texto)
	}
	tapPrivateConsent(t, b, w, "common.cancel")
	if s.pidio("Send") != 0 || b.redaccion == nil || len(b.dominiosVistos()) != 0 {
		t.Fatal("cancelar envía, cierra o da el dominio por bueno")
	}
	// Programar pregunta lo mismo.
	b.redaccion.r.AlternarProgramar()
	b.programar(b.redaccion, time.Now().Add(time.Hour), true)
	if !hayDialogo(w.Canvas(), titulo) || s.pidio("Schedule") != 0 {
		t.Fatal("programar no avisa")
	}
	tapPrivateConsent(t, b, w, "compose.noSubjectSend")
	if s.pidio("Schedule") != 1 || b.redaccion != nil {
		t.Fatalf("«Enviar igual» no lo programa: %v", s.llamadas)
	}
	abrir("bea@otra.eu")
	b.enviar(b.redaccion, avisosVistos{})
	if s.pidio("Send") != 1 {
		t.Errorf("vuelve a preguntar por el mismo dominio: %v", s.llamadas)
	}
}

// Con la bóveda ya hay una pregunta en cada envío: el dominio va en ella, no en otra.
func TestConLaBovedaElDominioDeFueraVaEnElPermiso(t *testing.T) {
	s, sale := enBoveda(servicioConTodas())
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.Preferencias = almacenAjustesFalso{}
	b.abrirRedactor(Borrador{Para: "ana@otra.eu", Asunto: "Hola", Cuerpo: "Qué tal."})
	b.enviar(b.redaccion, avisosVistos{})
	if texto := parrafosDe(w.Canvas().Overlays().Top()); !strings.Contains(texto, "otra.eu") {
		t.Errorf("el permiso no nombra el dominio nuevo: %q", texto)
	}
	tapPrivateConsent(t, b, w, "privateMail.smtpConsentConfirm")
	if len(sale.inputs) != 1 || !slices.Equal(b.dominiosVistos(), []string{"otra.eu"}) {
		t.Errorf("envíos %d, dominios %q", len(sale.inputs), b.dominiosVistos())
	}
}

// ---- Minimizar ----

func TestMinimizarConservaLoEscritoYDejaUsarElBuzon(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Para: "ana@example.org", Asunto: "Informe"})
	rd := b.redaccion
	escribir(rd.r, "A medias")
	if b.Atajo(w.Canvas(), 'j') {
		t.Fatal("con el redactor delante, los atajos son suyos")
	}
	ofrece(w, b.P.T.T("compose.minimize", nil)).Tapped(nil)
	if b.redaccion != rd || w.Canvas().Overlays().Top() != nil {
		t.Fatal("minimizar suelta la redacción o deja el diálogo puesto")
	}
	if !b.Atajo(w.Canvas(), 'j') {
		t.Error("minimizado, el buzón sigue sin atajos")
	}
	pestana := ofrece(w, b.P.T.T("compose.restore", map[string]any{"subject": "Informe"}))
	if pestana == nil {
		t.Fatal("no queda ninguna pestaña con el asunto")
	}
	pestana.Tapped(nil)
	if b.redaccion != rd || !b.redactando() || rd.r.B.Cuerpo != "A medias" || ofrece(w, pestana.Rotulo) != nil ||
		!hayDialogo(w.Canvas(), rd.d.Titulo) {
		t.Errorf("no vuelve como estaba: %+v", rd.r.B)
	}
}

func TestAbrirOtroRedactorGuardaElMinimizado(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{ID: "b1", Para: "ana@example.org", Asunto: "Informe", Cuerpo: "A medias"})
	rd := b.redaccion
	b.minimizar(rd)
	// Reabrir ese mismo borrador es volver a él, no leer el del servidor.
	b.abrirBorrador(Mensaje{ID: "b1"})
	if b.redaccion != rd || rd.minimizada {
		t.Fatal("abrir el borrador minimizado no lo restaura")
	}
	b.minimizar(rd)
	b.Redactar()
	if b.redaccion == rd || s.pidio("SaveDraft") != 1 || !strings.Contains(s.guardado, "A medias") {
		t.Errorf("el minimizado se pierde: %v", s.llamadas)
	}
	if ofrece(w, b.P.T.T("compose.restore", map[string]any{"subject": "Informe"})) != nil {
		t.Error("queda la pestaña del que ya se cerró")
	}
}

// Con la bóveda, si el minimizado no se puede guardar vuelve delante con su aviso.
func TestElMinimizadoQueNoSeGuardaVuelveDelante(t *testing.T) {
	probe := &draftRevisionUIProbe{lose: 1}
	b, _, _ := buzonConVentana(t, &privateDraftService{servicioFalso: servicioConTodas(), port: probe}, fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Asunto: "Informe", Cuerpo: "A medias"})
	rd := b.redaccion
	b.minimizar(rd)
	b.Redactar()
	if b.redaccion != rd || rd.minimizada {
		t.Fatal("no vuelve delante")
	}
	if _, titulo := ultimoAviso(b); titulo != b.P.T.T("compose.draftFailed", nil) {
		t.Errorf("aviso %q", titulo)
	}
}

// ---- Reglas ----

func TestEditarUnaReglaConservaLoSuyoYPuedeRepetirse(t *testing.T) {
	base := servicioConTodas()
	base.reglas = []api.MailFilter{{ID: "r1", PrivateRevision: "v1", Name: "Boletines", Enabled: false, Priority: 7, MatchFrom: "newsletter@", MoveTo: "pr"}}
	s, _ := enBoveda(base)
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 900))
	g := b.verReglas(nil)
	ofrece(w, b.P.T.T("rules.editRule", map[string]any{"rule": "Boletines"})).Tapped(nil)
	if !hayDialogo(w.Canvas(), b.P.T.T("rules.editTitle", nil)) || g.de.Texto() != "newsletter@" || !g.otra {
		t.Fatalf("el asistente no abre con lo que la regla dice: %+v otra=%v", g.borrador, g.otra)
	}
	g.asunto.PonerTexto("oferta")
	g.irA(2)
	if ofrece(w, b.P.T.T("rules.create", nil)) != nil {
		t.Error("al editar, el botón dice «Crear regla»")
	}
	ofrece(w, b.P.T.T("rules.saveChanges", nil)).Tapped(nil)
	want := api.MailFilter{ID: "r1", PrivateRevision: "v1+", Name: "Boletines", Priority: 7, MatchFrom: "newsletter@", MatchSubject: "oferta", MoveTo: "pr"}
	if len(base.reglas) != 1 || base.reglas[0] != want || base.pidio("CreateFilter") != 0 {
		t.Fatalf("queda %+v", base.reglas)
	}
	// Dos cambios seguidos: el segundo sale con la revisión que dejó el primero.
	g.alternar(g.lista[0])
	g.alternar(g.lista[0])
	if r := base.reglas[0]; r.Enabled || r.PrivateRevision != "v1+++" {
		t.Errorf("el segundo cambio se rechaza: %+v", r)
	}
	// Tras editar, «Crear regla» empieza de cero.
	g.empezar(BorradorRegla{})
	if g.editando != nil || g.de.Texto() != "" {
		t.Error("la regla nueva arrastra la editada")
	}
}

func TestAplicarUnaReglaPreguntaYCuentaLoHecho(t *testing.T) {
	base := servicioConTodas()
	base.reglas = []api.MailFilter{{ID: "r1", Name: "Boletines", Enabled: true, MatchFrom: "a@", MoveTo: "ar"}}
	sinBoveda, w0, _ := buzonConVentana(t, base, fyne.NewSize(1280, 900))
	aplicar := map[string]any{"rule": "Boletines"}
	sinBoveda.verReglas(nil)
	if ofrece(w0, sinBoveda.P.T.T("rules.applyRule", aplicar)) != nil {
		t.Error("sin la bóveda se ofrece algo que no existe")
	}
	s, _ := enBoveda(base)
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 900))
	b.verReglas(nil)
	pulsar := func() { ofrece(w, b.P.T.T("rules.applyRule", aplicar)).Tapped(nil) }
	pulsar()
	if base.pidio("ApplyFilter") != 0 || !hayDialogo(w.Canvas(), b.P.T.T("rules.applyTitle", nil)) {
		t.Fatal("mueve correo sin preguntar")
	}
	tapPrivateConsent(t, b, w, "common.cancel")
	if base.pidio("ApplyFilter") != 0 {
		t.Fatal("cancelar aplica")
	}
	s.errAplicada = errors.New("se cortó")
	pulsar()
	tapPrivateConsent(t, b, w, "rules.apply")
	if _, titulo := ultimoAviso(b); titulo != b.P.T.T("rules.applyFailed", nil) || !hayDialogo(w.Canvas(), b.P.T.T("rules.applyTitle", nil)) {
		t.Fatalf("el fallo no se dice o no deja repetir: %q", titulo)
	}
	s.errAplicada, s.aplicada = nil, api.MailFilterApplied{Matched: 4, Changed: 3, Skipped: 1}
	tapPrivateConsent(t, b, w, "rules.apply")
	titulo, detalle := avisoFinal(b)
	if titulo != b.P.T.T("rules.applied", map[string]any{"count": 3}) || detalle != b.P.T.T("rules.appliedSkipped", map[string]any{"count": 1}) {
		t.Errorf("aviso %q / %q", titulo, detalle)
	}
}
