// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// hojas visita lo que no es un contenedor, con su sitio en la pantalla. De la cabecera, lo
// que lleva dentro: ella va de borde a borde.
func hojas(o fyne.CanvasObject, en fyne.Position, ver func(fyne.CanvasObject, fyne.Position)) {
	if cab, ok := o.(*ui.CabeceraApp); ok {
		for _, h := range cab.Acciones {
			if h.Visible() {
				hojas(h, en.Add(h.Position()), ver)
			}
		}
		return
	}
	c, ok := o.(*fyne.Container)
	if !ok {
		ver(o, en)
		return
	}
	for _, h := range c.Objects {
		if h.Visible() {
			hojas(h, en.Add(h.Position()), ver)
		}
	}
}

// sinDesbordes comprueba que nada acaba más allá de `limite`. Un texto suelto se mide por
// lo que pinta y no por su caja: Fyne no lo recorta.
func sinDesbordes(t *testing.T, nombre string, o fyne.CanvasObject, limite float32) {
	t.Helper()
	hojas(o, o.Position(), func(h fyne.CanvasObject, p fyne.Position) {
		ancho, que := h.Size().Width, ""
		if x, es := h.(*canvas.Text); es {
			ancho, que = x.MinSize().Width, x.Text
		}
		if fin := p.X + ancho; fin > limite+0.5 {
			t.Errorf("%s: %T %q acaba en %v y el margen está en %v", nombre, h, que, fin, limite)
		}
	})
}

// TestLaTarjetaCompartidaDiceSuTitulo: «Compartido conmigo» lleva la portada cuadrada, el
// título del álbum y «N fotos · Compartido por …» recortado con «…» en su columna.
//
// ROJO DEDUCIDO con el layout de «Álbumes» sin textos: el título salía vacío y el pie,
// entero, se montaba en la tarjeta de al lado.
func TestLaTarjetaCompartidaDiceSuTitulo(t *testing.T) {
	v := vistaDePrueba(t, nil)
	const columna = 158
	c := TarjetaCompartida(v, api.AlbumCompartido{ID: "a", Title: "Verano", Count: 2}, porDe(v, ""), nil).(*fyne.Container)
	c.Resize(fyne.NewSize(columna, ui.AltoA(c, columna)))
	titulo, pie := c.Objects[1].(*canvas.Text), c.Objects[2].(*canvas.Text)
	if titulo.Text != "Verano" {
		t.Errorf("la tarjeta dice %q y el álbum se llama «Verano»", titulo.Text)
	}
	if !strings.HasSuffix(pie.Text, "…") || pie.MinSize().Width > columna+0.5 {
		t.Errorf("el pie es %q, de %v, en una columna de %v", pie.Text, pie.MinSize().Width, columna)
	}
	if s := c.Objects[0].Size(); s.Width != s.Height {
		t.Errorf("la portada mide %v y en la web es cuadrada", s)
	}
}

// TestLasPantallasDePhotosCabenEnUnTelefono: a 360 y con el dedo, ninguna fila pasa del
// margen de la derecha: se parte, como el `flex-wrap` de la web.
//
// ROJO DEDUCIDO con las cabeceras y los grupos en una sola fila: en «Más como estas» se
// salía «Guardar como álbum»; en el álbum compartido, quién lo compartía; y de tres
// repetidas, la tercera no se veía.
func TestLasPantallasDePhotosCabenEnUnTelefono(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	v := vistaDePrueba(t, nil)
	v.Ventana = 360
	fotos := fotosDePrueba(12)
	nada := func() {}
	for nombre, p := range map[string]*fyne.Container{
		"compartido": PantallaCompartido(v, CompartidoAbierto{
			Titulo: "Vacaciones de verano en la costa amalfitana con toda la familia",
			Fotos:  fotos, Por: porDe(v, ""), Editable: true, Duenya: "Alguien", AlVolver: nada, AlRenombrar: nada,
		}),
		"encontradas": PantallaEncontradas(v, Encontradas{Referencias: fotos[:3], Fotos: fotos, Varias: true, NotaCifradas: true}),
		"repetidas": PantallaRepetidas(v, Repetidas{
			Grupos: [][]api.Photo{fotos[:3]}, ExcluidaLoteIA: true, AlComparar: func([]api.Photo) {},
		}),
	} {
		p.Resize(fyne.NewSize(360, 4000))
		sinDesbordes(t, nombre, p.Objects[1], 344)
	}
}

// TestElPanelDelEditorConElDedo: a 360, las pestañas, los filtros, las proporciones, los
// fondos, los preajustes y el enlace a los ajustes miden 44 de alto, y las herramientas
// se parten en vez de salirse.
//
// ROJO DEDUCIDO con los botones del editor sin suelo táctil —22, 30, 34 y 38— y «Volver
// al original» 3 px metido en el margen del panel.
func TestElPanelDelEditorConElDedo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	v := vistaDePrueba(t, nil)
	v.Ventana = 360
	for _, pestana := range []pestana{pestanaDeAjustes, pestanaDeCapas, pestanaDeIA} {
		d := Editor{
			Foto: fotosDePrueba(1)[0], Receta: conCapasDePrueba(), Recortando: true, Pestana: pestana,
			IAResultado: &api.EdicionIA{Explicacion: "Más luz y menos contraste."},
		}
		p := panelEditor(v, d).(*fyne.Container)
		p.Resize(fyne.NewSize(360, ui.AltoA(p, 360)))
		for _, b := range p.Objects {
			sinDesbordes(t, "panel del editor", b, 360-RellenoPanel)
		}
		vistos := 0
		pestanas := encabezadoDelPanel(v, d)
		pestanas.Resize(fyne.NewSize(360, pestanas.MinSize().Height))
		hojas(container.NewWithoutLayout(pestanas, p), fyne.Position{}, func(h fyne.CanvasObject, _ fyne.Position) {
			switch h.(type) {
			case *BotonEditor, *filaArrastrable, *PestanaEditor, *Enlace:
				vistos++
				if alto := h.Size().Height; alto < ui.SueloTactilBarra {
					t.Errorf("con el dedo un %T mide %v de alto", h, alto)
				}
			}
		})
		if vistos < 5 {
			t.Errorf("la pestaña de IA=%v solo tiene %d mandos", pestana, vistos)
		}
	}
}

// TestSeleccionarElMesConElDedo: el botón mide 44, va al final de la línea del mes con
// recuento o sin él (`max-sm:ml-auto`), y la cabecera pegada solo crece lo que él.
//
// ROJO DEDUCIDO con el botón de 20 y, sin recuento, a 12 px del nombre del mes.
func TestSeleccionarElMesConElDedo(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	v := vistaDePrueba(t, nil)
	v.Ventana = 360
	for aproximadas, alto := range map[int]float32{0: 44, 4: 62} {
		g := GrupoMes{Titulo: "septiembre de 2026", Aproximadas: aproximadas, Fotos: fotosDePrueba(2)}
		cab := cabeceraMes(v, g, Galeria{EnSeleccion: true, Seleccion: map[string]bool{}})
		if got := ui.AltoA(cab, 328); got != alto {
			t.Errorf("con %d aproximadas la cabecera mide %v y son %v", aproximadas, got, alto)
		}
		cab.Resize(fyne.NewSize(328, alto))
		hojas(cab, fyne.Position{}, func(h fyne.CanvasObject, p fyne.Position) {
			b, es := h.(*BotonMes)
			if !es {
				return
			}
			if b.Size().Height < ui.SueloTactilBarra || p.Y < 0 || p.Y+b.Size().Height > alto {
				t.Errorf("con %d aproximadas el botón mide %v en y=%v, en una cabecera de %v", aproximadas, b.Size().Height, p.Y, alto)
			}
			if fin := p.X + b.Size().Width; fin < 327.5 || fin > 328.5 {
				t.Errorf("con %d aproximadas el botón acaba en %v y la fila en 328", aproximadas, fin)
			}
		})
	}
}

// TestElNombreDelVisorCompartidoNoPisaLosMandos: un nombre largo se recorta antes del
// contador, y el contador acaba antes que «Cerrar».
//
// ROJO DEDUCIDO con el nombre sin recortar: cruzaba el contador y el aspa.
func TestElNombreDelVisorCompartidoNoPisaLosMandos(t *testing.T) {
	v := vistaDePrueba(t, nil)
	v.Ventana = 360
	f := fotosDePrueba(1)[0]
	f.Name = "Excursión a la montaña con los compañeros del trabajo 2026-09-14.jpg"
	nada := func() {}
	c := VisorCompartido(v, f, "5 / 30", false, nada, nil, nil, nada, nil)
	c.Resize(fyne.NewSize(360, 700))
	var finNombre, contador, finContador, cerrar float32
	hojas(c, fyne.Position{}, func(h fyne.CanvasObject, p fyne.Position) {
		switch x := h.(type) {
		case *canvas.Text:
			if x.Text == "5 / 30" {
				contador, finContador = p.X, p.X+x.MinSize().Width
			} else if strings.HasPrefix(x.Text, "Excur") {
				finNombre = p.X + x.MinSize().Width
			}
		case *ui.BotonIcono:
			if x.Rotulo == v.Traduce("viewer.close") {
				cerrar = p.X
			}
		}
	})
	if finNombre == 0 || finNombre > contador+0.5 || finContador > cerrar+0.5 {
		t.Errorf("el nombre acaba en %v, el contador va de %v a %v y «Cerrar» empieza en %v", finNombre, contador, finContador, cerrar)
	}
}

// TestLoQueNoCargaSeDiceUnaVez: si falla la carga, el motivo va en el cuerpo con su
// «Reintentar»; la línea roja de arriba es de las acciones.
//
// ROJO DEDUCIDO con la línea roja también en la carga: el mismo motivo dos veces.
func TestLoQueNoCargaSeDiceUnaVez(t *testing.T) {
	const motivo = "El servicio no contesta."
	v := vistaDePrueba(t, nil)
	if !slices.Contains(textosDePantalla(PantallaRepetidas(v, Repetidas{Grupos: [][]api.Photo{fotosDePrueba(2)}, Error: motivo})), motivo) {
		t.Error("una acción que falla con las fotos a la vista no dice por qué")
	}
	v.Estado = Error
	for nombre, p := range map[string]fyne.CanvasObject{
		"álbumes":     PantallaAlbumes(v, Albumes{Error: motivo}),
		"álbum":       PantallaAlbum(v, AlbumAbierto{Error: motivo}),
		"papelera":    PantallaPapelera(v, Papelera{Error: motivo}),
		"repetidas":   PantallaRepetidas(v, Repetidas{Error: motivo}),
		"encontradas": PantallaEncontradas(v, Encontradas{Error: motivo}),
	} {
		if slices.Contains(textosDePantalla(p), motivo) {
			t.Errorf("%s: el motivo sale también encima del cuerpo", nombre)
		}
	}
}

// TestLosMandosDeLaPapeleraVanJuntos: en la cabecera, «Vaciar la papelera» —en peligro y
// sin rellenar— y el «…» con «Restaurar todo».
func TestLosMandosDeLaPapeleraVanJuntos(t *testing.T) {
	v := vistaDePrueba(t, nil)
	d := Papelera{Fotos: fotosDePrueba(2), AlRestaurarTodo: func() {}, AlVaciar: func() {}}
	cab := cabeceraDeLaVista(v, func(v Vista) { PantallaPapelera(v, d) })
	if len(cab.Acciones) != 2 {
		t.Fatalf("la papelera lleva %d mandos en la cabecera y son dos", len(cab.Acciones))
	}
	if b, ok := cab.Acciones[0].(*ui.Boton); !ok || b.Texto != v.Traduce("trash.empty") || !b.Destructivo {
		t.Errorf("el primero es %+v y es «Vaciar la papelera», en peligro", cab.Acciones[0])
	}
	if !slices.Contains(rotulosDelMenu(opcionesDePapelera(v, d)), v.Traduce("trash.restoreAll")) {
		t.Error("el «…» no lleva «Restaurar todo»")
	}
}
