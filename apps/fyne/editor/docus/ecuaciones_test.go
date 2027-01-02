// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

func conVentana(t *testing.T, html string, tam fyne.Size) (*Folio, fyne.Window) {
	t.Helper()
	a := appDePrueba(t, &servicioDocs{rol: "owner", html: html})
	a.T = traductorDeParidad(t)
	a.loc = "es"
	a.AbrirID("d1", "Contrato")
	w := test.NewTempWindow(t, a.Objeto())
	w.SetPadded(false)
	w.Resize(tam)
	return a.abierto.folio, w
}

func htmlDe(f *Folio) string { return f.doc.HTML() }

// TestPonerUnaEcuacion por el cuadro: una plantilla, sus huecos con Intro, un símbolo y a su sitio, en un
// paso de deshacer.
func TestPonerUnaEcuacion(t *testing.T) {
	f, w := conVentana(t, "<p>Sea x real</p>", fyne.NewSize(1280, 900))
	f.mover(punto{0, 4}, false)
	f.mover(punto{0, 5}, true)
	x := abrirEcuacion(f.ctx, f)
	if x == nil || !x.guardar.Inerte {
		t.Fatal("de entrada no hay nada que insertar")
	}
	x.plantilla["fraction"].Tapped(nil)
	if got := x.campo.Texto(); got != `\frac{□}{□}` || x.campo.SelectedText() != "□" {
		t.Fatalf("la plantilla: %q, elegido %q", got, x.campo.SelectedText())
	}
	x.pieza(`\pi `)
	intro := &fyne.KeyEvent{Name: fyne.KeyReturn}
	x.campo.AlTeclear(intro)
	if x.campo.SelectedText() != "□" || x.campo.Texto() != `\frac{\pi }{□}` {
		t.Fatalf("al siguiente hueco: %q, elegido %q", x.campo.Texto(), x.campo.SelectedText())
	}
	x.campo.Pegar("2")
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ECUACION_CUADRO")
	x.campo.AlTeclear(intro)
	quiero := "<p>Sea " + ecuacion.HTML(`\frac{\pi }{2}`, false, "") + " real</p>"
	if got := htmlDe(f); got != quiero {
		t.Fatalf("insertar:\n%s\n%s", got, quiero)
	}
	if f.cur != (punto{0, 5}) {
		t.Errorf("el cursor queda detrás: %v", f.cur)
	}
	f.deshacer()
	if got := htmlDe(f); got != "<p>Sea x real</p>" {
		t.Errorf("deshacer: %s", got)
	}
}

// TestCambiarUnaEcuacion con doble clic e Intro; pasarla a su renglón y quitarla.
func TestCambiarUnaEcuacion(t *testing.T) {
	f, _ := conVentana(t, "<p>Sea "+ecuacion.HTML("x^2", false, "")+" y ya</p>", fyne.NewSize(1280, 900))
	var pos fyne.Position
	z := f.escala()
	ox, oy := f.pag.origen()
	c := f.cajas[0]
	for _, p := range c.lineas[0].piezas {
		if p.eq != nil {
			pos = fyne.NewPos(ox+(c.izq+c.lineas[0].x0+p.x+p.ancho/2)*z, oy+(c.y+c.arribaTexto+c.lineas[0].base-2)*z)
		}
	}
	clic(f, pos)
	if q, ok := f.ecuacionElegida(); !ok || q != (punto{0, 4}) {
		t.Fatalf("un clic la elige: %v %v (%v-%v)", q, ok, f.anc, f.cur)
	}
	if got := f.textoSeleccionado(); got != "x^2" {
		t.Errorf("como texto se copia como se lee: %q", got)
	}
	antes := htmlDe(f)
	f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if htmlDe(f) != antes {
		t.Fatal("Intro la abre, no la borra")
	}
	x := abrirEcuacion(f.ctx, f)
	if x.vieja == nil || x.campo.Texto() != "x^2" || x.guardar.Texto != "Guardar" {
		t.Fatalf("no la edita: %+v", x)
	}
	x.campo.PonerTexto(`\sqrt{x}`)
	x.sitio.Elegida = 1
	x.hacer()
	aparte := `<p>Sea&nbsp;</p><p style="text-align: center;">` + ecuacion.HTML(`\sqrt{x}`, true, "") + "</p><p>&nbsp;y ya</p>"
	if got := htmlDe(f); got != aparte {
		t.Fatalf("aparte:\n%s\n%s", got, aparte)
	}
	if f.cur != (punto{2, 0}) {
		t.Errorf("se sigue escribiendo detrás: %v", f.cur)
	}
	f.elegir(punto{1, 0}, punto{1, 1})
	x = abrirEcuacion(f.ctx, f)
	if !x.aparte() {
		t.Error("va aparte y no lo dice")
	}
	x.cerrar("")
	if got, want := htmlDe(f), `<p>Sea&nbsp;</p><p style="text-align: center;"><br></p><p>&nbsp;y ya</p>`; got != want {
		t.Errorf("quitar:\n%s\n%s", got, want)
	}
}

// TestLasEcuacionesEnElFolio deja la captura de cómo se pintan, también la que no cabe.
func TestLasEcuacionesEnElFolio(t *testing.T) {
	suma := `\sum_{i=1}^{n} \frac{a_i^2}{\sqrt{1+b_i}} = \int_0^1 f(x) \, dx`
	html := "<h1>Área " + ecuacion.HTML(`\pi r^2`, false, "") + "</h1><p>Sea " + ecuacion.HTML(`x_1^2 + \frac{a}{b}`, false, "") +
		` una raíz <span style="color: #C0392B;">de ` + ecuacion.HTML(`\sqrt[3]{x+1}`, false, "") + `</span> y seguimos escribiendo para que la línea dé la vuelta y se vea cómo empuja a las de al lado ` +
		ecuacion.HTML(`\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, false, "") + ` sin tocarlas.</p><p style="text-align: center;">` + ecuacion.HTML(suma, true, "") + "</p>" +
		`<ul><li>En una lista ` + ecuacion.HTML(`\alpha \le \beta`, false, "") + `</li></ul><p>` + ecuacion.HTML(suma+" + "+suma+" + "+suma, true, "") + "</p>"
	f, w := conVentana(t, html, fyne.NewSize(1280, 900))
	for i, c := range f.cajas {
		for _, l := range c.lineas {
			for _, p := range l.piezas {
				if p.eq != nil && (p.ancho > c.ancho+0.5 || p.ancho <= 0 || l.base < p.sube-0.1 || l.alto-l.base < p.baja-0.1) {
					t.Errorf("bloque %d: %.1f de %.1f, sube %.1f y baja %.1f en una línea de %.1f con la base a %.1f", i, p.ancho, c.ancho, p.sube, p.baja, l.alto, l.base)
				}
			}
		}
	}
	f.elegir(punto{1, 4}, punto{1, 5})
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ECUACIONES_FOLIO")
}

// TestElCuadroDeEcuacionesEnElTelefono cabe a lo ancho.
func TestElCuadroDeEcuacionesEnElTelefono(t *testing.T) {
	f, w := conVentana(t, "<p>"+ecuacion.HTML(`\frac{a}{b}`, true, "")+"</p>", fyne.NewSize(390, 844))
	f.elegir(punto{0, 0}, punto{0, 1})
	if abrirEcuacion(f.ctx, f) == nil {
		t.Fatal("no se abre")
	}
	guardarCaptura(t, w.Canvas(), "SYTUE_CAPTURA_ECUACION_TELEFONO")
}

// TestLasEcuacionesConElControlDeCambios: la que se inserta, la que se cambia y la que se borra quedan
// marcadas enteras, como en la web (docs-ecuaciones-folio.test.tsx).
func TestLasEcuacionesConElControlDeCambios(t *testing.T) {
	cambios := func(f *Folio) string {
		lista := f.doc.Cambios()
		out := make([]string, 0, len(lista))
		for _, c := range lista {
			out = append(out, string(c.Clase)+" "+c.Texto)
		}
		return strings.Join(out, "|")
	}
	comprueba := func(f *Folio, que, quiero string) {
		t.Helper()
		if hay := cambios(f); hay != quiero {
			t.Errorf("%s: %q, quería %q\n%s", que, hay, quiero, htmlDe(f))
		}
	}
	const inicio = "<!--sytue-track-->"
	f, _ := conVentana(t, inicio+"<p>Sea x real</p>", fyne.NewSize(1280, 900))
	f.Autor = rico.Autor{Nombre: "Ana", ID: "ana"}
	f.mover(punto{0, 4}, false)
	f.mover(punto{0, 5}, true)
	f.ponerEcuacion(nil, "y^2", false)
	comprueba(f, "insertar en lugar de otra cosa", "delete x|insert y^2")
	if !strings.Contains(htmlDe(f), `data-track-nodo="ins" data-author="Ana" data-author-id="ana"`) || !strings.Contains(htmlDe(f), `data-track-color="5"`) {
		t.Errorf("sin su autora: %s", htmlDe(f))
	}
	f.escribir("z")
	comprueba(f, "lo escrito detrás no entra en su marca", "delete x|insert y^2|insert z")
	f.doc.Resolver(false)
	if got := htmlDe(f); got != inicio+"<p>Sea x real</p>" {
		t.Errorf("rechazar: %s", got)
	}

	f, _ = conVentana(t, inicio+"<p>Sea:</p>", fyne.NewSize(1280, 900))
	f.Autor = rico.Autor{Nombre: "Ana", ID: "ana"}
	f.mover(punto{0, 4}, false)
	f.escribir("uno dos")
	f.mover(punto{0, 8}, false)
	f.ponerEcuacion(nil, "x", false)
	comprueba(f, "dentro de lo insertado, lo parte", "insert uno |insert x|insert dos")

	vieja := `<span data-sytue-eq="x" style="color: rgb(255, 0, 0);" contenteditable="false">x</span>`
	f, _ = conVentana(t, inicio+"<p>Sea "+vieja+" real</p>", fyne.NewSize(1280, 900))
	f.Autor = rico.Autor{Nombre: "Ana", ID: "ana"}
	f.ponerEcuacion(&punto{0, 4}, "x", false)
	comprueba(f, "sin cambiarla", "")
	f.ponerEcuacion(&punto{0, 4}, "x^2", false)
	comprueba(f, "cambiar la de otra persona", "delete x|insert x^2")
	if strings.Count(htmlDe(f), "rgb(255, 0, 0)") != 2 {
		t.Errorf("la nueva no lleva su color: %s", htmlDe(f))
	}
	f.ponerEcuacion(&punto{0, 5}, "x^3", false)
	comprueba(f, "cambiar la propia", "delete x|insert x^3")
	f.ponerEcuacion(&punto{0, 5}, "", false)
	comprueba(f, "quitar la propia", "delete x")
	f.doc.Resolver(false)
	if got := htmlDe(f); !strings.Contains(got, vieja) || cambios(f) != "" {
		t.Errorf("rechazar: %s", got)
	}

	f, _ = conVentana(t, inicio+"<p>Sea x real</p>", fyne.NewSize(1280, 900))
	f.Autor = rico.Autor{Nombre: "Ana", ID: "ana"}
	f.mover(punto{0, 4}, false)
	f.insertar(editor.InsertarImagen, "data:image/png;base64,AA==")
	comprueba(f, "una imagen", "insert ")

	f, _ = conVentana(t, inicio+"<p>Sea "+vieja+" y ya</p>", fyne.NewSize(1280, 900))
	f.Autor = rico.Autor{Nombre: "Ana", ID: "ana"}
	f.mover(punto{0, 1}, false)
	f.mover(punto{0, 6}, true)
	f.retroceso()
	comprueba(f, "borrar un trozo con ella", "delete ea |delete x|delete  ")
	if f.cur != (punto{0, 1}) {
		t.Errorf("el cursor: %v", f.cur)
	}
	f.mover(punto{0, 5}, false)
	f.retroceso() // Retroceso sobre la ya borrada: solo la salta
	comprueba(f, "borrarla otra vez", "delete ea |delete x|delete  ")
	if f.cur != (punto{0, 4}) {
		t.Errorf("el cursor la salta: %v", f.cur)
	}
}

// TestLaReglaYElBordeConElControlDeCambios: la sangría, la regla y el borde de un párrafo también dejan su
// marca, y rechazarla devuelve el párrafo.
func TestLaReglaYElBordeConElControlDeCambios(t *testing.T) {
	const doc = "<!--sytue-track--><p>Uno</p><p>Dos</p>"
	for nombre, hacer := range map[string]func(f *Folio){
		"sangría": func(f *Folio) { f.Mandar(editor.MasSangria, "") },
		"regla":   func(f *Folio) { f.sangrarConRegla(20, -10, 0, true) },
		"borde":   func(f *Folio) { f.Mandar(editor.BordeParrafo, "box") },
	} {
		f, _ := conVentana(t, doc, fyne.NewSize(1280, 900))
		f.Autor = rico.Autor{Nombre: "Ana", ID: "ana"}
		f.mover(punto{0, 1}, false)
		hacer(f)
		if cs := f.doc.Cambios(); len(cs) != 1 || cs[0].Clase != "format" || cs[0].Autor != "Ana" {
			t.Errorf("%s: los cambios: %+v\n%s", nombre, cs, htmlDe(f))
			continue
		}
		f.deshacer()
		if got := htmlDe(f); got != doc {
			t.Errorf("%s: deshacer: %s", nombre, got)
		}
		f.rehacer()
		f.doc.ResolverCambio(0, false)
		if got := htmlDe(f); got != doc {
			t.Errorf("%s: rechazar: %s", nombre, got)
		}
	}
}

// TestElFormatoConElControlDeCambios: la negrita y la alineación dejan su marca, y rechazarlas devuelve
// el párrafo con lo escrito después.
func TestElFormatoConElControlDeCambios(t *testing.T) {
	const doc = "<!--sytue-track--><p>Uno dos</p><p>Tres</p>"
	f, _ := conVentana(t, doc, fyne.NewSize(1280, 900))
	f.Autor = rico.Autor{Nombre: "Ana", ID: "ana"}
	f.mover(punto{0, 4}, false)
	f.mover(punto{0, 7}, true)
	f.Mandar(editor.Negrita, "")
	f.Mandar(editor.AlinearCen, "")
	if cs := f.doc.Cambios(); len(cs) != 1 || cs[0].Clase != "format" || cs[0].Autor != "Ana" {
		t.Fatalf("los cambios: %+v\n%s", cs, htmlDe(f))
	}
	f.deshacer()
	f.deshacer()
	if got := htmlDe(f); got != doc {
		t.Errorf("deshacer: %s", got)
	}
	f.rehacer()
	f.mover(punto{0, 0}, false)
	f.escribir("Y ")
	f.doc.ResolverCambio(0, false)
	if got := htmlDe(f); strings.Contains(got, "<b>") || !strings.Contains(got, ">Y </ins>Uno dos</p>") {
		t.Errorf("rechazar: %s", got)
	}
}
