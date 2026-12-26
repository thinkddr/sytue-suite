// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	fcanvas "fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// Lo que la web pinta sobre papel blanco en los DOS temas sin ser la cuadrícula: el filo de
// lo inmovilizado en las celdas (`--editor-grid-edge`) y la tarjeta del gráfico y la de la
// segmentación (`.sytue-papel`), las dos en superficie-hoja.css.
//
// Los números van escritos a mano con la cuenta del navegador —fondo + α·(tinta − fondo),
// por canal, en sRGB, con el alfa en un byte como lo guarda Chromium— y los escalones de
// colors.css, y no salen de `papelCrudo` ni de `colorPapel`: si salieran, la prueba se
// comprobaría a sí misma. Cada uno se contrastó en Chromium con el marcado de SheetCanvas
// (volcado con happy-dom) y el CSS de @sytue/ui, editor.css y superficie-hoja.css cargados.
//
// Los escalones que entran en las cuentas, los mismos en claro y en oscuro:
//
//	accent-800  #1a3541 = (26, 53, 65)    primary-500 #1a9aa3 = (26, 154, 163)
//	neutral-0   #ffffff                   neutral-100 #f0f2f3 = (240, 242, 243)
//	neutral-500 #546569 = (84, 101, 105)  neutral-600 #43555a = (67, 85, 90)
var (
	// tintaPapel es `text`, accent-800 tal cual.
	tintaPapel = color.NRGBA{R: 26, G: 53, B: 65, A: 255}
	// atenuadaPapel es `text-muted`, neutral-600.
	atenuadaPapel = color.NRGBA{R: 67, G: 85, B: 90, A: 255}
	// sutilPapel es `text-subtle`, neutral-500.
	sutilPapel = color.NRGBA{R: 84, G: 101, B: 105, A: 255}
	// pasoPapel es `bg-subtle`, neutral-100.
	pasoPapel = color.NRGBA{R: 240, G: 242, B: 243, A: 255}
	// bordePapel es `border`, accent-800 al 12 % sobre el blanco de la tarjeta:
	//
	//	0,12·255 = 30,6 → α = 31/255 = 0,1216
	//	255 + 0,1216·(26 − 255) = 227,16
	//	255 + 0,1216·(53 − 255) = 230,44
	//	255 + 0,1216·(65 − 255) = 231,90   → (227, 230, 232)
	//
	// Chromium: (227, 230, 232) el borde, la línea de la cabecera, la de la leyenda y la del
	// pie, en claro y en oscuro.
	bordePapel = color.NRGBA{R: 227, G: 230, B: 232, A: 255}
	// elegidaPapel es `selected`, primary-500 al 10 % sobre el blanco de la tarjeta:
	//
	//	0,10·255 = 25,5 → α = 26/255 = 0,1020
	//	255 + 0,1020·(26 − 255)  = 231,65
	//	255 + 0,1020·(154 − 255) = 244,70
	//	255 + 0,1020·(163 − 255) = 245,62  → (232, 245, 246)
	//
	// Chromium: (232, 245, 246) en claro y en oscuro.
	elegidaPapel = color.NRGBA{R: 232, G: 245, B: 246, A: 255}
	// apagadaGrafico es `MUTED`, CONTENT_PALETTE[1] = #475569: la de los rótulos del gráfico
	// y de su editor, fija.
	apagadaGrafico = color.NRGBA{R: 71, G: 85, B: 105, A: 255}
	blanco         = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	// grisDeFondo va debajo de las tarjetas: sobre el blanco de `pinta`, una tarjeta que no
	// pintara su superficie saldría blanca igual.
	grisDeFondo = color.NRGBA{R: 90, G: 90, B: 90, A: 255}
)

// TestLosRolesDelPapelSonLosDeSuHoja compara `rolesPapel` con `.sytue-papel`: el mismo
// juego de roles, cada uno del mismo escalón y con el mismo porcentaje. Y que el filo de las
// celdas siga siendo su `border-strong` y que SheetCanvas se lo ponga a las celdas.
func TestLosRolesDelPapelSonLosDeSuHoja(t *testing.T) {
	hoja := webref.Read(t, "apps/frontend/packages/office/src/editor/sheets/superficie-hoja.css")
	_, bloque, ok := strings.Cut(hoja, ".sytue-papel {")
	if !ok {
		t.Fatal("superficie-hoja.css ya no tiene el bloque `.sytue-papel`")
	}
	bloque, _, _ = strings.Cut(bloque, "}")
	decl := regexp.MustCompile(`--sytue-([a-z-]+):\s*([^;]+);`).FindAllStringSubmatch(bloque, -1)
	escalon := regexp.MustCompile(`^var\(--sytue-([a-z0-9-]+)\)$`)
	mezcla := regexp.MustCompile(`^color-mix\(in srgb, var\(--sytue-([a-z0-9-]+)\) (\d+)%, transparent\)$`)
	vistos := map[string]bool{}
	for _, d := range decl {
		rol, valor := d[1], strings.TrimSpace(d[2])
		vistos[rol] = true
		quiero, ok := rolesPapel[rol]
		if !ok {
			t.Errorf("`.sytue-papel` fija `--sytue-%s` y `rolesPapel` no lo tiene", rol)
			continue
		}
		var paleta string
		var alfa float64
		if m := escalon.FindStringSubmatch(valor); m != nil {
			paleta, alfa = m[1], 1
		} else if m := mezcla.FindStringSubmatch(valor); m != nil {
			n, _ := strconv.Atoi(m[2])
			paleta, alfa = m[1], float64(n)/100
		} else {
			t.Errorf("`--sytue-%s: %s` no es un escalón ni una mezcla con transparente", rol, valor)
			continue
		}
		if paleta != quiero.paleta || alfa != quiero.alfa {
			t.Errorf("`--sytue-%s` es %s al %v y `rolesPapel` dice %s al %v", rol, paleta, alfa, quiero.paleta, quiero.alfa)
		}
	}
	for rol := range rolesPapel {
		if !vistos[rol] {
			t.Errorf("`rolesPapel` tiene %q y `.sytue-papel` no lo fija", rol)
		}
	}
	if len(decl) == 0 {
		t.Fatal("no se ha leído ningún rol de `.sytue-papel`")
	}

	if !strings.Contains(hoja, "--editor-grid-edge: color-mix(in srgb, var(--sytue-accent-800) 54%, transparent);") {
		t.Error("`--editor-grid-edge` ya no es el `border-strong` del papel: revisar el `filo` del pintor")
	}
	lienzo := webref.Read(t, lienzoWeb)
	for _, clase := range []string{"'border-r-[var(--editor-grid-edge)]'", "' border-b-[var(--editor-grid-edge)]'"} {
		if !strings.Contains(lienzo, clase) {
			t.Errorf("SheetCanvas.tsx ya no pone %s en las celdas del filo", clase)
		}
	}

	// Los escalones de las cuentas a mano de este fichero.
	paleta := webref.Read(t, "branding/tokens/colors.css")
	for _, c := range []struct {
		nombre string
		color  color.NRGBA
	}{
		{"--sytue-neutral-0", blanco},
		{"--sytue-neutral-100", pasoPapel},
		{"--sytue-neutral-500", sutilPapel},
		{"--sytue-neutral-600", atenuadaPapel},
		{"--sytue-accent-800", tintaPapel},
		{"--sytue-primary-500", color.NRGBA{R: 26, G: 154, B: 163, A: 255}},
	} {
		if got := hexCSS(t, paleta, c.nombre); got != c.color {
			t.Errorf("%s es %v: revisar las cuentas de papel_test.go, hechas con %v", c.nombre, got, c.color)
		}
	}
}

// TestElFiloDeLasCeldasEsTintaDePapel: el `border-r` de la última columna inmovilizada y el
// `border-b` de la última fila, en las CELDAS, son `--editor-grid-edge` —accent-800 al
// 54 %— en los dos temas, compuestos sobre el fondo de la celda como la cuadrícula:
//
//	0,54·255 = 137,7 → α = 138/255 = 0,5412
//	sobre el blanco: 255 + 0,5412·(26 − 255) = 131,07
//	                 255 + 0,5412·(53 − 255) = 145,68
//	                 255 + 0,5412·(65 − 255) = 152,18   → (131, 146, 152)
//	sobre #FEF08A:   254 + 0,5412·(26 − 254) = 130,61
//	                 240 + 0,5412·(53 − 240) = 138,80
//	                 138 + 0,5412·(65 − 138) =  98,49   → (131, 139, 98)
//
// Chromium, igual en claro y en oscuro: (131, 146, 152) en las celdas de la fila
// inmovilizada, (130, 145, 151) en las de una fila que se desplaza, y (130, 138, 98) sobre
// el amarillo. Antes del arreglo la web pintaba el `border-strong` del tema: (130, 137, 139)
// en claro y (244, 247, 247) en oscuro, un filo que no se veía.
//
// VISTO EN ROJO (2026-12-13) con el `tema.Color("border-strong")` de antes: (130, 137, 139)
// en claro y (113, 118, 120) en oscuro, también sobre el amarillo; con la tinta de papel
// aplanada sobre el blanco, (131, 146, 152) también sobre el amarillo; con el
// `border-strong` crudo del tema, (245, 247, 247) en oscuro —el filo invisible de la web— y
// (129, 130, 83) sobre el amarillo en claro; y con uno solo de los dos filos arreglado, el
// otro.
func TestElFiloDeLasCeldasEsTintaDePapel(t *testing.T) {
	filo := color.NRGBA{R: 131, G: 146, B: 152, A: 255}
	filoAmarillo := color.NRGBA{R: 131, G: 139, B: 98, A: 255}
	for _, modo := range []string{"claro", "oscuro"} {
		conModo(t, modo)
		// Las columnas A y B y la fila 1 inmovilizadas, B3 en amarillo y la selección lejos,
		// en E8: el marco de la celda ancla tapa sus dos últimos píxeles.
		r := rejillaDePrueba(500, 260)
		r.L.Fijar(2, 1)
		r.L.CambiarEstilo(conRelleno("#FEF08A"), 1, 2, 1, 2)
		r.Seleccionar(4, 7, false)
		img := pinta(t, 500, 260, r)
		xFilo := AnchoCabecera + 2*AnchoCelda - 0.5 // el último píxel de B
		yFilo := AltoCelda + AltoCelda - 0.5        // el último píxel de la fila 1
		for _, c := range []struct {
			que    string
			x, y   float32
			quiero color.NRGBA
		}{
			{"el filo derecho de B2", xFilo, 2*AltoCelda + AltoCelda/2, filo},
			{"el filo de abajo de C1", AnchoCabecera + 2*AnchoCelda + AnchoCelda/2, yFilo, filo},
			{"el filo de abajo de A1", AnchoCabecera + AnchoCelda/2, yFilo, filo},
			{"el filo derecho de B3, en amarillo", xFilo, 3*AltoCelda + AltoCelda/2, filoAmarillo},
		} {
			if got := px(img, c.x, c.y); !cerca(got, c.quiero) {
				t.Errorf("%s: %s pinta %v y en la web %v", modo, c.que, got, c.quiero)
			}
		}
	}
}

// TestLosBordesSinColorSonTintaDePapel: un borde de estilo que no trae color
// (`borderSideCss` sin `tc`/`rc`/`bc`/`lc`) es `var(--editor-grid-edge,
// var(--sytue-border-strong))`, la tinta fuerte del papel, en los dos temas: va sobre las
// mismas celdas blancas que el filo de lo inmovilizado. Compuesto sobre el fondo de la
// celda, con las cuentas de TestElFiloDeLasCeldasEsTintaDePapel:
//
//	sobre el blanco: (131, 146, 152)      sobre #FEF08A: (131, 139, 98)
//
// en el fino, en el tramo del discontinuo, en las dos rayas del doble, en las tres filas
// del grueso, en las dos del medio y en el primer punto del punteado; y el hueco del doble,
// del discontinuo y del punteado, el fondo. Uno con color sigue con el suyo: #DC2626.
//
// Chromium, con cellStyleCss y las clases de las celdas de SheetCanvas, igual en claro y en
// oscuro: (130, 145, 151) sobre el blanco y (130, 138, 98) sobre el amarillo; en el medio,
// dos filas así y la tercera (255, 255, 255). El punteado de 1 px no empieza igual que aquí
// —Chromium pinta los dos primeros píxeles y luego alterna—: por eso se mira el primer
// punto y que haya hueco, no el compás. Antes del
// arreglo, con `var(--sytue-border-strong)`, (129, 136, 138) y (128, 129, 82) en claro y
// (244, 246, 246) y (243, 237, 179) en oscuro: un borde que no se veía.
//
// VISTO EN ROJO (2026-12-13) con el pintor de antes, que tenía la tinta de papel solo en el
// filo de lo inmovilizado y en estos bordes el `tema.Color("border-strong")`: (130, 137,
// 139) en claro y (113, 118, 120) en oscuro, también sobre el amarillo, que no se mezclaba.
// Y con estos mutantes: la tinta de papel aplanada sobre el blanco, (131, 146, 152) también
// sobre el amarillo; el `border-strong` crudo del tema, (130, 137, 139) y (129, 130, 83) en
// claro y (245, 247, 247) y (244, 238, 179) en oscuro —lo que pintaba la web—; el `border`
// del papel en vez del `border-strong`, (228, 231, 232) y (227, 218, 129); y sin leer el
// color propio, el borde rojo en la tinta del papel. La mitad web, con el format.ts de
// antes: no dice `BORDER_INK`. El medio y el punteado, en la revisión, con un pintor que
// les daba el `border-strong` del tema solo a esos dos trazos: (113, 118, 120).
func TestLosBordesSinColorSonTintaDePapel(t *testing.T) {
	papel := color.NRGBA{R: 131, G: 146, B: 152, A: 255}
	papelAmarillo := color.NRGBA{R: 131, G: 139, B: 98, A: 255}
	amarillo := color.NRGBA{R: 0xFE, G: 0xF0, B: 0x8A, A: 255}
	rojo := color.NRGBA{R: 0xDC, G: 0x26, B: 0x26, A: 255}

	// La web: la tinta, y que es la de los lados sin color con trazo y sin él.
	formato := webref.Read(t, "apps/frontend/packages/office/src/editor/sheets/format.ts")
	for _, linea := range []string{
		"const BORDER_INK = 'var(--editor-grid-edge, var(--sytue-border-strong))';",
		"const BORDER_CSS = `1px solid ${BORDER_INK}`;",
		"${color ?? BORDER_INK}",
	} {
		if !strings.Contains(formato, linea) {
			t.Errorf("format.ts ya no dice %q: revisar el `fuerte` del pintor", linea)
		}
	}

	for _, modo := range []string{"claro", "oscuro"} {
		conModo(t, modo)
		r := rejillaDePrueba(860, 200)
		// B2 fino arriba, C2 amarillo con el de la derecha, D2 discontinuo abajo, E2 doble a
		// la izquierda, F2 amarilla con el grueso arriba y G2 con su rojo; la selección, lejos.
		r.L.CambiarEstilo(conBordes(&Bordes{T: true}), 1, 1, 1, 1)
		r.L.CambiarEstilo(conRelleno("#FEF08A"), 2, 1, 2, 1)
		r.L.CambiarEstilo(conBordes(&Bordes{R: true}), 2, 1, 2, 1)
		r.L.CambiarEstilo(conBordes(&Bordes{B: true, BS: "dashed"}), 3, 1, 3, 1)
		r.L.CambiarEstilo(conBordes(&Bordes{L: true, LS: "double"}), 4, 1, 4, 1)
		r.L.CambiarEstilo(conRelleno("#FEF08A"), 5, 1, 5, 1)
		r.L.CambiarEstilo(conBordes(&Bordes{T: true, TS: "thick"}), 5, 1, 5, 1)
		r.L.CambiarEstilo(conBordes(&Bordes{T: true, TC: "#DC2626"}), 6, 1, 6, 1)
		// Y en la fila 4, B4 punteado abajo y C4 con el medio arriba.
		r.L.CambiarEstilo(conBordes(&Bordes{B: true, BS: "dotted"}), 1, 3, 1, 3)
		r.L.CambiarEstilo(conBordes(&Bordes{T: true, TS: "medium"}), 2, 3, 2, 3)
		r.Seleccionar(0, 5, false)
		img := pinta(t, 860, 200, r)
		guarda(t, img)

		x := func(c int) float32 { return AnchoCabecera + float32(c)*AnchoCelda }
		y := func(f int) float32 { return AltoCelda + float32(f)*AltoCelda }
		medio := AltoCelda / 2
		for _, c := range []struct {
			que    string
			x, y   float32
			quiero color.NRGBA
		}{
			{"el borde de arriba de B2", x(1) + AnchoCelda/2, y(1) + 0.5, papel},
			{"el borde derecho de C2, sobre el amarillo", x(3) - 0.5, y(1) + medio, papelAmarillo},
			{"el primer tramo del discontinuo de D2", x(3) + 1.5, y(2) - 0.5, papel},
			{"la primera raya del doble de E2", x(4) + 0.5, y(1) + medio, papel},
			{"el hueco del doble de E2", x(4) + 1.5, y(1) + medio, blanco},
			{"la segunda raya del doble de E2", x(4) + 2.5, y(1) + medio, papel},
			{"la primera fila del grueso de F2", x(5) + AnchoCelda/2, y(1) + 0.5, papelAmarillo},
			{"la tercera fila del grueso de F2", x(5) + AnchoCelda/2, y(1) + 2.5, papelAmarillo},
			{"F2 bajo el grueso", x(5) + AnchoCelda/2, y(1) + 3.5, amarillo},
			{"el borde rojo de G2", x(6) + AnchoCelda/2, y(1) + 0.5, rojo},
			{"el primer punto del punteado de B4", x(1) + 0.5, y(4) - 0.5, papel},
			{"la primera fila del medio de C4", x(2) + AnchoCelda/2, y(3) + 0.5, papel},
			{"la segunda fila del medio de C4", x(2) + AnchoCelda/2, y(3) + 1.5, papel},
			{"C4 bajo el medio", x(2) + AnchoCelda/2, y(3) + 2.5, blanco},
		} {
			if got := px(img, c.x, c.y); !cerca(got, c.quiero) {
				t.Errorf("%s: %s pinta %v y en la web %v", modo, c.que, got, c.quiero)
			}
		}
		// Los huecos del discontinuo y del punteado: lo que no es tramo es la celda.
		for _, h := range []struct {
			que   string
			x, y  float32
			desde float32
		}{
			{"el borde discontinuo de D2", x(3), y(2) - 0.5, 3.5},
			{"el borde punteado de B4", x(1), y(4) - 0.5, 1.5},
		} {
			hueco := false
			for d := h.desde; d < AnchoCelda/2; d++ {
				if cerca(px(img, h.x+d, h.y), blanco) {
					hueco = true
					break
				}
			}
			if !hueco {
				t.Errorf("%s: %s no tiene huecos", modo, h.que)
			}
		}
	}
}

// TestLaTarjetaDelGraficoEsPapelEnLosDosTemas: la tarjeta es `.sytue-papel`. Su fondo es
// blanco y sus líneas —el borde, la de la cabecera y la de la leyenda— son `border` del
// papel; el botón bajo el puntero, su `bg-subtle`; y los rótulos de su editor, la tinta
// apagada del gráfico y el `text` del papel. Chromium: borde y líneas (227, 230, 232),
// fondo (255, 255, 255), en claro y en oscuro.
//
// VISTO EN ROJO (2026-12-13) con los roles del tema: el borde, la línea de la cabecera y la
// de la leyenda pintaban (221, 223, 224) en claro y (57, 62, 64) en oscuro, el fondo en
// oscuro (29, 34, 36) y el botón (236, 238, 239) y (42, 47, 49); los rótulos del editor
// iban en el `text-subtle` del tema, (84, 101, 105) y (163, 174, 177), y los nombres de las
// series en su `text`, (15, 29, 32) y (229, 235, 236). Y con el borde del papel al 14 %,
// (223, 226, 228).
func TestLaTarjetaDelGraficoEsPapelEnLosDosTemas(t *testing.T) {
	for _, modo := range []string{"claro", "oscuro"} {
		conModo(t, modo)
		c := lienzoDePrueba()
		if !c.Cargar(libroConGrafico) {
			t.Fatal("no se abrió el libro")
		}
		tarjeta := nuevaTarjetaGrafico(c, "g1")
		r := test.WidgetRenderer(tarjeta).(*tarjetaGraficoRenderer)
		tam := tarjeta.MinSize()
		tarjeta.Resize(tam)
		const m = 10 // la tarjeta, a 10 del borde de la captura, sobre gris
		tarjeta.Move(fyne.NewPos(m, m))
		tarjeta.editar.MouseIn(&desktop.MouseEvent{})
		gris := fcanvas.NewRectangle(grisDeFondo)
		gris.Resize(fyne.NewSize(tam.Width+2*m, tam.Height+2*m))
		img := pinta(t, tam.Width+2*m, tam.Height+2*m, gris, tarjeta)
		guarda(t, img)

		if len(r.leyenda) == 0 {
			t.Fatal("la tarjeta de prueba ha perdido la leyenda: la prueba no mira su línea")
		}
		ley := r.leyenda[0].Position()
		boton := tarjeta.editar.Position()
		for _, p := range []struct {
			que    string
			x, y   float32
			quiero color.NRGBA
		}{
			{"el borde izquierdo", m + 0.5, m + tam.Height/2, bordePapel},
			{"el fondo, junto al icono", m + 3, m + 14, blanco},
			{"la línea de la cabecera", m + tam.Width/2, m + altoCabeceraTarjeta + 0.5, bordePapel},
			{"la línea de la leyenda", m + tam.Width/2, m + ley.Y + 0.5, bordePapel},
			{"el botón bajo el puntero", m + boton.X + ladoBotonTarjeta/2, m + boton.Y + 2, pasoPapel},
		} {
			if got := px(img, p.x, p.y); !cerca(got, p.quiero) {
				t.Errorf("%s: %s pinta %v y en la web %v", modo, p.que, got, p.quiero)
			}
		}

		// El editor: sus rótulos son `MUTED` y los nombres de las series el `text` del papel.
		g, _ := tarjeta.grafico()
		ed := nuevoEditorGrafico(c, g, []string{"Ventas", "Coste"}, func(map[string]any) {}, func() {})
		var parrafos []*ui.Parrafo
		var recorrer func(o fyne.CanvasObject)
		recorrer = func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ui.Parrafo:
				parrafos = append(parrafos, x)
			case *fyne.Container:
				for _, h := range x.Objects {
					recorrer(h)
				}
			}
		}
		recorrer(ed.cuerpo)
		rotulos, nombres := 0, 0
		for _, p := range parrafos {
			switch p.Tinta {
			case apagadaGrafico:
				rotulos++
			case tintaPapel:
				nombres++
			default:
				t.Errorf("%s: el rótulo %q del editor va en %v y en la web es `MUTED` (%v) o el `text` del papel (%v)",
					modo, p.Texto, p.Tinta, apagadaGrafico, tintaPapel)
			}
		}
		if rotulos == 0 || nombres != 2 {
			t.Errorf("%s: el editor tiene %d rótulos y %d nombres de serie: la prueba no mira lo que cree", modo, rotulos, nombres)
		}
	}
}

// TestLaSegmentacionEsPapelEnLosDosTemas: la tarjeta de la segmentación es `.sytue-papel`,
// como la del gráfico: fondo blanco, borde y líneas `border` del papel, la fila elegida su
// `selected`, y las tintas del papel —`text` el campo, las filas y el tic; `text-muted` el
// icono y los botones de la cabecera; `text-subtle` el pie—. Chromium, en claro y en oscuro:
// borde y líneas (227, 230, 232), fila elegida (232, 245, 246), campo y fila rgb(26, 53, 65),
// icono y botón rgb(67, 85, 90), pie rgb(84, 101, 105).
//
// VISTO EN ROJO (2026-12-13) con los roles del tema: el borde y las líneas de la cabecera y
// del pie pintaban (221, 223, 224) en claro y (57, 62, 64) en oscuro, el fondo en oscuro
// (29, 34, 36) y la fila elegida (216, 233, 234) y (223, 245, 246); el campo, la fila y el
// tic iban en (15, 29, 32) y (229, 235, 236), y en oscuro el icono en (188, 198, 200) y el
// pie en (163, 174, 177). Y los botones, en la apagada del gráfico: (71, 85, 105).
func TestLaSegmentacionEsPapelEnLosDosTemas(t *testing.T) {
	for _, modo := range []string{"claro", "oscuro"} {
		conModo(t, modo)
		c := lienzoDePrueba()
		if !c.Cargar(libroConGrafico) {
			t.Fatal("no se abrió el libro")
		}
		tarjeta := nuevaTarjetaSegmentacion(c, "s1")
		r := test.WidgetRenderer(tarjeta).(*tarjetaSegRenderer)
		tam := tarjeta.MinSize()
		tarjeta.Resize(tam)
		const m = 10
		tarjeta.Move(fyne.NewPos(m, m))
		gris := fcanvas.NewRectangle(grisDeFondo)
		gris.Resize(fyne.NewSize(tam.Width+2*m, tam.Height+2*m))
		img := pinta(t, tam.Width+2*m, tam.Height+2*m, gris, tarjeta)
		guarda(t, img)

		pie := r.lineaPie.Position()
		// La primera fila: tras la cabecera y su línea, el `p-1` de la lista; a la izquierda
		// del texto, dentro del botón.
		yFila := 1 + altoCabeceraTarjeta + rellenoListaSeg + altoFilaSeg()/2
		for _, p := range []struct {
			que    string
			x, y   float32
			quiero color.NRGBA
		}{
			{"el borde izquierdo", m + 0.5, m + tam.Height/2, bordePapel},
			{"el fondo, junto al icono", m + 3, m + 14, blanco},
			{"la línea de la cabecera", m + tam.Width/2, m + altoCabeceraTarjeta + 0.5, bordePapel},
			{"la fila elegida", m + 1 + rellenoListaSeg + 1.5, m + yFila, elegidaPapel},
			{"la línea del pie", m + tam.Width/2, m + pie.Y + 0.5, bordePapel},
		} {
			if got := px(img, p.x, p.y); !cerca(got, p.quiero) {
				t.Errorf("%s: %s pinta %v y en la web %v", modo, p.que, got, p.quiero)
			}
		}
		if len(r.textos) == 0 || len(r.tics) == 0 {
			t.Fatal("la segmentación de prueba no tiene filas: la prueba no mira sus tintas")
		}
		for _, x := range []struct {
			que           string
			tinta, quiero color.Color
		}{
			{"el campo", r.campo.Color, tintaPapel},
			{"la fila elegida", r.textos[0].Color, tintaPapel},
			{"el tic", r.tics[0].Tinta(), tintaPapel},
			{"el icono", r.icono.Tinta(), atenuadaPapel},
			{"el botón de quitar", tarjeta.quitar.tinta, atenuadaPapel},
			{"el botón de borrar el filtro", tarjeta.borrar.tinta, atenuadaPapel},
			{"el pie", r.pie.Color, sutilPapel},
			{"el aviso sin valores", r.aviso.Color, sutilPapel},
		} {
			if got := color.NRGBAModel.Convert(x.tinta).(color.NRGBA); got != x.quiero {
				t.Errorf("%s: %s va en %v y en la web %v", modo, x.que, got, x.quiero)
			}
		}

		// Un valor fuera del filtro: su fila va sin fondo y en el `text-subtle` del papel.
		// Chromium: rgb(84, 101, 105) en claro y en oscuro.
		//
		// VISTO EN ROJO (2026-12-13) con la fila oculta, el aviso o el botón de borrar en la
		// tinta del tema (o en la apagada del gráfico, el botón): ninguna otra comprobación
		// de esta prueba los miraba.
		c = lienzoDePrueba()
		conOculto := strings.Replace(libroConGrafico, `"autofilter":{"row":0,"c1":0,"c2":2}`,
			`"autofilter":{"row":0,"c1":0,"c2":2,"excl":{"0":["Sur"]}}`, 1)
		if conOculto == libroConGrafico || !c.Cargar(conOculto) {
			t.Fatal("no se abrió el libro con un valor fuera del filtro")
		}
		tarjeta = nuevaTarjetaSegmentacion(c, "s1")
		r = test.WidgetRenderer(tarjeta).(*tarjetaSegRenderer)
		tarjeta.Resize(tarjeta.MinSize())
		pinta(t, tarjeta.MinSize().Width, tarjeta.MinSize().Height, tarjeta)
		oculta := false
		for _, tx := range r.textos {
			if tx.Text != "Sur" {
				continue
			}
			oculta = true
			if got := color.NRGBAModel.Convert(tx.Color).(color.NRGBA); got != sutilPapel {
				t.Errorf("%s: la fila oculta va en %v y en la web %v", modo, got, sutilPapel)
			}
		}
		if !oculta {
			t.Errorf("%s: la segmentación no enseña la fila de «Sur»: la prueba no mira la oculta", modo)
		}
	}
}
