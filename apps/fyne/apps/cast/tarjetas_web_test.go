// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Las tarjetas de Cast que son el `Card` de la web, y las que no lo son (2026-12-13)
//
// Las islas de Cast meten sus formularios y paneles en `<Card class="… p-5">` (o `p-4`,
// o `p-4 sm:p-6`): la tarjeta de la casa, con sus colores en `.sytue-card` —`surface`,
// el filete `border-subtle`— y la sombra `xs`. El nativo pintaba todas esas con el
// `border` de un control y sin sombra, y además pintaba de tarjeta dos cosas que en la
// web no lo son: la visibilidad de Subir, que es un `<fieldset>` suelto sobre la página,
// y cada denuncia de la cola de moderación, un `<article>` con borde y sin fondo. La
// ficha de una persona con acceso, al revés: es `bg-surface` y salía del gris de la
// página.
//
// Los valores «Chromium» se midieron el 2026-12-13 con la hoja de Cast compilada con este
// árbol (`tailwindcss -i apps/cast/src/styles/app.css`, v4.3.3), con Card, ChoiceCard,
// Meter, Avatar, IconButton, Badge, Button y Skeleton del dist de @sytue/ui pintados con
// preact-render-to-string y las cadenas de clases de UploadApp.tsx, StudioApp.tsx,
// ManageApp.tsx, DesdeDrive.tsx, PeoplePicker.tsx, VisibilityPicker.tsx y
// ModerationApp.tsx, sobre `bg-bg` y bajo `data-cromo="papel"`, en Chromium 158 a
// deviceScaleFactor 1.
//
// Los ESPERADOS son la cuenta a mano desde colors.css: source-over en sRGB, canal a canal,
// redondeando solo al final, x + α·(tinta − x), con el alfa guardado en un byte como lo
// guarda el navegador (.09 → 23/255 = ,090196; .14 → 36/255 = ,141176; .04 → 10/255 =
// ,039216). Chromium se queda a uno o dos niveles en algún canal; la tolerancia es 4 en
// la suma de los tres, la de los guardianes del ERP y del Hub.
//
// Claro: bg #f5f7f8 (245,247,248), surface #ffffff, tinta de los bordes (15,29,32).
// Oscuro: bg #161b1d (22,27,29), surface #1d2224 (29,34,36), tinta (229,235,236).
// Sombra `xs` (theme.css, la misma en los dos temas): 0 1px 2px rgba(14,26,20,.04). En la
// primera fila bajo la tarjeta, la capa es la tarjeta bajada 1 px y desenfocada con
// σ = 2/2 = 1: el centro de esa fila queda 0,5 DENTRO de su canto, con una cobertura
// Φ(0,5) = ,6915, así que el alfa es ,039216 · ,6915 = ,027118.
//
//	border-subtle sobre surface
//	  claro   255 − ,090196·(240,226,223) = (233,35 234,62 234,89) → (233,235,235);
//	          Chromium (233,235,235)
//	  oscuro  (29,34,36) + ,090196·(200,201,200) = (47,04 52,13 54,04) → (47,52,54);
//	          Chromium (47,51,53)
//	border sobre surface (las rayas de «Mis directos», la ficha de una persona)
//	  claro   255 − ,141176·(240,226,223) = (221,12 223,09 223,52) → (221,223,224);
//	          Chromium (221,223,224)
//	  oscuro  (29,34,36) + ,141176·(200,201,200) = (57,24 62,38 64,24) → (57,62,64);
//	          Chromium (56,62,63)
//	border sobre bg (la denuncia)
//	  claro   (245,247,248) − ,141176·(230,218,216) = (212,53 216,22 217,51) →
//	          (213,216,218); Chromium (212,216,218)
//	  oscuro  (22,27,29) + ,141176·(207,208,207) = (51,22 56,36 58,22) → (51,56,58);
//	          Chromium (50,56,57)
//	sombra xs, primera fila bajo la tarjeta
//	  claro   (245,247,248) − ,027118·(231,221,228) = (238,74 241,01 241,82) →
//	          (239,241,242); Chromium (238,240,241)
//	  oscuro  (22,27,29) − ,027118·(8,1,9) = (21,78 26,97 28,76) → (22,27,29); Chromium
//	          (21,26,28). En oscuro no se ve: lo que se mira ahí es el borde.

// pixel es un punto con el color que pinta la web.
type pixel struct {
	que     string
	x, y    int
	r, g, b uint32
}

// tono es un color esperado, para escribir los puntos.
type tono [3]uint32

func (c tono) en(que string, x, y int) pixel { return pixel{que, x, y, c[0], c[1], c[2]} }

// comparar mira cada punto con la tolerancia de arriba.
func comparar(t *testing.T, caso string, img image.Image, ps ...pixel) {
	t.Helper()
	d := func(a, b uint32) uint32 { return max(a, b) - min(a, b) }
	for _, p := range ps {
		r, g, b, _ := img.At(p.x, p.y).RGBA()
		if d(r>>8, p.r)+d(g>>8, p.g)+d(b>>8, p.b) > 4 {
			t.Errorf("%s: %s en (%d,%d) pinta (%d,%d,%d); la web (%d,%d,%d)", caso, p.que, p.x, p.y, r>>8, g>>8, b>>8, p.r, p.g, p.b)
		}
	}
}

// orla es lo que la pieza queda separada del canto de la captura: deja ver la sombra.
const orla = 20

// sobre pinta `o` de `tam` a `orla` del canto, sobre el token `fondo`, y devuelve la
// captura. La ventana se cierra al acabar el test: quien llama puede medir posiciones.
func sobre(t *testing.T, v tema.Variante, fondo string, o fyne.CanvasObject, tam fyne.Size) image.Image {
	t.Helper()
	todo := fyne.NewSize(tam.Width+2*orla, tam.Height+2*orla)
	lienzo := canvas.NewRectangle(tema.Color(fondo, v))
	lienzo.Resize(todo)
	o.Move(fyne.NewPos(orla, orla))
	o.Resize(tam)
	w := test.NewTempWindow(t, &fyne.Container{Objects: []fyne.CanvasObject{lienzo, o}})
	w.SetPadded(false)
	w.Resize(todo)
	return w.Canvas().Capture()
}

// donde es la posición de `o` respecto de `raiz`, ya colocadas en una ventana.
func donde(raiz, o fyne.CanvasObject) fyne.Position {
	d := fyne.CurrentApp().Driver()
	return d.AbsolutePositionForObject(o).Subtract(d.AbsolutePositionForObject(raiz))
}

// parrafoCon es el primer ui.Parrafo de `o` con ese texto; nil si no hay.
func parrafoCon(o fyne.CanvasObject, texto string) *ui.Parrafo {
	var p *ui.Parrafo
	recorrer(o, func(x fyne.CanvasObject) {
		if q, ok := x.(*ui.Parrafo); ok && p == nil && q.Texto == texto {
			p = q
		}
	})
	return p
}

// tarjetasDe son los ui.Tarjeta de `o`, en orden.
func tarjetasDe(o fyne.CanvasObject) []*ui.Tarjeta {
	var ts []*ui.Tarjeta
	recorrer(o, func(x fyne.CanvasObject) {
		if c, ok := x.(*ui.Tarjeta); ok {
			ts = append(ts, c)
		}
	})
	return ts
}

// TestLosRecuadrosSonElCard: Recuadro y «Mis directos» son la tarjeta de la casa en los
// dos temas —`surface`, el filete `border-subtle` y la sombra `xs`— y no la caja plana
// con el `border` de un control que fueron. Y su relleno se cuenta desde el borde: con
// `p-5`, el título va a 21 del canto, en `text-base` (22 de renglón), y lo de debajo a su
// `gap-*`.
//
// Chromium, en `<Card class="flex flex-col gap-3 p-5">` de 604 (MisDirectos): el título
// en (21,21) y 562 de ancho, de 22; la lista en y = 55, de lado a lado por dentro del
// borde (x = 1, 602 de ancho); la raya entre filas, la última fila de la primera, a
// 54 de su arriba (y = 109) y sin pisar el borde de la tarjeta: en x = 0 y x = 603 de
// esa fila, (233,235,235) y (47,51,53). Lo de dentro de cada fila, a su `py-2.5`:
// (21,65) y (21,120); la tarjeta, 185 de alto. En `<Card class="p-5">` con `<form
// class="flex flex-col gap-4">` (Detalles): el título en (21,21) y el campo en y = 21 +
// 22 + 16 = 59. En `<Card class="flex flex-col gap-4 p-4 sm:p-5">` (Antes de subir) a
// 360: el título en (17,17) y la lista en y = 55; a 1280, (21,21) y 59. En `<Card
// class="p-4">` (la cuota de Subir), el medidor en (17,17).
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia con `go test -overlay`). Con el
// Recuadro y la tarjeta de «Mis directos» de antes, el borde pinta (221,223,224) en claro
// y (57,62,64) en oscuro, el de un control; bajo la tarjeta no hay sombra, (245,247,248);
// el título cae en (20,20) y mide 24, y el cuerpo en y = 56 (60 con `gap-4`). Por
// separado: la caja plana sola da el borde y la falta de sombra; la tarjeta `Plana`, solo
// la sombra; el relleno sin el borde, el título en (20,20) y 114 de alto; el título en
// `text-md`, 24 de renglón y el cuerpo en y = 57. En la revisión (mismo día), con la
// lista de «Mis directos» de antes, que restaba el `py-2.5` al `gap-3`: las filas en
// (21,55) y (21,110), la raya en y = 99 y 175 de alto; con la raya de canto a canto,
// el borde en esa fila pinta la raya, (221,223,224) y (57,62,64).
func TestLosRecuadrosSonElCard(t *testing.T) {
	for _, caso := range []struct {
		nombre                  string
		variante                tema.Variante
		relleno, subtil, sombra tono
		lienzo, raya            tono
	}{
		{"claro", tema.Claro, tono{255, 255, 255}, tono{233, 235, 235}, tono{239, 241, 242}, tono{245, 247, 248}, tono{221, 223, 224}},
		{"oscuro", tema.Oscuro, tono{29, 34, 36}, tono{47, 52, 54}, tono{22, 27, 29}, tono{22, 27, 29}, tono{57, 62, 64}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			conVariante(t, caso.variante)
			v := vistaDePrueba(t, caso.variante)

			// Recuadro con título: un cuerpo de 40 de alto.
			cuerpo := canvas.NewRectangle(tema.Color("surface", caso.variante))
			cuerpo.SetMinSize(fyne.NewSize(10, 40))
			r := Recuadro(v, "Detalles", cuerpo)
			const ancho = 604
			alto := ui.AltoA(r, ancho)
			img := sobre(t, caso.variante, "bg", r, fyne.NewSize(ancho, alto))
			// 21 + 22 + 12 + 40 + 21 = 116: el cuerpo, el título y su hueco dentro del
			// `p-5` y del borde.
			if alto != 116 {
				t.Errorf("el recuadro mide %v de alto; con `p-5`, borde, título de 22, `gap-3` y 40 de cuerpo tocaban 116", alto)
			}
			titulo := parrafoCon(r, "Detalles")
			if titulo == nil {
				t.Fatal("el recuadro no lleva su título")
			}
			if p, h := donde(r, titulo), titulo.Size().Height; p != fyne.NewPos(21, 21) || h != 22 {
				t.Errorf("el título cae en %v y mide %v de alto; la web, (21,21) y 22 (`text-base`)", p, h)
			}
			if p := donde(r, cuerpo); p != fyne.NewPos(21, 55) {
				t.Errorf("el cuerpo cae en %v; la web, (21,55): 21 + 22 + 12", p)
			}
			x0, y0, medio := orla, orla, orla+int(alto)/2
			comparar(t, "recuadro", img,
				caso.relleno.en("relleno", x0+ancho-8, medio),
				caso.subtil.en("borde izquierdo", x0, medio),
				caso.subtil.en("borde de arriba", x0+ancho/2, y0),
				caso.sombra.en("sombra, la fila de debajo", x0+ancho/2, y0+int(alto)),
				caso.lienzo.en("lienzo", x0+ancho/2, y0+int(alto)+8),
			)

			// RecuadroCon con `p-4` y `gap-4`: el título a 17 y el cuerpo a 17 + 22 + 16.
			otro := canvas.NewRectangle(tema.Color("surface", caso.variante))
			otro.SetMinSize(fyne.NewSize(10, 40))
			r4 := RecuadroCon(v, tema.Espacio(4), tema.Espacio(4), "Antes de subir", otro)
			sobre(t, caso.variante, "bg", r4, fyne.NewSize(ancho, ui.AltoA(r4, ancho)))
			if p := donde(r4, parrafoCon(r4, "Antes de subir")); p != fyne.NewPos(17, 17) {
				t.Errorf("con `p-4`, el título cae en %v; la web, (17,17)", p)
			}
			if p := donde(r4, otro); p != fyne.NewPos(17, 55) {
				t.Errorf("con `p-4 gap-4`, el cuerpo cae en %v; la web, (17,55)", p)
			}

			// «Mis directos» con dos filas.
			ds := []api.CastVideo{directoDePrueba(), directoDePrueba()}
			ds[1].ID, ds[1].Title = "otro", "Otro directo"
			md := tarjetaDirectos(v, Emitir{Directos: ds})
			altoMD := ui.AltoA(md, ancho)
			img = sobre(t, caso.variante, "bg", md, fyne.NewSize(ancho, altoMD))
			tit := parrafoCon(md, v.Traduce("studio.lives.title"))
			if p, h := donde(md, tit), tit.Size().Height; p != fyne.NewPos(21, 21) || h != 22 {
				t.Errorf("«Mis directos»: el título cae en %v y mide %v; la web, (21,21) y 22", p, h)
			}
			// La raya entre las dos filas: el tercer objeto de la lista es la de la
			// segunda fila (la primera va escondida).
			objs := md.(*fyne.Container).Objects
			raya := objs[4]
			pr := donde(md, raya)
			// 21 + 22 + 12 = 55 arriba de la lista; la primera fila, 10 + 34 + 10 y su raya
			// (la última de ella, en 55 + 54 = 109); la segunda, en 110 + 10; y abajo,
			// 120 + 34 + 10 + 21 = 185.
			if f1, f2 := donde(md, objs[3]), donde(md, objs[5]); f1 != fyne.NewPos(21, 65) || f2 != fyne.NewPos(21, 120) {
				t.Errorf("«Mis directos»: las filas caen en %v y %v; la web, (21,65) y (21,120)", f1, f2)
			}
			if pr != fyne.NewPos(1, 109) || raya.Size() != fyne.NewSize(602, 1) || altoMD != 185 {
				t.Errorf("«Mis directos»: la raya cae en %v y mide %v, y la tarjeta %v de alto; la web, (1,109), 602×1 y 185", pr, raya.Size(), altoMD)
			}
			medioMD := orla + int(altoMD)/2
			comparar(t, "«Mis directos»", img,
				caso.relleno.en("relleno", orla+ancho-8, orla+int(pr.Y)-6),
				caso.subtil.en("borde izquierdo", orla, medioMD),
				caso.subtil.en("borde izquierdo, en la fila de la raya", orla, orla+int(pr.Y)),
				caso.subtil.en("borde derecho, en la fila de la raya", orla+ancho-1, orla+int(pr.Y)),
				caso.raya.en("raya, junto al borde izquierdo", orla+1, orla+int(pr.Y)),
				caso.raya.en("raya, junto al borde derecho", orla+ancho-2, orla+int(pr.Y)),
				caso.sombra.en("sombra, la fila de debajo", orla+ancho/2, orla+int(altoMD)),
			)
		})
	}
}

// tituloYCuerpo son, en la tarjeta de título `texto`, el título, lo que va debajo y la
// tarjeta entera: la pila de RecuadroCon y el contenedor que la lleva. nil si no está.
func tituloYCuerpo(raiz fyne.CanvasObject, texto string) (titulo *ui.Parrafo, cuerpo, tarjeta fyne.CanvasObject) {
	if titulo = parrafoCon(raiz, texto); titulo == nil {
		return nil, nil, nil
	}
	var pila fyne.CanvasObject
	recorrer(raiz, func(x fyne.CanvasObject) {
		if c, ok := x.(*fyne.Container); ok && pila == nil && len(c.Objects) == 2 && c.Objects[0] == fyne.CanvasObject(titulo) {
			pila, cuerpo = c, c.Objects[1]
		}
	})
	recorrer(raiz, func(x fyne.CanvasObject) {
		if c, ok := x.(*fyne.Container); ok && pila != nil && tarjeta == nil && len(c.Objects) > 1 && c.Objects[len(c.Objects)-1] == pila {
			tarjeta = c
		}
	})
	return titulo, cuerpo, tarjeta
}

// TestLosTitulosDeCastVanASuGap: cada tarjeta con título de Gestionar, Emitir y Subir
// lleva el `p-*` y el `gap-*` de SU `<Card>`, que no son siempre los de Recuadro. Con
// `p-5`, el título a (21,21) de la tarjeta; y lo de debajo, a 22 + 16 = 38 de él con
// `gap-4` (Detalles, Emitir aquí, OBS, Programar y Antes de subir) y a 22 + 12 = 34 con
// `gap-3` (Póster y Opciones).
//
// Chromium: `<Card class="p-5">` con `<form class="flex flex-col gap-4">` y `<Card
// class="flex flex-col gap-4 p-5">`, el título en (21,21) y lo siguiente en y = 59; `<Card
// class="flex flex-col gap-3 p-5">`, en y = 55; `<Card class="flex flex-col gap-4 p-4
// sm:p-5">` a 1280, (21,21) y 59.
//
// VISTO EN ROJO (2026-12-13, revisión, cada mutante con `go test -overlay`): con Detalles,
// OBS o Antes de subir en el `gap-3` de Recuadro, lo de debajo a 34; con el Póster en
// `gap-4`, a 38; con Detalles en `p-4`, el título en (17,17).
func TestLosTitulosDeCastVanASuGap(t *testing.T) {
	conVariante(t, tema.Claro)
	v := vistaDePrueba(t, tema.Claro)
	gestionar, _ := pantallaDe(t, "gestionar", v)
	emitir, _ := pantallaDe(t, "emitir", v)
	antes := antesDeSubir(v, Subir{Preparados: []Preparado{{Clave: 1, Nombre: "entrevista.mp4", Tamano: 1 << 20}}})
	for _, c := range []struct {
		raiz  fyne.CanvasObject
		clave string
		gap   float32
	}{
		{gestionar, "manage.details", 16},
		{gestionar, "manage.poster", 12},
		{gestionar, "manage.options", 12},
		{emitir, "studio.browser.title", 16},
		{emitir, "studio.obs.title", 16},
		{emitir, "studio.schedule.title", 16},
		{antes, "upload.prepare.title", 16},
	} {
		// Una ventana por pantalla y medida en el acto: el driver de pruebas solo sitúa
		// lo que está en la última ventana que se abrió.
		w := test.NewTempWindow(t, c.raiz)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(ventanaAncho, 3000))
		titulo, cuerpo, tarjeta := tituloYCuerpo(c.raiz, v.Traduce(c.clave))
		if tarjeta == nil {
			t.Errorf("%s: no está, o no es una tarjeta con título", c.clave)
			continue
		}
		if p := donde(tarjeta, titulo); p != fyne.NewPos(21, 21) {
			t.Errorf("%s: el título cae en %v de su tarjeta; la web, (21,21)", c.clave, p)
		}
		if d := donde(tarjeta, cuerpo).Y - donde(tarjeta, titulo).Y; d != 22+c.gap {
			t.Errorf("%s: lo de debajo cae a %v del título; la web, a 22 + %v", c.clave, d, c.gap)
		}
	}
}

// TestLaColumnaDeSubirEsLaDeLaWeb: la columna lateral de Subir es la de UploadApp.tsx. La
// cuota va en un `<Card class="p-4">` SIN título —el rótulo es el del medidor; con el
// recuadro titulado salía «Almacenamiento» dos veces—, y la visibilidad no va en
// ninguna tarjeta: el VisibilityPicker está suelto en el `<aside>`, sobre la página, con
// su leyenda `upload.defaultVisibility` (`text-sm font-semibold mb-1.5`).
//
// Chromium, columna de 320 a 1280: la tarjeta de la cuota en y = 48 con 84 de alto, el
// medidor (50 de alto) a (17,17) de su canto; la leyenda en y = 156 = 48 + 84 + 24 (`gap-6`), de 18;
// la primera ChoiceCard en y = 180 = 156 + 18 + 6: el `gap-2` del fieldset no cuenta
// para una `<legend>`. Detrás de la leyenda, la página: (245,247,248) en claro y
// (22,27,29) en oscuro. Y con la cuota que no se pudo leer, `text-text-muted text-sm`;
// mientras llega, `<ProgressBar>` sin valor.
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia con `go test -overlay`). Con la
// columna de antes (ya con la tarjeta nueva): dos tarjetas; la leyenda dice «Quién
// puede verlo»; «Almacenamiento» de título sobre el medidor, que cae a (21,55) de su
// canto, y la tarjeta de 126 en vez de 84; la leyenda a 79 de ella, con el `surface` del
// recuadro detrás: (255,255,255) y (29,34,36). Con la piezas.go de antes, ninguna
// ui.Tarjeta. Con la cuota en `p-5`, el medidor a (21,21) y 92 de alto. Con el fallo en
// `danger-text` y la carga en esqueleto, como antes, fallan los dos últimos. Con 8 más
// bajo la leyenda (el `gap-2` contado), la ChoiceCard a 32.
func TestLaColumnaDeSubirEsLaDeLaWeb(t *testing.T) {
	for _, caso := range []struct {
		nombre   string
		variante tema.Variante
		pagina   tono
	}{
		{"claro", tema.Claro, tono{245, 247, 248}},
		{"oscuro", tema.Oscuro, tono{22, 27, 29}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			conVariante(t, caso.variante)
			v := vistaDePrueba(t, caso.variante)
			q := api.CastQuota{UsedBytes: 1 << 30, LimitBytes: 10 << 30, CastBytes: 1 << 29}
			p := PantallaSubir(v, Subir{Cuota: &q, Visibilidad: api.CastOrg})
			w := test.NewTempWindow(t, p)
			w.SetPadded(false)
			w.Resize(fyne.NewSize(ventanaAncho, 1000))
			img := w.Canvas().Capture()

			ts := tarjetasDe(p)
			if len(ts) == 0 {
				t.Fatal("la columna no lleva ninguna tarjeta; la web, la de la cuota")
			}
			if len(ts) != 1 {
				t.Errorf("la columna lleva %d tarjetas; la web, una: la de la cuota", len(ts))
			}
			cuota := ts[0]
			var medidor *ui.Medidor
			var eleccion *ui.TarjetaEleccion
			var leyenda fyne.CanvasObject
			recorrer(p, func(x fyne.CanvasObject) {
				switch y := x.(type) {
				case *ui.Medidor:
					medidor = y
				case *ui.TarjetaEleccion:
					if eleccion == nil {
						eleccion = y
					}
				case *fyne.Container:
					if len(y.Objects) == 1 {
						if tx, ok := y.Objects[0].(*canvas.Text); ok && (tx.Text == v.Traduce("upload.defaultVisibility") || tx.Text == v.Traduce("visibility.label")) {
							leyenda = y
							if tx.Text != v.Traduce("upload.defaultVisibility") {
								t.Errorf("la leyenda dice %q; la web, %q", tx.Text, v.Traduce("upload.defaultVisibility"))
							}
						}
					}
				}
			})
			if medidor == nil || eleccion == nil || leyenda == nil {
				t.Fatalf("falta algo: medidor %v, ChoiceCard %v, leyenda %v", medidor != nil, eleccion != nil, leyenda != nil)
			}
			if parrafoCon(p, v.Traduce("upload.quota")) != nil {
				t.Error("la cuota lleva un título «Almacenamiento» encima del medidor, que ya lo dice")
			}
			pc := donde(p, cuota)
			if d := donde(p, medidor).Subtract(pc); d != fyne.NewPos(17, 17) {
				t.Errorf("el medidor cae a %v del canto de su tarjeta; la web, (17,17): `p-4` y el borde", d)
			}
			if h, quiero := cuota.Size().Height, medidor.Size().Height+34; h != quiero {
				t.Errorf("la tarjeta de la cuota mide %v; la web, el medidor y 2·17: %v", h, quiero)
			}
			abajo := pc.Y + cuota.Size().Height
			yl := donde(p, leyenda).Y
			if yl != abajo+24 || leyenda.Size().Height != 18 {
				t.Errorf("la leyenda cae a %v de la cuota y mide %v; la web, a 24 (`gap-6`) y 18", yl-abajo, leyenda.Size().Height)
			}
			if ye := donde(p, eleccion).Y; ye != yl+24 {
				t.Errorf("la primera ChoiceCard cae a %v de la leyenda; la web, a 24 (18 + `mb-1.5`)", ye-yl)
			}
			x := int(pc.X + cuota.Size().Width - 10)
			comparar(t, "subir", img,
				caso.pagina.en("detrás de la leyenda", x, int(yl)+9),
				caso.pagina.en("entre la cuota y la leyenda", x, int(abajo)+12),
			)

			// Sin cuota: el aviso en `text-muted`; mientras llega, la barra sin valor.
			fallo := PantallaSubir(v, Subir{ErrorCuota: true, Visibilidad: api.CastOrg})
			if a := parrafoCon(fallo, v.Traduce("upload.quotaError")); a == nil || a.Tinta != tema.Color("text-muted", caso.variante) {
				t.Errorf("el fallo de la cuota no va en `text-muted`: %v", a)
			}
			var barra *ui.BarraProgreso
			recorrer(PantallaSubir(v, Subir{Visibilidad: api.CastOrg}), func(x fyne.CanvasObject) {
				if b, ok := x.(*ui.BarraProgreso); ok {
					barra = b
				}
			})
			if barra == nil || barra.Fraccion >= 0 || barra.Rotulo != v.Traduce("upload.quota") {
				t.Errorf("mientras llega la cuota tocaba la ProgressBar sin valor con su rótulo: %+v", barra)
			}
		})
	}
}

// TestLaDenunciaVaSobreLaHoja: cada denuncia de la cola es un `<article class="border-border
// rounded-md border px-4 py-3">` sin fondo en una `<ul>` sin fondo: deja ver la página, y
// su borde se compone sobre ella. Fue una tarjeta `surface`.
//
// Chromium: dentro, (245,247,248) en claro y (22,27,29) en oscuro, la página; el borde,
// (212,216,218) y (50,56,57).
//
// VISTO EN ROJO (2026-12-13, con la moderacion.go de antes y `go test -overlay`): dentro
// pinta (255,255,255) y (29,34,36); el borde, (221,223,224) y (57,62,64).
func TestLaDenunciaVaSobreLaHoja(t *testing.T) {
	for _, caso := range []struct {
		nombre        string
		variante      tema.Variante
		dentro, borde tono
	}{
		{"claro", tema.Claro, tono{245, 247, 248}, tono{213, 216, 218}},
		{"oscuro", tema.Oscuro, tono{22, 27, 29}, tono{51, 56, 58}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			conVariante(t, caso.variante)
			v := vistaDePrueba(t, caso.variante)
			r := api.CastReport{ID: "d1", Kind: api.CastReportVideo, Reason: "spam", TargetName: "Un vídeo", CreatedAt: ahoraFijo}
			f := fichaDenuncia(v, r, Moderacion{})
			const ancho = 604
			alto := ui.AltoA(f, ancho)
			img := sobre(t, caso.variante, "bg", f, fyne.NewSize(ancho, alto))
			medio := orla + int(alto)/2
			comparar(t, "denuncia", img,
				caso.dentro.en("dentro", orla+ancho-8, medio),
				caso.borde.en("borde izquierdo", orla, medio),
				caso.borde.en("borde derecho", orla+ancho-1, medio),
			)
		})
	}
}

// TestLaFichaDeUnaPersonaEsLaDeLaWeb: la ficha de quien tiene acceso es el `<li>` de
// PeoplePicker.tsx: `bg-surface` con su `border-border`, `gap-2`, `py-1 pr-1 pl-1.5`, el
// avatar `xs`, el nombre en `text-sm`, el «@usuario» APARTE en `text-xs text-subtle` y el
// aspa de 24. Va dentro de la tarjeta blanca de la visibilidad, así que se pinta sobre
// `surface`.
//
// Chromium, «Ana Pérez» y «@ana»: la ficha mide 34 de alto; el avatar en (7,5), de 24; el
// nombre en (39,8), de 18; el usuario a 8 del nombre y en y = 9, de 16; el aspa a 5 del
// canto derecho y en y = 5, de 24. Relleno (255,255,255) y (29,34,36); borde
// (221,223,224) y (56,62,63).
//
// VISTO EN ROJO (2026-12-13, cada mutante en una copia con `go test -overlay`). Con la
// ficha de antes: mide 28 —24 + 2·2— y no lleva ningún ui.Rotulo (nombre y usuario iban
// en un solo texto `xs`, «Ana Pérez · @ana»). Con su relleno de antes (`pl-1 pr-1
// py-0.5`, sin el borde): 28 de alto, el avatar en (4,2), el nombre en (36,5), el
// usuario en y = 6 y el aspa en y = 2. Con su `bg` de antes: el relleno (245,247,248) y
// (22,27,29), y el borde compuesto encima, (213,216,218) y (51,56,58).
func TestLaFichaDeUnaPersonaEsLaDeLaWeb(t *testing.T) {
	for _, caso := range []struct {
		nombre         string
		variante       tema.Variante
		relleno, borde tono
	}{
		{"claro", tema.Claro, tono{255, 255, 255}, tono{221, 223, 224}},
		{"oscuro", tema.Oscuro, tono{29, 34, 36}, tono{57, 62, 64}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			conVariante(t, caso.variante)
			v := vistaDePrueba(t, caso.variante)
			f := fichaPersona(v, api.CastPerson{UserID: "u1", Name: "Ana Pérez", Username: "ana"}, nil)
			tam := f.MinSize()
			img := sobre(t, caso.variante, "surface", f, tam)
			if tam.Height != 34 {
				t.Errorf("la ficha mide %v de alto; la web, 34: 24 + 2·(4 + 1)", tam.Height)
			}
			var rotulos []*ui.Rotulo
			var avatar *ui.Avatar
			var aspa *ui.BotonIcono
			recorrer(f, func(x fyne.CanvasObject) {
				switch y := x.(type) {
				case *ui.Rotulo:
					rotulos = append(rotulos, y)
				case *ui.Avatar:
					avatar = y
				case *ui.BotonIcono:
					aspa = y
				}
			})
			if len(rotulos) != 2 || avatar == nil || aspa == nil {
				t.Fatalf("la ficha lleva %d textos, avatar %v y aspa %v; la web, el nombre y el usuario aparte, el avatar y el aspa", len(rotulos), avatar != nil, aspa != nil)
			}
			nombre, usuario := rotulos[0], rotulos[1]
			if nombre.Texto != "Ana Pérez" || nombre.Escalon != tema.TextoSM || nombre.Token != "text" || nombre.Peso != ui.Normal {
				t.Errorf("el nombre es %q en %v, %v y %q; la web, «Ana Pérez» en `text-sm` normal y `text`", nombre.Texto, nombre.Escalon, nombre.Peso, nombre.Token)
			}
			if usuario.Texto != "@ana" || usuario.Escalon != tema.TextoXS || usuario.Token != "text-subtle" {
				t.Errorf("el usuario es %q en %v y %q; la web, «@ana» en `text-xs text-subtle`", usuario.Texto, usuario.Escalon, usuario.Token)
			}
			if p, s := donde(f, avatar), avatar.Size(); p != fyne.NewPos(7, 5) || s != fyne.NewSquareSize(24) {
				t.Errorf("el avatar cae en %v y mide %v; la web, (7,5) y 24", p, s)
			}
			pn := donde(f, nombre)
			if pn != fyne.NewPos(39, 8) || nombre.Size().Height != 18 {
				t.Errorf("el nombre cae en %v y mide %v de alto; la web, (39,8) y 18", pn, nombre.Size().Height)
			}
			if pu := donde(f, usuario); pu != fyne.NewPos(pn.X+nombre.Size().Width+8, 9) {
				t.Errorf("el usuario cae en %v; la web, a 8 del nombre y en y = 9: %v", pu, fyne.NewPos(pn.X+nombre.Size().Width+8, 9))
			}
			if p, s := donde(f, aspa), aspa.Size(); p != fyne.NewPos(tam.Width-5-24, 5) || s != fyne.NewSquareSize(24) || aspa.TamIcono != 14 {
				t.Errorf("el aspa cae en %v, mide %v y su glifo %v; la web, a 5 del canto derecho, 24 y 14", p, s, aspa.TamIcono)
			}
			comparar(t, "ficha", img,
				caso.relleno.en("relleno", orla+3, orla+3),
				caso.borde.en("borde izquierdo", orla, orla+17),
				caso.borde.en("borde de arriba", orla+int(tam.Width)/2, orla),
			)
		})
	}
}

// TestLosRellenosDeLaWebCambianEnSM: dos tarjetas de Cast tienen un relleno por debajo
// de `sm` y otro desde ahí. «Antes de subir» es `p-4 sm:p-5`, y el fichero de Drive,
// `p-4 sm:p-6`; con el borde, el título y la cabecera del fichero van a 17 del canto en
// un teléfono, y a 21 y 25 en el escritorio. El nombre del fichero va después de su
// marca de 32 y del `gap-3`: a 17 + 32 + 12 = 61, y 25 + 44 = 69.
//
// Chromium: en `<Card class="p-4 sm:p-6">` a 1280, el primer hijo en (25,25); con
// `p-4`, en (17,17). En `<Card class="gap-4 p-4 sm:p-5">`, el título en (21,21) a 1280 y
// en (17,17) a 360. El corte es `width >= 40rem`: a 640 ya son (21,21) y el fichero en
// (69,25); a 639, todavía (17,17) y (61,17).
//
// VISTO EN ROJO (2026-12-13, rellenoDesdeSM devolviendo siempre la base, con `go test
// -overlay`): a 1280, el título de «Antes de subir» en (17,17) y el fichero en (61,17).
// Con el `p-5` fijo de antes de RecuadroCon, (20,20) en los dos anchos. En la revisión,
// con el corte en `>` en vez de `>=`: a 640, (17,17) y (61,17).
func TestLosRellenosDeLaWebCambianEnSM(t *testing.T) {
	conVariante(t, tema.Claro)
	for _, c := range []struct {
		ventana        float32
		antes, deDrive fyne.Position
	}{
		{1280, fyne.NewPos(21, 21), fyne.NewPos(69, 25)},
		{640, fyne.NewPos(21, 21), fyne.NewPos(69, 25)},
		{639, fyne.NewPos(17, 17), fyne.NewPos(61, 17)},
		{360, fyne.NewPos(17, 17), fyne.NewPos(61, 17)},
	} {
		v := vistaDePrueba(t, tema.Claro)
		v.Ventana = c.ventana
		a := antesDeSubir(v, Subir{Preparados: []Preparado{{Clave: 1, Nombre: "entrevista.mp4", Tamano: 1 << 20}}})
		sobre(t, tema.Claro, "bg", a, fyne.NewSize(320, ui.AltoA(a, 320)))
		if p := donde(a, parrafoCon(a, v.Traduce("upload.prepare.title"))); p != c.antes {
			t.Errorf("a %v, el título de «Antes de subir» cae en %v; la web, %v", c.ventana, p, c.antes)
		}
		f := formularioDrive(v, DesdeDrive{
			Fichero: &api.CastDriveFile{FileID: "f1", Name: "entrevista.mp4", SizeBytes: 1 << 20, ContentType: "video/mp4"},
			Titulo:  ui.NuevaEntrada(""), Visibilidad: api.CastOrg,
		})
		sobre(t, tema.Claro, "bg", f, fyne.NewSize(c.ventana-48, ui.AltoA(f, c.ventana-48)))
		ts := tarjetasDe(f)
		if len(ts) == 0 {
			t.Fatalf("a %v, el fichero de Drive no va en una tarjeta", c.ventana)
		}
		if p := donde(ts[0], parrafoCon(f, "entrevista.mp4")); p != c.deDrive {
			t.Errorf("a %v, el fichero de Drive cae en %v de su tarjeta; la web, %v", c.ventana, p, c.deDrive)
		}
	}
}
