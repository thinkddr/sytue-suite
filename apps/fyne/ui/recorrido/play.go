// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// `SYTUE_CAPTURAS_TEMA=oscuro` saca el recorrido en oscuro. Se elige al cargar el paquete
// —antes de que el TestMain de la app construya nada—, que es cuando lo elige la app de
// verdad (`sesion.Suite` lo lee de los ajustes al arrancar): así se retrata lo que ve
// quien abre la app en oscuro, no un repintado a mitad.
func init() {
	if os.Getenv("SYTUE_CAPTURAS_TEMA") == "oscuro" {
		tema.Elegir("oscuro")
	}
}

// Las capturas de teléfono de Google Play: 360 × 640 a ×3 son los 1080 × 1920 que pide
// la ficha, y por debajo de 768 de ancho la app se pinta como en el teléfono.
const anchoPlay, altoPlay, escalaPlay = 360, 640, 3

// vestir monta la app como en un teléfono de verdad mientras se retrata, y devuelve con qué
// dejarla como estaba. La pone `montaje` con AlRetratar: este paquete no depende de `ui`.
var vestir func(fyne.Window) (restaurar func())

// AlRetratar dice cómo se viste la app para el retrato FIEL del teléfono
// (`SYTUE_CAPTURAS_FIEL=1`): bajo la barra de la suite, con el suelo táctil y con las
// hojas del móvil. El driver de pruebas es de escritorio y el recorrido trabaja sobre el
// contenido suelto, así que sin esto las capturas «de teléfono» son la app de escritorio
// en una ventana estrecha: ni barra, ni objetivos de 44, ni diálogos en hoja.
//
// Es aparte y no lo de siempre porque el recorrido pulsa también la barra: cambia el
// número de cada captura, y las fichas de las tiendas eligen las suyas por número.
func AlRetratar(f func(fyne.Window) (restaurar func())) { vestir = f }

// numeroPlay numera las capturas de todo el paquete: Docus y Calcus recorren dos
// ventanas en el mismo test y no deben pisarse.
var numeroPlay int

// Retratar es Comprobar con `SYTUE_CAPTURAS_PLAY=<dir>`: en vez de comprobar, pone la
// ventana a teléfono y deja en dir una captura de cada pantalla distinta a la que se llega
// pulsando —y de cada capa que se abre, antes de cerrarla—, con lo pulsado en el
// nombre. Las de la ficha se eligen de ahí (apps/fyne/play/README.md).
func Retratar(t testing.TB, w fyne.Window, dir string, tope int) Informe {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // la ruta la pone quien lanza el test
		t.Fatal(err)
	}
	var medida *auditoria
	if vestir != nil && os.Getenv("SYTUE_CAPTURAS_FIEL") == "1" {
		defer vestir(w)()
		medida = &auditoria{}
		// Una por recorrido: Docus, Calcus y Cast hacen varios en el mismo test.
		defer func() {
			if err := medida.guardar(filepath.Join(dir, fmt.Sprintf("auditoria-%03d.tsv", numeroPlay))); err != nil {
				t.Error(err)
			}
		}()
	}
	AMedida(w)
	c := w.Canvas()
	vistas := map[[32]byte]bool{}
	guardar := func(que string) {
		img := c.Capture()
		b, err := imagenPNG(img)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(b)
		if vistas[h] {
			return
		}
		vistas[h] = true
		numeroPlay++
		ruta := filepath.Join(dir, fmt.Sprintf("%03d-%s.png", numeroPlay, limpiar(que)))
		// La ruta es la de SYTUE_CAPTURAS_PLAY, que pone quien lanza el test.
		if err := os.WriteFile(ruta, b, 0o600); err != nil { //nolint:gosec // G703: ver arriba
			t.Fatal(err)
		}
		if medida != nil {
			medida.pantalla(c, img, filepath.Base(ruta))
		}
		// Y al lado, lo que se ha pintado y de qué color: para medir el color por pieza.
		if os.Getenv("SYTUE_CAPTURAS_VOLCADO") != "" {
			if err := Volcar(c, strings.TrimSuffix(ruta, ".png")+".json"); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Lo que carga en segundo plano (miniaturas, la primera página) llega por la red
	// del servicio falso: se le da un momento antes de la primera captura.
	esperar(time.Second)
	guardar("inicio")
	if os.Getenv("SYTUE_CAPTURAS_VOLCADO") != "" {
		numeroPlay++
		if err := VolcarEncima(c, filepath.Join(dir, fmt.Sprintf("%03d-encima.hover", numeroPlay))); err != nil {
			t.Fatal(err)
		}
	}
	// Y la misma pantalla desplazada, que en un teléfono es media app.
	if sc := primerDesplazable(c.Content()); sc != nil {
		sc.ScrollToOffset(fyne.NewPos(0, sc.Content.MinSize().Height/2))
		esperar(0)
		guardar("inicio-desplazada")
		sc.ScrollToTop()
	}
	var inf Informe
	vistos := map[string]bool{}
	for inf.Pulsados < tope {
		o, tp, clave := siguiente(c.Content(), vistos)
		if o == nil {
			break
		}
		vistos[clave] = true
		inf.Pulsados++
		antes := len(c.Overlays().List())
		que := describir(o)
		inf.Lista = append(inf.Lista, que) // hay pruebas que miran hasta dónde se llegó
		if pulsar(tp) != "" {
			quitarEncima(c, antes)
			continue
		}
		// Más que la entrada más larga (`DuracionHoja`, 220 ms): a medio camino, la hoja
		// sale con el borde doble y el texto fuera de su recorte.
		esperar(300 * time.Millisecond)
		guardar(que)
		if len(c.Overlays().List()) > antes {
			escape(c)
			quitarEncima(c, antes)
		}
	}
	return inf
}

func imagenPNG(img image.Image) ([]byte, error) {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// GuardarEscena retrata la ventana actual (ya a medida con AMedida) en `dir/<nombre>.png`.
func GuardarEscena(t testing.TB, w fyne.Window, dir, nombre string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // la ruta la pone SYTUE_CAPTURAS_PLAY
		t.Fatal(err)
	}
	fyne.DoAndWait(func() {})
	b, err := imagenPNG(w.Canvas().Capture())
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, nombre+".png")
	if err := os.WriteFile(ruta, b, 0o600); err != nil { //nolint:gosec // la ruta la pone SYTUE_CAPTURAS_PLAY
		t.Fatal(err)
	}
}

// AMedida pone la ventana al tamaño y la escala de las capturas: el teléfono de Google
// Play, o el «ancho» de `SYTUE_CAPTURAS_ANCHO`. Retratar empieza por aquí; una app cuyas
// imágenes llegan en segundo plano la llama antes, para tenerlas ya a esa medida.
func AMedida(w fyne.Window) {
	ancho, alto, escala := float32(anchoPlay), float32(altoPlay), float32(escalaPlay)
	if os.Getenv("SYTUE_CAPTURAS_ANCHO") != "" {
		// El «ancho» de `test/e2e/medidas-web.mjs`: 1280 × 800 a ×1, para poner cada
		// captura al lado de la de la web.
		ancho, alto, escala = 1280, 800, 1
	}
	// `SYTUE_CAPTURAS_MEDIDA=ANCHOxALTO@ESCALA` manda sobre las dos: son las medidas de la
	// App Store (apps/fyne/appstore/README.md), p. ej. `393x852@3` para el iPhone.
	if m := os.Getenv("SYTUE_CAPTURAS_MEDIDA"); m != "" {
		if n, err := fmt.Sscanf(m, "%fx%f@%f", &ancho, &alto, &escala); n != 3 || err != nil {
			panic("SYTUE_CAPTURAS_MEDIDA tiene que ser ANCHOxALTO@ESCALA y es «" + m + "»")
		}
	}
	if c, ok := w.Canvas().(interface{ SetScale(float32) }); ok {
		c.SetScale(escala)
	}
	w.Resize(fyne.NewSize(ancho, alto))
	fyne.DoAndWait(func() {})
}

func esperar(d time.Duration) {
	time.Sleep(d)
	fyne.DoAndWait(func() {})
}

// primerDesplazable es el primer Scroll vertical cuyo contenido no cabe.
func primerDesplazable(o fyne.CanvasObject) *container.Scroll {
	if o == nil || !o.Visible() {
		return nil
	}
	if sc, es := o.(*container.Scroll); es && sc.Direction != container.ScrollHorizontalOnly &&
		sc.Content != nil && sc.Content.MinSize().Height > sc.Size().Height*1.3 {
		return sc
	}
	for _, h := range hijos(o) {
		if sc := primerDesplazable(h); sc != nil {
			return sc
		}
	}
	return nil
}

// limpiar deja el texto pulsado como nombre de fichero: letras, cifras, `-` y `_`. Un `?`
// lo rechaza la subida de artefactos de Actions e ImageMagick lo toma por un comodín, y así
// se perdió entero el primer retrato del teléfono. Corta por runas: por octetos partía una
// tilde y el nombre dejaba de ser UTF-8.
func limpiar(s string) string {
	r := []rune(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, s))
	return string(r[:min(len(r), 60)])
}
