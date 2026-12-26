// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Los artículos del documento: textos que siguen de una zona a otra, en otra columna o en otra
// página. Aquí están su lista bajo el índice, la franja con la que se leen y se marcan, y sus
// zonas sobre la página. Es `Articulos.tsx`.

const opCambiarArticulo = "cambiar-articulo"

// ---- La lista ----

type panelArticulos struct {
	listaPlegada
	leidos []motor.Articulo
}

// articulos es la sección, si hay alguno o se está editando el índice, y ya no se va.
func (l *PanelLateral) articulos(ancho float32) []fyne.CanvasObject {
	if l.articulosP == nil {
		if l.c.Articulos == 0 && l.indiceP == nil {
			return nil
		}
		x := &panelArticulos{}
		x.listaPlegada = listaPlegada{
			l: l, titulo: "pdf.article.title", ayuda: "pdf.article.help",
			total: func() int { return l.c.Articulos },
			pedir: x.pedir, desplegado: x.desplegado, menus: x.menus,
		}
		l.articulosP = x
	}
	return []fyne.CanvasObject{l.articulosP.enElPanel(ancho)}
}

func (x *panelArticulos) pedir(listo func(error)) {
	p := x.l.pant
	doc := p.doc
	if doc == nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r struct {
			Articulos []motor.Articulo `json:"articulos"`
		}
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "articulos"}, &r)
		fyne.Do(func() {
			defer p.avisarRed()
			if err == nil {
				x.leidos = r.Articulos
			}
			listo(err)
		})
	}()
}

func (x *panelArticulos) desplegado(ancho float32, quieto bool) []fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, len(x.leidos))
	for i, a := range x.leidos {
		filas[i] = x.fila(x.filaDe(a, i), ancho, quieto)
	}
	return []fyne.CanvasObject{
		container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...),
		x.botonDePoner(x.t("pdf.article.add"), quieto, func() {
			x.tras = trasUnCambio{lugar: -1}
			x.l.pant.marcarArticulo(nil, nil)
		}),
	}
}

func (x *panelArticulos) menus() []menuDeFila {
	out := make([]menuDeFila, len(x.leidos))
	for i, a := range x.leidos {
		out[i] = menuDeFila{strconv.Itoa(i), x.nombre(a)}
	}
	return out
}

func (x *panelArticulos) nombre(a motor.Articulo) string {
	if a.Titulo == "" {
		return x.t("pdf.article.untitled")
	}
	return a.Titulo
}

func (x *panelArticulos) filaDe(a motor.Articulo, i int) filaPlegada {
	p, nombre := x.l.pant, x.nombre(a)
	m := Marcador{Titulo: nombre, Pagina: -1}
	if len(a.Cajas) > 0 {
		m.Pagina = a.Cajas[0].Pagina
	}
	return filaPlegada{
		id: strconv.Itoa(i), m: m,
		ir: func() {
			x.tras = trasUnCambio{nombre, i}
			p.seguirArticulo(motor.Articulo{Titulo: nombre, Cajas: a.Cajas}, 0)
		},
		detalle:  x.l.t("pdf.article.areas", i18n.Vars{"n": strconv.Itoa(len(a.Cajas))}),
		opciones: x.l.t("pdf.article.options", i18n.Vars{"v": nombre}),
		menu: []opcionDeFila{
			{"file.rename", func() {
				p.preguntar(x.t("pdf.article.name"), a.Titulo, true, func(titulo string) {
					if titulo = strings.TrimSpace(titulo); titulo != a.Titulo {
						x.cambiar(motor.CambioDeArticulo{Cual: &i, Titulo: titulo}, trasUnCambio{titulo, i})
					}
				})
			}},
			{"pdf.article.change", func() {
				x.tras = trasUnCambio{nombre, i}
				p.marcarArticulo(a.Cajas, &i)
			}},
			{"pdf.article.remove", func() {
				p.confirmar(x.l.t("pdf.article.confirm", i18n.Vars{"v": nombre}), x.t("pdf.article.remove"), func() {
					x.cambiar(motor.CambioDeArticulo{Cual: &i, Quitar: true}, trasUnCambio{lugar: i})
				})
			}},
		},
	}
}

func (x *panelArticulos) cambiar(c motor.CambioDeArticulo, tras trasUnCambio) {
	x.tras = tras
	x.l.pant.Aplicar(api.PDFCambio{Op: opCambiarArticulo, Datos: c}, x.t("pdf.saved.annotated"), nil)
}

// ---- En la pantalla ----

// enArticulos es lo que se está haciendo con uno: leerlo o marcar sus zonas.
type enArticulos struct {
	// sigue es el que se lee y en, por qué zona se va.
	sigue *motor.Articulo
	en    int
	// ajuste y zoom son los que había, que vuelven al dejarlo.
	ajuste Ajuste
	zoom   float64

	marcando bool
	zonas    []motor.CajaDeArticulo
	// cual es el que cambia de zonas; nil, uno nuevo.
	cual *int

	// mandos son los de la franja y numeros, los de las zonas.
	mandos, numeros mandos
	// entra: el foco pasa a la franja, que se acaba de abrir.
	entra bool
}

func (a *enArticulos) activo() bool { return a.sigue != nil || a.marcando }

// seguirArticulo lleva a una de sus zonas y la deja al ancho de la ventana.
func (p *Pantalla) seguirArticulo(a motor.Articulo, en int) {
	e := &p.articulos
	e.marcando, e.zonas, e.cual = false, nil, nil
	c := a.Cajas[en]
	p.barra.Herramienta = Mano
	p.pararBajada()
	p.trabajarEnLaPagina()
	if e.sigue == nil {
		p.rastro = p.rastro.saltar(p.PaginaActual, c.Pagina+1)
		e.ajuste, e.zoom, e.entra = p.Ajuste, p.Zoom, true
	}
	e.sigue, e.en = &a, en
	if p.giro != 0 {
		p.ponerGiro(0)
	}
	if c.Pagina < len(p.hojas) && p.desplazar != nil {
		const aire = 48
		rect := c.Rect
		ancho := float64(p.desplazar.Size().Width-aire) / p.hojas[c.Pagina].cajaVista(rect).Ancho
		p.Ajuste = AjusteLibre
		p.ponerZoom(min(max(ancho, zoomMinimo), 2))
		p.pararSalto()
		p.verEnLaHoja(zonaDeHoja{pagina: c.Pagina + 1, caja: &rect})
		p.pedirLote(c.Pagina + 1)
	} else {
		p.irSinApuntar(c.Pagina + 1)
	}
	p.PanelAbierto = false
	p.articulosAlDia()
}

// dejarArticulo termina de leer o de marcar.
func (p *Pantalla) dejarArticulo() {
	e := &p.articulos
	if e.sigue != nil {
		p.Ajuste = e.ajuste
		if e.ajuste == AjusteLibre {
			p.ponerZoom(e.zoom)
		} else {
			p.encuadrar()
		}
	}
	p.olvidarArticulo()
	p.articulosAlDia()
}

// marcarArticulo empieza a marcar las zonas de uno nuevo o, con cual, de ese.
func (p *Pantalla) marcarArticulo(zonas []motor.CajaDeArticulo, cual *int) {
	if p.articulos.sigue != nil {
		p.dejarArticulo()
	}
	e := &p.articulos
	e.marcando, e.zonas, e.cual, e.entra = true, slices.Clone(zonas), cual, true
	p.barra.Herramienta = MarcarArticulo
	p.PanelAbierto = false
	p.articulosAlDia()
}

// olvidarArticulo: lo de un documento no vale con otro, ni con otras páginas.
func (p *Pantalla) olvidarArticulo() {
	if p.barra.Herramienta == MarcarArticulo {
		p.barra.Herramienta = Mano
	}
	e := &p.articulos
	e.sigue, e.marcando, e.zonas, e.cual = nil, false, nil, nil
}

func (p *Pantalla) articulosAlDia() {
	p.refrescarMarcas()
	p.Recomponer()
}

func (p *Pantalla) ponerZona(pagina int, rect Rect) {
	if e := &p.articulos; e.marcando {
		e.zonas = append(e.zonas, motor.CajaDeArticulo{Pagina: pagina, Rect: rect})
		p.articulosAlDia()
	}
}

// guardarArticulo pregunta cómo se llama si es nuevo. Las zonas solo se sueltan si se guardaron.
func (p *Pantalla) guardarArticulo() {
	c := motor.CambioDeArticulo{Cual: p.articulos.cual, Cajas: p.articulos.zonas}
	aplicar := func() {
		p.Aplicar(api.PDFCambio{Op: opCambiarArticulo, Datos: c}, p.t("pdf.saved.annotated"), func(hecho bool) {
			if hecho {
				p.dejarArticulo()
			}
		})
	}
	if c.Cual != nil {
		aplicar()
		return
	}
	p.preguntar(p.t("pdf.article.name"), "", true, func(titulo string) {
		c.Titulo = strings.TrimSpace(titulo)
		aplicar()
	})
}

// franjaArticulos es con la que se pasa de una zona a otra, o se guardan las marcadas.
func (p *Pantalla) franjaArticulos() fyne.CanvasObject {
	e := &p.articulos
	e.mandos.empezar()
	if !e.activo() {
		return nil
	}
	boton := func(nombre, texto string, fuerte, inerte bool, f func()) fyne.CanvasObject {
		b := mandoDe(&e.mandos, nombre, func() *Accion {
			b := accionDeFranja("", "text", false, nil)
			b.PY = tema.Espacio(1)
			if fuerte {
				b.PX, b.Subrayado, b.Peso = tema.Espacio(3), false, ui.Medio
				b.Fondo, b.FondoEncima, b.Tinta = "primary", "primary-hover", "on-primary"
			}
			return b
		})
		b.Texto, b.Nombre, b.AlPulsar, b.Inerte = texto, texto, f, inerte
		b.Refresh()
		return paraElDedo(b)
	}
	if e.sigue == nil {
		return p.franjaDeMarcar(boton)
	}
	paso := func(clave string, de int) fyne.CanvasObject {
		en := e.en + de
		return boton(clave, p.t(clave), de > 0, en < 0 || en >= len(e.sigue.Cajas), func() { p.seguirArticulo(*e.sigue, en) })
	}
	return p.franjaDeMandos(e.sigue.Titulo+" · "+p.tv("pdf.article.reading", i18n.Vars{"n": strconv.Itoa(e.en + 1), "total": strconv.Itoa(len(e.sigue.Cajas))}),
		paso("nav.previous", -1), paso("nav.nextItem", 1), boton("cerrar", p.t("pdf.close"), false, false, p.dejarArticulo))
}

func (p *Pantalla) franjaDeMarcar(boton func(nombre, texto string, fuerte, inerte bool, f func()) fyne.CanvasObject) fyne.CanvasObject {
	e := &p.articulos
	var mandos []fyne.CanvasObject
	if p.barra.Herramienta != MarcarArticulo {
		mandos = append(mandos, boton("seguir", p.t("pdf.article.resume"), false, false, func() {
			p.barra.Herramienta = MarcarArticulo
			p.articulosAlDia()
		}))
	}
	pag, _ := p.paginaDe(p.PaginaActual)
	mandos = append(mandos,
		boton("pagina", p.tv("pdf.article.page", i18n.Vars{"n": p.Contenido.NombreDePagina(pag.Numero)}), false, pag.Numero == 0, func() { p.ponerZona(pag.Numero-1, pag.Caja) }),
		boton("cancelar", p.t("pdf.cancel"), false, false, p.dejarArticulo),
		boton("guardar", p.t("action.save"), true, p.Trabajando || len(e.zonas) == 0, p.guardarArticulo))
	return p.franjaDeMandos(p.t("pdf.article.mark")+" "+p.tv("pdf.article.areas", i18n.Vars{"n": strconv.Itoa(len(e.zonas))}), mandos...)
}

// recogerFocoDeArticulos: al abrirse la franja el teclado entra en ella, si lo que se pulsó ya no
// está pasa a lo que quede y, al cerrarse, vuelve a la lista.
func (p *Pantalla) recogerFocoDeArticulos() {
	e := &p.articulos
	entra := e.entra
	e.entra = false
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil || c.Focused() == nil || !entra && !e.mandos.perdido(c.Focused()) && !e.numeros.perdido(c.Focused()) {
		return
	}
	a := e.mandos.puestos["pagina"]
	switch {
	case e.sigue != nil:
		a = e.mandos.puestos["nav.nextItem"]
	case !e.marcando && p.panel != nil && p.panel.articulosP != nil:
		a = p.panel.articulosP.dondeToca()
	}
	if f, es := a.(fyne.Focusable); es {
		c.Focus(f)
	} else {
		c.Unfocus()
	}
}

// ---- Sobre la página ----

// marcasDeArticulo son la zona que se lee o las que se marcan, si caen en esa página.
func (p *Pantalla) marcasDeArticulo(pag Pagina) []Marca {
	e := &p.articulos
	zonas := e.zonas
	if e.sigue != nil {
		zonas = e.sigue.Cajas[e.en : e.en+1]
	}
	var out []Marca
	for _, z := range zonas {
		if z.Pagina == pag.Numero-1 {
			x := &cajaDeEtiqueta{dibujoDeCaja: dibujoDeCaja{papel: p.papel}}
			x.ExtendBaseWidget(x)
			out = append(out, Marca{Rect: z.Rect, objeto: x})
		}
	}
	return out
}

// numeroDeZona va en la esquina de una zona marcada; pulsarlo la quita.
type numeroDeZona struct {
	*Accion
	rect Rect
}

// numerosDeZonas son los de esa página, en la ventana en la que se marca.
func (p *Pantalla) numerosDeZonas(pag Pagina) []numeroDeZona {
	if !p.enLaActiva() {
		return nil
	}
	var out []numeroDeZona
	for i, z := range p.articulos.zonas {
		if z.Pagina != pag.Numero-1 {
			continue
		}
		n := strconv.Itoa(i + 1)
		out = append(out, numeroDeZona{mandoDe(&p.articulos.numeros, n, func() *Accion {
			b := NuevaAccion(n, func() {
				p.articulos.zonas = slices.Delete(p.articulos.zonas, i, i+1)
				p.articulosAlDia()
			})
			b.Nombre = p.tv("pdf.article.unmark", i18n.Vars{"n": n})
			b.Fondo, b.FondoEncima, b.Tinta = "primary", "primary-hover", "on-primary"
			paraElDedo(b)
			b.Alto = max(b.Alto, tema.Espacio(6))
			b.Ancho = max(MedidaAccion(b).Width, b.Alto)
			return b
		}), z.Rect})
	}
	return out
}
