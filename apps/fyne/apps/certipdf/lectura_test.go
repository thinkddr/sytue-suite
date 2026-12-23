// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// ---- 14. Leer en voz alta ----

// vozDePrueba sustituye al sistema: apunta lo que se le manda decir y acaba cuando se le dice.
type vozDePrueba struct {
	dicho    []string
	con      []float64
	quien    []string
	calladas int
	fin      func()
}

func ponerVozDePrueba(t *testing.T, voces ...string) *vozDePrueba {
	t.Helper()
	v := &vozDePrueba{}
	a, b, c := hablar, hablarCon, vocesDelSistema
	t.Cleanup(func() { hablar, hablarCon, vocesDelSistema = a, b, c })
	hablarCon = func(texto, _, nombre string, velocidad float64, fin func()) (func(), error) {
		v.dicho, v.con, v.quien, v.fin = append(v.dicho, texto), append(v.con, velocidad), append(v.quien, nombre), fin
		return func() { v.calladas++ }, nil
	}
	hablar = func(texto, idioma string, fin func()) (func(), error) { return hablarCon(texto, idioma, "", 1, fin) }
	vocesDelSistema = func(string) []string { return voces }
	return v
}

func TestLaLecturaSePausaYSigueYElVisorVaConElla(t *testing.T) {
	v := ponerVozDePrueba(t, "Mónica", "Jorge")
	a := memoriaDePrueba{}
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(3, "Una frase corta."), func(p *Pantalla) { p.Almacen = a })
	p.leer()
	hasta(t, func() bool { return len(v.dicho) == 1 && p.lee.conVoces })
	acaba := func() {
		p.lee.rapidas = 0 // aquí ninguna tarda lo que tarda una voz
		v.fin()
	}
	acaba()
	if len(v.dicho) != 2 || p.PaginaActual != 2 {
		t.Fatalf("tras la primera página ha dicho %q y se ve la %d", v.dicho, p.PaginaActual)
	}
	p.pausarLectura(true)
	v.fin() // callarla también avisa de que ha acabado
	if v.calladas != 1 || len(v.dicho) != 2 || !p.lee.pausa || p.franjaLectura() == nil {
		t.Errorf("en pausa ha callado %d veces y dicho %q", v.calladas, v.dicho)
	}
	p.pausarLectura(false)
	if len(v.dicho) != 3 || v.dicho[2] != v.dicho[1] {
		t.Errorf("al seguir no repite la frase: %q", v.dicho)
	}
	p.ajustarVoz(1.5, "Jorge")
	if v.con[len(v.con)-1] != 1.5 || v.quien[len(v.quien)-1] != "Jorge" || a[claveVoz] != `{"velocidad":1.5,"voz":"Jorge"}` {
		t.Errorf("lee a %v con %q y guarda %s", v.con, v.quien, a[claveVoz])
	}
	acaba()
	acaba()
	if p.lee.enMarcha() || p.barra.Leyendo || p.franjaLectura() != nil {
		t.Error("al acabar el documento la lectura sigue en marcha")
	}
	// La próxima vez, con la misma voz.
	p.leer()
	hasta(t, func() bool { return len(v.quien) == 6 })
	if v.quien[5] != "Jorge" || v.con[5] != 1.5 {
		t.Errorf("la siguiente lectura va con %q a %v", v.quien[5], v.con[5])
	}
	p.dejarDocumento()
}

// Una voz que acaba nada más empezar no está hablando: se para en vez de pasar el
// documento entero de golpe.
func TestUnaVozQueNoSuenaSePara(t *testing.T) {
	v := ponerVozDePrueba(t)
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(8, "Una frase corta."))
	p.leer()
	hasta(t, func() bool { return len(v.dicho) > 0 })
	for range 5 {
		if p.lee.enMarcha() {
			v.fin()
		}
	}
	if p.lee.enMarcha() || p.Aviso != p.t("pdf.speak.unsupported") || p.PaginaActual > 3 {
		t.Errorf("va por la %d y dice %q", p.PaginaActual, p.Aviso)
	}
}

// ---- 7. Los sellos ----

func TestElSelloLlevaFechaYNombreYSeRecuerda(t *testing.T) {
	a := memoriaDePrueba{}
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "texto"), func(p *Pantalla) { p.Almacen, p.Autor = a, "Ada Lovelace" })
	var puesto string
	pedir := func() *dialogoSello {
		p.pedirSello(func(s string) { puesto = s })
		d := &dialogoSello{
			dialogoDePaginas: dialogoDePaginas{a: p.dialogo}, listo: func(s string) { puesto = s },
			texto: entradaDialogo("", 0), ahora: time.Date(2026, 3, 9, 12, 0, 0, 0, time.UTC),
		}
		p.dialogo.pintar = d.vista
		p.dialogo.rehacer()
		return d
	}
	d := pedir()
	d.poner()
	if puesto != "" || !p.dialogo.abierto() {
		t.Fatal("sin texto se pone")
	}
	d.texto.PonerTexto("  Recibido  ")
	d.conFecha, d.conNombre, d.recordar = true, true, true
	p.dialogo.rehacer()
	if s := textoDe(w.Canvas().Overlays().Top()); !strings.Contains(s, "Recibido · Ada Lovelace · 9") {
		t.Errorf("la muestra dice %q", s)
	}
	d.poner()
	if !strings.HasPrefix(puesto, "Recibido · Ada Lovelace · 9") || p.dialogo != nil {
		t.Errorf("se pone %q", puesto)
	}
	if a[claveSellos] != `["Recibido"]` {
		t.Errorf("se guarda %s", a[claveSellos])
	}
	d = pedir()
	pulsarElDe(t, w, "Recibido")
	if d.texto.Texto() != "Recibido" {
		t.Error("el guardado no se puede elegir")
	}
	p.ponerSellosPropios(nil)
	if a[claveSellos] != "" {
		t.Error("al olvidar el último queda algo escrito")
	}
	// Lo que se escribe no pasa de sesenta letras.
	p.dialogo.cerrar()
	p.pedirSello(func(string) {})
	var campo *ui.Entrada
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok {
			campo = e
		}
	})
	campo.PonerTexto(strings.Repeat("ñ", 80))
	if n := len([]rune(campo.Texto())); n != largoDeSello {
		t.Errorf("deja escribir %d letras", n)
	}
}

// Con la herramienta, el sello elegido acaba en el documento.
func TestElSelloElegidoQuedaEnElPDF(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.anotacionDeCaja(Sello, 0, Rect{50, 50, 200, 100}, ColorARGB("#ff0000"), 1, p.anotar)
	pulsarElDe(t, w, p.t("pdf.stamp.paid"))
	pulsarElDe(t, w, p.t("pdf.stamp.place"))
	hasta(t, func() bool { return p.Contenido != nil && len(p.Contenido.Anotaciones) == 1 })
}

// ---- 8. Con qué se dibuja ----

func TestLaOpacidadElColorYElRellenoVanConLoQueSeDibuja(t *testing.T) {
	e := trazoDeSerie
	if a := e.conEstilo(AnotacionNueva{Tipo: "resaltado"}); a.Opacidad != 0.4 || a.ColorInterior != nil {
		t.Errorf("de fábrica se resalta %+v", a)
	}
	if a := e.conEstilo(AnotacionNueva{Tipo: "tinta"}); a.Opacidad != 1 {
		t.Errorf("de fábrica el lápiz va a %v", a.Opacidad)
	}
	e.resto, e.relleno = 55, "#00ff00"
	for tipo, relleno := range map[string]bool{"rectangulo": true, "elipse": true, "poligono": true, "nube": true, "linea": false, "tinta": false, "resaltado": false} {
		if a := e.conEstilo(AnotacionNueva{Tipo: tipo}); (a.ColorInterior != nil) != relleno {
			t.Errorf("%s: relleno %v", tipo, a.ColorInterior)
		}
	}
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.trazo.resto, p.trazo.relleno, p.trazo.color = 50, "#ffff00", "#123456"
	if hex, _ := p.tintaElegida(); hex != "#123456" {
		t.Errorf("se dibuja en %s", hex)
	}
	p.anotar([]AnotacionNueva{{Tipo: "rectangulo", Rect: &Rect{50, 50, 200, 150}, Color: ColorARGB("#123456"), Grosor: 2}})
	hasta(t, func() bool { return p.Contenido != nil && len(p.Contenido.Anotaciones) == 1 && !p.Trabajando })
	abierto(t, p)
	// Amarillo al 50 % sobre blanco, dentro del rectángulo.
	img := p.hojas[0].imagen
	k := float64(img.Bounds().Dx()) / p.Contenido.Paginas[0].Ancho
	r, g, b, _ := img.At(int(125*k), int((p.Contenido.Paginas[0].Alto-100)*k)).RGBA()
	if r>>8 < 250 || g>>8 < 250 || math.Abs(float64(b>>8)-128) > 4 {
		t.Errorf("dentro se ve %d,%d,%d", r>>8, g>>8, b>>8)
	}
}

func TestElColorEscritoSeEntiende(t *testing.T) {
	for s, quiero := range map[string]string{"\t#22C55E\n": "#22c55e", "22c55e": "#22c55e", "": "", "#22c55": "", "rojo": "", "#22c55g": ""} {
		if got := colorEscrito(s); got != quiero {
			t.Errorf("%q es %q", s, got)
		}
	}
	vistos := map[string]bool{}
	for _, c := range coloresOfrecidos() {
		vistos[hexDe(c)] = true
	}
	if len(vistos) != 4*columnasDeColor {
		t.Errorf("de los %d colores, hay %d distintos", 4*columnasDeColor, len(vistos))
	}
}

// ---- 12. Presentar ----

func TestPresentarPasaDePaginaYVuelveDondeSeQueda(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(4, "texto"))
	p.irSinApuntar(2)
	p.ponerPapel(papelNoche)
	p.presentar()
	x := p.presenta
	if x == nil || x.n != 2 || !x.w.FullScreen() {
		t.Fatal("no se abre a pantalla completa por la página que se mira")
	}
	x.w.Resize(fyne.NewSize(1280, 720))
	hasta(t, func() bool { return x.dibujos[2] != nil && x.dibujos[3] != nil })
	if c := x.dibujos[2].At(3, 3); !slices.Equal(rgbDe(c), rgbDe(ColorPapel)) {
		t.Errorf("presentada sale con el papel de la vista: %v", c)
	}
	x.tecla(fyne.KeySpace)
	x.Tapped(nil)
	x.tecla(fyne.KeyRight)
	if x.n != 4 {
		t.Errorf("va por la %d", x.n)
	}
	x.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 5)})
	x.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 5)}) // el mismo gesto
	if x.n != 3 {
		t.Errorf("con la rueda va por la %d", x.n)
	}
	x.tecla(fyne.KeyEscape)
	if p.presenta != nil || p.PaginaActual != 3 {
		t.Errorf("al salir se está en la %d", p.PaginaActual)
	}
	// Otro documento cierra la que haya.
	p.presentar()
	p.dejarDocumento()
	if p.presenta != nil {
		t.Error("sigue presentándose un documento cerrado")
	}
}

func rgbDe(c interface{ RGBA() (r, g, b, a uint32) }) []uint32 {
	r, g, b, _ := c.RGBA()
	return []uint32{r, g, b}
}

// Lo guardado que no se entiende no rompe nada.
func TestLoGuardadoRotoSeIgnora(t *testing.T) {
	a := memoriaDePrueba{claveModo: "violeta", claveVoz: "{", claveSellos: `{"a":1}`, claveSitios: `[{"documento":"opaco-1","pagina":-3}]`}
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"), func(p *Pantalla) { p.Almacen = a })
	if p.papel != papelBlanco || len(p.sellosPropios()) != 0 || p.PaginaActual != 1 {
		t.Errorf("papel %d, sellos %q, página %d", p.papel, p.sellosPropios(), p.PaginaActual)
	}
}
