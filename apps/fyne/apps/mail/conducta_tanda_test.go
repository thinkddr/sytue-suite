// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Lo que hacen las funciones de la tanda en la lista, el lector y el lateral. Lo del redactor,
// los programados y las reglas está en redactor_tanda_test.go.

// ventanaConTodas es el buzón en su ventana, con los ajustes del dispositivo en memoria.
func ventanaConTodas(t *testing.T, s Servicio) (*Buzon, fyne.Window, *[]func()) {
	t.Helper()
	b, w, pendientes := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.Preferencias = almacenAjustesFalso{}
	return b, w, pendientes
}

// avisoDe es el último aviso con ese título.
func avisoDe(t *testing.T, b *Buzon, titulo string) *ui.Aviso {
	t.Helper()
	todos := append(slices.Clone(b.P.Avisos.Avisos()), b.P.Avisos.EnCola()...)
	titulos := make([]string, 0, len(todos))
	for i := len(todos) - 1; i >= 0; i-- {
		if todos[i].Titulo == titulo {
			return todos[i]
		}
		titulos = append(titulos, todos[i].Titulo)
	}
	t.Fatalf("no se ha avisado de %q; hay %q", titulo, titulos)
	return nil
}

func deshacer(t *testing.T, b *Buzon, titulo string) {
	t.Helper()
	a := avisoDe(t, b, titulo)
	if a.RotuloAccion != b.P.T.T("compose.undo", nil) || a.AlPulsarAccion == nil {
		t.Fatalf("%q no ofrece «Deshacer»", titulo)
	}
	b.P.Avisos.Descartar(a)
	a.AlPulsarAccion()
}

// confirmar pulsa ese botón en el diálogo que está encima.
func confirmar(t *testing.T, b *Buzon, clave string) {
	t.Helper()
	c, texto := b.P.Lienzo(), b.P.T.T(clave, nil)
	if c == nil || c.Overlays().Top() == nil {
		t.Fatalf("no hay ninguna pregunta donde pulsar %q", texto)
	}
	var pulsado bool
	recorrer(c.Overlays().Top(), func(o fyne.CanvasObject) {
		if x, es := o.(*ui.Boton); es && x.Texto == texto && !pulsado {
			pulsado = true
			x.AlPulsar()
		}
	})
	if !pulsado {
		t.Fatalf("la pregunta no tiene %q", texto)
	}
}

func hiloDe(t *testing.T, b *Buzon, hilo string) Conversacion {
	t.Helper()
	i := slices.IndexFunc(b.P.Bandeja.Conversaciones, func(c Conversacion) bool { return c.HiloID == hilo })
	if i < 0 {
		t.Fatalf("no está %q en %v", hilo, hilos(b.P.Bandeja.Conversaciones))
	}
	return b.P.Bandeja.Conversaciones[i]
}

func marcarTodas(b *Buzon) { b.elegirPorEstado(func(Conversacion) bool { return true }) }

// ---- La selección (F01, F19, M15 a M19) ----

func TestMoverLaSeleccion(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	marcarTodas(b)
	lote := b.P.Bandeja.Lote
	i := slices.IndexFunc(lote.Destinos(), func(c Carpeta) bool { return c.ID == "pr" })
	if i < 0 {
		t.Fatalf("«Mover la selección a…» no ofrece Proyectos: %+v", lote.Destinos())
	}
	lote.Mover(lote.Destinos()[i])
	if !slices.Contains(s.llamadas, "MoveMany(pr,m1,m3,m2,m4)") || b.P.Bandeja.CuantasMarcadas() != 0 || len(b.P.Bandeja.Conversaciones) != 0 {
		t.Errorf("mover lo marcado: %v, quedan %d marcadas y %d a la vista", s.llamadas, b.P.Bandeja.CuantasMarcadas(), len(b.P.Bandeja.Conversaciones))
	}
	deshacer(t, b, b.P.T.T("triage.moved", map[string]any{"folder": "Proyectos"}))
	if cuantas(s, "MoveMany(in,") != 1 {
		t.Errorf("«Deshacer» no los devuelve: %v", s.llamadas)
	}
}

func TestSeleccionarPorEstado(t *testing.T) {
	b, _, _ := ventanaConTodas(t, servicioConTodas())
	lote := b.P.Bandeja.Lote
	sinLeer := func(c Conversacion) bool { return c.SinLeer }
	if !lote.Hay(sinLeer) || lote.Hay(func(c Conversacion) bool { return c.Destacada }) {
		t.Error("lo que no tiene ninguna conversación tiene que salir inerte")
	}
	marcarTodas(b)
	lote.Elegir(sinLeer)
	if got := hilos(b.seleccionadas()); !slices.Equal(got, []string{"h1"}) {
		t.Errorf("«No leídas» marca %v; sustituye lo que hubiera marcado", got)
	}
}

func TestDestacarYLeerEnLoteSeDeshacen(t *testing.T) {
	s := servicioConTodas()
	s.paginas[""][1].Keywords = append(s.paginas[""][1].Keywords, api.MailFlagFlagged)
	b, _, _ := ventanaConTodas(t, s)

	marcarTodas(b)
	b.P.Bandeja.Lote.Destacar()
	if !hiloDe(t, b, "h1").Destacada || !hiloDe(t, b, "h2").Destacada {
		t.Fatal("destacar en lote no destaca las que faltaban")
	}
	s.llamadas = nil
	deshacer(t, b, b.P.T.T("batch.done", nil))
	// h2 ya estaba destacada: deshacer no se la quita.
	if hiloDe(t, b, "h1").Destacada || !hiloDe(t, b, "h2").Destacada || s.pidio("SetFlagMany") != 1 {
		t.Errorf("deshacer tiene que devolver cada una a como estaba: h1 %v, h2 %v, %v",
			hiloDe(t, b, "h1").Destacada, hiloDe(t, b, "h2").Destacada, s.llamadas)
	}
	avisoDe(t, b, b.P.T.T("triage.reverted", nil))

	marcarTodas(b)
	b.P.Bandeja.Lote.Leer()
	if hiloDe(t, b, "h1").SinLeer {
		t.Fatal("marcar leídas en lote no la marca")
	}
	deshacer(t, b, b.P.T.T("batch.done", nil))
	if !hiloDe(t, b, "h1").SinLeer || hiloDe(t, b, "h2").SinLeer {
		t.Error("deshacer tenía que dejar sin leer solo la que lo estaba")
	}
}

func TestLaEtiquetaDelLoteSePoneYSeQuita(t *testing.T) {
	s := servicioConTodas()
	s.paginas[""][1].Keywords = append(s.paginas[""][1].Keywords, "e1")
	b, _, _ := ventanaConTodas(t, s)
	marcarTodas(b)
	if todas, algunas := b.P.Bandeja.Lote.EstadoDeEtiqueta("e1"); todas || !algunas {
		t.Errorf("la llevan algunas y dice todas=%v algunas=%v", todas, algunas)
	}
	b.P.Bandeja.Lote.Etiquetar("e1")
	marcarTodas(b)
	if todas, _ := b.P.Bandeja.Lote.EstadoDeEtiqueta("e1"); !todas {
		t.Fatal("con algunas, pulsarla la pone en el resto")
	}
	b.P.Bandeja.Lote.Etiquetar("e1")
	if len(EtiquetasDe(hiloDe(t, b, "h2"), b.P.Bandeja.Etiquetas)) != 0 {
		t.Error("con todas, pulsarla la quita")
	}
}

// Dentro de la vista de la etiqueta, quitarla saca la conversación; deshacer la devuelve a su
// sitio, no al principio.
func TestQuitarUnaEtiquetaSeDeshaceEnSuSitio(t *testing.T) {
	s := servicioConTodas()
	for i, id := range []string{"a", "b", "c"} {
		m := sobre(id, "h"+id, "in", "Obra "+id, true, time.Duration(i)*time.Hour)
		m.Keywords = append(m.Keywords, "e1")
		s.porEtiqueta = append(s.porEtiqueta, m)
	}
	b, _, _ := ventanaConTodas(t, s)
	b.ElegirEtiqueta(Etiqueta{ID: "e1", Nombre: "Obra"})
	b.P.Acciones.Etiquetar(hiloDe(t, b, "hb"), "e1", false)
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Equal(got, []string{"ha", "hc"}) {
		t.Fatalf("tras quitarla quedan %v", got)
	}
	deshacer(t, b, b.P.T.T("triage.labelRemoved", map[string]any{"label": "Obra"}))
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Equal(got, []string{"ha", "hb", "hc"}) {
		t.Errorf("al deshacer queda %v", got)
	}
}

func TestDescargarLaSeleccionEnUnZip(t *testing.T) {
	s := servicioConTodas()
	s.hilo = nil
	for _, id := range []string{"m2", "m3", "m4"} {
		s.crudo[id] = "Subject: Calendario\r\n\r\n" + id + "\r\n"
	}
	antes := Guardar
	t.Cleanup(func() { Guardar = antes })
	var nombre string
	var datos []byte
	Guardar = func(n string, r io.Reader) error {
		nombre = n
		var err error
		datos, err = io.ReadAll(r)
		return err
	}
	b, _, _ := ventanaConTodas(t, s)
	b.P.Bandeja.Ahora = reloj()
	marcarTodas(b)
	b.P.Bandeja.Lote.Descargar()
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatalf("no es un ZIP (%q): %v", nombre, err)
	}
	vistos := map[string]bool{}
	for _, f := range z.File {
		vistos[f.Name] = true
	}
	if len(vistos) != 4 || !strings.HasSuffix(nombre, ".zip") || b.bajada != nil {
		t.Errorf("%q lleva %v, y son cuatro mensajes con nombres distintos", nombre, vistos)
	}

	// Uno que no se puede leer: o van todos o no va ninguno.
	datos, nombre = nil, ""
	delete(s.crudo, "m3")
	marcarTodas(b)
	b.P.Bandeja.Lote.Descargar()
	if nombre != "" {
		t.Error("ha bajado un ZIP al que le falta un mensaje")
	}
	avisoDe(t, b, b.P.T.T("reader.downloadFailed", nil))
}

// ---- Al abrir (F02, F11, F20, M20, M29, M30, M33) ----

func TestCuandoSeMarcaComoLeido(t *testing.T) {
	for _, c := range []struct {
		modo         string
		antes, luego int
	}{{LeidoAlAbrir, 1, 1}, {LeidoEspera, 0, 1}, {LeidoAMano, 0, 0}} {
		s := servicioConTodas()
		b, _, pendientes := ventanaConTodas(t, s)
		b.guardarAqui(ClaveMarcarLeido, c.modo)
		*pendientes = nil
		b.Abrir(hiloDe(t, b, "h1"))
		if got := s.pidio("SetFlagMany"); got != c.antes {
			t.Errorf("%q: al abrir marca %d veces, y tenían que ser %d", c.modo, got, c.antes)
		}
		for _, f := range slices.Clone(*pendientes) {
			f()
		}
		if got := s.pidio("SetFlagMany"); got != c.luego {
			t.Errorf("%q: pasados los segundos marca %d veces, y tenían que ser %d", c.modo, got, c.luego)
		}
	}
}

// Cambiar de conversación antes de los tres segundos deja la primera sin leer.
func TestElRelojDeLeidoSeAnula(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	b.guardarAqui(ClaveMarcarLeido, LeidoEspera)
	var vivos []*func()
	b.Esperar = func(_ time.Duration, f func()) func() {
		p := &f
		vivos = append(vivos, p)
		return func() { *p = nil }
	}
	b.Abrir(hiloDe(t, b, "h1"))
	b.Abrir(hiloDe(t, b, "h2"))
	for _, f := range vivos {
		if *f != nil {
			(*f)()
		}
	}
	if s.pidio("SetFlagMany") != 0 {
		t.Errorf("se ha marcado una conversación que ya no se miraba: %v", s.marcados)
	}
}

func TestLaPrimeraVezQueEscribe(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	s.buscados = []api.MailMessage{s.paginas[""][0]} // solo el de esta misma conversación
	s.hilo = s.paginas[""][:1]
	b.Abrir(hiloDe(t, b, "h1"))
	m := b.P.Lector.Conversacion.Mensajes[0]
	if !b.P.Lector.PrimeraVez(m) {
		t.Error("nadie más de esa dirección: es la primera vez")
	}
	b.Abrir(hiloDe(t, b, "h2"))
	b.Abrir(hiloDe(t, b, "h1"))
	if n := cuantas(s, "Search(from:"+m.De[0].Correo); n != 1 {
		t.Errorf("se ha preguntado %d veces por la misma dirección", n)
	}

	// Con otro mensaje suyo ya no lo es, y si la búsqueda falla no se dice nada.
	s2 := servicioConTodas()
	b2, _, _ := ventanaConTodas(t, s2)
	otro := sobre("m1", "h7", "ar", "De antes", true, 90*24*time.Hour)
	s2.buscados, s2.hilo = []api.MailMessage{otro}, s2.paginas[""][:1]
	b2.Abrir(hiloDe(t, b2, "h1"))
	if b2.P.Lector.PrimeraVez(b2.P.Lector.Conversacion.Mensajes[0]) {
		t.Error("ya había escrito y dice que es la primera vez")
	}
	s3 := servicioConTodas()
	s3.errBuscar, s3.hilo = &api.Error{Status: http.StatusBadGateway}, s3.paginas[""][:1]
	b3, _, _ := ventanaConTodas(t, s3)
	b3.Abrir(hiloDe(t, b3, "h1"))
	if s3.pidio("Search") == 0 || b3.P.Lector.PrimeraVez(b3.P.Lector.Conversacion.Mensajes[0]) {
		t.Error("sin saberlo, no se dice")
	}
}

func TestElCuerpoQueFallaSePuedeReleer(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := ventanaConTodas(t, s)
	b.Abrir(hiloDe(t, b, "h2")) // m2 no tiene original: 404
	reintentar := ofrece(w, b.P.T.T("common.retry", nil))
	if reintentar == nil {
		t.Fatal("el mensaje que no carga no ofrece «Reintentar»")
	}
	s.crudo["m2"] = "Subject: Encuesta\r\n\r\nAhora sí.\r\n"
	reintentar.AlPulsar()
	if c, ya := b.P.Lector.Cuerpo("m2"); !ya || !strings.Contains(c.Texto, "Ahora sí.") {
		t.Errorf("tras reintentar el cuerpo es %+v", c)
	}
	if ofrece(w, b.P.T.T("common.retry", nil)) != nil {
		t.Error("ya cargado, sigue ofreciendo reintentar")
	}
}

// hiloLargo abre una conversación de `n` mensajes; los `nuevos` últimos, sin leer.
func conversacionLarga(t *testing.T, n, nuevos int) (*Buzon, *servicioFalso, fyne.Window) {
	t.Helper()
	s := servicioConTodas()
	for i := range n {
		id := "x" + strconvInt(i)
		s.hilo = append(s.hilo, sobre(id, "h1", "in", "Calendario", i < n-nuevos, time.Duration(n-i)*time.Hour))
		s.crudo[id] = "Subject: Calendario\r\n\r\nMensaje " + strconvInt(i) + ", con obra.\r\n"
	}
	b, w, _ := ventanaConTodas(t, s)
	b.Abrir(hiloDe(t, b, "h1"))
	return b, s, w
}

func TestElHiloLargoEscondeLosDeEnMedio(t *testing.T) {
	b, _, w := conversacionLarga(t, 9, 1)
	rotulo := b.P.T.T("reader.showHidden", map[string]any{"count": 6})
	boton := ofrece(w, rotulo)
	if boton == nil {
		t.Fatalf("no se ofrece %q", rotulo)
	}
	r := b.P.Lector.r
	if len(r.ocultos) != 6 || r.ocultos["x0"] || r.ocultos["x7"] || r.ocultos["x8"] {
		t.Errorf("esconde %v; el primero y los dos últimos se ven siempre", r.ocultos)
	}
	boton.AlPulsar()
	if len(b.P.Lector.r.ocultos) != 0 || ofrece(w, rotulo) != nil {
		t.Error("pulsarlo no los enseña")
	}
}

func TestIrAUnMensajeEscondidoLoEnsena(t *testing.T) {
	b, _, _ := conversacionLarga(t, 9, 1)
	if !b.P.Lector.IrAlMensaje("x3") || b.P.Lector.r.ocultos["x3"] {
		t.Error("ir a un mensaje plegado tiene que enseñarlo")
	}
	if b.P.Lector.IrAlMensaje("no-esta") {
		t.Error("dice haber ido a un mensaje que no está")
	}
}

// ---- Dentro de una conversación (F04, F07, F08, F09, F11) ----

func TestBuscarEnLaConversacion(t *testing.T) {
	b, _, _ := conversacionLarga(t, 7, 0)
	b.P.Lector.Refresh()
	if !b.Atajo(nil, 'F') && !b.P.Lector.AbrirBusqueda() {
		t.Fatal("no se abre")
	}
	x := b.P.Lector
	x.buscarEnHilo("OBRA")
	if n := len(x.busca.hallados); n != 7 || x.busca.hallados["x3"].total != 1 {
		t.Fatalf("se han mirado %d mensajes y x3 tiene %d", n, x.busca.hallados["x3"].total)
	}
	if len(x.r.ocultos) != 0 {
		t.Error("lo encontrado en un mensaje plegado sigue escondido")
	}
	x.pasarA(1)
	primero := x.busca.en
	x.pasarA(1)
	if x.busca.en == primero || x.busca.en == "" {
		t.Error("«siguiente» no avanza")
	}
	for range 6 {
		x.pasarA(1)
	}
	if x.busca.en != primero {
		t.Errorf("tras los siete tenía que dar la vuelta a %q y está en %q", primero, x.busca.en)
	}
	x.cerrarBusqueda()
	if x.busca.abierta || x.halladoEn("x3") != nil {
		t.Error("al cerrar quedan los trozos a la vista")
	}
}

func TestCopiarLaConversacion(t *testing.T) {
	b, _, _ := conversacionLarga(t, 3, 0)
	b.copiarConversacion()
	texto := fyne.CurrentApp().Clipboard().Content()
	uno, tres := strings.Index(texto, "Mensaje 0"), strings.Index(texto, "Mensaje 2")
	if !strings.HasPrefix(texto, "Calendario") || uno < 0 || tres < uno {
		t.Errorf("se ha copiado:\n%s", texto)
	}
	avisoDe(t, b, b.P.T.T("ui.copy.copied", nil))
}

func TestLosAdjuntosDeTodaLaConversacion(t *testing.T) {
	s := servicioConTodas()
	for i, id := range []string{"x0", "x1"} {
		m := sobre(id, "h1", "in", "Calendario", true, time.Duration(2-i)*time.Hour)
		m.HasAttachment = true
		s.hilo = append(s.hilo, m)
		s.crudo[id] = correoConAdjunto("plano" + strconvInt(i) + ".txt")
	}
	b, w, _ := ventanaConTodas(t, s)
	b.Abrir(hiloDe(t, b, "h1"))
	b.verAdjuntosDelHilo()
	for _, n := range []string{"plano0.txt", "plano1.txt"} {
		if !hayTexto(w.Canvas(), n) {
			t.Errorf("no sale %q", n)
		}
	}
	haySubtexto := func(c fyne.Canvas, sub string) bool {
		var mirar func(fyne.CanvasObject) bool
		mirar = func(o fyne.CanvasObject) bool {
			if x, ok := o.(*canvas.Text); ok && strings.Contains(x.Text, sub) {
				return true
			}
			return slices.ContainsFunc(hijos(o), mirar)
		}
		return slices.ContainsFunc(c.Overlays().List(), mirar)
	}
	// La API entrega instantes en UTC y Mail los muestra en la zona del dispositivo.
	for _, m := range s.hilo {
		if fecha := FechaLarga(b.P.Locale, m.ReceivedAt.Local()); !haySubtexto(w.Canvas(), fecha) {
			t.Errorf("la fila del mensaje %s no muestra la fecha local completa (%q)", m.ID, fecha)
		}
	}
	if bt := ofrece(w, b.P.T.T("reader.downloadAll", nil)); bt == nil || bt.Inerte {
		t.Error("con dos adjuntos no ofrece bajarlos todos activos")
	}
	// Pulsar «Ver» en el más reciente (plano1.txt) abre la vista previa recorriendo TODOS los
	// adjuntos del hilo («1 / 2» → «2 / 2» plano0.txt).
	ver := ofrece(w, b.P.T.T("reader.previewNamed", map[string]any{"name": "plano1.txt"}))
	if ver == nil {
		t.Fatal("no ofrece «Ver» en el diálogo de adjuntos del hilo")
	}
	ver.AlPulsar()
	if !hayTexto(w.Canvas(), "1 / 2") {
		t.Error("la vista previa desde «Todos los adjuntos» no recorre los adjuntos de todo el hilo")
	}
	sig := ofrece(w, b.P.T.T("reader.previewNext", nil))
	if sig == nil || sig.Inerte {
		t.Fatal("sin botón «siguiente» en vista previa transversal")
	}
	sig.AlPulsar()
	if !hayTexto(w.Canvas(), "2 / 2") || !hayTexto(w.Canvas(), "plano0.txt") {
		t.Error("«siguiente» no pasó al adjunto del otro mensaje")
	}
	// Con un solo adjunto en todo el hilo, «Descargar todo» queda desactivado.
	sUno := servicioConTodas()
	m0 := sobre("u0", "h1", "in", "AsuntoHilo", true, time.Hour)
	m0.HasAttachment = true
	sUno.hilo = []api.MailMessage{m0}
	sUno.crudo["u0"] = correoConAdjunto("unico.txt")
	b1, w1, _ := ventanaConTodas(t, sUno)
	b1.Abrir(hiloDe(t, b1, "h1"))
	b1.verAdjuntosDelHilo()
	if bt := ofrece(w1, b1.P.T.T("reader.downloadAll", nil)); bt == nil || !bt.Inerte {
		t.Errorf("con un solo adjunto «Descargar todo» debe quedar inerte: %+v", bt)
	}
}

func correoConAdjunto(nombre string) string {
	return "Subject: Calendario\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=\"z\"\r\n\r\n" +
		"--z\r\nContent-Type: text/plain\r\n\r\nVa.\r\n--z\r\nContent-Type: text/plain\r\n" +
		"Content-Disposition: attachment; filename=\"" + nombre + "\"\r\n\r\ncontenido\r\n--z--\r\n"
}

func TestElTamanoDelTextoSeGuarda(t *testing.T) {
	b, _, _ := conversacionLarga(t, 2, 0)
	b.P.Lector.AlTamano(130)
	if b.P.Lector.Tamano != 130 || b.tamanoTexto() != 130 {
		t.Errorf("a la vista %d, guardado %d", b.P.Lector.Tamano, b.tamanoTexto())
	}
	b.Abrir(hiloDe(t, b, "h2"))
	if b.P.Lector.Tamano != 130 {
		t.Errorf("la siguiente conversación se abre al %d %%", b.P.Lector.Tamano)
	}
}

// ---- Remitentes (F03, F15) ----

func TestLimpiarLoDeUnRemitente(t *testing.T) {
	s := servicioConTodas()
	quien := "m1@example.org"
	for i := range 3 {
		m := sobre("v"+strconvInt(i), "hv"+strconvInt(i), "in", "Boletín", true, time.Duration(i)*time.Hour)
		m.From = quien
		s.buscados = append(s.buscados, m)
	}
	otro := sobre("ajeno", "hv0", "in", "Boletín", true, 0) // en el mismo hilo, de otra persona
	enviado := sobre("arch", "hx", "ar", "Boletín", true, 0)
	enviado.From = quien
	s.buscados = append(s.buscados, otro, enviado)
	b, w, _ := ventanaConTodas(t, s)
	b.limpiarRemitente(Direccion{Correo: quien})
	boton := ofrece(w, b.P.T.T("action.trash", nil))
	if boton == nil || boton.Inerte || s.pidio("MoveMany") != 0 {
		t.Fatalf("no espera a que se elija: %v", s.llamadas)
	}
	boton.AlPulsar()
	// «Conservar el más reciente» viene puesto: se queda v0.
	if !slices.Contains(s.llamadas, "MoveMany(tr,v1,v2)") {
		t.Errorf("limpiar ha pedido %v", s.llamadas)
	}
	deshacer(t, b, b.P.T.T("triage.moved", map[string]any{"folder": "Papelera"}))
	if !slices.Contains(s.llamadas, "MoveMany(in,v1,v2)") {
		t.Errorf("deshacer no los devuelve: %v", s.llamadas)
	}
}

func TestLosRemitentesImportantes(t *testing.T) {
	b, _, _ := ventanaConTodas(t, servicioConTodas())
	if b.P.Bandeja.ConImportantes {
		t.Error("sin ninguno, el filtro no sale")
	}
	b.marcarImportante("M2@Example.org", true)
	if !b.P.Bandeja.ConImportantes || !b.esImportante("m2@example.org") {
		t.Fatal("no se ha guardado")
	}
	b.ElegirFiltro(FiltroImportantes)
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Equal(got, []string{"h2"}) {
		t.Errorf("«Importantes» enseña %v", got)
	}
	b.marcarImportante("m2@example.org", false)
	if b.P.Bandeja.Filtro != FiltroTodas || len(b.P.Bandeja.Conversaciones) != 3 {
		t.Error("al quitar el último, el filtro que ya no sale sigue puesto")
	}
}

// En un buzón que solo se lee no se limpia ni se marca a nadie.
func TestEnSoloLecturaNoSeOfreceLimpiar(t *testing.T) {
	b, _, _ := conversacionLarga(t, 2, 0)
	x := b.P.Lector
	conAcciones, soloLeer := x.menuMas().Elementos, x.elementosDeLectura()
	tiene := func(objs []fyne.CanvasObject, clave string) bool {
		return slices.ContainsFunc(objs, func(o fyne.CanvasObject) bool {
			e, es := o.(*ui.ElementoMenu)
			return es && e.Texto == b.P.T.T(clave, nil)
		})
	}
	if !tiene(conAcciones, "cleanup.action") || !tiene(conAcciones, "vip.add") {
		t.Error("en el buzón propio faltan «Limpiar» o «importante»")
	}
	if tiene(soloLeer, "cleanup.action") || tiene(soloLeer, "vip.add") {
		t.Error("en solo lectura se ofrecen")
	}
	if !tiene(soloLeer, "find.action") || !tiene(soloLeer, "reader.copyConversation") {
		t.Error("en solo lectura faltan buscar y copiar, que no tocan nada")
	}
}

// ---- Recordármelo (F16) ----

func TestElRecordatorioSaleEnRecibidosSuDia(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	ahora := time.Now()
	b.P.Reloj(func() time.Time { return ahora })
	b.Abrir(hiloDe(t, b, "h2"))
	s.hilo = []api.MailMessage{sobre("m2", "h2", "in", "Encuesta", true, 0)}
	b.P.Lector.AlRecordar(ahora.Add(48 * time.Hour))
	if s.pidio("MoveMany") != 0 || len(b.recordatorios()) != 1 || b.P.Lector.RecordarEl.IsZero() {
		t.Fatalf("recordar no mueve nada y se queda en el dispositivo: %v, %v", b.recordatorios(), s.llamadas)
	}
	b.leerRecordatorios()
	if len(b.P.Bandeja.Recordatorios) != 0 {
		t.Error("sale antes de su día")
	}
	// Su día.
	b.guardarAqui(ClaveRecordatorios, []Recordatorio{{Hilo: "h2", Cuando: ahora.Add(-time.Hour).UTC().Format(isoConMilesimas)}})
	b.leerRecordatorios()
	if len(b.P.Bandeja.Recordatorios) != 1 || b.P.Bandeja.Recordatorios[0].Asunto != "Encuesta" {
		t.Fatalf("su día no sale: %+v", b.P.Bandeja.Recordatorios)
	}
	b.P.Bandeja.AlQuitarRecordatorio("h2")
	if len(b.recordatorios()) != 0 {
		t.Fatal("el aspa no lo quita")
	}
	deshacer(t, b, b.P.T.T("remind.removed", nil))
	if len(b.recordatorios()) != 1 {
		t.Error("deshacer no lo devuelve")
	}
	if FechaDePosponerValida(ahora.Add(-time.Hour), ahora) {
		t.Error("una fecha pasada no vale")
	}
}

// ---- El lateral (F05, F17, F18, M05, M06, M08) ----

func TestLasBusquedasGuardadasTienenNombre(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := ventanaConTodas(t, s)
	b.cambiarBusquedas(Busquedas{Guardadas: []string{"from:ana"}})
	avisoDe(t, b, b.P.T.T("savedSearch.saved", nil))
	b.cambiarBusquedas(Busquedas{Guardadas: []string{"is:unread", "from:ana"}})
	b.guardarNombres(map[string]string{"from:ana": "Lo de Ana", "ya-no-esta": "Fuera"})
	igual(t, "en el lateral", b.P.Menu.Busquedas, []BusquedaConNombre{{"is:unread", "is:unread"}, {"from:ana", "Lo de Ana"}})
	if n := b.nombresDeBusqueda(); len(n) != 1 {
		t.Errorf("se guarda el nombre de una que ya no está: %v", n)
	}
	b.quitarBusqueda("from:ana")
	if len(b.P.Menu.Busquedas) != 1 {
		t.Fatal("no se quita")
	}
	deshacer(t, b, b.P.T.T("savedSearch.removed", nil))
	igual(t, "deshecho", b.P.Menu.Busquedas, []BusquedaConNombre{{"is:unread", "is:unread"}, {"from:ana", "Lo de Ana"}})
	b.buscarGuardada("from:ana")
	if b.consulta != "from:ana" && b.P.Bandeja.Consulta != "from:ana" {
		t.Errorf("pulsarla no busca: %q", b.P.Bandeja.Consulta)
	}
}

// TestLaBusquedaGuardadaQueSeVeVaMarcada: `active={activa === q}`, y al salir de ella, no.
// VISTO EN ROJO: ninguna se marcaba nunca.
func TestLaBusquedaGuardadaQueSeVeVaMarcada(t *testing.T) {
	b, w, _ := ventanaConTodas(t, servicioConTodas())
	b.guardarBusquedas(Busquedas{Guardadas: []string{"is:unread", "from:ana"}})
	marcadas := func() (out []string) {
		recorrer(b.P.armazon.Menu, func(o fyne.CanvasObject) {
			if s, es := o.(*ui.SeccionLateral); es && s.Titulo == b.P.T.T("list.savedSearches", nil) {
				for _, f := range s.Filas {
					if x := f.(*ui.FilaLateral); x.Activa {
						out = append(out, x.Rotulo)
					}
				}
			}
		})
		return out
	}
	b.buscarYa("from:ana")
	igual(t, "buscándola", marcadas(), []string{"from:ana"})
	b.Buscar("")
	igual(t, "al dejarla", marcadas(), []string(nil))

	b.renombrarBusqueda("from:ana")
	c := ofrece(w, b.P.T.T("common.cancel", nil))
	if c == nil || c.Variante != ui.Fantasma {
		t.Fatal("el diálogo del nombre no lleva «Cancelar»")
	}
	c.AlPulsar()
	if hayDialogo(w.Canvas(), b.P.T.T("savedSearch.rename", nil)) {
		t.Error("«Cancelar» no lo cierra")
	}
}

func TestIrA(t *testing.T) {
	b, w, _ := ventanaConTodas(t, servicioConTodas())
	b.guardarBusquedas(Busquedas{Guardadas: []string{"from:ana"}})
	x := b.verIrA()
	if len(x.visibles) != len(b.P.Menu.Carpetas)+len(b.P.Menu.Etiquetas)+1 {
		t.Fatalf("sin escribir salen %d destinos", len(x.visibles))
	}
	x.campo.PonerTexto("proye")
	x.filtrar()
	if len(x.visibles) != 1 || !x.tecla(&fyne.KeyEvent{Name: fyne.KeyReturn}) {
		t.Fatalf("«proye» deja %d", len(x.visibles))
	}
	if b.carpetaID != "pr" || hayDialogo(w.Canvas(), b.P.T.T("goTo.title", nil)) {
		t.Errorf("Intro no lleva a Proyectos y cierra: %q", b.carpetaID)
	}
	x = b.verIrA()
	x.tecla(&fyne.KeyEvent{Name: fyne.KeyUp})
	if x.elegido != len(x.visibles)-1 {
		t.Error("arriba desde la primera va a la última")
	}
	x.campo.PonerTexto("zzz")
	x.filtrar()
	x.tecla(&fyne.KeyEvent{Name: fyne.KeyDown})
	x.tecla(&fyne.KeyEvent{Name: fyne.KeyReturn}) // sin ninguna, no hace nada
}

func TestLoQueMasOcupa(t *testing.T) {
	s := servicioConTodas()
	for i, peso := range []int64{10, 900, 0, 900, 50} {
		m := sobre("g"+strconvInt(i), "hg"+strconvInt(i), "in", "Con peso "+strconvInt(i), true, time.Duration(10-i)*time.Hour)
		m.Size = peso
		s.buscados = append(s.buscados, m)
	}
	b, w, _ := ventanaConTodas(t, s)
	o := b.verLoQueOcupa()
	mayores := losQueMasOcupan(o.vistos)
	ids := make([]string, 0, len(mayores))
	for _, m := range mayores {
		ids = append(ids, m.ID)
	}
	if !slices.Equal(ids, []string{"g3", "g1", "g4", "g0"}) || !o.completo {
		t.Errorf("ordena %v", ids)
	}
	tirar := ofrece(w, b.P.T.T("action.trash", nil)+": Con peso 3")
	if tirar == nil {
		t.Fatal("no se puede llevar a la papelera")
	}
	tirar.AlPulsar()
	if !slices.Contains(s.llamadas, "MoveMany(tr,g3)") || !o.tirados["g3"] {
		t.Errorf("tirar pide %v", s.llamadas)
	}
	deshacer(t, b, b.P.T.T("triage.moved", map[string]any{"folder": "Papelera"}))
	if !slices.Contains(s.llamadas, "MoveMany(in,g3)") {
		t.Errorf("deshacer: %v", s.llamadas)
	}
}

// Cerrar el diálogo para la búsqueda: nada de dos mil mensajes detrás.
func TestCerrarLoQueOcupaParaLaBusqueda(t *testing.T) {
	s := servicioConTodas()
	for i := range 4 * PorPagina {
		s.buscados = append(s.buscados, sobre("g"+strconvInt(i), "hg"+strconvInt(i), "in", "Con peso", true, 0))
	}
	b, _, _ := ventanaConTodas(t, s)
	siguiente := aPasos(b)
	o := b.verLoQueOcupa()
	siguiente()
	if !o.mirando || o.completo {
		t.Fatal("con la primera página llena tenía que seguir")
	}
	o.d.AlCerrar()
	for range 5 {
		siguiente()
	}
	if s.pidio("Search") > 2 || len(o.vistos) != PorPagina {
		t.Errorf("cerrado, sigue: %d páginas y %d mensajes", s.pidio("Search"), len(o.vistos))
	}
}

func TestElLateralCuentaBorradoresYProgramados(t *testing.T) {
	s := servicioConTodas()
	i := slices.IndexFunc(s.carpetas, func(m api.Mailbox) bool { return m.Role == "drafts" })
	s.carpetas[i].TotalEmails, s.carpetas[i].UnreadEmails = 4, 1
	s.programados = []api.MailScheduled{{ID: "p1"}, {ID: "p2"}}
	b, _, _ := ventanaConTodas(t, s)
	if b.P.Menu.Programados != 2 {
		t.Errorf("Programados dice %d", b.P.Menu.Programados)
	}
	if c := carpetaPorRol(b, "drafts"); c.Total != 4 {
		t.Errorf("Borradores dice %d y hay cuatro", c.Total)
	}
	s.programados = s.programados[:1] // uno ha salido
	b.refrescarContadores()
	if b.P.Menu.Programados != 1 {
		t.Errorf("tras salir uno dice %d", b.P.Menu.Programados)
	}
}

// ---- Buscar solo aquí y volver al sitio (F10, M03) ----

func TestBuscarSoloEnEstaCarpeta(t *testing.T) {
	s := servicioConTodas()
	s.buscados = []api.MailMessage{
		sobre("b1", "hb1", "in", "Obra", true, 0), sobre("b2", "hb2", "ar", "Obra", true, time.Hour),
	}
	b, _, _ := ventanaConTodas(t, s)
	b.buscarYa("obra")
	if len(b.P.Bandeja.Conversaciones) != 2 || b.P.Bandeja.CarpetaDeBusqueda != "Recibidos" {
		t.Fatalf("buscar: %v, acotar a %q", hilos(b.P.Bandeja.Conversaciones), b.P.Bandeja.CarpetaDeBusqueda)
	}
	b.P.Bandeja.AlAcotar(true)
	if got := hilos(b.P.Bandeja.Conversaciones); !slices.Equal(got, []string{"hb1"}) {
		t.Errorf("solo en Recibidos: %v", got)
	}
	b.P.Bandeja.AlAcotar(false)
	if len(b.P.Bandeja.Conversaciones) != 2 {
		t.Error("al volver a todo el correo no salen")
	}
}

// El destino de un enlace no se ve en un correo con formato: ni se encuentra ni se copia.
func TestBuscarNoEncuentraLoQueNoSeVe(t *testing.T) {
	s := servicioConTodas()
	s.hilo = []api.MailMessage{sobre("x0", "h1", "in", "Calendario", true, time.Hour)}
	s.crudo["x0"] = "Subject: Calendario\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" +
		"<p>Mira <a href=\"https://seguimiento.example/obra\">la carpeta</a>.</p>\r\n"
	b, _, _ := ventanaConTodas(t, s)
	b.ConFormato()
	b.Abrir(hiloDe(t, b, "h1"))
	x := b.P.Lector
	x.AbrirBusqueda()
	x.buscarEnHilo("carpeta")
	if x.busca.hallados["x0"].total != 1 {
		t.Fatalf("«carpeta» sale %d veces", x.busca.hallados["x0"].total)
	}
	x.buscarEnHilo("seguimiento")
	if n := x.busca.hallados["x0"].total; n != 0 {
		t.Errorf("encuentra %d veces la dirección de un enlace, que no está a la vista", n)
	}
	b.copiarConversacion()
	if texto := fyne.CurrentApp().Clipboard().Content(); strings.Contains(texto, "seguimiento.example") || !strings.Contains(texto, "la carpeta") {
		t.Errorf("se ha copiado:\n%s", texto)
	}
}

type conOtrasEtiquetas struct{ Servicio }

func (conOtrasEtiquetas) Labels(context.Context) ([]api.MailLabel, error) {
	return []api.MailLabel{{ID: "nueva", Name: "Recién creada"}}, nil
}

// Las etiquetas pueden llegar después de montar la barra de selección.
func TestLaBarraDeSeleccionTieneLasEtiquetasNuevas(t *testing.T) {
	b, _, _ := ventanaConTodas(t, servicioConTodas())
	b.S = conOtrasEtiquetas{b.S}
	b.cargarEtiquetas()
	if es := b.P.Bandeja.Lote.Etiquetas; len(es) != 1 || es[0].ID != "nueva" {
		t.Errorf("la barra ofrece %v", es)
	}
}

func TestLosAjustesDeLaTandaSeGuardan(t *testing.T) {
	b, w, _ := ventanaConTodas(t, servicioConTodas())
	b.ConFormato()
	b.marcarImportante("m2@example.org", true)
	b.verAjustes()
	w.Canvas().Capture()
	p := b.P.Ajustes
	for clave, valor := range map[string]string{
		"reply": RespondeATodo, "self-copy": CopiaEnCCO, "text-size": valoresDeTamano()[len(TamanosTexto)-1],
		"mark-read": LeidoAMano, "swipe-right": "trash", "swipe-left": "read",
	} {
		e := elecciones[clave]
		i := slices.Index(e.valores, valor)
		if i < 0 {
			t.Fatalf("%s no ofrece %q: %v", clave, valor, e.valores)
		}
		p.eleccion(clave, e).AlElegir(i)
		b.ponerAjustesDelDispositivo() // relee lo guardado
		if p.Elegidas[clave] != valor {
			t.Errorf("%s: elegido %q, guardado %q", clave, valor, p.Elegidas[clave])
		}
	}
	quitar := p.botones["important-senders m2@example.org"]
	if quitar == nil {
		t.Fatal("la persona importante no sale en los ajustes")
	}
	quitar.AlPulsar()
	if es := b.importantes(); len(es) != 0 {
		t.Errorf("tras «Quitar» siguen %v", es)
	}
}
