// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// AlternarHojaFormato abre o cierra la hoja inferior de formato.
func (d *DockMovil) AlternarHojaFormato() {
	if d.hojaAbierta == "formato" {
		d.CerrarHoja()
		return
	}
	d.AbrirHojaFormato()
}

// AlternarHojaInsertar abre o cierra la hoja inferior de inserción.
func (d *DockMovil) AlternarHojaInsertar() {
	if d.hojaAbierta == "insertar" {
		d.CerrarHoja()
		return
	}
	d.AbrirHojaInsertar()
}

// AlternarHojaMas abre o cierra la hoja inferior «Más opciones».
func (d *DockMovil) AlternarHojaMas() {
	if d.hojaAbierta == "mas" {
		d.CerrarHoja()
		return
	}
	d.AbrirHojaMas()
}

// CerrarHoja cierra la hoja inferior móvil si hay alguna abierta.
func (d *DockMovil) CerrarHoja() {
	if d.flAbierto != nil {
		d.flAbierto.Hide()
		d.olvidarHoja(d.flAbierto)
	}
}

// olvidarHoja deja el dock y la cabecera como sin hoja: `ui.Flotante` solo avisa cuando se
// recoge solo —el velo, Escape—, y cerrada con su ✕ o al elegir algo el botón seguía
// encendido y el toque siguiente no abría nada.
func (d *DockMovil) olvidarHoja(fl *ui.Flotante) {
	if d.flAbierto != fl {
		return
	}
	d.flAbierto, d.hojaAbierta, d.alDia = nil, "", nil
	d.notificarHoja()
}

func (d *DockMovil) notificarHoja() {
	d.Reconstruir()
	if d.AlCambioHoja != nil {
		d.AlCambioHoja()
	}
}

func (d *DockMovil) anclaCompartir() fyne.CanvasObject {
	if d.AnclaCompartir != nil {
		return d.AnclaCompartir
	}
	return d
}

// AbrirHojaFormato despliega la hoja inferior inspectora de formato con tres pestañas
// (Texto · Párrafo/Alineación · Diseño/Celda/Diapositiva) sobre `ui.Flotante.MostrarEnHoja`.
func (d *DockMovil) AbrirHojaFormato() {
	d.abrirHoja("formato", func(cerrar func()) *fyne.Container {
		c := d.ctx
		segunda := "group.paragraph"
		tercera := "ribbon.tab.layout"
		switch c.Tipo {
		case Hoja:
			segunda = "group.alignment"
			tercera = "mobile.cell"
		case Presentacion:
			tercera = "group.slide"
		case Documento:
		}
		pestana := 0
		cuerpo := container.NewVScroll(nil)
		var refrescar func()
		construir := func() fyne.CanvasObject {
			switch pestana {
			case 0:
				return d.pestanaTextoMovil(refrescar)
			case 1:
				return d.pestanaParrafoMovil(refrescar)
			default:
				if prov, ok := c.Lienzo.(ProveedorMovil); ok {
					if p := prov.PanelContextoMovil(c, cerrar); p != nil {
						return p
					}
				}
				return d.pestanaContextoGenerica(cerrar)
			}
		}
		refrescar = func() { ponerEnHoja(cuerpo, construir()) }
		refrescar()
		// La tercera pestaña es del producto y manda sus órdenes sin pasar por `refrescar`: sin
		// esto, la moneda o el margen recién elegidos seguían marcando los de antes.
		d.alDia = func() {
			if pestana == 2 {
				refrescar()
			}
		}
		seg := ui.NuevoSegmentado(c.Traducir("mobile.format"), []string{
			c.Traducir("mobile.text"),
			c.Traducir(segunda),
			c.Traducir(tercera),
		}, func(i int) {
			pestana = i
			cuerpo.Offset = fyne.Position{} // cada pestaña se abre por arriba, no por donde iba la otra
			refrescar()
		})
		seg.Talla = ui.SegmentoMD
		seg.Rejilla = 3
		return d.envolverHoja(seg, cuerpo, cerrar)
	})
}

// AbrirHojaInsertar despliega la hoja inferior táctil de inserción de objetos.
func (d *DockMovil) AbrirHojaInsertar() {
	d.abrirHoja("insertar", func(cerrar func()) *fyne.Container {
		c := d.ctx
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		titulo := ui.NuevoParrafo(c.Traducir("ribbon.tab.insert"), tema.TextoBase, ui.SemiNegrita, "text", v)
		var contenido fyne.CanvasObject
		if prov, ok := c.Lienzo.(ProveedorMovil); ok {
			contenido = prov.PanelInsertarMovil(c, cerrar)
		}
		if contenido == nil {
			contenido = d.insertarGenerico(cerrar)
		}
		cuerpo := container.NewVScroll(nil)
		ponerEnHoja(cuerpo, contenido)
		return d.envolverHoja(titulo, cuerpo, cerrar)
	})
}

// AbrirHojaMas despliega la hoja «Más opciones» (estado, zoom, vista móvil / lectura,
// presentación, paneles laterales, compartir, versiones, copia y exportación).
func (d *DockMovil) AbrirHojaMas() {
	d.abrirHoja("mas", func(cerrar func()) *fyne.Container {
		c := d.ctx
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		titulo := ui.NuevoParrafo(c.Traducir("mobile.more"), tema.TextoBase, ui.SemiNegrita, "text", v)
		cuerpo := container.NewVScroll(nil)
		var refrescar func()
		refrescar = func() { ponerEnHoja(cuerpo, d.cuerpoMasMovil(cerrar, refrescar)) }
		refrescar()
		return d.envolverHoja(titulo, cuerpo, cerrar)
	})
}

func (d *DockMovil) abrirHoja(clave string, construir func(cerrar func()) *fyne.Container) {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(d)
	if lienzo == nil && d.AnclaCompartir != nil {
		lienzo = fyne.CurrentApp().Driver().CanvasForObject(d.AnclaCompartir)
	}
	if lienzo == nil {
		return
	}
	if d.flAbierto != nil {
		d.flAbierto.Hide()
	}
	d.hojaAbierta, d.alDia = clave, nil
	d.notificarHoja()
	var fl *ui.Flotante
	cerrar := func() {
		if fl != nil {
			fl.Hide()
			d.olvidarHoja(fl)
		}
	}
	panel := construir(cerrar)
	fl = ui.NuevoFlotante(panel, lienzo)
	fl.Fondo = "surface"
	d.flAbierto = fl
	fl.AlCerrar(func() { d.olvidarHoja(fl) })
	fl.MostrarEnHoja(func(tam fyne.Size) (fyne.Position, fyne.Size) {
		alto := min(tam.Height*0.66, max(tam.Height*0.52, 340))
		// Lo que pida el contenido si cabe, como en la web: media hoja en blanco tapaba el
		// documento para nada. «Formato» no: bailaría al cambiar de pestaña.
		if l, ok := panel.Layout.(*layoutHojaMovil); ok && clave != "formato" {
			alto = min(alto, l.altoCon(tam.Width))
		}
		return fyne.NewPos(0, tam.Height-alto), fyne.NewSize(tam.Width, alto)
	})
}

// envolverHoja arma el contenedor de hoja inferior con asa `36 × 4 dp`, cabecera y cierre.
func (d *DockMovil) envolverHoja(cabecera fyne.CanvasObject, cuerpo *container.Scroll, cerrar func()) *fyne.Container {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := canvas.NewRectangle(tema.Color("surface", v))
	// `rounded-t-xl`: por abajo sigue el faldón, y redonda dejaba dos muescas del velo.
	fondo.TopLeftCornerRadius, fondo.TopRightCornerRadius = tema.RadioXL, tema.RadioXL
	filete := canvas.NewRectangle(tema.Color("border", v))
	asa := canvas.NewRectangle(tema.Color("border-strong", v))
	asa.CornerRadius = 2

	btnCerrar := NuevoBotonCinta(iconos.EdCerrar, d.ctx.Traducir("rail.close"), cerrar)
	btnCerrar.LadoMin = LadoBotonMovil
	return container.New(&layoutHojaMovil{
		fondo:    fondo,
		filete:   filete,
		asa:      asa,
		cabecera: cabecera,
		cerrar:   btnCerrar,
		cuerpo:   cuerpo,
	}, fondo, filete, asa, cabecera, btnCerrar, cuerpo)
}

// margenHoja es el aire a los lados y al pie de la hoja.
func margenHoja() float32 { return tema.Espacio(3) }

// cuerpoHoja es lo que se desliza en una hoja, con el relleno por DENTRO, como el `px-4 pt-3
// pb-2` de la web en su `overflow-y-auto`: por fuera, la barra caía encima de los botones y
// lo que sigue se cortaba antes de llegar al borde. Su mínimo es el alto al ancho que tiene
// el deslizador, que es quien lo pregunta: lo que envuelve no lo sabe sin él.
type cuerpoHoja struct {
	ui.Margen
	s *container.Scroll
}

func (c cuerpoHoja) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, c.AltoCon(objs, c.s.Size().Width))
}

// ponerEnHoja pone `o` como contenido del deslizador de una hoja.
func ponerEnHoja(s *container.Scroll, o fyne.CanvasObject) {
	m := margenHoja()
	s.Content = container.New(cuerpoHoja{ui.Margen{Izq: m, Arr: tema.Espacio(2), Der: m, Abj: m}, s}, o)
	s.Refresh()
}

type layoutHojaMovil struct {
	fondo, filete, asa *canvas.Rectangle
	cabecera, cerrar   fyne.CanvasObject
	cuerpo             *container.Scroll
}

func (l *layoutHojaMovil) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(280, 0) }

// altoCabecera es el de la fila del título y el ✕, y yFilete dónde cae la línea de debajo.
func (l *layoutHojaMovil) altoCabecera() float32 {
	return max(l.cabecera.MinSize().Height, ladoBotonDockMovil())
}

func (l *layoutHojaMovil) yFilete() float32 {
	return yCabeceraHoja() + l.altoCabecera() + tema.Espacio(2)
}

// altoCon es lo que pide la hoja entera a ese ancho.
func (l *layoutHojaMovil) altoCon(ancho float32) float32 {
	return l.yFilete() + tema.Borde + ui.AltoA(l.cuerpo.Content, ancho)
}

// altoAsaHoja es el grosor del asa de arriba, e yCabeceraHoja dónde empieza la cabecera.
const altoAsaHoja float32 = 4

func yCabeceraHoja() float32 { return tema.Espacio(2) + altoAsaHoja + tema.Espacio(2) }

func (l *layoutHojaMovil) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	l.fondo.Move(fyne.NewPos(0, 0))
	l.fondo.Resize(t)

	// Asa superior centrada (36 × 4 dp)
	asaW := float32(36)
	l.asa.Move(fyne.NewPos((t.Width-asaW)/2, tema.Espacio(2)))
	l.asa.Resize(fyne.NewSize(asaW, altoAsaHoja))

	pad, yCab := margenHoja(), yCabeceraHoja()
	ladoCerrar, cabH := ladoBotonDockMovil(), l.altoCabecera()

	l.cerrar.Move(fyne.NewPos(t.Width-pad-ladoCerrar, yCab+(cabH-ladoCerrar)/2))
	l.cerrar.Resize(fyne.NewSize(ladoCerrar, ladoCerrar))

	cabW := max(t.Width-2*pad-ladoCerrar-tema.Espacio(2), 0)
	l.cabecera.Move(fyne.NewPos(pad, yCab+(cabH-l.cabecera.MinSize().Height)/2))
	l.cabecera.Resize(fyne.NewSize(cabW, l.cabecera.MinSize().Height))

	yFil := l.yFilete()
	l.filete.Move(fyne.NewPos(0, yFil))
	l.filete.Resize(fyne.NewSize(t.Width, tema.Borde))

	yCuerpo := yFil + tema.Borde
	l.cuerpo.Move(fyne.NewPos(0, yCuerpo))
	l.cuerpo.Resize(fyne.NewSize(t.Width, max(t.Height-yCuerpo, 0)))
}

// ---- Pestaña 1: Texto ----

var fuentesMovil = []string{"Inter", "Arial", "Georgia", "Times New Roman", "Courier New", "JetBrains Mono"}

// tallasHojaMovil es `SHEET_SIZES` de MobileInspectorSheet.tsx para el stepper de Calcus.
var tallasHojaMovil = []int{8, 9, 10, 11, 12, 14, 16, 18, 20, 24, 28, 36}

func (d *DockMovil) pestanaTextoMovil(refrescar func()) fyne.CanvasObject {
	c := d.ctx
	f := c.formato()
	esHoja := c.Tipo == Hoja
	aplicar := func(cmd Comando, val string) {
		c.Mandar(cmd, val)
		if refrescar != nil {
			refrescar()
		}
	}
	claveResalte := "format.highlight"
	if esHoja {
		claveResalte = "format.fillColor"
	}
	limpiar := NuevoBotonFichaMovil(iconos.EdSinFormato, c.Traducir("format.clear"), false, func() {
		if esHoja {
			aplicar(Comando("clearstyle"), "")
			return
		}
		aplicar(SinFormato, "")
	})
	limpiar.Inerte = c.SoloLectura

	ladoMuestra := max(ui.SueloTactil(tema.Espacio(9)), LadoBotonMovil)
	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		SeccionHojaMovil(c.Traducir("font.family")),
		d.filaFuenteYTamanoMovil(f, aplicar),
		d.filaEstilosMovil(f, aplicar),
		SeccionHojaMovil(c.Traducir("format.textColor")),
		d.rejillaColorTextoMovil(f, ladoMuestra, aplicar),
		SeccionHojaMovil(c.Traducir(claveResalte)),
		d.rejillaColorResalteMovil(f, ladoMuestra, aplicar),
		limpiar,
	)
}

func (d *DockMovil) filaFuenteYTamanoMovil(f Formato, aplicar func(Comando, string)) fyne.CanvasObject {
	c := d.ctx
	ro := c.SoloLectura
	esHoja := c.Tipo == Hoja

	fuente := f.Fuente
	if fuente == "" {
		fuente = "Inter"
	}
	opsFuente := make([]Opcion, len(fuentesMovil))
	for i, n := range fuentesMovil {
		opsFuente[i] = Opcion{Valor: n, Rotulo: n}
	}
	selFuente := NuevoSelectorCinta(c.Traducir("font.family"), 160, opsFuente, fuente, func(val string) {
		if esHoja {
			aplicar(Comando("style"), fmt.Sprintf(`{"font":%q}`, val))
			return
		}
		aplicar(Fuente, val)
	})
	selFuente.Inerte = ro

	ptActual, pasoTam := tamanoTextoMovil(esHoja, f.Tamano, aplicar)
	txtPt := ui.NuevoRotulo(i18n.FormatNumber(c.Loc, ptActual)+" pt", tema.TextoSM, ui.SemiNegrita, "text")
	btnMenos := NuevoBotonCinta(iconos.EdMenos, c.Traducir("format.fontShrink"), func() { pasoTam(-1) })
	btnMas := NuevoBotonCinta(iconos.EdMas, c.Traducir("format.fontGrow"), func() { pasoTam(+1) })
	btnMenos.LadoMin, btnMas.LadoMin = LadoBotonMovil, LadoBotonMovil
	btnMenos.Inerte, btnMas.Inerte = ro, ro
	stepper := container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: -1, AlturaFila: ladoBotonDockMovil()}, btnMenos, txtPt, btnMas)
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: -1, AlturaFila: ladoBotonDockMovil()}, selFuente, stepper)
}

func tamanoTextoMovil(esHoja bool, tamano string, aplicar func(Comando, string)) (float64, func(int)) {
	if esHoja {
		ptActual, idxHoja := 11, 3 // 11 pt por defecto en Calcus
		if n, err := strconv.Atoi(tamano); err == nil && n > 0 {
			ptActual = n
			if i := slices.Index(tallasHojaMovil, n); i >= 0 {
				idxHoja = i
			}
		}
		return float64(ptActual), func(delta int) {
			sig := min(max(idxHoja+delta, 0), len(tallasHojaMovil)-1)
			aplicar(Comando("style"), fmt.Sprintf(`{"size":%d}`, tallasHojaMovil[sig]))
		}
	}
	return PuntosDeFormato(tamano), func(delta int) { aplicar(Tamano, PasoDeTalla(tamano, delta)) }
}

func (d *DockMovil) filaEstilosMovil(f Formato, aplicar func(Comando, string)) fyne.CanvasObject {
	c := d.ctx
	esHoja := c.Tipo == Hoja
	estiloBtn := func(ic iconos.Ed, clave string, act bool, hacer func()) fyne.CanvasObject {
		b := NuevoBotonCinta(ic, c.Traducir(clave), hacer)
		b.Activo = act
		b.Inerte = c.SoloLectura
		b.LadoMin = LadoBotonMovil
		return b
	}
	estilosItems := []fyne.CanvasObject{
		estiloBtn(iconos.EdNegrita, "format.bold", f.Negrita, func() { aplicar(Negrita, "") }),
		estiloBtn(iconos.EdCursiva, "format.italic", f.Cursiva, func() { aplicar(Cursiva, "") }),
		estiloBtn(iconos.EdSubrayado, "format.underline", f.Subrayado, func() {
			if esHoja {
				aplicar(Comando("style"), fmt.Sprintf(`{"u":%t}`, !f.Subrayado))
				return
			}
			aplicar(Subrayado, "")
		}),
		estiloBtn(iconos.EdTachado, "format.strike", f.Tachado, func() {
			if esHoja {
				aplicar(Comando("style"), fmt.Sprintf(`{"s":%t}`, !f.Tachado))
				return
			}
			aplicar(Tachado, "")
		}),
	}
	if c.Tipo == Documento || esHoja {
		estilosItems = append(estilosItems,
			estiloBtn(iconos.EdSuperindice, "format.superscript", false, func() { aplicar(Superindice, "") }),
			estiloBtn(iconos.EdSubindice, "format.subscript", false, func() { aplicar(Subindice, "") }),
		)
	}
	fila := RejillaMovil(len(estilosItems), estilosItems...)
	if suyas := d.fichasDelLienzo("texto", d.CerrarHoja); len(suyas) > 0 {
		return container.New(ui.Columna{Hueco: tema.Espacio(2)}, append([]fyne.CanvasObject{fila}, suyas...)...)
	}
	return fila
}

func (d *DockMovil) rejillaColorTextoMovil(f Formato, lado float32, aplicar func(Comando, string)) fyne.CanvasObject {
	c := d.ctx
	esHoja := c.Tipo == Hoja
	muestras := make([]fyne.CanvasObject, 0, len(PaletaContenido))
	for _, h := range PaletaContenido {
		m := NuevaMuestraColorMovil(h, c.Traducir("palette.color", i18n.Vars{"hex": h}), strings.EqualFold(f.ColorTexto, h), func() {
			if esHoja {
				aplicar(Comando("style"), fmt.Sprintf(`{"color":%q}`, h))
				return
			}
			aplicar(ColorTexto, h)
		})
		m.Inerte = c.SoloLectura
		muestras = append(muestras, m)
	}
	return RejillaMovilAuto(lado, muestras...)
}

func (d *DockMovil) rejillaColorResalteMovil(f Formato, lado float32, aplicar func(Comando, string)) fyne.CanvasObject {
	c := d.ctx
	esHoja := c.Tipo == Hoja
	muestras := make([]fyne.CanvasObject, 0, len(PaletaResaltado))
	for _, h := range PaletaResaltado {
		rot := c.Traducir("palette.color", i18n.Vars{"hex": h})
		activo := strings.EqualFold(f.ColorFondo, h)
		if h == "transparent" {
			rot = c.Traducir("palette.none")
			activo = false
		}
		m := NuevaMuestraColorMovil(h, rot, activo, func() {
			if !esHoja {
				aplicar(Resaltado, h)
				return
			}
			if h == "transparent" {
				aplicar(Comando("style"), `{"fill":null}`)
				return
			}
			aplicar(Comando("style"), fmt.Sprintf(`{"fill":%q}`, h))
		})
		m.Inerte = c.SoloLectura
		muestras = append(muestras, m)
	}
	return RejillaMovilAuto(lado, muestras...)
}

// ---- Pestaña 2: Párrafo / Alineación ----

func (d *DockMovil) pestanaParrafoMovil(refrescar func()) fyne.CanvasObject {
	c := d.ctx
	f := c.formato()
	ro := c.SoloLectura
	esDoc := c.Tipo == Documento

	btn := func(i iconos.Ed, clave string, act bool, cmd Comando, val string) fyne.CanvasObject {
		b := NuevoBotonFichaMovil(i, c.Traducir(clave), act, func() {
			c.Mandar(cmd, val)
			if refrescar != nil {
				refrescar()
			}
		})
		b.Inerte = ro
		return b
	}
	alinear := func(i iconos.Ed, clave string, act bool, cmd Comando, val string) fyne.CanvasObject {
		b := btn(i, clave, act, cmd, val)
		if ficha, ok := b.(*BotonFichaMovil); ok {
			ficha.SoloIcono = true
		}
		return b
	}

	if c.Tipo == Hoja {
		valign := f.AlineacionVertical
		if valign == "" {
			valign = "middle"
		}
		ajustar := NuevoBotonFichaMovil(iconos.EdNinguno, c.Traducir("sheet.wrapText"), f.AjustarTexto, func() {
			parche := `{"wrap":true,"shrink":null}` // ajustar y reducir se excluyen
			if f.AjustarTexto {
				parche = `{"wrap":null}`
			}
			c.Mandar(Comando("style"), parche)
			if refrescar != nil {
				refrescar()
			}
		})
		ajustar.Inerte = ro
		bloques := []fyne.CanvasObject{
			SeccionHojaMovil(c.Traducir("group.alignment")),
			RejillaMovil(3,
				alinear(iconos.EdAlinearIzq, "align.left", f.Alineacion == Izquierda, Comando("align"), "left"),
				alinear(iconos.EdAlinearCentro, "align.center", f.Alineacion == Centro, Comando("align"), "center"),
				alinear(iconos.EdAlinearDer, "align.right", f.Alineacion == Derecha, Comando("align"), "right"),
			),
			SeccionHojaMovil(c.Traducir("sheet.valign")),
			RejillaMovil(3,
				btn(iconos.EdNinguno, "sheet.valign.top", valign == "top", Comando("style"), `{"valign":"top"}`),
				btn(iconos.EdNinguno, "sheet.valign.middle", valign == "middle", Comando("style"), `{"valign":"middle"}`),
				btn(iconos.EdNinguno, "sheet.valign.bottom", valign == "bottom", Comando("style"), `{"valign":"bottom"}`),
			),
			ajustar,
		}
		if l, ok := c.Lienzo.(LienzoDeHoja); ok { // los bordes, el giro y la sangría
			bloques = append(bloques, l.BloquesMovil(c, "alineacion", d.CerrarHoja, refrescar)...)
		}
		bloques = append(bloques, SeccionHojaMovil(c.Traducir("group.merge")),
			RejillaMovil(2,
				btn(iconos.EdCombinar, "sheet.merge.center", false, Comando("merge"), "center"),
				btn(iconos.EdDividirCeldas, "sheet.unmerge", false, Comando("merge"), "unmerge"),
			))
		return container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloques...)
	}

	estilosLista := []fyne.CanvasObject{
		btn(iconos.EdNinguno, "style.normal", f.Titulo == "" || f.Titulo == "p", Titulo, "p"),
		btn(iconos.EdNinguno, "style.h1", f.Titulo == "h1", Titulo, "h1"),
		btn(iconos.EdNinguno, "style.h2", f.Titulo == "h2", Titulo, "h2"),
		btn(iconos.EdNinguno, "style.h3", f.Titulo == "h3", Titulo, "h3"),
	}
	if esDoc {
		estilosLista = append(estilosLista,
			btn(iconos.EdNinguno, "style.h4", f.Titulo == "h4", Titulo, "h4"),
			btn(iconos.EdNinguno, "style.h5", f.Titulo == "h5", Titulo, "h5"),
			btn(iconos.EdNinguno, "style.h6", f.Titulo == "h6", Titulo, "h6"),
			btn(iconos.EdNinguno, "slides.layout.title", f.Titulo == "title", EstiloParrafo, "title"),
			btn(iconos.EdNinguno, "style.subtitle", f.Titulo == "subtitle", EstiloParrafo, "subtitle"),
			btn(iconos.EdNinguno, "style.quote", f.Titulo == "blockquote", Titulo, "blockquote"),
		)
		for _, s := range model.LeerEstilos(f.Estilos) {
			if model.EsDeSiempre(s.ID) {
				continue // ya está arriba
			}
			estilosLista = append(estilosLista, btn(iconos.EdNinguno, s.Nombre, f.Titulo == s.ID || f.EstiloTexto == s.ID, EstiloParrafo, s.ID))
		}
	}
	estilos := RejillaMovil(3, estilosLista...)

	alinLista := []fyne.CanvasObject{
		alinear(iconos.EdAlinearIzq, "align.left", f.Alineacion == Izquierda, AlinearIzq, ""),
		alinear(iconos.EdAlinearCentro, "align.center", f.Alineacion == Centro, AlinearCen, ""),
		alinear(iconos.EdAlinearDer, "align.right", f.Alineacion == Derecha, AlinearDer, ""),
	}
	if esDoc {
		alinLista = append(alinLista, alinear(iconos.EdJustificar, "align.justify", f.Alineacion == Justificado, Justificar, ""))
	}
	alineacion := RejillaMovil(len(alinLista), alinLista...)

	filas := []fyne.CanvasObject{RejillaMovil(2,
		btn(iconos.EdListaPuntos, "list.bullet", f.Puntos, ListaPuntos, ""),
		btn(iconos.EdListaNumeros, "list.number", f.Numeros, ListaNumero, ""),
	)}
	if esDoc {
		filas = append(filas,
			btn(iconos.EdCasilla, "list.check", f.Casillas, ListaCasillas, ""), // a todo lo ancho: son impares
			RejillaMovil(2, append([]fyne.CanvasObject{
				btn(iconos.EdMenosSangria, "indent.decrease", false, MenosSangria, ""),
				btn(iconos.EdMasSangria, "indent.increase", false, MasSangria, ""),
			}, d.fichasDelLienzo("parrafo", d.CerrarHoja)...)...))
	}
	listas := container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...)

	interl := RejillaMovil(4,
		btn(iconos.EdNinguno, "1", false, Interlineado, "1"),
		btn(iconos.EdNinguno, "1.15", false, Interlineado, "1.15"),
		btn(iconos.EdNinguno, "1.5", false, Interlineado, "1.5"),
		btn(iconos.EdNinguno, "2", false, Interlineado, "2"),
	)

	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		SeccionHojaMovil(c.Traducir("group.styles")),
		estilos,
		SeccionHojaMovil(c.Traducir("group.alignment")),
		alineacion,
		SeccionHojaMovil(c.Traducir("group.paragraph")),
		listas,
		SeccionHojaMovil(c.Traducir("paragraph.lineHeight")),
		interl,
	)
}

func (d *DockMovil) pestanaContextoGenerica(cerrar func()) fyne.CanvasObject {
	c := d.ctx
	return container.New(ui.Columna{Hueco: tema.Espacio(2)},
		SeccionHojaMovil(c.Traducir("ribbon.tab.view")),
		RejillaMovil(2,
			NuevoBotonFichaMovil(iconos.EdLibro, c.Traducir("mobile.viewMode"), c.ModoMovil, func() {
				c.AlternarModoMovil()
				cerrar()
			}),
			NuevoBotonFichaMovil(iconos.EdEye, c.Traducir("mobile.readMode"), c.ModoLectura, func() {
				c.PonerModoLectura(!c.ModoLectura)
				cerrar()
			}),
		),
	)
}

func (d *DockMovil) insertarGenerico(cerrar func()) fyne.CanvasObject {
	c := d.ctx
	ro := c.SoloLectura
	ficha := func(i iconos.Ed, clave string, fn func()) fyne.CanvasObject {
		b := NuevoBotonFichaMovil(i, c.Traducir(clave), false, func() {
			fn()
			cerrar()
		})
		b.Inerte = ro
		return b
	}
	return RejillaMovil(2,
		ficha(iconos.EdTabla, "insert.table", func() { c.Mandar(InsertarTabla, "3x3") }),
		ficha(iconos.EdSeparador, "insert.horizontalRule", func() { c.Mandar(InsertarRegla, "") }),
		ficha(iconos.EdIndice, "ref.toc", func() { c.Mandar(InsertarIndice, "") }),
		ficha(iconos.EdComentarioNuevo, "insert.comment", func() { c.AbrirPanel(PanelComentarios) }),
	)
}

// ---- Hoja «Más opciones» (⋯) ----

func (d *DockMovil) cuerpoMasMovil(cerrar, refrescar func()) fyne.CanvasObject {
	resumen, total := d.bloqueResumenYZoomMovil(refrescar)
	vista := d.bloquesVistaMasMovil(cerrar, refrescar, total)
	paneles := d.bloquesPanelesMasMovil(cerrar)
	herr := d.bloquesHerramientasMasMovil(cerrar)
	exp := d.bloquesExportarMasMovil(cerrar)
	bloques := make([]fyne.CanvasObject, 0, 1+len(vista)+len(paneles)+len(herr)+len(exp))
	bloques = append(bloques, resumen)
	bloques = append(bloques, vista...)
	bloques = append(bloques, paneles...)
	bloques = append(bloques, herr...)
	bloques = append(bloques, exp...)
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloques...)
}

func (d *DockMovil) bloqueResumenYZoomMovil(refrescar func()) (fyne.CanvasObject, int) {
	c := d.ctx
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())

	unidad, total, palabras := 1, 1, 0
	if c.Lienzo != nil {
		unidad, total, palabras = c.Lienzo.Estadisticas()
	}
	clavePos := "status.page"
	switch c.Tipo {
	case Hoja:
		clavePos = "status.sheet"
	case Presentacion:
		clavePos = "status.slide"
	case Documento:
	}
	resumen := c.Traducir(clavePos, i18n.Vars{"page": unidad, "pages": total})
	if c.Tipo == Documento {
		resumen += " · " + c.Traducir("status.words", i18n.Vars{"count": palabras})
	}
	lblResumen := ui.NuevoParrafo(resumen, tema.TextoXS, ui.Medio, "text-muted", v)

	ref := func() {
		if refrescar != nil {
			refrescar()
		}
	}
	zoomMenos := NuevoBotonCinta(iconos.EdMenos, c.Traducir("status.zoom.out"), func() { c.AjustarZoom(-ZoomPaso); ref() })
	zoomMenos.LadoMin = LadoBotonMovil
	zoomMenos.Inerte = c.Zoom <= ZoomMin
	zoomReset := NuevoBotonFichaMovil(iconos.EdNinguno, strconv.Itoa(c.Zoom)+" %", false, func() { c.PonerZoom(100); ref() })
	zoomMas := NuevoBotonCinta(iconos.EdMas, c.Traducir("status.zoom.in"), func() { c.AjustarZoom(+ZoomPaso); ref() })
	zoomMas.LadoMin = LadoBotonMovil
	zoomMas.Inerte = c.Zoom >= ZoomMax
	filaZoom := container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: -1, AlturaFila: ladoBotonDockMovil()}, zoomMenos, zoomReset, zoomMas)
	return container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, lblResumen, filaZoom), total
}

func (d *DockMovil) bloquesVistaMasMovil(cerrar, refrescar func(), total int) []fyne.CanvasObject {
	c := d.ctx
	switch c.Tipo {
	case Documento:
		vistaItems := []fyne.CanvasObject{
			NuevoBotonFichaMovil(iconos.EdLibro, c.Traducir("mobile.viewMode"), c.ModoMovil, func() {
				c.AlternarModoMovil()
				if refrescar != nil {
					refrescar()
				}
			}),
			NuevoBotonFichaMovil(iconos.EdEye, c.Traducir("mobile.readMode"), c.ModoLectura, func() {
				c.PonerModoLectura(!c.ModoLectura)
				cerrar()
			}),
		}
		if c.AlternarRastreo != nil {
			enRastreo := c.EnRastreo != nil && c.EnRastreo()
			b := NuevoBotonFichaMovil(iconos.EdRevision, c.Traducir("review.track"), enRastreo, func() {
				c.AlternarRastreo()
				if refrescar != nil {
					refrescar()
				}
			})
			b.Inerte = c.SoloLectura
			vistaItems = append(vistaItems, b)
		}
		vistaItems = append(vistaItems, d.fichasDelLienzo("mas", cerrar)...)
		return []fyne.CanvasObject{SeccionHojaMovil(c.Traducir("ribbon.tab.view")), RejillaMovil(2, vistaItems...)}
	case Presentacion:
		presentar := func(i iconos.Ed, clave string, f func()) fyne.CanvasObject {
			b := NuevoBotonFichaMovil(i, c.Traducir(clave), false, func() { cerrar(); f() })
			b.Inerte = f == nil
			return b
		}
		btnDel := NuevoBotonFichaMovil(iconos.EdPapelera, c.Traducir("slides.delete"), false, func() {
			cerrar()
			if c.EliminarDiapo != nil {
				c.EliminarDiapo()
			}
		})
		btnDel.Inerte = c.SoloLectura || total <= 1 || c.EliminarDiapo == nil
		return []fyne.CanvasObject{
			SeccionHojaMovil(c.Traducir("group.slideshow")),
			RejillaMovil(1, // enteras: en media fila las dos se quedaban en «Presentar desde e…»
				presentar(iconos.EdPresentar, "slides.present.fromHere", c.Presentar),
				presentar(iconos.EdPresentarInicio, "slides.present.fromStart", c.PresentarInicio),
				presentar(iconos.EdPresentarPases, "slides.shows", c.PresentarPases)),
			RejillaMovil(2, presentar(iconos.EdCronometro, "slides.rehearse", c.Ensayar), btnDel),
		}
	case Hoja:
		if l, ok := c.Lienzo.(LienzoDeHoja); ok {
			return l.BloquesMovil(c, "mas", cerrar, refrescar)
		}
		return nil
	default:
		return nil
	}
}

// fichasDelLienzo son las que aporta el folio o el editor de diapositivas a esa pestaña.
func (d *DockMovil) fichasDelLienzo(pestana string, cerrar func()) []fyne.CanvasObject {
	if l, ok := d.ctx.Lienzo.(LienzoConFichas); ok {
		return l.FichasMovil(pestana, cerrar)
	}
	return nil
}

func (d *DockMovil) bloquesPanelesMasMovil(cerrar func()) []fyne.CanvasObject {
	c := d.ctx
	abrirPanel := func(p Panel) func() {
		return func() {
			cerrar()
			c.AbrirPanel(p)
		}
	}
	paneles := []fyne.CanvasObject{
		NuevoBotonFichaMovil(iconos.EdBuscar, c.Traducir("rail.search.title"), c.Panel == PanelBuscar, abrirPanel(PanelBuscar)),
		NuevoBotonFichaMovil(iconos.EdEsquema, c.Traducir("rail.outline.title"), c.Panel == PanelEsquema, abrirPanel(PanelEsquema)),
		NuevoBotonFichaMovil(iconos.EdComentarios, c.Traducir("rail.comments.title"), c.Panel == PanelComentarios, abrirPanel(PanelComentarios)),
		NuevoBotonFichaMovil(iconos.EdRevision, c.Traducir("rail.review.title"), c.Panel == PanelRevision, abrirPanel(PanelRevision)),
	}
	if c.Tipo != Hoja {
		paneles = append(paneles, NuevoBotonFichaMovil(iconos.EdAccesibilidad, c.Traducir("accessibility.title"),
			c.Panel == PanelAccesibilidad, abrirPanel(PanelAccesibilidad)))
	}
	if c.Actividad != nil {
		paneles = append(paneles, NuevoBotonFichaMovil(iconos.EdHistorial, c.Traducir("rail.activity.title"),
			c.Panel == PanelActividad, abrirPanel(PanelActividad)))
	}
	if c.IA {
		paneles = append(paneles, NuevoBotonFichaMovil(iconos.EdIA, c.Traducir("rail.ai.title"), c.Panel == PanelIA, abrirPanel(PanelIA)))
	}
	paneles = append(paneles, NuevoBotonFichaMovil(iconos.EdAjustes, c.Traducir("view.settingsPanel"), c.Ajustes, func() {
		cerrar()
		c.Ajustes = !c.Ajustes
		if c.Refrescar != nil {
			c.Refrescar()
		}
	}))
	return []fyne.CanvasObject{SeccionHojaMovil(c.Traducir("mobile.panels")), RejillaMovil(2, paneles...)}
}

func (d *DockMovil) bloquesHerramientasMasMovil(cerrar func()) []fyne.CanvasObject {
	c := d.ctx
	var herr []fyne.CanvasObject
	if c.Compartir != nil && !c.sinCompartir() {
		b := NuevoBotonFichaMovil(iconos.EdCompartir, c.Traducir("header.share"), false, func() {
			cerrar()
			c.Compartir(d.anclaCompartir())
		})
		b.Inerte = c.SinRed
		herr = append(herr, b)
	}
	if c.GuardarEnDrive != nil {
		b := NuevoBotonFichaMovil(iconos.EdDescargar, c.Traducir("file.saveToDrive"), false, func() {
			cerrar()
			c.GuardarEnDrive()
		})
		b.Inerte = c.SinRed
		herr = append(herr, b)
	}
	if c.GuardarVersion != nil {
		b := NuevoBotonFichaMovil(iconos.EdHistorial, c.Traducir("file.saveVersion"), false, func() {
			cerrar()
			if fn := c.preguntarVersion(d.anclaCompartir()); fn != nil {
				fn()
			}
		})
		b.Inerte = c.SinRed
		herr = append(herr, b)
	}
	if c.HacerCopia != nil {
		b := NuevoBotonFichaMovil(iconos.EdCopiar, c.Traducir("copy.action"), false, func() {
			cerrar()
			c.copiar()
		})
		b.Inerte = c.SinRed || c.Copiando
		herr = append(herr, b)
	}
	if len(herr) == 0 {
		return nil
	}
	return []fyne.CanvasObject{SeccionHojaMovil(c.Traducir("mobile.tools")), RejillaMovil(2, herr...)}
}

func (d *DockMovil) bloquesExportarMasMovil(cerrar func()) []fyne.CanvasObject {
	c := d.ctx
	if c.Exportar == nil {
		return nil
	}
	var exports []fyne.CanvasObject
	for _, cmd := range office.Exports() {
		fmtID := cmd.ID
		clave := rotuloFormato(c.Tipo, fmtID)
		if clave == "" {
			continue
		}
		b := NuevoBotonFichaMovil(iconos.EdDescargar, c.Traducir(clave), false, func() {
			cerrar()
			c.Exportar(fmtID)
		})
		b.Inerte = !cmd.Available(c.SinRed, c.Exportando != "")
		exports = append(exports, b)
	}
	if len(exports) == 0 {
		return nil
	}
	if c.Tipo == Presentacion && c.Imprimir != nil {
		b := NuevoBotonFichaMovil(iconos.EdImprimir, c.Traducir("slides.print"), false, func() {
			cerrar()
			c.Imprimir()
		})
		b.Inerte = c.SinRed || c.Exportando != ""
		exports = append(exports, b)
	}
	return []fyne.CanvasObject{SeccionHojaMovil(c.Traducir("mobile.export")), RejillaMovil(2, exports...)}
}
