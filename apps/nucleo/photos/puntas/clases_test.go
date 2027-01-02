// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package puntas

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

const deBiblioteca = "testdata/biblioteca.json"

// casosDeBiblioteca son los que pasan las dos: cada orden, sobre la de partida.
type casosDeBiblioteca struct {
	// Nuevos son con los que se empieza uno desde cero.
	Nuevos  map[string]Pincel `json:"nuevos"`
	Partida Biblioteca        `json:"partida"`
	Leidas  []struct {
		Que      string          `json:"que"`
		Guardada json.RawMessage `json:"guardada"`
		Queda    Biblioteca      `json:"queda"`
	} `json:"leidas"`
	Ordenes []struct {
		Que     string     `json:"que"`
		Orden   string     `json:"orden"`
		ID      string     `json:"id,omitempty"`
		Nombre  string     `json:"nombre,omitempty"`
		Clase   string     `json:"clase,omitempty"`
		Tras    string     `json:"tras,omitempty"`
		Copia   string     `json:"copia,omitempty"`
		Pincel  *Pincel    `json:"pincel,omitempty"`
		Fichero *Fichero   `json:"fichero,omitempty"`
		Queda   Biblioteca `json:"queda"`
	} `json:"ordenes"`
}

// numerados da los ids por orden, para que se pueda decir cuáles tocan.
func numerados() func() string {
	n := 0
	return func() string { n++; return fmt.Sprint("n", n) }
}

func enTexto(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Los mismos que pasa `editor/biblioteca.test.ts`. Con ACTUALIZAR_BIBLIOTECA=1 se escribe lo que
// queda, que hay que leer antes de darlo por bueno.
func TestLaBibliotecaSeMueveIgualQueEnLaWeb(t *testing.T) {
	crudo, err := os.ReadFile(deBiblioteca)
	if err != nil {
		t.Fatal(err)
	}
	var c casosDeBiblioteca
	if err := json.Unmarshal(crudo, &c); err != nil {
		t.Fatal(err)
	}
	actualizar := os.Getenv("ACTUALIZAR_BIBLIOTECA") != ""
	es := func(que string, queda *Biblioteca, sale Biblioteca) {
		t.Helper()
		if actualizar {
			*queda = sale
		}
		if a, b := enTexto(t, sale), enTexto(t, *queda); a != b {
			t.Errorf("%s:\n%s\ny tocaba\n%s", que, a, b)
		}
	}
	for i := range c.Leidas {
		l := &c.Leidas[i]
		es(l.Que, &l.Queda, LeerBiblioteca(l.Guardada))
	}
	nuevos := map[string]Pincel{"redondo": NuevoRedondo(), "cuadrado": NuevoCuadrado(), "imagen": deImagen}
	if actualizar {
		c.Nuevos = nuevos
	}
	if a, b := enTexto(t, nuevos), enTexto(t, c.Nuevos); a != b {
		t.Errorf("se empieza con\n%s\ny en la web con\n%s", a, b)
	}
	antes := enTexto(t, c.Partida)
	for i := range c.Ordenes {
		o, b, id := &c.Ordenes[i], c.Partida, numerados()
		switch o.Orden {
		case "conClase":
			b = b.ConClase(Clase{ID: "c9", Nombre: o.Nombre, Creada: 900, Pinceles: []Propio{}}, o.Tras)
		case "renombrada":
			b = b.Renombrada(o.Clase, o.Nombre)
		case "devuelta":
			b = b.SinClase("c2").SinPincel("b").Renombrada("c3", "Cielo").Devuelta(b)
		case "sinClase":
			b = b.SinClase(o.Clase)
		case "porNombre", "porFecha":
			b = b.EnOrden(o.Orden == "porNombre")
		case "conPinceles":
			b = b.ConPinceles(o.Clase, o.Tras, Propio{ID: id(), Pincel: *o.Pincel}, Propio{ID: id(), Pincel: *o.Pincel})
		case "conPincel", "enNinguna":
			if o.Orden == "enNinguna" {
				b = nil
			}
			b = b.ConPincel(Propio{ID: id(), Pincel: *o.Pincel}, o.Clase, Clase{ID: "c9", Nombre: "Mis pinceles", Creada: 900}, o.Tras)
		case "cambiado":
			b = b.Cambiado(o.ID, func(p *Pincel) { *p = *o.Pincel })
		case "sinPincel":
			b = b.SinPincel(o.ID)
		case "llevado":
			b = b.Llevado(o.ID, o.Clase, o.Copia)
		case "deFichero":
			b = b.ConPinceles(o.Clase, "", o.Fichero.Propios("Pincel", id)...)
		default:
			t.Fatalf("no se sabe qué es %q", o.Orden)
		}
		es(o.Que, &o.Queda, b)
		if enTexto(t, c.Partida) != antes {
			t.Fatalf("%s: ha cambiado la de partida", o.Que)
		}
	}
	if actualizar {
		b, _ := json.MarshalIndent(c, "", " ")
		if err := os.WriteFile(deBiblioteca, append(b, '\n'), 0o644); err != nil { //nolint:gosec // un fichero del repositorio
			t.Fatal(err)
		}
	}
}

func TestLosTopesDeUnaBiblioteca(t *testing.T) {
	b, id := Biblioteca{}, numerados()
	for range MaxClases + 3 {
		b = b.ConClase(Clase{ID: id(), Nombre: "Uno"}, "")
	}
	if len(b) != MaxClases || b[MaxClases-1].Nombre != fmt.Sprint("Uno ", MaxClases) {
		t.Errorf("%d clases, y la última es %q", len(b), b[len(b)-1].Nombre)
	}
	muchos := make([]Propio, MaxPinceles+20)
	for i := range muchos {
		muchos[i] = Propio{ID: id()}
	}
	b = b.ConPinceles(b[0].ID, "", muchos[:10]...).ConPinceles(b[0].ID, "", muchos[10:]...)
	if n := len(b[0].Pinceles); n != MaxPinceles {
		t.Errorf("%d pinceles", n)
	}
	b = b.ConPinceles(b[1].ID, "", Propio{ID: "otro"})
	if q := b.Llevado("otro", b[0].ID, ""); len(q[1].Pinceles) != 1 {
		t.Error("llevarlo a donde no cabe lo ha perdido")
	}
	if q := LeerBiblioteca([]byte(enTexto(t, b))); len(q) != MaxClases || len(q[0].Pinceles) != MaxPinceles {
		t.Error("lo guardado no es lo que vuelve")
	}
}

func TestUnaClaseEnUnFichero(t *testing.T) {
	c := Clase{ID: "a", Nombre: "Mía", Pinceles: []Propio{{ID: "p", Pincel: Pincel{
		Nombre: "Uno", Radio: 0.1, Dureza: 1, Mezcla: "multiplicar", Con: "borrar", Punta: model.Punta{Dibujos: []model.Dibujo{{Serie: "tiza"}}},
	}}}}
	b, err := c.EnFichero()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte(`"id"`)) {
		t.Errorf("los ids son de esta biblioteca: %s", b)
	}
	f, err := Leer(b)
	if err != nil {
		t.Fatal(err)
	}
	vuelve := f.Propios("Pincel", func() string { return "p" })
	if f.Nombre != "Mía" || enTexto(t, vuelve) != enTexto(t, c.Pinceles) {
		t.Errorf("%q %+v", f.Nombre, vuelve)
	}
}

// deUnColor es una imagen lisa.
func deUnColor(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:], []byte{c.R, c.G, c.B, c.A})
	}
	return img
}

func TestLosDibujosDeUnPincelCabenJuntos(t *testing.T) {
	negro := deUnColor(300, 300, color.NRGBA{A: 255})
	p, err := ConForma(model.Punta{Otras: []model.Punta{{}}}, 0, negro, false)
	if err != nil || p.Dibujos[0].Ancho != model.MaxLadoPunta || p.Param("separa") == 0 {
		t.Fatalf("uno solo va entero, y separado: %+v, %v", p, err)
	}
	primera, antes := p, enTexto(t, p)
	for i := range model.MaxDibujos + model.MaxDibujos - 1 {
		if p, err = ConForma(p, min(1, i/(model.MaxDibujos-1)), negro, i%2 == 0); err != nil {
			t.Fatal(i, err)
		}
	}
	if p, err = ConPapel(p, 0, negro); err != nil {
		t.Fatal(err)
	}
	// Los grandes se han ido quedando como los demás, y dejan sitio para pintar con él.
	if len(p.Dibujos) != model.MaxDibujos || len(p.Otras[0].Dibujos) != model.MaxDibujos || p.Coste() > model.MaxPuntosPincel*3/5 {
		t.Errorf("%d y %d dibujos, y cuesta %d", len(p.Dibujos), len(p.Otras[0].Dibujos), p.Coste())
	}
	if p.Param("texmodo") != 2 {
		t.Error("un papel que no se nota no hace falta")
	}
	menor, mayor := 1<<30, 0
	for _, q := range puntasDe(&p) {
		for _, d := range q.Dibujos {
			menor, mayor = min(menor, len(d.Pix)), max(mayor, len(d.Pix))
		}
	}
	if mayor > 3*menor {
		t.Errorf("uno se ha quedado con todo el sitio: de %d a %d bytes", menor, mayor)
	}
	if _, err := ConForma(p, 0, negro, false); err == nil {
		t.Error("no caben más dibujos")
	}
	if _, err := ConForma(p, 2, negro, false); err == nil {
		t.Error("esa punta no la lleva")
	}
	// VISTO EN ROJO (2026-12-29): sin clonarla, la que se le da cambia.
	if enTexto(t, primera) != antes {
		t.Error("ha cambiado el que se le ha dado")
	}
	if r, _ := ConPapel(model.Punta{Params: map[string]float64{"texmodo": 1}}, 0, negro); r.Param("texmodo") != 1 {
		t.Error("cómo se nota el papel ya estaba dicho")
	}
}

func TestLoQueSeEnsenyaDeUnDibujo(t *testing.T) {
	v := Vista(model.Dibujo{Serie: "estrella"}, 40)
	if v.Rect.Dx() != 40 || v.Rect.Dy() != 40 || v.NRGBAAt(20, 20) != (color.NRGBA{A: 255}) || v.NRGBAAt(0, 0).A != 0 {
		t.Errorf("%v: en medio %v y en la esquina %v", v.Rect, v.NRGBAAt(20, 20), v.NRGBAAt(0, 0))
	}
	rojo := DeImagen(deUnColor(20, 10, color.NRGBA{R: 255, A: 255}), true)
	if v := Vista(rojo, 40); v.Rect.Dx() != 20 || v.Rect.Dy() != 10 || v.NRGBAAt(3, 3) != (color.NRGBA{R: 255, A: 255}) {
		t.Errorf("uno chico no se agranda: %v, %v", v.Rect, v.NRGBAAt(3, 3))
	}
}

func TestLoSeleccionadoComoImagen(t *testing.T) {
	img, coge := deUnColor(40, 30, color.NRGBA{R: 200, G: 100, B: 50, A: 255}), image.NewAlpha(image.Rect(0, 0, 40, 30))
	if Recortada(img, coge) != nil {
		t.Error("sin nada cogido no hay imagen")
	}
	for y := 5; y < 15; y++ {
		for x := 10; x < 30; x++ {
			coge.SetAlpha(x, y, color.Alpha{A: 128})
		}
	}
	// Donde no hay nada pintado no hay forma que sacar.
	for x := range 12 {
		for y := range 30 {
			img.SetNRGBA(x, y, color.NRGBA{})
		}
	}
	r := Recortada(img, coge)
	if r == nil || r.Rect != image.Rect(0, 0, 18, 10) || r.NRGBAAt(0, 0) != (color.NRGBA{R: 200, G: 100, B: 50, A: 128}) {
		t.Fatalf("%+v", r)
	}
	if p, err := NuevoDeImagen(r, true); err != nil || p.Punta.Dibujos[0].Ancho != 18 || p.Punta.Dibujos[0].Alto != 10 || !p.Punta.Dibujos[0].Color {
		t.Errorf("%+v, %v", p, err)
	}
}

func TestUnNombreConLoQueSea(t *testing.T) {
	for de, a := range map[string]string{"  a\tb\n": "a b", "\x00": "", strings.Repeat("ñ", 90): strings.Repeat("ñ", model.MaxNombre)} {
		if s := recortado(de); s != a {
			t.Errorf("%q queda %q", de, s)
		}
	}
}
