// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package encuadrar

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Las mismas cuentas que `editor/medidas.ts`, con los mismos casos.
//
// VISTO EN ROJO (2026-12-29) con el ancla al revés, y girando hacia el lado de la línea.
func TestLasMedidasDeLosDialogos(t *testing.T) {
	crudo, err := os.ReadFile("testdata/medidas.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos struct {
		Unidades []struct {
			PX, PPP, Vale float64
			Unidad        string
			Todo          int
		}
		EnPixeles []struct {
			V, PPP, PX float64
			Unidad     string
			Todo       int
		}
		Escalas []struct {
			Largo, N, Metros float64
			Medida           int
			DePie            bool
		}
		DeRegla []struct {
			Unidad    string
			Q         numeros
			Eje       int
			PPP, Vale float64
			DePie     bool
		}
		Ancladas []struct {
			Marco, A, Ancla [2]int
			X, Y            int
		}
		Lineas      []struct{ DX, DY, Grados float64 }
		Reales      []struct{ Foto, Copia, Es [2]int }
		Enderezadas []struct {
			Pasos          []model.Paso
			DX, DY, Grados float64
		}
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	for _, c := range casos.Unidades {
		if v := EnUnidad(c.PX, c.Unidad, c.Todo, c.PPP); v != c.Vale {
			t.Errorf("%v px son %v %s, y tocaba %v", c.PX, v, c.Unidad, c.Vale)
		}
	}
	for _, c := range casos.EnPixeles {
		if v := EnPixeles(c.V, c.Unidad, c.Todo, c.PPP); math.Abs(v-c.PX) > 1e-5 {
			t.Errorf("%v %s son %v px, y tocaba %v", c.V, c.Unidad, v, c.PX)
		}
	}
	marcos := map[bool]image.Point{false: image.Pt(6000, 4000), true: image.Pt(4000, 6000)}
	for _, c := range casos.Escalas {
		if v := MetrosDelMarco(c.Largo, c.N, c.Medida, marcos[c.DePie]); math.Abs(v-c.Metros) > 1e-9 {
			t.Errorf("%+v: %v", c, v)
		}
	}
	for _, c := range casos.DeRegla {
		if v := DeRegla(c.Unidad, c.Q, marcos[c.DePie], c.Eje, c.PPP); math.Abs(v-c.Vale) > 1e-9 {
			t.Errorf("%+v: %v", c, v)
		}
	}
	for _, c := range casos.Ancladas {
		v := Anclada(image.Pt(c.Marco[0], c.Marco[1]), image.Pt(c.A[0], c.A[1]), c.Ancla)
		if v != image.Rect(c.X, c.Y, c.X+c.A[0], c.Y+c.A[1]) {
			t.Errorf("%+v: %v", c, v)
		}
	}
	for _, c := range casos.Lineas {
		if g := EnLinea(c.DX, c.DY); math.Abs(g-c.Grados) > 1e-5 {
			t.Errorf("(%v, %v): %v, y tocaba %v", c.DX, c.DY, g, c.Grados)
		}
	}
	for _, c := range casos.Enderezadas {
		if g := Enderezada(model.Receta{Pasos: c.Pasos}, c.DX, c.DY); math.Abs(g-c.Grados) > 1e-5 {
			t.Errorf("%+v: %v", c, g)
		}
	}
	for _, c := range casos.Reales {
		if v := Real(image.Pt(c.Foto[0], c.Foto[1]), image.Pt(c.Copia[0], c.Copia[1])); v != image.Pt(c.Es[0], c.Es[1]) {
			t.Errorf("%+v: %v", c, v)
		}
	}
	if len(casos.Reales)*len(casos.Escalas)*len(casos.DeRegla)*len(casos.Enderezadas)*len(casos.Unidades)*len(casos.EnPixeles)*len(casos.Ancladas)*len(casos.Lineas) == 0 {
		t.Error("faltan casos")
	}
}

// Poner lo que dice [Enderezada] deja la línea a nivel, se le hubiera hecho lo que fuera a la foto.
//
// VISTO EN ROJO (2026-12-29) sin deshacer el espejo, y girándola al otro lado.
func TestEnderezarPorUnaLinea(t *testing.T) {
	foto := image.Pt(900, 600)
	recto, girado := paso(model.PasoEnderezar, numeros{"grados": 4}), paso(model.PasoGiro, numeros{"grados": 90})
	espejo := model.Paso{Tipo: model.PasoEspejo, Eje: "h"}
	for _, r := range []model.Receta{
		receta(), receta(recto), receta(recto, espejo), receta(espejo, recto), receta(recto, girado, espejo),
		receta(espejo), receta(girado, espejo, recto, paso(model.PasoTamanyo, numeros{"ancho": 0.5, "alto": 0.8, "modo": 1})),
	} {
		antes := render.EncuadreDe(foto, r)
		w, h := antes.Medidas()
		x0, y0 := antes.AFoto(0.3, 0.4)
		x1, y1 := antes.AFoto(0.7, 0.45)
		grados := Enderezada(r, 0.4*w, 0.05*h)
		sale := r.Clonar()
		donde := slices.IndexFunc(sale.Pasos, func(p model.Paso) bool { return p.Tipo == model.PasoEnderezar })
		if donde < 0 {
			donde, sale.Pasos = len(sale.Pasos), append(sale.Pasos, recto)
		}
		sale.Pasos[donde] = paso(model.PasoEnderezar, numeros{"grados": grados})
		ahora := render.EncuadreDe(foto, sale)
		w, h = ahora.Medidas()
		a, b := ahora.AMarco(x0, y0)
		c, d := ahora.AMarco(x1, y1)
		if min(math.Abs(a-c)*w, math.Abs(b-d)*h) > 0.01 {
			t.Errorf("%+v: de (%v, %v) a (%v, %v)", r.Pasos, a, b, c, d)
		}
	}
}

// VISTO EN ROJO (2026-12-29) sin sumar lo que se había añadido, y sin parar en lo que no vuelve.
func TestVolverAEnsenyarLoRecortado(t *testing.T) {
	foto := image.Pt(1000, 600)
	recortada := Ventana(receta(), foto, corte(100, 50, 700, 450), nil)
	for _, c := range []struct {
		que  string
		r    model.Receta
		mide image.Point
		son  []model.TipoPaso
	}{
		{"nada que enseñar", receta(), foto, nil},
		{"recortada", recortada, foto, nil},
		{"girada", Girar(recortada, foto, 90), image.Pt(600, 1000), []model.TipoPaso{"giro"}},
		{"girada al revés y en un espejo", Espejar(Girar(recortada, foto, 270), foto, "v"), image.Pt(600, 1000), []model.TipoPaso{"giro", "espejo"}},
		{"a la mitad", Tamanyo(recortada, foto, image.Pt(300, 200), 1, 0), image.Pt(500, 300), []model.TipoPaso{"tamanyo"}},
		{"con lienzo a un lado y recorte al otro", Ventana(receta(), foto, corte(-50, 100, 900, 600), &Color{1, 0, 0}), image.Pt(1050, 600), []model.TipoPaso{"lienzo"}},
	} {
		r := Revelar(c.r, foto)
		if err := r.Valida(); err != nil {
			t.Errorf("%s: %v", c.que, err)
		}
		if m := Medidas(r, foto); m != c.mide || !slices.Equal(tipos(r), c.son) {
			t.Errorf("%s: mide %v con %v, y tocaba %v con %v", c.que, m, tipos(r), c.mide, c.son)
		}
	}
	torcida := receta(recortada.Pasos[0], paso(model.PasoEnderezar, numeros{"grados": 5}))
	antes := Medidas(torcida, foto)
	torcida = Ventana(torcida, foto, corte(20, 20, 220, 220), nil)
	if m := Medidas(Revelar(torcida, foto), foto); m != antes {
		t.Errorf("enderezada: vuelve a medir %v, y tocaba %v", m, antes)
	}
}

// VISTO EN ROJO (2026-12-29) redondeando hacia dentro.
func TestLoVisible(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 100, 50))
	if v := Visible(m, image.Pt(100, 50)); !v.Empty() {
		t.Errorf("sin nada: %v", v)
	}
	for y := 10; y < 21; y++ {
		for x := 30; x < 45; x++ {
			m.Pix[m.PixOffset(x, y)+3] = 1
		}
	}
	if v := Visible(m, image.Pt(100, 50)); v != image.Rect(30, 10, 45, 21) {
		t.Errorf("%v", v)
	}
	if v := Visible(m, image.Pt(333, 167)); v != image.Rect(99, 33, 150, 71) {
		t.Errorf("en grande: %v", v)
	}
}

func TestLasOrdenes(t *testing.T) {
	foto := image.Pt(1000, 600)
	for _, c := range []struct {
		orden string
		mide  image.Point
		son   []model.TipoPaso
	}{
		{`{"que":"ventana","x":-10,"y":0,"ancho":1010,"alto":600,"relleno":[1,0.5,0]}`, image.Pt(1010, 600), []model.TipoPaso{"lienzo"}},
		{`{"que":"tamanyo","ancho":500,"alto":300,"modo":3,"ppp":150}`, image.Pt(500, 300), []model.TipoPaso{"tamanyo"}},
		{`{"que":"girar","grados":-90}`, image.Pt(600, 1000), []model.TipoPaso{"giro"}},
		{`{"que":"espejar","eje":"v"}`, foto, []model.TipoPaso{"espejo"}},
		{`{"que":"revelar"}`, foto, nil},
	} {
		var o Orden
		if err := json.Unmarshal([]byte(c.orden), &o); err != nil {
			t.Fatal(err)
		}
		r, err := Aplicar(receta(), foto, o)
		if err != nil || Medidas(r, foto) != c.mide || !slices.Equal(tipos(r), c.son) {
			t.Errorf("%s: %v, %+v", c.orden, err, r.Pasos)
		}
	}
	for _, o := range []Orden{{Que: "nada"}, {Que: "espejar", Eje: "x"}, {Que: "tamanyo", Ancho: 700, Alto: 700, Modo: model.RemuestreoXBR}} {
		if _, err := Aplicar(receta(), foto, o); !errors.Is(err, model.ErrInvalidInput) {
			t.Errorf("%+v: %v", o, err)
		}
	}
}

// Lo seleccionado con la forma de una capa va con ella, también dentro de otra y en las guardadas.
//
// VISTO EN ROJO (2026-12-29) sin mudar las selecciones.
func TestLaSeleccionVaConElMarco(t *testing.T) {
	foto := image.Pt(1000, 600)
	forma := paso(model.PasoForma, numeros{"figura": 1, "x": 0.5, "y": 0.5, "ancho": 0.2, "alto": 0.2, "r": 1, "g": 0, "b": 0, "grosor": 0.01})
	silueta := model.Mascara{Tipo: model.MascaraSilueta, Params: numeros{"luz": 0}, Pasos: []model.Paso{forma}}
	r := receta(forma)
	r.Selecciones = []model.Seleccion{{Nombre: "a", Mascara: silueta}}
	viva := model.Mascara{Tipo: model.MascaraCompuesta, Partes: []model.Mascara{silueta}}
	sale, err := Aplicar(r, foto, Orden{Que: "ventana", X: 500, Y: 300, Ancho: 500, Alto: 300, Seleccion: &viva})
	if err != nil {
		t.Fatal(err)
	}
	suya := sale.Pasos[len(sale.Pasos)-1]
	if suya.Params["x"] != 0 || math.Abs(suya.Params["ancho"]-0.4) > 1e-9 {
		t.Fatalf("la capa: %+v", suya)
	}
	for donde, k := range map[string]model.Mascara{"guardada": sale.Selecciones[0].Mascara, "viva": sale.Seleccion.Partes[0]} {
		if !reflect.DeepEqual(k.Pasos[0], suya) {
			t.Errorf("la %s: %+v", donde, k.Pasos[0])
		}
	}
	if viva.Partes[0].Pasos[0].Params["x"] != 0.5 {
		t.Error("ha cambiado la que se le dio")
	}
}

// Se haga lo que se haga antes, la foto queda midiendo justo lo que se pide.
//
// VISTO EN ROJO (2026-12-29) sin arreglar el cambio de tamaño que queda detrás de una ventana.
func TestMideLoQueSePide(t *testing.T) {
	azar := rand.New(rand.NewPCG(16, 1)) //nolint:gosec // son casos de prueba
	foto := image.Pt(1237, 811)
	for range 400 {
		r := receta()
		for range 6 {
			antes := Medidas(r, foto)
			entre := func(a, b int) int { return a + azar.IntN(b-a+1) }
			pide := antes
			var que string
			switch azar.IntN(5) {
			case 0:
				w, h := entre(1, antes.X), entre(1, antes.Y)
				v := image.Rect(0, 0, w, h).Add(image.Pt(entre(0, antes.X-w), entre(0, antes.Y-h)))
				que, pide = "recortar", v.Size()
				r = Ventana(r, foto, v, nil)
			case 1:
				v := image.Rect(-entre(0, 300), -entre(0, 300), antes.X+entre(0, 300), antes.Y+entre(0, 300))
				que, pide = "más lienzo", v.Size()
				r = Ventana(r, foto, v, nil)
			case 2:
				que, pide = "cambiar de tamaño", image.Pt(entre(100, 2000), entre(100, 2000))
				r = Tamanyo(r, foto, pide, model.RemuestreoBilineal, 0)
			case 3:
				que, pide = "girar", image.Pt(antes.Y, antes.X)
				r = Girar(r, foto, 90)
			case 4:
				que = "espejar"
				r = Espejar(r, foto, "h")
			}
			if m := Medidas(r, foto); m != pide {
				t.Fatalf("%s una de %v: mide %v, y tocaba %v: %+v", que, antes, m, pide, r.Pasos)
			}
			if err := r.Valida(); err != nil {
				t.Fatalf("%s: %v", que, err)
			}
		}
	}
}

// Los casos los comparte el navegador: `ACTUALIZAR_GUIAS=1` los vuelve a escribir.
//
// VISTO EN ROJO (2026-12-29) con la espiral girando al otro lado.
func TestLasGuiasDelRecorte(t *testing.T) {
	type caso struct {
		Guia   string
		Mide   [2]int
		Lineas [][][2]float64
	}
	casos := make([]caso, 0, 2*len(Guias))
	for _, g := range Guias {
		for _, m := range [][2]int{{600, 400}, {200, 300}} {
			c := caso{g, m, LineasDeGuia(g, image.Pt(m[0], m[1]))}
			for _, l := range c.Lineas {
				for i, p := range l {
					l[i] = [2]float64{math.Round(p[0]*1e6) / 1e6, math.Round(p[1]*1e6) / 1e6}
					if min(p[0], p[1]) < -1e-9 || max(p[0], p[1]) > 1+1e-9 {
						t.Errorf("%s en %v se sale: %v", g, m, p)
					}
				}
			}
			casos = append(casos, c)
		}
	}
	const fichero = "testdata/guias.json"
	if os.Getenv("ACTUALIZAR_GUIAS") != "" {
		sale, err := json.Marshal(casos)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fichero, append(sale, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	crudo, err := os.ReadFile(fichero)
	if err != nil {
		t.Fatal(err)
	}
	var quiero []caso
	if err := json.Unmarshal(crudo, &quiero); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(casos, quiero) {
		t.Error("las guías han cambiado")
	}
	// La espiral acaba en el punto áureo de verdad, y cada arco sigue por donde iba el de antes.
	l := LineasDeGuia("espiral", image.Pt(1, 1))[0]
	fin := l[len(l)-1]
	if math.Hypot(fin[0]-0.7236, fin[1]-0.7236) > 0.03 {
		t.Errorf("acaba en %v", fin)
	}
	for i := 1; i < len(l); i++ {
		if d := math.Hypot(l[i][0]-l[i-1][0], l[i][1]-l[i-1][1]); d > 0.21 {
			t.Errorf("salta de %v a %v", l[i-1], l[i])
		}
	}
}

// El navegador no llama al núcleo para lo que solo mueve la foto (`editor/cambioDeMarco.ts`), y tiene
// que salirle la misma receta: comprueba estos casos con la suya.
func TestLasOrdenesDelNavegador(t *testing.T) {
	type caso struct {
		Foto   [2]int          `json:"foto"`
		Receta json.RawMessage `json:"receta"`
		Orden  json.RawMessage `json:"orden"`
		Sale   json.RawMessage `json:"sale"`
	}
	const fichero = "testdata/ordenes.json"
	crudo, err := os.ReadFile(fichero)
	if err != nil {
		t.Fatal(err)
	}
	var casos []caso
	if err := json.Unmarshal(crudo, &casos); err != nil || len(casos) == 0 {
		t.Fatal("sin casos", err)
	}
	for i := range casos {
		c := &casos[i]
		var r model.Receta
		var o Orden
		if err := errors.Join(json.Unmarshal(c.Receta, &r), json.Unmarshal(c.Orden, &o)); err != nil {
			t.Fatal(err)
		}
		sale, err := Aplicar(r, image.Pt(c.Foto[0], c.Foto[1]), o)
		if err != nil {
			t.Errorf("%s: %v", c.Orden, err)
		}
		tiene, err := json.Marshal(sale)
		if err != nil {
			t.Fatal(err)
		}
		if os.Getenv("ACTUALIZAR_ORDENES") != "" {
			c.Sale = tiene
		}
		if !bytes.Equal(c.Sale, tiene) {
			t.Errorf("%s con %s sale %s, y tenía que salir %s", c.Receta, c.Orden, tiene, c.Sale)
		}
	}
	if os.Getenv("ACTUALIZAR_ORDENES") != "" {
		sale, err := json.Marshal(casos)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fichero, append(sale, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
