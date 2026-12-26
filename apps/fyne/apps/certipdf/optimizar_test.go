// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// motorQueOptimiza dice lo que hay, y apunta lo que se le pide al comprimir.
type motorQueOptimiza struct {
	motorDeCapas
	hay     string
	miradas int
	pedido  string
	aviso   chan struct{}
}

func (m *motorQueOptimiza) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/v1/pdf/tools" {
		m.motorDeCapas.ServeHTTP(w, r)
		return
	}
	_ = r.ParseMultipartForm(1 << 20)
	if r.FormValue("op") == "optimizable" {
		m.miradas++
		if m.aviso != nil {
			<-m.aviso
		}
		if m.hay == "" {
			w.WriteHeader(http.StatusInternalServerError)
		}
		_, _ = io.WriteString(w, m.hay)
		return
	}
	m.pedido = r.FormValue("nivel") + " " + r.FormValue("cambio")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_, _ = io.WriteString(w, `{"error":{"code":"pdf_size_same","message":"no"}}`)
}

const loQueHay = `{"bytes":9000,"color":{"cuantas":1200,"bytes":4096,"ppp":300},"gris":{"cuantas":0,"bytes":0},"lineas":{"cuantas":2,"bytes":1024},
"fuentes":[{"nombre":"Entera","bytes":3072,"sobran":1024,"sacable":true},{"nombre":"Otra","bytes":2048,"sobran":1024}],
"descartes":[{"que":"comentarios","cuantos":1500},{"que":"etiquetas","cuantos":1}]}`

// pruebaDeAjustes maneja los mandos de «a medida» como quien los pulsa.
type pruebaDeAjustes struct {
	*testing.T
	p     *Pantalla
	h     *dialogoHerramientas
	listo chan struct{}
	pedir func() string
}

func (x pruebaDeAjustes) selector(rotulo string) *ui.Selector {
	for _, o := range objetosDe(x.p.dialogo.cuerpo) {
		if s, ok := o.(*ui.Selector); ok && s.Rotulo == rotulo {
			return s
		}
	}
	return nil
}

func (x pruebaDeAjustes) elegir(clave, clase string, i int) {
	x.Helper()
	s := x.selector(x.p.t(clave) + " · " + x.p.t(clase))
	if s == nil {
		x.Fatalf("no está «%s» de «%s»", clave, clase)
	}
	s.AlElegir(i)
}

func (x pruebaDeAjustes) casillas() []string {
	casillas := casillasDe(objetosDe(x.p.dialogo.cuerpo))
	out := make([]string, 0, len(casillas))
	for _, c := range casillas {
		out = append(out, c.rotulo)
	}
	return out
}

func (x pruebaDeAjustes) marcar(rotulo string) {
	x.Helper()
	for _, c := range casillasDe(objetosDe(x.p.dialogo.cuerpo)) {
		if c.rotulo == rotulo {
			c.AlPulsar()
			return
		}
	}
	x.Fatalf("no está la casilla %q: %q", rotulo, x.casillas())
}

func (x pruebaDeAjustes) dice(texto string) bool { return dice(objetosDe(x.p.dialogo.cuerpo), texto) }

// deLaOptimizacion son las casillas que solo salen a medida, sin «para la web» ni las de debajo.
func (x pruebaDeAjustes) deLaOptimizacion() []string {
	todas := x.casillas()
	return todas[:slices.Index(todas, x.p.t("pdf.tools.compress.web"))]
}

func ajustesDe(t *testing.T, m *motorQueOptimiza) pruebaDeAjustes {
	t.Helper()
	p, listo, _ := dialogoConMotor(t, m, DialogoHerramientas)
	esperarRed(t, listo)
	p.Idioma = "es"
	h := nuevoDialogoHerramientas(p.dialogo)
	p.dialogo.pintar = h.vista
	p.dialogo.rehacer()
	x := pruebaDeAjustes{T: t, p: p, h: h, listo: listo}
	x.pedir = func() string {
		t.Helper()
		m.pedido = ""
		accionesDe(objetosDe(p.dialogo.cuerpo))["Comprimir"][0].AlPulsar()
		esperarQue(t, listo, "la respuesta", func() bool { return p.dialogo == nil || p.dialogo.fallo != "" })
		p.dialogo.fallo = ""
		return m.pedido
	}
	return x
}

func TestOptimizarAMedida(t *testing.T) {
	m := &motorQueOptimiza{hay: loQueHay, aviso: make(chan struct{})}
	x := ajustesDe(t, m)
	h := x.h
	// Solo se mira al pedirlo, y mientras no contesta no hay nada que ajustar.
	h.elegirNivel("fuerte")
	if m.miradas != 0 {
		t.Error("lo mira sin que nadie lo pida")
	}
	h.elegirNivel("a-medida")
	if !x.dice(x.p.t("pdf.working")) || len(x.deLaOptimizacion()) != 0 {
		t.Error("no dice que lo está mirando")
	}
	close(m.aviso)
	esperarQue(t, x.listo, "lo que hay", func() bool { return h.medida.mirado })
	for _, quiero := range []string{
		"Imágenes en color · 1200 · 4,0 KB · hasta 300 ppp", "Imágenes en blanco y negro · 2 · 1,0 KB",
		"Solo las que pasan de 165 ppp", "Solo las que pasan de 450 ppp",
	} {
		if !x.dice(quiero) {
			t.Errorf("no dice %q", quiero)
		}
	}
	if x.selector(x.p.t("pdf.optimize.resolution")+" · "+x.p.t("pdf.optimize.gray")) != nil {
		t.Error("ofrece ajustar las grises, que no hay")
	}
	if x.selector(x.p.t("pdf.optimize.quality")+" · "+x.p.t("pdf.optimize.line")) != nil {
		t.Error("ofrece la calidad de las de un bit")
	}
	if got := x.pedir(); got != `a-medida {"color":{"ppp":150,"desde":165,"calidad":70},"gris":{"ppp":150,"desde":165,"calidad":70},"lineas":{"ppp":300},"solo_letras_usadas":true}` {
		t.Errorf("de serie manda %s", got)
	}

	x.elegir("pdf.optimize.resolution", "pdf.optimize.color", 2)
	if !x.dice("Solo las que pasan de 144 ppp") {
		t.Error("al cambiarla sigue el umbral de antes")
	}
	x.elegir("pdf.optimize.quality", "pdf.optimize.color", 4)
	x.elegir("pdf.optimize.resolution", "pdf.optimize.line", 5)
	if !x.dice("Solo las que pasan de 900 ppp") {
		t.Error("las de un bit no tienen sus resoluciones")
	}
	x.elegir("pdf.optimize.resolution", "pdf.optimize.line", 0)
	if got := x.selector("Resolución · Imágenes en color").Elegida; got != 2 {
		t.Errorf("la resolución elegida es la %d", got)
	}
	if got := x.selector("Calidad · Imágenes en color").Elegida; got != 4 {
		t.Errorf("la calidad elegida es la %d", got)
	}
	// Volver a pulsar el nivel en el que se está no quita lo elegido.
	h.elegirNivel("a-medida")
	if slices.Contains(x.deLaOptimizacion(), "Entera · 3,0 KB") {
		t.Error("las fuentes que se pueden sacar salen sin abrirlas")
	}
	for _, o := range objetosDe(x.p.dialogo.cuerpo) {
		if f, ok := o.(*filaDeProblema); ok {
			f.AlPulsar()
		}
	}
	quiero := []string{"Quitar las letras que no se usan · 2,0 KB", "Entera · 3,0 KB", "Comentarios · 1500", "Etiquetas de accesibilidad"}
	if got := x.deLaOptimizacion(); !slices.Equal(got, quiero) {
		t.Errorf("salen %q; quería %q", got, quiero)
	}
	for _, c := range []string{quiero[0], quiero[1], quiero[2], quiero[3]} {
		x.marcar(c)
	}
	x.p.dialogo.rehacer()
	if got := x.pedir(); got != `a-medida {"color":{"ppp":96,"calidad":50},"gris":{"ppp":150,"desde":165,"calidad":70},"lineas":{},"sin_fuente":["Entera"],"quitar":["comentarios","etiquetas"]}` {
		t.Errorf("elegido, manda %s", got)
	}
	x.marcar(quiero[1])
	x.marcar(quiero[2])
	if got := x.pedir(); !strings.HasSuffix(got, `"lineas":{},"quitar":["etiquetas"]}`) {
		t.Errorf("al desmarcar manda %s", got)
	}
	// En otro nivel no viaja nada de esto, y al volver se parte de ese sin mirarlo otra vez.
	h.elegirNivel("equilibrada")
	if got := x.pedir(); got != "equilibrada " {
		t.Errorf("equilibrada manda %s", got)
	}
	h.elegirNivel("a-medida")
	if got := x.pedir(); got != `a-medida {"color":{"calidad":82},"gris":{"calidad":82},"lineas":{},"solo_letras_usadas":true}` || m.miradas != 1 {
		t.Errorf("al volver manda %s, con %d miradas", got, m.miradas)
	}
}

func TestOptimizarSinSaberQueHay(t *testing.T) {
	m := &motorQueOptimiza{}
	x := ajustesDe(t, m)
	x.h.elegirNivel("a-medida")
	esperarQue(t, x.listo, "el fallo", func() bool { return x.h.medida.mirado })
	if got := x.deLaOptimizacion(); len(got) != 1+len(motor.QueSeDescarta) || strings.ContainsAny(strings.Join(got, ""), "0123456789·") {
		t.Errorf("sin saberlo salen %q", got)
	}
	for _, clase := range []string{"color", "gray", "line"} {
		if x.selector(x.p.t("pdf.optimize.resolution")+" · "+x.p.t("pdf.optimize."+clase)) == nil || !x.dice(x.p.t("pdf.optimize."+clase)) {
			t.Errorf("no sale %s, o dice cuántas hay sin saberlo", clase)
		}
	}
	// Y de lo que no hay nada, no sale nada.
	x.h.medida.hay = &motor.LoOptimizable{}
	x.p.dialogo.rehacer()
	if got := x.deLaOptimizacion(); len(got) != 0 || x.dice(x.p.t("pdf.space.fonts")) || x.dice(x.p.t("pdf.optimize.discard")) {
		t.Errorf("sin nada que optimizar salen %q", got)
	}
}

// En una acción no hay documento que mirar, y lo elegido vuelve al abrir el paso.
func TestOptimizarEnUnaAccion(t *testing.T) {
	m := &motorQueOptimiza{hay: loQueHay}
	p, listo, _ := dialogoConMotor(t, m, SinDialogo)
	var sale *pasoDeAccion
	abre := func(x pasoDeAccion) pruebaDeAjustes {
		p.elegirPaso(x, true, func(y *pasoDeAccion) { sale = y })
		return pruebaDeAjustes{T: t, p: p, listo: listo}
	}
	x := abre(pasoDeAccion{Op: "comprimir"})
	for _, o := range objetosDe(p.dialogo.cuerpo) {
		if s, ok := o.(*ui.Selector); ok {
			s.AlElegir(len(nivelesCompresion) - 1)
			break
		}
	}
	if got := x.deLaOptimizacion(); len(got) != 1+len(motor.QueSeDescarta) || m.miradas != 0 {
		t.Fatalf("salen %q, y se ha mirado %d veces", got, m.miradas)
	}
	x.elegir("pdf.optimize.resolution", "pdf.optimize.gray", 1)
	x.marcar("Enlaces")
	accionesDe(objetosDe(p.dialogo.cuerpo))["Comprimir"][0].AlPulsar()
	if sale == nil || sale.Optimizar == nil || sale.Optimizar.Gris.PPP != 72 || !slices.Equal(sale.Optimizar.Quitar, []string{"enlaces"}) {
		t.Fatalf("el paso es %+v", sale)
	}
	if datos, ok := sale.cambio().Datos.(motor.OpcionesDeOptimizar); !ok || datos.Gris.PPP != 72 {
		t.Errorf("al ejecutarlo se manda %+v", sale.cambio())
	}
	if (pasoDeAccion{Op: "comprimir"}).cambio().Datos != nil {
		t.Error("sin nada a medida manda datos")
	}

	guardado := *sale
	x = abre(guardado)
	if s := x.selector("Resolución · Imágenes en grises"); s == nil || s.Elegida != 1 {
		t.Fatalf("no vuelve lo guardado: %+v", s)
	}
	x.marcar("Enlaces")
	x.elegir("pdf.optimize.resolution", "pdf.optimize.gray", 2)
	if guardado.Optimizar.Gris.PPP != 72 || !slices.Equal(guardado.Optimizar.Quitar, []string{"enlaces"}) {
		t.Errorf("cambia el paso sin haberlo aceptado: %+v", guardado.Optimizar)
	}
}
