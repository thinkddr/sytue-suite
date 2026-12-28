// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// fichaDeMuestra es un contacto con todo lo que la ficha sabe enseñar.
func fichaDeMuestra() api.Contact {
	cumple := time.Date(1990, 5, 4, 0, 0, 0, 0, time.UTC)
	return api.Contact{
		ID: "ada", UID: "u-ada", FormattedName: "Ada Lovelace", Organization: "Analytical Engines",
		Birthday: &cumple, Note: "Primera programadora.\n\nLlamar por la tarde.",
		Emails: []api.ContactEmail{
			{Email: "ada@trabajo.test", Type: "work"},
			{Email: "ada@casa.test", Type: "home", IsPrimary: true},
		},
		Phones:    []api.ContactPhone{{Phone: "+34 600 11 22 33", Type: "cell"}, {Phone: "+44 20 7946 0000", Type: "iPhone"}},
		Addresses: []api.ContactAddress{{Street: "12 St James's Square", PostalCode: "SW1Y 4LB", Locality: "London", Country: "UK", Type: "other"}},
	}
}

// textosDe recoge lo que se lee en un árbol: rótulos, textos y enlaces. Sirve para
// comprobar la COPIA de una pantalla sin depender de dónde cae cada píxel.
func textosDe(o fyne.CanvasObject) []string {
	var fuera []string
	switch x := o.(type) {
	case *fyne.Container:
		for _, h := range x.Objects {
			fuera = append(fuera, textosDe(h)...)
		}
	case *container.Scroll:
		fuera = append(fuera, textosDe(x.Content)...)
	case *ui.Rotulo:
		fuera = append(fuera, x.Texto)
	case *ui.Parrafo:
		fuera = append(fuera, x.Texto)
	case *canvas.Text:
		fuera = append(fuera, x.Text)
	case *ui.Enlace:
		fuera = append(fuera, x.Texto)
	case *ui.Tarjeta:
		fuera = append(fuera, x.Titulo)
		fuera = append(fuera, textosDe(x.Cuerpo)...)
	case *ui.Boton:
		fuera = append(fuera, x.Texto)
	case *ui.Pista:
		fuera = append(fuera, textosDe(x.Hijo)...)
	case *ui.Vacio:
		fuera = append(append(fuera, x.Titulo, x.Descripcion), textosDe(x.Accion)...)
	}
	return fuera
}

func contieneTexto(textos []string, s string) bool {
	return slices.Contains(textos, s)
}

// TestLaFichaDiceLoQueDiceLaWeb: el principal delante, cada valor con su etiqueta (y un
// TYPE que no es del editor, tal cual), la dirección en líneas postales con «Otra», el
// cumpleaños en fecha LARGA y la nota partida por sus saltos de línea.
func TestLaFichaDiceLoQueDiceLaWeb(t *testing.T) {
	p := pantallaDeMuestra(t)
	c := fichaDeMuestra()
	p.Seleccionado = &c
	textos := textosDe(p.ficha())

	for _, quiero := range []string{
		"Ada Lovelace", "Analytical Engines", "Información de contacto",
		"ada@casa.test", "Casa", "ada@trabajo.test", "Trabajo",
		"+34 600 11 22 33", "Móvil", "+44 20 7946 0000", "iPhone",
		"Otra", "12 St James's Square", "SW1Y 4LB London", "UK",
		i18n.FormatDateLong("es", *c.Birthday), "Sin etiquetas",
	} {
		if !contieneTexto(textos, quiero) {
			t.Errorf("la ficha no dice %q", quiero)
		}
	}
	if got := i18n.FormatDateLong("es", *c.Birthday); got != "4 de mayo de 1990" {
		t.Errorf("el cumpleaños sale %q y la web dice «4 de mayo de 1990»", got)
	}
	if vs := correosTipados(c); vs[0].valor != "ada@casa.test" {
		t.Errorf("el primer correo es %q y va delante el principal", vs[0].valor)
	}
	if got := correoPrincipal(c); got != "ada@casa.test" {
		t.Errorf("«Enviar correo» iría a %q y el principal es ada@casa.test", got)
	}
}

// TestUnValorLargoNoSacaLaFichaDeLaVentana: un correo que no cabe en su columna se parte
// en líneas DENTRO de ella, la empresa se reparte, y ni la fila ni la ficha piden más
// ancho que el que hay: el botón de copiar acaba en el borde de la columna, a la altura
// del primer renglón. A 390 (el teléfono) y a 1280.
//
// VISTO EN ROJO devolviendo el ancho del valor al mínimo de `filaCampo` y el
// `ui.Enlace` a la fila: la ficha pedía 600 px de ancho en una ventana de 390, con
// «Editar» y la tarjeta cortados por el borde.
func TestUnValorLargoNoSacaLaFichaDeLaVentana(t *testing.T) {
	const correo = "maximiliano.fernandez.de.cordoba@departamento-internacional.ejemplo.test"
	for _, ventana := range []float32{390, 1280} {
		p := pantallaDeMuestra(t)
		p.Ventana = ventana
		c := api.Contact{
			ID: "largo", UID: "largo", FormattedName: "Maximiliano Fernández de Córdoba y Álvarez de Toledo",
			Emails:       []api.ContactEmail{{Email: correo, Type: "work"}},
			Phones:       []api.ContactPhone{{Phone: "+34 600 11 22 33", Type: "cell"}},
			Organization: "Consorcio Internacional de Cooperación Transfronteriza",
		}
		p.Seleccionado = &c
		ancho := p.anchoValor()

		columna, es := p.valoresTipados(correosTipados(c), "primary-text", "mailto:", "detail.emailCopied").(*fyne.Container)
		if !es || len(columna.Objects) != 1 {
			t.Fatalf("a %v la columna de correos no es una fila", ventana)
		}
		fila := columna.Objects[0].(*fyne.Container)
		m := fila.MinSize()
		if m.Width > ancho+0.01 {
			t.Errorf("a %v la fila del correo pide %v de ancho y su columna mide %v", ventana, m.Width, ancho)
		}
		fila.Resize(fyne.NewSize(ancho, m.Height))
		enlace, etiqueta, copiar := fila.Objects[0], fila.Objects[1], fila.Objects[2]
		if _, partido := enlace.(*enlacePartido); !partido {
			t.Fatalf("a %v el correo largo es un %T y debería partirse en líneas", ventana, enlace)
		}
		if lineas := enlace.Size().Height / tema.TextoBase.Linea; lineas < 2 {
			t.Errorf("a %v el correo va en %v renglón(es) y no cabe en uno", ventana, lineas)
		}
		if fin := copiar.Position().X + copiar.Size().Width; fin > ancho+0.01 {
			t.Errorf("a %v el botón de copiar acaba en x = %v y la columna mide %v", ventana, fin, ancho)
		}
		// `-my-px`: centrado en el primer renglón, no en el bloque de varias líneas.
		if y, quiero := copiar.Position().Y, (tema.TextoBase.Linea-copiar.Size().Height)/2; y != quiero {
			t.Errorf("a %v el botón de copiar va en y = %v y el primer renglón lo centra en %v", ventana, y, quiero)
		}
		// La etiqueta baja a su renglón, bajo el valor y sin pisarlo.
		if y := etiqueta.Position().Y; y < enlace.Size().Height {
			t.Errorf("a %v la etiqueta va en y = %v, encima del valor (que mide %v)", ventana, y, enlace.Size().Height)
		}

		// Un teléfono no se parte nunca, y con sitio todo va en un renglón, como antes.
		tel := p.valoresTipados(telefonosTipados(c), "text", "tel:", "detail.phoneCopied").(*fyne.Container).Objects[0].(*fyne.Container)
		if _, es := tel.Objects[0].(*ui.Enlace); !es {
			t.Errorf("a %v el teléfono es un %T y va siempre en un renglón", ventana, tel.Objects[0])
		}
		if h := tel.MinSize().Height; h != tema.TextoBase.Linea {
			t.Errorf("a %v la fila del teléfono mide %v de alto y es un renglón de %v", ventana, h, tema.TextoBase.Linea)
		}

		// La ficha entera no pide más ancho que su columna.
		hueco := p.anchoTarjeta() + 2*RellenoFicha(ventana)
		if w := p.ficha().(*container.Scroll).Content.MinSize().Width; w > hueco+0.01 {
			t.Errorf("a %v la ficha pide %v de ancho y tiene %v", ventana, w, hueco)
		}
	}
}

// TestElRotuloComparteLineaBaseConSuValor: `items-baseline` en la fila del `<dl>`. El
// rótulo (`text-sm`) baja hasta compartir línea base con el primer renglón de su valor
// (`text-base`), y en «Etiquetas» con «Sin etiquetas», que va centrado en un renglón tan
// alto como el botón «Añadir» (más alto aún con el dedo).
//
// VISTO EN ROJO con la `bajada` a cero (el `items-start` de antes): en «Etiquetas» el
// rótulo quedaba varios píxeles por encima de lo que rotula, y el doble con el dedo.
func TestElRotuloComparteLineaBaseConSuValor(t *testing.T) {
	baseDe := func(fila fyne.CanvasObject) (rotulo, valor float32) {
		c := fila.(*fyne.Container)
		if _, es := c.Layout.(*filetArriba); es {
			c = c.Objects[0].(*fyne.Container)
		}
		c.Resize(fyne.NewSize(672, c.MinSize().Height))
		return c.Objects[0].Position().Y + lineaBase(tema.TextoSM), c.Objects[1].Position().Y
	}
	v := tema.Claro
	p := pantallaDeMuestra(t)
	rotulo, valor := baseDe(p.campo("Organización", textoORaya("Analytical Engines"), v, true))
	if quiero := valor + lineaBase(tema.TextoBase); rotulo != quiero {
		t.Errorf("la línea base del rótulo cae en %v y la del valor en %v", rotulo, quiero)
	}

	for _, tactil := range []bool{false, true} {
		func() {
			defer ui.TactilDePrueba(tactil)()
			p := pantallaDeMuestra(t)
			p.AlEtiquetar = func(api.ContactGroup, api.Contact) {}
			f := fichaDeMuestra()
			etiquetas := p.etiquetasDe(f)
			hijos := etiquetas.(*fyne.Container).Objects
			if len(hijos) != 2 {
				t.Fatalf("sin etiquetas la fila lleva %d piezas y son «Sin etiquetas» y «Añadir»", len(hijos))
			}
			// El renglón mide lo que el botón, y «Sin etiquetas» va centrado en él.
			renglon := hijos[1].MinSize().Height
			if renglon <= tema.TextoBase.Linea {
				t.Fatalf("táctil=%v: el botón mide %v y debería ser más alto que el renglón de texto", tactil, renglon)
			}
			rotulo, valor := baseDe(p.campoCon("Etiquetas", etiquetas, v, true, baseDeEtiquetas(etiquetas, p.anchoValor())))
			quiero := valor + (renglon-tema.TextoBase.Linea)/2 + lineaBase(tema.TextoBase)
			if d := rotulo - quiero; d > 0.01 || d < -0.01 {
				t.Errorf("táctil=%v: la línea base de «Etiquetas» cae en %v y la de «Sin etiquetas» en %v", tactil, rotulo, quiero)
			}
		}()
	}
}

// TestElNombreLargoOcupaDosRenglonesEnElTelefono: `max-sm:line-clamp-2`. En el teléfono
// la cabecera va apilada y un nombre que no cabe en un renglón ocupa dos (y ahí sí
// acaba en elipsis); en escritorio sigue en uno, truncado. Uno corto no cambia de alto.
//
// VISTO EN ROJO sin el párrafo: el nombre largo medía un renglón, cortado.
func TestElNombreLargoOcupaDosRenglonesEnElTelefono(t *testing.T) {
	const largo = "Maximiliano Fernández de Córdoba y Álvarez de Toledo"
	renglon := ui.EscalonTitulo(2).Linea
	nombreDe := func(ventana float32, nombre string) (alto float32, lineas []string) {
		p := pantallaDeMuestra(t)
		p.Ventana = ventana
		c := api.Contact{ID: "x", UID: "x", FormattedName: nombre}
		caja := p.identidad(c, tema.Claro).(*fyne.Container)
		l := caja.Layout.(*identidad)
		if l.partido == nil {
			return renglon, []string{nombre}
		}
		return ui.AltoParrafo(l.partido, l.partido.Ancho), ui.LineasDe(l.partido, l.partido.Ancho)
	}
	if alto, lineas := nombreDe(390, largo); alto != 2*renglon || len(lineas) != 2 {
		t.Errorf("a 390 el nombre largo mide %v (%d renglones) y son dos de %v", alto, len(lineas), renglon)
	} else if u := lineas[1]; !strings.HasSuffix(u, "…") {
		t.Errorf("el segundo renglón es %q y debería acabar en elipsis", u)
	}
	if alto, _ := nombreDe(390, "Ada Lovelace"); alto != renglon {
		t.Errorf("a 390 un nombre corto mide %v y es un renglón de %v", alto, renglon)
	}
	if alto, _ := nombreDe(1280, largo); alto != renglon {
		t.Errorf("a 1280 el nombre mide %v y va en un renglón de %v, truncado", alto, renglon)
	}
}

// TestElValorDelDlEmpiezaDondeLaWeb: ContactDetail.tsx usa px-6 (24) + columna
// de 8rem (128) + gap-4 (16) = 168 px; bajo sm: px-4 (16) + 6.5rem (104) + gap-3 (12) = 132.
func TestElValorDelDlEmpiezaDondeLaWeb(t *testing.T) {
	for _, c := range []struct {
		ventana float32
		quiero  float32
	}{{0, 168}, {1280, 168}, {600, 132}} {
		dt, dd := ui.NuevoRotulo("Correo", tema.TextoSM, ui.Medio, "text-muted"), ui.NuevoRotulo("x", tema.TextoBase, ui.Normal, "text")
		fila := container.New(&filaCampo{
			rotulo: ColumnaRotulo(c.ventana), relleno: RellenoHCampo(c.ventana), hueco: HuecoCampoEn(c.ventana),
		}, dt, dd)
		fila.Resize(fyne.NewSize(672, 50))
		if x := dd.Position().X; x != c.quiero {
			t.Errorf("con ventana %v el valor empieza en %v y la web en %v", c.ventana, x, c.quiero)
		}
		if y := dd.Position().Y; y != RellenoVCampo {
			t.Errorf("el valor empieza en y = %v y el `py-3` son %v", y, RellenoVCampo)
		}
	}
}

// TestLaEstrellaDeLaFichaNoTieneFondo: el `FavoriteToggle` no es un botón secundario;
// no lleva `bg-surface`, así que dentro de su borde se ve lo que la ficha tiene detrás,
// que en Carril es el lienzo (`bg`).
func TestLaEstrellaDeLaFichaNoTieneFondo(t *testing.T) {
	// En oscuro `bg` (#161b1d) y `surface` (#1d2224) quedan a siete niveles: pintar
	// `surface` en el botón falla. El claro, y la hoja de Marco, los mira la prueba de abajo.
	tema.Elegir("oscuro")
	t.Cleanup(func() { tema.Elegir("") })
	lienzo, superficie := tema.Color("bg", tema.Oscuro), tema.Color("surface", tema.Oscuro)
	// La estrella va sobre el lienzo, como en la ficha: es una caja hueca y lo que se ve
	// por dentro es lo de detrás.
	b := nuevoBotonEstrella(false, "Destacar", nil)
	img := pintarObjeto(t, container.NewStack(canvas.NewRectangle(lienzo), b), fyne.NewSize(LadoEstrellaFicha, LadoEstrellaFicha))
	var lado float32 = LadoEstrellaFicha
	mitad := int(lado / 2)
	got := px(img, 4, mitad)
	if !mismoColor(got, lienzo) || mismoColor(got, superficie) {
		t.Errorf("dentro del borde se pinta %v; la web deja ver el lienzo %v", got, lienzo)
	}
	// El `rgba(tinta, .14)` del borde se ve sobre el lienzo, que es lo que hay detrás.
	if borde, quiero := px(img, mitad, 0), tokens.SobreSRGB(tokens.Crudo("border", tema.Oscuro), lienzo); !mismoColor(borde, quiero) {
		t.Errorf("el borde de arriba es %v y es `border` sobre el lienzo (%v)", borde, quiero)
	}
}

// TestLaEstrellaDejaVerLaHoja: sin fondo, dentro del borde se ve la hoja, que es donde
// ContactDetail.tsx pone la cabecera de la ficha (el `main` de AppShell no lleva fondo,
// y la tarjeta blanca empieza más abajo, con los datos); y el borde es `border` sobre ella.
//
// Qué relleno la delataría depende del cromo. Sobre papel la hoja ES el lienzo (`bg`), la
// zona de trabajo, y lo que no es son el papel (`surface`) —el relleno de un botón
// secundario: un cuadro blanco entre los botones de la cabecera— y el marco
// (`frame-bg`). En el Marco de color del traslúcido la hoja es la superficie elevada, y
// ahí lo que se cuela es un `bg` a secas, que sobre papel no se nota.
//
// VISTO EN ROJO (2026-11-06): la estrella pintaba `bg`, entonces el gris del marco, y
// salía un cuadro gris en una ficha que era blanca. Es lo que hoy caza el caso
// traslúcido, y solo él.
//
// VISTO EN ROJO (2026-12-06): con el relleno en `surface` o en `frame-bg` fallan los dos
// casos, por dentro y en el borde.
//
// Desde el 2026-12-13 la estrella es una caja hueca (ConTrazo) y no una pintada del color
// de la hoja, así que las dos pruebas la ponen sobre lo que tiene detrás en la ficha.
// VISTO EN ROJO otra vez ese día, con el relleno en `surface` y en `frame-bg`.
func TestLaEstrellaDejaVerLaHoja(t *testing.T) {
	tema.ElegirForma("marco")
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirCromo(""); tema.FormaDeLosGuardianes() })
	for _, c := range []struct {
		modo, cromo string
		v           tema.Variante
		noEs        []string
	}{
		{"claro", tema.CromoPapel, tema.Claro, []string{"surface", "frame-bg"}},
		{"traslucido", "", tema.Translucido, []string{"bg"}},
	} {
		tema.Elegir(c.modo)
		tema.ElegirCromo(c.cromo)
		hoja := tema.Color("sheet-bg", c.v)
		for _, otro := range c.noEs {
			if mismoColor(hoja, tema.Color(otro, c.v)) {
				t.Fatalf("%s, cromo %q: la hoja y `%s` deberían ser distintos", c.modo, c.cromo, otro)
			}
		}
		b := nuevoBotonEstrella(false, "Destacar", nil)
		img := pintarObjeto(t, container.NewStack(canvas.NewRectangle(hoja), b), fyne.NewSize(LadoEstrellaFicha, LadoEstrellaFicha))
		mitad := int(LadoEstrellaFicha / 2)
		if got := px(img, 4, mitad); !mismoColor(got, hoja) {
			t.Errorf("%s, cromo %q: dentro del borde se pinta %v y la hoja es %v", c.modo, c.cromo, got, hoja)
		}
		if got, quiero := px(img, mitad, 0), ui.BordeSobre("border", "sheet-bg", c.v); !mismoColor(got, quiero) {
			t.Errorf("%s, cromo %q: el borde de arriba es %v y es `border` sobre la hoja (%v)", c.modo, c.cromo, got, quiero)
		}
	}
}

// TestElNombreDeExportacionEsElDeLaWeb es `exportFilename`: cualquier alfabeto, lo
// demás a guiones, y «contacto» si no queda nada.
func TestElNombreDeExportacionEsElDeLaWeb(t *testing.T) {
	for entrada, quiero := range map[string]string{
		"  Ana María O'Neill ": "Ana-María-O-Neill.vcf",
		"日本 語":                 "日本-語.vcf",
		"--- !!":               "contacto.vcf",
		"":                     "contacto.vcf",
	} {
		if got := NombreExportacion(entrada); got != quiero {
			t.Errorf("NombreExportacion(%q) = %q, la web da %q", entrada, got, quiero)
		}
	}
}

// TestReunionInvocaACalendar: «Crear una reunión» abre Calendar con la persona invitada
// y el asunto escrito, el intent que Calendar ya lee.
func TestReunionInvocaACalendar(t *testing.T) {
	a := appDePrueba(t, &servicioFalso{})
	ab := &abridorFalso{}
	a.Abridor = ab
	a.Pantalla.AlReunion(persona("ada", "Ada"), "ada@casa.test")
	q := url.Values{"action": {"create"}, "attendees": {"ada@casa.test"}, "title": {"Reunión con Ada"}}
	if quiero := "sytue-calendar:/?" + q.Encode(); len(ab.urls) != 1 || ab.urls[0] != quiero {
		t.Errorf("se abrió %v y la web pide %s", ab.urls, quiero)
	}
}

// TestLasEtiquetasDeLaFichaEnvuelven: con doce etiquetas las píldoras se reparten en
// varias filas (`flex-wrap`), ninguna se sale de la columna `1fr` y la fila del `<dl>`
// crece con ellas. Antes iban en una sola fila y las últimas sobresalían.
func TestLasEtiquetasDeLaFichaEnvuelven(t *testing.T) {
	p := pantallaDeMuestra(t)
	c := fichaDeMuestra()
	p.AlEtiquetar = func(api.ContactGroup, api.Contact) {}
	p.Etiquetas = nil
	for _, n := range []string{
		"Familia", "Trabajo", "Proveedores", "Clientes clave", "Club de lectura", "Vecinos",
		"Congreso 2026", "Universidad", "Voluntariado", "Pádel", "Prensa", "Inversores",
	} {
		p.Etiquetas = append(p.Etiquetas, api.ContactGroup{ID: n, Name: n, Members: []string{c.UID}})
	}
	ancho := p.anchoValor()
	caja, es := p.etiquetasDe(c).(*fyne.Container)
	if !es {
		t.Fatal("las etiquetas no son un contenedor")
	}
	m := caja.MinSize()
	if m.Width > ancho {
		t.Errorf("las etiquetas piden %v de ancho y la columna mide %v", m.Width, ancho)
	}
	caja.Resize(fyne.NewSize(ancho, m.Height))
	filas := map[float32]bool{}
	for _, o := range caja.Objects {
		if d := o.Position().X + o.Size().Width; d > ancho+0.01 {
			t.Errorf("una píldora acaba en x = %v y la columna mide %v", d, ancho)
		}
		filas[o.Position().Y] = true
	}
	if len(filas) < 2 {
		t.Errorf("doce etiquetas van en %d fila(s) y deberían repartirse en varias", len(filas))
	}
	alto := ui.MedidaEtiqueta("Familia", false, true, false, 0).Height
	if m.Height < 2*alto+HuecoChips {
		t.Errorf("el campo mide %v de alto y con dos filas de píldoras de %v pide al menos %v", m.Height, alto, 2*alto+HuecoChips)
	}

	// La fila del `<dl>` suma el alto del flujo ya partido.
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fila := p.campo("Etiquetas", caja, v, true)
	if h := fila.MinSize().Height; h < m.Height+2*RellenoVCampo {
		t.Errorf("la fila de las etiquetas mide %v y el flujo partido pide %v más su `py-3`", h, m.Height)
	}
}

// TestElAspaDeUnaEtiquetaTieneDianaDe24: la píldora es `ui.Etiqueta` y su aspa mide
// los 24 de WCAG 2.5.8 con ratón y los 44 con el dedo. La copia local se quedó en los
// 20 del `h-5 w-5`, y sin red no hay aspa que pulsar.
func TestElAspaDeUnaEtiquetaTieneDianaDe24(t *testing.T) {
	for _, c := range []struct {
		tactil bool
		lado   float32
	}{{false, 24}, {true, 44}} {
		func() {
			defer ui.TactilDePrueba(c.tactil)()
			p := pantallaDeMuestra(t)
			f := fichaDeMuestra()
			p.AlEtiquetar = func(api.ContactGroup, api.Contact) {}
			p.Etiquetas = []api.ContactGroup{{ID: "f", Name: "Familia", Members: []string{f.UID}}}
			caja := p.etiquetasDe(f).(*fyne.Container)
			caja.Resize(caja.MinSize())
			chip, es := caja.Objects[0].(*ui.Etiqueta)
			if !es {
				t.Fatalf("la etiqueta es un %T y debería ser ui.Etiqueta", caja.Objects[0])
			}
			a := chip.Aspa()
			if a == nil {
				t.Fatal("con permiso de escritura la etiqueta no tiene aspa")
			}
			if s := a.Size(); s.Width < c.lado || s.Height < c.lado {
				t.Errorf("táctil=%v: el aspa mide %v y la diana pide %v", c.tactil, s, c.lado)
			}
			if a.AccessibilityLabel() == "" {
				t.Error("el aspa no tiene nombre accesible")
			}

			p.SinConexion = true
			sin := p.etiquetasDe(f).(*fyne.Container).Objects[0].(*ui.Etiqueta)
			if sin.Aspa() != nil {
				t.Error("sin red la etiqueta sigue ofreciendo quitarla")
			}
		}()
	}
}

// TestEtiquetarEsOptimistaYVuelveAtras: la píldora aparece al pulsar y, si el servicio
// dice que no, desaparece y se avisa.
func TestEtiquetarEsOptimistaYVuelveAtras(t *testing.T) {
	s := &servicioFalso{contactos: []api.Contact{persona("ana", "Ana")}, fallarGrupo: true}
	a := appDePrueba(t, s)
	a.Cargar()
	var visto []string
	a.enFondo = func(f func()) {
		visto = a.Pantalla.Etiquetas[0].Members
		f()
	}
	a.etiquetar(a.Pantalla.Etiquetas[0], a.Pantalla.Contactos[0])
	if !contieneTexto(visto, "u-ana") {
		t.Errorf("mientras la petición va, la etiqueta tiene %v y debería llevar a Ana", visto)
	}
	if contieneTexto(a.Pantalla.Etiquetas[0].Members, "u-ana") {
		t.Error("el servicio dijo que no y Ana se ha quedado en la etiqueta")
	}
	if len(a.avisos.Avisos()) != 1 {
		t.Errorf("hay %d avisos y debería haber uno", len(a.avisos.Avisos()))
	}
}

// TestLasAspasSeApaganMientrasSeGuardaUnaEtiqueta: como `removeDisabled={busyId !== null}`
// de la web, mientras la petición de poner o quitar una etiqueta va, ni las aspas ni el
// «Añadir» de la ficha responden; al volver, se encienden otra vez.
func TestLasAspasSeApaganMientrasSeGuardaUnaEtiqueta(t *testing.T) {
	s := &servicioFalso{contactos: []api.Contact{persona("ana", "Ana")}}
	a := appDePrueba(t, s)
	a.Cargar()
	p := a.Pantalla
	ana := p.Contactos[0]
	p.Etiquetas = []api.ContactGroup{
		{ID: "f", Name: "Familia", Members: []string{ana.UID}},
		{ID: "t", Name: "Trabajo", Members: []string{ana.UID}},
	}
	var apagadas, anadirApagado bool
	var pendiente func()
	a.enFondo = func(f func()) {
		caja := p.etiquetasDe(ana).(*fyne.Container)
		apagadas = true
		for _, o := range caja.Objects {
			switch w := o.(type) {
			case *ui.Etiqueta:
				apagadas = apagadas && w.Aspa() != nil && w.Aspa().Disabled()
			case *ui.Boton:
				anadirApagado = w.Disabled()
			}
		}
		pendiente = f
	}
	a.etiquetar(p.Etiquetas[0], ana)
	if !apagadas {
		t.Error("mientras se guarda la etiqueta, alguna aspa sigue encendida")
	}
	if !anadirApagado {
		t.Error("mientras se guarda la etiqueta, «Añadir» sigue encendido")
	}
	// Un segundo toque mientras va no lanza otra petición.
	otra := false
	a.enFondo = func(func()) { otra = true }
	a.etiquetar(p.Etiquetas[1], ana)
	if otra {
		t.Error("un segundo toque con la etiqueta en vuelo lanzó otra petición")
	}
	pendiente()
	if p.EtiquetaOcupada != "" {
		t.Errorf("al volver la petición la etiqueta %q sigue ocupada", p.EtiquetaOcupada)
	}
	for _, o := range p.etiquetasDe(ana).(*fyne.Container).Objects {
		if e, es := o.(*ui.Etiqueta); es && e.Aspa().Disabled() {
			t.Errorf("al volver la petición el aspa de %q sigue apagada", e.Texto)
		}
	}
}

func TestLaFichaVaciaAlGirarPermiteAlcanzarCrearContacto(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p := pantallaDeMuestra(t)
	creados := 0
	p.AlCrearContacto = func() { creados++ }
	contenido := p.ficha()
	w := test.NewTempWindow(t, contenido)
	w.SetPadded(false)
	for _, tam := range []fyne.Size{{Width: 400, Height: 700}, {Width: 400, Height: 230}, {Width: 280, Height: 230}, {Width: 400, Height: 700}} {
		w.Resize(tam)
		scroll, ok := contenido.(*container.Scroll)
		if !ok {
			t.Fatal("el estado vacío deja la acción fuera cuando no cabe en alto")
		}
		vacio := scroll.Content.(*ui.Vacio)
		accion := vacio.Accion.(*ui.Boton)
		scroll.ScrollToBottom()
		donde := fyne.CurrentApp().Driver().AbsolutePositionForObject
		pos, origen := donde(accion), donde(scroll)
		if pos.X < origen.X || pos.Y < origen.Y || pos.X+accion.Size().Width > origen.X+scroll.Size().Width || pos.Y+accion.Size().Height > origen.Y+scroll.Size().Height {
			t.Fatalf("a %v la acción no se alcanza: %v/%v en %v/%v", tam, pos, accion.Size(), origen, scroll.Size())
		}
		if accion.Size().Width < 44 || accion.Size().Height < 44 {
			t.Fatal("Nuevo contacto perdió su blanco táctil")
		}
		test.Tap(accion)
	}
	if creados != 4 {
		t.Fatal("la acción de crear dejó de responder tras girar")
	}
}

// TestLaFichaDiceCargoYApodo: «Cargo · Empresa» bajo el nombre y el apodo como campo;
// sin ellos, solo la empresa y ninguna fila de apodo vacía.
func TestLaFichaDiceCargoYApodo(t *testing.T) {
	p := pantallaDeMuestra(t)
	c := fichaDeMuestra()
	c.Title, c.Nickname = "Condesa", "Ada"
	p.Seleccionado = &c
	textos := textosDe(p.ficha())
	for _, quiero := range []string{"Condesa · Analytical Engines", "Apodo", "Ada"} {
		if !contieneTexto(textos, quiero) {
			t.Errorf("la ficha no dice %q", quiero)
		}
	}

	sin := fichaDeMuestra()
	p.Seleccionado = &sin
	textos = textosDe(p.ficha())
	if contieneTexto(textos, "Apodo") || contieneTexto(textos, " · Analytical Engines") {
		t.Errorf("sin cargo ni apodo la ficha pinta de más: %q", textos)
	}
	if got := lineaCargo("  ", "Acme"); got != "Acme" {
		t.Errorf("solo empresa: %q", got)
	}
}
