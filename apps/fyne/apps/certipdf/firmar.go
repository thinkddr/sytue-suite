// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

/*
FIRMAR (`Firmar` de `Paneles.tsx`), de las cuatro maneras de la web: a mano, desde una
imagen, con un certificado EN FICHERO (.p12 o PEM, que firma el motor en el servidor) y
con la aplicación oficial del país.

Y lo que la web no puede: firmar con el certificado del SISTEMA —las tarjetas y el DNIe
por PKCS#11, y los almacenes del sistema según lleguen— en dos pasos, sin que la clave
salga del equipo (firmasistema.go, ADR 0051). «¿Tu certificado está en el sistema…?»
sigue explicando, como en la web, cómo firmarlo con la aplicación de tu país.
*/

// La resolución interna del lienzo de firma (`width={480} height={148}`).
const anchoLienzo, altoLienzo = 480.0, 148.0

// modosDeFirma son las pestañas, en su orden.
var modosDeFirma = []modoDeDialogo{
	{"mano", "pdf.dialog.firmar.modo.mano"},
	{"imagen", "pdf.dialog.firmar.modo.imagen"},
	{"certificado", "pdf.dialog.firmar.modo.certificado"},
	{"oficial", "pdf.dialog.firmar.modo.oficial"},
}

// ficheroElegido es lo que dejó un `<input type="file">`: su nombre y sus bytes.
type ficheroElegido struct {
	nombre string
	datos  []byte
}

// dialogoFirmar es el estado del diálogo.
type dialogoFirmar struct {
	a      *dialogoAbierto
	modo   string
	lienzo *lienzoFirma
	imagen ficheroElegido
	// El certificado: un .p12, o el certificado y la clave en PEM.
	pkcs12, certificado, clavePrivada ficheroElegido
	claveP12, motivo, lugar, pagina   *ui.Entrada
	visible, varias, bloquear         bool
	// cuales son las páginas, si se firma en varias.
	cuales *campoDePaginas
	// posicion es dónde cae la firma visible (firmaposicion.go); miniatura, la que se
	// pinta ahora, para saber si escribir otra página la cambia.
	posicion  PosicionFirma
	miniatura *miniaturaFirma
	// recuadro es el dibujado, en fracciones de la caja (`dibujo` de la web); dibujo, el
	// área donde se dibuja ahora mismo.
	recuadro       *Rect
	dibujo         *dibujoFirma
	sistemaAbierto bool
	// La aplicación oficial.
	lanzada, errorOficial, subiendo bool
	// sistema es la firma con el certificado del sistema (firmasistema.go).
	sistema firmaSistema
	// sello es quién sellará lo que se firme aquí (firmasello.go).
	sello selloDelServicio
	// recordar es la casilla «Recordar mi firma»; guardada, que la cuenta ya tenía una al
	// abrir el diálogo (desmarcar la casilla y firmar la olvida).
	recordar, guardada bool
	// campo es el campo de firma vacío en que se firma, si se abrió desde él: la firma
	// va DENTRO, en su sitio y con su tamaño, y con lo que pida. Solo con certificado:
	// dibujar una rúbrica no firma el campo.
	campo *Campo
}

// enCampo es firmar dentro de `c`; nil, donde se elija.
func (d *dialogoFirmar) enCampo(c *Campo) *dialogoFirmar {
	if c == nil {
		return d
	}
	d.campo, d.modo = c, "certificado"
	// Con motivo fijo, el primero de los del formulario: es el que pondría el motor.
	if s := c.Firma; s != nil && s.MotivoFijo && len(s.Motivos) > 0 {
		d.motivo.PonerTexto(s.Motivos[0])
	}
	return d
}

// semilla es lo que pide el campo en que se firma, o nil.
func (d *dialogoFirmar) semilla() *FirmaDelCampo {
	if d.campo == nil {
		return nil
	}
	return d.campo.Firma
}

// certificaElCampo dice si el campo decide certificar (su /MDP) y qué: la casilla lo
// enseña y no se toca.
func (d *dialogoFirmar) certificaElCampo() (certifica, decide bool) {
	if s := d.semilla(); s != nil && s.Certifica != 0 {
		return s.Certifica > 0, true
	}
	return false, false
}

// certificar es lo que va como «Bloquear»: lo que pide el campo o lo elegido.
func (d *dialogoFirmar) certificar() bool {
	if certifica, decide := d.certificaElCampo(); decide {
		return certifica
	}
	return d.bloquear
}

// RubricaGuardada es la rúbrica de la cuenta de Sytue ID (`*api.Account`), la misma que
// usa la web (`/api/pdf-rubrica`). Antes el nativo no la leía: quien la había guardado
// firmando en la web tenía que dibujarla otra vez, y lo dibujado aquí no se recordaba.
type RubricaGuardada interface {
	Rubrica(ctx context.Context) (api.Trazos, error)
	GuardarRubrica(ctx context.Context, trazos api.Trazos) error
	OlvidarRubrica(ctx context.Context) error
}

func nuevoDialogoFirmar(a *dialogoAbierto) *dialogoFirmar {
	d := &dialogoFirmar{a: a, modo: "mano", visible: true, posicion: posicionesFirma[0], cuales: a.campoConCuales()}
	d.lienzo = nuevoLienzoFirma(func() { a.rehacer() })
	d.claveP12 = entradaDialogo("", 0)
	d.claveP12.Contrasena(true)
	d.motivo, d.lugar = entradaDialogo("", 0), entradaDialogo("", 0)
	d.pagina = ui.NuevaEntrada("").ConPropia(ui.CampoPropio{MargenX: tema.Espacio(1.5), MargenY: tema.Espacio(1), Texto: tema.TextoXS, Borde: "border", Tactil: true})
	d.pagina.Radio, d.pagina.Ancho = tema.RadioMD, tema.Espacio(16)
	d.pagina.PonerTexto("1")
	if r := a.p.Rubrica; r != nil {
		d.leerRubrica(r)
	}
	// Otra página puede tener otro tamaño: la miniatura y su recuadro la siguen, como en
	// la web. Solo se rehace si cambia lo pintado, no a cada tecla.
	d.pagina.AlCambiar(func(string) {
		if m := d.miniatura; m != nil {
			if p, _ := paginaParaFirmar(d.paginas(), d.numeroDePagina()); p.Numero != m.pagina.Numero || d.rectVisible() != m.rect {
				a.rehacer()
			}
		}
	})
	return d
}

// leerRubrica trae la guardada, como `rubrica.leer` de la web: si la hay, la casilla
// sale marcada y la rúbrica se pone en el lienzo, salvo que ya se haya empezado a
// dibujar, que no se pisa. Si no se puede leer, se firma igual: es una comodidad.
func (d *dialogoFirmar) leerRubrica(r RubricaGuardada) {
	ctx := d.a.p.ctx
	go func() {
		ctx, parar := context.WithTimeout(ctx, plazo)
		defer parar()
		trazos, err := r.Rubrica(ctx)
		if err != nil || len(trazos) == 0 {
			return
		}
		fyne.Do(func() {
			if d.a.p.dialogo != d.a {
				return // el diálogo ya se cerró
			}
			d.guardada, d.recordar = true, true
			if len(d.lienzo.trazos) == 0 && !d.lienzo.dibujando {
				d.lienzo.trazos = trazos
				d.lienzo.Refresh()
			}
			d.a.rehacer()
		})
	}()
}

// recordarRubrica guarda la dibujada con la casilla marcada, u olvida la guardada si
// se desmarcó; sin la casilla nunca se guarda. Como en la web, de mejor esfuerzo y sin
// esperar: recordarla no puede retrasar ni impedir que se firme este documento. Solo a
// mano, que es lo único con trazos.
func (d *dialogoFirmar) recordarRubrica() {
	r := d.a.p.Rubrica
	if r == nil || d.modo != "mano" || (!d.recordar && !d.guardada) {
		return
	}
	// La copia se hace aquí, en el hilo de la interfaz: el lienzo es suyo.
	trazos, guardar := api.RedondearRubrica(d.lienzo.trazos), d.recordar
	ctx := d.a.p.ctx
	go func() {
		ctx, parar := context.WithTimeout(ctx, plazo)
		defer parar()
		if guardar {
			_ = r.GuardarRubrica(ctx, trazos)
			return
		}
		_ = r.OlvidarRubrica(ctx)
	}()
}

// listo es si hay algo que firmar: la oficial nunca, porque se firma fuera.
func (d *dialogoFirmar) listo() bool {
	switch d.modo {
	case "mano":
		for _, t := range d.lienzo.trazos {
			if len(t) > 1 {
				return true
			}
		}
		return false
	case "imagen":
		return d.imagen.datos != nil
	case "certificado":
		return d.pkcs12.datos != nil || (d.certificado.datos != nil && d.clavePrivada.datos != nil)
	}
	return false
}

// extensionesPNGyJPEG es el `accept="image/png,image/jpeg"` de la web.
var extensionesPNGyJPEG = []string{"png", "jpg", "jpeg"}

func (d *dialogoFirmar) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	partes := []fyne.CanvasObject{d.pestanas()}
	if d.campo != nil {
		partes = append(partes, d.notasDelCampo(ancho))
	}
	switch d.modo {
	case "mano":
		partes = append(partes, d.aMano(ancho))
	case "imagen":
		partes = append(partes, conRotulo(a.t("pdf.dialog.firmar.imagen"),
			d.campoFichero(&d.imagen, a.t("pdf.dialog.firmar.imagen"), extensionesPNGyJPEG...), notaDialogo(a.t("pdf.dialog.firmar.imagenHelp"), ancho)))
	case "certificado":
		partes = append(partes, d.conCertificado(ancho))
	case "oficial":
		partes = append(partes, d.oficial(ancho))
	}
	d.miniatura, d.dibujo = nil, nil
	// En un campo, el sitio es el suyo: ni recuadro ni página que elegir.
	if d.campo == nil && d.modo != "oficial" {
		partes = append(partes, d.opciones(ancho))
		if d.enVarias() {
			partes = append(partes, d.cuales.vista(a.p.tv, "", ancho))
			if d.modo == "certificado" {
				partes = append(partes, notaDialogo(a.t("pdf.dialog.firmar.somePagesCert"), ancho))
			}
		}
		if d.visible {
			partes = append(partes, d.posicionDeFirma(ancho))
		}
	}
	if d.modo == "certificado" {
		partes = append(partes, d.bloquearDespues(ancho))
	}
	verdad := "pdf.dialog.firmar.truthManuscrita"
	if d.modo == "certificado" {
		verdad = "pdf.dialog.firmar.truth"
	}
	partes = append(partes, avisoAmbar(a.t(verdad), ancho))
	a.botonesDialogo(d.firmar)
	// «Aplicar» apagado hasta que haya algo que firmar.
	if a.botonAplicar != nil {
		a.botonAplicar.Inerte = a.botonAplicar.Inerte || !d.listo()
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, partes...)
}

// pestanas es la tira de los cuatro modos; en un campo, solo el certificado.
func (d *dialogoFirmar) pestanas() fyne.CanvasObject {
	modos := modosDeFirma
	if d.campo != nil {
		modos = modosDeFirma[2:3]
	}
	return d.a.pestanasDeModo(modos, d.modo, func(id string) { d.modo = id })
}

// notasDelCampo es el `data-firma-en-campo` de la web: en qué campo se firma y lo que
// pide quien hizo el formulario.
func (d *dialogoFirmar) notasDelCampo(ancho float32) fyne.CanvasObject {
	a, c := d.a, d.campo
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	nombre := c.Etiqueta
	if nombre == "" {
		nombre = c.Nombre
	}
	lineas := []fyne.CanvasObject{
		ui.NuevoParrafo(a.p.tv("pdf.dialog.firmar.enCampo", i18n.Vars{"campo": nombre}), tema.TextoXS, ui.Normal, "text", v).A(ancho),
	}
	nota := func(clave string) {
		lineas = append(lineas, ui.NuevoParrafo(a.t(clave), tema.Texto2XS, ui.Normal, "text-muted", v).A(ancho))
	}
	if s := c.Firma; s != nil {
		if s.Certifica > 0 {
			nota("pdf.dialog.firmar.campoCertifica")
		}
		if s.Bloquea {
			nota("pdf.dialog.firmar.campoBloquea")
		}
		if s.ExigeSello {
			nota("pdf.dialog.firmar.campoSello")
		}
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, lineas...)
}

func (d *dialogoFirmar) aMano(ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	limpiar := NuevaAccion(d.a.t("pdf.dialog.firmar.limpiar"), func() {
		d.lienzo.trazos = nil
		d.lienzo.Refresh()
		d.a.rehacer()
	})
	limpiar.Peso, limpiar.PX, limpiar.PY, limpiar.Subrayado = ui.Normal, 0, 0, true
	limpiar.Tinta, limpiar.TintaEncima, limpiar.FondoEncima, limpiar.Radio = "text-muted", "text", "", tema.RadioSM
	d.lienzo.ancho = ancho
	partes := []fyne.CanvasObject{
		ui.NuevoParrafo(d.a.t("pdf.dialog.firmar.dibuja"), tema.TextoXS, ui.Normal, "text-muted", v).A(ancho),
		d.lienzo, container.New(alPrincipio{}, limpiar),
	}
	if d.a.p.Rubrica != nil {
		partes = append(partes, d.casillaRecordar(ancho))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, partes...)
}

// casillaRecordar es «Recordar mi firma» con su ayuda debajo (`ml-5 text-2xs`), que
// cambia si la cuenta ya tiene una guardada.
func (d *dialogoFirmar) casillaRecordar(ancho float32) fyne.CanvasObject {
	a := d.a
	ayuda := "pdf.dialog.firmar.recordar.help"
	if d.guardada {
		ayuda = "pdf.dialog.firmar.recordar.guardada"
	}
	sangria := tema.Espacio(5)
	return container.New(ui.Columna{Hueco: tema.Espacio(0.5)},
		container.New(alPrincipio{}, casillaDeFirma(a.t("pdf.dialog.firmar.recordar"), d.recordar, func(v bool) { d.recordar = v })),
		container.New(ui.Margen{Izq: sangria}, notaDialogo(a.t(ayuda), ancho-sangria)))
}

// campoFichero es el `<input type="file" class="text-xs">`, que con el preflight de
// Tailwind se pinta como texto: el botón y el nombre del elegido.
// ponytail: el «ningún fichero elegido» del navegador no tiene clave en el catálogo; sin
// fichero solo se ve el botón.
func (d *dialogoFirmar) campoFichero(f *ficheroElegido, titulo string, extensiones ...string) fyne.CanvasObject {
	elegir := NuevaAccion(d.a.t("pdf.open.pick"), func() { d.elegir(f, titulo, extensiones) })
	elegir.Peso, elegir.PX, elegir.PY, elegir.Tinta, elegir.TintaEncima, elegir.FondoEncima = ui.Normal, 0, 0, "text-muted", "text", ""
	fila := []fyne.CanvasObject{elegir}
	if f.nombre != "" {
		fila = append(fila, ui.NuevoRotulo(f.nombre, tema.TextoXS, ui.Normal, "text-muted"))
	}
	return container.New(ui.Fila{Hueco: tema.Espacio(1)}, fila...)
}

// elegir abre el selector del sistema, filtrado como el `accept` de la web, y guarda el
// fichero elegido.
func (d *dialogoFirmar) elegir(f *ficheroElegido, titulo string, extensiones []string) {
	go func() {
		rutas, err := ficheros.ElegirConTipos(titulo, extensiones...)
		if err != nil || len(rutas) == 0 {
			return
		}
		datos, err := os.ReadFile(rutas[0])
		if err != nil {
			return
		}
		fyne.Do(func() {
			*f = ficheroElegido{nombre: filepath.Base(rutas[0]), datos: datos}
			d.a.rehacer()
		})
	}()
}

func (d *dialogoFirmar) conCertificado(ancho float32) fyne.CanvasObject {
	a := d.a
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ayuda := a.t("pdf.dialog.firmar.help")
	if a.p.SelloDeTiempo != nil {
		ayuda = a.p.propio("firmaAqui") // en la edición local no hay servidor que firme
	}
	partes := []fyne.CanvasObject{
		ui.NuevoParrafo(ayuda, tema.TextoXS, ui.Normal, "text-muted", v).A(ancho),
	}
	// En la app nativa, lo primero es el certificado del SISTEMA: el navegador no llega,
	// y es donde está el de casi todo el mundo.
	if a.p.Almacenes != nil {
		partes = append(partes, d.conSistema(ancho))
	}
	partes = append(partes,
		conRotulo(a.t("pdf.dialog.firmar.p12"), d.campoFichero(&d.pkcs12, a.t("pdf.dialog.firmar.p12"), "p12", "pfx"), notaDialogo(a.t("pdf.dialog.firmar.p12Help"), ancho)))
	if d.pkcs12.datos != nil {
		d.claveP12.Ancho = ancho
		partes = append(partes, conRotulo(a.t("pdf.dialog.firmar.p12Clave"), d.claveP12))
	} else {
		partes = append(partes,
			conRotulo(a.t("pdf.dialog.firmar.cert"), d.campoFichero(&d.certificado, a.t("pdf.dialog.firmar.cert"), "pem", "crt", "cer")),
			conRotulo(a.t("pdf.dialog.firmar.key"), d.campoFichero(&d.clavePrivada, a.t("pdf.dialog.firmar.key"), "pem", "key"), notaDialogo(a.t("pdf.dialog.firmar.keyHelp"), ancho)))
	}
	mitad := (ancho - tema.Espacio(2)) / 2
	if a.estrecha() {
		mitad = ancho // `max-sm:flex-col`: uno debajo de otro, como la web
	}
	d.motivo.Ancho, d.lugar.Ancho = mitad, mitad
	var eleccion fyne.CanvasObject = d.motivo
	if s := d.semilla(); s != nil && s.MotivoFijo {
		// Solo vale uno de los del formulario; sin ninguno, la firma no puede decir
		// motivo y no hay nada que elegir.
		elegida := max(slices.Index(s.Motivos, d.motivo.Texto()), 0)
		sel := selectorDialogo(s.Motivos, elegida, mitad, func(k int) { d.motivo.PonerTexto(s.Motivos[k]) })
		sel.Inerte(len(s.Motivos) == 0)
		eleccion = sel
	}
	motivo := container.New(anchoFijo{ancho: mitad}, conRotulo(a.t("pdf.dialog.firmar.reason"), eleccion))
	lugar := container.New(anchoFijo{ancho: mitad}, conRotulo(a.t("pdf.dialog.firmar.place"), d.lugar))
	var fila fyne.CanvasObject = container.New(ui.Fila{Hueco: tema.Espacio(2)}, motivo, lugar)
	if a.estrecha() {
		fila = container.New(ui.Columna{Hueco: tema.Espacio(2)}, motivo, lugar)
	}
	partes = append(partes, d.certificadoDelSistema(ancho), fila)
	// La autoridad de sellado de la edición local vale para las dos firmas con certificado.
	if a.p.SelloDeTiempo != nil {
		partes = append(partes, d.selloLocal(ancho))
	}
	if s := d.notaDelSello(ancho); s != nil {
		partes = append(partes, s)
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, partes...)
}

// casilla es una `<label class="flex items-center gap-1.5 text-xs">` con su casilla.
func casillaDeFirma(rotulo string, marcada bool, alCambiar func(bool)) *casillaNativa {
	c := nuevaCasillaNativa(rotulo, marcada, alCambiar)
	c.esc, c.hueco, c.tinta = tema.TextoXS, tema.Espacio(1.5), "text"
	return c
}

// opciones es la fila `flex items-center gap-4` del recuadro: enseñarlo, en varias
// páginas o en cuál. A lo estrecho (medido a 360) las tres `<label>` encogen como en CSS
// y sus rótulos se parten en renglones, con la casilla y el campo centrados en el alto.
func (d *dialogoFirmar) opciones(ancho float32) fyne.CanvasObject {
	a := d.a
	casillas := []*casillaNativa{casillaDeFirma(a.t("pdf.dialog.firmar.visible"), d.visible, func(v bool) { d.visible = v; a.rehacer() })}
	if d.visible {
		casillas = append(casillas, casillaDeFirma(a.t("pdf.dialog.firmar.somePages"), d.varias, func(v bool) { d.varias = v; a.rehacer() }))
	}
	e, hueco := tema.TextoXS, tema.Espacio(1.5)
	pagina := a.t("pdf.dialog.firmar.page")
	conPagina := d.visible && !d.varias
	if a.estrecha() {
		// Por debajo de `sm`, una debajo de otra: en fila, a 390, eran tres columnas con
		// el rótulo partido en tres renglones (auditoría del 2026-11-24).
		filas := make([]fyne.CanvasObject, 0, 3)
		for _, c := range casillas {
			filas = append(filas, container.New(alPrincipio{}, c))
		}
		if conPagina {
			v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			filas = append(filas, container.New(alPrincipio{}, container.New(filaCentrada{hueco: hueco},
				ui.NuevoParrafo(pagina, e, ui.Normal, "text-muted", v).A(ui.Medir(pagina, e, ui.Normal).Width), d.pagina)))
		}
		return container.New(ui.Columna{Hueco: tema.Espacio(2)}, filas...)
	}
	// Las `<label>` no tienen relleno: su base interior es su ancho entero.
	maxc, minc := make([]float32, 0, 3), make([]float32, 0, 3)
	for _, c := range casillas {
		maxc = append(maxc, ladoCasillaNativa+c.hueco+ui.Medir(c.rotulo, e, ui.Normal).Width)
		minc = append(minc, ladoCasillaNativa+c.hueco+palabraMasLarga(c.rotulo, e, ui.Normal))
	}
	if conPagina {
		maxc = append(maxc, ui.Medir(pagina, e, ui.Normal).Width+hueco+d.pagina.Ancho)
		minc = append(minc, palabraMasLarga(pagina, e, ui.Normal)+hueco+d.pagina.Ancho)
	}
	gap := tema.Espacio(4)
	anchos := anchosFlex(maxc, minc, maxc, -1, ancho-gap*float32(len(maxc)-1))
	fila := make([]fyne.CanvasObject, 0, len(maxc))
	for i, c := range casillas {
		if anchos[i] < maxc[i] {
			c.ancho = anchos[i]
		}
		fila = append(fila, c)
	}
	if conPagina {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		texto := anchos[len(anchos)-1] - hueco - d.pagina.Ancho
		fila = append(fila, container.New(filaCentrada{hueco: hueco},
			ui.NuevoParrafo(pagina, e, ui.Normal, "text-muted", v).A(texto), d.pagina))
	}
	return container.New(filaCentrada{hueco: gap}, fila...)
}

// bloquearDespues es la casilla de certificar el documento, con su ayuda debajo
// (`ml-5`).
func (d *dialogoFirmar) bloquearDespues(ancho float32) fyne.CanvasObject {
	a := d.a
	sangria := tema.Espacio(5)
	casilla := casillaDeFirma(a.t("pdf.dialog.firmar.lock"), d.certificar(), func(v bool) { d.bloquear = v })
	// El campo decide si certifica (su /MDP): la casilla lo enseña y no se toca.
	_, casilla.Inerte = d.certificaElCampo()
	return container.New(ui.Columna{Hueco: tema.Espacio(0.5)},
		container.New(alPrincipio{}, casilla),
		container.New(ui.Margen{Izq: sangria}, notaDialogo(a.t("pdf.dialog.firmar.lockHelp"), ancho-sangria)))
}

// certificadoDelSistema es `CertificadoDelSistema`: qué hacer cuando el certificado no
// está en un fichero. Se sugiere la aplicación del país de quien está delante, y debajo
// quedan las demás.
func (d *dialogoFirmar) certificadoDelSistema(ancho float32) fyne.CanvasObject {
	a := d.a
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	px, py := tema.Espacio(2.5), tema.Espacio(2)
	dentro := ancho - 2*tema.Borde - 2*px
	resumen := nuevoDetalles(a.t("pdf.dialog.firmar.sistema.title"), d.sistemaAbierto, func(abierto bool) {
		d.sistemaAbierto = abierto
		a.rehacer()
	})
	resumen.peso = ui.Medio
	lineas := []fyne.CanvasObject{resumen}
	if d.sistemaAbierto {
		propia, hay := HerramientaDe(sistema.Idioma())
		lineas = append(lineas, container.New(ui.Margen{Arr: tema.Espacio(1.5)},
			ui.NuevoParrafo(a.t("pdf.dialog.firmar.sistema.help"), tema.TextoXS, ui.Normal, "text-muted", v).A(dentro)))
		if hay {
			l := enlaceExterno(propia.Nombre, propia.URL, tema.TextoXS, ui.Medio, "primary-text")
			l.Icono, l.TamIcono, l.Hueco = iconos.Enlace, 12, tema.Espacio(1)
			// El icono va DETRÁS del nombre en la web; aquí, delante (ver Accion).
			lineas = append(lineas, container.New(ui.Margen{Arr: tema.Espacio(2)}, container.New(alPrincipio{}, l)))
		}
		var otras []fyne.CanvasObject
		for _, h := range HerramientasNacionales {
			if hay && h.Pais == propia.Pais {
				continue
			}
			otras = append(otras, enlaceExterno(h.Pais+" · "+h.Nombre, h.URL, tema.Texto2XS, ui.Normal, "text-muted"))
		}
		lineas = append(lineas,
			container.New(ui.Margen{Arr: tema.Espacio(2)}, container.New(&filaQueEnvuelve{hueco: tema.Espacio(3), huecoY: tema.Espacio(1), ancho: dentro}, otras...)),
			container.New(ui.Margen{Arr: tema.Espacio(2)}, container.New(ui.Fila{Hueco: 0.26 * tema.Texto2XS.Tam},
				ui.NuevoRotulo(a.t("pdf.dialog.firmar.sistema.otros"), tema.Texto2XS, ui.Normal, "text-subtle"),
				enlaceExterno(a.t("pdf.dialog.firmar.sistema.lista"), ListaDeConfianzaUE, tema.Texto2XS, ui.Normal, "text-subtle"))))
	}
	caja := ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD)
	return container.New(anchoFijo{ancho: ancho}, ui.DentroDeCaja(caja, ui.MargenXY(tema.Borde+px, tema.Borde+py), container.New(ui.Columna{}, lineas...)))
}

// enlaceExterno es un `<a target="_blank" class="underline">`: se abre en el navegador.
func enlaceExterno(texto, direccion string, e tema.Escalon, p ui.Peso, tinta string) *Accion {
	a := NuevaAccion(texto, func() {
		abrirFuera(direccion)
	})
	a.Escalon, a.Peso, a.PX, a.PY, a.Subrayado = e, p, 0, 0, true
	a.Tinta, a.FondoEncima, a.Radio = tinta, "", tema.RadioSM
	if tinta == "text-muted" {
		a.TintaEncima = "text"
	}
	return a
}

// ---- Con la aplicación oficial ----

// nombreDeRuta es el nombre del fichero a partir de su ruta, con «.pdf».
func nombreDeRuta(ruta string) string {
	n := "documento.pdf"
	for t := range strings.SplitSeq(ruta, "/") {
		if t != "" {
			n = t
		}
	}
	if !strings.HasSuffix(strings.ToLower(n), ".pdf") {
		n += ".pdf"
	}
	return n
}

// oficial es `ConLaAplicacionOficial`: en la app de escritorio, «Firmar con mi
// aplicación» abre el documento en la aplicación del sistema; y siempre, los tres pasos
// a la vista y la zona para volver con el firmado.
func (d *dialogoFirmar) oficial(ancho float32) fyne.CanvasObject {
	a := d.a
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p := tema.Espacio(2.5)
	dentro := ancho - 2*tema.Borde - 2*p
	rotulo := "pdf.dialog.firmar.oficial.conMiApp"
	if d.subiendo {
		rotulo = "pdf.working"
	}
	conMiApp := botonPrimario(a.t(rotulo), tema.TextoXS, tema.Espacio(4), 0, d.firmarConLaApp)
	conMiApp.Peso, conMiApp.Ancho, conMiApp.Alto, conMiApp.Inerte, conMiApp.Opacidad = ui.SemiNegrita, dentro, tema.Espacio(9), d.subiendo, 0.6
	ayuda := "pdf.dialog.firmar.oficial.conMiAppHelp"
	if d.lanzada {
		ayuda = "pdf.dialog.firmar.oficial.lanzada"
	}
	caja := ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioMD)
	nativo := ui.DentroDeCaja(caja, ui.MargenXY(tema.Borde+p, tema.Borde+p),
		container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, conMiApp, notaDialogo(a.t(ayuda), dentro)))

	descargar := NuevaAccion(a.t("pdf.dialog.firmar.oficial.paso1"), d.descargar)
	descargar.Peso, descargar.PX, descargar.PY, descargar.Subrayado, descargar.Tinta, descargar.FondoEncima, descargar.Radio =
		ui.Normal, 0, 0, true, "primary-text", "", tema.RadioSM
	paso2 := []fyne.CanvasObject{ui.NuevoRotulo(a.t("pdf.dialog.firmar.oficial.paso2"), tema.TextoXS, ui.Normal, "text-muted")}
	if propia, hay := HerramientaDe(sistema.Idioma()); hay {
		paso2 = append(paso2, enlaceExterno(propia.Nombre, propia.URL, tema.TextoXS, ui.Medio, "primary-text"))
	}
	pasos := container.New(ui.Columna{Hueco: tema.Espacio(2)},
		pasoNumerado(1, descargar),
		pasoNumerado(2, container.New(ui.Fila{Hueco: 0.26 * tema.TextoXS.Tam}, paso2...)),
		pasoNumerado(3, ui.NuevoRotulo(a.t("pdf.dialog.firmar.oficial.paso3"), tema.TextoXS, ui.Normal, "text-muted")))

	partes := []fyne.CanvasObject{nativo, pasos, d.zonaDevolver(ancho)}
	if ui.EsTactil() {
		// En la web solo lo ofrece la app de escritorio (`sytueFirmarNativo`): en un
		// móvil no hay aplicación de firma que señalar ni carpeta que vigilar.
		partes = partes[1:]
	}
	if d.errorOficial {
		partes = append(partes, ui.NuevoParrafo(a.t("pdf.dialog.firmar.oficial.error"), tema.Texto2XS, ui.Normal, "danger-text", v).A(ancho))
	}
	partes = append(partes, d.certificadoDelSistema(ancho))
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, partes...)
}

// pasoNumerado es un `<li>` de `list-decimal pl-4`: el número a la izquierda del texto.
func pasoNumerado(n int, contenido fyne.CanvasObject) fyne.CanvasObject {
	marca := strconv.Itoa(n) + ". "
	sangria := tema.Espacio(4)
	w := ui.Medir(marca, tema.TextoXS, ui.Normal).Width
	return container.New(ui.Fila{}, container.New(ui.Margen{Izq: sangria - w},
		ui.NuevoRotulo(marca, tema.TextoXS, ui.Normal, "text-muted")), contenido)
}

// zonaDevolver es la `<label>` discontinua para volver con el PDF firmado: lo que se
// elija se abre por el MISMO camino que «Abrir un archivo».
func (d *dialogoFirmar) zonaDevolver(ancho float32) fyne.CanvasObject {
	a := d.a
	texto := "pdf.dialog.firmar.oficial.devolver"
	if d.subiendo {
		texto = "pdf.working"
	}
	boton := NuevaAccion("", func() {
		if a.p.AlElegir != nil {
			a.cerrar()
			a.p.AlElegir()
		}
	})
	boton.Ancho, boton.Alto, boton.FondoEncima, boton.Radio = ancho, 2*tema.Borde+2*tema.Espacio(4)+18+tema.Espacio(1)+tema.TextoXS.Linea, "bg-subtle", tema.Forma("radius-control")
	borde := ui.NuevoBordeDiscontinuo(1, tema.RadioMD, "border") // `border border-dashed rounded-md`
	dibujo := iconos.Trazo(iconos.Descargar, 18, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	dibujo.Colocar(0, 0, 18)
	glifo := container.New(fijo{fyne.NewSize(18, 18)}, dibujo.Objeto())
	contenido := container.New(ui.Margen{Arr: tema.Borde + tema.Espacio(4)}, container.New(ui.Columna{Hueco: tema.Espacio(1)},
		container.NewCenter(glifo), container.NewCenter(ui.NuevoRotulo(a.t(texto), tema.TextoXS, ui.Normal, "text-muted"))))
	return container.New(anchoFijo{ancho: ancho}, container.NewStack(boton, borde, contenido))
}

// descargar deja el documento en descargas: es el primer paso.
func (d *dialogoFirmar) descargar() {
	if _, err := d.guardarDocumento(); err != nil {
		d.errorOficial = true
		d.a.rehacer()
	}
}

// guardarDocumento escribe el PDF tal como está en descargas y devuelve su ruta.
func (d *dialogoFirmar) guardarDocumento() (string, error) {
	doc := d.a.p.doc
	datos, _ := doc.paraElMotor()
	return guardarEnDescargas(nombreDeRuta(doc.Ruta()), datos.Datos)
}

// firmarConLaApp es el puente de la app de escritorio (`sytueFirmarNativo`): el
// documento se abre con la aplicación de firma de la persona —la PRIMERA vez se le
// pregunta cuál es, con el selector del sistema, y se recuerda— y, cuando esa
// aplicación guarda el firmado junto al original, vuelve solo a CertiPDF.
//
// El documento va a una carpeta temporal nueva y exclusiva: es donde casi todas las
// aplicaciones de firma guardan el firmado (junto al original, con un sufijo), y así lo
// único nuevo que aparece ahí es él.
func (d *dialogoFirmar) firmarConLaApp() {
	p := d.a.p
	doc := p.doc
	if doc == nil {
		return
	}
	d.subiendo, d.errorOficial = true, false
	d.a.rehacer()
	titulo := d.a.t("pdf.dialog.firmar.oficial.conMiApp")
	prefs := fyne.CurrentApp().Preferences()
	app := prefs.String(prefAppDeFirma)
	datos, _ := doc.paraElMotor()
	nombre := nombreDeRuta(doc.Ruta())
	// Si alguien había pedido firmar este documento, el firmado que vuelva solo (y solo
	// ese: es el único fichero nuevo de su carpeta) se le entrega al abrirse.
	pend := p.peticion
	go func() {
		lanzada, err := func() (bool, error) {
			if _, err := os.Stat(app); app == "" || err != nil {
				elegida, err := ficheros.ElegirAplicacion(titulo)
				if err != nil || elegida == "" {
					return false, err // cancelar no es un fallo
				}
				app = elegida
				fyne.Do(func() { prefs.SetString(prefAppDeFirma, elegida) })
			}
			carpeta, err := os.MkdirTemp("", "sytue-firma-")
			if err != nil {
				return false, err
			}
			original := filepath.Join(carpeta, nombre)
			if err := os.WriteFile(original, datos.Datos, 0o600); err != nil {
				_ = os.RemoveAll(carpeta)
				return false, err
			}
			if err := ficheros.AbrirCon(app, original); err != nil {
				_ = os.RemoveAll(carpeta)
				return false, err
			}
			go vigilarFirmado(carpeta, original, func(firmado string) {
				fyne.Do(func() {
					if p.AlAbrirLocal != nil {
						p.porEntregar = pend
						p.AlAbrirLocal(firmado)
					}
				})
			})
			return true, nil
		}()
		fyne.Do(func() {
			d.subiendo = false
			d.lanzada, d.errorOficial = lanzada, err != nil
			d.a.rehacer()
		})
	}()
}

// prefAppDeFirma es dónde se recuerda la aplicación de firma elegida, en las
// preferencias de Fyne de esta app.
const prefAppDeFirma = "appDeFirma"

// Cuánto se espera al firmado y cada cuánto se mira. Diez minutos: firmar con una
// tarjeta es teclear un PIN y a veces ir a buscarla a un cajón; más, y el vigilante es
// una rutina y una carpeta temporal que nadie va a usar.
var (
	esperaFirmado = 10 * time.Minute
	pasoFirmado   = 2 * time.Second
)

// vigilarFirmado espera a que aparezca en `carpeta` un PDF que no sea el original y,
// cuando deja de crecer, se lo entrega a `abrir`. Se rinde pasado `esperaFirmado` y
// borra la carpeta.
func vigilarFirmado(carpeta, original string, abrir func(string)) {
	limite := time.Now().Add(esperaFirmado)
	tamanos := map[string]int64{}
	for time.Now().Before(limite) {
		time.Sleep(pasoFirmado)
		entradas, err := os.ReadDir(carpeta)
		if err != nil {
			return
		}
		for _, e := range entradas {
			ruta := filepath.Join(carpeta, e.Name())
			if e.IsDir() || ruta == original || !strings.EqualFold(filepath.Ext(e.Name()), ".pdf") {
				continue
			}
			info, err := e.Info()
			if err != nil || info.Size() == 0 {
				continue
			}
			// A medio escribir no se abre: un PDF truncado se leería como corrupto. Se
			// da por acabado cuando mide lo mismo en dos vueltas seguidas.
			if antes, visto := tamanos[ruta]; !visto || antes != info.Size() {
				tamanos[ruta] = info.Size()
				continue
			}
			abrir(ruta)
			return
		}
	}
	_ = os.RemoveAll(carpeta)
}

// ---- firmar ----

// numeroDePagina es la página en que se coloca (1-based); cero si no es un número. En varias,
// la primera: es donde va la firma, y el motor la lleva a las demás.
func (d *dialogoFirmar) numeroDePagina() int {
	if d.campo != nil {
		return d.campo.Pagina + 1
	}
	if d.enVarias() {
		if elegidas := d.cuales.elegidas(); len(elegidas) > 0 {
			return slices.Min(elegidas)
		}
		return 1
	}
	n, _ := strconv.Atoi(strings.TrimSpace(d.pagina.Texto()))
	return n
}

// enVarias dice si se firma en las páginas de `cuales`: hace falta un dibujo que repetir.
func (d *dialogoFirmar) enVarias() bool { return d.varias && d.visible && d.campo == nil }

// rectVisible es el recuadro de la posición elegida sobre la página donde se firma. El
// MISMO para las tres vías que dejan marca —a mano, imagen y certificado, también el del
// sistema—: elegir el sitio y que luego cada una lo pusiera donde quisiera sería peor que
// no dejar elegir.
func (d *dialogoFirmar) rectVisible() Rect {
	if d.campo != nil {
		return d.campo.Rect // el motor pone el suyo: este es solo el que se enseña
	}
	paginas, n := d.paginas(), d.numeroDePagina()
	return rectElegido(d.posicion, cajaParaFirmar(paginas, n), d.recuadro, giroParaFirmar(paginas, n))
}

// paginas son las del documento abierto; ninguna si aún no se sabe.
func (d *dialogoFirmar) paginas() []Pagina {
	if c := d.a.p.Contenido; c != nil {
		return c.Paginas
	}
	return nil
}

// rectEnviado es lo que va al motor: el recuadro elegido, o todo a cero si la firma es
// invisible.
func (d *dialogoFirmar) rectEnviado() Rect {
	if !d.visible {
		return Rect{}
	}
	return d.rectVisible()
}

// trazosAPagina lleva los trazos del lienzo al recuadro de la página, con el eje
// vertical al derecho: en un PDF crece hacia ARRIBA y en el lienzo hacia abajo.
func trazosAPagina(trazos [][][2]float64, rect Rect) [][][2]float64 {
	x0, y0, x1, y1 := rect[0], rect[1], rect[2], rect[3]
	r := make([][][2]float64, len(trazos))
	for i, t := range trazos {
		r[i] = make([][2]float64, len(t))
		for j, p := range t {
			r[i][j] = [2]float64{x0 + p[0]/anchoLienzo*(x1-x0), y1 - p[1]/altoLienzo*(y1-y0)}
		}
	}
	return r
}

// cambio es lo que manda «Aplicar», según el modo.
func (d *dialogoFirmar) cambio() api.PDFCambio {
	rect := d.rectEnviado()
	pagina := d.numeroDePagina()
	sufijo := d.a.t("pdf.suffix.signed")
	if d.modo == "certificado" {
		datos := map[string]any{
			"Motivo": d.motivo.Texto(), "Lugar": d.lugar.Texto(), "Pagina": pagina - 1, "Rect": rect, "Bloquear": d.certificar(),
		}
		if d.campo != nil {
			datos["Campo"] = d.campo.Nombre // la página y el recuadro los pone el motor: los suyos
		}
		if d.enVarias() {
			datos["TodasLasPaginas"], datos["Paginas"] = true, d.cuales.texto()
		}
		c := api.PDFCambio{Op: "firmar-certificado", Sufijo: sufijo, Datos: datos}
		if d.pkcs12.datos != nil {
			c.Partes = []api.PDFParte{{Campo: "pkcs12", Nombre: "certificado.p12", Datos: d.pkcs12.datos}}
			c.Campos = map[string]string{"clave_p12": d.claveP12.Texto()}
		} else {
			c.Partes = []api.PDFParte{
				{Campo: "certificado", Nombre: "certificado.pem", Datos: d.certificado.datos},
				{Campo: "clave_priv", Nombre: "clave.pem", Datos: d.clavePrivada.datos},
			}
		}
		return c
	}
	datos := map[string]any{
		"pagina": pagina - 1, "rect": rect, "color": [3]float64{0.12, 0.16, 0.22}, "grosor": 1.6,
	}
	if d.enVarias() {
		datos["todas_las_paginas"], datos["paginas"] = true, d.cuales.texto()
	}
	c := api.PDFCambio{Op: "firmar", Datos: datos, Sufijo: sufijo}
	switch d.modo {
	case "mano":
		datos["trazos"] = trazosAPagina(d.lienzo.trazos, rect)
	case "imagen":
		c.Partes = []api.PDFParte{{Campo: "imagen", Nombre: "firma.png", Datos: d.imagen.datos}}
	}
	return c
}

func (d *dialogoFirmar) firmar() {
	if d.listo() && (!d.enVarias() || d.cuales.vale(false)) {
		d.recordarRubrica()
		d.a.aplicar(d.cambio())
	}
}

// ---- El lienzo de firma ----

// lienzoFirma es `LienzoDeFirma`: 480×148 por dentro, estirado a lo ancho, con los
// trazos en coordenadas internas. Se firma arrastrando: ratón, dedo o lápiz.
type lienzoFirma struct {
	widget.BaseWidget
	trazos    [][][2]float64
	dibujando bool
	cancelado bool
	ancho     float32
	alCambiar func()
}

var (
	_ fyne.Draggable     = (*lienzoFirma)(nil)
	_ desktop.Cursorable = (*lienzoFirma)(nil)
)

func nuevoLienzoFirma(alCambiar func()) *lienzoFirma {
	l := &lienzoFirma{alCambiar: alCambiar}
	l.ExtendBaseWidget(l)
	return l
}

// MinSize es `w-full` con el alto de la proporción del lienzo, más su borde.
func (l *lienzoFirma) MinSize() fyne.Size {
	return fyne.NewSize(l.ancho, (l.ancho-2*tema.Borde)*altoLienzo/anchoLienzo+2*tema.Borde)
}

// interno lleva un punto de la caja (la de BORDE, como `getBoundingClientRect`) a la
// resolución interna.
func (l *lienzoFirma) interno(p fyne.Position) [2]float64 {
	s := l.Size()
	return [2]float64{float64(p.X/max(s.Width, 1)) * anchoLienzo, float64(p.Y/max(s.Height, 1)) * altoLienzo}
}

// Dragged empieza un trazo o lo alarga.
func (l *lienzoFirma) Dragged(e *fyne.DragEvent) {
	if l.cancelado {
		return
	}
	if !l.dibujando {
		l.dibujando = true
		l.trazos = append(l.trazos, [][2]float64{l.interno(e.Position.Subtract(e.Dragged))})
	}
	i := len(l.trazos) - 1
	l.trazos[i] = append(l.trazos[i], l.interno(e.Position))
	l.Refresh()
}

// DragEnd cierra el trazo; lo que se dibujó ya puede firmarse.
func (l *lienzoFirma) DragEnd() {
	if l.cancelado {
		l.cancelado = false
		return
	}
	if !l.dibujando {
		return
	}
	l.dibujando = false
	if l.alCambiar != nil {
		l.alCambiar()
	}
}

// CancelarArrastre elimina solo el trazo en curso y conserva la firma anterior.
func (l *lienzoFirma) CancelarArrastre() {
	if !l.dibujando {
		return
	}
	l.dibujando, l.cancelado = false, true
	l.trazos = l.trazos[:len(l.trazos)-1]
	l.Refresh()
}

// Cursor es el `cursor-crosshair`.
func (l *lienzoFirma) Cursor() desktop.Cursor { return desktop.CrosshairCursor }

func (l *lienzoFirma) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &lienzoFirmaRenderer{l: l, caja: ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioMD)}
	r.raster = canvas.NewRaster(r.pintar)
	r.raster.ScaleMode = canvas.ImageScalePixels
	return r
}

type lienzoFirmaRenderer struct {
	l      *lienzoFirma
	caja   *ui.Caja
	raster *canvas.Raster
}

func (r *lienzoFirmaRenderer) MinSize() fyne.Size { return r.l.MinSize() }
func (r *lienzoFirmaRenderer) Destroy()           {}
func (r *lienzoFirmaRenderer) Objects() []fyne.CanvasObject {
	return append(r.caja.Objetos(), r.raster)
}

func (r *lienzoFirmaRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	r.raster.Move(fyne.NewPos(tema.Borde, tema.Borde))
	r.raster.Resize(fyne.NewSize(t.Width-2*tema.Borde, t.Height-2*tema.Borde))
}

func (r *lienzoFirmaRenderer) Refresh() {
	r.Layout(r.l.Size())
	r.raster.Refresh()
}

// tintaFirma es el `strokeStyle = '#1f2937'` del lienzo: el color de la tinta, que no es
// un token porque es el de la firma, no el de la interfaz.
var tintaFirma = color.NRGBA{R: 0x1f, G: 0x29, B: 0x37, A: 255}

// pintar dibuja los trazos a la resolución del dispositivo: `lineWidth 2,5` con puntas y
// uniones redondas, escalado con el lienzo.
func (r *lienzoFirmaRenderer) pintar(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	sx, sy := float64(w)/anchoLienzo, float64(h)/altoLienzo
	radio := 2.5 * sx / 2
	for _, t := range r.l.trazos {
		for i := 1; i < len(t); i++ {
			trazoRedondo(img, t[i-1][0]*sx, t[i-1][1]*sy, t[i][0]*sx, t[i][1]*sy, radio)
		}
	}
	return img
}

// trazoRedondo pinta un segmento de grosor 2·radio con los extremos redondos, con
// cobertura por distancia (antialias).
func trazoRedondo(img *image.NRGBA, x0, y0, x1, y1, radio float64) {
	b := img.Bounds()
	minX, maxX := int(math.Floor(math.Min(x0, x1)-radio-1)), int(math.Ceil(math.Max(x0, x1)+radio+1))
	minY, maxY := int(math.Floor(math.Min(y0, y1)-radio-1)), int(math.Ceil(math.Max(y0, y1)+radio+1))
	dx, dy := x1-x0, y1-y0
	largo2 := dx*dx + dy*dy
	for y := max(minY, b.Min.Y); y < min(maxY, b.Max.Y); y++ {
		for x := max(minX, b.Min.X); x < min(maxX, b.Max.X); x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			t := 0.0
			if largo2 > 0 {
				t = math.Max(0, math.Min(1, ((px-x0)*dx+(py-y0)*dy)/largo2))
			}
			ex, ey := px-(x0+t*dx), py-(y0+t*dy)
			cobertura := math.Max(0, math.Min(1, radio+0.5-math.Hypot(ex, ey)))
			if cobertura == 0 {
				continue
			}
			a := uint8(cobertura * 255)
			if a > img.NRGBAAt(x, y).A {
				c := tintaFirma
				c.A = a
				img.SetNRGBA(x, y, c)
			}
		}
	}
}
