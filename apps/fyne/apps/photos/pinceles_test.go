// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/puntas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// Lo mismo que `editor-pinceles.test.tsx`, y en el mismo orden. Cada una, VISTA EN ROJO (2026-12-29)
// quitando lo que vigila.

func azulejo() puntas.Propio {
	return puntas.Propio{ID: "azul", Pincel: puntas.Pincel{
		Nombre: "Azulejo", Radio: 0.05, Dureza: 0.25, Mezcla: "multiplicar",
		Punta: model.Punta{Params: map[string]float64{"separa": 0.5, "flujo": 0.3}, Otras: []model.Punta{{Params: map[string]float64{"escala": 0.5}}}},
	}}
}

func miga() puntas.Propio {
	return puntas.Propio{ID: "goma", Pincel: puntas.Pincel{Nombre: "Miga", Radio: 0.02, Dureza: 1, Con: herramientaBorrar}}
}

func mios() puntas.Biblioteca {
	return puntas.Biblioteca{
		{ID: "c1", Nombre: "Tinta", Creada: 1, Pinceles: []puntas.Propio{azulejo(), miga()}},
		{ID: "c2", Nombre: "Agua", Creada: 2, Pinceles: []puntas.Propio{}},
	}
}

// conPinceles es el editor pintando, con esa biblioteca guardada.
type conPinceles struct {
	*seleccionando
	ruta string
}

func aHacersePinceles(t *testing.T, b puntas.Biblioteca) *conPinceles {
	t.Helper()
	x := &conPinceles{aPintar(t, 'v'), filepath.Join(t.TempDir(), "u1.json")}
	x.poner(b)
	x.a.RutaPinceles = func() (string, error) { return x.ruta, nil }
	x.a.runaEditor('b')
	x.e.taller.ajustar(func() { x.e.taller.pliegue[deHerramienta+"editor.brushes"] = true })
	x.calma()
	x.a.pintarEditor() // aquí se leen a la vez que se pinta
	return x
}

func (x *conPinceles) poner(b puntas.Biblioteca) {
	x.t.Helper()
	datos, err := json.Marshal(b)
	if err == nil {
		err = os.WriteFile(x.ruta, datos, 0o600)
	}
	if err != nil {
		x.t.Fatal(err)
	}
}

// calma espera a lo que se hace aparte.
func (x *conPinceles) calma() {
	x.t.Helper()
	esperar(x.t, "sigue haciendo cosas", func() bool { return len(x.e.taller.sel.cola) == 0 })
}

func (x *conPinceles) guardados() puntas.Biblioteca {
	x.t.Helper()
	b, err := leerBiblioteca(x.ruta)
	if err != nil {
		x.t.Fatal(err)
	}
	return b
}

// quiereClases dice qué clases hay y qué pinceles lleva cada una.
func (x *conPinceles) quiereClases(quiero ...[]string) {
	x.t.Helper()
	guardados := x.guardados()
	hay := make([][]string, 0, len(guardados))
	for _, c := range guardados {
		clase := []string{c.Nombre}
		for _, p := range c.Pinceles {
			clase = append(clase, p.Nombre)
		}
		hay = append(hay, clase)
	}
	if !reflect.DeepEqual(hay, quiero) {
		x.t.Fatalf("hay %q, y no %q", hay, quiero)
	}
}

// todo es lo que hay a la vista: el diálogo de encima, si lo hay, o el editor.
func (x *conPinceles) todo() fyne.CanvasObject {
	if d := x.e.taller.pintura.editando; d != nil {
		return d.d
	}
	if d := x.e.taller.tamanyos; d != nil {
		return d.d
	}
	if d := x.e.taller.figuras.midiendo; d != nil {
		return d.d
	}
	return x.e.capa
}

func enEse[W fyne.CanvasObject](x *conPinceles, que string, vale func(W) bool) (w W) {
	x.t.Helper()
	hay := false
	recorrer(x.todo(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if y, es := o.(W); es && !hay && vale(y) {
			w, hay = y, true
		}
	})
	if !hay {
		x.t.Fatalf("no hay %T %q", w, que)
	}
	return w
}

func (x *conPinceles) selector(rotulo string) *ui.Selector {
	x.t.Helper()
	return enEse(x, rotulo, func(s *ui.Selector) bool { return s.Rotulo == x.a.v.Traduce(rotulo) })
}

func (x *conPinceles) elegir(rotulo, opcion string) {
	x.t.Helper()
	s := x.selector(rotulo)
	i := slices.IndexFunc(s.Opciones, func(o string) bool { return o == opcion || o == x.a.v.Traduce(opcion) })
	if i < 0 {
		x.t.Fatalf("%q no tiene %q: %v", rotulo, opcion, s.Opciones)
	}
	s.AlElegir(i)
	x.calma()
}

func (x *conPinceles) mover(rotulo string, a float64) {
	x.t.Helper()
	x.deslizador(rotulo).AlCambiar(a)
	x.calma()
}

func (x *conPinceles) deslizador(rotulo string) *ui.Deslizador {
	x.t.Helper()
	return enEse(x, rotulo, func(s *ui.Deslizador) bool { return s.Rotulo == x.a.v.Traduce(rotulo) })
}

// pulsar pulsa el mando de ese nombre, traducido o no.
func (x *conPinceles) pulsar(nombre string) {
	x.t.Helper()
	m := mandoCon(x.todo(), nombre)
	if m == nil {
		m = mandoCon(x.todo(), x.a.v.Traduce(nombre))
	}
	if m == nil {
		x.t.Fatalf("no hay mando %q", nombre)
	}
	m.Tapped(&fyne.PointEvent{})
	x.calma()
}

func (x *conPinceles) hayMando(clave string) bool {
	return mandoCon(x.todo(), x.a.v.Traduce(clave)) != nil
}

// menu abre el de ese nombre y elige eso.
func (x *conPinceles) menu(nombre, opcion string) {
	x.t.Helper()
	x.pulsar(nombre)
	pulsarEnElMenu(x.t, x.a, x.w, opcion)
	x.calma()
}

func (x *conPinceles) mas(nombre string) string {
	return x.a.v.Traduce("editor.selMore", i18n.Vars{"name": nombre})
}

// responder contesta a la pregunta que se acaba de hacer.
func (x *conPinceles) responder(texto string) {
	x.t.Helper()
	encima := x.w.Canvas().Overlays().Top()
	var campo *ui.Entrada
	recorrer(encima, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if e, es := o.(*ui.Entrada); es {
			campo = e
		}
	})
	if campo == nil {
		x.t.Fatal("no se pregunta nada")
	}
	campo.PonerTexto(texto)
	mandoCon(encima, x.a.v.Traduce("ui.save")).Tapped(&fyne.PointEvent{})
	x.calma()
}

// muestras son los nombres de los pinceles que se enseñan.
func (x *conPinceles) muestras() (nombres []string) {
	recorrer(x.e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if b, es := o.(*BotonEditor); es && b.Dibujo != nil && b.AltoDibujo == altoDeMuestra {
			nombres = append(nombres, b.Rotulo)
		}
	})
	return nombres
}

func (x *conPinceles) quiereMuestras(nombres ...string) {
	x.t.Helper()
	if hay := x.muestras(); !slices.Equal(hay, nombres) {
		x.t.Errorf("se enseñan %q, y no %q", hay, nombres)
	}
}

func (x *conPinceles) quiereToast(clave string, vars ...i18n.Vars) {
	x.t.Helper()
	if quiero := x.a.v.Traduce(clave, vars...); !slices.Contains(titulos(x.a), quiero) {
		x.t.Errorf("dice %q, y no %q", titulos(x.a), quiero)
	}
}

// raya pinta una y dice con qué se ha pintado.
func (x *conPinceles) raya() (model.Trazo, model.Punta) {
	x.t.Helper()
	x.trazar(40, 30, 80, 30)
	p := x.solo(model.PasoPintura)
	z := p.Trazos[len(p.Trazos)-1]
	if z.Punta == 0 {
		return z, model.Punta{}
	}
	return z, p.Puntas[z.Punta-1]
}

func (x *conPinceles) quierePunta(p, quiero model.Punta) {
	x.t.Helper()
	hay, _ := json.Marshal(p)
	si, _ := json.Marshal(quiero)
	if !bytes.Equal(hay, si) {
		x.t.Fatalf("la punta es %s, y no %s", hay, si)
	}
}

func TestLosPropiosEstanConLosDeSerie(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.elegir("editor.brushGroup", "Tinta")
	x.quiereMuestras("Azulejo", "Miga")
	x.pulsar("Azulejo")
	z, p := x.raya()
	if z.Radio != 0.05 || z.Dureza != 0.25 {
		t.Errorf("el trazo es %+v", z)
	}
	x.quierePunta(p, azulejo().Punta)
	if m := z.Mezcla; m != "multiplicar" {
		t.Errorf("se funde como %q", m)
	}
	if s := x.selector("editor.brushGroup"); s.Opciones[s.Elegida] != "Tinta" {
		t.Errorf("se mira %q", s.Opciones[s.Elegida])
	}
	x.elegir("editor.brushGroup", "Agua")
	if !x.lee("editor.brushEmpty") {
		t.Error("no dice que está vacía")
	}
}

func TestElDeOtraHerramientaSeLaPone(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.elegir("editor.brushGroup", "Tinta")
	x.pulsar("Miga")
	if x.e.taller.puesta != herramientaBorrar {
		t.Errorf("queda %q", x.e.taller.puesta)
	}
	if b := enEse(x, "Miga", func(b *BotonEditor) bool { return b.Rotulo == "Miga" }); !b.Elegido {
		t.Error("no se ve puesto")
	}
}

func TestBuscarPinceles(t *testing.T) {
	x := aHacersePinceles(t, mios())
	buscar := func(texto string, nombres ...string) {
		t.Helper()
		enEse(x, "buscar", func(e *ui.Entrada) bool { return e.Rotulo == x.a.v.Traduce("editor.brushSearch") }).PonerTexto(texto)
		x.quiereMuestras(nombres...)
	}
	buscar("aereo")
	if !x.lee("editor.brushNone") {
		t.Error("no dice que no hay ninguno")
	}
	buscar("AERÓGRAFO", x.a.v.Traduce("editor.tipAirbrush"))
	buscar("tinta azul", "Azulejo") // también por la clase
}

func TestDeUnoDeSerieSaleOtro(t *testing.T) {
	x := aHacersePinceles(t, nil)
	x.elegir("editor.brushGroup", "editor.tipBasic")
	x.pulsar("editor.tipAirbrush")
	x.pulsar("editor.brushEdit")
	if x.hayMando("editor.save") {
		t.Error("uno de serie se puede guardar encima")
	}
	x.mover("editor.hardness", 0.7)
	x.mover("editor.tipSpacing", 0.4)
	x.pulsar("editor.brushSaveAs")
	x.responder("Niebla")
	mis := x.a.v.Traduce("editor.brushMine")
	x.quiereClases([]string{mis, "Niebla"})
	if p := x.guardados()[0].Pinceles[0]; p.Radio != 0.05 || p.Dureza != 0.7 || !reflect.DeepEqual(p.Punta.Params, map[string]float64{"flujo": 0.12, "separa": 0.4}) {
		t.Errorf("queda %+v", p)
	}
	// Y es el que queda puesto. El siguiente va a la misma clase, detrás de él.
	if titulo := x.e.taller.pintura.editando.d.Titulo; titulo != x.a.v.Traduce("editor.brushEdit")+": Niebla" {
		t.Errorf("el diálogo dice %q", titulo)
	}
	x.quiereMuestras("Niebla")
	x.pulsar("editor.brushSaveAs")
	x.responder("Bruma")
	x.quiereClases([]string{mis, "Niebla", "Bruma"})
}

func TestUnoPropioSeGuardaEnSuSitio(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.elegir("editor.brushGroup", "Tinta")
	x.pulsar("Azulejo")
	x.pulsar("editor.brushEdit")
	x.mover("editor.angle", 45)
	x.pulsar("editor.brushRestore")
	if v := x.deslizador("editor.angle").Valor; v != 0 {
		t.Errorf("restablecido, el giro es %v", v)
	}
	esperar(t, "no pinta su muestra", func() bool { return len(x.muestrasDe("azul")) > 0 })
	antes := x.muestrasDe("azul")
	x.mover("editor.angle", 30)
	x.elegir("editor.blend", "editor.blendNormal")
	x.elegir("editor.tipTool", "editor.toolBrush")
	x.pulsar("editor.save")
	quiero := azulejo()
	quiero.Mezcla, quiero.Con, quiero.Punta.Params["angulo"] = "", herramientaPincel, 30
	if p := x.guardados()[0].Pinceles[0]; !reflect.DeepEqual(p, quiero) {
		t.Errorf("queda %+v, y no %+v", p, quiero)
	}
	x.quiereToast("editor.brushSaved")
	esperar(t, "la muestra es la de antes", func() bool {
		ahora := x.muestrasDe("azul")
		return len(ahora) > 0 && !slices.ContainsFunc(ahora, func(m *image.NRGBA) bool { return slices.Contains(antes, m) })
	})
}

// muestrasDe son las que hay de ese pincel, una por color.
func (x *conPinceles) muestrasDe(id string) (suyas []*image.NRGBA) {
	for clave, m := range x.e.taller.pintura.muestras {
		if strings.HasPrefix(clave, id+" ") && m != nil {
			suyas = append(suyas, m)
		}
	}
	return suyas
}

func TestCadaMandoCambiaSuPunta(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.elegir("editor.brushGroup", "Tinta")
	x.pulsar("Azulejo")
	x.pulsar("editor.brushEdit")
	// La de dentro que hay, y otra.
	dentro := func(n int) string { return x.a.v.Traduce("editor.tipInner", i18n.Vars{"n": n}) }
	x.elegir("editor.tipPart", dentro(1))
	if v := x.deslizador("editor.hardness").Valor; v != 0.25 {
		t.Errorf("la dureza de una de dentro es %v, y no la del pincel", v)
	}
	x.mover("editor.scale", 2)
	x.pulsar("editor.tipAdd")
	if s := x.selector("editor.tipPart"); s.Opciones[s.Elegida] != dentro(2) {
		t.Errorf("se toca %q", s.Opciones[s.Elegida])
	}
	x.pulsar("editor.tipBehind")
	x.elegir("editor.blend", "editor.blendScreen")
	x.pestana(1)
	x.elegir("editor.angle", "editor.byDirection")
	x.mover("editor.amount", 0.5)
	x.pestana(2)
	x.pulsar("editor.tipShapeAdd")
	x.pulsar("editor.tipLeaves")
	x.elegir("editor.texture", "editor.tipCanvas")
	// Y la principal, que sigue como estaba salvo lo suyo.
	x.elegir("editor.tipPart", "editor.tipMain")
	x.pestana(0)
	x.pulsar("editor.wetEdges")
	x.e.taller.pintura.editando.d.Descartar()
	if x.e.taller.pintura.editando != nil {
		t.Fatal("sigue abierto")
	}
	for id := range x.e.taller.vivos {
		if strings.HasPrefix(id, deCapa+dePunta) {
			t.Errorf("queda el mando %q", id)
		}
	}
	_, p := x.raya()
	x.quierePunta(p, model.Punta{
		Params: map[string]float64{"separa": 0.5, "flujo": 0.3, "mojado": 1},
		Otras: []model.Punta{
			{Params: map[string]float64{"escala": 2}},
			{
				Params:  map[string]float64{"escala": 0.5, "detras": 1, "separa": 0.2, "texmodo": 2},
				Varia:   []model.Variacion{{Que: "angulo", Con: "direccion", Cuanto: 0.5}},
				Dibujos: []model.Dibujo{{Serie: "hoja"}}, Textura: &model.Dibujo{Serie: "lienzo"}, Mezcla: "trama",
			},
		},
	})
}

func (x *conPinceles) pestana(i int) {
	x.t.Helper()
	enEse(x, "pestañas", func(*ui.Pestanas) bool { return true }).Elegir(i)
	x.calma()
}

func TestSeQuitaLoQueSeLePone(t *testing.T) {
	lleno := azulejo()
	lleno.Punta = model.Punta{
		Dibujos: []model.Dibujo{{Serie: "hoja"}, {Serie: "tiza"}},
		Varia:   []model.Variacion{{Que: "dibujo", Con: "azar", Cuanto: 1}},
		Textura: &model.Dibujo{Serie: "lienzo"},
		Otras:   []model.Punta{{Params: map[string]float64{"escala": 0.5}}},
	}
	b := mios()
	b[0].Pinceles = []puntas.Propio{lleno}
	x := aHacersePinceles(t, b)
	x.elegir("editor.brushGroup", "Tinta")
	x.pulsar("Azulejo")
	x.pulsar("editor.brushEdit")
	x.elegir("editor.tipPart", x.a.v.Traduce("editor.tipInner", i18n.Vars{"n": 1}))
	x.pulsar("editor.tipRemove")
	x.pestana(2)
	x.elegir("editor.tipWhichShape", "editor.stabNone")
	x.pulsar(x.a.v.Traduce("editor.removeNamed", i18n.Vars{"name": x.a.v.Traduce("editor.tipLeaves")}))
	recorrer(x.todo(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if s, es := o.(*ui.Selector); es && s.Rotulo == x.a.v.Traduce("editor.tipWhichShape") {
			t.Error("con una sola se puede elegir cuál")
		}
	})
	x.elegir("editor.texture", "editor.stabNone")
	x.e.taller.pintura.editando.d.Descartar()
	_, p := x.raya()
	x.quierePunta(p, model.Punta{Dibujos: []model.Dibujo{{Serie: "tiza"}}})
}

// unaImagen deja en un fichero de ese nombre un cuadro de color sobre blanco, y lo elige.
func (x *conPinceles) unaImagen(nombre string, datos []byte) {
	x.t.Helper()
	if datos == nil {
		m := lisa(40, 40, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		for i := range 100 {
			m.SetNRGBA(10+i%10, 20+i/10, color.NRGBA{R: 200, A: 255})
		}
		datos = pngDe(m)
	}
	ruta := filepath.Join(x.t.TempDir(), nombre)
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		x.t.Fatal(err)
	}
	x.a.ElegirDelEditor = func() ([]string, error) { return []string{ruta}, nil }
}

func TestUnPincelDeUnaImagen(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.elegir("editor.brushGroup", "Agua")
	x.unaImagen("Encina.png", nil)
	x.menu("editor.brushCreate", "editor.tipOfImageColor")
	esperar(t, "no sale el pincel", func() bool { return x.e.taller.pintura.editando != nil })
	x.quiereClases([]string{"Tinta", "Azulejo", "Miga"}, []string{"Agua", "Encina"})
	if d := x.guardados()[1].Pinceles[0].Punta.Dibujos; len(d) != 1 || !d[0].Color {
		t.Fatalf("su forma es %+v", d)
	}
	if titulo := x.e.taller.pintura.editando.d.Titulo; titulo != x.a.v.Traduce("editor.brushEdit")+": Encina" {
		t.Errorf("el diálogo dice %q", titulo)
	}
	// Al que está puesto se le da otra, o un papel.
	puesta := func() model.Punta { return x.e.taller.pincelDeAhora().Punta }
	x.pestana(2)
	x.pulsar("editor.tipShapeAdd")
	x.menu("editor.image", "editor.tipOfImage")
	esperar(t, "no se le mete la forma", func() bool { return len(puesta().Dibujos) == 2 })
	if puesta().Dibujos[1].Color {
		t.Error("lleva colores y no se han pedido")
	}
	enEse(x, "papel", func(b *ui.Boton) bool { return b.Texto == x.a.v.Traduce("editor.tipOfImage") }).Tapped(&fyne.PointEvent{})
	esperar(t, "no se le mete el papel", func() bool { return puesta().Textura != nil })
}

func TestDeUnaImagenDeLaQueNoSaleNada(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.unaImagen("rota.png", []byte("no es una imagen"))
	x.menu("editor.brushCreate", "editor.tipOfImage")
	esperar(t, "no lo dice", func() bool { return slices.Contains(titulos(x.a), x.a.v.Traduce("editor.tipFailed")) })
	x.quiereClases([]string{"Tinta", "Azulejo", "Miga"}, []string{"Agua"})
	// Editando, lo que no cabe se dice y no cambia nada.
	x.pulsar("editor.brushEdit")
	antes := x.e.taller.pincelDeAhora()
	x.e.taller.pintura.editando.conImagen(func(q model.Punta, cual int) (model.Punta, error) {
		return puntas.ConForma(q, cual, image.NewNRGBA(image.Rectangle{}), false)
	})
	x.quiereToast("editor.tipFull")
	if p := x.e.taller.pincelDeAhora(); !reflect.DeepEqual(p, antes) {
		t.Errorf("cambia a %+v", p)
	}
}

func TestUnPincelDeLoSeleccionado(t *testing.T) {
	x := aHacersePinceles(t, mios())
	conCuadro(x.a)
	x.pulsar("editor.brushCreate")
	enElMenuEstaInerte(x, "editor.tipOfSelection", true)
	x.w.Canvas().Overlays().Remove(x.w.Canvas().Overlays().Top())
	x.atajo(&fyne.ShortcutSelectAll{})
	x.calma()
	x.menu("editor.brushCreate", "editor.tipOfSelection")
	esperar(t, "no sale", func() bool { return x.e.taller.pintura.editando != nil })
	// La clase que se mira es de serie: va a la primera que tenga.
	x.quiereClases([]string{"Tinta", "Azulejo", "Miga", x.a.v.Traduce("editor.tabSelection")}, []string{"Agua"})
}

func enElMenuEstaInerte(x *conPinceles, clave string, quiero bool) {
	x.t.Helper()
	hay := false
	recorrer(x.w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if m, es := o.(*ui.ElementoMenu); es && m.Texto == x.a.v.Traduce(clave) {
			if hay = true; m.Inerte != quiero {
				x.t.Errorf("%q: ¿no se puede pulsar? %v", clave, m.Inerte)
			}
		}
	})
	if !hay {
		x.t.Errorf("el menú no tiene %q", clave)
	}
}

func TestImportarPinceles(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.unaImagen("Hojas de otoño.abr", []byte(`{"version":1,"pinceles":[{"radio":0.1,"dureza":1,"punta":{"params":{"cuadrada":1}}}]}`))
	basicos := x.a.v.Traduce("editor.tipBasic")
	x.menu(x.mas(basicos), "editor.brushImport")
	esperar(t, "no se importan", func() bool { return len(x.a.pinceles) == 3 })
	x.quiereClases([]string{"Tinta", "Azulejo", "Miga"}, []string{"Agua"}, []string{"Hojas de otoño", x.a.v.Traduce("editor.paintBrush") + " 1"})
	if s := x.selector("editor.brushGroup"); s.Opciones[s.Elegida] != "Hojas de otoño" {
		t.Errorf("se mira %q", s.Opciones[s.Elegida])
	}
	x.quiereToast("editor.brushImported", i18n.Vars{"count": 1})
	x.unaImagen("otra.abr", []byte(`{"version":1,"pinceles":[]}`))
	x.menu(x.mas("Hojas de otoño"), "editor.brushImport")
	esperar(t, "no lo dice", func() bool { return slices.Contains(titulos(x.a), x.a.v.Traduce("editor.brushBad")) })
	if n := len(x.guardados()); n != 3 {
		t.Errorf("quedan %d clases", n)
	}
	// Lo que se exporta se vuelve a importar.
	escrito, antes := make(chan []byte, 1), escribirComo
	t.Cleanup(func() { escribirComo = antes })
	escribirComo = func(_, _ string, datos []byte, _ ...string) (string, error) { escrito <- datos; return "", nil }
	x.elegir("editor.brushGroup", "Tinta")
	x.menu(x.mas("Tinta"), "editor.brushExport")
	x.unaImagen("Tinta.json", <-escrito)
	x.menu(x.mas("Tinta"), "editor.brushImport")
	esperar(t, "no se importa lo exportado", func() bool { return len(x.a.pinceles) == 4 })
	if c := x.guardados()[3]; c.Nombre != "Tinta 2" || c.Pinceles[0].ID == "azul" || !reflect.DeepEqual(c.Pinceles[0].Pincel, azulejo().Pincel) {
		t.Errorf("vuelve %+v", c)
	}
}

func TestLasClasesDePinceles(t *testing.T) {
	x := aHacersePinceles(t, mios())
	clases := func(quiero ...string) {
		t.Helper()
		b := x.guardados()
		hay := make([]string, len(b))
		for i, c := range b {
			hay[i] = c.Nombre
		}
		if !slices.Equal(hay, quiero) {
			t.Fatalf("hay %q, y no %q", hay, quiero)
		}
	}
	x.elegir("editor.brushGroup", "Tinta")
	x.menu(x.mas("Tinta"), "editor.layerRename")
	x.responder("Tintas")
	x.menu(x.mas("Tintas"), "editor.layerDuplicate")
	clases("Tintas", "Tintas 2", "Agua")
	if p := x.guardados()[1].Pinceles; p[0].ID == "azul" || p[1].ID == "goma" {
		t.Error("la copia lleva los mismos")
	}
	x.menu(x.mas("Tintas 2"), "editor.brushSortName")
	clases("Agua", "Tintas", "Tintas 2")
	x.menu(x.mas("Tintas 2"), "editor.layerDelete")
	clases("Agua", "Tintas")
	deshacerUltimo(t, x.a)
	x.calma()
	clases("Agua", "Tintas", "Tintas 2")
	basicos := x.a.v.Traduce("editor.tipBasic")
	x.elegir("editor.brushGroup", basicos)
	x.menu(x.mas(basicos), "editor.brushGroupNew")
	x.responder("Humo")
	clases("Agua", "Tintas", "Tintas 2", "Humo")
	// Las de serie no se tocan: se duplican, y la copia es de quien la hace.
	x.elegir("editor.brushGroup", basicos)
	x.pulsar(x.mas(basicos))
	enElMenuEstaInerte(x, "editor.layerDelete", true)
	enElMenuEstaInerte(x, "editor.layerRename", true)
	pulsarEnElMenu(t, x.a, x.w, "editor.layerDuplicate")
	x.calma()
	if b := x.guardados(); b[len(b)-1].Pinceles[0].Nombre != x.a.v.Traduce("editor.tipRound") {
		t.Errorf("la copia lleva %+v", b[len(b)-1].Pinceles[0])
	}
}

func TestElPincelPuesto(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.elegir("editor.brushGroup", "Tinta")
	x.pulsar("Azulejo")
	x.menu(x.mas("Azulejo"), "editor.layerRename")
	x.responder("Añil")
	x.menu(x.mas("Añil"), "editor.layerDuplicate")
	x.quiereClases([]string{"Tinta", "Añil", "Añil", "Miga"}, []string{"Agua"})
	// «Agua» está dos veces en el menú: la primera es para mover, y la segunda para copiar.
	aAgua := func(cual int) {
		t.Helper()
		x.pulsar(x.mas("Añil"))
		var destinos []*ui.ElementoMenu
		recorrer(x.w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if m, es := o.(*ui.ElementoMenu); es && m.Texto == "Agua" {
				destinos = append(destinos, m)
			}
		})
		if len(destinos) != 2 {
			t.Fatalf("hay %d destinos", len(destinos))
		}
		destinos[cual].Tapped(&fyne.PointEvent{})
		x.calma()
	}
	aAgua(1)
	x.quiereClases([]string{"Tinta", "Añil", "Añil", "Miga"}, []string{"Agua", "Añil"})
	aAgua(0)
	x.quiereClases([]string{"Tinta", "Añil", "Miga"}, []string{"Agua", "Añil", "Añil"})
	x.menu(x.mas("Añil"), "editor.layerDelete")
	x.quiereToast("editor.brushDeleted", i18n.Vars{"name": "Añil"})
	x.quiereClases([]string{"Tinta", "Añil", "Miga"}, []string{"Agua", "Añil"})
	deshacerUltimo(t, x.a)
	x.calma()
	x.quiereClases([]string{"Tinta", "Añil", "Miga"}, []string{"Agua", "Añil", "Añil"})
}

func muchosPinceles(n int) []puntas.Propio {
	muchos := make([]puntas.Propio, n)
	for i := range muchos {
		muchos[i] = miga()
		muchos[i].ID, muchos[i].Nombre = fmt.Sprint("g", i), fmt.Sprint("Miga ", i)
	}
	return muchos
}

func TestLoQueNoCabeEnLaBiblioteca(t *testing.T) {
	b := make(puntas.Biblioteca, puntas.MaxClases)
	for i := range b {
		b[i] = puntas.Clase{ID: fmt.Sprint("c", i), Nombre: fmt.Sprint("c", i), Pinceles: []puntas.Propio{}}
	}
	b[0].Pinceles = muchosPinceles(puntas.MaxPinceles)
	x := aHacersePinceles(t, b)
	x.menu("editor.brushCreate", "editor.tipRound")
	x.quiereToast("editor.brushNotKept")
	if x.e.taller.pintura.editando != nil {
		t.Error("se abre el editor con uno que no está")
	}
	x.unaImagen("a.json", []byte(`{"version":1,"pinceles":[{"radio":0.1,"dureza":1,"punta":{}}]}`))
	antes := len(titulos(x.a))
	x.menu(x.mas(x.a.v.Traduce("editor.tipBasic")), "editor.brushImport")
	esperar(t, "no dice nada", func() bool { return len(titulos(x.a)) > antes })
	if slices.Contains(titulos(x.a), x.a.v.Traduce("editor.brushImported", i18n.Vars{"count": 1})) {
		t.Error("dice que los ha importado")
	}
}

func TestSinDondeGuardarLosPinceles(t *testing.T) {
	x := aHacersePinceles(t, nil)
	x.a.RutaPinceles = nil
	x.menu("editor.brushCreate", "editor.tipSquare")
	x.quiereToast("editor.brushNotKept")
	x.quiereMuestras(x.a.v.Traduce("editor.tipSquare"))
}

// TestNoSeEscribeEncimaDeLoQueNoSeLee: si el fichero está y no se puede leer, sigue como estaba.
func TestNoSeEscribeEncimaDeLoQueNoSeLee(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "u1.json")
	if err := os.Symlink(ruta, ruta); err != nil { // un enlace a sí mismo: está, y no se lee
		t.Skip("aquí no se pueden hacer enlaces: ", err)
	}
	if _, err := guardarBiblioteca(ruta, func(b puntas.Biblioteca) puntas.Biblioteca { return b }); err == nil {
		t.Error("lo da por guardado")
	}
	if st, err := os.Lstat(ruta); err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Error("escribe encima")
	}
}

func TestDeUnaClaseGrandeSeEnsenanPocos(t *testing.T) {
	x := aHacersePinceles(t, puntas.Biblioteca{{ID: "c1", Nombre: "Tinta", Pinceles: muchosPinceles(130)}})
	x.elegir("editor.brushGroup", "Tinta")
	for _, n := range []int{60, 120, 130} {
		if hay := len(x.muestras()); hay != n {
			t.Fatalf("se enseñan %d, y no %d", hay, n)
		}
		if n < 130 {
			x.pulsar("notifications.loadMore")
		}
	}
	if x.hayMando("notifications.loadMore") {
		t.Error("ofrece más y no hay")
	}
	x.elegir("editor.brushGroup", "editor.tipBasic")
	x.elegir("editor.brushGroup", "Tinta")
	if hay := len(x.muestras()); hay != 60 {
		t.Errorf("al volver se enseñan %d", hay)
	}
}

// TestLaMuestraSeQuedaArriba: los mandos se desplazan por debajo de ella.
func TestLaMuestraSeQuedaArriba(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.w.Resize(fyne.NewSize(700, 420))
	x.pulsar("editor.brushEdit")
	d := x.e.taller.pintura.editando
	arriba := func() float32 { return d.cuerpo.Objects[1].Position().Y - d.d.Desplazador().Offset.Y }
	antes := arriba()
	if m := d.trazo.Size(); m.Height < altoDeTrazo || d.trazo.Position().Y+m.Height > d.cuerpo.Objects[0].Position().Y {
		t.Errorf("la muestra mide %v en %v, y los mandos van en %v", m, d.trazo.Position(), d.cuerpo.Objects[0].Position())
	}
	d.d.Desplazador().ScrollToBottom()
	if d.d.Desplazador().Offset.Y < 100 {
		t.Fatalf("el diálogo no se desplaza: %v", d.d.Desplazador().Offset.Y)
	}
	if v := arriba(); v > antes || v < -16 {
		t.Errorf("la muestra está en %v, y al principio en %v", v, antes)
	}
}

// TestCogerUnoDeSerieNoLoCambia: con sus mandos como están, se pinta con él tal cual.
func TestCogerUnoDeSerieNoLoCambia(t *testing.T) {
	for _, c := range catalogo().Pintar.Clases {
		for _, p := range c.Pinceles {
			op := pintando.DeEntrada()
			for k, v := range pintando.AlCoger(p.Punta) {
				op[k] = v
			}
			hay, _ := json.Marshal(pintando.ComoEsta(p.Punta, op))
			if quiero, _ := json.Marshal(p.Punta); !bytes.Equal(hay, quiero) {
				t.Errorf("%s pasa de %s a %s", p.ID, quiero, hay)
			}
		}
	}
}

// TestElBordeMojadoDelCatalogo es el que pinta uno que no lleva su curva.
func TestElBordeMojadoDelCatalogo(t *testing.T) {
	con := func(p model.Punta) *image.NRGBA {
		return render.Muestra(p, 0.06, 0.5, [3]float64{1, 1, 1}, 128, 36)
	}
	suelto := con(model.Punta{Params: map[string]float64{"mojado": 1}})
	if !bytes.Equal(suelto.Pix, con(model.Punta{Mojado: catalogo().Pintar.Punta.BordeMojado}).Pix) {
		t.Error("no es el mismo")
	}
	if bytes.Equal(suelto.Pix, con(model.Punta{}).Pix) {
		t.Error("el borde mojado no se nota")
	}
}
