// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// abrirElDeVista abre uno de los diálogos de esta tanda y espera a que se vea.
func abrirElDeVista(t *testing.T, p *Pantalla, d Dialogo) *dialogoAbierto {
	t.Helper()
	p.abrirDialogo(d)
	if p.dialogo == nil {
		t.Fatal("no se abre")
	}
	return p.dialogo
}

// guardadoCon espera a que en la unidad haya un fichero más y lo devuelve.
func guardadoCon(t *testing.T, p *Pantalla, d *driveDePrueba, cuantos int) (string, *motor.PDFDoc) {
	t.Helper()
	hasta(t, func() bool { return len(d.nombres()) == cuantos && !p.Trabajando })
	return d.ultimo(t)
}

func pulsarDelPie(t *testing.T, a *dialogoAbierto) {
	t.Helper()
	if a.botonAplicar == nil || a.botonAplicar.Inerte {
		t.Fatal("el botón de aplicar está apagado")
	}
	test.Tap(a.botonAplicar)
}

// pulsarElDe pulsa, en lo que se ve encima, el botón con ese rótulo.
func pulsarElDe(t *testing.T, w fyne.Window, rotulo string) {
	t.Helper()
	var hay fyne.Tappable
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Boton:
			if x.Texto == rotulo {
				hay = x
			}
		case *Accion:
			if x.Texto == rotulo {
				hay = x
			}
		}
	})
	if hay == nil {
		t.Fatalf("no se ve «%s»", rotulo)
	}
	hay.Tapped(&fyne.PointEvent{})
}

// ---- 2. El organizador ----

// Se mueve, se gira, se duplica y se quita, y sale una copia así; el original no cambia.
func TestElOrganizadorSacaLaCopiaComoSeHaDejado(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(5, "texto"))
	p.montarDialogo("x", ui.DialogoXL, func(a *dialogoAbierto) pintaDialogo { return nuevoOrganizador(a).vista })
	a := p.dialogo
	o := nuevoOrganizador(a)
	a.pintar = o.vista
	a.rehacer()
	w.Resize(fyne.NewSize(1280, 801))
	if !a.botonAplicar.Inerte {
		t.Error("sin haber tocado nada se puede aplicar")
	}
	hasta(t, func() bool { return o.dibujos[1] != nil && !o.pidiendo })

	// La 5, arrastrada con el ratón delante de la 1.
	quinta := o.piezas[5].raton
	quinta.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(5, 5).Subtract(quinta.Position())}})
	if o.hueco != 0 {
		t.Fatalf("caería delante de la %d", o.hueco)
	}
	quinta.DragEnd()
	// La 2, con el teclado: Alt+→.
	o.piezas[2].TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyRight, Modifier: fyne.KeyModifierAlt})
	// La 1, girada y duplicada; la 4, fuera.
	o.piezas[1].Tapped(nil)
	o.poner(girarCartas(o.cartas, o.elegidas, 90))
	o.poner(duplicarCartas(o.cartas, o.elegidas))
	o.alternar(1)
	o.piezas[4].Tapped(nil)
	o.piezas[4].TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if o.piezas[1].Nombre != "Página 1 · 90°" {
		t.Errorf("el nombre de la girada es %q", o.piezas[1].Nombre)
	}
	pulsarDelPie(t, a)
	nombre, doc := guardadoCon(t, p, d, 2)
	if got := hojasDe(t, doc); got != "5,1,1,3,2" {
		t.Errorf("queda %s", got)
	}
	pag, err := doc.Pagina(1)
	if err != nil || pag.Rotacion != 90 {
		t.Errorf("la girada queda a %d° (%v)", pag.Rotacion, err)
	}
	if !strings.Contains(nombre, p.t("pdf.suffix.organized")) || a.abierto() {
		t.Errorf("la copia se llama %q y el diálogo sigue abierto: %v", nombre, a.abierto())
	}
	if d.versiones("opaco-1") != 1 {
		t.Error("ha cambiado el original")
	}
}

// Dos se intercambian, y más, al revés.
func TestElOrganizadorInvierteLasElegidas(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(5, "texto"))
	p.montarDialogo("x", ui.DialogoXL, func(a *dialogoAbierto) pintaDialogo { return nuevoOrganizador(a).vista })
	a := p.dialogo
	o := nuevoOrganizador(a)
	a.pintar = o.vista
	a.rehacer()
	cambiar := func() (hay *ui.BotonIcono) {
		todos(a.cuerpo, func(x fyne.CanvasObject) {
			if b, ok := x.(*ui.BotonIcono); ok && (b.Rotulo == p.t("pdf.organizer.swap") || b.Rotulo == p.t("pdf.op.invertir")) {
				hay = b
			}
		})
		return hay
	}
	for i, id := range []int{2, 5, 1} {
		o.alternar(id)
		quiero := "pdf.organizer.swap"
		if i == 2 {
			quiero = "pdf.op.invertir"
		}
		if b := cambiar(); b.Inerte != (i == 0) || b.Rotulo != p.t(quiero) {
			t.Errorf("con %d elegidas, %q y apagado es %v", i+1, b.Rotulo, b.Inerte)
		}
	}
	cambiar().AlPulsar()
	o.alternar(1)
	cambiar().AlPulsar()
	pulsarDelPie(t, a)
	// Al revés las tres, y luego se cambian la 2 y la 5.
	if _, doc := guardadoCon(t, p, d, 2); hojasDe(t, doc) != "2,5,3,4,1" {
		t.Errorf("queda %s", hojasDe(t, doc))
	}
}

func TestElOrganizadorNoDejaElDocumentoSinPaginas(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	a := abrirElDeVista(t, p, DialogoPaginas)
	o := nuevoOrganizador(a)
	a.pintar = o.vista
	a.rehacer()
	o.alternarTodas()
	o.quitar()
	if len(o.cartas) != 0 || !a.botonAplicar.Inerte {
		t.Error("se puede guardar un documento sin páginas")
	}
}

// ---- 3. Dónde y cómo va una marca o una numeración ----

func TestLasOpcionesDeCapaLleganAlMotorYLosTopesSeVen(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	a := abrirElDeVista(t, p, DialogoCapas)
	k := nuevoDialogoCapas(a, "bates")
	a.pintar = k.vista
	k.desplegadas = true
	a.rehacer()
	k.texto.PonerTexto("EXP-")
	k.posicion = "superior-izquierda"
	k.numeros["desde"].PonerTexto("41")
	k.numeros["digitos"].PonerTexto("99") // pasa de 12
	k.paginas.entrada.PonerTexto("2-3")
	k.enviar()
	if len(d.nombres()) != 1 || p.Trabajando || !k.numeros["digitos"].Invalida || k.numeros["digitos"].Texto() != "12" {
		t.Fatalf("un número fuera de sus topes no se enseña corregido antes de mandarlo: %q", k.numeros["digitos"].Texto())
	}
	k.numeros["digitos"].PonerTexto("4")
	k.paginas.entrada.PonerTexto("2-9")
	k.enviar()
	if len(d.nombres()) != 1 || p.Trabajando {
		t.Fatal("se mandan páginas que no existen")
	}
	k.paginas.entrada.PonerTexto("2-3")
	k.enviar()
	_, doc := guardadoCon(t, p, d, 2)
	for i, quiero := range []string{"", "EXP-0041", "EXP-0042"} {
		texto, err := doc.TextoPlano(i)
		if err != nil || strings.Contains(texto, "EXP") != (quiero != "") || !strings.Contains(texto, quiero) {
			t.Errorf("la página %d dice %q y tendría que llevar %q (%v)", i+1, texto, quiero, err)
		}
	}
	// Una marca de agua no lleva posición ni primer número: lo elegido antes no se manda.
	k.op = "marca-agua"
	if c, _ := k.cambio(); c.Campos["posicion"] != "" || c.Campos["desde"] != "" || c.Campos["paginas"] != "2-3" {
		t.Errorf("una marca de agua manda %v", c.Campos)
	}
}

// ---- 9, 15 y 17. Recomponer ----

func TestRecomponerIntercalaParteYReparte(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(3, "caras"))
	d.meter("reversos.pdf", bytes.ReplaceAll(paginasDeTexto(3, "dorsos"), []byte("Hoja "), []byte("Hoja 1")))
	abrir := func(op string) (*dialogoAbierto, *dialogoRecomponer) {
		a := abrirElDeVista(t, p, DialogoRecomponer)
		r := nuevoDialogoRecomponer(a)
		r.cual = slices.IndexFunc(recomposiciones, func(x recomposicion) bool { return x.op == op })
		a.pintar = r.vista
		a.rehacer()
		return a, r
	}
	a, r := abrir("intercalar")
	pulsarDelPie(t, a)
	if len(d.nombres()) != 2 || !r.ruta.Invalida {
		t.Fatal("sin decir con cuál se intercala, se manda")
	}
	r.ruta.PonerTexto("/Nóminas/reversos.pdf")
	r.invertir = true
	pulsarDelPie(t, a)
	_, doc := guardadoCon(t, p, d, 3)
	if got := hojasDe(t, doc); got != "1,13,2,12,3,11" {
		t.Errorf("intercalado e invertido queda %s", got)
	}

	// Partir: aquí no hay ninguna apaisada, y se dice sin preguntarle al motor.
	a, r = abrir("partir")
	if !a.botonAplicar.Inerte || !r.sinApaisadas() {
		t.Error("sin páginas apaisadas deja partir")
	}
	r.paginas.entrada.PonerTexto("2")
	r.corte = 30
	pulsarDelPie(t, a)
	if _, doc = guardadoCon(t, p, d, 4); doc.NumPaginas() != 4 {
		t.Errorf("partir una de tres deja %d páginas", doc.NumPaginas())
	}

	// En cuadrícula se parten todas, y una sola casilla no parte nada.
	a, r = abrir("cuadricula")
	que := selectorDe(t, a, p.t("pdf.recompose.what"))
	if que.Valor() != p.t("pdf.recompose.grid") {
		t.Errorf("en cuadrícula, se ve elegido %q", que.Valor())
	}
	for _, x := range [][3]string{{"1", "1", "no"}, {"11", "1", "no"}, {"2", "0", "no"}, {"2", "", "no"}, {"-1", "-3", "no"}, {"1", "2", ""}, {"3", "2", ""}} {
		r.columnas.PonerTexto(x[0])
		r.filas.PonerTexto(x[1])
		if a.botonAplicar.Inerte != (x[2] == "no") {
			t.Errorf("con %s × %s, apagado es %v", x[0], x[1], a.botonAplicar.Inerte)
		}
	}
	r.columnas.PonerTexto("0")
	que.AlElegir(slices.Index(que.Opciones, p.t("pdf.recompose.booklet")))
	if a.botonAplicar.Inerte {
		t.Error("las columnas de la cuadrícula no dejan hacer un folleto")
	}
	que.AlElegir(slices.Index(que.Opciones, p.t("pdf.recompose.grid")))
	r.columnas.PonerTexto("3")
	r.derecha = true
	r.paginas.entrada.PonerTexto("1-2")
	if c := r.cambio().Campos; !maps.Equal(c, map[string]string{"op": "partir", "columnas": "3", "filas": "2", "derecha": "1", "paginas": "1-2"}) {
		t.Errorf("se manda %v", c)
	}
	pulsarDelPie(t, a)
	if _, doc = guardadoCon(t, p, d, 5); doc.NumPaginas() != 6+6+1 {
		t.Errorf("partir dos en seis deja %d páginas", doc.NumPaginas())
	}

	for op, quiero := range map[string]string{"varias": "1+2,3", "folleto": "1,2+3"} {
		a, _ = abrir(op)
		if !strings.Contains(textoDe(a.cuerpo), p.t("pdf.recompose.flattens")) {
			t.Errorf("%s no dice qué se pierde", op)
		}
		n := len(d.nombres())
		pulsarDelPie(t, a)
		if _, doc = guardadoCon(t, p, d, n+1); hojasDe(t, doc) != quiero {
			t.Errorf("%s queda %s y no %s", op, hojasDe(t, doc), quiero)
		}
	}
}

// ---- 10. Dividir ----

func TestDividirGuardaUnFicheroPorTrozo(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(5, "texto"))
	a := abrirElDeVista(t, p, DialogoDividir)
	v := nuevoDialogoDividir(a)
	a.pintar = v.vista
	v.cada.PonerTexto("2")
	a.rehacer()
	pulsarDelPie(t, a)
	hasta(t, func() bool { return len(d.nombres()) == 4 && !p.Trabajando && !a.abierto() })
	if got := d.nombres()[1:]; !slices.Equal(got, []string{"Contrato (1 parte).pdf", "Contrato (2 parte).pdf", "Contrato (3 parte).pdf"}) {
		t.Errorf("los trozos se llaman %q", got)
	}
	if _, doc := d.ultimo(t); hojasDe(t, doc) != "5" {
		t.Errorf("en el último queda la %s", hojasDe(t, doc))
	}
	if !strings.Contains(p.Aviso, "3") || p.Copia != "" {
		t.Errorf("dice %q", p.Aviso)
	}
	// Más de cincuenta no: se dice y no se guarda ninguno.
	v.modo = "escritos"
	v.escritos.PonerTexto(strings.Repeat("1,", 51))
	if len(v.trozos()) != 0 {
		t.Error("se dejan hacer 51 ficheros")
	}
}

// Con capítulos se empieza por ellos, y se ofrecen donde en la web.
func TestDividirPorCapitulos(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(5, "texto"))
	p.Contenido.Indice = []Marcador{{Titulo: "Uno"}, {Titulo: "Dos", Pagina: 2}}
	a := abrirElDeVista(t, p, DialogoDividir)
	como := selectorDe(t, a, p.t("pdf.split.how"))
	if como.Valor() != p.t("pdf.split.chapters") || como.Elegida != 3 || len(como.Opciones) != 5 || como.Opciones[4] != p.t("pdf.split.ranges") {
		t.Errorf("de %q sale elegida la %d", como.Opciones, como.Elegida)
	}
	if !strings.Contains(textoDe(a.cuerpo), p.tv("pdf.split.count", i18n.Vars{"n": 2})) {
		t.Errorf("dice %q", textoDe(a.cuerpo))
	}
}

// Por tamaño y por las páginas en blanco lo dice el motor, y se ve lo que pesa de más y lo que se
// queda fuera.
func TestDividirPorTamanoYPorLasBlancas(t *testing.T) {
	// En blanco, la 1, la 3, la 4 y la 7.
	x := pdfsimple.Nuevo()
	for i, n := range []string{"", "2", "", "", "5", "6", ""} {
		if i > 0 {
			x.NuevaPagina()
		}
		if n != "" {
			x.Texto("Hoja "+n, "F1", 14)
		}
	}
	p, d, _ := abrirDeVerdad(t, x.Bytes())
	a := abrirElDeVista(t, p, DialogoDividir)
	v := nuevoDialogoDividir(a)
	a.pintar = v.vista
	a.rehacer()
	como := func(modo string) {
		t.Helper()
		s, _ := primero[*ui.Selector](objetosDe(a.cuerpo))
		s.AlElegir(slices.Index(v.modos, modo))
	}
	dice := func(clave string, vars i18n.Vars) bool { return strings.Contains(textoDe(a.cuerpo), p.tv(clave, vars)) }

	como("tamano")
	if !dice("pdf.working", nil) || !a.botonAplicar.Inerte {
		t.Errorf("mientras pregunta dice %q", textoDe(a.cuerpo))
	}
	antes := v.reloj
	v.megas.PonerTexto("0,001")
	if antes.Stop() {
		t.Error("va a preguntar por un tamaño que ya no está escrito")
	}
	if v.pedida != "" || dice("pdf.working", nil) || !a.botonAplicar.Inerte {
		t.Errorf("con un tamaño que no puede ser pregunta %q", v.pedida)
	}
	v.megas.PonerTexto("0,01")
	hasta(t, func() bool { return v.propuesta != nil })
	if v.pedida != `{"por":"tamano","maximo":10486}` || !dice("pdf.split.count", i18n.Vars{"n": len(v.propuesta.Partes)}) || a.botonAplicar.Inerte {
		t.Errorf("a %s contesta %q", v.pedida, textoDe(a.cuerpo))
	}
	dicha := v.propuesta
	v.megas.PonerTexto("0,010")
	if v.propuesta != dicha {
		t.Error("el mismo tamaño escrito de otra manera se vuelve a preguntar")
	}
	v.propuesta = &motor.DivisionPropuesta{Partes: []motor.ParteDeDivision{{Hasta: 1, Bytes: 10}, {Desde: 2, Hasta: 2, Bytes: 10487}, {Desde: 3, Hasta: 6, Bytes: 10486}}}
	a.rehacer()
	if !dice("pdf.split.over", i18n.Vars{"pages": "3"}) || dice("pdf.split.over", i18n.Vars{"pages": "3, 4-7"}) {
		t.Errorf("no dice cuál pasa: %q", textoDe(a.cuerpo))
	}
	if x := v.trozos(); len(x) != 3 || x[0].paginas != "1-2" || x[1].paginas != "3" || x[2].paginas != "4-7" {
		t.Errorf("saldrían %v", x)
	}

	como("cada")
	if dice("pdf.split.over", i18n.Vars{"pages": "3"}) {
		t.Error("cada tantas páginas sigue diciendo lo que pesa")
	}
	como("blancas")
	hasta(t, func() bool { return v.propuesta != nil })
	if v.pedida != `{"por":"blancas","maximo":0}` || !dice("pdf.split.skipped", i18n.Vars{"pages": "1, 3-4, 7"}) || !dice("pdf.split.count", i18n.Vars{"n": 2}) {
		t.Errorf("por las que están en blanco dice %q", textoDe(a.cuerpo))
	}
	pulsarDelPie(t, a)
	if _, doc := guardadoCon(t, p, d, 3); hojasDe(t, doc) != "5,6" {
		t.Errorf("en el último queda %s", hojasDe(t, doc))
	}
}

func TestDividirDiceQueElMotorNoPuede(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	a := abrirElDeVista(t, p, DialogoDividir)
	v := nuevoDialogoDividir(a)
	a.pintar = v.vista
	v.modo = "blancas"
	for _, x := range []struct {
		hay  motor.DivisionPropuesta
		dice string
	}{
		{motor.DivisionPropuesta{Partes: []motor.ParteDeDivision{{Hasta: 1}}}, p.t("pdf.split.noBlank")},
		{motor.DivisionPropuesta{Partes: []motor.ParteDeDivision{{}}, Blancas: []int{1}, HayMas: true}, p.tv("pdf.split.tooMany", i18n.Vars{"max": 50})},
		{motor.DivisionPropuesta{Blancas: []int{0, 1}}, p.tv("pdf.split.skipped", i18n.Vars{"pages": "1-2"})},
	} {
		v.pedida, v.propuesta = "x", &x.hay
		a.rehacer()
		if !strings.Contains(textoDe(a.cuerpo), x.dice) || !a.botonAplicar.Inerte {
			t.Errorf("no dice %q sino %q", x.dice, textoDe(a.cuerpo))
		}
	}
	v.propuesta, v.sinDivision = nil, "No se puede"
	a.rehacer()
	if !strings.Contains(textoDe(a.dlg.Pie), "No se puede") || strings.Contains(textoDe(a.cuerpo), p.t("pdf.working")) {
		t.Errorf("el pie dice %q", textoDe(a.dlg.Pie))
	}
	v.modo = "cada"
	a.rehacer()
	if strings.Contains(textoDe(a.dlg.Pie), "No se puede") {
		t.Error("el fallo sigue al dividir de otra manera")
	}

	// Lo que contesta a algo que ya no se pregunta no vale, y si no puede abrirlo se dice.
	listo := make(chan struct{}, 8)
	fyne.DoAndWait(func() {
		p.trasRed = func() { listo <- struct{}{} }
		v.modo = "blancas"
		v.preguntar()
		v.pedida = "otra cosa"
	})
	esperarRed(t, listo)
	if v.propuesta != nil {
		t.Errorf("se queda con %+v", v.propuesta)
	}
	fyne.DoAndWait(func() {
		p.doc = &Documento{pdf: p.doc.pdf, fichero: p.doc.fichero, datos: []byte("no es un PDF")}
		v.preguntar()
	})
	esperarRed(t, listo)
	if v.sinDivision == "" || !strings.Contains(textoDe(a.dlg.Pie), v.sinDivision) {
		t.Errorf("el pie dice %q", textoDe(a.dlg.Pie))
	}
}

// TestDividirDiceQueTrozosFaltan, en el pie y con el diálogo abierto; mientras se guarda, no.
func TestDividirDiceQueTrozosFaltan(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	a := abrirElDeVista(t, p, DialogoDividir)
	v := nuevoDialogoDividir(a)
	a.pintar = v.vista
	v.fallidos, v.van = []string{"1-2", "3"}, 1
	a.rehacer()
	falta := p.tv("pdf.split.failed", i18n.Vars{"pages": "1-2 · 3"})
	if strings.Contains(textoDe(a.dlg.Pie), falta) {
		t.Error("se dice lo que falta antes de acabar")
	}
	v.acabar(3)
	if !a.abierto() || !strings.Contains(textoDe(a.dlg.Pie), falta) {
		t.Errorf("abierto=%v, y el pie dice %q", a.abierto(), textoDe(a.dlg.Pie))
	}
}

// De un documento firmado se pregunta una vez, y no una por trozo ni ninguna.
func TestDividirUnFirmadoPreguntaUnaVez(t *testing.T) {
	p, d, w := abrirDeVerdad(t, firmado(t))
	if len(p.Contenido.Firmas) == 0 {
		t.Fatal("la muestra no está firmada")
	}
	a := abrirElDeVista(t, p, DialogoDividir)
	v := nuevoDialogoDividir(a)
	v.modo = "escritos"
	v.escritos.PonerTexto("1,1")
	a.pintar = v.vista
	a.rehacer()
	pulsarDelPie(t, a)
	if len(d.nombres()) != 1 || v.van != 0 {
		t.Fatal("ha empezado sin preguntar")
	}
	pulsarElDe(t, w, p.t("pdf.signatures.invalidate.apply"))
	hasta(t, func() bool { return len(d.nombres()) == 3 && !a.abierto() })
	if d.versiones("opaco-1") != 1 {
		t.Error("ha tocado el original firmado")
	}
}

// Recomponer un firmado pasa por la misma pregunta que cualquier cambio.
func TestOrganizarUnFirmadoPregunta(t *testing.T) {
	p, d, w := abrirDeVerdad(t, firmado(t))
	a := abrirElDeVista(t, p, DialogoPaginas)
	o := nuevoOrganizador(a)
	a.pintar = o.vista
	o.poner(girarCartas(o.cartas, elegidas{1: true}, 90))
	pulsarDelPie(t, a)
	hasta(t, func() bool {
		return !p.Trabajando && w.Canvas().Overlays().Top() != nil && len(w.Canvas().Overlays().List()) > 1
	})
	if len(d.nombres()) != 1 {
		t.Fatal("ha guardado la copia sin preguntar")
	}
	pulsarElDe(t, w, p.t("pdf.signatures.invalidate.apply"))
	hasta(t, func() bool { return len(d.nombres()) == 2 })
}

// ---- 13. Recortar ----

func TestRecortarDibujandoVuelveConLosMargenes(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	caja := p.Contenido.Paginas[0].Caja
	p.dibujarElRecorte()
	if p.barra.Herramienta != Recorte || p.franjaCorte() == nil {
		t.Fatal("no se dice que se está recortando")
	}
	p.zonaQueSeQueda(p.Contenido.Paginas[0], Rect{caja[0] + 50, caja[1] + 40, caja[2] - 30, caja[3] - 20.25})
	if p.barra.Herramienta != Mano || p.cortando || p.dialogo == nil || p.recorte.margenes != "50,40,30,20.3" {
		t.Errorf("vuelve con %q", p.recorte.margenes)
	}
	// Cambiar de herramienta a medias lo deja: la próxima zona se copia como imagen.
	p.dialogo.cerrar()
	p.dibujarElRecorte()
	elegir(p, Lapiz)
	if p.cortando {
		t.Error("con otra herramienta sigue recortando")
	}
}

// Quitar los márgenes blancos dibuja cada página: pasadas las que admite el motor no se
// manda nada, y se dice.
func TestQuitarMargenesBlancosTieneTope(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(motor.MaxPaginasSinMargenes+1, "x"))
	h := &dialogoHerramientas{recorte: &p.recorte}
	a := abrirElDeVista(t, p, DialogoHerramientas)
	h.a = a
	aviso := p.tv("pdf.crop.auto.limit", map[string]any{"max": motor.MaxPaginasSinMargenes})
	botones := func() (cortar, auto *Accion, texto string) {
		o := h.recortar(516)
		todos(o, func(x fyne.CanvasObject) {
			if b, ok := x.(*Accion); ok {
				switch b.Texto {
				case p.t("pdf.crop.auto"):
					auto = b
				case p.t("pdf.tools.crop.run"):
					cortar = b
				}
			}
		})
		return cortar, auto, textoDe(o)
	}
	cortar, auto, texto := botones()
	if cortar.Inerte || !auto.Inerte || !strings.Contains(texto, aviso) {
		t.Errorf("con %d páginas: recortar apagado %v, auto apagado %v, y dice %q", p.Contenido.Total, cortar.Inerte, auto.Inerte, texto)
	}
	p.recorte.paginas.entrada.PonerTexto("1-2")
	if _, auto, texto = botones(); auto.Inerte || strings.Contains(texto, aviso) {
		t.Error("con dos páginas elegidas no deja")
	}
	auto.Tapped(nil)
	_, doc := guardadoCon(t, p, d, 2)
	primera, _ := doc.Pagina(0)
	tercera, _ := doc.Pagina(2)
	if primera.Ancho >= tercera.Ancho || primera.Alto >= tercera.Alto {
		t.Errorf("la primera mide %v×%v y la tercera %v×%v", primera.Ancho, primera.Alto, tercera.Ancho, tercera.Alto)
	}
}

// ---- 16. Las imágenes ----

func TestLasImagenesDelDocumentoSeGuardanEnUnZip(t *testing.T) {
	dir := t.TempDir()
	carpetaDescargas = func() (string, error) { return dir, nil }
	defer func() { carpetaDescargas = ficheros.Carpeta }()
	foto := func(c color.Color) []byte {
		img := image.NewRGBA(image.Rect(0, 0, 40, 30))
		for i := range 40 * 30 {
			img.Set(i%40, i/40, c)
		}
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	fotos := make([]motor.ImagenAPagina, 0, 3)
	for _, c := range []color.Color{color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}, color.NRGBA{R: 255, A: 255}} {
		fotos = append(fotos, motor.ImagenAPagina{Datos: foto(c), Nombre: "f.png"})
	}
	datos, err := motor.ImagenesAPDF(fotos)
	if err != nil {
		t.Fatal(err)
	}
	p, _, _ := abrirDeVerdad(t, datos)
	a := abrirElDeVista(t, p, DialogoImagenes)
	v := nuevoDialogoImagenes(a)
	a.pintar = v.vista
	a.rehacer()
	hasta(t, func() bool { return v.va == 0 })
	if len(v.halladas) != 1 || v.halladas[0].mini == nil {
		t.Fatalf("en la primera página hay %d", len(v.halladas))
	}
	v.buscar(true)
	a.rehacer()
	hasta(t, func() bool { return v.va == 0 })
	if len(v.halladas) != 2 {
		t.Fatalf("en las tres páginas hay %d distintas", len(v.halladas))
	}
	pulsarDelPie(t, a)
	hasta(t, func() bool { return !a.abierto() })
	hay, _ := filepath.Glob(filepath.Join(dir, "*.zip"))
	if len(hay) != 1 {
		t.Fatalf("en descargas queda %v", hay)
	}
	z, err := zip.OpenReader(hay[0])
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	if len(z.File) != 2 {
		t.Errorf("el zip lleva %d", len(z.File))
	}
}

// Lo que prohíbe copiar apaga las imágenes, y lo que prohíbe imprimir, las hojas sueltas.
func TestLosPermisosDelPDFApaganSacarYImprimir(t *testing.T) {
	antes := sinImpresion
	sinImpresion = func() bool { return false }
	defer func() { sinImpresion = antes }()
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	p.Contenido.Permisos = Permisos{SoloConClaveDeDueno: true}
	p.barra.Elegir(PestOrganizar)
	p.Recomponer()
	for _, clave := range []string{"pdf.menu.images", "pdf.print.some"} {
		b := accionCon(p.barra.Objeto(), p.t(clave))
		if b == nil || !b.Inerte {
			t.Errorf("«%s» no sale apagado", p.t(clave))
		}
	}
	p.pedirPaginasQueImprimir()
	if p.hayAlgoDelante() {
		t.Error("se pregunta qué páginas imprimir de uno que no se deja")
	}
}

// ---- 20. Imprimir solo unas páginas ----

func TestImprimirUnasPaginasNoGuardaNada(t *testing.T) {
	var al []byte
	imprimirPDF = func(_ string, datos []byte) error { al = datos; return nil }
	defer func() { imprimirPDF = ficheros.ImprimirDatos }()
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(5, "texto"))
	p.imprimirPaginas(map[string]string{"paginas": "2,4-5"})
	hasta(t, func() bool { return !p.Trabajando })
	doc, err := motor.LeerPDF(al)
	if err != nil {
		t.Fatal(err)
	}
	if got := hojasDe(t, doc); got != "2,4,5" {
		t.Errorf("va al papel %s", got)
	}
	if len(d.nombres()) != 1 || d.versiones("opaco-1") != 1 {
		t.Error("imprimir ha dejado algo en la unidad")
	}
}

// Con la casilla, lo que va al papel son imágenes: nada que la impresora pueda cambiar.
func TestImprimirComoImagen(t *testing.T) {
	al := make(chan []byte, 1)
	imprimirPDF = func(_ string, datos []byte) error { al <- datos; return nil }
	antes := sinImpresion
	sinImpresion = func() bool { return false }
	defer func() { imprimirPDF, sinImpresion = ficheros.ImprimirDatos, antes }()
	p, _, w := abrirDeVerdad(t, paginasDeTexto(3, "texto"))
	for _, comoImagen := range []bool{false, true} {
		p.pedirPaginasQueImprimir()
		if comoImagen {
			c := unoDe(t, w.Canvas().Overlays().Top(), func(c *casillaNativa) bool { return c.rotulo == p.t("pdf.print.asImage") })
			c.AlCambiar(true)
		}
		pulsarElDe(t, w, p.t("pdf.menu.print"))
		doc, err := motor.LeerPDF(<-al)
		if err != nil {
			t.Fatal(err)
		}
		txt, err := doc.TextoPlano(0)
		if doc.NumPaginas() != 1 || err != nil || (strings.TrimSpace(txt) == "") != comoImagen {
			t.Errorf("como imagen %v: %d hojas, con «%s»", comoImagen, doc.NumPaginas(), txt)
		}
		hasta(t, func() bool { return !p.Trabajando })
	}
}

// La copia es para el papel y en ella las firmas se ven igual: ni se pregunta ni se toca el
// documento.
func TestImprimirUnasPaginasDeUnoFirmadoNoLoToca(t *testing.T) {
	var veces atomic.Int32 // se imprime desde otra rutina
	imprimirPDF = func(string, []byte) error { veces.Add(1); return nil }
	defer func() { imprimirPDF = ficheros.ImprimirDatos }()
	p, d, _ := abrirDeVerdad(t, firmado(t))
	p.imprimirPaginas(map[string]string{"paginas": "1"})
	hasta(t, func() bool { return veces.Load() == 1 && !p.Trabajando })
	if p.hayAlgoDelante() || p.Error != "" || len(p.Contenido.Firmas) == 0 {
		t.Errorf("pregunta: %v, error %q, firmas %d", p.hayAlgoDelante(), p.Error, len(p.Contenido.Firmas))
	}
	if len(d.nombres()) != 1 || d.versiones(p.doc.ID()) != 1 {
		t.Error("imprimir ha dejado algo en la unidad")
	}
}
