// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// comoIndice lee un índice escrito como en testdata/visor.json: «.a+@3».
func comoIndice(lista string) []Marcador {
	palabras := strings.Fields(lista)
	ms := make([]Marcador, len(palabras))
	for i, p := range palabras {
		nombre, pagina, _ := strings.Cut(strings.TrimLeft(p, "."), "@")
		n, _ := strconv.Atoi(pagina)
		ms[i] = Marcador{
			Titulo: strings.TrimSuffix(nombre, "+"), Abierto: strings.HasSuffix(nombre, "+"),
			Pagina: n - 1, Nivel: len(p) - len(strings.TrimLeft(p, ".")),
		}
	}
	return ms
}

func comoLista(ms []Marcador, conPagina bool) string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = strings.Repeat(".", m.Nivel) + m.Titulo
		if m.Abierto {
			out[i] += "+"
		}
		if conPagina {
			out[i] += "@" + strconv.Itoa(m.Pagina+1)
		}
	}
	return strings.Join(out, " ")
}

// Los casos de testdata/visor.json, los mismos que pasa la web (visor.test.ts).
func TestElArbolDelIndiceEsElDeLaWeb(t *testing.T) {
	c := leerCasosDelVisor(t).Indice
	if len(c.Cambios)*len(c.Soltar)*len(c.SeVen)*len(c.Pagina) == 0 {
		t.Fatal("no se leen los casos")
	}
	hacer := func(que string, ms []Marcador, i int) ([]Marcador, int, bool) {
		switch {
		case que == "subir":
			return moverMarcador(ms, i, -1)
		case que == "bajar":
			return moverMarcador(ms, i, 1)
		case que == "quitar":
			return quitarMarcador(ms, i), i, true
		case strings.HasPrefix(que, "anadir "):
			n, _ := strconv.Atoi(que[len("anadir "):])
			quedan, va := anadirMarcador(ms, Marcador{Titulo: "N", Pagina: n - 1})
			return quedan, va, true
		}
		quedan, puede := sangrarMarcador(ms, i, map[string]int{"sangrar": 1, "sacar": -1}[que])
		return quedan, i, puede
	}
	for _, x := range c.Cambios {
		antes := comoIndice(x.Lista)
		copia := slices.Clone(antes)
		quedan, va, puede := hacer(x.Hacer, antes, x.I)
		que := fmt.Sprintf("%s %d en «%s»", x.Hacer, x.I, x.Lista)
		if puede != (x.Queda != nil) {
			t.Errorf("%s: se puede %v", que, puede)
			continue
		}
		if sale := comoLista(quedan, strings.HasPrefix(x.Hacer, "anadir")); puede && (sale != *x.Queda || va != x.Va) {
			t.Errorf("%s: %q %d; quería %q %d", que, sale, va, *x.Queda, x.Va)
		}
		if !reflect.DeepEqual(antes, copia) {
			t.Errorf("%s cambia el que había", que)
		}
	}
	for _, x := range c.Soltar {
		antes := comoIndice(x.Lista)
		copia := slices.Clone(antes)
		quedan, va, puede := soltarMarcador(antes, x.I, x.En, parteDeFila(x.Parte), x.Nivel)
		que := fmt.Sprintf("soltar el %d %s del %d (%d) en «%s»", x.I, x.Parte, x.En, x.Nivel, x.Lista)
		if puede != (x.Queda != nil) || puede && (comoLista(quedan, false) != *x.Queda || va != x.Va) {
			t.Errorf("%s: %q %d %v", que, comoLista(quedan, false), va, puede)
		}
		if !reflect.DeepEqual(antes, copia) {
			t.Errorf("%s cambia el que había", que)
		}
	}
	for _, x := range c.SeVen {
		ms := comoIndice(x.Lista)
		if son := losQueSeVen(ms, func(i int) bool { return ms[i].Abierto }); fmt.Sprint(son) != fmt.Sprint(x.Son) {
			t.Errorf("de «%s» se ven %v; quería %v", x.Lista, son, x.Son)
		}
	}
	for _, x := range c.Pagina {
		if es := marcadorDeLaPagina(comoIndice(x.Lista), x.Pagina-1); es != x.Es {
			t.Errorf("en la página %d de «%s» es %d; quería %d", x.Pagina, x.Lista, es, x.Es)
		}
	}
	// El motor no admite más.
	hondo := make([]Marcador, 0, nivelesDeIndice+2)
	for n := range nivelesDeIndice {
		hondo = append(hondo, Marcador{Nivel: n})
	}
	if _, puede := sangrarMarcador(append(hondo, Marcador{Nivel: 1}, Marcador{Nivel: 1}), nivelesDeIndice+1, 1); !puede {
		t.Error("no se sangra uno que cabe")
	}
	if _, puede := sangrarMarcador(append(hondo, Marcador{Nivel: nivelesDeIndice - 1}), nivelesDeIndice, 1); puede {
		t.Error("se sangra más de lo que admite el motor")
	}
	if _, _, puede := soltarMarcador(append(hondo, Marcador{}), nivelesDeIndice, nivelesDeIndice-1, dentroDeLaFila, 0); puede {
		t.Error("se suelta más hondo de lo que admite el motor")
	}
}

// conIndice es un documento de cuatro páginas con de todo en su índice: «Uno», rojo y en negrita,
// plegado con dos dentro; «Dos», desplegado, con una web, un correo y otro documento; y uno que no
// lleva a ningún sitio.
func conIndice() []byte {
	pagina := "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>"
	return pdfDeObjetos([]string{
		"<< /Type /Catalog /Pages 2 0 R /Outlines 7 0 R /Dests << /dos [6 0 R /Fit] >> >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R 6 0 R] /Count 4 >>",
		pagina, pagina, pagina, pagina,
		"<< /Type /Outlines /First 8 0 R /Last 15 0 R /Count 6 >>",
		"<< /Title (Uno) /Parent 7 0 R /Next 11 0 R /First 9 0 R /Last 10 0 R /Count -2 /Dest [3 0 R /XYZ 0 792 0] /F 2 /C [0.8 0.2 0.2] >>",
		"<< /Title (Uno.a) /Parent 8 0 R /Next 10 0 R /Dest [4 0 R /Fit] /F 1 >>",
		"<< /Title (Uno.b) /Parent 8 0 R /Prev 9 0 R /Dest [5 0 R /Fit] /F 3 >>",
		"<< /Title (Dos) /Parent 7 0 R /Prev 8 0 R /Next 15 0 R /First 12 0 R /Last 14 0 R /Count 3 /Dest /dos >>",
		"<< /Title (Web) /Parent 11 0 R /Next 13 0 R /A << /S /URI /URI (https://example.org/a) >> >>",
		"<< /Title (Correo) /Parent 11 0 R /Prev 12 0 R /Next 14 0 R /A << /S /URI /URI (mailto:ana@example.org) >> >>",
		"<< /Title (Fuera) /Parent 11 0 R /Prev 13 0 R /A << /S /GoToR /F (otro.pdf) /D [0 /Fit] >> >>",
		"<< /Title (Nada) /Parent 7 0 R /Prev 11 0 R >>",
	})
}

// TestUnCapituloSinTituloSeVe, con lo que lleva dentro, y al guardar no se pierde.
func TestUnCapituloSinTituloSeVe(t *testing.T) {
	p, d, w := abrirDeVerdad(t, bytes.Replace(conIndice(), []byte("(Dos)"), []byte("()   "), 1))
	fyne.DoAndWait(func() { p.abrirPanel(PanelIndice) })
	if hay, _ := enElIndice(p); strings.Join(hay, " ") != ">Uno Sin título Web Correo Fuera Nada" || plegarDe(t, p, "Sin título") == nil {
		t.Errorf("se ve %q", hay)
	}
	e := &editorDePrueba{t, p, d, w}
	e.pulsar("Editar índice")
	if hay := comoLista(e.guardado(), false); hay != "Uno .Uno.a .Uno.b + .Web .Correo .Fuera Nada" {
		t.Errorf("se guarda %q", hay)
	}
}

func conPanelDeIndice(t *testing.T) (*Pantalla, *driveDePrueba, fyne.Window) {
	t.Helper()
	p, d, w := abrirDeVerdad(t, conIndice())
	fyne.DoAndWait(func() { p.abrirPanel(PanelIndice) })
	return p, d, w
}

// enElIndice son las filas que se ven en lectura, de arriba abajo; la de lo que se mira, con un «>».
func enElIndice(p *Pantalla) (nombres []string, filas map[string]*filaIndice) {
	filas = map[string]*filaIndice{}
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if f, es := o.(*filaIndice); es {
			filas[f.m.Titulo] = f
			if f.actual {
				nombres = append(nombres, ">"+f.m.Titulo)
			} else {
				nombres = append(nombres, f.m.Titulo)
			}
		}
	})
	return nombres, filas
}

func plegarDe(t *testing.T, p *Pantalla, titulo string) *ui.BotonIcono {
	t.Helper()
	var b *ui.BotonIcono
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if x, es := o.(*ui.BotonIcono); es && x.Rotulo == "Lo que cuelga de «"+titulo+"»" {
			b = x
		}
	})
	if b == nil {
		t.Fatalf("«%s» no se pliega", titulo)
	}
	return b
}

func TestElIndiceSePliegaYSenalaDondeSeEsta(t *testing.T) {
	p, _, w := conPanelDeIndice(t)
	ve := func(cuando, quiere string) {
		t.Helper()
		if hay, _ := enElIndice(p); strings.Join(hay, " ") != quiere {
			t.Errorf("%s se ve %q; quería %q", cuando, hay, quiere)
		}
	}
	pulsa := func(b *ui.BotonIcono) { fyne.DoAndWait(func() { w.Canvas().Focus(b); b.Tapped(nil) }) }
	ve("al abrirlo", ">Uno Dos Web Correo Fuera Nada")
	fyne.DoAndWait(func() { p.IrA(3) })
	// El de esa página está plegado: se señala el capítulo que lo lleva dentro.
	ve("en la tercera", ">Uno Dos Web Correo Fuera Nada")
	if plegarDe(t, p, "Uno").Icono != iconos.ChevronDerecha {
		t.Error("la flecha no dice que está plegado")
	}
	pulsa(plegarDe(t, p, "Uno"))
	ve("al desplegarlo", "Uno Uno.a >Uno.b Dos Web Correo Fuera Nada")
	if plegarDe(t, p, "Uno").Icono != iconos.ChevronAbajo {
		t.Error("la flecha no dice que está desplegado")
	}
	if w.Canvas().Focused() != fyne.Focusable(plegarDe(t, p, "Uno")) {
		t.Error("al desplegarlo se pierde el teclado")
	}
	pulsa(plegarDe(t, p, "Dos"))
	fyne.DoAndWait(func() { p.IrA(4) })
	ve("en la cuarta", "Uno Uno.a Uno.b >Dos Nada")

	// Al volver a leerlo sigue igual, mientras sean los mismos.
	c := *p.Contenido
	c.Indice = slices.Clone(c.Indice)
	c.Indice[0].Color = ""
	fyne.DoAndWait(func() { p.panel.PonerContenido(&c) })
	ve("leído otra vez", "Uno Uno.a Uno.b >Dos Nada")
	botones, _ := panelAbierto(p)
	fyne.DoAndWait(botones["Plegar todo"][0].AlPulsar)
	ve("plegado", "Uno >Dos Nada")
	otro := c
	otro.Indice = c.Indice[1:]
	fyne.DoAndWait(func() { p.panel.PonerContenido(&otro) })
	ve("con otros", "Uno.a Uno.b >Dos Web Correo Fuera Nada")
	fyne.DoAndWait(func() { p.panel.PonerContenido(&c) })
	botones, _ = panelAbierto(p)
	fyne.DoAndWait(botones["Desplegar todo"][0].AlPulsar)
	ve("desplegado", "Uno Uno.a Uno.b >Dos Web Correo Fuera Nada")
	otro.Indice = c.Indice[1:3]
	fyne.DoAndWait(func() { p.panel.PonerContenido(&otro) })
	if botones, _ = panelAbierto(p); botones["Plegar todo"] != nil {
		t.Error("sin nada que plegar se ofrece plegarlo")
	}
}

func TestCadaMarcadorLlevaALoSuyoYSeVeComoLoDejoSuAutor(t *testing.T) {
	p, _, _ := conPanelDeIndice(t)
	a := &appQueAbre{App: fyne.CurrentApp()}
	fyne.SetCurrentApp(a)
	defer fyne.SetCurrentApp(a.App)
	fyne.DoAndWait(func() { plegarDe(t, p, "Uno").Tapped(nil) })
	_, filas := enElIndice(p)
	for titulo, letra := range map[string]ui.Peso{"Uno": ui.SemiNegrita, "Uno.a": ui.Cursiva, "Uno.b": ui.NegritaCursiva, "Dos": ui.Normal} {
		if hay := letraDelMarcador(filas[titulo].m); hay != letra || hay.Cara() == nil {
			t.Errorf("«%s» va con la letra %v", titulo, hay)
		}
	}
	for titulo, quiere := range map[string]string{
		"Uno": "Uno. Rojo. Página 1", "Dos": "Dos. Página 4",
		"Web":    "Web. Abrir https://example.org/a",
		"Correo": "Correo. Abrir ana@example.org",
		"Nada":   "Nada. " + p.t("pdf.outline.noTarget"),
		"Fuera":  "Fuera. " + p.t("pdf.outline.noTarget") + ". " + p.t("pdf.actions.doc.type.document"),
	} {
		if titulo == "Web" || titulo == "Correo" {
			quiere = titulo + ". " + p.tv("pdf.link.external", i18n.Vars{"url": quiere[strings.LastIndex(quiere, " ")+1:]})
		}
		if hay := filas[titulo].AccessibilityLabel(); hay != quiere {
			t.Errorf("se anuncia %q; quería %q", hay, quiere)
		}
	}
	// El punto de color va delante del título, y sin color no hay punto.
	r := func(titulo string) *filaIndiceRenderer { return filas[titulo].CreateRenderer().(*filaIndiceRenderer) }
	uno, dos := r("Uno"), r("Dos")
	if uno.punto.Hidden || !dos.punto.Hidden || uno.titulo.Position().X-dos.titulo.Position().X != ladoDelPunto+huecoDelPunto {
		t.Errorf("el punto: %v %v, y los títulos en %g y %g", uno.punto.Hidden, dos.punto.Hidden, uno.titulo.Position().X, dos.titulo.Position().X)
	}
	if uno.titulo.FontSource != ui.SemiNegrita.Cara() || r("Fuera").numero.Text != p.t("pdf.actions.doc.type.document") {
		t.Error("ni la letra ni lo que haría se pintan")
	}
	for _, f := range []string{"Dos", "Web", "Correo", "Fuera", "Nada"} {
		fyne.DoAndWait(func() { filas[f].Tapped(nil) })
	}
	if p.PaginaActual != 4 || len(a.abiertas) != 2 || a.abiertas[0] != "https://example.org/a" || !strings.HasPrefix(a.abiertas[1], "mailto:ana@example.org") {
		t.Errorf("se va a la %d y se abre %q", p.PaginaActual, a.abiertas)
	}
}

// TestElDeLoQueSeVeSeLlevaALaVista, y mientras sea el mismo la lista no se mueve.
func TestElDeLoQueSeVeSeLlevaALaVista(t *testing.T) {
	p, _, w := abrirDeVerdad(t, capitulos(3))
	ms := make([]Marcador, 0, 90)
	for i := range 90 {
		ms = append(ms, Marcador{Titulo: fmt.Sprint(i), Pagina: i / 30})
	}
	p.Contenido.Indice = ms
	w.Resize(fyne.NewSize(1280, 500))
	fyne.DoAndWait(func() { p.IrA(3); p.abrirPanel(PanelIndice) })
	seVe := func(cuando, titulo string) {
		t.Helper()
		_, filas := enElIndice(p)
		s, f := p.panel.desplazador, filas[titulo]
		if y := absoluta(f).Y - absoluta(s).Y; !f.actual || y < 0 || y+f.Size().Height > s.Size().Height {
			t.Errorf("%s «%s» está a %g de %g", cuando, titulo, y, s.Size().Height)
		}
	}
	seVe("al abrir el panel", "60")
	fyne.DoAndWait(func() { p.IrA(1) })
	seVe("al volver", "0")
	p.panel.desplazador.ScrollToBottom()
	abajo := p.panel.desplazador.Offset.Y
	fyne.DoAndWait(p.panel.Recomponer)
	if hay := p.panel.desplazador.Offset.Y; hay != abajo {
		t.Errorf("sin cambiar de página se mueve de %g a %g", abajo, hay)
	}
	// Con el editor abierto no se mueve, y al cerrarlo se vuelve a señalar.
	fyne.DoAndWait(func() { p.panel.editarIndice(ms, nil) })
	p.panel.desplazador.ScrollToBottom()
	abajo = p.panel.desplazador.Offset.Y
	fyne.DoAndWait(func() { p.IrA(2) })
	if hay := p.panel.desplazador.Offset.Y; hay != abajo {
		t.Errorf("editando se mueve de %g a %g", abajo, hay)
	}
	fyne.DoAndWait(func() { p.IrA(1); p.panel.indiceP = nil; p.panel.Recomponer() })
	seVe("al dejar de editar", "0")
	fyne.DoAndWait(func() { p.IrA(3) })
	p.panel.desplazador.ScrollToTop()
	fyne.DoAndWait(func() { p.abrirPanel(PanelPaginas); p.abrirPanel(PanelIndice) })
	seVe("al volver al panel", "60")
}

// ---- Al editarlo ----

func TestElQueAbreUnaWebNoLlevaAUnaPagina(t *testing.T) {
	altura := 7.0
	de := []Marcador{{Titulo: "Web", Web: "https://sytue.eu", Pagina: 2, Altura: &altura, Nombrado: "eA=="}}
	if m := loQueSeGuarda(de, nil)[0]; m.Pagina != -1 || m.Altura != nil || m.Nombrado != "" {
		t.Errorf("va %+v", m)
	}
	if de[0].Pagina != 2 {
		t.Error("en el borrador se pierde la página")
	}
}

// Con muchos, el que se mueve puede acabar fuera de la vista.
func TestElMarcadorQueSeMueveSeSigueViendo(t *testing.T) {
	p, _, w := abrirDeVerdad(t, capitulos(1))
	ms := make([]Marcador, 62)
	for i := range ms {
		ms[i] = Marcador{Titulo: fmt.Sprint(i), Nivel: 1}
	}
	ms[0] = Marcador{Titulo: "Primero", Abierto: true}
	ms[61] = Marcador{Titulo: "Último"}
	w.Resize(fyne.NewSize(1280, 500))
	e := &editorDePrueba{t: t, p: p, w: w}
	fyne.DoAndWait(func() { p.abrirPanel(PanelIndice); p.panel.editarIndice(ms, nil) })
	e.dar("Último", "mas")
	p.panel.desplazador.ScrollToBottom()
	e.dar("Último", "subir")
	s := p.panel.desplazador
	if y := absoluta(e.mando("Último", "titulo")).Y - absoluta(s).Y; y < 0 || y > s.Size().Height {
		t.Errorf("queda a %g de %g", y, s.Size().Height)
	}
}

type editorDePrueba struct {
	t *testing.T
	p *Pantalla
	d *driveDePrueba
	w fyne.Window
}

func editarIndice(t *testing.T) *editorDePrueba {
	t.Helper()
	p, d, w := conPanelDeIndice(t)
	e := &editorDePrueba{t, p, d, w}
	e.pulsar("Editar índice")
	return e
}

func (e *editorDePrueba) pulsar(boton string) {
	e.t.Helper()
	botones, _ := panelAbierto(e.p)
	if len(botones[boton]) != 1 {
		e.t.Fatalf("hay %d «%s»", len(botones[boton]), boton)
	}
	fyne.DoAndWait(botones[boton][0].AlPulsar)
}

// mando es uno de los de ese marcador, si se ve.
func (e *editorDePrueba) mando(titulo, que string) fyne.CanvasObject {
	x := e.p.panel.indiceP
	for _, m := range x.borrador {
		if m.Titulo == titulo {
			return x.mandos.puestos[que+" "+strconv.Itoa(m.clave)]
		}
	}
	e.t.Fatalf("no está «%s»", titulo)
	return nil
}

func (e *editorDePrueba) dar(titulo, que string) {
	e.t.Helper()
	fyne.DoAndWait(func() {
		switch b := e.mando(titulo, que).(type) {
		case *Accion:
			if b.Inerte {
				e.t.Errorf("«%s» de «%s» no se puede pulsar", que, titulo)
			}
			b.AlPulsar()
		case *editor.BotonCinta:
			b.Tapped(nil)
		case *dianaMuestra:
			b.Tapped(nil)
		default:
			e.t.Fatalf("«%s» de «%s» no se ve", que, titulo)
		}
	})
}

func (e *editorDePrueba) escribir(titulo, que, texto string) {
	e.t.Helper()
	fyne.DoAndWait(func() { e.mando(titulo, que).(*ui.Entrada).PonerTexto(texto) })
}

func (e *editorDePrueba) texto(titulo, que string) string {
	return e.mando(titulo, que).(*ui.Entrada).Texto()
}

func (e *editorDePrueba) enfocado(titulo, que string) bool {
	return e.w.Canvas().Focused() == e.mando(titulo, que).(fyne.Focusable)
}

// seVen son los títulos de las filas.
func (e *editorDePrueba) seVen(cuando, quiere string) {
	e.t.Helper()
	x := e.p.panel.indiceP
	de := map[fyne.CanvasObject]bool{}
	for n, o := range x.mandos.puestos {
		de[o] = strings.HasPrefix(n, "titulo ")
	}
	var hay []string
	todos(e.p.panel.Objeto(), func(o fyne.CanvasObject) {
		if de[o] {
			hay = append(hay, o.(*ui.Entrada).Texto())
		}
	})
	if strings.Join(hay, " ") != quiere {
		e.t.Errorf("%s se ve %q; quería %q", cuando, hay, quiere)
	}
}

// guardado es el índice del documento que se ha guardado.
func (e *editorDePrueba) guardado() []Marcador {
	e.t.Helper()
	cuantos := len(e.d.nombres())
	e.pulsar("Guardar índice")
	hasta(e.t, func() bool { return len(e.d.nombres()) > cuantos && !e.p.Trabajando || e.p.Error != "" })
	if e.p.Error != "" || e.p.panel.indiceP != nil {
		e.t.Fatalf("no se guarda: %q", e.p.Error)
	}
	_, doc := e.d.ultimo(e.t)
	escrito, _ := json.Marshal(doc.IndiceDelDocumento())
	var ms []Marcador
	if err := json.Unmarshal(escrito, &ms); err != nil {
		e.t.Fatal(err)
	}
	return ms
}

func porTitulo(ms []Marcador) map[string]Marcador {
	r := map[string]Marcador{}
	for _, m := range ms {
		r[m.Titulo] = m
	}
	return r
}

func TestSinTocarNadaElIndiceSeGuardaTalCual(t *testing.T) {
	e := editarIndice(t)
	e.seVen("al editarlo", "Uno Dos Web Correo Fuera Nada")
	for titulo, pagina := range map[string]string{"Uno": "1", "Dos": "4", "Web": "", "Fuera": "", "Nada": ""} {
		if hay := e.texto(titulo, "pagina"); hay != pagina {
			t.Errorf("«%s» dice la página %q", titulo, hay)
		}
	}
	antes := e.p.Contenido.Indice
	hay := e.guardado()
	for i := range max(len(hay), len(antes)) {
		if i >= min(len(hay), len(antes)) || !reflect.DeepEqual(hay[i], antes[i]) {
			t.Fatalf("queda\n%+v\ny era\n%+v", hay[i:], antes[i:])
		}
	}
	if n := e.d.versiones("opaco-1"); n != 1 {
		t.Errorf("el original tiene %d versiones", n)
	}
}

func TestDelMarcadorSeCambianLaLetraElColorYAdondeLleva(t *testing.T) {
	e := editarIndice(t)
	pistas := map[fyne.CanvasObject]string{}
	todos(e.p.panel.Objeto(), func(o fyne.CanvasObject) {
		if p, es := o.(*ui.Pista); es {
			pistas[p.Hijo] = p.Rotulo
		}
	})
	if web, fuera := pistas[e.mando("Web", "pagina")], pistas[e.mando("Fuera", "pagina")]; web != "https://example.org/a" || fuera != "Abrir otro documento" {
		t.Errorf("adónde llevan: %q y %q", web, fuera)
	}
	e.dar("Uno", "mas")
	e.dar("Uno", "negrita")
	e.dar("Uno", "cursiva")
	if b := e.mando("Uno", "cursiva").(*editor.BotonCinta); !b.Activo || e.mando("Uno", "negrita").(*editor.BotonCinta).Activo {
		t.Error("los botones no dicen cómo está")
	}
	if p := e.mando("Uno", "titulo").(*ui.Entrada).Propia.Peso; p != ui.Cursiva {
		t.Errorf("el título se escribe con la letra %v", p)
	}
	azul := tokens.PaletaDeUsuario[slices.IndexFunc(tokens.PaletaDeUsuario, func(c tokens.ColorDeUsuario) bool { return e.p.t(c.Clave()) == "Azul" })]
	rojo, _ := tokens.TonoDeUsuario("#cc3333")
	if !e.mando("Uno", "color "+rojo.ID).(*dianaMuestra).muestra.Elegida || e.mando("Uno", "color ").(*dianaMuestra).muestra.Elegida {
		t.Error("no se marca el color que tiene")
	}
	e.dar("Uno", "color "+azul.ID)
	if !e.mando("Uno", "color "+azul.ID).(*dianaMuestra).muestra.Elegida || e.mando("Uno", "color "+rojo.ID).(*dianaMuestra).muestra.Elegida {
		t.Error("no se marca el elegido")
	}
	// Abrir lo de otro cierra lo de este, y pulsar otra vez también.
	e.dar("Dos", "mas")
	if e.mando("Uno", "web") != nil {
		t.Error("se ven los dos")
	}
	e.escribir("Dos", "web", " www.example.org ")
	if hay := e.texto("Dos", "pagina"); hay != "" {
		t.Errorf("con dirección dice la página %q", hay)
	}
	e.dar("Dos", "mas")
	if e.mando("Dos", "web") != nil {
		t.Error("no se cierra")
	}
	fyne.DoAndWait(func() { e.p.IrA(3) })
	e.dar("Web", "mas")
	e.dar("Web", "aqui")
	if web, pagina := e.texto("Web", "web"), e.texto("Web", "pagina"); web != "" || pagina != "3" {
		t.Errorf("donde se está es la %q, y %q", pagina, web)
	}
	e.escribir("Web", "web", "https://example.org/a")
	e.dar("Fuera", "mas")
	e.dar("Fuera", "aqui")
	if hay := e.texto("Fuera", "pagina"); hay != "3" {
		t.Errorf("donde se está es la %q", hay)
	}
	e.dar("Web", "mas")
	e.escribir("Web", "pagina", "40")
	if hay := e.texto("Web", "web"); hay != "" {
		t.Errorf("con página, la dirección es %q", hay)
	}
	fyne.DoAndWait(func() { e.mando("Web", "pagina").(*ui.Entrada).AlEnfocar(false) })
	if hay := e.texto("Web", "pagina"); hay != "4" {
		t.Errorf("al salir dice la %q: solo hay cuatro", hay)
	}
	e.escribir("Correo", "pagina", "")
	e.escribir("Nada", "pagina", "40")
	fyne.DoAndWait(func() { e.mando("Nada", "pagina").(*ui.Entrada).AlEnfocar(false) })
	if hay := e.texto("Nada", "pagina"); hay != "4" {
		t.Errorf("al salir dice la %q: solo hay cuatro", hay)
	}
	e.escribir("Nada", "pagina", "2")

	hay := porTitulo(e.guardado())
	if m := hay["Uno"]; m.Negrita || !m.Cursiva || m.Color != azul.Valor || m.Altura == nil || *m.Altura != 50 {
		t.Errorf("«Uno» queda %+v", m)
	}
	if m := hay["Dos"]; m.Web != "https://www.example.org" || m.Pagina != -1 || m.Nombrado != "" {
		t.Errorf("«Dos» queda %+v", m)
	}
	if m := hay["Fuera"]; m.Pagina != 2 || m.Hace != "" || m.Altura == nil {
		t.Errorf("«Fuera» queda %+v", m)
	}
	if m := hay["Web"]; m.Pagina != 3 || m.Web != "" {
		t.Errorf("«Web» queda %+v", m)
	}
	if hay["Correo"].Web != "mailto:ana@example.org" || hay["Nada"].Pagina != 1 {
		t.Errorf("queda %+v", hay)
	}
}

func TestAlBorrarLaDireccionVuelveLaPaginaQueTenia(t *testing.T) {
	e := editarIndice(t)
	e.dar("Uno", "mas")
	e.escribir("Uno", "web", "x")
	if hay := e.texto("Uno", "pagina"); hay != "" {
		t.Errorf("dice la página %q", hay)
	}
	e.escribir("Uno", "web", "  ")
	// Escribir la que ya tenía no la cambia.
	e.escribir("Uno", "pagina", "")
	e.escribir("Uno", "pagina", "1")
	e.dar("Uno", "color ")
	if m := e.guardado()[0]; m.Pagina != 0 || m.Altura == nil || m.Color != "" {
		t.Errorf("queda %+v", m)
	}
}

// Con una web escrita la página no se ve: escribirla la quita, aunque sea la de antes.
func TestAlEscribirLaPaginaSeQuitaLaDireccion(t *testing.T) {
	e := editarIndice(t)
	e.dar("Uno", "mas")
	e.escribir("Uno", "web", "x")
	e.escribir("Uno", "pagina", "1")
	if m := e.guardado()[0]; m.Pagina != 0 || m.Web != "" {
		t.Errorf("queda %+v", m)
	}
}

func TestUnMarcadorSeMueveYSeSangraSinPerderElTeclado(t *testing.T) {
	e := editarIndice(t)
	e.dar("Dos", "mas")
	inerte := func(que string) bool { return e.mando("Dos", que).(*Accion).Inerte }
	if inerte("subir") || !inerte("sacar") || inerte("bajar") || inerte("sangrar") {
		t.Error("no se apagan los que tocan")
	}
	e.dar("Dos", "subir")
	e.seVen("subido", "Dos Web Correo Fuera Uno Nada")
	// Arriba del todo no se puede subir más: el teclado pasa al título.
	if !inerte("subir") || !inerte("sangrar") || !e.enfocado("Dos", "titulo") {
		t.Error("arriba del todo se queda en un botón apagado")
	}
	e.dar("Dos", "bajar")
	if !e.enfocado("Dos", "bajar") {
		t.Error("se pierde el teclado")
	}
	e.dar("Dos", "sangrar")
	// Cuelga del de antes, que se despliega para que se vea.
	e.seVen("sangrado", "Uno Uno.a Uno.b Dos Web Correo Fuera Nada")

	alt := func(titulo string, tecla fyne.KeyName, con fyne.KeyModifier) bool {
		s := e.mando(titulo, "titulo").(*ui.Entrada)
		var suyo bool
		fyne.DoAndWait(func() { suyo = s.AlAtajo(&desktop.CustomShortcut{KeyName: tecla, Modifier: con}) })
		return suyo
	}
	if !alt("Uno.b", fyne.KeyUp, fyne.KeyModifierAlt) || !e.enfocado("Uno.b", "titulo") {
		t.Error("Alt+↑ no lo sube, o se pierde el teclado")
	}
	if alt("Uno.b", fyne.KeyLeft, fyne.KeyModifierAlt) || alt("Uno.b", fyne.KeyDown, fyne.KeyModifierControl) {
		t.Error("se queda con teclas que no son suyas")
	}
	if hay := comoLista(e.guardado(), false); hay != "Uno+ .Uno.b .Uno.a .Dos+ ..Web ..Correo ..Fuera Nada" {
		t.Errorf("queda %q", hay)
	}
}

func TestQuitarUnMarcadorPlegadoSeLlevaLoQueNoSeVe(t *testing.T) {
	e := editarIndice(t)
	e.dar("Uno", "quitar")
	if !e.enfocado("Dos", "quitar") {
		t.Error("se pierde el teclado")
	}
	e.dar("Dos", "quitar")
	e.dar("Nada", "quitar")
	if !e.enfocado("Fuera", "quitar") {
		t.Error("al quitar el último se pierde el teclado")
	}
	if hay := comoLista(e.guardado(), false); hay != "Web Correo Fuera" {
		t.Errorf("queda %q", hay)
	}

	// Los que se quedan sin título no van, y los suyos suben.
	e = editarIndice(t)
	e.escribir("Uno", "titulo", " ")
	if hay := comoLista(e.guardado(), false); hay != "Uno.a Uno.b Dos+ .Web .Correo .Fuera Nada" {
		t.Errorf("queda %q", hay)
	}
	e = editarIndice(t)
	for _, titulo := range []string{"Uno", "Dos", "Web", "Correo", "Fuera", "Nada"} {
		e.dar(titulo, "quitar")
	}
	e.seVen("sin ninguno", "")
}

func TestElMarcadorNuevoVaEnSuSitio(t *testing.T) {
	e := editarIndice(t)
	fyne.DoAndWait(func() { e.p.IrA(3) })
	e.pulsar("Añadir marcador en la página 3")
	e.seVen("añadido", "Uno Uno.a Uno.b  Dos Web Correo Fuera Nada")
	if !e.enfocado("", "titulo") {
		t.Error("no se puede escribir su título")
	}
	e.escribir("", "titulo", "Nuevo")
	// Otro sin título no se guarda.
	e.pulsar("Añadir marcador en la página 3")
	hay := e.guardado()
	if s := comoLista(hay, false); s != "Uno+ .Uno.a .Uno.b .Nuevo Dos+ .Web .Correo .Fuera Nada" || hay[3].Pagina != 2 {
		t.Errorf("queda %q", s)
	}
}

func TestElIndiceSeEditaPlegadoYElPropuestoEntero(t *testing.T) {
	e := editarIndice(t)
	e.pulsar("Plegar todo")
	e.seVen("plegado", "Uno Dos Nada")
	fyne.DoAndWait(func() { plegarDe(t, e.p, "Uno").Tapped(nil) })
	fyne.DoAndWait(func() { plegarDe(t, e.p, "Dos").Tapped(nil) })
	fyne.DoAndWait(func() { plegarDe(t, e.p, "Dos").Tapped(nil) })
	e.seVen("con uno desplegado", "Uno Uno.a Uno.b Dos Nada")
	if s := comoLista(e.guardado(), false); s != "Uno+ .Uno.a .Uno.b Dos .Web .Correo .Fuera Nada" {
		t.Errorf("queda %q", s)
	}
	fyne.DoAndWait(func() { e.p.panel.editarIndice(comoIndice("A@1 .B@2"), []string{"ojo"}) })
	e.seVen("el propuesto", "A B")
	fyne.DoAndWait(func() { e.p.panel.editarIndice(comoIndice("A@1 .B@2"), nil) })
	e.seVen("uno plegado", "A")
}

// TestLoQueNoSeGuardaNoSePierde: ni al fallar ni al volver a pintar el panel; cancelar sí lo deja.
func TestLoQueNoSeGuardaNoSePierde(t *testing.T) {
	e := editarIndice(t)
	e.escribir("Uno", "titulo", "Primero")
	e.p.doc.datos = []byte("roto")
	e.pulsar("Guardar índice")
	hasta(t, func() bool { return e.p.Error != "" && !e.p.Trabajando })
	if e.p.panel.indiceP == nil || e.texto("Primero", "titulo") != "Primero" {
		t.Fatal("se pierde lo escrito")
	}
	e.pulsar("Cancelar")
	e.pulsar("Editar índice")
	e.seVen("cancelado", "Uno Dos Web Correo Fuera Nada")
}

func TestUnTituloEnBlancoQueYaVeniaAsiNoSeToca(t *testing.T) {
	t.Parallel()
	tenian := []Marcador{{Titulo: " ", Era: 1}, {Titulo: "A", Nivel: 1, Era: 2}, {Titulo: "B", Era: 3}}
	if hay := loQueSeGuarda(slices.Clone(tenian), tenian); !reflect.DeepEqual(hay, tenian) {
		t.Errorf("queda %+v", hay)
	}
	cambiado := slices.Clone(tenian)
	cambiado[2].Titulo = ""
	if hay := loQueSeGuarda(cambiado, tenian); len(hay) != 2 {
		t.Errorf("queda %+v", hay)
	}
}

// TestSiAlTituloNoLeQuedaSitioLoDemasBaja: con el dedo los botones miden 44.
func TestSiAlTituloNoLeQuedaSitioLoDemasBaja(t *testing.T) {
	for _, dedo := range []bool{false, true} {
		quitar := ui.TactilDePrueba(dedo)
		e := editarIndice(t)
		e.dar("Uno", "mas")
		titulo, pagina := e.mando("Uno", "titulo").(*ui.Entrada), e.mando("Uno", "pagina").(*ui.Entrada)
		if abajo := absoluta(pagina).Y > absoluta(titulo).Y+titulo.Size().Height/2; abajo != dedo || titulo.Size().Width < tituloMinimo {
			t.Errorf("con el dedo %v baja %v, y el título mide %g", dedo, abajo, titulo.Size().Width)
		}
		// Los del mismo nivel empiezan a la misma altura, se plieguen o no.
		if x := absoluta(e.mando("Nada", "titulo")).X; absoluta(e.mando("Dos", "titulo")).X != x {
			t.Error("los títulos no están a la misma altura")
		}
		derecha := absoluta(e.p.panel.Objeto()).X + AnchoPanel
		todos(e.p.panel.desplazador, func(o fyne.CanvasObject) {
			if _, es := o.(fyne.Focusable); !es || !o.Visible() {
				return
			}
			if x := absoluta(o).X + o.Size().Width; x > derecha {
				t.Errorf("con el dedo %v, %T se sale hasta %g", dedo, o, x)
			}
			if a, es := o.(*Accion); es && dedo && a.Size().Height < 44 {
				t.Errorf("«%s%s» mide %v", a.Texto, a.Nombre, a.Size())
			}
		})
		quitar()
	}
}
