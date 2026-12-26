// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/base64"
	"image"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// motorVisual finge Drive y el motor: «/PDF/otro.pdf» existe y `/pdf/compare` apunta qué
// campos le llegan, y contesta como el motor de verdad (la forma de `domain`).
type motorVisual struct {
	mu     sync.Mutex
	campos []map[string]string
}

func (m *motorVisual) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v1/folders/root":
		_, _ = io.WriteString(w, `{"id":"raiz"}`)
	case "GET /api/v1/folders/raiz/children":
		_, _ = io.WriteString(w, `{"folders":[{"id":"cpdf","name":"PDF"}],"files":[]}`)
	case "GET /api/v1/folders/cpdf/children":
		_, _ = io.WriteString(w, `{"folders":[],"files":[{"id":"o1","folder_id":"cpdf","name":"otro.pdf"}]}`)
	case "GET /api/v1/files/o1/content":
		_, _ = io.WriteString(w, "%PDF-otro")
	case "POST /api/v1/pdf/content":
		_, _ = io.WriteString(w, `{"total":3,"paginas":[{"numero":1,"ancho":595,"alto":842}]}`)
	case "POST /api/v1/pdf/compare":
		_ = r.ParseMultipartForm(1 << 20)
		campos := map[string]string{"ficheros": strings.Join(nombresDe(r), ",")}
		for k, v := range r.MultipartForm.Value {
			campos[k] = v[0]
		}
		m.mu.Lock()
		m.campos = append(m.campos, campos)
		m.mu.Unlock()
		if !strings.Contains(campos["parejas"], " ") {
			// El PNG del resaltado va en base64 dentro del JSON, como en `[]byte` de Go.
			_, _ = io.WriteString(w, `{"modo":"visual","pagina":{"pagina":2,"pagina_b":3,"ancho":595,"alto":842,"escala":1.5,
			  "porcentaje":0.0123,"regiones":[{"x":50,"y":120,"ancho":120,"alto":14}],"imagen":"`+
				base64.StdEncoding.EncodeToString([]byte("png"))+`"}}`)
			return
		}
		_, _ = io.WriteString(w, `{"modo":"visual","paginas_a":2,"paginas_b":3,"comparadas":3,"truncado":false,"iguales":false,
		  "paginas":[{"pagina":2,"ancho":595,"alto":842,"escala":1.5,"porcentaje":0.0123,"regiones":[{"x":50,"y":120,"ancho":120,"alto":14}]},
		  {"pagina":3,"ancho":595,"alto":842,"escala":0,"porcentaje":0,"regiones":[],"solo_en":"b"}]}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func nombresDe(r *http.Request) []string {
	out := make([]string, 0, len(r.MultipartForm.File["file"]))
	for _, ch := range r.MultipartForm.File["file"] {
		out = append(out, ch.Filename)
	}
	return out
}

// El documento abierto primero y el otro detrás, o al revés, con las parejas y la tolerancia.
func TestCompararPorElAspectoMandaLasParejasYLaTolerancia(t *testing.T) {
	m := &motorVisual{}
	srv := httptest.NewServer(m)
	defer srv.Close()
	ctx := context.Background()
	x := &comparador{abierto: &Documento{pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf", fichero: api.File{Name: "a.pdf"}, datos: []byte("%PDF-a")}}
	x.turno.ruta = "/PDF/otro.pdf"
	if c, err := x.traer(ctx); err != nil || len(c.Paginas) != 1 {
		t.Fatal(c, err)
	}
	r, err := x.visual(ctx, "1-1 2-3", 24, false)
	if err != nil {
		t.Fatal(err)
	}
	if r.PaginasA != 2 || r.PaginasB != 3 || len(r.Paginas) != 2 || r.Paginas[1].SoloEn != "b" || r.Paginas[0].Regiones[0].Ancho != 120 {
		t.Errorf("la respuesta no llega entera: %+v", r)
	}
	p, err := x.visualDePagina(ctx, "2-3", 96, true)
	if err != nil {
		t.Fatal(err)
	}
	if string(p.Imagen) != "png" || p.Pagina != 2 || p.PaginaB != 3 || len(p.Regiones) != 1 {
		t.Errorf("la página no llega entera: %+v", p)
	}
	if len(m.campos) != 2 {
		t.Fatalf("el motor recibió %d peticiones", len(m.campos))
	}
	if c := m.campos[0]; c["modo"] != "visual" || c["tolerancia"] != "24" || c["parejas"] != "1-1 2-3" || c["ficheros"] != "a.pdf,otro.pdf" {
		t.Errorf("el resumen manda %v", c)
	}
	if c := m.campos[1]; c["modo"] != "visual" || c["tolerancia"] != "96" || c["parejas"] != "2-3" || c["ficheros"] != "otro.pdf,a.pdf" {
		t.Errorf("la página manda %v", c)
	}
	// De una sola pareja, el motor contesta la página: es la única que cambia.
	if r, err := x.visual(ctx, "2-3", 48, false); err != nil || r.Iguales || r.Comparadas != 1 || len(r.Paginas) != 1 || r.Paginas[0].PaginaB != 3 {
		t.Errorf("con una pareja: %+v, %v", r, err)
	}
	// Con lo que se firmó va uno solo, que lo lleva dentro.
	x.firma = 2
	if _, err := x.visual(ctx, "1-1 2-3", 24, false); err != nil || m.campos[3]["firma"] != "2" || m.campos[3]["ficheros"] != "a.pdf" {
		t.Errorf("con la firma manda %v, %v", m.campos[3], err)
	}
}

func TestParadasVanEnOrdenYUnaPaginaSinCajasCuentaUna(t *testing.T) {
	got := paradasDe([]DiferenciaVisual{
		{Pagina: 1, Regiones: []RegionVisual{{}, {}}},
		{PaginaB: 2, SoloEn: "b"},
		{Pagina: 4, Regiones: []RegionVisual{{}}},
	})
	quiero := []parada{{0, 0}, {0, 1}, {1, -1}, {2, 0}}
	if !slices.Equal(got, quiero) {
		t.Errorf("paradas %v, quería %v", got, quiero)
	}
	if len(paradasDe(nil)) != 0 {
		t.Error("sin páginas no hay paradas")
	}
	for _, c := range []struct{ actual, total, paso, quiero int }{
		{0, 3, 1, 1}, {2, 3, 1, 0}, {0, 3, -1, 2}, {0, 0, 1, 0}, {0, 1, -1, 0},
	} {
		if got := moverParada(c.actual, c.total, c.paso); got != c.quiero {
			t.Errorf("moverParada(%d,%d,%d) = %d, quería %d", c.actual, c.total, c.paso, got, c.quiero)
		}
	}
}

func TestElPorcentajeNoDiceCeroSiAlgoDifiere(t *testing.T) {
	for _, c := range []struct{ v, quiero float64 }{
		{0, 0}, {0.00001, 0.001}, {0.0123, 0.012}, {0.5, 0.5}, {2.345, 2.35}, {12.345, 12.3},
	} {
		if got := porcentajeRedondeado(c.v); math.Abs(got-c.quiero) > 1e-9 {
			t.Errorf("porcentajeRedondeado(%g) = %g, quería %g", c.v, got, c.quiero)
		}
	}
}

func TestCadaAvisoVisualTieneSuTexto(t *testing.T) {
	p := NuevaPantalla(traductorES(t))
	vistos := map[string]bool{}
	for _, d := range []DiferenciaVisual{{SoloEn: "a"}, {SoloEn: "b"}, {Omitida: true, Motivo: "demasiado_grande"}, {Omitida: true, Motivo: "ilegible"}} {
		k := claveAvisoVisual(d)
		if k == "" || vistos[k] {
			t.Fatalf("%+v: clave %q repetida o vacía", d, k)
		}
		vistos[k] = true
		if p.t(k) == k {
			t.Errorf("la clave %q no tiene texto", k)
		}
	}
	if claveAvisoVisual(DiferenciaVisual{Regiones: []RegionVisual{{}}}) != "" {
		t.Error("una página con cajas no lleva aviso")
	}
	for _, s := range sensibilidades {
		if p.t(s.clave) == s.clave {
			t.Errorf("la sensibilidad %q no tiene texto", s.clave)
		}
	}
}

// visualDePrueba enseña «Visual» con tres de cuatro páginas con diferencias: la 1 con dos
// cajas, la 3 de otro tamaño y la 4 solo en el segundo documento. La 1 ya está dibujada.
func visualDePrueba(t *testing.T) (*modoVisual, fyne.Window) {
	t.Helper()
	return visualDePruebaA(t, fyne.NewSize(1280, 800))
}

func visualDePruebaA(t *testing.T, tam fyne.Size) (*modoVisual, fyne.Window) {
	t.Helper()
	p := NuevaPantalla(traductorES(t))
	p.Idioma = "es"
	w := ventanaSinRelleno(p.Objeto())
	w.Resize(tam)
	p.PonerContenido(documentoDePrueba())
	p.doc = &Documento{pdf: api.NewPDF("http://localhost.invalid", "http://localhost.invalid", nil, nil)}
	dif := DiferenciaVisual{
		Pagina: 1, PaginaB: 1, Ancho: 595, Alto: 842, Escala: 1.5, Porcentaje: 0.0123,
		Regiones: []RegionVisual{{X: 50, Y: 120, Ancho: 120, Alto: 14}, {X: 290, Y: 130, Ancho: 80, Alto: 14}},
	}
	x := &comparador{abierto: p.doc}
	x.turno.ruta = "/PDF/otro.pdf"
	otro := documentoDePrueba()
	otro.Paginas = append(otro.Paginas, Pagina{Numero: 4, Ancho: 595, Alto: 842})
	v := nuevaVistaComparada(p, x, otro, motor.ComparacionLado{Filas: []motor.FilaComparada{{A: 1, B: 1}, {A: 2, B: 2}, {A: 3, B: 3}, {B: 4, Nueva: true}}})
	v.visual = &modoVisual{
		v: v, sens: sensibilidadPorDefecto,
		res: &ComparacionVisual{PaginasA: 3, PaginasB: 4, Comparadas: 4, Paginas: []DiferenciaVisual{
			dif,
			{Pagina: 3, PaginaB: 3, Ancho: 595, Alto: 842, Escala: 1.5, Porcentaje: 2.5, TamanosDistintos: true, Regiones: []RegionVisual{{X: 10, Y: 10, Ancho: 100, Alto: 20}}},
			{PaginaB: 4, Ancho: 595, Alto: 842, SoloEn: "b"},
		}},
		paginas: map[int]*paginaVisual{0: {dif: dif, img: image.NewRGBA(image.Rect(0, 0, 892, 1263))}},
	}
	p.ponerComparada(v)
	v.verVisual(true)
	w.Resize(tam.AddWidthHeight(0, 1))
	w.Resize(tam)
	return v.visual, w
}

func visualObjetos(w fyne.Window) []fyne.CanvasObject { return objetosDe(w.Content()) }

// Lo que hay, de arriba abajo y a lo ancho, en `max-w-3xl` con `p-4`.
func TestCompararPorElAspectoSeColoca(t *testing.T) {
	for _, c := range []struct{ ancho, x, util float32 }{{1280, 272, 736}, {390, 16, 358}, {360, 16, 328}} {
		t.Run(strconv.Itoa(int(c.ancho)), func(t *testing.T) {
			_, w := visualDePruebaA(t, fyne.NewSize(c.ancho, 800))
			defer w.Close()
			objs := visualObjetos(w)
			parrafo := func(empieza string) *ui.Parrafo {
				t.Helper()
				for _, o := range objs {
					if p, ok := o.(*ui.Parrafo); ok && strings.HasPrefix(p.Texto, empieza) {
						return p
					}
				}
				t.Fatalf("no está %q", empieza)
				return nil
			}
			ayuda, resumen, aviso, titulo := parrafo("Compara cada página"), parrafo("3 de 4 páginas"), parrafo("La página 4"), parrafo("Página 1 ·")
			if titulo.Texto != "Página 1 · 0,012 % distinto · Diferencia 1 de 2" {
				t.Errorf("la cabecera dice %q", titulo.Texto)
			}
			sel, _ := primero[*ui.Selector](objs)
			img, hay := primero[*vistaDiferencias](objs)
			if !hay || sel == nil {
				t.Fatal("falta la imagen o la sensibilidad")
			}
			ant, sig := accionesDe(objs)["Anterior"], accionesDe(objs)["Siguiente"]
			if len(ant) != 1 || len(sig) != 1 {
				t.Fatal("faltan Anterior y Siguiente")
			}
			orden := []fyne.CanvasObject{ayuda, sel, resumen, aviso, titulo, img}
			for i, o := range orden[1:] {
				if antes := orden[i]; absoluta(o).Y < absoluta(antes).Y+antes.Size().Height {
					t.Errorf("la pieza %d empieza en %g y la de antes acaba en %g", i+1, absoluta(o).Y, absoluta(antes).Y+antes.Size().Height)
				}
			}
			cerca(t, "la imagen x", absoluta(img).X, c.x)
			cerca(t, "la imagen ancho", img.Size().Width, c.util)
			if quiero := (c.util-2)*842/595 + 2; math.Abs(float64(img.Size().Height-quiero)) > 1 {
				t.Errorf("la imagen mide %g de alto; quiero %g", img.Size().Height, quiero)
			}
			// Juntos si caben, y si no, los botones debajo desde la izquierda.
			fin := absoluta(sig[0]).X + sig[0].Size().Width
			if c.ancho > 640 {
				cerca(t, "Siguiente acaba", fin, c.x+c.util)
			} else if absoluta(ant[0]).X != c.x || absoluta(ant[0]).Y < absoluta(titulo).Y+titulo.Size().Height {
				t.Errorf("Anterior está en %v", absoluta(ant[0]))
			}
			if fin > c.x+c.util+0.1 {
				t.Errorf("los botones se salen: %g", fin)
			}
			cajas := vistaCajas(img)
			if len(cajas) != 2 {
				t.Fatalf("hay %d cajas", len(cajas))
			}
			escala := float64(c.util-2) / 595
			for i, x := range []float64{50, 290} {
				if got := float64(absoluta(cajas[i]).X - c.x); math.Abs(got-(x*escala+1)) > 1.5 {
					t.Errorf("la caja %d está en %g; quiero %g", i, got, x*escala+1)
				}
			}
		})
	}
}

// La imagen absoluta y sus regiones empiezan dentro de `border`, y rounded-sm
// conserva el radio de cuatro píxeles fijado por el canon, independiente del rem.
func TestLaImagenVisualYLasRegionesRespetanSuBorde(t *testing.T) {
	d, w := visualDePrueba(t)
	defer w.Close()
	v, _ := primero[*vistaDiferencias](visualObjetos(w))
	r := test.WidgetRenderer(v).(*vistaDiferenciasRenderer)
	if r.papel.Position() != fyne.NewPos(1, 1) {
		t.Errorf("la imagen empieza en %v", r.papel.Position())
	}
	if m := v.Size().SubtractWidthHeight(2, 2); r.papel.Size() != m {
		t.Errorf("la imagen interior mide %v; quiero %v", r.papel.Size(), m)
	}
	for _, c := range r.cajas {
		if c.CornerRadius != 4 {
			t.Errorf("rounded-sm de la región mide %g", c.CornerRadius)
		}
	}
	var muestras int
	for _, o := range visualObjetos(w) {
		if c, ok := o.(*canvas.Rectangle); ok && c.MinSize() == fyne.NewSize(10, 10) {
			muestras++
			if c.CornerRadius != 4 || (c.FillColor != tema.Color("danger-bg", tema.Claro) && c.FillColor != tema.Color("success-bg", tema.Claro)) {
				t.Errorf("la leyenda no sigue bg-{danger,success}-bg y rounded-sm: %+v", c)
			}
		}
	}
	if muestras != 2 {
		t.Errorf("hay %d muestras de color en la leyenda", muestras)
	}
	// Justo antes y dentro de la segunda caja, que empieza en 130 de 842.
	arriba := v.Size().Height * 130 / 842
	v.Tapped(&fyne.PointEvent{Position: fyne.NewPos(400, arriba-1.5)})
	if d.parada != 0 {
		t.Error("un clic antes del borde superior elige la segunda región")
	}
	v.Tapped(&fyne.PointEvent{Position: fyne.NewPos(400, arriba+2)})
	if d.parada != 1 {
		t.Error("un clic dentro de la segunda región no la elige")
	}
}

func vistaCajas(v *vistaDiferencias) []fyne.CanvasObject {
	cajas := test.WidgetRenderer(v).(*vistaDiferenciasRenderer).cajas
	out := make([]fyne.CanvasObject, 0, len(cajas))
	for _, c := range cajas {
		out = append(out, c)
	}
	return out
}

// TestPulsarUnaCajaVaALaRegion: el clic sobre una región la elige, y navegar con
// Siguiente da la vuelta.
func TestPulsarUnaCajaVaALaRegion(t *testing.T) {
	d, w := visualDePrueba(t)
	defer w.Close()
	objs := visualObjetos(w)
	v, _ := primero[*vistaDiferencias](objs)
	s := v.Size()
	// El centro de la segunda caja (x 290..370, y 130..144 de 595×842).
	v.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(330.0/595)*s.Width, float32(137.0/842)*s.Height)})
	if d.parada != 1 {
		t.Errorf("tras pulsar la segunda caja, la parada es %d", d.parada)
	}
	// Fuera de toda caja no cambia nada.
	v, _ = primero[*vistaDiferencias](visualObjetos(w))
	v.Tapped(&fyne.PointEvent{Position: fyne.NewPos(1, 1)})
	if d.parada != 1 {
		t.Errorf("pulsar en blanco movió la parada a %d", d.parada)
	}
	paradas := paradasDe(d.res.Paginas)
	for range paradas {
		d.parada = moverParada(d.parada, len(paradas), 1)
	}
	if d.parada != 1 {
		t.Errorf("dar la vuelta entera no vuelve al sitio: %d", d.parada)
	}
}
