// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Buscar en la conversación
//
// Se busca aquí, en lo ya leído y lo que falte por leer del hilo: nada de lo escrito sale del
// dispositivo. Los mensajes donde sale se despliegan y enseñan los trozos bajo su cabecera.

type busquedaEnHilo struct {
	abierta  bool
	hilo     string
	consulta string
	hallados map[string]halladoEnMensaje
	// desplegados son los que ya se han abierto por esta consulta: si la persona pliega uno,
	// así se queda.
	desplegados map[string]bool
	// en es el mensaje en el que se está; vacío, ninguno.
	en string
}

type halladoEnMensaje struct {
	leido      int // cuánto texto se miró: cambia al llegar el cuerpo
	total      int
	fragmentos []Fragmento
}

// AbrirBusqueda abre la franja y pone el foco en su campo. Dice si había hilo donde buscar.
func (x *Lector) AbrirBusqueda() bool {
	if !x.abierto() || x.r == nil {
		return false
	}
	x.busca.abierta, x.busca.hilo = true, x.Conversacion.HiloID
	x.Refresh()
	if c := fyne.CurrentApp().Driver().CanvasForObject(x); c != nil && x.r.busca != nil {
		c.Focus(x.r.busca.entrada)
	}
	return true
}

func (x *Lector) cerrarBusqueda() {
	x.busca = busquedaEnHilo{}
	x.Refresh()
	if c := fyne.CurrentApp().Driver().CanvasForObject(x); c != nil && x.botonMas != nil && !ui.EsTactil() {
		c.Focus(x.botonMas)
	}
}

// buscarEnHilo cambia lo que se busca. Los cuerpos que falten se piden como al desplegar.
func (x *Lector) buscarEnHilo(consulta string) {
	x.busca.consulta, x.busca.hallados, x.busca.en = consulta, nil, ""
	x.busca.desplegados = map[string]bool{}
	if len([]rune(unEspacio(consulta))) >= letrasParaBuscar && x.AlDesplegar != nil {
		for _, m := range x.Conversacion.Mensajes {
			x.AlDesplegar(m.ID)
		}
	}
	x.Refresh()
}

// aplicarBusqueda mira los mensajes que hayan cambiado y despliega los que tienen algo.
func (r *lectorRenderer) aplicarBusqueda() {
	x := r.x
	if !x.busca.abierta || len([]rune(unEspacio(x.busca.consulta))) < letrasParaBuscar {
		x.busca.hallados = nil
		return
	}
	if x.busca.hallados == nil {
		x.busca.hallados = map[string]halladoEnMensaje{}
	}
	for _, t := range r.todas {
		id := t.Mensaje.ID
		c, _ := x.cuerpoDe(id)
		h, ya := x.busca.hallados[id]
		if !ya || h.leido != len(c.Texto) {
			h = halladoEnMensaje{leido: len(c.Texto)}
			texto, _ := separarCita(c.textoLeido())
			if texto == "" {
				texto = t.Mensaje.Extracto // es lo que se ve cuando el cuerpo no llega
			}
			h.total, h.fragmentos = BuscarEnTexto(texto, x.busca.consulta)
			x.busca.hallados[id] = h
		}
		if h.total > 0 && !x.busca.desplegados[id] {
			x.busca.desplegados[id] = true
			t.Expandida = true
			if r.ocultos[id] {
				r.mostrarMedio()
			}
		}
	}
}

func (x *Lector) halladoEn(id string) []Fragmento { return x.busca.hallados[id].fragmentos }

// pasarA va al mensaje siguiente (1) o al anterior (-1) con algo, y da la vuelta.
func (x *Lector) pasarA(paso int) {
	if x.r == nil {
		return
	}
	var con []string
	en := -1
	for _, t := range x.r.todas {
		if x.busca.hallados[t.Mensaje.ID].total > 0 {
			if t.Mensaje.ID == x.busca.en {
				en = len(con)
			}
			con = append(con, t.Mensaje.ID)
		}
	}
	if len(con) == 0 {
		return
	}
	if en < 0 && paso < 0 {
		en = 0
	}
	x.busca.en = con[(en+paso+len(con))%len(con)]
	x.IrAlMensaje(x.busca.en)
}

// estadoDeBusqueda dice si ya se está buscando, si aún faltan cuerpos por leer y cuántas
// coincidencias van (`FranjaDeBusqueda` de BuscarEnHilo.tsx).
func (x *Lector) estadoDeBusqueda() (buscando, leyendo bool, total int) {
	if len([]rune(unEspacio(x.busca.consulta))) < letrasParaBuscar {
		return false, false, 0
	}
	leidos := true
	for _, m := range x.Conversacion.Mensajes {
		total += x.busca.hallados[m.ID].total
		_, ya := x.cuerpoDe(m.ID)
		leidos = leidos && ya
	}
	return true, !leidos, total
}

// resumenDeBusqueda es «Coincidencias: 5», que no aparece, o vacío mientras no se sabe.
func (x *Lector) resumenDeBusqueda() string {
	buscando, leyendo, total := x.estadoDeBusqueda()
	switch {
	case !buscando || leyendo:
		return ""
	case total > 0:
		return x.T.T("find.matches", i18n.Vars{"count": total})
	default:
		return x.T.T("find.none", nil)
	}
}

// ---- La franja ----

type franjaBuscar struct {
	x                 *Lector
	entrada           *ui.Entrada
	cuenta            *ui.Rotulo
	rueda             *ui.Rueda
	antes, tras, aspa *ui.BotonIcono
	caja              *fyne.Container
}

func nuevaFranjaBuscar(x *Lector) *franjaBuscar {
	t := x.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	rueda := ui.NuevaRueda(16, "text-subtle", v)
	rueda.Rotulo = t.T("common.loading", nil)
	rueda.Hide()
	f := &franjaBuscar{
		x: x, entrada: ui.NuevaEntrada(t.T("find.action", nil)),
		cuenta: ui.NuevoRotulo("", tema.TextoSM, ui.Normal, "text-muted"),
		rueda:  rueda,
	}
	f.entrada.Icono, f.entrada.Rotulo = iconos.Buscar, t.T("find.action", nil)
	f.entrada.Con(ui.CampoSM)
	f.entrada.AlCambiar(x.buscarEnHilo)
	f.entrada.AlTeclear = func(k *fyne.KeyEvent) bool {
		switch k.Name {
		case fyne.KeyReturn, fyne.KeyEnter:
			if ui.Mayus() {
				x.pasarA(-1)
			} else {
				x.pasarA(1)
			}
		case fyne.KeyEscape:
			x.cerrarBusqueda()
		default:
			return false
		}
		return true
	}
	boton := func(i iconos.Icono, clave string, pulsar func()) *ui.BotonIcono {
		b := ui.NuevoBotonIcono(i, t.T(clave, nil), pulsar)
		b.Lado = ladoFlecha()
		return b
	}
	f.antes = boton(iconos.ChevronArriba, "find.previous", func() { x.pasarA(-1) })
	f.tras = boton(iconos.ChevronAbajo, "find.next", func() { x.pasarA(1) })
	f.aspa = boton(iconos.Cerrar, "common.close", x.cerrarBusqueda)
	f.caja = container.New(f, f.entrada, f.cuenta, f.rueda, f.antes, f.tras, f.aspa)
	return f
}

// anchoBuscar es lo que mide el campo en escritorio; en una línea caben además la cuenta y
// los botones, y en un teléfono la cuenta baja.
const anchoBuscar float32 = 20 * tema.Rem

func (f *franjaBuscar) enDos(ancho float32) bool { return ancho < anchoBuscar+14*tema.Rem }

func (f *franjaBuscar) alto(ancho float32) float32 {
	h := max(f.entrada.MinSize().Height, ladoFlecha())
	if f.enDos(ancho) {
		h += tema.Espacio(1) + tema.TextoSM.Linea // siempre: que no baile al escribir
	}
	return h
}

// MinSize implementa fyne.Layout.
func (f *franjaBuscar) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(4*ladoFlecha(), f.alto(0))
}

// Layout pone el campo, la cuenta (o la rueda) y los botones.
func (f *franjaBuscar) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	lado := ladoFlecha()
	fila := max(f.entrada.MinSize().Height, lado)
	hueco := tema.Espacio(1)
	x := t.Width
	for _, b := range []*ui.BotonIcono{f.aspa, f.tras, f.antes} {
		x -= lado
		b.Move(fyne.NewPos(x, (fila-lado)/2))
		b.Resize(fyne.NewSize(lado, lado))
	}
	he := f.entrada.MinSize().Height
	ancho := max(x-hueco, 0)
	mc := ui.MedidaRotulo(f.cuenta)
	f.cuenta.Resize(mc)
	mr := f.rueda.MinSize()
	f.rueda.Resize(mr)
	if f.enDos(t.Width) {
		f.cuenta.Move(fyne.NewPos(0, fila+hueco))
		f.rueda.Move(fyne.NewPos(0, fila+hueco+(tema.TextoSM.Linea-mr.Height)/2))
	} else {
		ancho = min(ancho, anchoBuscar)
		f.cuenta.Move(fyne.NewPos(ancho+tema.Espacio(3), (fila-mc.Height)/2))
		f.rueda.Move(fyne.NewPos(ancho+tema.Espacio(3), (fila-mr.Height)/2))
	}
	f.entrada.Move(fyne.NewPos(0, (fila-he)/2))
	f.entrada.Resize(fyne.NewSize(ancho, he))
}

// ponerBusca monta o quita la franja y la pone al día. Va fuera de `claveBarra`: rehacerla
// con cada repintado se llevaría el foco a mitad de palabra.
func (r *lectorRenderer) ponerBusca(abierto bool) {
	x := r.x
	if x.busca.abierta && (!abierto || x.busca.hilo != x.Conversacion.HiloID) {
		x.busca = busquedaEnHilo{} // otra conversación: lo buscado era de la anterior
	}
	if x.busca.abierta != (r.busca != nil) {
		r.busca = nil
		if x.busca.abierta {
			r.busca = nuevaFranjaBuscar(x)
		}
		r.montar()
	}
}

func (r *lectorRenderer) contarBusca() {
	if r.busca == nil {
		return
	}
	buscando, leyendo, _ := r.x.estadoDeBusqueda()
	cargando := buscando && leyendo
	r.busca.rueda.Tenir(tema.Color("text-subtle", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	verlo(r.busca.rueda, cargando)
	verlo(r.busca.cuenta, !cargando)
	r.busca.cuenta.Texto = r.x.resumenDeBusqueda()
	nada := true
	for _, h := range r.x.busca.hallados {
		nada = nada && h.total == 0
	}
	r.busca.antes.Inerte, r.busca.tras.Inerte = nada, nada
	r.busca.caja.Refresh()
}

// ---- Los trozos, bajo la cabecera del mensaje ----

// fragmentos enseña cada trozo en una línea, con lo encontrado en negrita y siempre a la
// vista: si no cabe, se corta por los lados.
type fragmentos struct {
	widget.BaseWidget
	lista []Fragmento
	v     tema.Variante
}

func nuevosFragmentos(lista []Fragmento, v tema.Variante) *fragmentos {
	f := &fragmentos{v: v}
	for _, x := range lista {
		// El que llega al tope venía de más texto.
		if utf8.RuneCountInString(x.Antes) == ladoFragmento {
			x.Antes = "…" + x.Antes
		}
		if utf8.RuneCountInString(x.Despues) == ladoFragmento {
			x.Despues += "…"
		}
		f.lista = append(f.lista, x)
	}
	f.ExtendBaseWidget(f)
	return f
}

// AccessibilityLabel es lo que se lee: los trozos, uno detrás de otro.
func (f *fragmentos) AccessibilityLabel() string {
	s := ""
	for _, x := range f.lista {
		s += x.Antes + x.Coincide + x.Despues + ". "
	}
	return s
}

// AccessibilityRole implementa fyne.Accessible.
func (f *fragmentos) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// CreateRenderer implementa fyne.Widget.
func (f *fragmentos) CreateRenderer() fyne.WidgetRenderer {
	r := &fragmentosRenderer{f: f, barra: canvas.NewRectangle(tema.Color("primary", f.v))}
	r.objetos = append(r.objetos, r.barra)
	for range f.lista {
		for i := range 3 {
			peso, tinta := ui.Normal, "text-muted"
			if i == 1 {
				peso, tinta = ui.Negrita, "text"
			}
			r.objetos = append(r.objetos, ui.Texto("", tema.TextoSM, peso, tema.Color(tinta, f.v)))
		}
	}
	return r
}

type fragmentosRenderer struct {
	f       *fragmentos
	barra   *canvas.Rectangle
	objetos []fyne.CanvasObject
}

func (r *fragmentosRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, float32(len(r.f.lista))*(tema.TextoSM.Linea+tema.Espacio(1)))
}

func (r *fragmentosRenderer) Layout(t fyne.Size) {
	r.barra.Resize(fyne.NewSize(barraCitaAncho, t.Height))
	cabe := max(t.Width-sangriaCita, 0)
	for i, x := range r.f.lista {
		y := float32(i)*(tema.TextoSM.Linea+tema.Espacio(1)) + tema.Espacio(1)/2
		textos := [3]*canvas.Text{}
		for j := range textos {
			textos[j], _ = r.objetos[1+3*i+j].(*canvas.Text)
		}
		medio := ui.Truncar(textos[1], x.Coincide, tema.TextoSM, ui.Negrita, cabe)
		// Lo de detrás es lo que sigue diciendo algo: lo de delante cede hasta la mitad.
		resto := max(cabe-medio, 0)
		despues := ui.Medir(x.Despues, tema.TextoSM, ui.Normal).Width
		antes := cortarPorDelante(x.Antes, max(resto/2, resto-despues))
		textos[0].Text = antes
		w := ui.Medir(antes, tema.TextoSM, ui.Normal).Width
		ui.Truncar(textos[2], x.Despues, tema.TextoSM, ui.Normal, max(resto-w, 0))
		ui.ColocarTexto(textos[0], tema.TextoSM, sangriaCita, y)
		ui.ColocarTexto(textos[1], tema.TextoSM, sangriaCita+w, y)
		ui.ColocarTexto(textos[2], tema.TextoSM, sangriaCita+w+medio, y)
	}
}

func (r *fragmentosRenderer) Refresh() {
	for _, o := range r.objetos {
		o.Refresh()
	}
}
func (r *fragmentosRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *fragmentosRenderer) Destroy()                     {}

// cortarPorDelante quita letras del principio hasta que cabe, con «…» en su sitio.
func cortarPorDelante(s string, cabe float32) string {
	if ui.Medir(s, tema.TextoSM, ui.Normal).Width <= cabe {
		return s
	}
	r := []rune(s)
	for i := 1; i < len(r); i++ {
		if corto := "…" + string(r[i:]); ui.Medir(corto, tema.TextoSM, ui.Normal).Width <= cabe {
			return corto
		}
	}
	return ""
}
