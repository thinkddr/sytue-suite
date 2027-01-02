// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// TestUnTrazoGuardaLosPuntosJustos: una recta con el pulso de quien la hace son dos puntos;
// una esquina, tres, y un lazo que no encierra nada no es una zona.
func TestUnTrazoGuardaLosPuntosJustos(t *testing.T) {
	recta, esquina := make([]punto, 0, 50), make([]punto, 0, 50)
	for i := range 50 {
		x := float64(i) / 100
		recta = append(recta, punto{x, 0.5 + 0.0005*float64(i%2)})
		esquina = append(esquina, punto{x, 0.2})
	}
	for i := range 50 {
		esquina = append(esquina, punto{0.49, 0.2 + float64(i)/100})
	}
	if tr := trazoDe(recta, 0.05, 0.5, false); len(tr.Puntos) != 4 || tr.Radio != 0.05 || tr.Borrar {
		t.Errorf("la recta queda en %+v", tr)
	}
	if tr := trazoDe(esquina, 0.05, 0.5, true); !slices.Equal(tr.Puntos, []float64{0, 0.2, 0.49, 0.2, 0.49, 0.69}) || !tr.Borrar {
		t.Errorf("la esquina queda en %+v", tr)
	}
	if _, hay := zonaDe(recta, finoDeZona); hay {
		t.Error("una recta no rodea nada")
	}
	if z, hay := zonaDe(figuraEntre(punto{0.1, 0.1}, punto{0.6, 0.9}, true), finoDeZona); !hay || !z.EsZona() || len(z.Puntos) > 96 {
		t.Errorf("la elipse queda en %+v", z)
	}
	if z, _ := zonaDe([]punto{{-300, 0}, {3, 0}, {0, 900}}, finoDeZona); slices.Min(z.Puntos) != -model.MaxAlcance || slices.Max(z.Puntos) != model.MaxAlcance+1 {
		t.Errorf("una zona no se sale de lo que admite la receta: %v", z.Puntos)
	}
}

// TestCorregirCopiaDeLoQueSeParece: con la mancha en la mitad verde, el origen también es
// verde, y ninguno se sale de la foto ni pisa la mancha.
func TestCorregirCopiaDeLoQueSeParece(t *testing.T) {
	foto := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	for y := range 100 {
		for x := range 200 {
			c := color.NRGBA{R: 40, G: 160, B: 60, A: 255}
			if x >= 100 {
				c = color.NRGBA{R: 200, G: 80, B: 40, A: 255}
			}
			foto.SetNRGBA(x, y, c)
		}
	}
	for _, tr := range []model.Trazo{
		{Radio: 0.03, Puntos: []float64{0.42, 0.5}},
		{Puntos: []float64{0.4, 0.45, 0.44, 0.45, 0.44, 0.55, 0.4, 0.55}},
	} {
		origenes := origenesPara(foto, tr)
		if len(origenes) == 0 {
			t.Fatal("no hay de dónde copiar")
		}
		for _, o := range origenes {
			if x, y := 0.42+o[0], 0.5+o[1]; x < 0 || y < 0 || x > 1 || y > 1 || math.Hypot(2*o[0], o[1]) < 0.06 {
				t.Errorf("el origen %v se sale o pisa la mancha", o)
			}
		}
		if x := 0.42 + origenes[0][0]; x > 0.49 {
			t.Errorf("copia de x=%v, que es la otra mitad", x)
		}
	}
}

// TestElCatalogoSeEntiende: cada capa que se ofrece vale tal como empieza, tiene su nombre y
// sus mandos mueven parámetros que existen y dentro de lo que admite.
func TestElCatalogoSeEntiende(t *testing.T) {
	c, v := catalogo(), vistaDePrueba(t, nil)
	rotulado := func(clave string) {
		if clave == "" || v.Traduce(clave) == clave {
			t.Errorf("falta el texto de %q", clave)
		}
	}
	// Cada mando tiene su texto, y sus dos puntas valen.
	mandos := func(de string, lista []mandoDeCapa, vale func(params map[string]float64) error) {
		for _, m := range lista {
			if m.Rotulo != "" {
				rotulado(m.Rotulo)
			}
			for _, o := range m.Opciones {
				rotulado(o)
			}
			puntas := m.Limites[:]
			switch m.Que {
			case mandoLista:
				puntas = []float64{float64(m.Desde), float64(m.Desde + len(m.Opciones) - 1)}
			case mandoInterruptor:
				puntas = []float64{0, 1}
			case mandoDeslizador:
			default:
				continue
			}
			for _, x := range puntas {
				if err := vale(map[string]float64{m.P: x}); err != nil {
					t.Errorf("%s: %v", de, err)
				}
			}
		}
	}
	for _, g := range c.Capas {
		rotulado(g.Rotulo)
		for _, tipo := range g.Tipos {
			rotulado(c.Rotulos[tipo])
			p := capaNueva(tipo)
			switch tipo {
			case model.PasoLUT:
				p.Tabla = tablaNeutra()
			case model.PasoTexto:
				p.Texto = "a"
			case model.PasoImagen:
				p.Foto = "a"
			}
			if err := p.Valida(); err != nil {
				t.Errorf("%s: %v", tipo, err)
			}
			mandos(tipo, c.Mandos[tipo], func(params map[string]float64) error {
				q := p
				if modo, otra := params["modo"]; otra && tipo == model.PasoProyeccion {
					return deformar.ConModo(q, modo).Valida() // cada una lleva lo suyo
				}
				for _, de := range deEsfera {
					if _, suyo := params[de]; suyo && tipo == model.PasoProyeccion {
						q = deformar.ConModo(q, model.ProyeccionEsfera)
					}
				}
				return conParams(q, params).Valida()
			})
		}
	}
	// Los efectos, sobre un texto, que es una capa con su contorno.
	texto := capaNueva(model.PasoTexto)
	texto.Texto = "a"
	for _, e := range c.EfectosDeCapa {
		rotulado(e.Rotulo)
		for n, forma := range e.Formas {
			p := texto.Clonar()
			nuevo := conParams(model.Paso{Params: e.Nuevo.Params}, nil).Params
			switch e.ID {
			case model.EfectoContorno:
				nuevo["relleno"] = float64(n)
			case model.EfectoRelieve:
				for _, luz := range c.Luces[:n] {
					maps.Copy(nuevo, luz)
				}
			}
			p.Efectos = []model.Efecto{{Tipo: e.ID, Params: nuevo, Mezcla: e.Nuevo.Mezcla}}
			mandos(fmt.Sprint(e.ID, n), forma, func(params map[string]float64) error {
				q := p.Clonar()
				maps.Copy(q.Efectos[0].Params, params)
				return q.Valida()
			})
		}
	}
	mandos("interior", []mandoDeCapa{c.Interior}, func(params map[string]float64) error { return conParams(texto, params).Valida() })
	enMascara := texto.Clonar()
	enMascara.Mascara = &model.Mascara{Tipo: model.MascaraLuces, Params: map[string]float64{"min": 0, "max": 1, "suavidad": 0.3}}
	mandos("afinar", c.Afinar, func(params map[string]float64) error { return conParamsDeMascara(enMascara, params).Valida() })
	for i, x := range c.Etiquetas {
		rotulado(x.Rotulo)
		if colorDeEtiqueta(i+1) == (color.NRGBA{A: 255}) {
			t.Errorf("la etiqueta %d no tiene color: %q", i+1, x.Color)
		}
	}
	for _, x := range c.Compartido {
		p := texto.Clonar()
		p.Enlace, p.Propios = "a", []string{x.ID}
		if err := p.Valida(); err != nil {
			t.Error(err)
		}
	}
	if len(c.Etiquetas) != model.MaxEtiqueta || len(c.Operaciones) != 6 || len(c.EfectosDeCapa) != 10 || len(c.Afinar) != 10 || len(c.Compartido) == 0 {
		t.Errorf("faltan cosas de las capas: %d etiquetas, %d operaciones, %d efectos", len(c.Etiquetas), len(c.Operaciones), len(c.EfectosDeCapa))
	}
	for _, lista := range [][]conRotulo{c.Mezclas, c.Mascaras, c.Pinceles, c.Lente, c.Operaciones, c.Compartido} {
		for _, x := range lista {
			rotulado(x.Rotulo)
		}
	}
	if len(c.Mezclas) != 1+len(model.Mezclas) || len(c.Efectos) != 2 {
		t.Errorf("el catálogo está a medias: %d mezclas", len(c.Mezclas))
	}
	// Lo de seleccionar: cada nombre que usan las herramientas está, y lo que se coge de una vez vale.
	s := c.Seleccion
	for _, x := range []struct {
		hay    []conRotulo
		quiero []string
	}{
		{s.Modos, []string{"nueva", "sumar", "restar", "cortar"}},
		{s.Marcos, []string{marcoRectangulo, marcoElipse, marcoFila, marcoColumna}},
		{s.Lazos, []string{lazoLibre, lazoPoligonal, lazoMagnetico}},
		{s.Brochas, []string{brochaSeleccionar, model.OpAfinar, model.OpDifuminar}},
		{s.Vistas, []string{vistaHormigas, vistaRoja, "negro", "blanco", vistaByN, vistaTransparente, vistaNinguna}},
	} {
		ids := make([]string, len(x.hay))
		for i, y := range x.hay {
			ids[i] = y.ID
			rotulado(y.Rotulo)
		}
		if !slices.Equal(ids, x.quiero) {
			t.Errorf("el catálogo dice %v, y aquí son %v", ids, x.quiero)
		}
	}
	for _, g := range s.DeUnaVez {
		rotulado(g.Rotulo)
		for _, o := range g.Opciones {
			rotulado(o.Rotulo)
			if err := (model.Receta{Version: 1, Pasos: []model.Paso{{Tipo: model.PasoInvertir, Mascara: &o.Mascara}}}).Valida(); err != nil {
				t.Errorf("%s: %v", o.Rotulo, err)
			}
		}
	}
	if len(s.DeUnaVez) != 3 || len(s.Sitio) != 6 || len(s.Modelos) != 5 {
		t.Errorf("a lo de seleccionar le falta algo: %d grupos, %d mandos de sitio, %d modelos", len(s.DeUnaVez), len(s.Sitio), len(s.Modelos))
	}
	// En todos los tonos se aclara con la exposición; en unos, con ellos y guardando el color.
	if p := capaDePincel(pincelAclarar, 0, 1); p.Tipo != model.PasoExposicion {
		t.Errorf("aclarar pone %+v", p)
	}
	if p := capaDePincel(pincelOscurecer, 1, 1); p.Tipo != model.PasoTonos || p.Params["rango"] != 0 || p.Params["valor"] != -0.4 || p.Params["conserva"] != 1 {
		t.Errorf("oscurecer las sombras pone %+v", p)
	}
	// Una capa nueva es suya: cambiarla no cambia la siguiente.
	uno := capaNueva(api.PasoExposicion)
	uno.Params["valor"] = 5
	if capaNueva(api.PasoExposicion).Params["valor"] == 5 {
		t.Error("las capas nuevas comparten sus parámetros")
	}
}

// tablaNeutra es la de un LUT que no cambia nada.
func tablaNeutra() string {
	tabla, _ := render.LeerLUT("neutra.cube", ficheroNeutro())
	return tabla
}

func ficheroNeutro() []byte {
	texto := []byte("LUT_3D_SIZE 2\n")
	for k := range 8 {
		texto = fmt.Appendf(texto, "%d %d %d\n", k&1, k>>1&1, k>>2)
	}
	return texto
}
