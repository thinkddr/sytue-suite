// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"image"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Comparar el documento abierto con otro o con lo que se firmó: el motor, y el diálogo que
// pregunta con cuál. Lo que sale se ve en compararvista.go.

// comparador le pide al motor lo que hace falta del abierto y de aquel con el que se compara. Con
// firma, contada desde uno, el otro es el mismo como estaba al firmarlo, y va el primero.
type comparador struct {
	abierto *Documento
	firma   int
	turno   turno
	otro    api.PDFFichero
	// clave es la que se ha escrito para el otro. Sin ella se prueba con la del abierto.
	clave string
}

// traer deja listo el otro documento y dice cómo son sus páginas.
func (x *comparador) traer(ctx context.Context) (*Contenido, error) {
	pdf := x.abierto.pdf
	if x.turno.local == "" {
		f, err := pdf.PorRuta(ctx, x.turno.ruta)
		if err != nil {
			return nil, err
		}
		x.turno.File = f
	}
	var err error
	if x.otro, err = x.turno.traer(ctx, pdf); err != nil {
		return nil, err
	}
	x.otro.Clave = x.clave
	_, propia := x.abierto.paraElMotor()
	r, err := pdf.Motor(ctx, "/pdf/content", map[string]string{"clave": propia}, nil, x.otro)
	if err != nil {
		return nil, err
	}
	var c Contenido
	if err := json.Unmarshal(r.Datos, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (x *comparador) comparar(ctx context.Context) (*Contenido, motor.ComparacionLado, error) {
	var r motor.ComparacionLado
	c := &Contenido{}
	if x.firma == 0 {
		var err error
		if c, err = x.traer(ctx); err != nil {
			return nil, r, err
		}
	}
	err := x.pedir(ctx, map[string]string{"modo": "lado"}, false, &r)
	for _, h := range r.HojasA {
		c.Paginas = append(c.Paginas, Pagina{Numero: h.Numero, Ancho: h.Ancho, Alto: h.Alto, Rotacion: h.Rotacion, Caja: h.Caja})
	}
	return c, r, err
}

// pedir manda los dos a `/pdf/compare`; alReves, el abierto va el segundo.
func (x *comparador) pedir(ctx context.Context, campos map[string]string, alReves bool, en any) error {
	abierto, propia := x.abierto.paraElMotor()
	docs := []api.PDFFichero{abierto, x.otro}
	campos["clave"] = propia
	switch {
	case x.firma > 0:
		docs, campos["firma"] = docs[:1], strconv.Itoa(x.firma)
	case alReves:
		docs[0], docs[1] = docs[1], docs[0]
	}
	r, err := x.abierto.pdf.Motor(ctx, "/pdf/compare", campos, nil, docs...)
	if err != nil {
		return err
	}
	return json.Unmarshal(r.Datos, en)
}

// dibujar son esas páginas del otro.
func (x *comparador) dibujar(ctx context.Context, desde, hasta int, escala float64) (map[int]image.Image, error) {
	pdf := x.abierto.pdf
	doc, propia := x.abierto.paraElMotor()
	if x.firma > 0 {
		return dibujarPaginas(ctx, doc, propia, desde, hasta, escala, func(ctx context.Context, doc api.PDFFichero, paginas string, escala float64, clave string) (map[int]image.Image, error) {
			return pdf.DibujarFirmado(ctx, doc, paginas, escala, clave, x.firma)
		})
	}
	return dibujarPaginas(ctx, x.otro, propia, desde, hasta, escala, pdf.Dibujar)
}

// comentado deja una copia del segundo con los cambios como comentarios y dice su ruta y si se han
// quedado cambios fuera. La de uno del equipo va junto al abierto.
func (x *comparador) comentado(ctx context.Context, alReves bool, rotulos, sufijo string, permiso map[string]string) (r api.PDFAplicado, ruta string, hayMas bool, err error) {
	var c struct {
		Anotaciones json.RawMessage `json:"anotaciones"`
		HayMas      bool            `json:"hay_mas"`
	}
	if err := x.pedir(ctx, map[string]string{"modo": "lado", "salida": "comentarios", "rotulos": rotulos}, alReves, &c); err != nil {
		return r, "", false, err
	}
	d := x.abierto
	doc, clave := d.paraElMotor()
	d.mu.Lock()
	fichero, carpeta := d.fichero, path.Dir(d.ruta)
	d.mu.Unlock()
	if x.firma == 0 && !alReves {
		doc = x.otro
		if x.turno.local == "" {
			fichero, carpeta = x.turno.File, path.Dir(x.turno.ruta)
		} else {
			fichero = api.File{Name: x.otro.Nombre, FolderID: fichero.FolderID}
		}
	}
	r, err = d.pdf.Aplicar(ctx, fichero, doc, clave, api.PDFCambio{Op: "anotar", Datos: c.Anotaciones, Copia: true, Sufijo: sufijo, Campos: permiso})
	return r, path.Join(carpeta, r.Fichero.Name), c.HayMas, err
}

// ---- El diálogo ----

type dialogoComparar struct {
	dialogoDePaginas
	ruta, clave *ui.Entrada
	// local es el elegido en este equipo, en vez de la ruta.
	local string
	// pideClave: el otro la tiene, y no es la del abierto.
	pideClave bool
	// parar deja lo que se está comparando; nil es que no se está.
	parar context.CancelFunc
}

func nuevoDialogoComparar(a *dialogoAbierto) *dialogoComparar {
	d := &dialogoComparar{dialogoDePaginas: dialogoDePaginas{a: a}, ruta: entradaDialogo("/Documentos/contrato-v2.pdf", 0)}
	d.ruta.Rotulo = a.t("pdf.dialog.comparar.path")
	d.ruta.AlCambiar(func(string) {
		if d.local = ""; d.pideClave || a.fallo != "" {
			d.esOtro()
			a.rehacer()
		}
		a.apagar(d.nada())
	})
	d.esOtro()
	return d
}

// esOtro: la contraseña y el fallo eran del de antes.
func (d *dialogoComparar) esOtro() {
	d.pideClave, d.a.fallo = false, ""
	d.clave = entradaDialogo("", 0)
	d.clave.Rotulo = d.a.t("pdf.compare.password")
	d.clave.Contrasena(true)
	d.clave.AlCambiar(func(string) { d.a.apagar(d.nada()) })
}

func (d *dialogoComparar) nada() bool {
	return d.local == "" && strings.TrimSpace(d.ruta.Texto()) == "" || d.pideClave && d.clave.Texto() == ""
}

func (d *dialogoComparar) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	d.ruta.Ancho, d.clave.Ancho = ancho, ancho
	if d.parar != nil {
		d.pieDeTanda(false, false, d.dejar, nil)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		return d.montar(ui.NuevoParrafo(a.t("pdf.working"), tema.TextoSM, ui.Normal, "text", v).A(ancho),
			container.New(anchoFijo{ancho: ancho}, ui.NuevaBarraProgreso(a.t("pdf.dialog.comparar.title"), -1)))
	}
	elegido := ""
	if d.local != "" {
		elegido = filepath.Base(d.local)
	}
	zona, _ := zonaDeElegir(a.t("pdf.open.pick"), elegido, "border", ancho, d.elegir)
	partes := []fyne.CanvasObject{
		textoDeDialogo(a.t("pdf.compare.help"), ancho),
		etiquetado(d.ruta.Rotulo, ancho, d.ruta), zona,
	}
	if d.pideClave {
		partes = append(partes, etiquetado(d.clave.Rotulo, ancho, d.clave))
	}
	if f := d.firmadas(ancho); len(f) > 0 {
		partes = append(partes, etiquetado(a.t("pdf.compare.signed"), ancho, f...))
	}
	d.pie(a.t("pdf.dialog.comparar.run"), d.nada(), func() {
		x := &comparador{abierto: a.p.doc, clave: d.clave.Texto()}
		x.turno.local = d.local
		if d.local == "" {
			x.turno.ruta = strings.TrimSpace(d.ruta.Texto())
		}
		d.comparar(x)
	})
	return d.montar(partes...)
}

// firmadas son las firmas detrás de las que se ha añadido algo: se compara con lo que firmaron.
func (d *dialogoComparar) firmadas(ancho float32) (out []fyne.CanvasObject) {
	p := d.a.p
	for i, f := range p.Contenido.Firmas {
		if f.CubreTodo {
			continue
		}
		dice := cmp.Or(f.Nombre, p.t("pdf.signatures.unnamed"))
		if f.Fecha != "" {
			dice += " · " + f.Fecha
		}
		b := NuevaAccion(dice, func() { d.comparar(&comparador{abierto: p.doc, firma: i + 1}) }).ConBorde()
		b.Ancho, b.Envuelto, b.AlInicio = ancho, true, true
		out = append(out, paraElDedo(b))
	}
	return out
}

func (d *dialogoComparar) elegir() {
	titulo, pedir := d.a.t("pdf.open.pick"), elegirVariosPDF
	go func() {
		rutas, err := pedir(titulo)
		if err != nil || len(rutas) == 0 {
			return
		}
		fyne.Do(func() {
			d.ruta.PonerTexto("")
			d.esOtro()
			if d.local = rutas[0]; d.a.abierto() {
				d.a.rehacer()
			}
		})
	}()
}

func (d *dialogoComparar) comparar(x *comparador) {
	a := d.a
	a.fallo = ""
	d.parar = a.p.compararCon(x, func(v *vistaComparada, err error) {
		d.parar = nil
		switch {
		case !a.abierto():
			return
		case err == nil:
			a.cerrar()
			a.p.ponerComparada(v)
			return
		case x.firma == 0 && api.PDFPideClave(err):
			if d.pideClave {
				a.fallo = a.t("sheet.msg.wrongPassword")
			}
			d.pideClave = true
			d.clave.PonerTexto("")
		default:
			a.fallo = a.p.falloAlComparar(err)
		}
		a.rehacer()
		if c := fyne.CurrentApp().Driver().CanvasForObject(d.clave); c != nil && d.pideClave {
			c.Focus(d.clave)
		}
	})
	a.dlg.AlCerrar = func() {
		d.dejar()
		a.cerrar()
	}
	a.rehacer()
}

// dejar para lo que se esté comparando: el diálogo vuelve a como estaba.
func (d *dialogoComparar) dejar() {
	if d.parar != nil {
		d.parar()
		d.parar = nil
		d.a.rehacer()
	}
}

// compararCon compara y entrega la vista de lo que sale, o por qué no la hay. Lo que devuelve lo
// para; parado, no contesta.
func (p *Pantalla) compararCon(x *comparador, listo func(*vistaComparada, error)) context.CancelFunc {
	ctx, parar := context.WithTimeout(p.ctx, plazo)
	parado := false
	go func() {
		defer parar()
		c, r, err := x.comparar(ctx)
		fyne.Do(func() { //nolint:contextcheck // lo que pide la vista dura lo que ella, no lo que esto
			defer p.avisarRed()
			switch {
			case parado || p.doc != x.abierto || p.Contenido == nil:
			case err != nil:
				listo(nil, err)
			default:
				listo(nuevaVistaComparada(p, x, c, r), nil)
			}
		})
	}()
	return func() { parado = true; parar() }
}

func (p *Pantalla) falloAlComparar(err error) string {
	var e *api.Error
	if NoEsta(err) || errors.As(err, &e) && e.Code() == "download_failed" {
		return p.t("pdf.dialog.comparar.error")
	}
	return p.mensajeDeError(err, "pdf.compare.failed")
}
