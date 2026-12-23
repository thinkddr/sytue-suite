// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"crypto/x509"
	"encoding/pem"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// permisosPDF son los de `PERMISOS`, en su orden.
var permisosPDF = []string{"imprimir", "copiar", "modificar", "anotar", "rellenar", "ensamblar"}

// modosDeProteger son las pestañas de `MODOS_PROTEGER`: con contraseña, o «con
// certificado», que cifra el documento para unas personas y lo abre cada una con su
// `.p12`, sin una contraseña que haya que hacer llegar.
var modosDeProteger = []modoDeDialogo{
	{"contrasena", "pdf.dialog.proteger.modo.contrasena"},
	{"certificado", "pdf.dialog.proteger.modo.certificado"},
}

// destinatario es quien podrá abrir lo protegido: el fichero por su nombre (lo que la
// persona reconoce) y sus certificados en PEM, que es como los lee el motor.
type destinatario struct{ nombre, pem string }

// dialogoProteger es `Proteger`: contraseñas o destinatarios, los permisos, la verdad
// sobre los permisos dicha antes, y lo que el fichero lleva encima (limpiarlo o
// corregirlo).
type dialogoProteger struct {
	a          *dialogoAbierto
	modo       string // "" es «contrasena»
	usuario    *ui.Entrada
	dueno      *ui.Entrada
	permitidos []string
	// destinatarios, en el orden en que se eligieron; noEsCertificado, el último fichero
	// elegido que no lo era.
	destinatarios   []destinatario
	noEsCertificado string
	// metadatos son los cuatro campos de «Corregir las propiedades», por su nombre.
	metadatos map[string]*ui.Entrada
	apertura  *formularioDeApertura
	fuentes   *fuentesDelDocumento
}

func nuevoDialogoProteger(a *dialogoAbierto) *dialogoProteger {
	d := &dialogoProteger{a: a, permitidos: append([]string{}, permisosPDF...), apertura: nuevoFormularioDeApertura(a), fuentes: &fuentesDelDocumento{a: a}}
	if a.paso != nil {
		if p, hay := a.paso.Campos["permisos"]; hay {
			d.permitidos = opcionesEscritas(p, ",")
		}
	}
	return d
}

// camposDeMetadatos son los del formulario de propiedades: nombre, clave y valor.
func (d *dialogoProteger) camposDeMetadatos() [][3]string {
	h := d.a.p.Contenido.Huella
	if x := d.a.paso; x != nil {
		h = Huella{Titulo: x.Datos["titulo"], Autor: x.Datos["autor"], Asunto: x.Datos["asunto"], Palabras: x.Datos["palabras"]}
	}
	return [][3]string{
		{"titulo", "pdf.meta.field.title", h.Titulo},
		{"autor", "pdf.meta.field.author", h.Autor},
		{"asunto", "pdf.meta.field.subject", h.Asunto},
		{"palabras", "pdf.meta.field.keywords", h.Palabras},
	}
}

func (d *dialogoProteger) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	if a.paso != nil && a.paso.Op == "metadatos" {
		return d.propiedades(ancho)
	}
	partes := make([]fyne.CanvasObject, 0, 3)
	if a.paso == nil && a.p.Contenido.Cifrado {
		partes = append(partes, d.yaProtegido(ancho))
	}
	if d.usuario == nil {
		d.usuario = entradaDialogo("", ancho)
		d.usuario.Contrasena(true)
		d.dueno = entradaDialogo("", ancho)
		d.dueno.Contrasena(true)
	}
	casillas := make([]fyne.CanvasObject, len(permisosPDF))
	for i, p := range permisosPDF {
		permiso := p
		k := nuevaCasillaNativa(a.t("pdf.permission."+p), d.permite(p), func(si bool) { d.alternar(permiso, si) })
		k.esc, k.hueco, k.tinta = tema.TextoXS, tema.Espacio(1.5), "text"
		casillas[i] = k
	}
	var cuerpo fyne.CanvasObject
	activo, verdad := "contrasena", "pdf.dialog.proteger.truth"
	switch {
	case a.paso != nil && a.paso.guardar:
		cuerpo = textoDeDialogo(a.t("pdf.actions.password.later"), ancho)
	case d.modo == "certificado":
		activo, cuerpo, verdad = d.modo, d.vistaDestinatarios(ancho), "pdf.dialog.proteger.certTruth"
	default:
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(3)},
			conRotulo(a.t("pdf.dialog.proteger.userPassword"), d.usuario, notaDialogo(a.t("pdf.dialog.proteger.userHelp"), ancho)),
			conRotulo(a.t("pdf.dialog.proteger.ownerPassword"), d.dueno))
	}
	if a.paso == nil {
		cuerpo = container.New(ui.Columna{Hueco: tema.Espacio(3)},
			a.pestanasDeModo(modosDeProteger, activo, func(id string) { d.modo = id }), cuerpo)
	}
	formulario := container.New(ui.Columna{Hueco: tema.Espacio(3)},
		cuerpo,
		// `<legend class="mb-1">` y las casillas en `flex-wrap gap-2`.
		container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoRotulo(a.t("pdf.dialog.proteger.allow"), tema.TextoXS, ui.Normal, "text-muted"),
			container.New(&filaQueEnvuelve{hueco: tema.Espacio(2), ancho: ancho}, casillas...)),
		// La verdad, dicha antes y no en la letra pequeña.
		avisoAmbar(a.t(verdad), ancho),
	)
	a.botonesDialogo(d.proteger)
	// Sin destinatarios no hay a quién cifrárselo: «Aplicar» apagado.
	if a.botonAplicar != nil && !d.listo() {
		a.botonAplicar.Inerte = true
	}
	partes = append(partes, formulario)
	if a.paso == nil {
		partes = append(partes, d.loQueLlevaEncima(ancho), d.fuentes.vista(ancho), d.apertura.vista(ancho))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(4)}, partes...)
}

// yaProtegido es la banda informativa de un documento cifrado, con «Quitar la
// protección»: `bg-info-bg text-info-text flex justify-between gap-3 rounded-md p-2`.
func (d *dialogoProteger) yaProtegido(ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	a := d.a
	quitar := NuevaAccion(a.t("pdf.dialog.proteger.remove"), func() {
		a.aplicar(api.PDFCambio{Op: "desproteger", Sufijo: a.t("pdf.suffix.unprotected")})
	})
	quitar.Peso, quitar.PX, quitar.PY, quitar.Tinta, quitar.FondoEncima, quitar.Subrayado = ui.Normal, 0, 0, "info-text", "", true
	quitar.Inerte = a.p.Trabajando
	fondo := canvas.NewRectangle(tema.Color("info-bg", v))
	fondo.CornerRadius = tema.RadioMD
	p := tema.Espacio(2)
	fila := container.New(aLosLados{}, ui.NuevoRotulo(a.t("pdf.dialog.proteger.already"), tema.TextoXS, ui.Normal, "info-text"), quitar)
	return container.NewStack(fondo, container.New(ui.Margen{Izq: p, Arr: p, Der: p, Abj: p}, container.New(anchoFijo{ancho: ancho - 2*p}, fila)))
}

// loQueLlevaEncima es la parte de los metadatos: `border-t pt-3`, lo que se sabe del
// fichero, «Quitar los metadatos» y el formulario para corregirlos.
func (d *dialogoProteger) loQueLlevaEncima(ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	a := d.a
	h := a.p.Contenido.Huella
	lineas := make([]fyne.CanvasObject, 0, 5)
	if h.Autor != "" {
		lineas = append(lineas, ui.NuevoRotulo(a.p.tv("pdf.meta.author", i18n.Vars{"v": h.Autor}), tema.Texto2XS, ui.Normal, "text-subtle"))
	}
	if h.Creador != "" {
		lineas = append(lineas, ui.NuevoRotulo(a.p.tv("pdf.meta.creator", i18n.Vars{"v": h.Creador}), tema.Texto2XS, ui.Normal, "text-subtle"))
	}
	if h.ConJS {
		lineas = append(lineas, ui.NuevoRotulo(a.t("pdf.meta.js"), tema.Texto2XS, ui.Normal, "warning-text"))
	}
	if h.ConAdjuntos {
		lineas = append(lineas, ui.NuevoRotulo(a.t("pdf.meta.attachments"), tema.Texto2XS, ui.Normal, "text-subtle"))
	}
	if h.ParaLaWeb {
		lineas = append(lineas, ui.NuevoRotulo(a.t("pdf.meta.web"), tema.Texto2XS, ui.Normal, "text-subtle"))
	}
	limpiar := botonPanel(a.t("pdf.dialog.proteger.clean"), tema.TextoXS, tema.Espacio(1.5), func() {
		a.aplicar(api.PDFCambio{Op: "sanear", Sufijo: a.t("pdf.suffix.cleaned")})
	})
	limpiar.Inerte = a.p.Trabajando
	dentro := container.New(ui.Columna{},
		container.New(ui.Margen{Abj: tema.Espacio(2)}, ui.NuevoRotulo(a.t("pdf.dialog.proteger.metadata"), tema.TextoXS, ui.Normal, "text-muted")),
		container.New(ui.Margen{Abj: tema.Espacio(2)}, container.New(ui.Columna{}, lineas...)),
		container.New(alPrincipio{}, limpiar),
		container.New(ui.Margen{Arr: tema.Espacio(3)}, d.propiedades(ancho)),
	)
	return container.New(conLineaArriba{sep: tema.Espacio(3)}, canvas.NewRectangle(tema.Color("border", v)), dentro)
}

// propiedades es el formulario del título, el autor, el asunto y las palabras. En una acción,
// lo vacío no se toca: es para documentos que no se están viendo.
func (d *dialogoProteger) propiedades(ancho float32) fyne.CanvasObject {
	a := d.a
	if d.metadatos == nil {
		d.metadatos = map[string]*ui.Entrada{}
		for _, m := range d.camposDeMetadatos() {
			e := nuevoCampoPanel("", tema.Espacio(1), tema.RadioMD, ancho)
			e.PonerTexto(m[2])
			// Es un `<form>` aparte dentro del diálogo: Intro guarda las propiedades,
			// no protege el documento.
			conIntro(e, func() {
				if !d.a.p.Trabajando {
					d.guardarMetadatos()
				}
			})
			d.metadatos[m[0]] = e
		}
	}
	metas := d.camposDeMetadatos()
	campos := make([]fyne.CanvasObject, 0, len(metas)+3)
	campos = append(campos, ui.NuevoRotulo(a.t("pdf.meta.editTitle"), tema.TextoXS, ui.Normal, "text-muted"))
	for _, m := range metas {
		campos = append(campos, container.New(ui.Columna{Hueco: tema.Espacio(0.5)},
			ui.NuevoRotulo(a.t(m[1]), tema.Texto2XS, ui.Normal, "text-muted"), d.metadatos[m[0]]))
	}
	guardar := botonPanel(a.t("pdf.meta.save"), tema.TextoXS, tema.Espacio(1.5), d.guardarMetadatos)
	guardar.Inerte = a.p.Trabajando
	vacio := "pdf.meta.emptyClears"
	if a.paso != nil {
		vacio = "pdf.actions.emptyKeeps"
	}
	campos = append(campos, notaDialogo(a.t(vacio), ancho), container.New(alPrincipio{}, guardar))
	return container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, campos...)
}

func (d *dialogoProteger) permite(p string) bool {
	return slices.Contains(d.permitidos, p)
}

// alternar es el `onChange` de una casilla: al marcar, el permiso va al FINAL de la
// lista, como el `[...prev, p]` de la web.
func (d *dialogoProteger) alternar(p string, si bool) {
	r := make([]string, 0, len(d.permitidos)+1)
	for _, x := range d.permitidos {
		if x != p {
			r = append(r, x)
		}
	}
	if si {
		r = append(r, p)
	}
	d.permitidos = r
}

// vistaDestinatarios es el modo «con certificado»: elegir los certificados (.cer, .crt,
// .pem), la ayuda, el aviso de lo que no era un certificado y la lista con su «quitar».
func (d *dialogoProteger) vistaDestinatarios(ancho float32) fyne.CanvasObject {
	a := d.a
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	elegir := NuevaAccion(a.t("pdf.open.pick"), d.elegirDestinatarios)
	elegir.Peso, elegir.PX, elegir.PY, elegir.Tinta, elegir.TintaEncima, elegir.FondoEncima = ui.Normal, 0, 0, "text-muted", "text", ""
	partes := []fyne.CanvasObject{conRotulo(a.t("pdf.dialog.proteger.recipients"),
		container.New(alPrincipio{}, elegir), notaDialogo(a.t("pdf.dialog.proteger.recipientsHelp"), ancho))}
	if d.noEsCertificado != "" {
		partes = append(partes, ui.NuevoParrafo(a.p.tv("pdf.dialog.proteger.notCertificate", i18n.Vars{"v": d.noEsCertificado}),
			tema.Texto2XS, ui.Normal, "danger-text", v).A(ancho))
	}
	// Cada uno en `border-border rounded-md border px-2 py-1 text-xs`, con su aspa.
	for _, x := range d.destinatarios {
		huella := x.pem
		quitar := ui.NuevoBotonIcono(iconos.Cerrar, a.p.tv("pdf.dialog.proteger.removeRecipient", i18n.Vars{"v": x.nombre}),
			func() { d.quitarDestinatario(huella) })
		quitar.Lado, quitar.TamIcono, quitar.Radio = tema.Espacio(7), 14, tema.RadioSM
		quitar.Trazo, quitar.TrazoEncima, quitar.FondoEncima = "text-muted", "text", ""
		borde := canvas.NewRectangle(color.Transparent)
		borde.StrokeColor, borde.StrokeWidth, borde.CornerRadius = tema.Color("border", v), 1, tema.RadioMD
		dentro := container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(1), Arr: tema.Espacio(0.5), Abj: tema.Espacio(0.5)},
			container.New(aLosLados{}, ui.NuevoRotulo(x.nombre, tema.TextoXS, ui.Normal, "text"), quitar))
		partes = append(partes, container.NewStack(borde, dentro))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, partes...)
}

// elegirDestinatarios abre el selector del sistema, filtrado como el `accept` de la web,
// y añade los certificados elegidos.
func (d *dialogoProteger) elegirDestinatarios() {
	titulo := d.a.t("pdf.dialog.proteger.recipients")
	go func() {
		rutas, err := ficheros.ElegirConTipos(titulo, "cer", "crt", "pem", "der")
		if err != nil || len(rutas) == 0 {
			return
		}
		leidos, malo := make([]destinatario, 0, len(rutas)), ""
		for _, r := range rutas {
			nombre := filepath.Base(r)
			datos, err := os.ReadFile(r)
			if err != nil {
				malo = nombre
				continue
			}
			if bloques, ok := certificadosEnPEM(datos); ok {
				leidos = append(leidos, destinatario{nombre: nombre, pem: bloques})
			} else {
				malo = nombre
			}
		}
		fyne.Do(func() {
			d.anadirDestinatarios(leidos, malo)
			d.a.rehacer()
		})
	}()
}

// anadirDestinatarios suma los elegidos sin repetir ninguno —el mismo certificado dos
// veces sería un sobre repetido— y recuerda el que no era un certificado.
func (d *dialogoProteger) anadirDestinatarios(nuevos []destinatario, noEsCertificado string) {
	d.noEsCertificado = noEsCertificado
	for _, n := range nuevos {
		if !slices.ContainsFunc(d.destinatarios, func(x destinatario) bool { return x.pem == n.pem }) {
			d.destinatarios = append(d.destinatarios, n)
		}
	}
}

func (d *dialogoProteger) quitarDestinatario(bloques string) {
	d.destinatarios = slices.DeleteFunc(d.destinatarios, func(x destinatario) bool { return x.pem == bloques })
	d.a.rehacer()
}

// certificadosEnPEM es el `certificadosEnPEM` de la web (lib/certificados.ts): los
// bloques CERTIFICATE de un fichero en PEM, o el certificado en DER envuelto en PEM;
// false si no lleva ninguno. Se queda SOLO con los certificados: la clave privada que a
// veces viaja al lado en un `.pem` no sale de aquí.
func certificadosEnPEM(datos []byte) (string, bool) {
	var out []byte
	for resto := datos; ; {
		b, siguiente := pem.Decode(resto)
		if b == nil {
			break
		}
		resto = siguiente
		if b.Type == "CERTIFICATE" {
			out = append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: b.Bytes})...)
		}
	}
	if len(out) > 0 {
		return string(out), true
	}
	if _, err := x509.ParseCertificate(datos); err != nil {
		return "", false
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: datos})), true
}

// listo: con contraseña siempre (vacía protege solo los permisos); con certificado, si
// hay al menos un destinatario.
func (d *dialogoProteger) listo() bool { return d.modo != "certificado" || len(d.destinatarios) > 0 }

// cambioProteger es lo que manda «Aplicar»: las dos contraseñas o los certificados (el
// motor rechaza las dos cosas a la vez), y los permisos.
func (d *dialogoProteger) cambioProteger() api.PDFCambio {
	permisos := strings.Join(d.permitidos, ",")
	campos := map[string]string{"usuario": d.usuario.Texto(), "dueno": d.dueno.Texto(), "permisos": permisos}
	if d.modo == "certificado" {
		var pems strings.Builder
		for _, x := range d.destinatarios {
			pems.WriteString(x.pem)
		}
		campos = map[string]string{"certificados": pems.String(), "permisos": permisos}
	}
	return api.PDFCambio{Op: "proteger", Campos: campos, Sufijo: d.a.t("pdf.suffix.protected")}
}

func (d *dialogoProteger) proteger() {
	// Un paso sin ninguna de las dos no protegería nada.
	if x := d.a.paso; x != nil && !x.guardar && d.dueno.Texto() == "" && !d.usuario.Requerida() {
		return
	}
	if d.listo() {
		d.a.aplicar(d.cambioProteger())
	}
}

// cambioMetadatos son las cuatro propiedades tal como están escritas: una vacía se borra o,
// en una acción, se queda como esté.
func (d *dialogoProteger) cambioMetadatos() api.PDFCambio {
	datos := map[string]string{}
	for nombre, e := range d.metadatos {
		if d.a.paso == nil || e.Texto() != "" {
			datos[nombre] = e.Texto()
		}
	}
	return api.PDFCambio{Op: "metadatos", Datos: datos}
}

// guardarMetadatos sobrescribe (no deja copia) y lo dice con su frase.
func (d *dialogoProteger) guardarMetadatos() {
	a := d.a
	if a.paso != nil {
		a.aplicar(d.cambioMetadatos())
		return
	}
	a.p.Aplicar(d.cambioMetadatos(), a.t("pdf.meta.saved"), func(bool) { a.cerrar() })
	a.rehacer()
}
