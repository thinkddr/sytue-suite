// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// El panel de prueba y el hueco que se le deja alrededor para que la sombra quepa
// entera. 120 da de sobra para el nivel más grande (`xl`: 3σ = 72 más 24 de
// desplazamiento).
var (
	panelPrueba = fyne.NewSize(200, 120)
	huecoPrueba = float32(120)
)

// alfaDeSombra despeja el alfa REAL de la sombra a partir del gris pintado sobre blanco.
//
// No vale leer `1 − v/255`: la sombra de la hoja no es negra, es marina (17,35,43). Un
// píxel a alfa `a` sale en `v = c·a + 255·(1−a)`, así que el alfa se despeja con el
// canal y el color del token. Medirlo como si fuese negro da un 7 % de menos y hace
// fallar un guardián que debería estar verde.
func alfaDeSombra(v uint32, canal uint8) float64 {
	return (255 - float64(v>>8)) / (255 - float64(canal))
}

// perfilDeSombra baja por el centro del panel desde su borde inferior y devuelve el alfa
// de la sombra en cada paso, junto con el paso en px de CSS.
func perfilDeSombra(t *testing.T, n tema.NivelSombra, radio, esc float32, v tema.Variante) []float64 {
	t.Helper()

	s := NuevaSombra(n, radio)
	s.Ajustar(fyne.NewPos(huecoPrueba, huecoPrueba), panelPrueba, v)

	return perfilObjetoDeSombra(t, s.Objeto(), esc, tema.Sombra(n, v)[0].Color.R)
}

// perfilObjetoDeSombra conserva la misma captura para sondas de capas individuales
// y controles de una implementación alternativa, sin copiar el montaje del lienzo.
func perfilObjetoDeSombra(t *testing.T, objeto fyne.CanvasObject, esc float32, canal uint8) []float64 {
	t.Helper()
	img := pintaA(t, esc,
		panelPrueba.Width+2*huecoPrueba, panelPrueba.Height+2*huecoPrueba, objeto)

	x := int((huecoPrueba + panelPrueba.Width/2) * esc)
	base := int((huecoPrueba + panelPrueba.Height) * esc)

	var prof []float64
	for d := 0; base+d < img.Bounds().Dy(); d++ {
		r, _, _, _ := img.At(x, base+d).RGBA()
		prof = append(prof, alfaDeSombra(r, canal))
	}
	return prof
}

// cruce devuelve a cuántos px de CSS del principio el perfil baja de `nivel`.
func cruce(prof []float64, nivel float64, esc float32) float64 {
	for i, a := range prof {
		if a <= nivel {
			return float64(i) / float64(esc)
		}
	}
	return -1
}

// TestLaSombraTieneElDesenfoqueYElDesplazamientoDeLaHoja es EL guardián de las sombras.
//
// Comprueba contra los números de `theme.css`, no contra los que calcule esta
// implementación, las dos cosas que definen una sombra:
//
//   - **El desplazamiento.** Una gaussiana vale exactamente la mitad justo encima del
//     borde que difumina, así que el punto donde el alfa cruza el 50 % del token TIENE
//     que caer `DesplY` px por debajo del panel: 24 en `xl`, 16 en `lg`, 12 en `md`.
//   - **El desenfoque.** CSS pinta un `blur-radius` de r con una gaussiana de desviación
//     r/2, así que de ese cruce al 15,87 % —una desviación típica— hay que contar 24 px
//     en `xl`, 20 en `lg` y 15 en `md`.
//
// La tolerancia del σ es del 10 %: tres desenfoques de caja son una aproximación —la
// misma que usan los navegadores— y las cajas son de ancho entero.
//
// # Contrastado contra un navegador de verdad
//
// El 2026-09-21, con Chromium a ×2 pintando ESTA misma escena con el `box-shadow`
// literal de la hoja, y midiendo el perfil con este mismo método (medidas históricas;
// el guardián lee los tokens vigentes de la hoja):
//
//	nivel   σ Chromium   σ nuestra   σ que pide CSS
//	xl          24,50       24,00        24,0
//	lg          14,00       15,00        16,0
//	md          12,00       12,00        12,0
//
// Dos cosas que conviene saber antes de apretar esta tolerancia: la nuestra se separa
// del navegador entre un 0 y un 7 %, y el propio Chromium **no clava la fórmula del
// estándar** —en `lg` pinta 14,0 donde r/2 son 16,0—. O sea que exigir aquí menos de un
// 10 % sería exigir más parecido con la fórmula que el que tiene la referencia.
func TestLaSombraTieneElDesenfoqueYElDesplazamientoDeLaHoja(t *testing.T) {
	casos := []struct {
		nombre string
		nivel  tema.NivelSombra
		radio  float32
	}{
		{"shadow-xl del diálogo", tema.SombraXL, tema.RadioXL},
		{"shadow-lg del aviso", tema.SombraLG, tema.RadioLG},
		{"shadow-md del menú", tema.SombraMD, tema.RadioLG},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			// Se mide geometría en oscuro: el alfa claro .12 se cuantiza en pocos niveles
			// y desplaza los cruces hasta 2px. La hoja mantiene la geometría en ambos
			// temas; tema.TestLasSombrasSonLasDeLaWeb vigila sus capas.
			// Los números que se exigen salen de la HOJA, por el mismo camino que los
			// usaría un widget, no de la imagen que se está midiendo.
			capa := tema.Sombra(c.nivel, tema.Oscuro)[0]
			lleno := float64(capa.Color.A) / 255

			prof := perfilDeSombra(t, c.nivel, c.radio, escala, tema.Oscuro)

			mitad := cruce(prof, 0.5*lleno, escala)
			if mitad < 0 {
				t.Fatalf("el perfil nunca baja del 50%% del token: la sombra no se desvanece")
			}
			if d := math.Abs(mitad - float64(capa.DesplY)); d > 1.5 {
				t.Errorf("el alfa cae a la mitad a %.2f px del panel y theme.css desplaza %v: sobran %.2f",
					mitad, capa.DesplY, d)
			}

			unaSigma := cruce(prof, 0.1587*lleno, escala)
			if unaSigma < 0 {
				t.Fatalf("el perfil no llega al 15,87%% del token dentro de la imagen")
			}
			sigma := unaSigma - mitad
			quiero := float64(capa.Desviacion())
			if math.Abs(sigma-quiero)/quiero > 0.10 {
				t.Errorf("σ pintada %.2f px y CSS pide %.1f (blur %v entre 2): %.0f%% de error",
					sigma, quiero, capa.Desenfoque, math.Abs(sigma-quiero)/quiero*100)
			}
		})
	}
}

// TestLaSombraNoCambiaDeTamanoConLaEscala es la razón por la que esto NO usa
// `canvas.Rectangle.Shadow`, convertida en guardián.
//
// La sombra de serie de Fyne encoge cuando sube la densidad —medido con el pintor de
// software y BlurRadius 24: σ de 7,00 px a ×1, 5,00 a ×2 y 4,00 a ×3— porque multiplica
// por la escala un parámetro que en realidad es σ²/2. La nuestra se declara en px de CSS
// y tiene que medir lo mismo en las tres.
func TestLaSombraNoCambiaDeTamanoConLaEscala(t *testing.T) {
	for _, variante := range []struct {
		nombre string
		valor  tema.Variante
	}{{"claro", tema.Claro}, {"oscuro", tema.Oscuro}} {
		t.Run(variante.nombre, func(t *testing.T) {
			for i, capa := range tema.Sombra(tema.SombraMD, variante.valor) {
				t.Run(fmt.Sprintf("capa-%d", i), func(t *testing.T) {
					// Una composición de dos gaussianas no tiene la sigma de una capa.
					// Se conserva cada geometría del token y se eleva sólo el alfa de la
					// sonda: con .05, un nivel de gris mueve el cruce varios píxeles.
					// El color y los alfas reales se comprueban aparte sobre la sombra completa.
					escalas := []float32{1, 2, 3}
					sigmas := make([]float64, 0, len(escalas))
					for _, esc := range escalas {
						prof := perfilCapaDeSombra(t, capa, esc, variante.valor)
						mitad := cruce(prof, 0.5, esc)
						unaSigma := cruce(prof, 0.1587, esc)
						if mitad < 0 || unaSigma < 0 {
							t.Fatalf("a ×%v el perfil no cruza: mitad=%v sigma=%v", esc, mitad, unaSigma)
						}
						sigmas = append(sigmas, unaSigma-mitad)
					}
					// A ×1 se lee en pasos de 1 px; se mantiene el margen original.
					for i, sigma := range sigmas[1:] {
						if math.Abs(sigma-sigmas[0]) > 1.01 {
							t.Errorf("σ a ×%d es %.2f y a ×1 es %.2f: la sombra cambia de tamaño con el DPI",
								i+2, sigma, sigmas[0])
						}
					}
				})
			}
		})
	}
}

func perfilCapaDeSombra(t *testing.T, capa tema.CapaSombra, esc float32, variante tema.Variante) []float64 {
	t.Helper()
	capa.Color.A = 255
	s := NuevaSombraCon(func(tema.Variante) []tema.CapaSombra { return []tema.CapaSombra{capa} }, tema.RadioLG)
	s.Ajustar(fyne.NewPos(huecoPrueba, huecoPrueba), panelPrueba, variante)
	return perfilObjetoDeSombra(t, s.Objeto(), esc, capa.Color.R)
}

// La sonda geométrica opaca no sustituye el tinte de la sombra real. En claro,
// sus capas A=13 y A=33 componen A=44; en oscuro la hoja tiene una capa negra A=140.
func TestLaSombraPintaElAlfaYElColorDeLaHoja(t *testing.T) {
	for _, caso := range []struct {
		nombre          string
		variante        tema.Variante
		raster, captura color.NRGBA
	}{
		{"claro", tema.Claro, color.NRGBA{R: 14, G: 26, B: 20, A: 44}, color.NRGBA{R: 213, G: 215, B: 214, A: 255}},
		{"oscuro", tema.Oscuro, color.NRGBA{A: 140}, color.NRGBA{R: 115, G: 115, B: 115, A: 255}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			s := NuevaSombra(tema.SombraMD, tema.RadioLG)
			s.Ajustar(fyne.NewPos(huecoPrueba, huecoPrueba), panelPrueba, caso.variante)
			got := color.NRGBAModel.Convert(s.img.Image.At(int(s.margen+panelPrueba.Width/2), int(s.margen+panelPrueba.Height/2)))
			if got != caso.raster {
				t.Fatalf("tinta compuesta=%v; quiero %v", got, caso.raster)
			}
			for _, esc := range []float32{1, 2, 3} {
				img := pintaA(t, esc, panelPrueba.Width+2*huecoPrueba, panelPrueba.Height+2*huecoPrueba, s.Objeto())
				got := px(img, int((huecoPrueba+panelPrueba.Width/2)*esc), int((huecoPrueba+panelPrueba.Height/2)*esc))
				if !cerca(got, caso.captura) {
					t.Errorf("a ×%v la sombra real sobre blanco pinta %v; quiero %v", esc, got, caso.captura)
				}
			}
		})
	}
}

// El perfil compuesto no necesita ajustarse a una gaussiana: cada píxel CSS
// conserva su intensidad al ampliar. Se promedian sus muestras de dispositivo
// para comparar la misma celda CSS, no dos centros separados medio píxel.
func TestLasCapasClarasDeLaSombraConservanElPerfilConLaEscala(t *testing.T) {
	ref := perfilDeSombra(t, tema.SombraMD, tema.RadioLG, 1, tema.Claro)
	for _, esc := range []int{2, 3} {
		prof := perfilDeSombra(t, tema.SombraMD, tema.RadioLG, float32(esc), tema.Claro)
		maximo := errorPerfilSombra(ref, prof, esc)
		t.Logf("perfil claro a ×%d: diferencia máxima %.3f niveles RGB", esc, maximo)
		// Premultiplicar a RGBA8 y filtrar a RGBA8 introducen dos cuantizaciones.
		// Esta cota es de intensidad; la geometría conserva su cota de un píxel.
		if maximo > 2.01 {
			t.Errorf("a ×%d el perfil compuesto cambia %.3f niveles RGB", esc, maximo)
		}
	}
}

func errorPerfilSombra(ref, prof []float64, esc int) float64 {
	if len(prof) != esc*len(ref) {
		return math.Inf(1)
	}
	canal := float64(tema.Sombra(tema.SombraMD, tema.Claro)[0].Color.R)
	maximo := float64(0)
	for i, a := range ref {
		media := float64(0)
		for j := range esc {
			media += prof[i*esc+j]
		}
		media /= float64(esc)
		maximo = math.Max(maximo, math.Abs(media-a)*(255-canal))
	}
	return maximo
}

// Control independiente del guardián: dos gaussianas analíticas con los números
// CSS, sin NuevaSombra, cajasPara ni pintor de Fyne. El mismo recorrido debe
// aceptar su escala correcta y rechazar una ampliación o contracción deliberada.
func TestElGuardianDelPerfilDeSombraDetectaUnaEscalaIncorrecta(t *testing.T) {
	perfil := func(esc int, factor float64) []float64 {
		out := make([]float64, 120*esc)
		for i := range out {
			y := (float64(i) + 0.5) / float64(esc) / factor
			contacto := 0.05 * math.Erfc((y-2)/(2*math.Sqrt2)) / 2
			difusa := 0.13 * math.Erfc((y-12)/(15*math.Sqrt2)) / 2
			out[i] = contacto + difusa*(1-contacto)
		}
		return out
	}
	ref := perfil(1, 1)
	if e := errorPerfilSombra(ref, perfil(2, 1), 2); e > 2.01 {
		t.Fatalf("el guardián rechaza la escala correcta: %.3f niveles RGB", e)
	}
	for _, factor := range []float64{0.5, 2} {
		if e := errorPerfilSombra(ref, perfil(2, factor), 2); e <= 2.01 {
			t.Errorf("el guardián acepta cambiar el tamaño por %g: %.3f niveles RGB", factor, e)
		} else {
			t.Logf("escala incorrecta %g rechazada: %.3f niveles RGB", factor, e)
		}
	}
}

// TestLaSombraSalePorFueraDelPanel comprueba el cableado, que es lo que un perfil no ve:
// que la imagen es MÁS GRANDE que el panel y empieza antes que él.
//
// Sin esto se puede tener una sombra perfecta metida dentro del panel, que es justo
// donde el `IsClip` del renderer se la come entera.
func TestLaSombraSalePorFueraDelPanel(t *testing.T) {
	s := NuevaSombra(tema.SombraXL, tema.RadioXL)
	s.Ajustar(fyne.NewPos(huecoPrueba, huecoPrueba), panelPrueba, tema.Claro)

	caja, pos := s.Objeto().Size(), s.Objeto().Position()
	if caja.Width <= panelPrueba.Width || caja.Height <= panelPrueba.Height {
		t.Errorf("la imagen de la sombra mide %v y el panel %v: no sobresale", caja, panelPrueba)
	}
	if pos.X >= huecoPrueba || pos.Y >= huecoPrueba {
		t.Errorf("la sombra empieza en %v y el panel en (%v,%v): no está por fuera",
			pos, huecoPrueba, huecoPrueba)
	}
}

// TestElTemaOscuroTieneSuPropiaSombra: la hoja cambia el color y sube el alfa en oscuro,
// con la misma geometría — y deja `xs` SIN redefinir, así que ese sigue siendo el marina
// del claro. Las tres cosas son intencionadas y se fijan aquí.
func TestElTemaOscuroTieneSuPropiaSombra(t *testing.T) {
	claro := tema.Sombra(tema.SombraXL, tema.Claro)[0]
	oscuro := tema.Sombra(tema.SombraXL, tema.Oscuro)[0]

	if oscuro.Color.R != 0 || oscuro.Color.G != 0 || oscuro.Color.B != 0 {
		t.Errorf("en oscuro theme.css pone rgba(0,0,0,·) y sale %v", oscuro.Color)
	}
	if oscuro.Color.A <= claro.Color.A {
		t.Errorf("en oscuro el alfa sube (0,6 contra 0,18) y sale %d contra %d",
			oscuro.Color.A, claro.Color.A)
	}
	if oscuro.DesplY != claro.DesplY || oscuro.Desenfoque != claro.Desenfoque {
		t.Errorf("la geometría es la MISMA en los dos temas: claro %v/%v, oscuro %v/%v",
			claro.DesplY, claro.Desenfoque, oscuro.DesplY, oscuro.Desenfoque)
	}

	// `xs` no se redefine en oscuro: hereda el marina del claro.
	if tema.Sombra(tema.SombraXS, tema.Oscuro)[0] != tema.Sombra(tema.SombraXS, tema.Claro)[0] {
		t.Error("theme.css no redefine --shadow-xs en oscuro, así que tiene que heredar el del claro")
	}
}

// TestDesenfocarImagenEsLaGaussianaDeCSS: un borde blanco-negro desenfocado con σ = 12
// queda a la mitad justo en el borde y, a una σ de distancia, en Φ(1) = 84 % hacia el
// lado de su color, que es lo que pinta un `blur(12px)`. Y un plano uniforme no cambia.
func TestDesenfocarImagenEsLaGaussianaDeCSS(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 200, 4))
	for y := range 4 {
		for x := range 200 {
			v := uint8(0)
			if x >= 100 {
				v = 255
			}
			src.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	out := DesenfocarImagen(src, 12)
	for _, c := range []struct {
		x    int
		want float64
	}{{100, 0.5}, {112, 0.84}, {88, 0.16}, {5, 0}, {195, 1}} {
		// El centro del píxel x es x+0,5: el borde cae entre 99 y 100.
		got := float64(out.NRGBAAt(c.x, 2).R) / 255
		if math.Abs(got-c.want) > 0.04 {
			t.Errorf("en x=%d: %.3f, quería %.2f", c.x, got, c.want)
		}
	}
	if a := out.NRGBAAt(100, 2).A; a != 255 {
		t.Errorf("el desenfoque sale con alfa %d", a)
	}
}

// TestAjustarNoEnciendeLaSombraQueSeEscondio: la visibilidad es de quien la lleva. Antes
// Ajustar la encendía siempre, y la barra de acciones de Rooms, apagada, dejaba su
// sombra junto a cada mensaje en una ventana real. VISTO EN ROJO con el `Show()` de
// siempre.
func TestAjustarNoEnciendeLaSombraQueSeEscondio(t *testing.T) {
	s := NuevaSombra(tema.SombraSM, tema.RadioMD)
	tam := fyne.NewSize(120, 30)
	s.Objeto().Hide()
	s.Ajustar(fyne.NewPos(0, 0), tam, tema.Claro)
	if s.Objeto().Visible() {
		t.Error("Ajustar ha encendido una sombra que su dueño había escondido")
	}
	// La que escondió ella por falta de tamaño sí la vuelve a enseñar.
	s.Objeto().Show()
	s.Ajustar(fyne.NewPos(0, 0), fyne.NewSize(0, 0), tema.Claro)
	s.Ajustar(fyne.NewPos(0, 0), tam, tema.Claro)
	if !s.Objeto().Visible() {
		t.Error("tras tener tamaño otra vez, la sombra sigue escondida")
	}
}

// TestLaSombraDeUtilidadNoCambiaConElTema: `shadow-sm` a secas es la utilidad de
// Tailwind, que en oscuro conserva la tinta del claro; `shadow-[var(--shadow-sm)]` es el
// token, que se vuelve negro. Una caja de 100×40 sobre `bg`, a ×1, y la primera fila
// de debajo, en mitad del ancho.
//
// A mano: la fila tiene su centro 0,5 bajo el canto, y cada capa es la caja bajada 1 px
// y desenfocada con σ = desenfoque/2, así que el punto queda 0,5 DENTRO del canto de la
// capa. Cobertura Φ(0,5/1) = .6915 en la de 2 px y Φ(0,5/1,5) = .6306 en la de 3 px; con
// el alfa en un byte (.06 → 15/255 = .0588, .08 → 20/255 = .0784), .0407 y .0494, y las
// dos juntas 1 − (1 − .0407)(1 − .0494) = .0881 de la tinta (14,26,20):
//
//	claro   bg (245,247,248) + .0881·(−231,−221,−228) = (224,65 227,53 227,91)
//	        → (225,228,228); Chromium 158 (223,227,227)
//	oscuro  bg (22,27,29) + .0881·(−8,−1,−9) = (21,30 26,91 28,21) → (21,27,28);
//	        Chromium (19,25,26)
//
// Con el token en oscuro (.4 → 102/255 y .3 → 77/255) serían .2766 y .1904, .4143 de
// negro: (13,16,17); Chromium (12,15,16). Las dos de Chromium, compiladas con la hoja de
// este árbol (`shadow-sm` y `shadow-(--shadow-sm)`, `data-theme="dark"`).
//
// VISTO EN ROJO (2026-12-14) con NuevaSombraUtilidad hecha con `tema.Sombra(n, v)`: en
// oscuro la fila sale (13,16,17).
func TestLaSombraDeUtilidadNoCambiaConElTema(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		v      tema.Variante
		want   [3]uint8
	}{
		{"claro", tema.Claro, [3]uint8{225, 228, 228}},
		{"oscuro", tema.Oscuro, [3]uint8{21, 27, 28}},
	} {
		fondo := fcanvas.NewRectangle(tema.Color("bg", caso.v))
		fondo.Resize(fyne.NewSize(140, 80))
		s := NuevaSombraUtilidad(tema.SombraSM, 0)
		s.Ajustar(fyne.NewPos(20, 20), fyne.NewSize(100, 40), caso.v)
		img := pintaA(t, 1, 140, 80, fondo, s.Objeto())
		if got := px(img, 70, 60); !rgbCerca(got, caso.want) {
			t.Errorf("%s: debajo de la caja la utilidad pinta %v y la web %v", caso.nombre, got, caso.want)
		}
	}
}
