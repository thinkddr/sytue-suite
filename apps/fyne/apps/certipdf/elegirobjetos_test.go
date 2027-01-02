// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"image/color"
	"maps"
	"math"
	"slices"
	"strconv"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func objetosDePrueba() []ObjetoPuesto {
	return []ObjetoPuesto{ // de abajo arriba; en la pantalla, la `y` es 400 menos la del PDF
		{ID: "fondo", Tipo: tipoForma, Rect: Rect{0, 0, 300, 400}, Relleno: "#ffffff"},
		{ID: "cuadro", Tipo: tipoForma, Rect: Rect{20, 260, 120, 380}, Trazo: "#000000", Grosor: 1},     // x 20–120, y 20–140
		{ID: "celda", Tipo: tipoForma, Rect: Rect{30, 300, 60, 330}, Relleno: "#ff0000"},                // x 30–60, y 70–100
		{ID: "raya", Tipo: tipoForma, Rect: Rect{20, 219.8, 180, 220.2}, Trazo: "#0000ff", Grosor: 0.4}, // y 180
		{ID: "degradado", Tipo: tipoDegradado, Rect: Rect{20, 120, 60, 160}},                            // x 20–60, y 240–280
		{ID: "fija", Tipo: tipoForma, Rect: Rect{80, 120, 120, 160}, Relleno: "#00ff00", Fija: true},    // x 80–120, y 240–280
		{ID: "foto", Rect: Rect{140, 120, 180, 160}},                                                    // y 240–280
		{ID: "foto2", Rect: Rect{140, 320, 180, 360}},                                                   // y 40–80
	}
}

// probador lleva la herramienta de objetos sobre un documento fingido, al 100 %.
type probador struct {
	t     *testing.T
	p     *Pantalla
	m     *motorDeImagenes
	w     fyne.Window
	listo chan struct{}
}

func conObjetos(t *testing.T, suyos []ObjetoPuesto) *probador {
	t.Helper()
	conTecla(t, &mayusculas, false)
	conTecla(t, &conControl, false)
	x := &probador{t: t, m: &motorDeImagenes{suyos: suyos}}
	x.p, x.listo = abrirConImagenesFingidas(t, x.m)
	x.w = fyne.CurrentApp().Driver().AllWindows()[len(fyne.CurrentApp().Driver().AllWindows())-1]
	x.p.Ajuste = AjusteLibre
	x.p.ponerZoom(1)
	elegir(x.p, EditarObjetos)
	esperarQue(t, x.listo, "leer los objetos", func() bool { return len(x.p.objetos.de[0]) == len(suyos) })
	return x
}

func (x *probador) h() *Hoja { return x.p.hojas[0] }

// pulsar es un clic, y dice qué queda elegido.
func (x *probador) pulsar(a, b float32) []string {
	x.h().r.simple.Tapped(&fyne.PointEvent{Position: fyne.NewPos(a, b)})
	return x.p.objetos.elegidas.ids
}

func (x *probador) mover(a, b, hastaA, hastaB float32) {
	x.h().r.simple.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(hastaA, hastaB)}, Dragged: fyne.NewDelta(hastaA-a, hastaB-b)})
}

// llevar arrastra de un punto a otro, y dice qué queda elegido.
func (x *probador) llevar(a, b, hastaA, hastaB float32) []string {
	x.mover(a, b, hastaA, hastaB)
	x.h().r.simple.DragEnd()
	return x.p.objetos.elegidas.ids
}

func (x *probador) con(ids ...string) *marcoMovil {
	x.p.elegirObjetos(&x.p.objetos, elegidos{pagina: 0, ids: ids})
	return x.h().marco
}

// cambia espera al cambio que se manda, si se ha mandado alguno: esos, y qué.
func (x *probador) cambia() (ids []string, cambio map[string]any) {
	x.t.Helper()
	if !x.p.Trabajando {
		return nil, nil
	}
	esperarQue(x.t, x.listo, "contestar", func() bool { return !x.p.Trabajando })
	if err := json.Unmarshal([]byte(*x.m.cambio.Load()), &cambio); err != nil {
		x.t.Fatal(err)
	}
	for _, id := range cambio["ids"].([]any) {
		ids = append(ids, id.(string))
	}
	if cambio["pagina"] != 0.0 {
		x.t.Errorf("de la página %v", cambio["pagina"])
	}
	maps.DeleteFunc(cambio, func(k string, _ any) bool { return k == "ids" || k == "pagina" })
	return ids, cambio
}

// esCambio mira que se haya mandado ese, y para esos.
func (x *probador) esCambio(quiero string, ids ...string) {
	x.t.Helper()
	suyos, cambio := x.cambia()
	for k, v := range cambio { // los decimales de pasar de los puntos a la pantalla
		if r, ok := v.([]any); ok {
			for i := range r {
				r[i] = math.Round(r[i].(float64)*100) / 100
			}
			cambio[k] = r
		}
	}
	got, _ := json.Marshal(cambio)
	if string(got) != quiero || !slices.Equal(suyos, ids) {
		x.t.Errorf("se manda %s a %q, y tocaba %s a %q", got, suyos, quiero, ids)
	}
}

func TestCualSeEligeConElPuntero(t *testing.T) {
	t.Parallel()
	cajas := []CajaSVG{
		{0, 0, 100, 100}, {10, 10, 20, 20}, {10, 10, 20, 20}, {0, 50, 100, 0.5}, {60, 0, 0.5, 100}, {80, 80, 3, 3},
	}
	for _, x := range []struct {
		x, y   float64
		quiero int
	}{
		{15, 15, 2}, {40, 20, 0}, {120, 20, -1}, {102, 20, -1}, // de dos iguales, el de encima
		{30, 53, 3}, {30, 47, 3}, {30, 55, 0}, {103, 50, -1}, // a lo largo no se coge desde fuera
		{62, 20, 4}, {62, 53, 4}, {61.5, 50, 3}, {60, 53, 4}, // de dos finas, la más cercana
		{79, 79, 5}, {77, 79, 0}, {81, 77, 0},
	} {
		if k := bajoElPuntero(cajas, [2]float64{x.x, x.y}, 4); k != x.quiero {
			t.Errorf("en %v, %v se elige %d, y tocaba %d", x.x, x.y, k, x.quiero)
		}
	}
	// Lo grande no tapa a lo pequeño aunque esté encima.
	slices.Reverse(cajas)
	if k := bajoElPuntero(cajas, [2]float64{15, 15}, 4); k != 4 {
		t.Errorf("con el grande encima se elige %d", k)
	}
	pag := Pagina{Ancho: 100, Alto: 200}
	for c, quiero := range map[CajaSVG]bool{
		{0, 0, 100, 200}: true, {2, 4, 96, 192}: true, {-10, -10, 120, 220}: true,
		{3, 0, 97, 200}: false, {0, 5, 100, 195}: false, {0, 0, 97, 200}: false, {0, 0, 100, 195}: false,
	} {
		if esFondo(pag, c) != quiero {
			t.Errorf("%v es fondo: %v", c, !quiero)
		}
	}
}

// Un clic elige el más pequeño de los que hay debajo, y una raya desde al lado; con el dedo, de
// más lejos. En lo vacío suelta lo elegido, y con Mayúsculas se suma o se quita.
func TestUnClicEligeElMasPequeno(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	for _, y := range []struct {
		x, y float32
		id   string
	}{{45, 85, "celda"}, {100, 50, "cuadro"}, {100, 183, "raya"}, {100, 190, "fondo"}} {
		if got := x.pulsar(y.x, y.y); !slices.Equal(got, []string{y.id}) {
			t.Errorf("en %v, %v se elige %q", y.x, y.y, got)
		}
		if x.w.Canvas().Focused() != fyne.Focusable(x.h().marco) {
			t.Error("lo elegido no tiene el teclado")
		}
	}
	func() {
		defer ui.TactilDePrueba(true)()
		if got := x.pulsar(100, 190); !slices.Equal(got, []string{"raya"}) {
			t.Errorf("con el dedo se elige %q", got)
		}
	}()
	if _, cambio := x.cambia(); cambio != nil {
		t.Errorf("un clic cambia %v", cambio)
	}

	x = conObjetos(t, objetosDePrueba()[1:]) // sin fondo
	x.pulsar(45, 85)
	conTecla(t, &mayusculas, true)
	for i, y := range []struct {
		x, y   float32
		quedan []string
	}{{45, 260, []string{"celda", "degradado"}}, {150, 185, []string{"celda", "degradado"}}, {45, 85, []string{"degradado"}}} {
		if i == 1 {
			y.x = 250 // en lo vacío
		}
		if got := x.pulsar(y.x, y.y); !slices.Equal(got, y.quedan) {
			t.Errorf("con Mayúsculas en %v, %v queda %q", y.x, y.y, got)
		}
	}
	conTecla(t, &mayusculas, false)
	if got := x.pulsar(250, 185); len(got) != 0 || x.h().marco != nil || x.w.Canvas().Focused() != nil {
		t.Errorf("en lo vacío queda %q, y el teclado en %T", got, x.w.Canvas().Focused())
	}
}

// Arrastrar en lo vacío —o desde lo que cubre la hoja, que no se mueve— elige lo que queda
// entero dentro del recuadro, que se ve; y con Mayúsculas lo suma.
func TestElRecuadroEligeLoQueQuedaDentro(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	if got := x.llevar(130, 230, 10, 290); !slices.Equal(got, []string{"degradado", "fija"}) || x.enfocado() != "marco de Degradado 1, Forma 5" {
		t.Fatalf("elige %q, con el teclado en %q", got, x.enfocado())
	}
	conTecla(t, &mayusculas, true)
	x.llevar(65, 105, 25, 65) // empezando encima de un objeto
	if got := x.llevar(130, 230, 10, 290); !slices.Equal(got, []string{"degradado", "fija", "celda"}) {
		t.Errorf("con Mayúsculas elige %q", got)
	}
	// También empezando sobre lo elegido, que con Mayúsculas no se mueve.
	x.con("celda")
	if got := x.llevar(45, 85, 55, 95); len(got) != 1 {
		t.Errorf("quedan %q", got)
	}
	if _, cambio := x.cambia(); cambio != nil {
		t.Errorf("con Mayúsculas cambia %v", cambio)
	}
	conTecla(t, &mayusculas, false)
	if got := x.llevar(130, 230, 10, 270); len(got) != 0 {
		t.Errorf("sin ninguno entero elige %q", got)
	}
	if _, cambio := x.cambia(); cambio != nil {
		t.Errorf("cambia %v", cambio)
	}
	x.con("fondo")
	x.llevar(200, 185, 210, 195)
	if x.p.Trabajando {
		t.Error("el fondo se arrastra")
	}
	x.mover(130, 230, 100, 250)
	if q := x.h().r.previa; !q.Visible() || q.Position().X > 100 || q.Position().X < 95 || q.Size().Width < 30 {
		t.Errorf("el recuadro va en %v y mide %v", q.Position(), q.Size())
	}
	// Va del color del papel, y tenue por dentro.
	previa := x.h().generarPrevia(60, 40)
	borde := papelBlanco.acento()
	if c := color.NRGBAModel.Convert(previa.At(30, 20)).(color.NRGBA); c.A < 20 || c.A > 30 || math.Abs(float64(c.R)-float64(borde.R)) > 12 {
		t.Errorf("por dentro es %v", c)
	}
	if c := color.NRGBAModel.Convert(previa.At(30, 3)).(color.NRGBA); c.A < 100 {
		t.Errorf("el borde es %v", c)
	}
	x.h().r.simple.CancelarArrastre()
	if x.h().r.previa.Visible() {
		t.Error("cancelado se sigue viendo")
	}
	x.h().r.simple.DragEnd()
	if len(x.p.objetos.elegidas.ids) != 0 {
		t.Error("cancelado elige")
	}
}

// Desde un objeto lo mueve, y desde uno de los elegidos, todos, aunque haya otro más pequeño
// encima. No se dibuja ningún recuadro.
func TestArrastrarMueveLosObjetos(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	x.mover(45, 85, 55, 80)
	if x.h().r.previa.Visible() || x.h().marco == nil || !x.h().marco.cogido {
		t.Error("no se coge, o se dibuja un recuadro")
	}
	x.h().r.simple.DragEnd()
	x.esCambio(`{"rect":[40,305,70,335]}`, "celda")
	// Su marco va una sola vez, y por debajo de la tapa: debajo puede haber otro más pequeño.
	x.con("celda")
	objs := test.WidgetRenderer(x.h()).Objects()
	marco, tapa := slices.Index(objs, fyne.CanvasObject(x.h().marco)), slices.Index(objs, fyne.CanvasObject(x.h().r.simple))
	if marco < 0 || tapa < marco || slices.Contains(objs[tapa:], fyne.CanvasObject(x.h().marco)) {
		t.Errorf("el marco es el %d, y la tapa, el %d", marco, tapa)
	}
	// Con otra herramienta se vuelve a dibujar.
	elegir(x.p, Rectangulo)
	x.h().r.tapa.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(100, 100)}, Dragged: fyne.NewDelta(50, 50)})
	if !x.h().r.previa.Visible() {
		t.Error("con el rectángulo no se ve lo que se dibuja")
	}
	x.h().r.tapa.CancelarArrastre()
	x.h().r.tapa.DragEnd()
	elegir(x.p, EditarObjetos)
	x.con("celda", "degradado")
	x.llevar(45, 260, 50, 260)
	x.esCambio(`{"rect":[25,120,65,330]}`, "celda", "degradado")
	x.con("cuadro")
	x.llevar(45, 85, 55, 85)
	x.esCambio(`{"rect":[30,260,130,380]}`, "cuadro")
	if got := x.pulsar(45, 85); !slices.Equal(got, []string{"celda"}) {
		t.Errorf("sin arrastrar elige %q", got)
	}
	// Un clic que mueve un poco no es arrastrar, y lo deja donde estaba.
	x.llevar(45, 85, 48, 82)
	if _, cambio := x.cambia(); cambio != nil || x.h().marco.cogido {
		t.Errorf("un clic con el pulso regular cambia %v", cambio)
	}
	// Al soltarlo cae en las guías; y de la barra solo se avisa al cogerlo y al dejarlo.
	x.p.ponerMedidas(func(v *vistaDeReglas) { v.Ajustar = true })
	x.p.ponerGuia(guia{pagina: 1, vertical: true, en: 72}, false)
	x.con("celda")
	avisos := 0
	x.h().marco.alCoger = func() { avisos++ }
	x.mover(45, 85, 55, 85)
	x.h().r.simple.DragEnd()
	x.esCambio(`{"rect":[42,300,72,330]}`, "celda")
	if avisos != 2 {
		t.Errorf("al arrastrar se avisa %d veces", avisos)
	}
	x.p.guias = nil
	x.p.refrescarGuias()
	x.con("celda")
	x.mover(45, 85, 60, 85)
	x.h().r.simple.CancelarArrastre()
	if x.h().marco.cogido {
		t.Error("cancelado se queda donde se soltó")
	}
	x.h().r.simple.DragEnd()
	// Una fija no se mueve, ni lo elegido si hay alguna.
	x.con()
	if got := x.llevar(100, 260, 110, 260); !slices.Equal(got, []string{"fija"}) {
		t.Errorf("elige %q", got)
	}
	x.con("celda", "fija")
	x.llevar(45, 85, 55, 85)
	if _, cambio := x.cambia(); cambio != nil {
		t.Errorf("una fija cambia a %v", cambio)
	}
}

// Con el dedo solo se arrastra lo que ya está elegido.
func TestConElDedoSoloSeArrastraLoElegido(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	x := conObjetos(t, objetosDePrueba())
	if got := x.llevar(45, 85, 55, 80); len(got) != 0 || x.p.Trabajando {
		t.Fatalf("elige %q", got)
	}
	x.pulsar(45, 85)
	x.llevar(45, 85, 55, 80)
	x.esCambio(`{"rect":[40,305,70,335]}`, "celda")
	x.con("raya") // y una raya, desde al lado
	x.llevar(100, 190, 100, 200)
	x.esCambio(`{"rect":[20,209.8,180,210.2]}`, "raya")
}

// Lo movido con las flechas y sin guardar se guarda antes, y ese clic no hace más.
func TestLoMovidoConLasFlechasSeGuardaAntes(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	defer func(f func(func())) { luego = f }(luego)
	luego = func(func()) {}
	x.con("celda").TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if got := x.pulsar(45, 260); !slices.Equal(got, []string{"celda"}) {
		t.Errorf("elige %q", got)
	}
	x.esCambio(`{"rect":[31,300,61,330]}`, "celda")
	// Y guardándose algo, el puntero no hace nada.
	x = conObjetos(t, objetosDePrueba()[1:])
	x.con("celda")
	x.p.Trabajando = true
	if got := x.llevar(45, 260, 100, 300); !slices.Equal(got, []string{"celda"}) || x.h().r.previa.Visible() {
		t.Errorf("guardándose elige %q", got)
	}
	if got := x.pulsar(250, 185); !slices.Equal(got, []string{"celda"}) {
		t.Errorf("guardándose, en lo vacío queda %q", got)
	}
	x.w.Canvas().Focus(x.h().objetos.zona(5))
	x.w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if got := x.p.objetos.elegidas.ids; !slices.Equal(got, []string{"celda"}) {
		t.Errorf("guardándose, Intro elige %q", got)
	}
	x.p.Trabajando = false
}

// Al pasar por encima se ve cuál se elegiría, y solo ese; y el cursor lo dice.
func TestSeVeCualSeElegiria(t *testing.T) {
	x := conObjetos(t, objetosDePrueba()[1:])
	tapa, c := x.h().r.simple, x.h().objetos
	pasar := func(a, b float32) {
		tapa.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(a, b)}})
	}
	seElegiria := func(a, b float32) float32 {
		pasar(a, b)
		if !c.r.encima.Visible() {
			return 0
		}
		return c.r.encima.Size().Width
	}
	if n := seElegiria(45, 85); n != 30 || tapa.Cursor() != desktop.PointerCursor {
		t.Errorf("mide %v, con el cursor %v", n, tapa.Cursor())
	}
	if n := seElegiria(100, 50); n != 100 {
		t.Errorf("mide %v", n)
	}
	if n := seElegiria(100, 183); n != 160 || c.r.encima.Size().Height != 4 {
		t.Errorf("la raya se marca de %v", c.r.encima.Size())
	}
	if n := seElegiria(250, 185); n != 0 || tapa.Cursor() != desktop.DefaultCursor {
		t.Errorf("en lo vacío se marca algo, o el cursor es %v", tapa.Cursor())
	}
	x.p.Trabajando = true
	if seElegiria(100, 50) != 0 || tapa.Cursor() != desktop.DefaultCursor {
		t.Error("guardándose algo, parece que se puede elegir")
	}
	x.p.Trabajando = false
	x.con("celda")
	if seElegiria(45, 85) != 0 {
		t.Error("lo elegido ya se ve")
	}
	x.con("foto2")
	pasar(137, 37)
	if tapa.Cursor() != desktop.PointerCursor {
		t.Error("sobre un tirador, el cursor no lo dice")
	}
	x.con("celda")
	pasar(100, 50)
	tapa.MouseOut()
	if c.r.encima.Visible() {
		t.Error("al salir se sigue viendo")
	}
	pasar(100, 50)
	x.con()
	x.mover(100, 50, 110, 50)
	if c.r.encima.Visible() {
		t.Error("arrastrando se sigue viendo")
	}
	x.h().r.simple.DragEnd()
	x.cambia()
	// Con varios, cada uno con el suyo, salvo mientras se mueven.
	x.con("celda", "raya")
	if n := len(c.r.contornos); n != 2 || c.r.contornos[0].Position() != fyne.NewPos(30, 70) || c.r.contornos[0].Size() != fyne.NewSize(30, 30) {
		t.Errorf("hay %d contornos", n)
	}
	x.mover(45, 85, 60, 85)
	if len(c.r.contornos) != 0 {
		t.Error("moviéndose se quedan atrás")
	}
	x.h().r.simple.CancelarArrastre()
	if len(c.r.contornos) != 2 {
		t.Error("cancelado no vuelven")
	}
	x.con("celda")
	if len(c.r.contornos) != 0 {
		t.Error("uno solo ya tiene el marco")
	}
	x = conObjetos(t, objetosDePrueba()) // con uno que llega a la esquina
	x.h().r.simple.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(250, 185)}})
	x.mover(250, 185, 280, 220)
	if x.h().objetos.encima >= 0 {
		t.Error("con el recuadro se sigue viendo el fondo")
	}
	x.h().r.simple.CancelarArrastre()
	x.h().r.simple.DragEnd()
	x.h().r.simple.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(250, 185)}})
	x.h().r.simple.MouseOut()
	if x.h().objetos.encima >= 0 {
		t.Error("al salir se sigue viendo el fondo")
	}
}

func (x *probador) nodos() (out []string) {
	for _, o := range test.WidgetRenderer(x.h().objetos).Objects() {
		if z, ok := o.(*enlaceHoja); ok {
			out = append(out, z.Nombre)
		}
	}
	return out
}

func (x *probador) enfocado() string {
	switch o := x.w.Canvas().Focused().(type) {
	case *enlaceHoja:
		return o.Nombre
	case *marcoMovil:
		return "marco de " + o.nombre
	}
	return ""
}

// El tabulador los recorre sin una zona para cada uno; Intro elige, Escape suelta y se sigue
// desde ahí, y al quitarlo, desde el que venía detrás.
func TestLosObjetosConElTeclado(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	c := x.w.Canvas()
	tecla := func(k fyne.KeyName) { c.Focused().TypedKey(&fyne.KeyEvent{Name: k}) }
	nodos := func(quiero ...string) {
		t.Helper()
		if got := x.nodos(); !slices.Equal(got, quiero) {
			t.Errorf("hay %q", got)
		}
	}
	nodos("Forma 1", "Imagen 2")
	c.Focus(x.h().objetos.zonas[0])
	nodos("Forma 1", "Forma 2")
	c.FocusNext()
	c.FocusNext()
	nodos("Forma 2", "Forma 3", "Forma 4")
	if x.enfocado() != "Forma 3" {
		t.Fatalf("el tabulador llega a %q", x.enfocado())
	}
	// Solo se enseña el que tiene el teclado: los vecinos no se marcan.
	for k, seVe := range map[int]bool{1: false, 2: true, 3: false} {
		if r := test.WidgetRenderer(x.h().objetos.zonas[k]).(*enlaceHojaRenderer); (r.fondo.StrokeWidth > 0) != seVe {
			t.Errorf("el %d se marca: %v", k, !seVe)
		}
	}
	if n := x.h().objetos.zonas[3].Size().Height; n != 8 {
		t.Errorf("la raya se marca de %v de alto", n)
	}
	tecla(fyne.KeyReturn)
	if got := x.p.objetos.elegidas.ids; !slices.Equal(got, []string{"celda"}) || x.enfocado() != "marco de Forma 3" {
		t.Fatalf("Intro elige %q, y el teclado queda en %q", got, x.enfocado())
	}
	if got := x.h().marco.AccessibilityLabel(); got != "Forma 3. "+x.p.t("pdf.objects.keys") {
		t.Errorf("se anuncia %q", got)
	}
	tecla(fyne.KeyEscape)
	if len(x.p.objetos.elegidas.ids) != 0 || x.enfocado() != "Forma 3" || x.p.barra.Herramienta != EditarObjetos {
		t.Fatalf("Escape deja %q, con el teclado en %q", x.p.objetos.elegidas.ids, x.enfocado())
	}
	x.con("celda", "raya", "degradado", "foto2")
	if n := x.h().marco.nombre; n != "Forma 3, Forma 4, Degradado 1…" {
		t.Errorf("varios se llaman %q", n)
	}
	// Y al soltarlos se sigue por el primero.
	x.h().marco.tomarFoco()
	tecla(fyne.KeyEscape)
	if x.enfocado() != "Forma 3" {
		t.Errorf("Escape en varios deja el teclado en %q", x.enfocado())
	}
	// El teclado pasa del marco de uno al del siguiente.
	x.con("celda").tomarFoco()
	x.con("raya")
	if x.enfocado() != "marco de Forma 4" {
		t.Errorf("elegido otro, el teclado queda en %q", x.enfocado())
	}
	// Quitarla manda quitar y, cuando ya no está, el teclado pasa a la que ocupa su puesto.
	x.con("celda").tomarFoco()
	tecla(fyne.KeyDelete)
	x.esCambio(`{"quitar":true}`, "celda")
	x.m.suyos = slices.Delete(objetosDePrueba(), 2, 3)
	x.con("celda").tomarFoco()
	x.p.objetos.alLeer = &porElegir{pagina: 0, total: 7}
	x.p.marcoEnfocado = true
	x.p.versionTramos++
	x.p.olvidarLoPuesto()
	x.p.pedirLoPuesto()
	esperarQue(t, x.listo, "volver a leer", func() bool { return len(x.p.objetos.de[0]) == 7 })
	if x.enfocado() != "Forma 3" || x.p.marcoEnfocado {
		t.Errorf("quitada, el teclado queda en %q", x.enfocado())
	}
	nodos("Forma 2", "Forma 3", "Degradado 1")
	// Mientras se vuelven a leer, el tabulador sigue por los de antes.
	leidos := x.p.objetos.de
	x.p.objetos.de = nil
	c.FocusNext()
	nodos("Forma 3", "Degradado 1", "Forma 4")
	// Al leer los de otra página, los de esta siguen siendo los mismos nodos: el foco no se pierde.
	x.p.objetos.de = leidos
	x.p.ponerPuestos()
	c.FocusNext()
	if x.enfocado() != "Forma 4" {
		t.Errorf("leída otra página, el tabulador sigue por %q", x.enfocado())
	}
	// Si quedan menos, se sigue por el último; si se ha estado en otra página, por las puntas.
	x.p.objetos.foco = 99
	x.h().objetos.Refresh()
	nodos("Imagen 1", "Imagen 2")
	x.p.objetos.foco, x.p.objetos.enFoco = 3, 1
	x.h().objetos.Refresh()
	nodos("Forma 1", "Imagen 2")
}

// El que coge el teclado se trae a la vista.
func TestElTabuladorTraeElObjetoALaVista(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	x.w.Resize(fyne.NewSize(1000, 700))
	x.p.ponerZoom(4)
	x.w.Canvas().Focus(x.h().objetos.zona(7)) // y 160–320
	if y := x.p.desplazar.Offset.Y; y != 0 {
		t.Errorf("para ver lo que se veía se desplaza %v", y)
	}
	x.w.Canvas().Focus(x.h().objetos.zona(6)) // y 960–1120
	if y := x.p.desplazar.Offset.Y; y < 500 || y > 960 {
		t.Errorf("se desplaza %v", y)
	}
}

// Hasta que se leen los de la hoja no hay nada que elegir: no se dibuja ni el recuadro.
func TestSinLeerNoSeElige(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	x.p.objetos.de = map[int][]ObjetoPuesto{}
	x.p.ponerPuestos()
	x.mover(200, 185, 280, 385)
	if x.h().r.previa.Visible() {
		t.Error("se dibuja el recuadro")
	}
	x.h().r.simple.DragEnd()
	if got := x.pulsar(45, 85); len(got) != 0 || x.h().marco != nil {
		t.Errorf("elige %q", got)
	}
}

// Una raya se alarga por las puntas, y no se ensancha.
func TestUnaRayaSeAlargaPorLasPuntas(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	m := x.con("raya")
	if got := m.mangos(); len(got) != 2 || !casiIgual(got[0][0], 20) || !casiIgual(got[1][0], 180) || !casiIgual(got[1][1], 180) {
		t.Fatalf("se tira de %v", got)
	}
	x.llevar(180, 180, 160, 187)
	x.esCambio(`{"rect":[20,219.8,160,220.2]}`, "raya")
	x.con("raya")
	x.llevar(20, 180, 40, 187)
	x.esCambio(`{"rect":[40,219.8,180,220.2]}`, "raya")
	defer func(f func(func())) { luego = f }(luego)
	luego = func(func()) {}
	conTecla(t, &conControl, true)
	m = x.con("raya")
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	m.guardar(true)
	x.esCambio(`{"rect":[20,219.8,179,220.2]}`, "raya")

	x = conObjetos(t, []ObjetoPuesto{{ID: "vertical", Tipo: tipoForma, Rect: Rect{100, 200, 100.5, 300}, Trazo: "#000000"}})
	x.con("vertical")
	x.llevar(100, 100, 107, 80)
	x.esCambio(`{"rect":[100,200,100.5,320]}`, "vertical")
	x.con("vertical")
	x.llevar(100, 200, 107, 220)
	x.esCambio(`{"rect":[100,180,100.5,300]}`, "vertical")

	x = conObjetos(t, []ObjetoPuesto{{ID: "torcida", Tipo: tipoForma, Rect: Rect{100, 200, 200, 204}, Trazo: "#000000", Torcida: true}})
	if n := len(x.con("torcida").mangos()); n != 4 {
		t.Errorf("de una algo inclinada, que solo se amplía entera, se tira de %d sitios", n)
	}
}

// De lo pequeño se puede tirar y también moverlo; y un clic en un tirador no lo suelta.
func TestLoPequenoSePuedeMover(t *testing.T) {
	x := conObjetos(t, []ObjetoPuesto{
		{ID: "fondo", Tipo: tipoForma, Rect: Rect{0, 0, 300, 400}, Relleno: "#ffffff"},
		{ID: "chico", Tipo: tipoForma, Rect: Rect{100, 290, 116, 300}, Relleno: "#000000"},
	})
	x.con("chico")
	x.llevar(108, 105, 118, 105)
	x.esCambio(`{"rect":[110,290,126,300]}`, "chico")
	x.con("chico")
	if got := x.pulsar(118, 112); !slices.Equal(got, []string{"chico"}) {
		t.Errorf("un clic en el tirador elige %q", got)
	}
	x.llevar(117, 111, 133, 121)
	x.esCambio(`{"rect":[100,280,132,300]}`, "chico")
	conTecla(t, &mayusculas, true)
	if got := x.pulsar(115, 109); len(got) != 0 {
		t.Errorf("con Mayúsculas en el tirador queda %q", got)
	}
	conTecla(t, &mayusculas, false)
	// Lo diminuto no tiene tiradores: lo taparían entero.
	x = conObjetos(t, []ObjetoPuesto{{ID: "punto", Tipo: tipoForma, Rect: Rect{100, 290, 102, 292}, Relleno: "#000000"}})
	x.con("punto")
	x.llevar(101, 109, 111, 109)
	x.esCambio(`{"rect":[110,290,112,292]}`, "punto")
}

// Se coge el tirador más cercano; con el dedo, por fuera, desde más lejos.
func TestDesdeDondeSeCogeUnTirador(t *testing.T) {
	x := conObjetos(t, append(objetosDePrueba(), ObjetoPuesto{ID: "chico", Tipo: tipoForma, Rect: Rect{200, 200, 214, 214}}))
	tirador := func(q ...float64) int { return x.h().objetos.tiradorEn([2]float64{q[0], q[1]}) }
	x.con("cuadro") // x 20–120, y 20–140
	for _, y := range []struct {
		x, y   float64
		quiero int
	}{{20, 20, 0}, {31, 24, 0}, {33, 20, -1}, {70, 139, 6}, {120, 80, 5}, {129, 149, -1}, {126, 148, 2}} {
		if got := tirador(y.x, y.y); got != y.quiero {
			t.Errorf("en %v, %v se coge el %d, y tocaba el %d", y.x, y.y, got, y.quiero)
		}
	}
	x.con("chico") // x 200–214, y 186–200
	if a, b := tirador(207, 193), tirador(205, 186); a != -1 || b != 0 {
		t.Errorf("de lo pequeño se coge el %d y el %d", a, b)
	}
	defer ui.TactilDePrueba(true)()
	if a, b, c := tirador(207, 193), tirador(230, 200), tirador(230, 220); a != -1 || b != 2 || c != -1 {
		t.Errorf("con el dedo, el %d, el %d y el %d", a, b, c)
	}
	x.con("chico")
	if a := tirador(216, 184); a != 1 { // también llega al de abajo, que está más lejos
		t.Errorf("de los dos que están a mano se coge el %d", a)
	}
	x.con("raya") // x 20–180, y 180
	if a, b := tirador(180, 190), tirador(180, 195); a != 5 || b != -1 {
		t.Errorf("de la raya, el %d y el %d", a, b)
	}
}

// Contra el borde de la hoja no hay adónde llevarlo, y no se guarda nada.
func TestLoQueNoSeMueveNoSeGuarda(t *testing.T) {
	x := conObjetos(t, []ObjetoPuesto{
		{ID: "fondo", Tipo: tipoForma, Rect: Rect{0, 0, 300, 400}, Relleno: "#ffffff"},
		{ID: "esquina", Tipo: tipoForma, Rect: Rect{266.7, 0, 300, 33.3}, Relleno: "#000000"},
	})
	for _, id := range []string{"fondo", "esquina"} {
		m := x.con(id)
		m.llevar(-1, 5, 5)
		m.guardar(true)
		if _, cambio := x.cambia(); cambio != nil || m.cogido {
			t.Errorf("%q cambia a %v", id, cambio)
		}
	}
	m := x.con("esquina")
	m.llevar(-1, 5, -5)
	m.guardar(true)
	x.esCambio(`{"rect":[266.7,5,300,38.3]}`, "esquina")
}

// De lo que es más alto que la ventana, las opciones se quedan a la vista al desplazar, sin
// salirse de la hoja; de lo demás, junto a ello.
func TestLasOpcionesDeLoAltoSeVen(t *testing.T) {
	x := conObjetos(t, []ObjetoPuesto{
		{ID: "fondo", Tipo: tipoForma, Rect: Rect{0, 0, 300, 400}, Relleno: "#ffffff"},
		{ID: "alto", Tipo: tipoForma, Rect: Rect{20, 40, 60, 350}, Relleno: "#000000"},
		{ID: "bajo", Tipo: tipoForma, Rect: Rect{100, 300, 120, 310}, Relleno: "#000000"},
	})
	x.p.ponerZoom(4)
	x.p.Recomponer()
	d := x.p.desplazar
	en := func(y float32) float32 { // dónde quedan en la hoja
		d.ScrollToOffset(fyne.NewPos(0, y+x.h().Position().Y))
		x.p.alDesplazar()
		return x.h().marco.opciones.Position().Y
	}
	ve := d.Size().Height
	m := x.con("fondo")
	alto := m.opciones.Size().Height
	for _, y := range []struct{ y, quiero float32 }{{0, ve - alto - margenMarco}, {300, 300 + ve - alto - margenMarco}, {1600 - ve, 1600 - alto - margenMarco}, {1700, 1600 - alto}} {
		if got := en(y.y); !casiIgual(float64(got), float64(y.quiero)) {
			t.Errorf("del fondo, desplazado %v van en %v, y tocaba %v", y.y, got, y.quiero)
		}
	}
	x.con("alto") // y 200–1440
	for _, y := range []struct{ y, quiero float32 }{{0, 200 - alto - margenMarco}, {600, 600 + margenMarco}, {1500, 1440 - alto}} {
		if got := en(y.y); !casiIgual(float64(got), float64(y.quiero)) {
			t.Errorf("de lo alto, desplazado %v van en %v, y tocaba %v", y.y, got, y.quiero)
		}
	}
	x.con("bajo") // y 360–400
	if got := en(600); got != 360-alto-margenMarco {
		t.Errorf("de lo pequeño van en %v", got)
	}
}

// Las que faltan se dicen, y no se pinta el contorno de miles.
func TestConMasFormasDeLasQueCaben(t *testing.T) {
	suyos := make([]ObjetoPuesto, topeDeFormas+1)
	for i := range suyos {
		x, y := float64(i%80), float64(i/80)
		suyos[i] = ObjetoPuesto{ID: "f" + strconv.Itoa(i), Tipo: tipoForma, Rect: Rect{x, y, x + 1, y + 1}, Relleno: "#000000"}
	}
	suyos[topeDeFormas] = ObjetoPuesto{ID: "foto", Rect: Rect{200, 200, 210, 210}}
	x := conObjetos(t, suyos)
	const faltan = " Esta página tiene demasiadas formas: solo se pueden elegir las 5000 primeras."
	if !franjaDe(x.w, x.p.t("pdf.objects.hint")+faltan) {
		t.Error("no dice que faltan")
	}
	x.p.Error = "" // las hojas fingidas no se dibujan
	con := x.p.hayFranja()
	x.p.barra.Herramienta = Mano
	if !con || x.p.hayFranja() {
		t.Errorf("se le hace sitio a la franja: %v, y sin ella: %v", con, x.p.hayFranja())
	}
	x.p.barra.Herramienta = EditarObjetos
	if len(x.nodos()) != 2 {
		t.Errorf("hay %d zonas", len(x.nodos()))
	}
	x.llevar(290, 100, 0, 400)
	if n := len(x.p.objetos.elegidas.ids); n != topeDeFormas+1 || len(x.h().objetos.r.contornos) != 0 {
		t.Errorf("elige %d, con %d contornos", n, len(x.h().objetos.r.contornos))
	}
	x = conObjetos(t, suyos[1:])
	if !franjaDe(x.w, x.p.t("pdf.objects.hint")) {
		t.Error("sin que falte ninguna dice que faltan")
	}
	elegir(x.p, Mano)
	if franjaDe(x.w, x.p.t("pdf.objects.hint")) || len(x.p.objetos.elegidas.ids) != 0 || contieneObjeto(test.WidgetRenderer(x.h()).Objects(), x.h().objetos) {
		t.Error("con la mano sigue ahí")
	}
	elegir(x.p, EditarObjetos)
	x.p.Contenido.Permisos = Permisos{SoloConClaveDeDueno: true}
	x.p.Recomponer()
	if franjaDe(x.w, x.p.t("pdf.objects.hint")) {
		t.Error("lo dice sin permiso para cambiar nada")
	}
}

// Sin doble clic: Fyne esperaría su plazo antes de dar el suelto.
func TestElClicQueEligeNoEspera(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	x.pulsar(45, 85) // con el puntero sobre algo, pero solo lo dice el cursor de esta herramienta
	x.h().objetos.coge = true
	for hm, simple := range map[Herramienta]bool{EditarObjetos: true, EditarImagenes: true, Goma: true, PonerVisto: true, EditarTexto: false, Lapiz: false} {
		elegir(x.p, hm)
		var tapas []fyne.CanvasObject
		for _, o := range test.WidgetRenderer(x.h()).Objects() {
			switch o.(type) {
			case *tapaHoja, *tapaDoble:
				tapas = append(tapas, o)
			}
		}
		if len(tapas) != 1 {
			t.Fatalf("con la herramienta %v hay %d tapas", hm, len(tapas))
		}
		if _, doble := tapas[0].(fyne.DoubleTappable); doble == simple {
			t.Errorf("con la herramienta %v espera el doble clic: %v", hm, doble)
		}
		if quiero, ok := map[Herramienta]desktop.Cursor{EditarImagenes: desktop.CrosshairCursor, Lapiz: desktop.CrosshairCursor, EditarTexto: desktop.TextCursor}[hm]; ok && tapas[0].(desktop.Cursorable).Cursor() != quiero {
			t.Errorf("con la herramienta %v el cursor es %v", hm, tapas[0].(desktop.Cursorable).Cursor())
		}
	}
}

// Cambiar el papel cambia el color de lo que se marca sobre él.
func TestLoMarcadoVaDelColorDelPapel(t *testing.T) {
	x := conObjetos(t, objetosDePrueba())
	x.con("celda", "raya")
	antes := x.h().objetos.r.contornos[0].StrokeColor
	x.p.ponerPapel(papelNoche)
	r := x.h().objetos.r
	if r.contornos[0].StrokeColor == antes || r.contornos[0].StrokeColor != papelNoche.acento() || x.h().objetos.zonas[2].papel != papelNoche {
		t.Errorf("sobre la noche va de %v", r.contornos[0].StrokeColor)
	}
	elegir(x.p, EditarImagenes)
	esperarQue(t, x.listo, "leer las imágenes", func() bool { return len(x.h().puestas) > 0 })
	if x.h().puestas[0].(*enlaceHoja).papel != papelNoche {
		t.Error("las imágenes no van del color del papel")
	}
}
