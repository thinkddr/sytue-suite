// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// pdfDeHojas es un PDF con esas hojas, en operadores; `/F1` es la letra e `/Im`, una foto.
func pdfDeHojas(hojas ...string) []byte {
	objs := make([]string, 0, 4+2*len(hojas))
	objs = append(objs,
		"<< /Type /Catalog /Pages 2 0 R >>", "",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Length 3 >>\nstream\n\x40\x80\xc0\nendstream")
	var hijas strings.Builder
	for _, h := range hojas {
		n := len(objs) + 1
		fmt.Fprintf(&hijas, "%d 0 R ", n)
		objs = append(objs,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> /XObject << /Im 4 0 R >> >> >>", n+1),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(h), h))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", hijas.String(), len(hojas))
	return pdfDeObjetos(objs)
}

// pdfDeObjetos es un PDF con esos objetos; el primero, el catálogo.
func pdfDeObjetos(objs []string) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.7\n")
	sitios := make([]int, len(objs))
	for i, o := range objs {
		sitios[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, s := range sitios {
		fmt.Fprintf(&b, "%010d 00000 n \n", s)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

func letras(cuerpo, x, y int, s string) string {
	return fmt.Sprintf("BT /F1 %d Tf %d %d Td (%s) Tj ET\n", cuerpo, x, y, s)
}

func foto(x, y, w, h int) string { return fmt.Sprintf("q %d 0 0 %d %d %d cm /Im Do Q\n", w, h, x, y) }

// informeConFotos son dos hojas: un título, dos párrafos y dos fotos en la primera, y otra foto
// en la segunda.
func informeConFotos() []byte {
	return pdfDeHojas(
		letras(24, 60, 760, "Informe anual")+letras(11, 60, 720, "Este es el primer parrafo del informe.")+
			foto(60, 560, 160, 120)+letras(11, 60, 520, "Y este va detras de la foto.")+foto(60, 360, 160, 120),
		letras(11, 60, 760, "La segunda hoja empieza aqui.")+foto(60, 600, 160, 120))
}

// conAccesibilidad abre ese PDF por su panel «Accesibilidad», ya leído.
func conAccesibilidad(t *testing.T, datos []byte) (*Pantalla, *panelAccesible, *driveDePrueba, fyne.Window) {
	t.Helper()
	antes := reposoDeEtiquetas
	reposoDeEtiquetas = 0
	t.Cleanup(func() { reposoDeEtiquetas = antes })
	p, d, w := abrirDeVerdad(t, datos)
	p.abrirPanel(PanelAccesibilidad)
	alDia(t, p)
	return p, p.panel.accesibleP, d, w
}

// alDia espera a que esté guardado y leído lo último.
func alDia(t *testing.T, p *Pantalla) {
	t.Helper()
	time.Sleep(5 * time.Millisecond) // lo que se guarda en un momento
	hasta(t, func() bool {
		a := p.panel.accesibleP
		return a.fallo != "" || a.informe != nil && !a.leyendo && !a.guardando && !a.esperando && len(a.cola) == 0 && a.de == p.Contenido && !p.Trabajando && !a.haySinGuardar()
	})
	if a := p.panel.accesibleP; a.fallo != "" {
		t.Fatal(a.fallo)
	}
}

// yaEtiquetado es conAccesibilidad con las etiquetas puestas desde el panel.
func yaEtiquetado(t *testing.T, datos []byte) (*Pantalla, *panelAccesible, *driveDePrueba, fyne.Window) {
	t.Helper()
	p, a, d, w := conAccesibilidad(t, datos)
	accionDe(t, p.panel.raiz, "Etiquetar el documento").AlPulsar()
	alDia(t, p)
	if p.Error != "" || !a.informe.Etiquetado {
		t.Fatalf("no se etiqueta: %q", p.Error)
	}
	return p, a, d, w
}

// orden es lo que se lee, en una línea.
func (a *panelAccesible) comoSeLee() string {
	var s []string
	for i, e := range a.informe.Elementos {
		if e.Tipo != "Document" {
			s = append(s, e.Tipo+"("+queDice(a.informe.Elementos, i)+")")
		}
	}
	return strings.Join(s, " ")
}

// ahora hace eso donde lo hace la ventana, y espera a que quede guardado y leído.
func ahora(t *testing.T, p *Pantalla, f func()) {
	t.Helper()
	fyne.DoAndWait(f)
	alDia(t, p)
}

// diceElPanel es si hay un renglón con eso.
func diceElPanel(p *Pantalla, texto string) bool {
	_, _, parrafos := textosDelPanel(p)
	return slices.ContainsFunc(parrafos, func(x *ui.Parrafo) bool { return x.Texto == texto })
}

func (a *panelAccesible) mando(nombre string) fyne.CanvasObject {
	return cmp.Or(a.deArriba.puestos[nombre], a.deAbajo.puestos[nombre])
}

// elDe es el puesto del elemento que dice eso.
func (a *panelAccesible) elDe(t *testing.T, texto string) int {
	t.Helper()
	i := slices.IndexFunc(a.informe.Elementos, func(e elementoAccesible) bool { return e.Tipo != "Document" && e.Texto == texto })
	if i < 0 {
		t.Fatalf("no está %q en %s", texto, a.comoSeLee())
	}
	return i
}

// cambiaConFlechas dice si el desplegable del tipo se deja cambiar.
func cambiaConFlechas(a *panelAccesible) bool {
	s := a.mando("tipo").(*ui.Selector)
	antes := s.Elegida
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	return s.Elegida != antes || len(a.tipo) > 0
}

const primerParrafo, trasLaFoto = "Este es el primer parrafo del informe.", "Y este va detras de la foto."

func TestEtiquetarDesdeElPanel(t *testing.T) {
	p, a, d, w := conAccesibilidad(t, informeConFotos())
	if !diceElPanel(p, "No está etiquetado, así que un lector de pantalla no puede recorrerlo") {
		t.Error("no dice que no está etiquetado")
	}
	s := a.mando("idioma").(*ui.Selector)
	if s.Opciones[s.Elegida] != "Español" {
		t.Errorf("propone etiquetarlo en %s", s.Opciones[s.Elegida])
	}
	if a.mando("titulo") != nil || a.haySinGuardar() {
		t.Error("sin etiquetar no se le cambia nada más")
	}
	fyne.DoAndWait(func() {
		s.AlElegir(slices.Index(s.Opciones, "Català"))
		a.rehacer()
	})
	if s := a.mando("idioma").(*ui.Selector); s.Opciones[s.Elegida] != "Català" || d.versiones("opaco-1") != 1 {
		t.Error("elegir el idioma no se queda, o ya lo guarda")
	}
	ahora(t, p, accionDe(t, p.panel.raiz, "Etiquetar el documento").AlPulsar)
	if !a.informe.Etiquetado || a.informe.Idioma != "ca" || p.Aviso != "Documento etiquetado. Repasa el orden y describe las imágenes." {
		t.Fatalf("queda %+v, y dice %q", a.informe, p.Aviso)
	}
	if hay, quiero := a.comoSeLee(), "H1(Informe anual) P("+primerParrafo+") Figure() P("+trasLaFoto+") Figure() P(La segunda hoja empieza aqui.) Figure()"; hay != quiero {
		t.Errorf("se lee %s", hay)
	}

	// Volver a etiquetar pierde lo corregido: se pregunta.
	otra := accionDe(t, p.panel.raiz, "Volver a etiquetar")
	fyne.DoAndWait(otra.AlPulsar)
	if d.versiones("opaco-1") != 2 || w.Canvas().Overlays().Top() == nil {
		t.Fatal("no lo pregunta")
	}
	fyne.DoAndWait(func() { pulsarElDe(t, w, "Volver a etiquetar") })
	alDia(t, p)
	if p.Error != "" || d.versiones("opaco-1") != 3 {
		t.Errorf("no lo vuelve a etiquetar: %q", p.Error)
	}
}

// Lo que se escribe se guarda al salir del campo, y solo si cambia algo.
func TestElTituloYElIdiomaSeGuardanAlSalir(t *testing.T) {
	p, a, d, w := yaEtiquetado(t, informeConFotos())
	titulo := a.mando("titulo").(*ui.Entrada)
	c := w.Canvas()
	ahora(t, p, func() {
		c.Focus(titulo)
		c.Focus(nil)
	})
	if d.versiones("opaco-1") != 2 {
		t.Fatal("sin escribir nada se guarda")
	}
	fyne.DoAndWait(func() {
		c.Focus(titulo)
		test.Type(titulo, "Memoria")
	})
	if d.versiones("opaco-1") != 2 || !p.HayRespuestas() {
		t.Error("se guarda a cada letra, o no se sabe que falta")
	}
	ahora(t, p, func() { c.Focus(nil) })
	if a.informe.Titulo != "Memoria" || d.versiones("opaco-1") != 3 || p.Aviso != p.t("pdf.access.saved") {
		t.Errorf("queda %q en %d versiones", a.informe.Titulo, d.versiones("opaco-1"))
	}
	if a.mando("titulo") != fyne.CanvasObject(titulo) {
		t.Error("el campo es otro: se perdería lo que se escribe mientras se guarda")
	}
	// Intro lo guarda sin salir.
	ahora(t, p, func() {
		c.Focus(titulo)
		test.Type(titulo, " ")
		titulo.PonerTexto("Memoria de 2026")
		titulo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	})
	if a.informe.Titulo != "Memoria de 2026" || c.Focused() != fyne.Focusable(titulo) {
		t.Errorf("con Intro queda %q", a.informe.Titulo)
	}
	// Dejarlo como estaba no es un cambio.
	n := d.versiones("opaco-1")
	ahora(t, p, func() {
		titulo.PonerTexto("Memoria de 2026 ")
		c.Focus(nil)
	})
	if d.versiones("opaco-1") != n || p.HayRespuestas() {
		t.Error("lo guarda aunque diga lo mismo")
	}
	s := a.mando("idioma").(*ui.Selector)
	ahora(t, p, func() { s.AlElegir(slices.Index(s.Opciones, "Français")) })
	if a.informe.Idioma != "fr" {
		t.Errorf("el idioma queda en %q", a.informe.Idioma)
	}
	// Si dice uno que no se ofrece, sale el primero.
	if x := idiomasDeDocumento("es-MX"); x[0] != (idiomaDeDocumento{"es-MX", "Español (es-MX)"}) || len(x) != len(idiomasDeDocumento(""))+1 {
		t.Errorf("de es-MX ofrece %v", x[0])
	}
}

func TestLoQueFaltaLlevaASuSitio(t *testing.T) {
	p, a, _, w := yaEtiquetado(t, informeConFotos())
	grupo := a.mando("grupo imagenSinAlternativo").(*filaDeProblema)
	if grupo.Nombre != "Imágenes sin texto alternativo · 3" || a.mando("imagenSinAlternativo 0") != nil {
		t.Fatalf("dice %q", grupo.Nombre)
	}
	if a.mando("grupo sinTitulo") != nil {
		t.Error("lo que es de todo el documento se despliega, y no hay nada que enseñar")
	}
	fyne.DoAndWait(func() {
		w.Canvas().Focus(grupo)
		grupo.AlPulsar()
	})
	if w.Canvas().Focused() != fyne.Focusable(grupo) {
		t.Error("al desplegarlo se pierde el teclado")
	}
	tercero := a.mando("imagenSinAlternativo 2").(*filaAccesible)
	if tercero.Nombre != "Página 2" {
		t.Errorf("la tercera dice %q", tercero.Nombre)
	}
	fyne.DoAndWait(tercero.AlPulsar)
	if e := a.informe.Elementos[a.elegido]; e.Pagina != 1 || e.Tipo != "Figure" || p.PaginaActual != 2 {
		t.Errorf("va a %+v, en la página %d", e, p.PaginaActual)
	}
	if w.Canvas().Focused() != a.mando("alt").(fyne.Focusable) {
		t.Error("no se puede escribir ya la descripción")
	}

	// El título, que falta, lleva a su campo; con él, solo falta que se anuncie.
	fyne.DoAndWait(a.mando("arreglo sinTitulo").(*Accion).AlPulsar)
	if w.Canvas().Focused() != a.mando("titulo").(fyne.Focusable) {
		t.Error("no va al campo del título")
	}
	ahora(t, p, func() {
		a.mando("titulo").(*ui.Entrada).PonerTexto("Memoria")
		a.guardar(nil)
	})
	if a.mando("arreglo sinTitulo") != nil {
		t.Error("con título sigue faltando")
	}
	sinAnunciar := *a.informe
	sinAnunciar.Problemas = []motor.ProblemaAccesible{{Codigo: "sinTitulo", Pagina: -1}, {Codigo: "tituloSaltado", Pagina: 0, Elemento: "0.1", Detalle: "H3"}}
	fyne.DoAndWait(func() { a.poner(&sinAnunciar); a.rehacer() })
	if b := a.mando("arreglo sinTitulo").(*Accion); b.Texto != p.t("pdf.apply") {
		t.Errorf("ofrece %q", b.Texto)
	}
	var objs []fyne.CanvasObject
	todos(w.Content(), func(o fyne.CanvasObject) { objs = append(objs, o) })
	if !dice(objs, "Tiene título, pero al abrirlo se anuncia el nombre del fichero") {
		t.Error("no dice que lo que falta es anunciarlo")
	}
	fyne.DoAndWait(a.mando("grupo tituloSaltado").(*filaDeProblema).AlPulsar)
	if x := a.mando("tituloSaltado 0").(*filaAccesible); x.Nombre != "Página 1 · "+primerParrafo+". Título 3" {
		t.Errorf("dice %q", x.Nombre)
	}
	ahora(t, p, a.mando("arreglo sinTitulo").(*Accion).AlPulsar)
	if len(a.informe.Problemas) == 0 || a.informe.Problemas[0].Codigo == "sinTitulo" {
		t.Errorf("queda %+v", a.informe.Problemas)
	}
}

func TestDescribirLasImagenes(t *testing.T) {
	p, a, d, w := yaEtiquetado(t, informeConFotos())
	siguiente := func() { a.mando("siguiente").(*Accion).AlPulsar() }
	escribir := func(s string) {
		x := a.mando("alt").(*ui.AreaTexto)
		if w.Canvas().Focused() != fyne.Focusable(x) {
			t.Error("no se está escribiendo la descripción")
		}
		test.Type(x, s)
	}
	// Va a la que viene detrás y, desde la última, vuelve a la primera.
	for _, x := range [][2]int{{4, 5}, {5, 7}, {7, 3}} {
		fyne.DoAndWait(func() { a.elegir(x[0], true); siguiente() })
		if a.elegido != x[1] {
			t.Errorf("de la %d va a la %d", x[0], a.elegido)
		}
	}
	fyne.DoAndWait(func() { a.elegir(2, true); siguiente(); escribir("Una foto") })
	if f := a.lista.filas[a.elegido]; f.texto != "Una foto" {
		t.Errorf("en la lista dice %q", f.texto)
	}
	ahora(t, p, siguiente)
	if d.versiones("opaco-1") != 3 || a.mando("alt").(*ui.AreaTexto).Texto() != "" {
		t.Error("no guarda la de antes, o la escribe en esta")
	}
	fyne.DoAndWait(func() { escribir("Otra") })
	ahora(t, p, siguiente)
	if p.PaginaActual != 2 || a.mando("siguiente") != nil {
		t.Errorf("la tercera es la última: página %d", p.PaginaActual)
	}
	// Ctrl+Intro la guarda sin salir.
	ahora(t, p, func() {
		escribir("Y la ultima")
		a.mando("alt").(*ui.AreaTexto).TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyReturn, Modifier: fyne.KeyModifierControl})
	})
	if hay := a.comoSeLee(); strings.Count(hay, "Figure(Una foto)")+strings.Count(hay, "Figure(Otra)")+strings.Count(hay, "Figure(Y la ultima)") != 3 {
		t.Errorf("se lee %s", hay)
	}
	if a.deArriba.puestos["grupo imagenSinAlternativo"] != nil {
		t.Error("sigue diciendo que faltan")
	}
	// Lo que no cabe no se escribe.
	fyne.DoAndWait(func() { a.mando("alt").(*ui.AreaTexto).PonerTexto(strings.Repeat("a", letrasDeAlternativo+5)) })
	if n := len(a.como(a.elegido).Alt); n != letrasDeAlternativo {
		t.Errorf("deja escribir %d letras", n)
	}
	// Dejarla como estaba no es un cambio, y borrarla la quita.
	fyne.DoAndWait(func() { a.mando("alt").(*ui.AreaTexto).PonerTexto("Y la ultima ") })
	if a.haySinGuardar() {
		t.Error("dice que hay algo que guardar")
	}
	ahora(t, p, func() {
		a.mando("alt").(*ui.AreaTexto).PonerTexto("")
		w.Canvas().Focus(nil)
	})
	if e := a.informe.Elementos[a.elegido]; e.Alt != "" || a.sinDescribir() != -1 {
		t.Errorf("queda %q", e.Alt)
	}
}

func TestCambiarElTipo(t *testing.T) {
	p, a, d, _ := yaEtiquetado(t, informeConFotos())
	fyne.DoAndWait(func() { a.elegir(a.elDe(t, trasLaFoto), true) })
	s := a.mando("tipo").(*ui.Selector)
	if s.Opciones[s.Elegida] != "Párrafo" || a.mando("alt") != nil {
		t.Fatalf("es %s", s.Opciones[s.Elegida])
	}
	// Con las flechas se pasa por varios, y solo se guarda en el que se queda.
	ahora(t, p, func() {
		for _, x := range []string{"Título 1", "Título 2", "Título 3"} {
			s.AlElegir(slices.Index(s.Opciones, x))
		}
	})
	if hay := a.comoSeLee(); !strings.Contains(hay, "H3("+trasLaFoto+")") || d.versiones("opaco-1") != 3 {
		t.Errorf("se lee %s, en %d versiones", hay, d.versiones("opaco-1"))
	}
	if e := a.informe.Elementos[a.elegido]; e.Texto != trasLaFoto {
		t.Errorf("ahora mira %+v", e)
	}
	// Volver al que tenía no es un cambio.
	ahora(t, p, func() {
		s.AlElegir(slices.Index(s.Opciones, "Título 1"))
		s.AlElegir(slices.Index(s.Opciones, "Título 3"))
	})
	if d.versiones("opaco-1") != 3 {
		t.Error("guarda lo que ya había")
	}
	fyne.DoAndWait(func() { a.elegir(0, true) })
	if cambiaConFlechas(a) {
		t.Error("el tipo del documento se deja cambiar")
	}
}

// Subir, bajar y quitar cambian los ID de los demás: se sigue en el mismo y nadie recibe lo de otro.
func TestMoverYQuitarSiguenEnElMismo(t *testing.T) {
	p, a, _, w := yaEtiquetado(t, informeConFotos())
	arriba, abajo := &desktop.CustomShortcut{KeyName: fyne.KeyUp, Modifier: fyne.KeyModifierAlt}, &desktop.CustomShortcut{KeyName: fyne.KeyDown, Modifier: fyne.KeyModifierAlt}
	fila := func() *filaDeLista { return w.Canvas().Focused().(*filaDeLista) }
	fyne.DoAndWait(func() {
		a.elegir(a.elDe(t, trasLaFoto), true)
		a.lista.enfocar(a.elegido)
	})
	ahora(t, p, func() { fila().TypedShortcut(arriba) })
	if hay, quiero := a.comoSeLee(), "H1(Informe anual) P("+primerParrafo+") P("+trasLaFoto+") Figure() Figure()"; !strings.HasPrefix(hay, quiero) {
		t.Fatalf("se lee %s", hay)
	}
	// El teclado sigue en su fila: la siguiente pulsación mueve el mismo.
	ahora(t, p, func() { fila().TypedShortcut(arriba) })
	if hay, quiero := a.comoSeLee(), "H1(Informe anual) P("+trasLaFoto+") P("+primerParrafo+")"; !strings.HasPrefix(hay, quiero) || a.informe.Elementos[a.elegido].Texto != trasLaFoto {
		t.Fatalf("se lee %s, y mira %+v", hay, a.informe.Elementos[a.elegido])
	}
	ahora(t, p, func() { fila().TypedShortcut(abajo) })
	// Lo mismo con sus botones, que no sueltan el teclado.
	b := a.mando("common.moveDown").(*ui.BotonIcono)
	ahora(t, p, func() {
		w.Canvas().Focus(b)
		b.AlPulsar()
		// Mientras no se sepa cuáles son los ID no se toca nada más.
		if !b.Disabled() || cambiaConFlechas(a) {
			t.Error("deja seguir cambiando a ciegas")
		}
	})
	if hay, quiero := a.comoSeLee(), "H1(Informe anual) P("+primerParrafo+") Figure() P("+trasLaFoto+")"; !strings.HasPrefix(hay, quiero) || w.Canvas().Focused() != fyne.Focusable(b) {
		t.Fatalf("se lee %s", hay)
	}
	fyne.DoAndWait(func() { a.elegir(1, true) })
	if !a.mando("common.moveUp").(*ui.BotonIcono).Disabled() || a.mando("common.moveDown").(*ui.BotonIcono).Disabled() {
		t.Error("el primero solo se puede bajar")
	}
	// Una descripción a medias va con el cambio de sitio de otro.
	fyne.DoAndWait(func() {
		a.elegir(slices.IndexFunc(a.informe.Elementos, seDescribe), true)
		test.Type(a.mando("alt").(*ui.AreaTexto), "La portada")
	})
	ahora(t, p, func() { a.mover(-1) })
	if hay, quiero := a.comoSeLee(), "H1(Informe anual) Figure(La portada) P("+primerParrafo+")"; !strings.HasPrefix(hay, quiero) {
		t.Fatalf("se lee %s", hay)
	}
	// Quitarla la deja sin leer, y se pasa al que venía detrás.
	ahora(t, p, a.mando("adorno").(*Accion).AlPulsar)
	if hay, quiero := a.comoSeLee(), "H1(Informe anual) P("+primerParrafo+") P("+trasLaFoto+")"; !strings.HasPrefix(hay, quiero) || a.informe.Elementos[a.elegido].Texto != primerParrafo {
		t.Fatalf("se lee %s, y mira %+v", hay, a.informe.Elementos[a.elegido])
	}
}

// Dos celdas vacías no se distinguen por su sitio: la que se mueve es la que queda elegida.
func TestMoverUnaCeldaVaciaEntreVacias(t *testing.T) {
	tabla := ""
	for x := 50; x <= 450; x += 100 {
		tabla += fmt.Sprintf("%d 660 m %d 720 l S\n", x, x)
	}
	for y := 660; y <= 720; y += 20 {
		tabla += fmt.Sprintf("50 %d m 450 %d l S\n", y, y)
	}
	for i, fila := range [][]string{{"Pais", "Capital", "Moneda", "Habitantes"}, {"Francia", "", "", "2.100"}, {"Italia", "Roma", "Euro", "2.800"}} {
		for j, s := range fila {
			if s != "" {
				tabla += letras(10, 55+100*j, 705-20*i, s)
			}
		}
	}
	p, a, _, _ := yaEtiquetado(t, pdfDeHojas(tabla))
	i := a.elDe(t, "Francia") + 1
	if !strings.Contains(a.comoSeLee(), "TD(Francia) TD() TD() TD(2.100)") {
		t.Fatalf("se lee %s", a.comoSeLee())
	}
	fyne.DoAndWait(func() { a.elegir(i, true) })
	ahora(t, p, func() { a.mover(1) })
	if a.elegido != i+1 {
		t.Errorf("mira el %d y era el %d", a.elegido, i+1)
	}
	if a.mando("adorno") != nil {
		t.Error("una celda se deja quitar, y su fila dejaría de cuadrar")
	}
}

// Lo que se escribe mientras se guarda lo anterior se guarda después, y nada vuelve atrás.
func TestLoEscritoMientrasSeGuarda(t *testing.T) {
	p, a, d, _ := yaEtiquetado(t, informeConFotos())
	ahora(t, p, func() {
		a.titulo = new("Uno")
		a.guardar(func(bool) {
			if hay := valorDe(a.titulo, a.informe.Titulo); hay != "Uno" {
				t.Errorf("recién guardado enseña %q", hay)
			}
		})
		a.idioma = new("fr")
		a.guardarPronto()
	})
	if a.informe.Titulo != "Uno" || a.informe.Idioma != "fr" || d.versiones("opaco-1") != 4 {
		t.Errorf("queda %q en %s, en %d versiones", a.informe.Titulo, a.informe.Idioma, d.versiones("opaco-1"))
	}
}

// Con otro panel delante se acaba de guardar lo que quedaba.
func TestLoPendienteSeGuardaConOtroPanel(t *testing.T) {
	p, a, d, _ := yaEtiquetado(t, informeConFotos())
	ahora(t, p, func() {
		a.titulo = new("Uno")
		a.guardar(nil)
		a.enCola(func() { a.idioma = new("fr"); a.guardar(nil) })
		p.abrirPanel(PanelPaginas)
	})
	if a.informe.Idioma != "fr" || d.versiones("opaco-1") != 4 {
		t.Errorf("queda en %s, en %d versiones", a.informe.Idioma, d.versiones("opaco-1"))
	}
}

// Si el elemento ya no está, las que se leyeron no valen y se leen las que hay.
func TestSiYaNoEstaSeVuelveALeer(t *testing.T) {
	p, a, _, _ := yaEtiquetado(t, informeConFotos())
	fyne.DoAndWait(func() {
		a.informe.Elementos[3].ID = "9999"
		a.indice["9999"] = 3
		a.elegir(3, false)
		a.alt["9999"] = "Una foto"
		a.guardar(nil)
	})
	hasta(t, func() bool { return p.Error != "" && !a.leyendo && !a.guardando && len(a.cola) == 0 })
	if a.informe.Elementos[3].ID == "9999" || a.elegido != 3 {
		t.Errorf("mira el %d, que es %+v", a.elegido, a.informe.Elementos[3])
	}
}

// Si el documento cambia mientras se lee, lo leído es de otro y se vuelve a leer.
func TestSiCambiaMientrasSeLee(t *testing.T) {
	p, a, _, _ := yaEtiquetado(t, informeConFotos())
	fyne.DoAndWait(func() {
		a.leer()
		p.abrirPanel(PanelPaginas) // a la vista, se volvería a leer al pintarlo
		otro := *p.Contenido
		p.PonerContenido(&otro)
	})
	hasta(t, func() bool { return !a.leyendo })
	if a.de != p.Contenido {
		t.Error("se queda con lo de antes")
	}
}

// Mientras otra cosa cambia el documento se espera, y si entretanto se abre otro, no se hace.
func TestEsperaAQueAcabeOtroCambio(t *testing.T) {
	p, a, d, _ := yaEtiquetado(t, informeConFotos())
	fyne.DoAndWait(func() {
		p.Trabajando = true
		a.titulo = new("Uno")
		a.guardar(nil)
	})
	fyne.DoAndWait(func() {})
	if d.versiones("opaco-1") != 2 {
		t.Error("no espera")
	}
	ahora(t, p, func() { p.Trabajando = false })
	hasta(t, func() bool { return a.informe.Titulo == "Uno" })
	alDia(t, p)
	n := d.versiones("opaco-1")
	fyne.DoAndWait(func() {
		p.Trabajando = true
		a.titulo = new("Dos")
		a.guardar(nil)
		p.panel, p.Trabajando = NuevoPanelLateral(p.tv, p.Contenido), false
	})
	time.Sleep(50 * time.Millisecond)
	fyne.DoAndWait(func() {})
	if d.versiones("opaco-1") != n || len(a.cola) == 0 {
		t.Error("lo guarda en el que se ha abierto")
	}
}

// Otro cambio en el documento lo vuelve a leer, y lo elegido sigue siéndolo.
func TestOtroCambioNoPierdeLoElegido(t *testing.T) {
	p, a, _, _ := yaEtiquetado(t, informeConFotos())
	fyne.DoAndWait(func() { a.elegir(a.elDe(t, trasLaFoto), true) })
	hasta(t, func() bool { return p.imagenes[1] != nil })
	de, antes := a.de, p.imagenes[1]
	fyne.DoAndWait(func() { p.Aplicar(unaNota(), "", nil) })
	hasta(t, func() bool { return a.de != de })
	alDia(t, p)
	if p.Error != "" || a.informe.Elementos[a.elegido].Texto != trasLaFoto {
		t.Errorf("%q: mira %d", p.Error, a.elegido)
	}
	abierto(t, p)
	if p.imagenes[1] == antes {
		t.Error("la página se enseña como estaba")
	}
}

// Las etiquetas no cambian lo que se ve: la página no se vuelve a dibujar ni parpadea.
func TestGuardarLasEtiquetasNoVuelveADibujar(t *testing.T) {
	p, a, _, _ := yaEtiquetado(t, informeConFotos())
	hasta(t, func() bool { return p.imagenes[1] != nil })
	antes := p.imagenes[1]
	ahora(t, p, func() { a.titulo = new("Otro"); a.guardar(nil) })
	if p.imagenes[1] != antes || p.hojas[0].estado != HojaDibujada {
		t.Error("la vuelve a dibujar")
	}
}

// Un PDF firmado lo pregunta; que no deja el documento, y lo que se ve, como estaban.
func TestLasEtiquetasDeUnFirmadoPreguntan(t *testing.T) {
	p, a, d, w := conAccesibilidad(t, firmado(t))
	pulsar := func(texto string) {
		hasta(t, func() bool { return !p.Trabajando && w.Canvas().Overlays().Top() != nil })
		fyne.DoAndWait(func() { pulsarElDe(t, w, texto) })
		alDia(t, p)
	}
	fyne.DoAndWait(accionDe(t, p.panel.raiz, "Etiquetar el documento").AlPulsar)
	pulsar(p.t("ui.cancel"))
	if a.informe.Etiquetado || d.versiones("opaco-1") != 1 || a.mando("etiquetar").(*Accion).Inerte {
		t.Fatal("ha dicho que no, y algo ha cambiado")
	}
	fyne.DoAndWait(accionDe(t, p.panel.raiz, "Etiquetar el documento").AlPulsar)
	pulsar(p.t("pdf.signatures.invalidate.apply"))
	if !a.informe.Etiquetado {
		t.Errorf("no se etiqueta: %q", p.Error)
	}
	// Decir que no a guardar lo escrito lo deja como estaba, y no lo vuelve a preguntar.
	fyne.DoAndWait(func() { a.titulo = new("Otro"); a.guardar(nil) })
	pulsar(p.t("ui.cancel"))
	if a.haySinGuardar() || a.informe.Titulo == "Otro" || d.versiones("opaco-1") != 2 {
		t.Errorf("queda %q", a.informe.Titulo)
	}
}

func TestDecirQueNoOlvidaLoEscrito(t *testing.T) {
	p, a, _, _ := yaEtiquetado(t, informeConFotos())
	c := motor.CambiosDeEtiquetas{Titulo: new("Uno")}
	fyne.DoAndWait(func() {
		a.titulo, a.idioma = new("Uno "), new("fr")
		a.alt["0.2"], a.tipo["0.1"] = "una", "H2"
		c.Elementos = []motor.CambioDeElemento{{ID: "0.2", Alt: new("una")}}
		a.olvidar(c)
	})
	// Lo que no iba en ese cambio sigue por guardar.
	if a.titulo != nil || a.idioma == nil || len(a.alt) != 0 || a.tipo["0.1"] != "H2" {
		t.Errorf("queda %v %v %v %v", a.titulo, a.idioma, a.alt, a.tipo)
	}
	fyne.DoAndWait(a.descartar)
	if p.HayRespuestas() {
		t.Error("descartarlo deja algo")
	}
}

// Lo que se escribe mientras otro cambio va de camino es de ese elemento, y no del que se queda
// con su ID.
func TestLoEscritoSigueASuElemento(t *testing.T) {
	_, a, _ := conInforme(t, arbol("Document/ Figure/ P a/ Figure"))
	a.informe.Elementos[2].Caja, a.informe.Elementos[3].Caja = Rect{60, 300, 200, 320}, Rect{60, 100, 200, 220}
	ahora := arbol("Document/ P nuevo/ Figure/ P a/ Figure")
	ahora.Elementos[3].Caja, ahora.Elementos[4].Caja = Rect{60, 300, 200, 320}, Rect{60, 100, 200, 220}
	fyne.DoAndWait(func() {
		a.alt["e3"], a.tipo["e2"] = "La segunda", "H1"
		a.poner(ahora)
	})
	if len(a.alt) != 1 || a.alt["e4"] != "La segunda" || a.tipo["e3"] != "H1" {
		t.Errorf("queda %v y %v", a.alt, a.tipo)
	}
	// De varios en el mismo sitio, el que estaba más cerca.
	fyne.DoAndWait(func() {
		a.poner(arbol("Document/ P a/ P b/ P c"))
		a.elegir(2, false)
		a.poner(arbol("Document/ P a/ P b/ P c"))
	})
	if a.elegido != 2 {
		t.Errorf("mira el %d", a.elegido)
	}
}

// Reconocer el texto de un escaneo es de las herramientas, y sin servidor no lo hay.
func TestUnaPaginaSinTextoLlevaAReconocerlo(t *testing.T) {
	inf := &motor.InformeDeAccesibilidad{Problemas: []motor.ProblemaAccesible{{Codigo: "paginaSinTexto", Pagina: 1}}}
	p, a, _ := conInforme(t, inf)
	if a.mando("arreglo paginaSinTexto") != nil {
		t.Error("lo ofrece sin servidor")
	}
	// Un sitio sin elemento lleva a su página.
	fyne.DoAndWait(a.mando("grupo paginaSinTexto").(*filaDeProblema).AlPulsar)
	fyne.DoAndWait(a.mando("paginaSinTexto 0").(*filaAccesible).AlPulsar)
	if p.PaginaActual != 2 || a.elegido != -1 {
		t.Errorf("va a la %d", p.PaginaActual)
	}
	p, _, listo := abrirFormulario(t, &motorDeRelleno{})
	p.abrirPanel(PanelAccesibilidad)
	esperarRed(t, listo)
	a = p.panel.accesibleP
	fyne.DoAndWait(func() { a.poner(inf); a.rehacer() })
	if b := a.mando("arreglo paginaSinTexto").(*Accion); b.Texto != p.t("pdf.tools.ocr") {
		t.Errorf("ofrece %q", b.Texto)
	}
	fyne.DoAndWait(a.mando("arreglo paginaSinTexto").(*Accion).AlPulsar)
	if p.dialogo == nil {
		t.Error("no abre las herramientas")
	}
}

// Volver atrás devuelve de los saltos, como el de una búsqueda; elegir no lo es.
func TestElegirNoEsUnSalto(t *testing.T) {
	p, a, _, _ := yaEtiquetado(t, pdfDeHojas(letras(12, 60, 700, "Uno"), "", "", letras(12, 60, 700, "Cuatro")))
	fyne.DoAndWait(func() { a.elegir(a.elDe(t, "Cuatro"), true) })
	if p.PaginaActual != 4 || len(p.rastro.atras) != 0 {
		t.Errorf("en la %d, y atrás %v", p.PaginaActual, p.rastro.atras)
	}
	fyne.DoAndWait(func() { p.verZona(0, Rect{60, 700, 90, 712}, true) })
	if p.PaginaActual != 1 || !slices.Equal(p.rastro.atras, []int{4}) {
		t.Errorf("en la %d, y atrás %v", p.PaginaActual, p.rastro.atras)
	}
}

// Un documento puede tener miles de sitios con lo mismo: se enseñan los primeros, y se dice.
func TestDeMuchosSitiosSeEnsenanLosPrimeros(t *testing.T) {
	inf := arbol("Document/ Figure")
	for range sitiosDeProblema + 50 {
		inf.Problemas = append(inf.Problemas, motor.ProblemaAccesible{Codigo: "imagenSinAlternativo", Elemento: "e1"})
	}
	p, a, _ := conInforme(t, inf)
	fyne.DoAndWait(a.mando("grupo imagenSinAlternativo").(*filaDeProblema).AlPulsar)
	textos, _, _ := textosDelPanel(p)
	if a.mando("imagenSinAlternativo 199") == nil || a.mando("imagenSinAlternativo 200") != nil ||
		!slices.Contains(textos, "Solo se enseñan los primeros 200 elementos.") {
		t.Errorf("no se queda en 200 o no lo dice: %q", textos)
	}
}

// Si no se puede guardar se dice, y lo escrito sigue ahí para otra vez.
func TestSiNoSeGuardaLoEscritoSigue(t *testing.T) {
	antes := reposoDeEtiquetas
	reposoDeEtiquetas = 0
	defer func() { reposoDeEtiquetas = antes }()
	p, _, caja, _ := abrirConMotor(t, informeConFotos())
	p.Idioma = "es"
	fyne.DoAndWait(func() { p.abrirPanel(PanelAccesibilidad) })
	alDia(t, p)
	a := p.panel.accesibleP
	ahora(t, p, accionDe(t, p.panel.raiz, "Etiquetar el documento").AlPulsar)
	quieto := func() bool { return !p.Trabajando && !a.guardando && !a.leyendo && len(a.cola) == 0 }

	caja.falla = errors.New("sin sitio")
	fyne.DoAndWait(func() { a.siguiente(); test.Type(a.mando("alt").(*ui.AreaTexto), "Una foto"); a.guardar(nil) })
	hasta(t, func() bool { return quieto() && p.Error != "" })
	if !a.haySinGuardar() || a.mando("alt").(*ui.AreaTexto).Texto() != "Una foto" {
		t.Error("se ha perdido lo escrito")
	}
	// Un movimiento que falla no deja los mandos apagados.
	fyne.DoAndWait(func() { p.Error = ""; a.mover(1) })
	hasta(t, func() bool { return quieto() && p.Error != "" })
	if a.moviendo || a.mando("common.moveDown").(*ui.BotonIcono).Disabled() {
		t.Error("ya no se puede mover")
	}
	caja.falla = nil
	ahora(t, p, func() { a.guardar(nil) })
	if !strings.Contains(a.comoSeLee(), "Figure(Una foto)") {
		t.Errorf("se lee %s", a.comoSeLee())
	}
}

// Salir o guardar otra cosa cuenta con lo que falta por guardar aquí.
func TestLasEtiquetasSinGuardarNoSePierdenAlSalir(t *testing.T) {
	p, a, d, w := yaEtiquetado(t, informeConFotos())
	siguio := false
	fyne.DoAndWait(func() { a.titulo = new("Memoria"); p.PreguntarSiHayRespuestas(func() { siguio = true }) })
	if siguio || w.Canvas().Overlays().Top() == nil {
		t.Fatal("sale sin preguntar")
	}
	fyne.DoAndWait(func() { pulsarElDe(t, w, p.t("ui.cancel")) })
	// Ctrl+S las guarda.
	ahora(t, p, func() { p.guardarRelleno(nil) })
	if a.informe.Titulo != "Memoria" {
		t.Error("guardar no las guarda")
	}
	// Y otro cambio, antes de hacerse.
	fyne.DoAndWait(func() {
		a.alt[a.informe.Elementos[slices.IndexFunc(a.informe.Elementos, seDescribe)].ID] = "Una foto"
		p.Aplicar(unaNota(), "", nil)
	})
	hasta(t, func() bool { return !p.Trabajando && d.versiones("opaco-1") == 5 && len(p.Contenido.Anotaciones) == 1 })
	alDia(t, p)
	if !strings.Contains(a.comoSeLee(), "Figure(Una foto)") {
		t.Errorf("se lee %s", a.comoSeLee())
	}
	fyne.DoAndWait(func() { a.titulo = new("Nada"); p.PreguntarSiHayRespuestas(func() { siguio = true }) })
	fyne.DoAndWait(func() { pulsarElDe(t, w, p.t("pdf.fill.discard")) })
	if !siguio || a.haySinGuardar() {
		t.Error("descartar no deja seguir")
	}
}

// Un documento que no se deja cambiar se ve entero y no se toca.
func TestLasEtiquetasDeUnoDeSoloLectura(t *testing.T) {
	p, a, d, _ := yaEtiquetado(t, informeConFotos())
	fyne.DoAndWait(func() {
		p.Contenido.Permisos = Permisos{SoloConClaveDeDueno: true}
		a.elegir(slices.IndexFunc(a.informe.Elementos, seDescribe), true)
		a.rehacer()
	})
	for _, x := range []string{"reetiquetar", "arreglo sinTitulo", "siguiente", "adorno", "common.moveUp"} {
		if a.mando(x) != nil {
			t.Errorf("ofrece %s", x)
		}
	}
	a.mando("idioma").(*ui.Selector).TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if cambiaConFlechas(a) || a.idioma != nil {
		t.Error("deja elegir")
	}
	ahora(t, p, func() {
		test.Type(a.mando("alt").(*ui.AreaTexto), "Una foto")
		test.Type(a.mando("titulo").(*ui.Entrada), "Un título")
		a.mover(1)
	})
	if d.versiones("opaco-1") != 2 || len(a.lista.filas) == 0 {
		t.Error("lo ha cambiado, o no enseña la lista")
	}
}

// Si no se puede leer se dice, y se puede volver a intentar.
func TestSiNoSeLeeSeReintenta(t *testing.T) {
	p, a, _, _ := yaEtiquetado(t, informeConFotos())
	fyne.DoAndWait(func() { a.informe, a.fallo = nil, "No se ha podido"; a.rehacer() })
	if !diceElPanel(p, "No se ha podido") {
		t.Fatal("no lo dice")
	}
	ahora(t, p, accionDe(t, p.panel.raiz, p.t("pdf.retry")).AlPulsar)
	if a.fallo != "" || a.informe == nil {
		t.Error("no lo vuelve a leer")
	}
}
