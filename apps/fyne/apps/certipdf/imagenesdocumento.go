// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	_ "image/jpeg" // las fotos de un PDF son JPEG o PNG
	_ "image/png"
	"path/filepath"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Las fotos y los logotipos del documento, para guardarlos sueltos: salen del dibujo de la
// página, que ya las lleva dentro. Es `ImagenesDelDocumento.tsx`.

const (
	// Las páginas que se miran y las imágenes que se enseñan: todas a la vez en memoria.
	topeDePaginasConImagen = 300
	topeDeImagenes         = 200
	// loteDeImagenes es de cuántas en cuántas páginas se pide, como al dibujar.
	loteDeImagenes = 4
	// pixelesDeMiniatura es lo más grande que se descomprime solo para enseñarla.
	pixelesDeMiniatura = 64e6
)

// imagenHallada es una, con su miniatura (nil si no se deja leer: se guarda igual).
type imagenHallada struct {
	imagenDePagina
	mini image.Image
}

type dialogoImagenes struct {
	dialogoDePaginas
	todas    bool
	halladas []imagenHallada
	va       int // por qué página va; 0 si ya ha acabado
	turno    int // cambia al cambiar de pestaña: lo que conteste la otra ya no vale
	estado   string
	parar    context.CancelFunc
}

func nuevoDialogoImagenes(a *dialogoAbierto) *dialogoImagenes {
	return &dialogoImagenes{dialogoDePaginas: dialogoDePaginas{a: a}}
}

func (d *dialogoImagenes) hasta() int {
	return min(d.a.p.Contenido.Total, topeDePaginasConImagen)
}

// buscar mira la página que se ve, o todas.
func (d *dialogoImagenes) buscar(todas bool) {
	p := d.a.p
	if d.parar != nil {
		d.parar()
	}
	ctx, parar := context.WithCancel(p.ctx)
	d.todas, d.halladas, d.a.fallo, d.estado, d.parar = todas, nil, "", "", parar
	d.turno++
	if todas {
		d.lote(ctx, d.turno, 1, d.hasta())
		return
	}
	d.lote(ctx, d.turno, p.PaginaActual, p.PaginaActual)
}

// lote pide un puñado de páginas y, si el diálogo sigue abierto y en lo mismo, el siguiente.
func (d *dialogoImagenes) lote(ctx context.Context, turno, desde, ultima int) {
	p, doc := d.a.p, d.a.p.doc
	d.va = desde
	hasta := min(desde+loteDeImagenes-1, ultima)
	ya := make([]imagenDePagina, len(d.halladas))
	for i, x := range d.halladas {
		ya[i] = x.imagenDePagina
	}
	go func() {
		pide, parar := context.WithTimeout(ctx, plazo)
		defer parar()
		var r struct {
			Paginas map[int]string `json:"paginas"`
		}
		err := doc.Leer(pide, "/pdf/render", map[string]string{"paginas": rango(desde, hasta), "escala": "1"}, &r)
		var nuevas []imagenHallada
		for n := desde; n <= hasta && len(ya) < topeDeImagenes; n++ {
			// Un logotipo está en cada página: cuenta una vez.
			for _, x := range imagenesDelSVG(r.Paginas[n]) {
				if len(ya) < topeDeImagenes && !slices.Contains(ya, x) {
					ya = append(ya, x) //nolint:makezero // es la copia de las que ya había, llena a propósito
					nuevas = append(nuevas, imagenHallada{imagenDePagina: x, mini: miniaturaDe(x)})
				}
			}
		}
		fyne.Do(func() {
			defer p.avisarRed()
			if !d.a.abierto() || p.doc != doc {
				d.parar()
				return
			}
			if d.turno != turno {
				return
			}
			d.halladas = append(d.halladas, nuevas...)
			switch {
			case err != nil:
				d.va, d.a.fallo = 0, p.t("pdf.error.render")
			case hasta >= ultima || len(d.halladas) >= topeDeImagenes:
				d.va = 0
			default:
				d.lote(ctx, turno, hasta+1, ultima)
			}
			d.a.rehacer()
		})
	}()
}

// miniaturaDe la encoge para la cuadrícula: enteras y a la vez no cabrían.
func miniaturaDe(x imagenDePagina) image.Image {
	datos, err := base64.StdEncoding.DecodeString(x.datos)
	if err != nil {
		return nil
	}
	m, _, err := image.DecodeConfig(bytes.NewReader(datos))
	if err != nil || m.Width < 1 || m.Height < 1 || float64(m.Width)*float64(m.Height) > pixelesDeMiniatura {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil
	}
	const lado = 256
	k := min(lado/float64(max(m.Width, m.Height)), 1)
	out := image.NewRGBA(image.Rect(0, 0, max(int(float64(m.Width)*k), 1), max(int(float64(m.Height)*k), 1)))
	xdraw.ApproxBiLinear.Scale(out, out.Bounds(), img, img.Bounds(), xdraw.Src, nil)
	return out
}

func (d *dialogoImagenes) nombre(i int) string {
	ext := "png"
	if d.halladas[i].tipo == "jpeg" {
		ext = "jpg"
	}
	return nombreDePagina(d.a.t("pdf.images.file"), i+1, len(d.halladas), ext)
}

// guardarUna la deja en descargas y lo dice aquí mismo, que se puede querer otra.
func (d *dialogoImagenes) guardarUna(i int) {
	nombre, datos := d.nombre(i), d.halladas[i].datos
	d.guardar(func() (string, error) {
		b, err := base64.StdEncoding.DecodeString(datos)
		if err != nil {
			return "", err
		}
		return guardarEnDescargas(nombre, b)
	}, func(ruta string) {
		d.estado = d.a.p.tv("pdf.download.done", i18n.Vars{"name": filepath.Base(ruta)})
		d.a.rehacer()
	})
}

// guardarTodas las deja en un solo .zip, como la web.
func (d *dialogoImagenes) guardarTodas() {
	p, n := d.a.p, len(d.halladas)
	nombres := make([]string, n)
	for i := range nombres {
		nombres[i] = d.nombre(i)
	}
	halladas := slices.Clone(d.halladas)
	archivo := p.t("pdf.menu.images") + ".zip"
	d.guardar(func() (string, error) {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for i, x := range halladas {
			// Ya vienen comprimidas: guardarlas tal cual.
			w, err := z.CreateHeader(&zip.FileHeader{Name: nombres[i], Method: zip.Store})
			if err != nil {
				return "", err
			}
			datos, err := base64.StdEncoding.DecodeString(x.datos)
			if err != nil {
				return "", err
			}
			if _, err := w.Write(datos); err != nil {
				return "", err
			}
		}
		if err := z.Close(); err != nil {
			return "", err
		}
		return guardarEnDescargas(archivo, b.Bytes())
	}, func(string) {
		d.a.cerrar()
		p.Error, p.Copia, p.Aviso = "", "", p.tv("pdf.images.saved", i18n.Vars{"n": n})
		p.Recomponer()
	})
}

// guardar escribe fuera del hilo de la interfaz.
func (d *dialogoImagenes) guardar(escribir func() (string, error), hecho func(ruta string)) {
	p, doc := d.a.p, d.a.p.doc
	go func() {
		ruta, err := escribir()
		fyne.Do(func() {
			defer p.avisarRed()
			if !d.a.abierto() || p.doc != doc {
				return
			}
			if err != nil {
				d.a.fallo = p.t("pdf.download.failed")
				d.a.rehacer()
				return
			}
			d.a.fallo = ""
			hecho(ruta)
		})
	}()
}

func (d *dialogoImagenes) vista(ancho float32) fyne.CanvasObject {
	a, p := d.a, d.a.p
	if d.turno == 0 {
		d.buscar(false)
	}
	n := len(d.halladas)
	pestana := func(clave string, todas bool) fyne.CanvasObject {
		b := NuevaAccion(a.t(clave), func() {
			if d.todas != todas {
				d.buscar(todas)
				a.rehacer()
			}
		}).ConBorde()
		b.Peso, b.Alto = ui.Normal, ui.SueloTactil(tema.Espacio(8))
		if d.todas == todas {
			b.Fondo, b.FondoEncima = "selected", ""
		}
		return b
	}
	estado := d.estado
	total := p.Contenido.Total
	switch {
	case estado != "":
	case d.va > 0 && d.todas:
		estado = p.tv("pdf.images.searching", i18n.Vars{"n": d.va, "total": d.hasta()})
	case d.va > 0:
		estado = p.tv("pdf.images.searching", i18n.Vars{"n": d.va, "total": total})
	case n == 0 && a.fallo == "":
		estado = a.t("pdf.images.none")
	case n >= topeDeImagenes || d.todas && total > d.hasta():
		estado = p.tv("pdf.images.limit", i18n.Vars{"n": n})
	case n > 0:
		estado = a.t("pdf.images.note")
	}
	rejilla := ui.Rejilla{Min: 7 * tema.Rem, Hueco: tema.Espacio(2)}
	lado := rejilla.AnchoColumna(ancho)
	fichas := make([]fyne.CanvasObject, n)
	for i, x := range d.halladas {
		fichas[i] = nuevaFichaDeImagen(x.mini, lado, p.tv("pdf.images.one", i18n.Vars{"n": i + 1}), func() { d.guardarUna(i) })
	}
	d.pie(p.tv("pdf.images.download", i18n.Vars{"n": n}), d.va > 0 || n == 0, d.guardarTodas)
	return d.montar(
		container.New(&filaQueEnvuelve{hueco: tema.Espacio(1.5), huecoY: tema.Espacio(1.5), ancho: ancho},
			pestana("pdf.images.page", false), pestana("pdf.images.all", true)),
		textoDeDialogo(estado, ancho),
		container.New(ui.Rejilla{Fijas: rejilla.Columnas(ancho), Hueco: rejilla.Hueco}, fichas...),
	)
}

// fichaDeImagen es una imagen en su cuadro: pulsarla la guarda.
type fichaDeImagen struct {
	ui.Pulsable
	img  image.Image
	lado float32
}

func nuevaFichaDeImagen(img image.Image, lado float32, rotulo string, f func()) fyne.CanvasObject {
	x := &fichaDeImagen{img: img, lado: lado}
	x.Nombre, x.AlPulsar = rotulo, f
	x.ExtendBaseWidget(x)
	return ui.NuevaPista(rotulo, x)
}

func (f *fichaDeImagen) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &pintaFichaDeImagen{
		f: f, foto: canvas.NewImageFromImage(f.img),
		papel: canvas.NewRectangle(color.Transparent), esquina: canvas.NewRectangle(color.Transparent),
		glifo: iconos.Trazo(iconos.Descargar, 14, "text", v),
	}
	r.papel.CornerRadius, r.papel.StrokeWidth, r.esquina.CornerRadius = tema.RadioMD, tema.Borde, tema.RadioSM
	r.foto.FillMode, r.foto.Hidden = canvas.ImageFillContain, f.img == nil
	r.Refresh()
	return r
}

type pintaFichaDeImagen struct {
	f              *fichaDeImagen
	papel, esquina *canvas.Rectangle
	foto           *canvas.Image
	glifo          *iconos.Dibujo
}

func (r *pintaFichaDeImagen) MinSize() fyne.Size { return fyne.NewSquareSize(r.f.lado) }
func (r *pintaFichaDeImagen) Destroy()           {}
func (r *pintaFichaDeImagen) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.papel, r.foto, r.esquina, r.glifo.Objeto()}
}

func (r *pintaFichaDeImagen) Layout(t fyne.Size) {
	m := tema.Espacio(1)
	r.papel.Resize(t)
	r.foto.Move(fyne.NewPos(m, m))
	r.foto.Resize(fyne.NewSize(max(t.Width-2*m, 0), max(t.Height-2*m, 0)))
	const lado = 18
	r.esquina.Move(fyne.NewPos(t.Width-m-lado, t.Height-m-lado))
	r.esquina.Resize(fyne.NewSquareSize(lado))
	r.glifo.Colocar(t.Width-m-lado+2, t.Height-m-lado+2, 14)
}

func (r *pintaFichaDeImagen) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.papel.FillColor, r.papel.StrokeColor = tema.Color("surface-raised", v), tema.Color("border", v)
	if r.f.Encima() {
		r.papel.FillColor = tema.Color("bg-subtle", v)
	}
	if r.f.Enfocado() {
		r.papel.StrokeColor = tema.Color("focus-ring", v)
	}
	r.esquina.FillColor = tema.Color("surface", v)
	r.papel.Refresh()
	r.esquina.Refresh()
	r.glifo.Tenir("text", v)
}
