// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// capitulos es un PDF con un título y texto debajo en cada página.
func capitulos(n int) []byte {
	w := pdfsimple.Nuevo()
	for i, titulo := range []string{"Primero", "Segundo", "Tercero"}[:n] {
		if i > 0 {
			w.NuevaPagina()
		}
		w.Texto(titulo, "F2", 20)
		for range 6 {
			w.Texto("Una línea corriente del texto que va debajo del título.", "F1", 11)
		}
	}
	return w.Bytes()
}

// indiceDicho es lo que hay en el índice, con su página y si lleva altura.
func indiceDicho(ms []Marcador) string {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		alto := ""
		if m.Altura != nil {
			alto = "*"
		}
		out = append(out, fmt.Sprintf("%s:%d%s", m.Titulo, m.Pagina, alto))
	}
	return strings.Join(out, " ")
}

// panelAbierto son los botones del panel, y si dice un texto.
func panelAbierto(p *Pantalla) (map[string][]*Accion, func(string) bool) {
	var objs []fyne.CanvasObject
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) { objs = append(objs, o) })
	return accionesDe(objs), func(texto string) bool { return dice(objs, texto) }
}

const propuestos = "Estos son los títulos encontrados. Conviene repasarlos: el documento no cambia hasta que se guarda el índice."

// TestLosTitulosSeProponenYNoSeGuardanSolos: van al editor, y hasta «Guardar índice» el
// documento es el mismo. Con otra página, la altura ya no vale.
func TestLosTitulosSeProponenYNoSeGuardanSolos(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, capitulos(3))
	p.panel.Abrir(PanelIndice)
	botones, _ := panelAbierto(p)
	if len(botones["Aplicar"])+len(botones["Página de índice"]) > 0 {
		t.Error("sin índice se ofrece su página")
	}
	botones["Crear desde los títulos"][0].AlPulsar()
	if botones, dice := panelAbierto(p); !botones["Crear desde los títulos"][0].Inerte || !dice("Buscando los títulos…") {
		t.Error("mientras se leen no se dice, o se puede pedir otra vez")
	}
	hasta(t, func() bool { return p.panel.indiceP != nil })
	if got := indiceDicho(p.panel.indiceP.borrador); got != "Primero:0* Segundo:1* Tercero:2*" {
		t.Fatalf("se propone %q", got)
	}
	botones, dice := panelAbierto(p)
	if !dice(propuestos) || d.versiones("opaco-1") != 1 || len(d.nombres()) != 1 {
		t.Errorf("sin guardar hay %v, y %d versiones", d.nombres(), d.versiones("opaco-1"))
	}
	var campos []*ui.Entrada
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok {
			campos = append(campos, e)
		}
	})
	campos[3].PonerTexto("1") // la página del segundo
	botones["Guardar índice"][0].AlPulsar()
	hasta(t, func() bool { return len(d.nombres()) == 2 && !p.Trabajando })
	_, doc := d.ultimo(t)
	guardado := doc.IndiceDelDocumento()
	hay := make([]string, 0, len(guardado))
	for _, m := range guardado {
		hay = append(hay, fmt.Sprintf("%s:%d %v", m.Titulo, m.Pagina, m.Altura != nil))
	}
	if want := []string{"Primero:0 true", "Segundo:0 false", "Tercero:2 true"}; !slices.Equal(hay, want) {
		t.Errorf("se guarda %q", hay)
	}
}

func TestConIndicePuestoSePreguntaQueHacerConEl(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, capitulos(2))
	p.Contenido.Indice = []Marcador{{Titulo: "Viejo", Pagina: -1}}
	p.panel.Abrir(PanelIndice)
	pedir := func(que string) {
		t.Helper()
		botones, _ := panelAbierto(p)
		botones["Crear desde los títulos"][0].AlPulsar()
		botones, dice := panelAbierto(p)
		if p.panel.titulosP.leyendo || !dice("Este documento ya tiene índice. Los títulos pueden sustituirlo o ir detrás.") {
			t.Fatal("no se pregunta")
		}
		botones[que][0].AlPulsar()
	}
	pedir("Cancelar")
	if p.panel.titulosP.preguntando || p.panel.titulosP.leyendo {
		t.Error("cancelar no cancela")
	}
	for que, quiere := range map[string]string{
		"Sustituirlo": "Primero:0* Segundo:1*", "Ponerlos detrás": "Viejo:-1 Primero:0* Segundo:1*",
	} {
		pedir(que)
		hasta(t, func() bool { return p.panel.indiceP != nil })
		if got := indiceDicho(p.panel.indiceP.borrador); got != quiere {
			t.Errorf("%s deja %q", que, got)
		}
		botones, _ := panelAbierto(p)
		botones["Cancelar"][0].AlPulsar()
	}
	// A mano no hay nada que contar.
	p.panel.editarIndice(p.Contenido.Indice, nil)
	if _, dice := panelAbierto(p); dice(propuestos) {
		t.Error("al editar a mano se habla de títulos")
	}
}

// TestConMuchosMarcadoresSeVeLoQueSePregunta: los mandos van detrás de todos, y lo que se dice
// de lo propuesto, delante.
func TestConMuchosMarcadoresSeVeLoQueSePregunta(t *testing.T) {
	p, _, w := abrirDeVerdad(t, capitulos(2))
	p.Contenido.Indice = slices.Repeat([]Marcador{{Titulo: "Viejo"}}, 100)
	p.panel.Abrir(PanelIndice)
	al := func(cuando string, quiere float32) {
		t.Helper()
		if y := p.panel.desplazador.Offset.Y; y != quiere {
			t.Errorf("%s está a %g; quería %g", cuando, y, quiere)
		}
	}
	fondo := func() float32 {
		return p.panel.desplazador.Content.MinSize().Height - p.panel.desplazador.Size().Height
	}
	x := p.panel.titulosP
	x.crear()
	al("al preguntar", fondo())
	x.leer(p.Contenido.Indice)
	al("al leer", fondo())
	hasta(t, func() bool { return !x.leyendo })
	al("lo propuesto", 0)
	// Si mientras se lee se va a otra pestaña, no se mueve nada en ella.
	p.panel.indiceP = nil
	w.Resize(fyne.NewSize(1280, 300))
	p.panel.Abrir(PanelPaginas)
	x.recomponer()
	al("en otra pestaña", 0)
}

func TestLoQueSeDiceDeLosTitulos(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, capitulos(3))
	x := &indiceDeTitulos{l: p.panel}
	x.proponer(nil, marcadoresPropuestos{Leidas: 2})
	if x.dicho != "No se ha encontrado ningún título en el documento. Solo ha dado tiempo a leer las 2 primeras páginas." || p.panel.indiceP != nil {
		t.Errorf("sin títulos se dice %q", x.dicho)
	}
	x.proponer(nil, marcadoresPropuestos{Marcadores: []Marcador{{Titulo: "Uno"}}, Leidas: 2, Recortado: true})
	want := []string{propuestos, "Solo ha dado tiempo a leer las 2 primeras páginas.", "Había demasiados títulos: faltan los de los niveles más hondos."}
	if !slices.Equal(p.panel.indiceP.notas, want) {
		t.Errorf("se dice %q", p.panel.indiceP.notas)
	}
	// Si no se puede leer, también.
	p.panel.indiceP, p.panel.titulosP = nil, x
	p.doc.datos = []byte("roto")
	x.leer(nil)
	hasta(t, func() bool { return !x.leyendo })
	if p.panel.indiceP != nil || x.dicho == "" {
		t.Errorf("con el documento roto se dice %q", x.dicho)
	}
}

func TestLaPaginaDeIndiceSePoneYUnMarcadorBajaASuAltura(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, capitulos(3))
	alto := 100.0
	p.Contenido.Indice = []Marcador{{Titulo: "Dos", Pagina: 1, Altura: &alto}}
	p.panel.Abrir(PanelIndice)
	p.CambiarZoom(1 - p.Zoom)
	ir := func() float32 {
		todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
			if f, ok := o.(*filaIndice); ok {
				f.AlPulsar()
			}
		})
		fin := float32(-1)
		hasta(t, func() bool { antes := fin; fin = p.desplazar.Offset.Y; return antes == fin })
		return p.desplazar.Offset.Y
	}
	if got, want := ir(), p.arriba(2)-margenIrA+100; got != want {
		t.Errorf("un marcador a 100 puntos lleva a %g; quería %g", got, want)
	}
	p.girarVista()
	if got, want := ir(), p.arriba(2)-margenIrA; got != want {
		t.Errorf("con la hoja girada lleva a %g; quería %g", got, want)
	}

	botones, _ := panelAbierto(p)
	if botones["Aplicar"] != nil {
		t.Error("las opciones salen sin abrirlas")
	}
	p.panel.titulosP.abierta = true
	p.panel.Recomponer()
	tras := p.panel.titulosP.tras
	for _, mal := range []string{"9", "-1", "x"} {
		tras.PonerTexto(mal)
		p.panel.titulosP.ponerPagina()
	}
	if p.Trabajando {
		t.Fatal("se pide detrás de una página que no hay")
	}
	// El índice que cuenta es el del fichero.
	p.Aplicar(api.PDFCambio{Op: "indice", Datos: []Marcador{{Titulo: "Tercero", Pagina: 2}}}, "", nil)
	hasta(t, func() bool { return len(d.nombres()) == 2 && !p.Trabajando })
	p.doc.datos = d.contenido["opaco-2"][0]
	tras.PonerTexto("1")
	botones, _ = panelAbierto(p)
	botones["Aplicar"][0].AlPulsar()
	hasta(t, func() bool { return len(d.nombres()) == 3 && !p.Trabajando })
	_, doc := d.ultimo(t)
	texto, _ := doc.TextoPlano(1)
	if doc.NumPaginas() != 4 || !strings.Contains(texto, "Índice") || !strings.Contains(texto, "Tercero") {
		t.Errorf("quedan %d páginas, y la segunda dice %q", doc.NumPaginas(), texto)
	}
}
