// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

// En la web: apps/frontend/apps/mail/src/components/MessageReader.tsx (QuickReplyBox)

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// filasRapida es el `rows={3}` de la respuesta rápida.
const filasRapida = 3

// rapidaAMedias es la respuesta rápida de UN hilo: lo escrito, mientras dure la sesión y solo
// aquí, para que ir a mirar otra conversación no lo pierda.
type rapidaAMedias struct {
	texto             string
	modo              Respuesta
	abierta, enviando bool
}

// tallaMaximizar es el `size={14}` del glifo que lleva al redactor.
const tallaMaximizar float32 = 14

// respuestaRapida contesta al pie del hilo: empieza como una línea que invita a escribir y, al
// pulsarla, se despliega en su sitio, con envío directo (Ctrl/⌘+Intro) o el salto al redactor
// con lo ya escrito.
type respuestaRapida struct {
	widget.BaseWidget
	L        *Lector
	m        Mensaje
	hilo     string
	est      *rapidaAMedias
	ancho    float32
	enfocada bool

	// abrir es la línea plegada entera, sin rótulo propio: el texto (invita) y el glifo van
	// encima, en la tinta de una marca de agua y no en la seminegrita de un botón.
	abrir, descartar, enviar *ui.Boton
	invita                   *ui.Rotulo
	glifos                   [2]*iconos.Dibujo // el de Responder y el de ResponderATodos
	// «Abrir redactor completo», solo con su glifo y con su texto: un botón no cambia de
	// forma una vez montado.
	ampliar, ampliarConTexto *ui.Boton
	modos                    *ui.Segmentado
	para, pista              *ui.Rotulo
	tecla                    *ui.Tecla
	area                     *ui.AreaTexto
	r                        *rapidaRenderer
}

func nuevaRespuestaRapida(l *Lector) *respuestaRapida {
	x := &respuestaRapida{L: l, est: &rapidaAMedias{}}
	t, v := l.T, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x.abrir = ui.NuevoBoton("", x.Abrir).Con(ui.Fantasma, ui.TallaSM)
	x.invita = ui.NuevoRotulo("", tema.TextoSM, ui.Normal, "text-subtle")
	x.invita.Truncar = true
	x.glifos = [2]*iconos.Dibujo{Glifo(ResponderD, TallaGlifoLector, "text-subtle", v), Glifo(ResponderTodosD, TallaGlifoLector, "text-subtle", v)}
	completo := t.T("reader.quickReplyExpand", nil)
	x.ampliar = ui.NuevoBoton(completo, x.alRedactor).Con(ui.Fantasma, ui.TallaXS).ConIcono(iconos.Maximizar, tallaMaximizar)
	x.ampliar.SoloIcono, x.ampliar.Rotulo = true, completo
	x.ampliar.Ayuda = completo
	x.ampliarConTexto = ui.NuevoBoton(completo, x.alRedactor).Con(ui.Fantasma, ui.TallaXS).ConIcono(iconos.Maximizar, tallaMaximizar)
	x.descartar = ui.NuevoBoton(t.T("compose.discard", nil), x.tirar).Con(ui.Fantasma, ui.TallaSM)
	x.enviar = ui.NuevoBoton(t.T("compose.send", nil), x.mandar).Con(ui.Primario, ui.TallaSM)
	x.enviar.Glifo, x.enviar.TamIcono = Glifo(ResponderD, TallaGlifoLector, "on-primary", v), TallaGlifoLector
	x.modos = ui.NuevoSegmentado(t.T("reader.reply", nil), []string{t.T("reader.reply", nil), t.T("reader.replyAll", nil)},
		func(i int) { x.elegirModo([]Respuesta{Responder, ResponderATodos}[i]) })
	x.para = ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "text-muted")
	x.para.Truncar = true
	x.pista = ui.NuevoRotulo(t.T("compose.send", nil), tema.TextoXS, ui.Normal, "text-subtle")
	x.tecla = ui.TeclaSuperficie(ui.AtajoDelSistema("Ctrl+Enter"))
	x.area = ui.NuevaAreaTexto("")
	x.area.Filas = filasRapida
	x.area.ConPropia(ui.CampoPropio{Texto: tema.TextoBase, Plano: true})
	x.area.AlCambiar(func(s string) {
		x.est.texto = s
		x.pintarEnviar()
	})
	x.area.AlEnfocar = func(si bool) {
		x.enfocada = si
		if x.r != nil {
			x.r.pintarFoco()
		}
	}
	x.area.AlAtajo = func(s fyne.Shortcut) bool {
		if !esCtrlIntro(s) {
			return false
		}
		x.mandar()
		return true
	}
	// Escape pliega la caja vacía; con algo escrito, no lo pierde.
	x.area.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyEscape || strings.TrimSpace(x.est.texto) != "" {
			return false
		}
		x.plegar()
		return true
	}
	x.ExtendBaseWidget(x)
	return x
}

// esCtrlIntro dice si el atajo es Ctrl/⌘+Intro, el «Enviar» de las dos formas de escribir.
func esCtrlIntro(s fyne.Shortcut) bool {
	c, ok := s.(*desktop.CustomShortcut)
	return ok && (c.KeyName == fyne.KeyReturn || c.KeyName == fyne.KeyEnter) &&
		c.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) != 0
}

// poner lleva la caja al último mensaje de un hilo. En el mismo hilo se queda como está —ha
// llegado otro mensaje mientras se escribe—; en otro, sale lo que se dejó allí a medias.
func (x *respuestaRapida) poner(hilo string, m Mensaje) {
	x.m = m
	if x.hilo == hilo {
		return
	}
	x.hilo = hilo
	x.est = x.L.rapidaDe(hilo)
	x.area.PonerTexto(x.est.texto)
}

// rapidaDe es lo que hay a medias en ese hilo, o una respuesta sin empezar.
func (x *Lector) rapidaDe(hilo string) *rapidaAMedias {
	if x.rapidas == nil {
		x.rapidas = map[string]*rapidaAMedias{}
	}
	// Las que no llegaron a tener nada no se guardan: al volver, la línea de siempre.
	for h, e := range x.rapidas {
		if h != hilo && !e.enviando && strings.TrimSpace(e.texto) == "" {
			delete(x.rapidas, h)
		}
	}
	e := x.rapidas[hilo]
	if e == nil {
		e = &rapidaAMedias{modo: x.principal()}
		x.rapidas[hilo] = e
	}
	return e
}

// hayRapida dice si el hilo abierto se puede contestar desde aquí.
func (x *Lector) hayRapida() bool {
	return !x.SoloLectura && x.AlEnviarRapida != nil && x.AlResponderCon != nil
}

// AbrirRapida despliega la respuesta rápida y la trae a la vista: es el botón del muelle del
// teléfono. Sin ella, el redactor.
func (x *Lector) AbrirRapida() {
	if x.r == nil || x.r.rapida == nil || !x.hayRapida() || !x.abierto() {
		x.responder(x.principal())
		return
	}
	x.r.rapida.Abrir()
}

// Abrir la despliega con el foco puesto.
func (x *respuestaRapida) Abrir() {
	x.est.abierta = true
	x.recolocar()
	if c := fyne.CurrentApp().Driver().CanvasForObject(x); c != nil {
		ui.Enfocar(c, x.area)
	}
}

func (x *respuestaRapida) plegar() {
	x.est.abierta = false
	if c := fyne.CurrentApp().Driver().CanvasForObject(x); c != nil && x.enfocada {
		c.Unfocus()
	}
	x.recolocar()
}

// recolocar vuelve a repartir el hilo, que ahora mide otra cosa, y la deja a la vista: es lo
// último que hay en él.
func (x *respuestaRapida) recolocar() {
	x.Refresh()
	if r := x.L.r; r != nil {
		r.tocado = true
		r.pila.Refresh()
		r.desplaza.Refresh()
		if x.est.abierta {
			r.desplaza.ScrollToBottom()
		}
	}
}

func (x *respuestaRapida) elegirModo(m Respuesta) {
	x.est.modo = m
	x.Refresh()
}

// vaciar olvida lo escrito en el hilo de `est`, que puede no ser ya el que se está mirando: un
// envío acaba cuando acaba.
func (x *respuestaRapida) vaciar(est *rapidaAMedias) {
	est.texto, est.abierta, est.enviando = "", false, false
	if x.est == est {
		x.area.PonerTexto("")
		x.plegar()
	}
}

// tirar es «Descartar», con «Deshacer»: son tres teclas de distancia de perder un párrafo.
func (x *respuestaRapida) tirar() {
	est, antes := x.est, *x.est
	hilo := x.hilo
	x.vaciar(est)
	if strings.TrimSpace(antes.texto) == "" || x.L.AlDescartarRapida == nil {
		return
	}
	x.L.AlDescartarRapida(func() {
		vuelve := antes
		x.L.rapidas[hilo] = &vuelve
		if x.hilo == hilo {
			x.est = &vuelve
			x.area.PonerTexto(vuelve.texto)
			x.recolocar()
		}
	})
}

// alRedactor abre el redactor completo con lo escrito, que deja de estar aquí.
func (x *respuestaRapida) alRedactor() {
	texto := strings.TrimSpace(x.est.texto)
	modo := x.est.modo
	x.vaciar(x.est)
	x.L.AlResponderCon(x.m, modo, texto)
}

func (x *respuestaRapida) mandar() {
	texto, est := strings.TrimSpace(x.est.texto), x.est
	if texto == "" || est.enviando {
		return
	}
	x.L.AlEnviarRapida(x.m, est.modo, texto, func(enviando bool) {
		est.enviando = enviando
		x.Refresh()
	}, func() { x.vaciar(est) })
}

// aQuienes son las personas a las que va: quien escribió o, a todos, también las demás.
func (x *respuestaRapida) aQuienes() string {
	if x.est.modo != ResponderATodos {
		return NombreVisible(x.L.T, x.m.De)
	}
	var ds []Direccion
	for _, grupo := range [][]Direccion{x.m.De, x.m.Para, x.m.CC} {
		for _, d := range grupo {
			if x.L.EsPropia == nil || !x.L.EsPropia(d.Correo) {
				ds = append(ds, d)
			}
		}
	}
	return UnirDirecciones(ds)
}

// estrecha es por debajo de `sm:`: «Abrir redactor completo» se queda en su glifo y no se
// enseña el atajo de teclado.
func (x *respuestaRapida) estrecha() bool {
	return x.ancho > 0 && x.ancho < ui.CorteSM-tema.Espacio(12)
}

// pintarTextos pone a quién se contesta y cómo.
func (x *respuestaRapida) pintarTextos() {
	t := x.L.T
	if !x.hayTodos() {
		x.est.modo = Responder
	}
	rotulo := t.T("reader.quickReplyPlaceholder", i18n.Vars{"name": NombreVisible(t, x.m.De)})
	x.modos.Elegida = 0
	if x.est.modo == ResponderATodos {
		rotulo, x.modos.Elegida = t.T("reader.replyAll", nil), 1
	}
	x.abrir.Rotulo, x.invita.Texto, x.area.Rotulo = rotulo, rotulo, rotulo
	x.area.PonerMarcaDeAgua(rotulo)
	x.descartar.Inerte = x.est.enviando
	x.para.Texto = t.T("reader.to", i18n.Vars{"addresses": x.aQuienes()})
	x.pintarEnviar()
}

// hayTodos dice si contestar a todos es contestar a alguien más. Si no, no se ofrece: un
// conmutador de una sola opción no elige nada.
func (x *respuestaRapida) hayTodos() bool { return x.L.VaAMas != nil && x.L.VaAMas(x.m) }

func (x *respuestaRapida) pintarEnviar() {
	inerte := strings.TrimSpace(x.est.texto) == ""
	if x.enviar.Inerte != inerte || x.enviar.Cargando != x.est.enviando {
		x.enviar.Inerte, x.enviar.Cargando = inerte, x.est.enviando
		x.enviar.Refresh()
	}
}

// AccessibilityLabel dice qué es el grupo; lo de dentro ya se anuncia solo.
func (x *respuestaRapida) AccessibilityLabel() string { return x.abrir.Rotulo }

// AccessibilityRole es un grupo de controles.
func (x *respuestaRapida) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

// ---- Cómo se pinta ----

func (x *respuestaRapida) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-card")
	r := &rapidaRenderer{
		x:      x,
		sombra: ui.NuevaSombra(tema.SombraXS, radio),
		// `0 0 0 2px` de la marca al 18 %: el contraste lo pone el borde, que toma la marca.
		aro:     ui.NuevoAroCon("selected", radio, ui.SinHueco, v),
		caja:    ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), radio).ConTrazo(),
		divisor: canvas.NewRectangle(tema.Color("border-subtle", v)),
	}
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.aro.Antes(r.caja.Objetos()...)...)
	r.objetos = append(r.objetos, r.divisor, x.abrir, x.invita, x.glifos[0].Objeto(), x.glifos[1].Objeto(),
		x.modos, x.para, x.ampliar, x.ampliarConTexto, x.area, x.tecla, x.pista, x.descartar, x.enviar)
	ui.DejarSubirTeclas(r.objetos...)
	x.r = r
	r.Refresh()
	return r
}

type rapidaRenderer struct {
	x       *respuestaRapida
	sombra  *ui.Sombra
	aro     *ui.Aro
	caja    *ui.Caja
	divisor *canvas.Rectangle
	objetos []fyne.CanvasObject
}

func (r *rapidaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *rapidaRenderer) Destroy()                     {}

// cabecera y pie son los altos de sus filas: el control más alto de cada una.
func (r *rapidaRenderer) cabecera() float32 {
	return max(r.x.modos.MinSize().Height, r.x.ampliar.MinSize().Height)
}

func (r *rapidaRenderer) pie() float32 { return r.x.enviar.MinSize().Height }

// MinSize: plegada, `py-2.5` alrededor de una línea `min-h-8`; desplegada, la cabecera
// (`py-2` y su filete), el `pt-2.5`, el área, el `mt-3`, los botones y el `pb-3.5`.
func (r *rapidaRenderer) MinSize() fyne.Size {
	x := r.x
	if !x.est.abierta {
		return fyne.NewSize(tema.Espacio(40), 2*tema.Borde+2*tema.Espacio(2.5)+r.linea())
	}
	return fyne.NewSize(tema.Espacio(40), 3*tema.Borde+2*tema.Espacio(2)+r.cabecera()+
		tema.Espacio(2.5)+x.area.MinSize().Height+tema.Espacio(3)+r.pie()+tema.Espacio(3.5))
}

func (r *rapidaRenderer) linea() float32 {
	return max(tema.Espacio(8), r.x.abrir.MinSize().Height, r.x.ampliar.MinSize().Height)
}

func (r *rapidaRenderer) Layout(t fyne.Size) {
	x := r.x
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	if !x.est.abierta {
		margen, alto := tema.Borde+tema.Espacio(1.5), r.linea()
		y := (t.Height - alto) / 2
		m := x.ampliar.MinSize()
		centrarEn(x.ampliar, t.Width-tema.Borde-tema.Espacio(3.5)-m.Width, y, alto, m)
		ancho := max(x.ampliar.Position().X-tema.Espacio(2)-margen, 0)
		centrarEn(x.abrir, margen, y, alto, fyne.NewSize(ancho, x.abrir.MinSize().Height))
		dentro := margen + tema.Espacio(2) // con el borde y el margen, el `px-3.5`
		for _, g := range x.glifos {
			centrarEn(g.Objeto(), dentro, y, alto, fyne.NewSquareSize(TallaGlifoLector))
		}
		dentro += TallaGlifoLector + tema.Espacio(2.5)
		centrarEn(x.invita, dentro, y, alto, fyne.NewSize(max(margen+ancho-tema.Espacio(2)-dentro, 0), x.invita.MinSize().Height))
		return
	}
	margen := tema.Borde + tema.Espacio(4)
	util := max(t.Width-2*margen, 0)
	y, alto := tema.Borde+tema.Espacio(2), r.cabecera()
	ampliar, xPara := x.ampliar, margen
	if x.ampliarConTexto.Visible() {
		ampliar = x.ampliarConTexto
	}
	ma := ampliar.MinSize()
	centrarEn(ampliar, margen+util-ma.Width, y, alto, ma)
	if x.modos.Visible() {
		mm := x.modos.MinSize()
		centrarEn(x.modos, margen, y, alto, mm)
		xPara += mm.Width + tema.Espacio(2)
	}
	libre := margen + util - ma.Width - tema.Espacio(2) - xPara
	if libre < tema.Espacio(20) {
		libre = 0 // «Pa…» no dice a quién: en un teléfono de 320 no se pone
	}
	centrarEn(x.para, xPara, y, alto, fyne.NewSize(libre, x.para.MinSize().Height))
	y += alto + tema.Espacio(2)
	r.divisor.Move(fyne.NewPos(tema.Borde, y))
	r.divisor.Resize(fyne.NewSize(max(t.Width-2*tema.Borde, 0), tema.Borde))
	y += tema.Borde + tema.Espacio(2.5)
	area := x.area.MinSize().Height
	x.area.Move(fyne.NewPos(margen, y))
	x.area.Resize(fyne.NewSize(util, area))
	y += area + tema.Espacio(3)
	alto = r.pie()
	me, md := x.enviar.MinSize(), x.descartar.MinSize()
	centrarEn(x.enviar, margen+util-me.Width, y, alto, me)
	centrarEn(x.descartar, x.enviar.Position().X-tema.Espacio(2)-md.Width, y, alto, md)
	mt := x.tecla.MinSize()
	centrarEn(x.tecla, margen, y, alto, mt)
	centrarEn(x.pista, margen+mt.Width+tema.Espacio(1.5), y, alto, x.pista.MinSize())
}

// centrarEn coloca un control en su fila, centrado en alto.
func centrarEn(o fyne.CanvasObject, x, y, alto float32, tam fyne.Size) {
	o.Move(fyne.NewPos(x, y+(alto-tam.Height)/2))
	o.Resize(tam)
}

// pintarFoco rodea la hoja entera y no el campo, que es lo que haría un cajón dentro de otro.
func (r *rapidaRenderer) pintarFoco() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	enfocada, borde := r.x.enfocada && r.x.est.abierta, "border"
	if enfocada {
		borde = "primary"
	}
	r.caja.Pintar(tema.Color("surface", v), tema.Color(borde, v))
	r.aro.Pintar(v)
	r.aro.Ver(enfocada)
}

func (r *rapidaRenderer) Refresh() {
	x := r.x
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x.pintarTextos()
	radio := tema.Forma("radius-card")
	r.sombra.CambiarRadio(radio)
	r.aro.CambiarRadio(radio)
	r.caja.CambiarRadio(radio)
	r.divisor.FillColor = tema.Color("border-subtle", v)
	for i, g := range x.glifos {
		g.Tenir("text-subtle", v)
		verlo(g.Objeto(), !x.est.abierta && (i == 1) == (x.est.modo == ResponderATodos))
	}
	verlo(x.abrir, !x.est.abierta)
	verlo(x.invita, !x.est.abierta)
	verlo(x.modos, x.est.abierta && x.hayTodos())
	conTexto := x.est.abierta && !x.estrecha()
	verlo(x.ampliar, !conTexto)
	verlo(x.ampliarConTexto, conTexto)
	for _, o := range []fyne.CanvasObject{r.divisor, x.para, x.area, x.descartar, x.enviar} {
		verlo(o, x.est.abierta)
	}
	for _, o := range []fyne.CanvasObject{x.tecla, x.pista} {
		verlo(o, x.est.abierta && !x.estrecha() && !ui.EsTactil())
	}
	r.pintarFoco()
	r.Layout(x.Size())
	for _, o := range []fyne.CanvasObject{
		r.divisor, x.abrir, x.invita, x.modos, x.para, x.ampliar, x.ampliarConTexto,
		x.area, x.tecla, x.pista, x.descartar, x.enviar,
	} {
		o.Refresh()
	}
}

// ---- El envío ----

// responderCon abre el redactor con lo escrito en la respuesta rápida delante de la cita.
func (b *Buzon) responderCon(m Mensaje, modo Respuesta, escrito string) {
	br, firma := b.respuestaA(m, modo, b.cuerpos[m.ID].Texto)
	br.Cuerpo = ConFirma(escrito+br.Cuerpo, firma, false)
	b.empezar(br)
}

// enviarRapida manda la respuesta rápida por el mismo camino que el redactor, sin abrirlo: la
// pregunta de los dominios de fuera, la ventana de deshacer, la cuenta externa. Aquí la firma va
// antes de la cita, como en la web: no hay quien la recoloque.
//
// «Copia para mí» no se pone: se promete a la vista y quitable antes de enviar, y aquí no se ve.
func (b *Buzon) enviarRapida(m Mensaje, modo Respuesta, texto string, enviando func(bool), salio func()) {
	br, firma := b.respuestaA(m, modo, b.cuerpos[m.ID].Texto)
	// Sin a quién contestar hay que escribirlo, y eso es del redactor. Con la bóveda, el envío
	// puede quedar a medio confirmar y acabar en él (alRedactor): si hay otro abierto, ya.
	var privado *privateDraftEditor
	if br.Cuenta == "" {
		privado = privateDraftFor(b.S)
	}
	if len(direccionesLaxas(br.Para)) == 0 || privado != nil && b.redaccion != nil {
		salio()
		b.responderCon(m, modo, texto)
		return
	}
	br.Cuerpo = ConFirma(texto, firma, false) + br.Cuerpo
	br.HTML = HTMLDeTexto(br.Cuerpo)
	rd := &redaccion{r: &Redactor{B: br}, privado: privado, alEnviar: enviando, alSalir: func() {
		salio()
		if b.hiloID == m.HiloID && !esExterno(m.ID) && b.compartido == nil {
			b.pedirHilo(b.hiloID) // para verla debajo de lo que contesta
		}
	}}
	b.enviar(rd, avisosVistos{asunto: true, adjunto: true, muchas: true})
}

// alRedactor abre en el redactor una respuesta rápida cuyo envío ha quedado sin confirmar o en
// duda, con su operación: reintentarla es la misma, y hasta entonces no se puede tocar. En su
// caja, otra pulsación sería otro envío, y podían llegar los dos.
func (b *Buzon) alRedactor(rd *redaccion) {
	rd.alSalir()
	b.abrirRedactor(rd.r.B)
	b.restaurarBorradorPrivado(rd.privado)
}

// descarteRapido dice que lo escrito se ha tirado, y deja recuperarlo.
func (b *Buzon) descarteRapido(deshacer func()) {
	b.avisarConAccion(ui.AvisoInfo, b.P.T.T("reader.replyDiscarded", nil), "", "compose.undo", deshacer)
}
