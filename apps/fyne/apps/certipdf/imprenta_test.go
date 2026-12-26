// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// conImprenta abre, desde Herramientas, el panel de un documento de dos hojas: una raya fina y un
// bloque con mucha tinta en la primera, y uno en rojo de pantalla en la segunda.
func conImprenta(t *testing.T, antes ...func(*Pantalla)) (*Pantalla, *panelImprenta, *driveDePrueba, fyne.Window) {
	t.Helper()
	p, d, w := abrirDeVerdad(t, pdfDeHojas(
		letras(11, 60, 760, "Portada")+"0.1 w 100 100 m 300 100 l S\n1 1 1 0.9 k 100 500 200 100 re f\n",
		"1 0 0 rg 300 300 100 100 re f\n"), antes...)
	hayPestana := func() bool {
		return slices.ContainsFunc(p.panel.tira(), func(x pestanaDelPanel) bool { return x.id == PanelImprenta })
	}
	if hayPestana() {
		t.Error("sin pedirla, ya hay una pestaña")
	}
	fyne.DoAndWait(func() { p.abrirDialogo(DialogoHerramientas) })
	fyne.DoAndWait(func() { pulsarElDe(t, w, "Comprobar para imprenta") })
	mirado(t, p)
	if !hayPestana() {
		t.Error("no hay pestaña")
	}
	return p, p.panel.imprentaP, d, w
}

// mirado espera a que esté lo último que se ha preguntado.
func mirado(t *testing.T, p *Pantalla) {
	t.Helper()
	hasta(t, func() bool { a := p.panel.imprentaP; return a != nil && !a.leyendo && a.de == p.Contenido })
	if a := p.panel.imprentaP; a.fallo != "" {
		t.Fatal(a.fallo)
	}
}

func (a *panelImprenta) fila(t *testing.T, codigo string) *filaDeProblema {
	t.Helper()
	f, _ := a.mandos.puestos["problema "+codigo].(*filaDeProblema)
	if f == nil {
		t.Fatalf("no dice nada de %s: %+v", codigo, a.informe.Problemas)
	}
	return f
}

// irA despliega un problema y va a su primer sitio, y devuelve su fila.
func (a *panelImprenta) irA(t *testing.T, codigo string) *filaAccesible {
	t.Helper()
	if !a.abiertos[codigo] {
		fyne.DoAndWait(a.fila(t, codigo).AlPulsar)
	}
	fyne.DoAndWait(a.mandos.puestos[codigo+" 0"].(*filaAccesible).AlPulsar)
	return a.mandos.puestos[codigo+" 0"].(*filaAccesible)
}

func (a *panelImprenta) escribir(campo, texto string) *ui.Entrada {
	e := a.mandos.puestos[campo].(*ui.Entrada)
	fyne.DoAndWait(func() {
		e.PonerTexto(texto)
		e.AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn})
	})
	return e
}

func enmarcado(p *Pantalla, n int) *Rect {
	for _, m := range p.hojas[n-1].marcas {
		if _, es := m.objeto.(*cajaDeEtiqueta); es {
			return &m.Rect
		}
	}
	return nil
}

func TestImprentaDiceQueSaldraMalYDonde(t *testing.T) {
	p, a, _, _ := conImprenta(t)
	for _, x := range []string{"Puede salir mal", "Conviene saberlo", "No dice para qué papel está preparado", "Cian", "Negro"} {
		if !diceElPanel(p, x) {
			t.Errorf("no dice «%s»", x)
		}
	}
	if diceElPanel(p, "Saldrá mal") || diceElPanel(p, "No se ha encontrado nada que vaya a salir mal.") {
		t.Error("dice que hay errores, o que no hay nada")
	}
	if f := a.fila(t, "tintaExcesiva"); f.Nombre != "Más tinta de la que aguanta el papel · 1" || f.tinta != "warning-text" {
		t.Errorf("la fila es %q en %s", f.Nombre, f.tinta)
	}
	if f := a.fila(t, "sinCorte"); f.tinta != "text-muted" || f.icono != iconos.Informacion {
		t.Errorf("lo que solo conviene saber va en %s", f.tinta)
	}
	f := a.irA(t, "tintaExcesiva")
	if f.Nombre != "Página 1. Forma · 390 %" || !f.elegida {
		t.Errorf("el sitio es %q", f.Nombre)
	}
	if r := enmarcado(p, 1); r == nil || r[0] < 90 || r[0] > 100 || r[2] < 300 || r[2] > 310 {
		t.Errorf("enmarca %v", r)
	}
	if f := a.irA(t, "rayaFina"); f.Nombre != "Página 1. 0,1 pt" {
		t.Errorf("la raya es %q", f.Nombre)
	}
	if r := enmarcado(p, 1); r == nil || r[3]-r[1] < 4 {
		t.Errorf("la raya se enmarca con %v", r)
	}
	a.irA(t, "colorDePantalla")
	if p.PaginaActual != 2 || enmarcado(p, 1) != nil || enmarcado(p, 2) == nil {
		t.Errorf("está en la página %d", p.PaginaActual)
	}
	fyne.DoAndWait(func() { p.ponerPapel(papelNoche) })
	if x := p.hojas[1].marcas[len(p.hojas[1].marcas)-1].objeto.(*cajaDeEtiqueta); x.papel != papelNoche {
		t.Error("de noche, el marco sigue siendo el de día")
	}
	fyne.DoAndWait(func() { p.panel.Abrir(PanelPaginas) })
	if enmarcado(p, 2) != nil {
		t.Error("con otro panel, el marco sigue")
	}
}

func TestSinNadaQueSalgaMalSeDice(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, pdfDeHojas("0 0 0 1 k 100 500 200 100 re f\n"))
	fyne.DoAndWait(p.abrirImprenta)
	mirado(t, p)
	if !diceElPanel(p, "No se ha encontrado nada que vaya a salir mal.") || !diceElPanel(p, "Conviene saberlo") {
		t.Errorf("con %+v no lo dice", p.panel.imprentaP.informe.Problemas)
	}
}

func TestLosLimitesDeLaImprentaSeCambian(t *testing.T) {
	p, a, _, _ := conImprenta(t)
	fyne.DoAndWait(a.mandos.puestos["opciones"].(*filaDeProblema).AlPulsar)
	e := a.escribir("tinta", "9000")
	mirado(t, p)
	if e.Texto() != "400" || a.informe.Limites.Tinta != 400 || a.mandos.puestos["problema tintaExcesiva"] != nil {
		t.Errorf("con %s se mira con %g", e.Texto(), a.informe.Limites.Tinta)
	}
	antes := a.turno
	a.escribir("tinta", "mucha")
	if e.Texto() != "400" || a.turno != antes {
		t.Errorf("con letras queda %q", e.Texto())
	}
	a.escribir("tinta", "")
	mirado(t, p)
	if e := a.mandos.puestos["tinta"].(*ui.Entrada); e.Texto() != "330" || a.fila(t, "tintaExcesiva") == nil {
		t.Errorf("vacío queda %q", e.Texto())
	}
}

func TestElPapelDeLaImprenta(t *testing.T) {
	carpeta := t.TempDir()
	antes := elegirPerfilICC
	t.Cleanup(func() { elegirPerfilICC = antes })
	ruta := filepath.Join(carpeta, "prensa.icc")
	if err := os.WriteFile(ruta, []byte("no lo es"), 0o600); err != nil {
		t.Fatal(err)
	}
	elegirPerfilICC = func(string) ([]string, error) { return []string{ruta}, nil }

	p, a, d, w := conImprenta(t)
	papel := func() *ui.Selector { return a.mandos.puestos["papel"].(*ui.Selector) }
	if s := papel(); s.Opciones[s.Elegida] != "Papel estucado (FOGRA39)" || a.informe.Limites.Tinta != 330 {
		t.Errorf("empieza en %d con %g", s.Elegida, a.informe.Limites.Tinta)
	}
	fyne.DoAndWait(func() {
		papel().AlElegir(1)
		papel().AlElegir(2) // sin esperar a la de antes, que ya no cuenta
	})
	mirado(t, p)
	if a.informe.Limites.Tinta != 240 {
		t.Errorf("en un periódico la tinta es %g", a.informe.Limites.Tinta)
	}
	fyne.DoAndWait(func() { papel().AlElegir(len(papel().Opciones) - 1) })
	hasta(t, func() bool { return a.papel == perfilAjeno && !a.leyendo })
	if s := papel(); s.Opciones[s.Elegida] != "prensa.icc" {
		t.Errorf("con un perfil dice %v, el %d", s.Opciones, s.Elegida)
	}
	// Ese perfil no vale: lo dice el motor, y el diálogo sigue abierto.
	fyne.DoAndWait(accionDe(t, p.panel.raiz, "Hacer copia para imprenta…").AlPulsar)
	var dialogo []fyne.CanvasObject
	fyne.DoAndWait(func() {
		todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) { dialogo = append(dialogo, o) })
		pulsarElDe(t, w, "Hacer la copia")
	})
	if !dice(dialogo, "prensa.icc") {
		t.Error("el diálogo no dice para qué papel es")
	}
	hasta(t, func() bool { return !p.Trabajando })
	if p.dialogo == nil || !strings.HasPrefix(p.dialogo.fallo, "Ese fichero no es el perfil de una imprenta") || len(d.nombres()) != 1 {
		t.Errorf("con un perfil malo: %q", p.Error)
	}
}

// Un perfil que no se puede leer se dice y no cambia el papel; el que se lee es el elegido, aunque
// el documento declare otro.
func TestElPerfilQueNoSePuedeLeer(t *testing.T) {
	antes := elegirPerfilICC
	t.Cleanup(func() { elegirPerfilICC = antes })
	ruta := filepath.Join(t.TempDir(), "prensa.icc")
	elegirPerfilICC = func(string) ([]string, error) { return []string{ruta}, nil }
	p, a, _, _ := conImprenta(t)
	pedir := func() { fyne.DoAndWait(a.elegirPerfil) }
	pedir()
	hasta(t, func() bool { return a.fallo != "" })
	if !diceElPanel(p, a.fallo) || a.papel == perfilAjeno || a.elegido {
		t.Errorf("sin poder leerlo, el papel es %q", a.papel)
	}
	if err := os.WriteFile(ruta, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	pedir()
	hasta(t, func() bool { return a.papel == perfilAjeno && !a.leyendo })
	if !a.elegido {
		t.Error("el papel elegido no cuenta como elegido")
	}
}

// La copia sale para el papel elegido y sin comentarios, y se abre.
func TestLaCopiaParaImprenta(t *testing.T) {
	var abre string
	p, a, d, w := conImprenta(t, func(p *Pantalla) { p.AlAbrirRuta = func(ruta string) { abre = ruta } })
	fyne.DoAndWait(func() {
		p.comentar([]AnotacionNueva{{Tipo: "rectangulo", Rect: &Rect{50, 50, 200, 150}, Color: ColorARGB("#123456"), Grosor: 2}})
	})
	hasta(t, func() bool { return len(p.Contenido.Anotaciones) == 1 && !p.Trabajando })
	mirado(t, p) // el documento ha cambiado, y se vuelve a mirar
	a.fila(t, "comentarios")
	fyne.DoAndWait(func() { a.mandos.puestos["papel"].(*ui.Selector).AlElegir(1) })
	mirado(t, p)

	// copiar rellena el diálogo, la hace y dice lo ancha que es y si lleva el comentario.
	copiar := func(rellenar func(fyne.CanvasObject)) (datos []byte, ancho float64, conComentario bool) {
		t.Helper()
		fyne.DoAndWait(accionDe(t, p.panel.raiz, "Hacer copia para imprenta…").AlPulsar)
		fyne.DoAndWait(func() {
			todos(w.Canvas().Overlays().Top(), rellenar)
			pulsarElDe(t, w, "Hacer la copia")
		})
		hasta(t, func() bool { return !p.Trabajando && p.dialogo == nil })
		d.mu.Lock()
		datos = d.contenido[d.ficheros[len(d.ficheros)-1].ID][0]
		d.mu.Unlock()
		copia, err := motor.LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		inf := motor.RevisarImprentaPDF(copia, motor.OpcionesDeImprenta{})
		if inf.Declara != "PDF/X-4" || inf.Condicion != "FOGRA47" {
			t.Errorf("la copia dice %s para %s", inf.Declara, inf.Condicion)
		}
		for _, x := range inf.Problemas {
			conComentario = conComentario || x.Codigo == "colorDePantalla" && x.Sitios[0].Pagina == 0
		}
		pg, _ := copia.Pagina(0)
		return datos, pg.Ancho, conComentario
	}
	datos, ancho, conComentario := copiar(func(fyne.CanvasObject) {})
	if abre != "/Nóminas/Contrato (imprenta).pdf" || ancho != 595 || conComentario {
		t.Errorf("de serie se abre %q, de %g, con comentario %v", abre, ancho, conComentario)
	}
	entera, ancho, conComentario := copiar(func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Entrada:
			x.PonerTexto(map[string]string{"Título": "Folleto", "Sangre (mm)": "5"}[x.Rotulo])
		case *casillaNativa:
			x.Tapped(&fyne.PointEvent{})
		}
	})
	if ancho < 670 || ancho > 673 || !conComentario || !bytes.Contains(entera, []byte("Folleto")) {
		t.Errorf("con todo mide %g, con comentario %v", ancho, conComentario)
	}

	// La copia ya dice para qué papel es, y es el que se propone.
	p, _, _ = abrirDeVerdad(t, datos)
	fyne.DoAndWait(p.abrirImprenta)
	hasta(t, func() bool { return p.panel.imprentaP.papel == "" })
	mirado(t, p)
	a = p.panel.imprentaP
	if s := a.mandos.puestos["papel"].(*ui.Selector); s.Opciones[s.Elegida] != "El del documento (FOGRA47)" || a.informe.Limites.Tinta != 300 {
		t.Errorf("la copia se mira para %v, el %d, con %g", s.Opciones, s.Elegida, a.informe.Limites.Tinta)
	}
}

// En el teléfono el panel tapa la página: ir a un sitio lo cierra. Y todo tiene sitio para el dedo.
func TestImprentaEnElTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, a, _, w := conImprenta(t)
	fyne.DoAndWait(func() { w.Resize(fyne.NewSize(390, 844)); p.abrirImprenta() })
	fyne.DoAndWait(a.mandos.puestos["opciones"].(*filaDeProblema).AlPulsar)
	fyne.DoAndWait(a.mandos.puestos["ver"].(*casillaNativa).AlPulsar)
	hasta(t, func() bool { return a.mandos.puestos["tinta Cyan"] != nil })
	for nombre, x := range a.mandos.puestos {
		if _, es := x.(*valorDeTinta); es {
			continue
		}
		if h := x.Size().Height; h < 44 {
			t.Errorf("%s mide %g", nombre, h)
		}
	}
	fyne.DoAndWait(a.mandos.puestos["ver"].(*casillaNativa).AlPulsar)
	a.irA(t, "tintaExcesiva")
	if p.PanelAbierto || enmarcado(p, 1) == nil {
		t.Error("el panel sigue delante, o no se enmarca")
	}
}

// Un código sin texto dejaría una fila en blanco, y sobre la copia no se promete lo que no se
// puede comprobar.
func TestLosTextosDeLaImprenta(t *testing.T) {
	t.Parallel()
	fuente := webref.Read(t, "apps/nucleo/pdf/pdfimprenta.go")
	codigos := regexp.MustCompile(`(?m)^\timprenta\w+ += "([a-z][a-zA-Z]+)"`).FindAllStringSubmatch(fuente, -1)
	for _, m := range codigos {
		if textosDeImprenta[m[1]] == "" && !slices.Contains([]string{"error", "aviso", "nota"}, m[1]) {
			t.Errorf("%s no tiene texto", m[1])
		}
	}
	if len(codigos) != len(textosDeImprenta)+len(nivelesDeImprenta) {
		t.Errorf("el motor tiene %d códigos y niveles, y aquí hay %d y %d", len(codigos), len(textosDeImprenta), len(nivelesDeImprenta))
	}
	lenguas, _ := fs.Glob(catalogos.Docs(), "*.json")
	if len(lenguas) != 26 {
		t.Errorf("hay %d lenguas", len(lenguas))
	}
	for _, l := range lenguas {
		raw, _ := fs.ReadFile(catalogos.Docs(), l)
		textos := regexp.MustCompile(`"pdf\.press[^"]*": "[^"]*"`).FindAllString(string(raw), -1)
		if len(textos) < 40 {
			t.Errorf("%s: solo %d textos", l, len(textos))
		}
		for _, x := range textos {
			if regexp.MustCompile(`(?i)[cszċ]ertifi`).MatchString(x) {
				t.Errorf("%s: %s", l, x)
			}
		}
	}
	p := NuevaPantalla(traductorES(t))
	err := &api.Error{Status: 422, Body: `{"code":"pdf_print_fonts","params":{"fuentes":"Rara, Otra"}}`}
	if s := p.mensajeDeError(err, "pdf.error.open"); !strings.HasSuffix(s, ": Rara, Otra") {
		t.Errorf("dice %q", s)
	}
}
