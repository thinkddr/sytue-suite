// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

const comite = "2026-09-22T09:00:00Z"

func servicioConComite() *servicioMemoria {
	return &servicioMemoria{
		instancia: eventoJSON("e1", "Comité", comite, "2026-09-22T10:00:00Z", `,"location":"https://meet.example.org/sala","attendees":[{"email":"ana@sytue.eu"}]`),
		eventos:   map[string]string{"e1": `{"id":"e1","uid":"u-e1","summary":"Comité","reminders":[10]}`},
	}
}

// ---- Conjuntos de calendarios ----

// TestUnConjuntoSeGuardaSePoneYSeQuita: guarda los que hay a la vista con un nombre, al
// pulsarlo enciende esos y apaga el resto, sobrevive a reabrir la app y quitarlo se deshace.
func TestUnConjuntoSeGuardaSePoneYSeQuita(t *testing.T) {
	m := almacenMemoria{}
	a, w := appConAlmacen(t, servicioConComite(), m)
	p := a.P
	p.Visibles["eq"] = false
	a.guardarConjunto()
	guardar := boton(t, w, p.t("common.save", nil))
	if !guardar.Inerte {
		t.Error("sin nombre no se guarda")
	}
	campo := entradaEncima(t, w)
	campo.PonerTexto("  Solo yo ")
	guardar.Tapped(nil)
	if quiero := []Conjunto{{"Solo yo", []string{"mio"}}}; len(p.Conjuntos) != 1 || p.Conjuntos[0].Nombre != "Solo yo" || !slices.Equal(p.Conjuntos[0].Calendarios, quiero[0].Calendarios) {
		t.Fatalf("conjuntos: %+v", p.Conjuntos)
	}
	if m[ClaveConjuntos] != `[{"nombre":"Solo yo","calendarios":["mio"]}]` {
		t.Errorf("se guarda %s", m[ClaveConjuntos])
	}
	// Se reabre: sigue, y ponerlo apaga los demás.
	b, _ := appConAlmacen(t, servicioConComite(), m)
	b.P.Visibles = map[string]bool{"mio": false, "eq": true}
	s := b.P.seccionConjuntos()
	f := s.Filas[0].(*ui.FilaLateral)
	if f.Activa {
		t.Error("no es la selección de ahora")
	}
	f.Tapped(nil)
	if got := b.P.aLaVista(); !slices.Equal(got, []string{"mio"}) {
		t.Errorf("a la vista quedan %v", got)
	}
	if !b.P.seccionConjuntos().Filas[0].(*ui.FilaLateral).Activa {
		t.Error("la selección puesta tiene que verse marcada")
	}
	if m[ClaveOcultos] != `["eq"]` {
		t.Errorf("los apagados se recuerdan: %q", m[ClaveOcultos])
	}
	b.quitarConjunto("Solo yo")
	if len(b.P.Conjuntos) != 0 || len(LeerConjuntos(m[ClaveConjuntos])) != 0 {
		t.Fatal("no se ha quitado")
	}
	ultimoAviso(t, b).AlPulsarAccion()
	if len(b.P.Conjuntos) != 1 || len(LeerConjuntos(m[ClaveConjuntos])) != 1 {
		t.Error("«Deshacer» no lo devuelve")
	}
}

// TestElConjuntoQueNoCabeLoDiceYNoPierdeElNombre: el aviso va junto al campo.
func TestElConjuntoQueNoCabeLoDiceYNoPierdeElNombre(t *testing.T) {
	a, w := appConAlmacen(t, servicioConComite(), almacenMemoria{})
	for i := range MaxConjuntos {
		a.P.Conjuntos = append(a.P.Conjuntos, Conjunto{fmt.Sprint("c", i), []string{"mio"}})
	}
	a.guardarConjunto()
	campo := entradaEncima(t, w)
	campo.PonerTexto("Uno más")
	boton(t, w, a.P.t("common.save", nil)).Tapped(nil)
	if len(a.P.Conjuntos) != MaxConjuntos || !campo.Invalida || campo.Texto() != "Uno más" || !strings.Contains(textosEncima(w), a.P.t("sets.full", nil)) {
		t.Errorf("con %d guardados no se dice que no cabe: %q", MaxConjuntos, textosEncima(w))
	}
}

// textosEncima son los párrafos de lo que haya superpuesto.
func textosEncima(w fyne.Window) string {
	var b strings.Builder
	enCapas(w.Canvas(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Parrafo:
			b.WriteString(x.Texto + "\n")
		case *ui.Rotulo:
			b.WriteString(x.Texto + "\n")
		}
	})
	return b.String()
}

// TestSinAlmacenNoSeOfrecenConjuntosNiPlantillas: se perderían al cerrar la ventana.
func TestSinAlmacenNoSeOfrecenConjuntosNiPlantillas(t *testing.T) {
	a, _ := appConVentana(t, servicioConComite())
	if a.P.ConConjuntos || a.accionesFormulario(Edicion{}).Plantillas != nil {
		t.Error("sin almacén no se guardan")
	}
}

// ---- Los puntos del mini-mes ----

// TestElMiniMesTienePuntosTambienEnLaSemana: el mes ya los trae; en la semana se piden
// aparte, una vez, y un calendario apagado no los pone.
func TestElMiniMesTienePuntosTambienEnLaSemana(t *testing.T) {
	s := servicioConComite()
	a, _ := appConAlmacen(t, s, almacenMemoria{})
	p := a.P
	if got := len(p.puntosMini[20260922]); got != 1 {
		t.Fatalf("en el mes el 22 tiene %d puntos", got)
	}
	a.cambiar(func() { p.Vista = VistaDia; p.Cursor = time.Date(2026, 9, 3, 0, 0, 0, 0, time.UTC) })
	if len(p.puntosMini[20260922]) != 1 {
		t.Fatalf("en el día 3, el 22 pierde su punto: %v", p.puntosMini)
	}
	pedidas := len(s.pedidas)
	a.cambiar(func() { p.Cursor = p.Cursor.AddDate(0, 0, 1) })
	for _, r := range s.pedidas[pedidas:] {
		if strings.Contains(r, "2026-08-31") {
			t.Errorf("el mes se vuelve a pedir al pasar de día: %s", r)
		}
	}
	a.conmutar("mio")
	if len(p.puntosMini) != 0 {
		t.Errorf("con el calendario apagado quedan puntos: %v", p.puntosMini)
	}
}

// ---- Creación rápida ----

// pulsarHueco pulsa las 10:00 del miércoles 23 en la semana.
func pulsarHueco(t *testing.T, a *App, w fyne.Window) {
	t.Helper()
	a.cambiar(func() { a.P.Vista = VistaSemana })
	w.Canvas().Capture()
	c := a.P.cuerpoHorario.arrastrable
	_, _, ancho := c.geometria()
	en := fyne.NewPos(c.d.eje()+ancho*2.5, 600*PxPorMinuto+2)
	c.Tapped(&fyne.PointEvent{Position: en, AbsolutePosition: fyne.CurrentApp().Driver().AbsolutePositionForObject(c).Add(en)})
}

func TestPulsarUnHuecoPideSoloElTitulo(t *testing.T) {
	s := servicioConComite()
	m := almacenMemoria{}
	a, w := appConAlmacen(t, s, m)
	n := a.P.ajustes()
	diez := 10
	n.Recordatorio, n.Calendario = &diez, "eq"
	a.cambiarAjustes(n)
	pulsarHueco(t, a, w)
	if a.vista == nil || !a.vista.Abierto() {
		t.Fatal("no se abre la creación rápida")
	}
	guardar := boton(t, w, a.P.t("common.save", nil))
	if !guardar.Inerte {
		t.Error("sin título no se guarda")
	}
	campo := entradaEncima(t, w)
	campo.PonerTexto("Dentista")
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	hechas, cuerpos := s.escrito()
	if len(hechas) != 1 || hechas[0] != "POST /api/v1/calendars/eq/events" {
		t.Fatalf("se escribe %v", hechas)
	}
	c := cuerpos[0]
	if c["summary"] != "Dentista" || c["start"] != "2026-09-23T10:00:00Z" || c["end"] != "2026-09-23T11:00:00Z" || fmt.Sprint(c["reminders"]) != "[10]" {
		t.Errorf("se crea %v", c)
	}
	if a.vista != nil || a.tituloRapido != "" || a.P.hueco != nil {
		t.Error("al guardar se cierra y no queda nada escrito ni pintado")
	}
}

// TestLaCreacionRapidaNoPierdeLoEscrito: si falla sigue abierta con el título; un clic en
// otro hueco lo conserva; «Más opciones» lo lleva al formulario, y Escape lo olvida.
func TestLaCreacionRapidaNoPierdeLoEscrito(t *testing.T) {
	a, w := appConAlmacen(t, servicioConComite(), almacenMemoria{})
	pulsarHueco(t, a, w)
	entradaEncima(t, w).PonerTexto("Dentista")
	cal := a.Cal
	a.Cal = api.NewCalendars("http://127.0.0.1:1", nil, nil)
	boton(t, w, a.P.t("common.save", nil)).Tapped(nil)
	a.Cal = cal
	if a.vista == nil || entradaEncima(t, w).Texto() != "Dentista" || ultimoAviso(t, a).Titulo != a.P.t("cal.error.saveEvent", nil) {
		t.Fatal("tras un fallo no sigue lo escrito")
	}
	if b := boton(t, w, a.P.t("common.save", nil)); b.Cargando || b.Inerte {
		t.Error("«Guardar» no se puede volver a pulsar")
	}
	a.vista.Cerrar()
	pulsarHueco(t, a, w)
	if got := entradaEncima(t, w).Texto(); got != "Dentista" {
		t.Errorf("al pulsar otro hueco queda %q", got)
	}
	boton(t, w, a.P.t("quick.more", nil)).Tapped(nil)
	var titulos []string
	enCapas(w.Canvas(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok {
			titulos = append(titulos, e.Texto())
		}
	})
	if !slices.Contains(titulos, "Dentista") || len(titulos) < 4 {
		t.Errorf("«Más opciones» abre el formulario con %q", titulos)
	}
	ui.Descartar(w.Canvas())
	pulsarHueco(t, a, w)
	entradaEncima(t, w).PonerTexto("Otra")
	entradaEncima(t, w).TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if a.tituloRapido != "" || a.vista != nil {
		t.Error("Escape cierra y olvida")
	}
}

// ---- Duplicar a otro día ----

func TestDuplicarEnOtroDiaVaSinInvitadosYSeDeshace(t *testing.T) {
	s := servicioConComite()
	a, _ := appConAlmacen(t, s, almacenMemoria{})
	o := ocurrenciaDe(t, a, "e1")
	a.duplicarEn(o, o.Start.AddDate(0, 0, 7))
	hechas, cuerpos := s.escrito()
	if len(hechas) != 1 || hechas[0] != "POST /api/v1/calendars/mio/events" {
		t.Fatalf("se escribe %v", hechas)
	}
	c := cuerpos[0]
	if c["start"] != "2026-09-29T09:00:00Z" || c["attendees"] != nil || c["send"] == true || fmt.Sprint(c["reminders"]) != "[10]" || c["uid"] == "u-e1" {
		t.Errorf("la copia es %v", c)
	}
	ultimoAviso(t, a).AlPulsarAccion()
	if hechas, _ := s.escrito(); hechas[len(hechas)-1] != "DELETE /api/v1/events/nuevo1" {
		t.Errorf("«Deshacer» hace %v", hechas)
	}
}

// TestLaVistaRapidaOfreceDuplicarYColor: las dos acciones se abren de una en una, dicen que
// la copia va sin invitados, y el color no se guarda hasta pulsar «Guardar».
func TestLaVistaRapidaOfreceDuplicarYColor(t *testing.T) {
	s := servicioConComite()
	a, w := appConAlmacen(t, s, almacenMemoria{})
	a.abrirVistaRapida(ocurrenciaDe(t, a, "e1"), a.raiz)
	p := a.P
	boton(t, w, p.t("popover.duplicateTo", nil)).Tapped(nil)
	if !strings.Contains(textosEncima(w), p.t("popover.duplicateNoGuests", nil)) {
		t.Error("no dice que la copia va sin las personas invitadas")
	}
	boton(t, w, p.t("popover.colour", nil)).Tapped(nil)
	if strings.Contains(textosEncima(w), p.t("popover.duplicateNoGuests", nil)) {
		t.Error("las dos a la vez")
	}
	var grupo *grupoMuestras
	enCapas(w.Canvas(), func(o fyne.CanvasObject) {
		if m, ok := o.(*grupoMuestras); ok {
			grupo = m
		}
	})
	if grupo == nil {
		t.Fatal("no hay muestras de color")
	}
	guardar := boton(t, w, p.t("common.save", nil))
	if !guardar.Inerte {
		t.Error("con el color de ahora no hay nada que guardar")
	}
	grupo.elegir(1)
	grupo.elegir(2)
	if hechas, _ := s.escrito(); len(hechas) != 0 || guardar.Inerte {
		t.Fatalf("recorrer los colores escribe %v (guardar inerte: %v)", hechas, guardar.Inerte)
	}
	guardar.Tapped(nil)
	hechas, cuerpos := s.escrito()
	if len(hechas) != 1 || hechas[0] != "PUT /api/v1/events/e1" {
		t.Fatalf("se escribe %v", hechas)
	}
	c := cuerpos[0]
	if c["color"] != grupo.muestras[2].hex || c["start"] != comite || c["send"] == true || c["summary"] != "Comité" {
		t.Errorf("el cambio de color guarda %v", c)
	}
}

// TestElColorDeUnaSeriePreguntaElAlcance: una ocurrencia no recolorea la serie sin decirlo.
func TestElColorDeUnaSeriePreguntaElAlcance(t *testing.T) {
	s := &escrituras{}
	a, w := appConVentana(t, s)
	a.cambiarColor(ocurrenciaDe(t, a, "s1"), "#0f766e")
	if hechas, _ := s.apuntadas(); len(hechas) != 0 {
		t.Fatalf("sin preguntar ya ha escrito %v", hechas)
	}
	if len(w.Canvas().Overlays().List()) == 0 {
		t.Error("no pregunta si es esta, las siguientes o todas")
	}
}

// TestLoDeSoloLecturaNoSeColoreaPeroSeCopia: la copia va a un calendario propio.
func TestLoDeSoloLecturaNoSeColoreaPeroSeCopia(t *testing.T) {
	a, w := appConAlmacen(t, servicioConComite(), almacenMemoria{})
	o := ocurrenciaDe(t, a, "e1")
	o.SoloLectura = true
	a.abrirVistaRapida(o, a.raiz)
	var rotulos []string
	enCapas(w.Canvas(), func(x fyne.CanvasObject) {
		if b, ok := x.(*ui.Boton); ok {
			rotulos = append(rotulos, b.Texto)
		}
	})
	if slices.Contains(rotulos, a.P.t("popover.colour", nil)) || !slices.Contains(rotulos, a.P.t("popover.duplicateTo", nil)) {
		t.Errorf("en solo lectura salen %q", rotulos)
	}
}

// ---- Enlaces ----

// TestElLugarConEnlaceSePulsa: solo http(s) y correos; lo demás es texto.
func TestElLugarConEnlaceSePulsa(t *testing.T) {
	a, w := appConAlmacen(t, servicioConComite(), almacenMemoria{})
	var abiertos []string
	a.AbrirEnlace = func(u string) { abiertos = append(abiertos, u) }
	a.abrirVistaRapida(ocurrenciaDe(t, a, "e1"), a.raiz)
	var e *ui.Enlace
	enCapas(w.Canvas(), func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Enlace); ok {
			e = x
		}
	})
	if e == nil {
		t.Fatal("el lugar no es un enlace")
	}
	e.Tapped(nil)
	// Lo de alrededor sigue siendo texto y está en su sitio, con su espacio.
	p := a.P.conEnlaces(textoXS("Acta en https://x.org/a y dudas", "text", 400, 0)).(*ui.Parrafo)
	p.Resize(p.MinSize())
	tz := test.WidgetRenderer(p).Objects()
	if len(tz) != 3 {
		t.Fatalf("salen %d trozos; quiero 3", len(tz))
	}
	sigue := ui.Medir("Acta en https://x.org/a", p.Escalon, p.Peso).Width
	if x := tz[2].Position().X; tz[1].Position().X <= 0 || x < sigue-1 || x > sigue+1 {
		t.Errorf("los trozos caen en %v y %v; el texto sigue en %v", tz[1].Position(), tz[2].Position(), sigue)
	}
	if !slices.Equal(abiertos, []string{"https://meet.example.org/sala"}) {
		t.Errorf("abre %q", abiertos)
	}
	var rutas []string
	a.AbrirCorreo = func(r string) { rutas = append(rutas, r) }
	a.abrirDestino("mailto:ana@sytue.eu")
	if len(rutas) != 1 || !strings.Contains(rutas[0], "ana") || len(abiertos) != 1 {
		t.Errorf("un correo abre %q y %q", rutas, abiertos)
	}
}

// ---- Importar un .ics ----

func ics(eventos ...string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//x//x//ES\r\n" + strings.Join(eventos, "") + "END:VCALENDAR\r\n"
}

func vevent(uid, titulo, extra string) string {
	return "BEGIN:VEVENT\r\nUID:" + uid + "\r\nDTSTAMP:20260901T000000Z\r\nDTSTART:20260924T080000Z\r\nDTEND:20260924T090000Z\r\nSUMMARY:" + titulo + "\r\n" + extra + "END:VEVENT\r\n"
}

func TestImportarUnFicheroDiceCuantosYNoDuplica(t *testing.T) {
	s := servicioConComite()
	s.uids, s.falla = map[string]bool{"b": true}, "c"
	a, w := appConAlmacen(t, s, almacenMemoria{})
	fichero := ics(vevent("a", "Uno", "ORGANIZER:mailto:x@example.org\r\nATTENDEE:mailto:ana@sytue.eu\r\n"), vevent("b", "Dos", ""), vevent("c", "Tres", ""))
	a.elegirFichero = func(ext []string, listo func(string, []byte, error)) { listo("agenda.ics", []byte(fichero), nil) }
	a.importarICS()
	p := a.P
	importar := boton(t, w, p.t("import.action", nil))
	if !importar.Inerte {
		t.Error("sin fichero no hay nada que importar")
	}
	boton(t, w, p.t("import.choose", nil)).Tapped(nil)
	if txt := textosEncima(w); !strings.Contains(txt, "agenda.ics") || !strings.Contains(txt, p.t("import.found", map[string]any{"count": 3})) || importar.Inerte {
		t.Fatalf("tras elegir dice %q", txt)
	}
	hasta := hiloAparte(t, a)
	importar.Tapped(nil)
	hasta(func() bool { return len(a.avisos.Avisos()) == 1 })
	aviso := ultimoAviso(t, a)
	if aviso.Titulo != p.t("import.done", map[string]any{"count": 1}) ||
		aviso.Descripcion != p.t("import.skipped", map[string]any{"count": 1})+" · "+p.t("import.failed", map[string]any{"count": 1}) {
		t.Errorf("dice %q / %q", aviso.Titulo, aviso.Descripcion)
	}
	_, cuerpos := s.escrito()
	if len(cuerpos) != 1 || cuerpos[0]["uid"] != "a" || cuerpos[0]["attendees"] != nil || cuerpos[0]["send"] == true {
		t.Fatalf("se crea %v: sin invitados y sin escribir a nadie", cuerpos)
	}
	// Se queda con el que falta, y «Importar» lo reintenta.
	if txt := textosEncima(w); !strings.Contains(txt, p.t("import.found", map[string]any{"count": 1})) {
		t.Errorf("tras el fallo dice %q", txt)
	}
	s.mu.Lock()
	s.falla = ""
	s.mu.Unlock()
	importar.Tapped(nil)
	hasta(func() bool { return len(a.avisos.Avisos()) == 2 })
	if strings.Contains(textosEncima(w), p.t("import.noGuests", nil)) {
		t.Error("al terminar se cierra")
	}
}

func TestImportarDiceCuandoNoPuede(t *testing.T) {
	a, w := appConAlmacen(t, servicioConComite(), almacenMemoria{})
	var datos []byte
	var fallo error
	a.elegirFichero = func(_ []string, listo func(string, []byte, error)) { listo("x.ics", datos, fallo) }
	a.importarICS()
	for _, c := range []struct {
		datos string
		err   error
		clave string
	}{
		{"esto no es un calendario", nil, "import.empty"},
		{ics(), nil, "import.empty"},
		{"", errMuyGrande, "import.tooBig"},
		// Una zona que no es IANA ni de Windows: hay un evento, y no se sabe a qué hora es.
		{strings.ReplaceAll(ics(vevent("z", "Rara", "")), "DTSTART:20260924T080000Z", "DTSTART;TZID=Customized Time Zone:20260924T100000"), nil, "import.failed"},
	} {
		datos, fallo = []byte(c.datos), c.err
		boton(t, w, a.P.t("import.choose", nil)).Tapped(nil)
		if txt := textosEncima(w); !strings.Contains(txt, a.P.t(c.clave, map[string]any{"count": 1})) || !boton(t, w, a.P.t("import.action", nil)).Inerte {
			t.Errorf("con %q dice %q", c.datos, txt)
		}
	}
}

// TestLeerHastaNoTragaUnFicheroEnorme: el tope se mira antes de tenerlo en memoria.
func TestLeerHastaNoTragaUnFicheroEnorme(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "a.ics")
	if err := os.WriteFile(ruta, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	if d, err := leerHasta(ruta, 5); err != nil || string(d) != "12345" {
		t.Errorf("justo cabe: %q %v", d, err)
	}
	if _, err := leerHasta(ruta, 4); !errors.Is(err, errMuyGrande) {
		t.Errorf("no cabe: %v", err)
	}
}

// TestImportarUnaSerieConExcepciones: la excepción sale del maestro y entra suelta; si no
// se puede guardar, la serie se quita también.
func TestImportarUnaSerieConExcepciones(t *testing.T) {
	serie := ics(
		vevent("s", "Clase", "RRULE:FREQ=DAILY;COUNT=5\r\n"),
		"BEGIN:VEVENT\r\nUID:s\r\nDTSTAMP:20260901T000000Z\r\nRECURRENCE-ID:20260925T080000Z\r\nDTSTART:20260925T100000Z\r\nDTEND:20260925T110000Z\r\nSUMMARY:Clase movida\r\nEND:VEVENT\r\n")
	eventos, _ := EventosDeFichero(serie)
	if len(eventos) != 1 {
		t.Fatalf("una serie es un evento del fichero: %d", len(eventos))
	}
	s := servicioConComite()
	a, _ := appConAlmacen(t, s, almacenMemoria{})
	if ya, err := ImportarPorAPI(t.Context(), a.Cal, "mio", eventos[0].ICS); ya || err != nil {
		t.Fatal(ya, err)
	}
	hechas, cuerpos := s.escrito()
	if len(hechas) != 2 || fmt.Sprint(cuerpos[0]["exdate"]) != "[2026-09-25T08:00:00Z]" || cuerpos[1]["start"] != "2026-09-25T10:00:00Z" || cuerpos[1]["rrule"] != nil && cuerpos[1]["rrule"] != "" {
		t.Fatalf("%v %v", hechas, cuerpos)
	}
	suelto := cuerpos[1]["uid"].(string)

	s = servicioConComite()
	s.falla = suelto
	a, _ = appConAlmacen(t, s, almacenMemoria{})
	if _, err := ImportarPorAPI(t.Context(), a.Cal, "mio", eventos[0].ICS); err == nil {
		t.Fatal("una excepción perdida no es un éxito")
	}
	if hechas, _ := s.escrito(); hechas[len(hechas)-1] != "DELETE /api/v1/events/nuevo1" {
		t.Errorf("la serie a medias se queda: %v", hechas)
	}
}

// ---- Imprimir ----

func TestImprimirMandaElPDFDelPeriodo(t *testing.T) {
	a, _ := appConAlmacen(t, servicioConComite(), almacenMemoria{})
	var nombre string
	var datos []byte
	var fallo error
	antes := imprimirDatos
	t.Cleanup(func() { imprimirDatos = antes })
	imprimirDatos = func(n string, d []byte) error { nombre, datos = n, d; return fallo }
	a.imprimir()
	if nombre != a.P.Titulo()+".pdf" || !bytes.HasPrefix(datos, []byte("%PDF-")) {
		t.Fatalf("se manda %q con %d bytes", nombre, len(datos))
	}
	if l := a.P.listaImpresa(); len(l) != 1 || l[0].Dia.Day() != 22 || a.P.horaImpresa(l[0].Filas[0]) != "09:00 – 10:00" {
		t.Errorf("la hoja trae %+v", l)
	}
	if n := len(a.P.diasDelPeriodo()); n != 30 {
		t.Errorf("de septiembre salen %d días", n)
	}
	fallo = errors.New("sin impresora")
	a.imprimir()
	if ultimoAviso(t, a).Titulo != a.P.t("print.failed", nil) {
		t.Error("un fallo no se dice")
	}
}

// ---- Recordatorios ----

func TestElRecordatorioDeUnaReunionDejaUnirse(t *testing.T) {
	s := servicioConComite()
	s.eventos["e1"] = `{"id":"e1","conference_url":"https://meet.sytue.eu/abc"}`
	s.eventos["e2"] = `{"id":"e2"}`
	a, _ := appConAlmacen(t, s, almacenMemoria{})
	var abierto string
	a.AbrirEnlace = func(u string) { abierto = u }
	fyne.CurrentApp().Preferences().RemoveValue(preferenciaAnunciados)
	l := []api.Reminder{{ID: "r-uno", EventID: "e1", Summary: "Comité"}, {ID: "r-dos", EventID: "e2", Summary: "Café"}}
	a.buscarReuniones(t.Context(), l)
	a.llegaronRecordatorios(l, nil)
	av := a.avisos.Avisos()
	if len(av) != 2 {
		t.Fatalf("salen %d avisos", len(av))
	}
	for _, x := range av {
		quiero := a.P.t("reminders.view", nil)
		if x.Titulo == "Comité" {
			quiero = a.P.t("popover.join", nil)
			x.AlPulsarAccion()
		}
		if x.RotuloAccion != quiero {
			t.Errorf("«%s» ofrece %q", x.Titulo, x.RotuloAccion)
		}
	}
	if abierto != "https://meet.sytue.eu/abc" {
		t.Errorf("«Unirse» abre %q", abierto)
	}
	// Se pregunta una vez por evento.
	antes := len(s.pedidas)
	a.buscarReuniones(t.Context(), l)
	if len(s.pedidas) != antes {
		t.Error("se vuelve a preguntar por la reunión en cada ronda")
	}
}

// ---- Invitados ----

type libretaFalsa struct{ pedidas []string }

func (l *libretaFalsa) Search(_ context.Context, q string, _ int) ([]api.Contact, error) {
	l.pedidas = append(l.pedidas, q)
	return []api.Contact{{FormattedName: "Ana Ruiz", Emails: []api.ContactEmail{{Email: "ana@otra.org"}, {Email: "ana@sytue.eu", IsPrimary: true}, {Email: "ANA@sytue.eu"}}}}, nil
}

func TestLosInvitadosSalenDeLaLibretaYSePeganVarios(t *testing.T) {
	s := servicioConComite()
	a, _ := appConAlmacen(t, s, almacenMemoria{})
	l := &libretaFalsa{}
	a.Contactos = l
	e := Edicion{Inicio: a.P.Cursor, Fin: a.P.Cursor.Add(time.Hour), Zona: "UTC"}
	f := a.P.nuevoFormulario(e, a.destinos(), a.accionesFormulario(e))
	f.correo.PonerTexto("ana")
	if len(l.pedidas) == 0 || len(f.sugerencias) != 2 || f.sugerencias[0].Correo != "ana@sytue.eu" || f.sugerencias[0].Nombre != "Ana Ruiz" {
		t.Fatalf("sugiere %+v", f.sugerencias)
	}
	f.correo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !slices.Equal(f.e.Invitados, []string{"ana@sytue.eu"}) {
		t.Errorf("Intro añade %v", f.e.Invitados)
	}
	f.correo.PonerTexto("Luis <luis@example.org>; eva@example.org, ana@sytue.eu nada")
	f.correo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !slices.Equal(f.e.Invitados, []string{"ana@sytue.eu", "luis@example.org", "eva@example.org"}) {
		t.Errorf("pegar varios deja %v", f.e.Invitados)
	}
	if hechas, _ := s.escrito(); len(hechas) != 0 {
		t.Errorf("rellenar el campo escribe %v", hechas)
	}
}

// ---- Plantillas, repetición y duración en el formulario ----

func TestUnaPlantillaRellenaElFormulario(t *testing.T) {
	m := almacenMemoria{ClavePlantillas: `[{"nombre":"Entrevista","titulo":"Entrevista","duracion":45,"todoElDia":false,"lugar":"Sala 2","descripcion":"","invitados":["rh@sytue.eu"],"recordatorios":[15]}]`}
	s := servicioConComite()
	a, _ := appConAlmacen(t, s, m)
	e := Edicion{Inicio: utc("2026-09-24T09:00:00Z"), Fin: utc("2026-09-24T10:00:00Z"), Zona: "UTC", Recordatorios: &[]int{}}
	f := a.P.nuevoFormulario(e, a.destinos(), a.accionesFormulario(e))
	var s0 *ui.Selector
	recorrer(f.cuerpo, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Selector); ok && x.Rotulo == a.P.t("templates.label", nil) {
			s0 = x
		}
	})
	if s0 == nil {
		t.Fatal("no se ofrece la plantilla")
	}
	s0.AlElegir(1)
	f.leerFechas()
	if f.titulo.Texto() != "Entrevista" || f.e.Fin.Sub(f.e.Inicio) != 45*time.Minute || f.lugar.Texto() != "Sala 2" || !slices.Equal(f.e.Invitados, []string{"rh@sytue.eu"}) || !f.e.Inicio.Equal(e.Inicio) {
		t.Errorf("queda %+v", f.e)
	}
	if hechas, _ := s.escrito(); len(hechas) != 0 {
		t.Errorf("poner una plantilla guarda: %v", hechas)
	}
	f.abrirNombrePlantilla()
	f.pl.nombre.PonerTexto("entrevista")
	f.lugar.PonerTexto("Sala 3")
	f.guardarPlantilla()
	if l := LeerPlantillas(m[ClavePlantillas]); len(l) != 1 || l[0].Lugar != "Sala 3" || l[0].Duracion != 45 {
		t.Errorf("con el mismo nombre se sustituye: %+v", l)
	}
}

func TestRepetirCadaNYPorPosicionDesdeElFormulario(t *testing.T) {
	s := servicioConComite()
	a, _ := appConAlmacen(t, s, almacenMemoria{})
	// El martes 8 es el segundo del mes.
	e := Edicion{Titulo: "Junta", Inicio: utc("2026-09-08T09:00:00Z"), Fin: utc("2026-09-08T10:00:00Z"), Zona: "UTC", Recordatorios: &[]int{}}
	f := a.P.nuevoFormulario(e, a.destinos(), a.accionesFormulario(e))
	i := slices.Index(f.repetir.Opciones, a.P.t("event.repeatMonthly", nil))
	if i < 0 {
		t.Fatalf("no está «cada mes» entre %q", f.repetir.Opciones)
	}
	f.repetir.AlElegir(i)
	f.repetir.Elegida = i
	f.intervalo.PonerTexto("2")
	var cuando *ui.Selector
	recorrer(f.cuerpo, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Selector); ok && x.Rotulo == a.P.t("event.repeatOn", nil) {
			cuando = x
		}
	})
	if cuando == nil || !slices.Contains(cuando.Opciones, "2.º martes del mes") || slices.Contains(cuando.Opciones, "Último martes del mes") {
		t.Fatalf("se ofrece repetir en %+v", cuando)
	}
	cuando.AlElegir(slices.Index(cuando.Opciones, "2.º martes del mes"))
	f.guardar.Tapped(nil)
	_, cuerpos := s.escrito()
	if len(cuerpos) != 1 || cuerpos[0]["rrule"] != "FREQ=MONTHLY;INTERVAL=2;BYDAY=2TU" {
		t.Errorf("se guarda %v", cuerpos)
	}
}

func TestLaDuracionRapidaMueveElFin(t *testing.T) {
	a, _ := appConAlmacen(t, servicioConComite(), almacenMemoria{})
	e := Edicion{Inicio: utc("2026-09-08T09:00:00Z"), Fin: utc("2026-09-08T10:00:00Z"), Zona: "UTC"}
	f := a.P.nuevoFormulario(e, a.destinos(), a.accionesFormulario(e))
	if len(f.duraciones) != len(DuracionesRapidas) {
		t.Fatalf("salen %d botones", len(f.duraciones))
	}
	f.duraciones[4].Tapped(nil)
	f.leerFechas()
	if f.e.Fin.Sub(f.e.Inicio) != 90*time.Minute || !f.e.Inicio.Equal(e.Inicio) {
		t.Errorf("queda de %v a %v", f.e.Inicio, f.e.Fin)
	}
}

// ---- Ajustes ----

func TestLosAjustesNuevosSeEligenYSeRecuerdan(t *testing.T) {
	m := almacenMemoria{}
	a, w := appConAlmacen(t, servicioConComite(), m)
	p := a.P
	p.AlAbrirAjustes()
	poner := func(cual func(*controlesAjustes) *ui.Selector, i int) { cual(p.controlesAjustes).AlElegir(i) }
	poner(func(c *controlesAjustes) *ui.Selector { return c.formato }, 2)
	poner(func(c *controlesAjustes) *ui.Selector { return c.primerDia }, 1)
	poner(func(c *controlesAjustes) *ui.Selector { return c.dias }, 1)
	poner(func(c *controlesAjustes) *ui.Selector { return c.calendario }, 2)
	z := slices.IndexFunc(p.controlesAjustes.zona.Opciones, func(s string) bool { return strings.Contains(s, "Tokyo") })
	poner(func(c *controlesAjustes) *ui.Selector { return c.zona }, z)
	n := LeerAjustes(m[ClaveAjustes])
	if n.FormatoHora != "12" || n.PrimerDia != 0 || n.DiasVista != 3 || n.Calendario != "eq" || n.ZonaExtra != "Asia/Tokyo" {
		t.Fatalf("se guarda %s", m[ClaveAjustes])
	}
	if p.calendarioNuevos(a.destinos()) != "eq" {
		t.Error("los nuevos no van a «Equipo»")
	}
	// Y la rejilla lo usa: tres días, sin número de semana, con el eje doble.
	a.cambiar(func() { p.Vista = VistaDias })
	w.Canvas().Capture()
	c := p.cuerpoHorario.arrastrable
	if eje := c.d.eje(); eje != 2*AnchoEje || len(p.diasHorarios()) != 3 {
		t.Errorf("eje de %v y %d días", eje, len(p.diasHorarios()))
	}
	p.AlNavegar(1)
	if d := p.Cursor; d.Day() != 24 {
		t.Errorf("«siguiente» en tres días lleva al %d", d.Day())
	}
}

func TestUsarUnCalendarioParaLosNuevosDesdeSuMenu(t *testing.T) {
	m := almacenMemoria{}
	a, w := appConAlmacen(t, servicioConComite(), m)
	a.menuCalendario(a.P.Calendarios[1], a.raiz)
	var elem *ui.ElementoMenu
	enCapas(w.Canvas(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.ElementoMenu); ok && e.Texto == a.P.t("cal.useForNew", nil) {
			elem = e
		}
	})
	if elem == nil {
		t.Fatal("no se ofrece")
	}
	elem.Tapped(nil)
	if LeerAjustes(m[ClaveAjustes]).Calendario != "eq" || !strings.Contains(ultimoAviso(t, a).Titulo, "Equipo") {
		t.Errorf("queda %s", m[ClaveAjustes])
	}
	// Si ese calendario desaparece, manda el de la cuenta.
	a.P.Calendarios = a.P.Calendarios[:1]
	if got := a.P.calendarioNuevos(a.destinos()); got != "mio" {
		t.Errorf("sin él, los nuevos van a %q", got)
	}
}

// TestEnElTelefonoElHuecoAbreElFormulario: el panel no cabe junto a lo pulsado.
func TestEnElTelefonoElHuecoAbreElFormulario(t *testing.T) {
	a, w := appConAlmacen(t, servicioConComite(), almacenMemoria{})
	w.Resize(fyne.NewSize(390, 844))
	a.P.anclarEn(a.raiz)
	a.abrirHueco(utc("2026-09-23T10:00:00Z"), utc("2026-09-23T11:00:00Z"))
	if a.vista != nil || len(w.Canvas().Overlays().List()) == 0 || a.P.ancla != nil {
		t.Error("en el teléfono se abre el formulario")
	}
}

// TestElFinDeSemanaSeSombreaDondeCae: con la semana en domingo, las dos puntas. VISTO EN
// ROJO en la cabecera, que sombreaba siempre las dos últimas columnas.
func TestElFinDeSemanaSeSombreaDondeCae(t *testing.T) {
	t.Cleanup(func() { ajustarFechas(AjustesPorDefecto()) })
	for _, x := range []struct{ primero, uno, otro int }{{1, 5, 6}, {0, 0, 6}, {6, 0, 1}} {
		aj := AjustesPorDefecto()
		aj.PrimerDia = x.primero
		ajustarFechas(aj)
		m := NuevoMes(i18n.Locale("es"), utc(comite))
		m.Zona = time.UTC
		m.Resize(fyne.NewSize(700, 600))
		r := test.WidgetRenderer(m).(*mesRenderer)
		r.Layout(m.Size())
		a, b := r.findeCab[0].Position().X, r.findeCab[1].Position().X
		if a != Cuadricula.X(700, x.uno) || b != Cuadricula.X(700, x.otro) {
			t.Errorf("empezando en %d se sombrea en %v y %v", x.primero, a, b)
		}
	}
}
