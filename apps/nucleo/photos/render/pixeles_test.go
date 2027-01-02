// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # El mismo píxel aquí y en el navegador
//
// `testdata/pixeles.json` son recetas con lo que da cada una sobre una foto que las dos
// partes se fabrican igual. Lo leen esta prueba y `editor/capas.test.ts`: si una fórmula
// cambia en un lado solo, lo que se descarga deja de ser lo que se vio, y una de las dos se
// pone en rojo. Se regenera con ACTUALIZAR_PIXELES=1.

type casoDePixeles struct {
	Nombre string        `json:"nombre"`
	Ancho  int           `json:"ancho"`
	Alto   int           `json:"alto"`
	Receta domain.Receta `json:"receta"`
	Huella string        `json:"huella"`
	W      int           `json:"w"`
	H      int           `json:"h"`
	RGB    []byte        `json:"rgb"`
}

// fotoDePrueba tiene rampas, ruido, un círculo rojo y un cuadro gris: algo para cada paso.
func fotoDePrueba(w, h int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			o := m.PixOffset(x, y)
			r, g, b := x*255/(w-1), y*255/(h-1), x*y*37%256
			if (x-w/4)*(x-w/4)+(y-h/2)*(y-h/2) <= h*h/16 {
				r, g, b = 210, 40, 45
			} else if x > w*2/3 && y > h/2 {
				r, g, b = 128, 128, 128
			}
			m.Pix[o], m.Pix[o+1], m.Pix[o+2], m.Pix[o+3] = uint8(r), uint8(g), uint8(b), 255
		}
	}
	return m
}

func recetasDePixeles() []casoDePixeles {
	type n = map[string]float64
	paso := func(tipo string, params n) domain.Paso { return domain.Paso{Tipo: tipo, Params: params} }
	var casos []casoDePixeles
	caso := func(nombre string, pasos ...domain.Paso) {
		casos = append(casos, casoDePixeles{Nombre: nombre, Ancho: 24, Alto: 16, Receta: domain.Receta{Version: 1, Pasos: pasos}})
	}
	for _, tipo := range []string{
		domain.PasoContraste, domain.PasoLuces, domain.PasoSombras, domain.PasoBlancos, domain.PasoNegros,
		domain.PasoTemperatura, domain.PasoTinte, domain.PasoIntensidad, domain.PasoSaturacion,
		domain.PasoClaridad, domain.PasoNeblina,
	} {
		caso(tipo+" a más", paso(tipo, n{"valor": 0.7}))
		caso(tipo+" a menos", paso(tipo, n{"valor": -0.6}))
	}
	caso("exposición", paso(domain.PasoExposicion, n{"valor": 0.8}))
	niveles := n{"canal": 0, "negro": 0.1, "blanco": 0.8, "gamma": 1.4, "salidanegro": 0.05, "salidablanco": 0.95}
	caso("niveles", paso(domain.PasoNiveles, niveles))
	curva := domain.Paso{Tipo: domain.PasoCurvas, Params: n{"canal": 0}, Puntos: []float64{0, 0.1, 0.3, 0.2, 0.7, 0.85, 1, 1}}
	caso("curva", curva)
	caso("curva de un canal", domain.Paso{Tipo: domain.PasoCurvas, Params: n{"canal": 3}, Puntos: []float64{0.2, 1, 0.8, 0}})
	caso("tsl de todos", paso(domain.PasoTSL, n{"banda": 0, "tono": 40, "saturacion": 0.3, "luminosidad": -0.2}))
	caso("tsl de los rojos", paso(domain.PasoTSL, n{"banda": 1, "tono": -100, "saturacion": -0.3, "luminosidad": 0.4}))
	for rango := range 3 {
		caso("equilibrio", paso(domain.PasoEquilibrio, n{"rango": float64(rango), "rojo": 0.8, "verde": -0.4, "azul": 0.5}))
	}
	caso("blanco y negro", paso(domain.PasoByN, n{"rojo": 1.2, "verde": 0.3, "azul": -0.4}))
	caso("mezclador", paso(domain.PasoMezclador, n{"canal": 2, "rojo": 0.5, "verde": 0.2, "azul": 0.6, "constante": -0.1}))
	caso("degradado", paso(domain.PasoDegradado, n{"r0": 0.1, "g0": 0, "b0": 0.3, "r1": 0.8, "g1": 0.3, "b1": 0.3, "r2": 1, "g2": 0.95, "b2": 0.7}))
	caso("virado", paso(domain.PasoVirado, n{"tonosombras": 210, "satsombras": 0.8, "tonoluces": 40, "satluces": 0.6, "balance": 0.3}))
	caso("filtro de color", paso(domain.PasoFiltro, n{"r": 1, "g": 0.6, "b": 0.2, "densidad": 0.5}))
	caso("invertir", paso(domain.PasoInvertir, nil))
	caso("posterizar", paso(domain.PasoPosterizar, n{"niveles": 5}))
	caso("umbral", paso(domain.PasoUmbral, n{"valor": 0.45}))
	caso("viñeta oscura", paso(domain.PasoVineta, n{"valor": -0.8, "radio": 0.3, "suavidad": 0.5}))
	caso("viñeta clara", paso(domain.PasoVineta, n{"valor": 0.6, "radio": 0.1, "suavidad": 0.9}))
	caso("grano", paso(domain.PasoGrano, n{"valor": 1, "tamanyo": 3}))
	caso("desenfoque", paso(domain.PasoDesenfoque, n{"radio": 0.1}))
	caso("movimiento", paso(domain.PasoMovimiento, n{"radio": 0.1, "angulo": 30}))
	caso("paso alto", paso(domain.PasoAlto, n{"radio": 0.08}))
	caso("resplandor", paso(domain.PasoResplandor, n{"cantidad": 0.9, "radio": 0.1, "umbral": 0.4}))
	caso("pixelar", paso(domain.PasoPixelar, n{"tamanyo": 0.2}))
	for figura := range 4 {
		caso("forma", paso(domain.PasoForma, n{
			"figura": float64(figura), "x": 0.2, "y": 0.2, "ancho": 0.6, "alto": 0.5, "grosor": 0.08, "r": 1, "g": 0.8, "b": 0,
		}))
	}
	caso("forma rellena", paso(domain.PasoForma, n{"figura": 1, "x": 0.8, "y": 0.7, "ancho": -0.5, "alto": -0.6, "grosor": 0, "r": 0, "g": 0.2, "b": 1, "opacidad": 0.6}))
	caso("forma con contorno y sombra", paso(domain.PasoForma, n{
		"figura": 1, "x": 0.25, "y": 0.2, "ancho": 0.4, "alto": 0.45, "grosor": 0, "r": 1, "g": 1, "b": 1, "opacidad": 0.9,
		"borde": 0.05, "rb": 0.9, "gb": 0.1, "bb": 0.2, "sombra": 0.8, "sombraradio": 0.05, "sombradistancia": 0.15, "sombraangulo": 45, "rs": 0, "gs": 0, "bs": 0.1,
	}))
	for modo := range 2 {
		caso(fmt.Sprintf("rampa %d", modo), paso(domain.PasoRampa, n{
			"modo": float64(modo), "angulo": 35, "inicio": 0.1, "fin": 0.85, "r0": 0.1, "g0": 0.2, "b0": 0.7, "o0": 0.9, "r1": 1, "g1": 0.6, "b1": 0.1, "o1": 0.2,
		}))
		caso(fmt.Sprintf("desenfoque radial %d", modo), paso(domain.PasoRadial, n{"modo": float64(modo), "cantidad": 0.6, "x": 0.4, "y": 0.6}))
	}
	for gama := range 9 {
		caso(fmt.Sprintf("color selectivo %d", gama), paso(domain.PasoSelectivo, n{"gama": float64(gama), "cian": 0.7, "magenta": -0.8, "amarillo": 0.4, "negro": 0.3}))
	}
	caso("lut", domain.Paso{Tipo: domain.PasoLUT, Params: n{"opacidad": 0.9}, Tabla: tablaDePrueba()})
	caso("semitono", paso(domain.PasoSemitono, n{"tamanyo": 0.1, "angulo": 30, "suavidad": 0.4}))
	caso("desenfoque de lente", paso(domain.PasoBokeh, n{"radio": 0.1, "brillo": 0.8}))
	caso("relieve", paso(domain.PasoRelieve, n{"radio": 0.02, "angulo": 60, "cantidad": 3}))
	caso("bordes", paso(domain.PasoBordes, n{"radio": 0.02, "cantidad": 2}))
	for modo := range 3 {
		caso(fmt.Sprintf("deformar %d", modo), paso(domain.PasoDeformar, n{"modo": float64(modo), "x": 0.45, "y": 0.5, "radio": 0.5, "cantidad": 0.6}))
	}
	caso("esfera hacia dentro", paso(domain.PasoDeformar, n{"modo": 1, "x": 0.45, "y": 0.5, "radio": 0.5, "cantidad": -0.8}))
	for _, m := range domain.Mezclas {
		if m == "borrar" { // solo cambia la opacidad: TestLaTransparenciaSeCompone
			continue
		}
		p := paso(domain.PasoRelleno, n{"r": 0.8, "g": 0.35, "b": 0.55, "opacidad": 0.8})
		p.Mezcla = m
		caso("fusión "+m, p)
	}
	con := func(m domain.Mascara) domain.Paso {
		return domain.Paso{Tipo: domain.PasoExposicion, Params: n{"valor": -2}, Mascara: &m}
	}
	trazos := []domain.Trazo{
		{Radio: 0.15, Dureza: 0.4, Puntos: []float64{0.1, 0.2, 0.5, 0.7, 0.9, 0.3}},
		{Radio: 0.08, Dureza: 1, Borrar: true, Puntos: []float64{0.5, 0.6}},
	}
	caso("máscara lineal", con(domain.Mascara{Tipo: domain.MascaraLineal, Params: n{"x0": 0.2, "y0": 0.1, "x1": 0.8, "y1": 0.9}}))
	radial := domain.Mascara{Tipo: domain.MascaraRadial, Params: n{"x": 0.6, "y": 0.4, "rx": 0.35, "ry": 0.2, "angulo": 25, "difuminado": 0.6}}
	caso("máscara radial", con(radial))
	radial.Invertida = true
	caso("máscara radial al revés", con(radial))
	caso("máscara de luces", con(domain.Mascara{Tipo: domain.MascaraLuces, Params: n{"min": 0.4, "max": 0.7, "suavidad": 0.3}}))
	caso("máscara de color", con(domain.Mascara{Tipo: domain.MascaraColor, Params: n{"tono": 0, "amplitud": 25, "suavidad": 0.5}}))
	caso("máscara de pincel", con(domain.Mascara{Tipo: domain.MascaraPincel, Trazos: trazos}))
	zonas := []domain.Trazo{
		{Puntos: []float64{0.1, 0.1, 0.9, 0.2, 0.5, 0.95}},
		{Borrar: true, Puntos: []float64{0.3, 0.25, 0.6, 0.25, 0.6, 0.5, 0.3, 0.5}},
		{Radio: 0.08, Dureza: 1, Puntos: []float64{0.9, 0.9}},
	}
	caso("máscara de zonas", con(domain.Mascara{Tipo: domain.MascaraPincel, Trazos: zonas}))
	caso("máscara de zonas difuminada", con(domain.Mascara{Tipo: domain.MascaraPincel, Trazos: zonas, Params: n{"difuminado": 0.7}, Invertida: true}))
	caso("ojos rojos", paso(domain.PasoOjosRojos, n{"x": 0.27, "y": 0.52, "radio": 0.2}))
	lunar := &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0.2, Dureza: 0.7, Puntos: []float64{0.27, 0.52}}}}
	caso("clonar", domain.Paso{Tipo: domain.PasoClonar, Params: n{"dx": 0.4, "dy": -0.2}, Mascara: lunar})
	caso("corregir", domain.Paso{Tipo: domain.PasoCorregir, Params: n{"dx": 0.4, "dy": -0.1}, Mascara: lunar})
	for modo := range 5 {
		caso(fmt.Sprintf("licuar %d", modo), domain.Paso{Tipo: domain.PasoLicuar, Params: n{"modo": float64(modo), "fuerza": 0.8}, Mascara: &domain.Mascara{
			Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0.25, Dureza: 0.3, Puntos: []float64{0.2, 0.4, 0.5, 0.5, 0.75, 0.6}}},
		}})
	}
	dedo := func(modo float64, puntos ...float64) domain.Paso {
		return domain.Paso{Tipo: domain.PasoLicuar, Params: n{"modo": modo, "fuerza": 1}, Mascara: &domain.Mascara{
			Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0.2, Dureza: 0, Puntos: puntos}, {Radio: 0.1, Dureza: 1, Puntos: puntos}},
		}}
	}
	caso("licuar dos veces y corregir", dedo(0, 0.3, 0.5, 0.45, 0.3), dedo(3, 0.7, 0.7),
		domain.Paso{Tipo: domain.PasoCorregir, Params: n{"dx": 0.4, "dy": -0.1}, Mascara: lunar}, dedo(1, 0.9, 0.2))
	caso("lente de barril", paso(domain.PasoLente, n{"distorsion": 0.8, "rojocian": 0, "azulamarillo": 0, "esquinas": 0}))
	caso("lente de corsé", paso(domain.PasoLente, n{"distorsion": -0.8, "rojocian": 1, "azulamarillo": -1, "esquinas": 0.6}))
	caso("perspectiva", paso(domain.PasoPerspectiva, n{"vertical": 0.8, "horizontal": -0.5}))
	caso("la máscara sigue a la foto",
		con(domain.Mascara{Tipo: domain.MascaraPincel, Trazos: trazos}),
		paso(domain.PasoGiro, n{"grados": 90}),
		domain.Paso{Tipo: domain.PasoEspejo, Eje: "v"},
		paso(domain.PasoRecorte, n{"x": 0.1, "y": 0.25, "ancho": 0.8, "alto": 0.6}))
	oculto := paso(domain.PasoInvertir, nil)
	oculto.Oculto = true
	caso("varias capas", paso(domain.PasoExposicion, n{"valor": 1.5}), curva, oculto,
		paso(domain.PasoDesenfoque, n{"radio": 0.05, "opacidad": 0.5}), paso(domain.PasoExposicion, n{"valor": -1}), paso(domain.PasoNiveles, niveles))
	// Los de radio corto no llegan a un píxel en una foto pequeña, y el ancho no llega nunca
	// a las medias móviles.
	larga := func(nombre string, ancho, alto int, p domain.Paso) {
		casos = append(casos, casoDePixeles{Nombre: nombre, Ancho: ancho, Alto: alto, Receta: domain.Receta{Version: 1, Pasos: []domain.Paso{p}}})
	}
	larga("desenfoque ancho", 100, 12, paso(domain.PasoDesenfoque, n{"radio": 0.1}))
	larga("nitidez", 100, 12, paso(domain.PasoNitidez, n{"cantidad": 3, "radio": 0.02, "umbral": 0.2}))
	larga("textura a más", 200, 8, paso(domain.PasoTextura, n{"valor": 1}))
	larga("textura a menos", 200, 8, paso(domain.PasoTextura, n{"valor": -1}))
	larga("halos", 400, 6, paso(domain.PasoHalos, n{"cantidad": 1, "tono": 300, "amplitud": 90}))
	larga("ruido", 500, 6, paso(domain.PasoRuido, n{"valor": 1}))
	return casos
}

// tablaDePrueba es un LUT que cambia los canales de sitio y les da una curva: con uno que no
// distinguiera los ejes, leerlos cambiados no se notaría.
func tablaDePrueba() string {
	const m = domain.LadoTabla
	t := make([]byte, 0, 3*m*m*m)
	for b := range m {
		for g := range m {
			for r := range m {
				t = append(t, byte(g*g*255/((m-1)*(m-1))), byte(255-b*255/(m-1)), byte((r+b)*255/(2*(m-1))))
			}
		}
	}
	return base64.StdEncoding.EncodeToString(t)
}

const ficheroDePixeles = "testdata/pixeles.json"

func TestPixelesComoEnElNavegador(t *testing.T) {
	t.Parallel()
	casos := recetasDePixeles()
	for i := range casos {
		c := &casos[i]
		if err := c.Receta.Valida(); err != nil {
			t.Fatalf("%s: %v", c.Nombre, err)
		}
		c.Huella, _ = c.Receta.Huella()
		m := NRGBA(AplicarReceta(t.Context(), fotoDePrueba(c.Ancho, c.Alto), c.Receta))
		c.W, c.H = m.Rect.Dx(), m.Rect.Dy()
		for y := range c.H {
			for x := range c.W {
				c.RGB = append(c.RGB, m.Pix[m.PixOffset(x, y):][:3]...)
			}
		}
	}
	if os.Getenv("ACTUALIZAR_PIXELES") != "" {
		var b bytes.Buffer
		b.WriteString("[\n")
		for i, c := range casos {
			linea, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			b.Write(linea)
			if i < len(casos)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("]\n")
		if err := os.WriteFile(ficheroDePixeles, b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	crudo, err := os.ReadFile(ficheroDePixeles)
	if err != nil {
		t.Fatal(err)
	}
	var fijados []casoDePixeles
	if err := json.Unmarshal(crudo, &fijados); err != nil {
		t.Fatal(err)
	}
	if len(fijados) != len(casos) {
		t.Fatalf("hay %d casos y %d fijados: regenera con ACTUALIZAR_PIXELES=1", len(casos), len(fijados))
	}
	for i, c := range casos {
		f := fijados[i]
		if f.Nombre != c.Nombre || f.Huella != c.Huella || f.W != c.W || f.H != c.H {
			t.Errorf("%s: %dx%d %s, y estaba fijado %s %dx%d %s", c.Nombre, c.W, c.H, c.Huella, f.Nombre, f.W, f.H, f.Huella)
			continue
		}
		// Un punto de margen: el último bit de una multiplicación cambia entre arquitecturas.
		if d := mayorDiferencia(f.RGB, c.RGB); d > 1 {
			t.Errorf("%s: difiere en %d de lo fijado", c.Nombre, d)
		}
		// Un paso que no hace nada pasaría la comparación en los dos lados.
		if original := fotoDePrueba(c.Ancho, c.Alto); c.W == c.Ancho && c.H == c.Alto {
			var antes []byte
			for o := 0; o < len(original.Pix); o += 4 {
				antes = append(antes, original.Pix[o:o+3]...)
			}
			if mayorDiferencia(antes, c.RGB) < 8 {
				t.Errorf("%s: no cambia la foto", c.Nombre)
			}
		}
	}
}

func mayorDiferencia(a, b []byte) int {
	if len(a) != len(b) {
		return math.MaxInt
	}
	d := 0
	for i := range a {
		d = max(d, int(math.Abs(float64(a[i])-float64(b[i]))))
	}
	return d
}

// La previa del editor nativo pinta una copia reducida: la máscara y los radios tienen que
// caer en el mismo sitio que en la grande.
func TestCapasEnUnaCopiaReducida(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(400, 240)
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{
		{Tipo: domain.PasoRecorte, Params: map[string]float64{"x": 0.25, "y": 0, "ancho": 0.5, "alto": 1}},
		{Tipo: domain.PasoRelleno, Params: map[string]float64{"r": 1, "g": 1, "b": 1}, Mascara: &domain.Mascara{
			Tipo: domain.MascaraRadial, Params: map[string]float64{"x": 0.5, "y": 0.5, "rx": 0.2, "ry": 0.2, "angulo": 0, "difuminado": 0},
		}},
	}}
	grande := NRGBA(Capas(Fuente(foto, r, Previa{}), r, foto.Rect.Size()))
	chica := NRGBA(Capas(image.NewNRGBA(image.Rect(0, 0, 50, 60)), r, foto.Rect.Size()))
	distintos := 0
	for y := range 60 {
		for x := range 50 {
			dentro := func(m *image.NRGBA, x, y int) bool {
				return m.Pix[m.PixOffset(x, y)] == 255 && m.Pix[m.PixOffset(x, y)+2] == 255
			}
			if a, b := dentro(chica, x, y), dentro(grande, 4*x+2, 4*y+2); a != b {
				distintos++
			}
		}
	}
	if distintos > 30 { // el borde del círculo, que cae a mitad de un píxel de la copia
		t.Errorf("la copia y la grande no coinciden en %d de 3000 píxeles", distintos)
	}
}

// Un texto pinta letras de su tamaño, centradas donde se puso, y girado gira.
func TestTextoSobreLaFoto(t *testing.T) {
	t.Parallel()
	p := domain.Paso{Tipo: domain.PasoTexto, Texto: "Hola\nñ€", Params: map[string]float64{
		"x": 0.5, "y": 0.5, "tamanyo": 0.2, "fuente": 0, "angulo": 0, "r": 1, "g": 1, "b": 1,
	}}
	if err := (domain.Receta{Version: 1, Pasos: []domain.Paso{p}}).Valida(); err != nil {
		t.Fatal(err)
	}
	caja := func(p domain.Paso) image.Rectangle {
		m := NRGBA(AplicarReceta(t.Context(), image.NewNRGBA(image.Rect(0, 0, 300, 200)), domain.Receta{Version: 1, Pasos: []domain.Paso{p}}))
		var r image.Rectangle
		for y := range 200 {
			for x := range 300 {
				if m.Pix[m.PixOffset(x, y)] > 128 {
					r = r.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		return r
	}
	for fuente := range 3 {
		p.Params["fuente"], p.Params["angulo"] = float64(fuente), 0
		recto := caja(p)
		if recto.Dy() < 60 || recto.Dy() > 100 || recto.Dx() < 60 || recto.Dx() > 130 {
			t.Errorf("letra %d: el texto ocupa %v", fuente, recto)
		}
		if cx := (recto.Min.X + recto.Max.X) / 2; cx < 146 || cx > 154 {
			t.Errorf("letra %d: no está centrado: %v", fuente, recto)
		}
		p.Params["angulo"] = 90
		if girado := caja(p); math.Abs(float64(girado.Dx()-recto.Dy())) > 2 || math.Abs(float64(girado.Dy()-recto.Dx())) > 2 {
			t.Errorf("letra %d: a 90° ocupa %v, y recto %v", fuente, girado, recto)
		}
	}
	// Fuera del marco no revienta.
	p.Params["x"], p.Params["y"] = 2, -1
	if r := caja(p); !r.Empty() {
		t.Errorf("fuera del marco pinta %v", r)
	}
}
