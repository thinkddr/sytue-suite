// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"image/color"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// conCajasDeImprenta son cinco páginas: la segunda y la cuarta, apaisadas; la tercera dice por
// dónde se corta.
func conCajasDeImprenta(t *testing.T) []byte {
	t.Helper()
	datos := paginasDeTexto(5, "texto")
	leer := func() *motor.PDFDoc {
		doc, err := motor.LeerPDF(datos)
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}
	var err error
	if datos, err = motor.ApplyPageOperation("rotar", "2,4", "90", leer()); err != nil {
		t.Fatal(err)
	}
	r, err := motor.ApplyToolOperation(leer(), map[string]string{"op": "recortar", "caja": cajaCorte, "margenes": "10,20,30,40", "paginas": "3"})
	if err != nil {
		t.Fatal(err)
	}
	return r.Data
}

func apagadas(a *dialogoAbierto, claves ...string) (son []bool) {
	hay := accionesDe(objetosDe(a.cuerpo))
	for _, k := range claves {
		son = append(son, hay[a.t(k)][0].Inerte)
	}
	return son
}

// recorteDeAhora abre «Herramientas» y devuelve cómo pulsar uno de los botones de recortar y
// leer lo que sale.
func recorteDeAhora(t *testing.T, p *Pantalla, d *driveDePrueba) func(clave string) *motor.PDFDoc {
	t.Helper()
	cuantos := len(d.nombres())
	return func(clave string) *motor.PDFDoc {
		a := p.dialogo
		b := accionesDe(objetosDe(a.cuerpo))[a.t(clave)][0]
		if b.Inerte {
			t.Fatalf("«%s» está apagado", b.Texto)
		}
		b.AlPulsar()
		cuantos++
		_, doc := guardadoCon(t, p, d, cuantos)
		return doc
	}
}

func cajasDe(doc *motor.PDFDoc) (son []map[string][4]float64) {
	for _, x := range motor.IndexPages(doc, doc.NumPaginas(), time.Minute) {
		son = append(son, x.Cajas)
	}
	return son
}

func TestRecortarLasCajasDeLaImprenta(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, conCajasDeImprenta(t))
	a := abrirElDeVista(t, p, DialogoHerramientas)
	pulsa := recorteDeAhora(t, p, d)
	if got := apagadas(a, "pdf.tools.crop.run", "pdf.fields.reset"); !slices.Equal(got, []bool{false, true}) {
		t.Errorf("sin ninguna recortada, apagados %v", got)
	}
	if s := textoDe(a.cuerpo); !strings.Contains(s, a.t("pdf.crop.notRedact")) || strings.Contains(s, a.t("pdf.crop.box.help")) {
		t.Error("recortar lo que se ve no avisa de que no destruye nada")
	}
	elegirDe(t, a, a.t("pdf.crop.box"), a.t("pdf.crop.box.corte"))
	if s := textoDe(a.cuerpo); strings.Contains(s, a.t("pdf.crop.notRedact")) || !strings.Contains(s, a.t("pdf.crop.box.help")) {
		t.Error("las cajas de la imprenta se explican como si recortaran")
	}
	if apagadas(a, "pdf.fields.reset")[0] {
		t.Error("la tercera tiene corte y no se puede quitar")
	}
	entradaDe(t, a, a.t("pdf.tools.crop.margins")).PonerTexto("9,9,9,9")
	elegirDeRecorte(t, a, "pdf.pages.landscape")
	son := cajasDe(pulsa("pdf.tools.crop.run"))
	var con []int
	for i, x := range son {
		if c, hay := x[cajaCorte]; hay {
			con = append(con, i+1)
			if i != 2 && (c[0] != 9 || c[1] != 9) {
				t.Errorf("la %d se corta en %v", i+1, c)
			}
		}
		if _, hay := x[cajaRecorte]; hay {
			t.Errorf("la %d ha quedado recortada", i+1)
		}
	}
	if !slices.Equal(con, []int{2, 3, 4}) {
		t.Errorf("tienen corte %v", con)
	}

	// Quitarla de todas: las del documento abierto, que sigue siendo el de antes.
	if p.dialogo == nil {
		a = abrirElDeVista(t, p, DialogoHerramientas)
	}
	elegirDeRecorte(t, a, "pdf.pages.all")
	for i, x := range cajasDe(pulsa("pdf.fields.reset")) {
		if len(x) != 0 {
			t.Errorf("a la %d le queda %v", i+1, x)
		}
	}
}

// elegirDeRecorte elige cuáles en la sección de recortar, que es la primera que lo pregunta.
func elegirDeRecorte(t *testing.T, a *dialogoAbierto, clave string) {
	t.Helper()
	s := cualesDeRecorte(t, a)
	s.AlElegir(slices.Index(s.Opciones, a.t(clave)))
}

func cualesDeRecorte(t *testing.T, a *dialogoAbierto) *ui.Selector {
	t.Helper()
	for _, o := range objetosDe(a.cuerpo) {
		if s, ok := o.(*ui.Selector); ok && s.Rotulo == a.t("pdf.pages.which") {
			return s
		}
	}
	t.Fatal("no se puede elegir cuáles")
	return nil
}

// Lo escrito para recortar se queda al cerrar, y el documento puede ser otro al volver.
func TestRecortarTrasCambiarElDocumento(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, conCajasDeImprenta(t))
	a := abrirElDeVista(t, p, DialogoHerramientas)
	elegirDeRecorte(t, a, "pdf.pages.landscape")
	a.cerrar()
	// Ahora tiene dos páginas, una apaisada y ya recortada.
	p.Contenido.Paginas = slices.Clone(p.Contenido.Paginas[:2])
	p.Contenido.Total = 2
	p.Contenido.Paginas[1].Cajas = map[string][4]float64{cajaRecorte: {1, 2, 30, 40}}
	a = abrirElDeVista(t, p, DialogoHerramientas)
	if apagadas(a, "pdf.fields.reset")[0] {
		t.Error("hay una recortada y no se puede volver a la hoja entera")
	}
	if got := p.recorte.paginas.elegidas(); !slices.Equal(got, []int{2}) {
		t.Errorf("las apaisadas son %v", got)
	}
	elegirDeRecorte(t, a, "pdf.pages.portrait")
	if s := cualesDeRecorte(t, a); s.Elegida != 4 || p.dialogo != a {
		t.Errorf("elegir otras no rehace este diálogo: %d", s.Elegida)
	}
	p.recorte.paginas.entrada.PonerTexto("7")
	if !apagadas(a, "pdf.tools.crop.run")[0] {
		t.Error("deja recortar la 7 de 2")
	}
}

// Sin decir páginas, una acción quita los márgenes a las de cada documento: el tope lo pone
// el motor con cada uno, no el que está abierto.
func TestElPasoDeRecortarNoMiraCuantasTieneElAbierto(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.Almacen = memoriaDePrueba{}
	p.Contenido.Total = motor.MaxPaginasSinMargenes + 1
	if a := abrirElDeVista(t, p, DialogoHerramientas); !apagadas(a, "pdf.crop.auto")[0] {
		t.Error("deja quitar los márgenes de más páginas de las que el motor mira")
	}
	a := abrirAcciones(t, p)
	iconoDe(t, a, a.t("pdf.actions.new")).AlPulsar()
	if x := anadirPaso(t, p, a.t("pdf.tools.crop")); apagadas(x, "pdf.crop.auto")[0] {
		t.Error("el paso se apaga por las páginas del que está abierto")
	}
}

// Lo elegido sigue ahí al volver de dibujar la zona.
func TestDibujarElRecorteNoOlvidaLoElegido(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, conCajasDeImprenta(t))
	a := abrirElDeVista(t, p, DialogoHerramientas)
	elegirDe(t, a, a.t("pdf.crop.box"), a.t("pdf.crop.box.sangrado"))
	elegirDe(t, a, a.t("pdf.crop.box"), a.t("pdf.crop.box.arte"))
	elegirDeRecorte(t, a, "pdf.pages.odd")
	accionesDe(objetosDe(a.cuerpo))[a.t("pdf.crop.draw")][0].AlPulsar()
	caja := p.Contenido.Paginas[0].Caja
	p.zonaQueSeQueda(p.Contenido.Paginas[0], Rect{caja[0] + 5, caja[1] + 6, caja[2] - 7, caja[3] - 8})
	a = p.dialogo
	if r := p.recorte; r.margenes != "5,6,7,8" || r.caja != cajaArte || r.paginas.texto() != ":impares" {
		t.Errorf("vuelve con %q, %q y %q", r.margenes, r.caja, r.paginas.texto())
	}
	if got := selectorDe(t, a, a.t("pdf.crop.box")).Elegida; got != 3 {
		t.Errorf("la caja elegida es la %d", got)
	}
	if got := cualesDeRecorte(t, a).Elegida; got != 2 {
		t.Errorf("cuáles, la %d", got)
	}
	// La de siempre no se escribe.
	elegirDe(t, a, a.t("pdf.crop.box"), a.t("pdf.crop.box.recorte"))
	if p.recorte.caja != "" {
		t.Errorf("la que se ve se pide como %q", p.recorte.caja)
	}
}

func TestSiNingunaPaginaEsComoSePideSeDice(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, conCajasDeImprenta(t))
	a := abrirElDeVista(t, p, DialogoHerramientas)
	paginas := func() *ui.Entrada { return entradaDe(t, a, a.t("pdf.dialog.organizar.pages")) }
	dice := func(clave string, vars map[string]any) bool {
		return strings.Contains(textoDe(a.cuerpo), p.tv(clave, vars))
	}
	paginas().PonerTexto("1,3")
	elegirDeRecorte(t, a, "pdf.pages.landscape")
	if !dice("pdf.error.pagesNone", nil) || !slices.Equal(apagadas(a, "pdf.tools.crop.run", "pdf.crop.auto"), []bool{true, true}) {
		t.Error("ni la 1 ni la 3 están apaisadas y se deja recortar")
	}
	elegirDeRecorte(t, a, "pdf.pages.portrait")
	if dice("pdf.error.pagesNone", nil) || !slices.Equal(apagadas(a, "pdf.tools.crop.run", "pdf.crop.auto"), []bool{false, false}) {
		t.Error("las dos son verticales y no deja")
	}
	// Los dos puntos no se escriben: para eso está la lista.
	paginas().PonerTexto("2-3:")
	if got := paginas().Texto(); got != "2-3" {
		t.Errorf("se queda %q", got)
	}
	paginas().PonerTexto("9")
	if !dice("pdf.pages.invalid", map[string]any{"total": 5}) || dice("pdf.error.pagesNone", nil) {
		t.Error("la página 9 no se entiende y no se dice")
	}
}

func TestOrganizarSoloLasPares(t *testing.T) {
	p, d, w := abrirDeVerdad(t, conCajasDeImprenta(t))
	a := abrirElDeVista(t, p, DialogoOrganizar)
	o := nuevoDialogoOrganizar(a)
	a.pintar = o.vista
	a.rehacer()
	accionesDe(objetosDe(a.cuerpo))[a.t("pdf.op.borrar")][0].AlPulsar()
	// Borrar pide decir cuáles, y las pares ya lo dice.
	pulsarDelPie(t, a)
	if !o.paginas.entrada.Invalida || p.dialogo != a {
		t.Error("borrar sin decir cuáles no se para")
	}
	elegirDe(t, a, a.t("pdf.pages.which"), a.t("pdf.pages.even"))
	if c, ok := o.cambio(); !ok || !maps.Equal(c.Campos, map[string]string{"op": "borrar", "paginas": ":pares"}) {
		t.Errorf("borrar las pares manda %v", c.Campos)
	}
	pulsarDelPie(t, a)
	if _, doc := guardadoCon(t, p, d, 2); hojasDe(t, doc) != "1,3,5" {
		t.Errorf("quedan %s", hojasDe(t, doc))
	}

	a = abrirElDeVista(t, p, DialogoOrganizar)
	o = nuevoDialogoOrganizar(a)
	a.pintar = o.vista
	o.op = "rotar"
	a.rehacer()
	if !strings.Contains(textoDe(a.cuerpo), a.t("pdf.insert.fromHint")) {
		t.Error("girar no dice que sin páginas van todas")
	}
	pulsarDelPie(t, a) // sin decir cuáles, todas
	_, girado := guardadoCon(t, p, d, 3)
	for i, x := range motor.IndexPages(girado, 5, time.Minute) {
		if quiero := []int{90, 180}[i%2]; x.Rotacion != quiero {
			t.Errorf("la %d queda a %d y no a %d", i+1, x.Rotacion, quiero)
		}
	}
	a = abrirElDeVista(t, p, DialogoOrganizar)
	o = nuevoDialogoOrganizar(a)
	a.pintar = o.vista
	o.op = "rotar"
	a.rehacer()
	o.paginas.poner("1,3:apaisadas")
	pulsarDelPie(t, a)
	if len(d.nombres()) != 3 || p.dialogo != a || w.Canvas().Focused() == nil {
		t.Error("ninguna está apaisada y se ha mandado, o no se va al campo")
	}
	o.op = "invertir"
	o.paginas.poner("")
	a.rehacer()
	if !strings.Contains(textoDe(a.cuerpo), a.t("pdf.insert.fromHint")) {
		t.Error("invertir no dice que sin páginas van todas")
	}
	pulsarDelPie(t, a)
	if _, doc := guardadoCon(t, p, d, 4); hojasDe(t, doc) != "5,4,3,2,1" {
		t.Errorf("quedan %s", hojasDe(t, doc))
	}
	a = abrirElDeVista(t, p, DialogoOrganizar)
	o = nuevoDialogoOrganizar(a)
	a.pintar = o.vista
	// Reemplazar va por su número: no hay pares que valgan, ni se quedan las de antes.
	o.paginas.poner("2-4:pares")
	o.op = "reemplazar"
	a.rehacer()
	for _, x := range objetosDe(a.cuerpo) {
		if s, ok := x.(*ui.Selector); ok && s.Rotulo == a.t("pdf.pages.which") {
			t.Error("reemplazar ofrece solo las pares")
		}
	}
	o.op = "insertar"
	o.origen = "copy"
	a.rehacer()
	if o.paginas.texto() != "2-4" {
		t.Errorf("duplicaría %q", o.paginas.texto())
	}
	o.op = "reemplazar"
	a.rehacer()
	if o.paginas.texto() != "2-4" || entradaDe(t, a, a.t("pdf.insert.replaced")).Texto() != "2-4" {
		t.Errorf("reemplazaría %q", o.paginas.texto())
	}
}

func TestUnCapituloPoneSusPaginas(t *testing.T) {
	p, w, _ := dialogoDePrueba(t, DialogoOrganizar)
	defer w.Close()
	a, c := p.dialogo, p.Contenido
	o := nuevoDialogoOrganizar(a)
	a.pintar = o.vista
	a.rehacer()
	o.paginas.poner(":pares")
	tramos := TramosDelIndice(c.Indice, len(c.Paginas))
	for _, x := range objetosDe(a.cuerpo) {
		if b, ok := x.(*Accion); ok && b.Nombre == tramos[1].Titulo+" · "+tramos[1].Rango {
			b.AlPulsar()
		}
	}
	if got := o.paginas.texto(); got != tramos[1].Rango {
		t.Errorf("quedan elegidas %q y no %q", got, tramos[1].Rango)
	}
}

func TestImprimirSoloLasImpares(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, conCajasDeImprenta(t))
	p.PaginaActual = 3
	p.pedirPaginasQueImprimir()
	a := p.dialogo
	if e := entradaDe(t, a, a.t("pdf.dialog.organizar.pages")); e.Texto() != "3" {
		t.Errorf("propone imprimir %q y no la que se mira", e.Texto())
	} else {
		e.PonerTexto("")
	}
	var al []byte
	imprimirPDF = func(_ string, datos []byte) error { al = datos; return nil }
	defer func() { imprimirPDF = ficheros.ImprimirDatos }()
	elegirDe(t, a, a.t("pdf.pages.which"), a.t("pdf.pages.odd"))
	pulsarDelPie(t, a)
	hasta(t, func() bool { return !p.Trabajando && len(al) > 0 })
	doc, err := motor.LeerPDF(al)
	if err != nil {
		t.Fatal(err)
	}
	if got := hojasDe(t, doc); got != "1,3,5" {
		t.Errorf("van al papel %s", got)
	}
}

// En una acción no se sabe de qué documentos serán: se eligen igual, y se deja quitar la caja.
func TestElPasoDeRecortarGuardaCualesYLaCaja(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.Almacen = memoriaDePrueba{}
	a := abrirAcciones(t, p)
	iconoDe(t, a, a.t("pdf.actions.new")).AlPulsar()
	x := anadirPaso(t, p, a.t("pdf.tools.crop"))
	elegirDe(t, x, a.t("pdf.crop.box"), a.t("pdf.crop.box.corte"))
	elegirDe(t, x, a.t("pdf.pages.which"), a.t("pdf.pages.even"))
	if s := textoDe(x.cuerpo); strings.Contains(s, a.t("pdf.error.pagesNone")) {
		t.Error("dice que no hay pares sin saber de qué documento")
	}
	if apagadas(x, "pdf.fields.reset")[0] {
		t.Error("no deja quitar la caja sin saber de qué documento")
	}
	accionesDe(objetosDe(x.cuerpo))[a.t("pdf.fields.reset")][0].AlPulsar()
	if p.dialogo != a {
		t.Fatal("no vuelve con el paso")
	}
	x = cambiarElUltimoPaso(t, p)
	if got := selectorDe(t, x, a.t("pdf.crop.box")).Elegida; got != 1 {
		t.Errorf("la caja vuelve en la %d", got)
	}
	if got := selectorDe(t, x, a.t("pdf.pages.which")).Elegida; got != 1 {
		t.Errorf("cuáles vuelve en la %d", got)
	}
	if got := entradaDe(t, x, a.t("pdf.tools.crop.margins")).Texto(); got != "20,20,20,20" {
		t.Errorf("los márgenes vuelven como %q", got)
	}
}

func cambiarElUltimoPaso(t *testing.T, p *Pantalla) *dialogoAbierto {
	t.Helper()
	a := p.dialogo
	var ultimo *ui.BotonIcono
	for _, o := range objetosDe(a.cuerpo) {
		if b, ok := o.(*ui.BotonIcono); ok && strings.HasPrefix(b.AccessibilityLabel(), a.t("action.edit")+": ") {
			ultimo = b
		}
	}
	if ultimo == nil {
		t.Fatal("no se puede cambiar")
	}
	ultimo.AlPulsar()
	return p.dialogo
}

func TestElPasoDeGirarGuardaCuales(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(1, "texto"))
	p.Almacen = memoriaDePrueba{}
	a := abrirAcciones(t, p)
	iconoDe(t, a, a.t("pdf.actions.new")).AlPulsar()
	x := anadirPaso(t, p, a.t("pdf.op.rotar"))
	elegirDe(t, x, a.t("pdf.pages.which"), a.t("pdf.pages.landscape"))
	pulsarDelPie(t, x)
	if p.dialogo != a {
		t.Fatal("no vuelve con el paso")
	}
	x = cambiarElUltimoPaso(t, p)
	if got := selectorDe(t, x, a.t("pdf.pages.which")).Elegida; cualesPaginas[got].cuales != "apaisadas" {
		t.Errorf("cuáles vuelve en la %d", got)
	}
	pulsarDelPie(t, x)
	pulsarDelPie(t, anadirPaso(t, p, a.t("pdf.op.invertir")))
	pulsarDelPie(t, cambiarElUltimoPaso(t, p))
	if s := textoDe(a.cuerpo); !strings.Contains(s, "1. "+a.t("pdf.op.rotar")) || !strings.Contains(s, "2. "+a.t("pdf.op.invertir")) {
		t.Errorf("quedan %q", s)
	}
}

func cajasALaVista(h *Hoja) []*cajaPuesta {
	objs := test.WidgetRenderer(h).Objects()
	return slices.DeleteFunc(slices.Clone(h.cajas), func(c *cajaPuesta) bool { return !slices.Contains(objs, fyne.CanvasObject(c.nombre)) })
}

func TestLasCajasSeVenSobreLaPagina(t *testing.T) {
	mandoDe := func(p *Pantalla) (b *ui.BotonIcono, pista string) {
		for _, o := range p.barra.botonesDeReglas() {
			if x, ok := o.(*ui.Pista); ok {
				if b, ok := x.Hijo.(*ui.BotonIcono); ok && b.Rotulo == p.t("pdf.view.boxes") {
					return b, x.Rotulo
				}
			}
		}
		t.Fatal("no está el mando")
		return nil, ""
	}
	// Sin ninguna puesta no hay nada que ver, y se dice.
	p, w := pantallaConDocumento(t, documentoDePrueba(), PanelPaginas)
	if b, pista := mandoDe(p); !b.Inerte || pista != p.t("pdf.view.boxes.none") {
		t.Errorf("sin cajas: apagado %v, %q", b.Inerte, pista)
	}
	w.Close()

	c := documentoDePrueba()
	pag := &c.Paginas[0]
	x0, y0, x1, y1 := pag.Caja[0], pag.Caja[1], pag.Caja[2], pag.Caja[3]
	// La sangre se sale de lo que se ve; su nombre, no.
	pag.Cajas = map[string]Rect{cajaCorte: {x0 + 30, y0 + 40, x1 - 50, y1 - 60}, cajaSangrado: {x0 - 9, y0 - 9, x1 + 9, y1 - 100}}
	p, w = pantallaConDocumento(t, c, PanelPaginas)
	defer w.Close()
	memoria := memoriaDePrueba{}
	p.Almacen = memoria
	mando := func() (*ui.BotonIcono, string) { return mandoDe(p) }
	b, pista := mando()
	if b.Inerte || b.Pulsado || pista != p.t("pdf.view.boxes") || len(cajasALaVista(p.hojas[0])) != 0 {
		t.Error("se ven sin pedirlas, o no se pueden pedir")
	}
	b.AlPulsar()
	if b, _ := mando(); !b.Pulsado || !p.medidas.Cajas {
		t.Error("el mando no se queda puesto")
	}
	if guardada := memoria[claveReglas]; !strings.Contains(guardada, `"cajas":true`) || !leerVistaDeReglas(guardada).Cajas {
		t.Errorf("no se recuerda: %q", guardada)
	}
	h := p.hojas[0]
	h.PonerImagen(image.NewNRGBA(image.Rect(0, 0, 4, 4)), "", "1")
	h.Resize(h.MinSize())
	puestas := cajasALaVista(h)
	if len(puestas) != 2 || len(p.hojas) > 1 && len(p.hojas[1].cajas) != 0 {
		t.Fatalf("se ven %d", len(puestas))
	}
	ancho, alto := MedidaPapel(h.pagina, h.zoom)
	z := float32(h.zoom)
	casi := func(que string, got, quiero float32) {
		t.Helper()
		if math.Abs(float64(got-quiero)) > 0.05 {
			t.Errorf("%s: %v y no %v", que, got, quiero)
		}
	}
	corte, sangre := puestas[0], puestas[1]
	if corte.nombre.Text != p.t("pdf.crop.box.corte") || sangre.nombre.Text != p.t("pdf.crop.box.sangrado") {
		t.Errorf("se llaman %q y %q", corte.nombre.Text, sangre.nombre.Text)
	}
	casi("el corte, por la izquierda", corte.lados[2].Position().X, 30*z-1)
	casi("por arriba", corte.lados[0].Position().Y, 60*z-1)
	casi("por la derecha", corte.lados[3].Position().X, ancho-50*z-1)
	casi("por abajo", corte.lados[1].Position().Y, alto-40*z-1)
	casi("de ancho", corte.lados[0].Size().Width, ancho-80*z+2)
	casi("de alto", corte.lados[3].Size().Height, alto-100*z+2)
	casi("su nombre acaba en la esquina", corte.fondo.Position().X+corte.fondo.Size().Width, ancho-50*z)
	casi("arriba", corte.fondo.Position().Y, 60*z)
	casi("la sangre se sale", sangre.lados[2].Position().X, -9*z-1)
	casi("su nombre no", sangre.fondo.Position().X, 0)
	casi("ni por abajo", sangre.fondo.Position().Y+sangre.fondo.Size().Height, alto)

	// Girada no se miden, y pedirlas la endereza.
	p.ponerGiro(90)
	if len(p.hojas[0].cajas) != 0 {
		t.Error("se ven con la vista girada")
	}
	b, _ = mando()
	b.AlPulsar()
	b, _ = mando()
	b.AlPulsar()
	if p.giro != 0 || len(p.hojas[0].cajas) != 2 {
		t.Error("pedirlas no endereza la vista")
	}
}

// Las cuatro se distinguen sin el color: una es seguida y las otras llevan rayas distintas.
func TestLasRayasDeCadaCaja(t *testing.T) {
	son := map[string]string{}
	for _, a := range cajasDePagina {
		c := &cajaPuesta{aspectoDeCaja: a}
		var tumbada, depie strings.Builder
		ancha, alta := c.raya(44, 2), c.raya(4, 88)
		for i := range 22 {
			punto := func(en color.Color) string {
				if _, _, _, a := en.RGBA(); a > 0 {
					return "x"
				}
				return "."
			}
			tumbada.WriteString(punto(ancha.At(i, 1)))
			depie.WriteString(punto(alta.At(3, 2*i))) // a dos píxeles por punto
		}
		if tumbada.String() != depie.String() {
			t.Errorf("%s: %s tumbada y %s de pie", a.caja, tumbada.String(), depie.String())
		}
		son[a.caja] = tumbada.String()
		if got := ancha.At(0, 0); got != a.color {
			t.Errorf("%s se pinta de %v", a.caja, got)
		}
	}
	if quiero := map[string]string{
		cajaRecorte: "xxxxxxxxxxxx....xx....", cajaCorte: strings.Repeat("x", 22),
		cajaSangrado: "xxxxxxxx....xxxxxxxx..", cajaArte: "xx...xx...xx...xx...xx",
	}; !maps.Equal(son, quiero) {
		t.Errorf("%v", son)
	}
}
