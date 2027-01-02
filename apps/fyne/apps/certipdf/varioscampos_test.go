// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func pulsarSobre(h *Hoja, p *Pantalla, s SitioDeCampo, sumar bool) {
	q := centroDe(h, s)
	p.gestoSobreCampo(h, Gesto{Desde: q, Hasta: q}, true, sumar)
}

func ofrece(o fyne.CanvasObject, texto string) (hay bool) {
	todos(o, func(o fyne.CanvasObject) {
		x, ok := o.(*Accion)
		hay = hay || ok && x.Texto == texto
	})
	return hay
}

// Con Mayúsculas se suman y se quitan; juntos se mueven, se acomodan y se borran.
func TestElegirVariosCampos(t *testing.T) {
	p, w, caja, listo := conHerramientaDeCampos(t)
	h := p.hojas[0]
	uno, dos, tres := campoLeido(t, p, "nombre"), campoLeido(t, p, "nif"), campoLeido(t, p, "notas")
	pulsarSobre(h, p, uno.Sitios[0], false)
	if h.marco.asas != porEsquinas || len(h.marco.partes) != 0 {
		t.Error("uno solo se estira")
	}
	if menu := menuAlinear(t, p, w); !menu["Alinear arriba"].Inerte || menu["Centrar en la página a lo alto"].Inerte {
		t.Error("uno solo se centra en la página, y no se alinea con nadie")
	}
	w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
	h.marco.tomarFoco()
	pulsarSobre(h, p, dos.Sitios[0], true)
	pulsarSobre(h, p, tres.Sitios[0], true)
	q := centroDe(h, dos.Sitios[0])
	p.gestoSobreCampo(h, Gesto{Desde: q, Hasta: q}, false, true) // hasta soltar, nada
	pulsarSobre(h, p, dos.Sitios[0], true)
	if want := []campoElegido{{"nombre", 0}, {"notas", 0}}; !slices.Equal(p.campos, want) || h.marco.asas != sinTiradores || len(h.marco.partes) != 2 {
		t.Fatalf("elegidos %+v", p.campos)
	}
	// Se ve cuáles son: cada uno, con su recuadro.
	vistos := 0
	for _, o := range test.WidgetRenderer(h.marco).Objects() {
		for _, x := range []Campo{uno, tres} {
			r, z := RectEnSVG(h.pagina, x.Sitios[0].Rect), float64(h.zoom)
			en, mide := o.Position().Add(h.marco.Position()), o.Size()
			if casiIgual(float64(en.X)/z, r.X) && casiIgual(float64(en.Y)/z, r.Y) && casiIgual(float64(mide.Width)/z, r.Ancho) && casiIgual(float64(mide.Height)/z, r.Alto) {
				vistos++
			}
		}
	}
	if vistos != 2 {
		t.Errorf("se ven %d recuadros", vistos)
	}
	if h.marco.nombre != "Nombre y apellidos, notas" {
		t.Errorf("se anuncian como %q", h.marco.nombre)
	}
	if w.Canvas().Focused() != fyne.Focusable(h.marco) {
		t.Error("el teclado no está en ellos")
	}
	// Cogidos por uno van los dos lo mismo.
	desde := centroDe(h, uno.Sitios[0])
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 12, 7)}, true)
	esperarRed(t, listo)
	esperarRed(t, listo)
	for _, x := range []Campo{uno, tres} {
		r, q := x.Sitios[0].Rect, campoLeido(t, p, x.Nombre).Sitios[0].Rect
		if !casiIgual(q[0], r[0]+12) || !casiIgual(q[1], r[1]-7) || !casiIgual(q[2], r[2]+12) || !casiIgual(q[3], r[3]-7) {
			t.Errorf("%s queda en %v desde %v", x.Nombre, q, r)
		}
	}
	if caja.guardados.Load() != 1 || len(p.campos) != 2 {
		t.Errorf("se guarda %d veces y quedan elegidos %+v", caja.guardados.Load(), p.campos)
	}
	// Lo que hay entre ellos se elige con un clic, y uno de otra hoja empieza de nuevo.
	h = p.hojas[0]
	q = centroDe(h, dos.Sitios[0])
	h.marco.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(q[0]*h.zoom), float32(q[1]*h.zoom)).Subtract(h.marco.Position())})
	if !slices.Equal(p.campos, []campoElegido{{"nif", 0}}) {
		t.Errorf("el clic entre los dos elige %+v", p.campos)
	}
	otra := p.hojas[1]
	pulsarSobre(otra, p, campoLeido(t, p, "observ").Sitios[0], true)
	if !slices.Equal(p.campos, []campoElegido{{"observ", 0}}) || h.marco != nil || otra.marco == nil {
		t.Errorf("de otra hoja quedan %+v", p.campos)
	}
	// Vuelto a pulsar con Mayúsculas no queda ninguno.
	pulsarSobre(otra, p, campoLeido(t, p, "observ").Sitios[0], true)
	if len(p.campos) != 0 || otra.marco != nil {
		t.Errorf("quedan %+v", p.campos)
	}
}

func menuAlinear(t *testing.T, p *Pantalla, w fyne.Window) map[string]*ui.ElementoMenu {
	t.Helper()
	accionDe(t, p.hojas[0].marco.opciones, "Alinear").AlPulsar()
	out := map[string]*ui.ElementoMenu{}
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.ElementoMenu); ok {
			out[e.Texto] = e
		}
	})
	return out
}

func TestAlinearCampos(t *testing.T) {
	p, w, _, listo := conHerramientaDeCampos(t)
	uno, dos := campoLeido(t, p, "nombre"), campoLeido(t, p, "precio")
	p.elegirCampos([]campoElegido{{"nombre", 0}, {"precio", 0}})
	p.Trabajando = true
	menuAlinear(t, p, w)
	if w.Canvas().Overlays().Top() != nil {
		t.Error("se abre mientras se guarda")
	}
	p.Trabajando = false
	menu := menuAlinear(t, p, w)
	if m := deTipo[*ui.Menu](w.Canvas().Overlays().Top()); len(m) != 1 || m[0].Rotulo != "Alinear" {
		t.Error("el menú no dice de qué es")
	}
	if len(menu) != 13 || menu["Mismo ancho"].Inerte || !menu["Distribuir verticalmente"].Inerte {
		t.Fatalf("se ofrecen %d", len(menu))
	}
	rayas := 0
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if _, es := o.(*ui.SeparadorMenu); es {
			rayas++
		}
	})
	if rayas != 3 {
		t.Errorf("sus cuatro grupos se separan con %d rayas", rayas)
	}
	w.Canvas().Unfocus()
	menu["Alinear a la derecha"].Tapped(nil)
	esperarRed(t, listo)
	esperarRed(t, listo)
	esperarQue(t, listo, "recuperar el teclado tras el menú", func() bool {
		m := p.hojas[0].marco
		return m != nil && w.Canvas().Focused() == fyne.Focusable(m)
	})
	a, b := campoLeido(t, p, "nombre").Sitios[0].Rect, campoLeido(t, p, "precio").Sitios[0].Rect
	if a != uno.Sitios[0].Rect || !casiIgual(b[2], a[2]) || !casiIgual(b[2]-b[0], dos.Sitios[0].Rect[2]-dos.Sitios[0].Rect[0]) || b[1] != dos.Sitios[0].Rect[1] {
		t.Errorf("quedan en %v y %v", a, b)
	}
	p.elegirCampos([]campoElegido{{"nombre", 0}, {"precio", 0}, {"nif", 0}})
	if menuAlinear(t, p, w)["Distribuir verticalmente"].Inerte {
		t.Error("tres no se reparten")
	}
	p.elegirCampos([]campoElegido{{"nombre", 0}})
	if menu := menuAlinear(t, p, w); !menu["Alinear a la derecha"].Inerte || menu["Centrar en la página a lo alto"].Inerte {
		t.Error("uno solo no se centra en la página, o se deja alinear")
	}
}

// Los de un mismo campo se quitan de atrás adelante: si no, el segundo ya sería otro.
func TestQuitarVariosCampos(t *testing.T) {
	p, _, _, listo := conHerramientaDeCampos(t)
	sexo := campoLeido(t, p, "sexo")
	p.elegirCampos([]campoElegido{{"sexo", 0}, {"nif", 0}, {"sexo", 1}})
	accionDe(t, p.hojas[0].marco.opciones, "Eliminar").AlPulsar()
	esperarRed(t, listo)
	esperarRed(t, listo)
	if q := campoLeido(t, p, "sexo"); len(q.Sitios) != 1 || q.Sitios[0].Valor != sexo.Sitios[2].Valor {
		t.Errorf("quedan %+v", q.Sitios)
	}
	if slices.ContainsFunc(p.Contenido.Campos, func(x Campo) bool { return x.Nombre == "nif" }) || len(p.campos) != 0 {
		t.Errorf("sigue el otro, o quedan elegidos %+v", p.campos)
	}
}

// De varios se cambia lo que tienen en común, y solo lo que se toca.
func TestCambiarLoComunDeVariosCampos(t *testing.T) {
	p, _, _, listo := conHerramientaDeCampos(t)
	cuales := []campoElegido{{"nombre", 0}, {"nif", 0}, {"ya no está", 0}}
	a := &dialogoAbierto{p: p, talla: ui.DialogoSM, cuerpo: container.New(ui.Columna{})}
	d := nuevoDialogoCampo(a, cuales...)
	a.pintar = d.vista
	a.rehacer()
	if len(d.cuales) != 2 || tieneCampo(d, "Nombre") || tieneCampo(d, "Valor por defecto") {
		t.Error("el nombre y el valor son de uno")
	}
	antes := []Campo{campoLeido(t, p, "nombre"), campoLeido(t, p, "nif")}
	d.tamano.PonerTexto("7")
	cambio := loQueSeManda(t, d)
	if !reflect.DeepEqual(cambio, map[string]any{"tamano": 7.0}) {
		t.Fatalf("se manda %v", cambio)
	}
	a.enviar()
	esperarRed(t, listo)
	esperarRed(t, listo)
	for _, x := range antes {
		if q := campoLeido(t, p, x.Nombre); q.Sitios[0].Tamano != 7 || q.MaxLongitud != x.MaxLongitud || q.Valor != x.Valor {
			t.Errorf("queda %+v", q)
		}
	}
}

// La copia queda elegida, para llevarla a su sitio.
func TestDuplicarUnCampo(t *testing.T) {
	p, w, caja, listo := conHerramientaDeCampos(t)
	antes := campoLeido(t, p, "nif").Sitios[0].Rect
	p.elegirCampos([]campoElegido{{"nif", 0}, {"sexo", 1}, {"sexo", 0}})
	accionDe(t, p.hojas[0].marco.opciones, "Duplicar").AlPulsar()
	esperarRed(t, listo)
	esperarRed(t, listo)
	if want := []campoElegido{{"sexo", 3}, {"sexo", 4}, {"nif_2", 0}}; len(p.campos) != 3 || !slices.Contains(p.campos, want[0]) || !slices.Contains(p.campos, want[1]) || !slices.Contains(p.campos, want[2]) {
		t.Errorf("quedan elegidos %+v (%s)", p.campos, p.Error)
	}
	if r := campoLeido(t, p, "nif_2").Sitios[0].Rect; r != (Rect{antes[0] + 10, antes[1] - 10, antes[2] + 10, antes[3] - 10}) {
		t.Errorf("queda en %v", r)
	}
	esperarQue(t, listo, "tener el teclado tras duplicar", func() bool {
		m := p.hojas[0].marco
		return m != nil && w.Canvas().Focused() == fyne.Focusable(m)
	})
	// Lo que se cambie después no elige nada, y si no se puede guardar siguen los de antes.
	quedan, leido := slices.Clone(p.campos), p.Contenido
	p.cambiarCampos(quedan, map[string]any{"obligatorio": true}, nil)
	esperarQue(t, listo, "volver a leerlo", func() bool { return p.Contenido != leido })
	if !campoLeido(t, p, "nif_2").Obligatorio || !slices.Equal(p.campos, quedan) {
		t.Errorf("tras cambiarlos quedan %+v", p.campos)
	}
	p.elegirCampos([]campoElegido{{"nif_2", 0}})
	caja.falla = errors.New("sin sitio")
	accionDe(t, p.hojas[0].marco.opciones, "Duplicar").AlPulsar()
	esperarRed(t, listo)
	if p.duplicando || !slices.Equal(p.campos, []campoElegido{{"nif_2", 0}}) {
		t.Errorf("sin guardarse quedan %+v", p.campos)
	}
}

// El mismo caso que `campos.test.ts`.
func TestLosCamposQueNoEstaban(t *testing.T) {
	de := func(nombre string, xs ...float64) Campo {
		x := Campo{Nombre: nombre}
		for _, v := range xs {
			x.Sitios = append(x.Sitios, SitioDeCampo{Rect: Rect{v, 0, v + 9, 9}})
		}
		return x
	}
	antes := []Campo{de("a", 1), de("talla", 10, 20)}
	if q := losQueNoEstaban(antes, antes); len(q) != 0 {
		t.Errorf("sin cambios hay de más %+v", q)
	}
	// La copia puede ir en medio, o justo encima de la suya.
	q := losQueNoEstaban(antes, []Campo{de("a", 1), de("talla", 10, 15, 20, 10), de("a_2", 1)})
	if !slices.Equal(q, []campoElegido{{"talla", 1}, {"talla", 3}, {"a_2", 0}}) {
		t.Errorf("hay de más %+v", q)
	}
	// O en una página de antes.
	enLaOtra, enLasDos := de("a", 1), de("a", 1, 1)
	enLaOtra.Sitios[0].Pagina, enLasDos.Sitios[1].Pagina = 1, 1
	if q := losQueNoEstaban([]Campo{enLaOtra}, []Campo{enLasDos}); !slices.Equal(q, []campoElegido{{"a", 0}}) {
		t.Errorf("en otra página hay de más %+v", q)
	}
}

func TestRepetirCamposEnOtrasPaginas(t *testing.T) {
	p, _, _, listo := conHerramientaDeCampos(t)
	p.elegirCampos([]campoElegido{{"firma", 0}})
	if ofrece(p.hojas[0].marco.opciones, "Repetir en otras páginas") {
		t.Error("una firma es de un solo sitio")
	}
	total := p.Contenido.Total
	p.Contenido.Total = 1
	p.elegirCampos([]campoElegido{{"nif", 0}})
	if ofrece(p.hojas[0].marco.opciones, "Repetir en otras páginas") {
		t.Error("no hay otras páginas")
	}
	p.Contenido.Total = total
	p.elegirCampos([]campoElegido{{"nif", 0}, {"sexo", 0}, {"sexo", 2}})
	accionDe(t, p.hojas[0].marco.opciones, "Repetir en otras páginas").AlPulsar()
	p.dialogo.cerrar()
	a := &dialogoAbierto{p: p, talla: ui.DialogoSM, cuerpo: container.New(ui.Columna{})}
	d := nuevoDialogoRepetir(a, p.campos)
	a.pintar = d.vista
	a.rehacer()
	todas := []motor.CampoDuplicado{{Nombre: "nif", Sitios: []int{0}, Paginas: []int{0, 1}}, {Nombre: "sexo", Sitios: []int{0, 2}, Paginas: []int{0, 1}}}
	if q := d.datos(); !reflect.DeepEqual(q, todas) || a.botonAplicar.Inerte {
		t.Errorf("sin escribir nada van a %+v", q)
	}
	d.paginas.entrada.TypedRune('7')
	if !a.botonAplicar.Inerte {
		t.Error("la página 7 no existe")
	}
	d.paginas.entrada.PonerTexto("2")
	a.rehacer()
	a.enviar()
	esperarRed(t, listo)
	esperarRed(t, listo)
	if q := campoLeido(t, p, "nif"); len(q.Sitios) != 2 || q.Sitios[1].Pagina != 1 {
		t.Errorf("queda en %+v (%s)", q.Sitios, p.Error)
	}
	if q := campoLeido(t, p, "sexo"); len(q.Sitios) != 5 {
		t.Errorf("queda en %+v", q.Sitios)
	}
}

// Los objetos van cada uno a su sitio, en el orden en que se eligieron. No se igualan: una
// imagen con el tamaño de otra se deforma.
func TestAlinearImagenes(t *testing.T) {
	p, w, caja, listo := conHerramientaDeImagenes(t)
	antes := slices.Clone(p.puestas.de[0])
	p.elegirObjetos(&p.puestas, elegidos{pagina: 0, ids: []string{antes[2].ID, antes[0].ID}})
	menu := menuAlinear(t, p, w)
	if len(menu) != 10 || menu["Mismo ancho"] != nil || !menu["Distribuir verticalmente"].Inerte {
		t.Fatalf("se ofrecen %d", len(menu))
	}
	menu["Alinear a la derecha"].Tapped(nil)
	trasGuardar(t, p, caja, listo, 1)
	derecha := max(antes[0].Rect[2], antes[2].Rect[2])
	for i, o := range p.puestas.de[0] {
		r := antes[i].Rect
		if i != 1 {
			r[0], r[2] = derecha-(r[2]-r[0]), derecha
		}
		if !casiRect(o.Rect, r) {
			t.Errorf("la %d queda en %v; quería %v", i, o.Rect, r)
		}
	}
	if n := len(p.puestas.elegidas.ids); n != 2 {
		t.Errorf("quedan elegidas %d", n)
	}
	p.puestas.de[0][0].Fija = true
	p.elegirObjetos(&p.puestas, elegidos{pagina: 0, ids: []string{p.puestas.de[0][0].ID}})
	if ofrece(p.hojas[0].marco.opciones, "Alinear") {
		t.Error("una fija no se puede mover")
	}
}
