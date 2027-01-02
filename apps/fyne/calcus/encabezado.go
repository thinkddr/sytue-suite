// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El encabezado y el pie de la hoja impresa (`EncabezadoHoja.tsx`): tres zonas arriba y tres abajo,
// donde se escribe y se insertan campos. Lo que se escribe en cada una, en
// apps/nucleo/formula/analisis/encabezado.go, que también los pinta.

// ponerEncabezado pone el que trae el comando («null», los de serie) o, sin valor, abre el cuadro.
func (c *Lienzo) ponerEncabezado(valor string) {
	p := c.Libro.Impresion()
	if valor == "" {
		c.cuadroEncabezado(p.HeaderFooter)
		return
	}
	var e *analisis.EncabezadoHoja
	if json.Unmarshal([]byte(valor), &e) != nil {
		return
	}
	p.HeaderFooter = e
	c.Libro.PonerImpresion(p)
	c.trasCambio()
}

// De qué páginas es lo que se escribe.
const (
	hfTodas = iota
	hfPares
	hfPrimera
	hfGrupos
)

// zonaHF es una de las seis: arriba o abajo, y a la izquierda, en el centro o a la derecha.
type zonaHF struct{ sitio, lado int }

var (
	sitiosHF = [2]string{"insert.header", "insert.footer"}
	ladosHF  = [3]string{"image.align.left", "image.align.center", "image.align.right"}
)

// formEncabezado es el cuadro abierto.
type formEncabezado struct {
	c       *Lienzo
	q       *cuadro
	nombres [len(analisis.CamposZona)]string

	escrito [hfGrupos][2][3]analisis.TextoZona
	aparte  [hfGrupos]*ui.Eleccion // las casillas de «distinta»; hfTodas no tiene
	grupo   int                    // el que se está escribiendo
	en      zonaHF                 // dónde se escribió por última vez: ahí van los campos

	grupos      *ui.Segmentado
	gruposVer   []int // los que se ofrecen en grupos
	campos      [2][3]*ui.AreaTexto
	insertar    []*ui.Boton
	aspectos    [3]*editor.BotonCinta
	restablecer *ui.Boton
	llenando    bool // se están poniendo los textos de otro grupo: no es escribir
}

// nombresDeCampo son los de los campos, como se escriben entre corchetes, en el orden de
// [analisis.CamposZona].
func (c *Lienzo) nombresDeCampo() (out [len(analisis.CamposZona)]string) {
	for i, k := range [...]string{"pdf.outline.pageLabel", "wordcount.pages", "valid.kind.date", "sheet.mask.time", "names.scope.book", "sheet.hf.sheet"} {
		out[i] = c.t(k, nil)
	}
	return out
}

func (f *formEncabezado) escribir(g int, p analisis.CabeceraPie) {
	for s, z := range [2]analisis.Zonas{p.Header, p.Footer} {
		for l := range z {
			f.escrito[g][s][l] = analisis.TextoDeZona(z[l], f.nombres)
		}
	}
}

func (c *Lienzo) cuadroEncabezado(antes *analisis.EncabezadoHoja) *formEncabezado {
	f := &formEncabezado{c: c, nombres: c.nombresDeCampo(), en: zonaHF{0, 1}}
	// Parte de los de serie, para que se vea lo que ya sale.
	e := analisis.EncabezadoHoja{CabeceraPie: analisis.EncabezadoDeSerie}
	if antes != nil {
		e = *antes
	}
	f.escribir(hfTodas, e.CabeceraPie)
	f.escribir(hfPares, e.CabeceraPie)
	for g, p := range map[int]*analisis.CabeceraPie{hfPares: e.Even, hfPrimera: e.First} {
		clave := "insert.differentFirstPage"
		if g == hfPares {
			clave = "sheet.hf.evenDiff"
		}
		f.aparte[g] = ui.NuevaCasilla(c.t(clave, nil), func(si bool) {
			f.grupo = hfTodas
			if si {
				f.grupo = g
			}
			f.rehacer()
		})
		if p != nil {
			f.aparte[g].Marcada = true
			f.escribir(g, *p)
		}
	}
	f.grupos = ui.NuevoSegmentado(c.t("wordcount.pages", nil), nil, func(i int) {
		f.grupo = f.gruposVer[i]
		f.rehacer()
	})
	for s := range f.campos {
		for l := range f.campos[s] {
			f.campos[s][l] = f.nuevaZona(zonaHF{s, l})
		}
	}
	for _, n := range f.nombres {
		f.insertar = append(f.insertar, ui.NuevoBoton(n, func() { f.pegar("[" + n + "]") }).Con(ui.Secundario, ui.TallaSM))
	}
	for i, a := range [3]struct {
		icono iconos.Ed
		clave string
	}{{iconos.EdNegrita, "format.bold"}, {iconos.EdCursiva, "format.italic"}, {iconos.EdSubrayado, "format.underline"}} {
		f.aspectos[i] = editor.NuevoBotonCinta(a.icono, c.t(a.clave, nil), func() { f.alternar(i) })
	}
	f.restablecer = ui.NuevoBoton(c.t("pdf.fields.reset", nil), func() {
		f.escribir(hfTodas, analisis.EncabezadoDeSerie)
		f.aparte[hfPares].Marcada, f.aparte[hfPrimera].Marcada = false, false
		f.grupo = hfTodas
		f.rehacer()
	}).Con(ui.Fantasma, ui.TallaSM)

	f.q = c.abrirCuadroDe(ui.DialogoMD, "sheet.hf.title", "action.apply", func() { c.mandar(CmdEncabezadoYPie, f.leer()) }, f.filas()...)
	f.rehacer()
	return f
}

// nuevaZona es el campo de una de las seis.
func (f *formEncabezado) nuevaZona(z zonaHF) *ui.AreaTexto {
	a := ui.NuevaAreaTexto("")
	a.Filas = 2
	a.Rotulo = f.c.t(sitiosHF[z.sitio], nil) + ": " + f.c.t(ladosHF[z.lado], nil)
	a.AlEnfocar = func(si bool) {
		if si && f.en != z {
			f.en = z
			f.verAspecto()
		}
	}
	a.AlCambiar(func(s string) {
		if !f.llenando {
			f.escrito[f.grupo][z.sitio][z.lado].Texto = s
			f.rehacer()
		}
	})
	return a
}

// zona es lo escrito donde van los campos.
func (f *formEncabezado) zona() *analisis.TextoZona {
	return &f.escrito[f.grupo][f.en.sitio][f.en.lado]
}

// pegar escribe donde está el cursor, que se queda detrás.
func (f *formEncabezado) pegar(s string) {
	a := f.campos[f.en.sitio][f.en.lado]
	a.Pegar(s)
	if cv := fyne.CurrentApp().Driver().CanvasForObject(a); cv != nil {
		ui.Enfocar(cv, a)
	}
}

// alternar enciende o apaga la negrita, la cursiva o el subrayado de la zona, o de lo elegido en ella.
func (f *formEncabezado) alternar(i int) {
	z := f.zona()
	if s := f.campos[f.en.sitio][f.en.lado].SelectedText(); s != "" && s != z.Texto {
		marca := "[" + "biu"[i:i+1] + "]"
		f.pegar(marca + s + marca)
		return
	}
	que := [3]*bool{&z.Negrita, &z.Cursiva, &z.Subrayado}[i]
	*que = !*que
	f.verAspecto()
	f.rehacer()
}

// verAspecto pone los tres botones como está la zona.
func (f *formEncabezado) verAspecto() {
	z := f.zona()
	for i, si := range [3]bool{z.Negrita, z.Cursiva, z.Subrayado} {
		if b := f.aspectos[i]; b.Activo != si {
			b.Activo = si
			b.Refresh()
		}
	}
}

func (f *formEncabezado) codigos(g int) analisis.CabeceraPie {
	var z [2]analisis.Zonas
	for s := range z {
		for l := range z[s] {
			z[s][l] = f.escrito[g][s][l].Zona(f.nombres)
		}
	}
	return analisis.CabeceraPie{Header: z[0], Footer: z[1]}
}

// leer es lo escrito, con los códigos.
func (f *formEncabezado) leer() analisis.EncabezadoHoja {
	e := analisis.EncabezadoHoja{CabeceraPie: f.codigos(hfTodas)}
	for g, p := range map[int]**analisis.CabeceraPie{hfPares: &e.Even, hfPrimera: &e.First} {
		if f.aparte[g].Marcada {
			suyo := f.codigos(g)
			*p = &suyo
		}
	}
	return e
}

func (f *formEncabezado) filas() []fyne.CanvasObject {
	t := func(k string) string { return f.c.t(k, nil) }
	out := []fyne.CanvasObject{container.New(ui.Columna{Hueco: huecoOpcion}, f.aparte[hfPrimera], f.aparte[hfPares])}
	if len(f.gruposVer) > 1 {
		out = append(out, container.New(ui.Fila{}, f.grupos))
	}
	botones := container.New(ui.Flujo{Hueco: tema.Espacio(1)})
	for _, b := range f.insertar {
		botones.Add(b)
	}
	for _, b := range f.aspectos {
		botones.Add(b)
	}
	out = append(out, container.New(ui.Columna{Hueco: huecoOpcion}, botones,
		ui.NuevoParrafo(f.c.t("sheet.hf.help", i18n.Vars{"field": f.nombres[0]}), tema.TextoSM, ui.Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))))
	columnas := len(ladosHF)
	if cv := fyne.CurrentApp().Driver().CanvasForObject(f.c); cv != nil && cv.Size().Width < ui.Estrecho {
		columnas = 1 // en el teléfono, una debajo de otra
	}
	p := f.codigos(f.grupo)
	for s, z := range [2]analisis.Zonas{p.Header, p.Footer} {
		zonas := container.New(ui.Rejilla{Fijas: columnas, Hueco: tema.Espacio(2)})
		for l, a := range f.campos[s] {
			if a.Invalida == z.Caben() {
				a.Invalida = !z.Caben()
				a.Refresh()
			}
			zonas.Add(ui.GrupoCampo(t(ladosHF[l]), false, a, "", ""))
		}
		mal := ""
		if !z.Caben() {
			mal = f.c.t("sheet.hf.tooLong", i18n.Vars{"max": analisis.MaxZonas})
		}
		out = append(out, ui.GrupoCampo(t(sitiosHF[s]), false, zonas, "", mal))
	}
	return append(out, container.New(ui.Fila{}, f.restablecer))
}

func (f *formEncabezado) rehacer() {
	f.gruposVer, f.grupos.Opciones = []int{hfTodas}, []string{f.c.t("pdf.measure.allPages", nil)}
	if f.aparte[hfPares].Marcada {
		f.gruposVer, f.grupos.Opciones = append(f.gruposVer, hfPares), []string{f.c.t("pdf.pages.odd", nil), f.c.t("pdf.pages.even", nil)}
	}
	if f.aparte[hfPrimera].Marcada {
		f.gruposVer, f.grupos.Opciones = append(f.gruposVer, hfPrimera), append(f.grupos.Opciones, f.c.t("pdf.page.first", nil))
	}
	for i, g := range f.gruposVer {
		if g == f.grupo {
			f.grupos.Elegida = i
		}
	}
	f.grupos.Refresh()
	f.llenando = true
	for s := range f.campos {
		for l, a := range f.campos[s] {
			if t := f.escrito[f.grupo][s][l].Texto; a.Texto() != t {
				a.PonerTexto(t)
			}
		}
	}
	f.llenando = false
	f.verAspecto()
	if f.q == nil {
		return
	}
	f.q.rehacer(f.filas()...)
	inerte := false
	for _, g := range f.gruposVer {
		p := f.codigos(g)
		inerte = inerte || !p.Header.Caben() || !p.Footer.Caben()
	}
	f.q.aceptar.Inerte = inerte
	f.q.aceptar.Refresh()
}
