// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La caja del punto de venta (`CajaTPV.tsx`)
//
// El lector de códigos, los billetes rápidos, el arqueo con el que se cierra la caja y las
// ventas aparcadas. Aparcar es de este dispositivo: ni crea nada en el servicio ni descuenta
// existencias, y no toca el cobro pendiente (tpv_pendiente.go).

// nombreCaja es el de la caja elegida; vacío, sin ninguna.
func (t *TPV) nombreCaja() string {
	for _, s := range t.Sesiones {
		if s.ID == t.Sesion {
			caja, _ := s.Data["caja"].(string)
			return caja
		}
	}
	return ""
}

// leerAparcadas pone las de la caja elegida. Si no se pueden leer, no se enseñan.
func (t *TPV) leerAparcadas() {
	t.aparcadas = nil
	if caja := t.nombreCaja(); t.Aparcadas != nil && caja != "" {
		t.aparcadas, _ = t.Aparcadas.Leer(caja)
	}
}

// accionesCaja son «Aparcar venta», «Ventas aparcadas (n)» y «Cerrar caja», bajo la caja
// elegida, y lo que cambió en la última venta recuperada.
func (t *TPV) accionesCaja(_ tema.Variante, ancho float32) fyne.CanvasObject {
	if t.SoloLectura || t.nombreCaja() == "" {
		return nil
	}
	var botones []fyne.CanvasObject
	boton := func(texto string, variante ui.Variante, inerte bool, al func()) {
		if al == nil {
			return
		}
		b := ui.NuevoBoton(texto, al).Con(variante, ui.TallaSM)
		b.Inerte = inerte || !t.Editable()
		botones = append(botones, container.New(altoDe(TactilTPV), b))
	}
	if t.Aparcadas != nil {
		boton(t.t("park.action"), ui.Secundario, len(t.Lineas) == 0, t.AlAparcar)
		boton(t.t("park.title")+" ("+strconv.Itoa(len(t.aparcadas))+")", ui.Secundario, false, t.AlVerAparcadas)
	}
	boton(t.t("pos.closeRegister"), ui.Fantasma, false, t.AlCerrarCaja)
	hijos := []fyne.CanvasObject{flujo(ancho, botones...)}
	for _, a := range t.avisosAparcada {
		hijos = append(hijos, avisoEn(t.textoAviso(a), ui.AyudaAviso, ancho))
	}
	return columna(HuecoDos, hijos...)
}

// altoDe da ese alto a su hijo, con el ancho que pida.
type altoDe float32

func (a altoDe) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(objs[0].MinSize().Width, float32(a))
}

func (altoDe) Layout(objs []fyne.CanvasObject, t fyne.Size) { objs[0].Resize(t) }

// textoAviso cuenta lo que cambió desde que se aparcó.
func (t *TPV) textoAviso(a AvisoAparcada) string {
	switch a.Que {
	case "quitado":
		return t.t("park.removed", i18n.Vars{"name": a.Nombre})
	case "precio":
		return t.t("park.priceChanged", i18n.Vars{"name": a.Nombre, "before": t.dinero(a.Antes), "after": t.dinero(a.Ahora)})
	}
	return t.t("park.lowStock", i18n.Vars{"name": a.Nombre, "stock": a.Hay, "n": a.Pide})
}

// billetes son «Exacto» y los billetes con los que se paga más que el total, para no teclear
// lo de siempre; nil, sin nada que cobrar.
func (t *TPV) billetes(total int64, ancho float32) (fyne.CanvasObject, float32) {
	if total <= 0 {
		return nil, 0
	}
	var ps []pieza
	for i, importe := range append([]int64{total}, BilletesPara(total)...) {
		rotulo := t.dinero(importe)
		if i == 0 {
			rotulo = t.t("pos.exact")
		}
		b := ui.NuevoBoton(rotulo, func() { t.PonerRecibido(importe) }).Con(ui.Secundario, ui.TallaSM)
		b.Inerte = !t.Editable()
		ps = append(ps, piezaDe(b, fyne.NewSize(b.MinSize().Width, TactilTPV)))
	}
	an, al := medidasDe(ps)
	pos, ocupa := Envolver(an, al, HuecoDos, HuecoDos, ancho)
	l := &lienzo{}
	l.piezas(ps, pos, 0, 0)
	return l.objeto(ocupa.Height)
}

// PonerRecibido escribe un importe en «Recibido».
func (t *TPV) PonerRecibido(c int64) {
	if !t.Editable() {
		return
	}
	t.Recibido, t.operacion = DeCentimos(c), ""
	t.recibido.PonerTexto(t.Recibido)
	t.cambio()
}

// ponerBusqueda cambia lo escrito en el buscador sin volver a pedir el catálogo.
func (t *TPV) ponerBusqueda(q string) {
	t.Busqueda = q
	t.buscador.PonerTexto(q)
}

// --- El lector -------------------------------------------------------------------

// leerCodigoTPV mete en la cesta el producto de un código exacto. Uno que no existe, que
// tienen dos productos o que aún no se puede vender se dice y no mete nada.
//
// El campo se vacía ya y no al contestar el servicio: un lector no espera entre dos códigos,
// y el segundo se pegaba al primero.
func (p *Pantalla) leerCodigoTPV(codigo string) {
	t := p.tpv
	if codigo == "" || p.svc == nil {
		return
	}
	if t.Venta != nil {
		t.Fallo = t.t("pos.startNewFirst")
		p.Repintar()
		return
	}
	if t.SoloLectura || !t.Editable() {
		return
	}
	p.pararEspera()
	t.ponerBusqueda("")
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		pag, err := p.svc.ListarCon(ctx, "producto", api.ERPFiltro{Campo: "codigo", Valor: codigo, Estado: "activa", Limite: 2})
		enHilo(func() {
			// Mientras llegaba se pudo empezar a cobrar: la cesta de un cobro no se toca.
			if !t.Editable() || t.Venta != nil {
				return
			}
			switch {
			case err != nil:
				t.Fallo = MensajeDeError(err, p.tr)
			case len(pag.Registros) == 0:
				t.Fallo = t.t("pos.codeUnknown", i18n.Vars{"code": codigo})
			case len(pag.Registros) > 1:
				t.Fallo = t.t("pos.codeRepeated", i18n.Vars{"code": codigo})
			case !ListoTPV(pag.Registros[0]):
				t.Fallo = NombreDe(pag.Registros[0]) + ": " + t.t("pos.configure")
			default:
				t.Fallo = ""
				t.Modificar(pag.Registros[0], 1)
			}
			if t.Fallo != "" && t.Busqueda == "" {
				t.ponerBusqueda(codigo) // para corregirlo, si no se ha leído ya otro
			}
			p.Repintar()
			if t.pedida != t.Busqueda {
				p.pedirTPV()
			}
		})
	})
}

// --- El arqueo -------------------------------------------------------------------

// arqueoTPV es el diálogo con el que se cierra la caja: se cuenta el efectivo, se ve el
// descuadre y se pregunta antes de cerrar.
type arqueoTPV struct {
	p      *Pantalla
	d      *dialogoVivo
	sesion Registro
	// caja es lo que lleva AHORA: la lista de cajas se leyó al entrar en el TPV.
	caja           *Registro
	fondo, contado *ui.Entrada
	tocado         bool
	cerrando       bool
	fallo          string
}

func (p *Pantalla) cerrarCajaTPV() {
	t := p.tpv
	i := slices.IndexFunc(t.Sesiones, func(r Registro) bool { return r.ID == t.Sesion })
	if p.svc == nil || p.lienzo == nil || i < 0 || !t.Editable() || t.SoloLectura {
		return
	}
	a := &arqueoTPV{p: p, sesion: t.Sesiones[i], fondo: ui.NuevaEntrada("0"), contado: ui.NuevaEntrada("")}
	a.d = p.nuevoDialogoVivo(p.t("pos.closeRegister"), ui.DialogoSM)
	for _, e := range []*ui.Entrada{a.fondo, a.contado} {
		e.AlCambiar(func(string) { a.d.pintar() })
		e.AlTeclear = alIntro(a.preguntar)
	}
	a.fondo.Rotulo, a.contado.Rotulo = p.t("pos.openingFloat"), p.t("pos.countedCash")
	a.d.Cuerpo, a.d.Pie = a.cuerpo, a.pie
	a.d.Foco = a.fondo
	a.d.abrir()
	a.leer()
}

func (a *arqueoTPV) leer() {
	p := a.p
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		r, err := p.svc.Obtener(ctx, api.ERPModeloSesionTPV, a.sesion.ID)
		enHilo(func() {
			if err != nil {
				a.fallo = MensajeDeError(err, p.tr)
			} else {
				a.caja = &r
			}
			a.d.pintar()
		})
	})
}

// cifras son lo que había al abrir y lo contado, en céntimos; ok, si los dos son importes.
// Sin fondo escrito, no había nada.
func (a *arqueoTPV) cifras() (fondo, contado int64, okFondo, okContado bool) {
	okFondo = true
	if strings.TrimSpace(a.fondo.Texto()) != "" {
		fondo, okFondo = ACentimos(a.fondo.Texto())
	}
	contado, okContado = ACentimos(a.contado.Texto())
	return fondo, contado, okFondo && fondo >= 0, okContado && contado >= 0
}

func (a *arqueoTPV) efectivo() int64 {
	if a.caja == nil {
		return 0
	}
	n, _ := numero(a.caja.Data["efectivo"])
	return int64(n) // viene en céntimos enteros
}

// rotulo es «Cuadra», «Sobran 1,00 €» o «Faltan 1,00 €»: el signo solo no lo entiende todo
// el mundo.
func (a *arqueoTPV) rotulo(d int64) string {
	switch {
	case d == 0:
		return a.p.t("balance.squares")
	case d > 0:
		return a.p.t("pos.cashOver", i18n.Vars{"amount": a.p.tpv.dinero(d)})
	}
	return a.p.t("pos.cashShort", i18n.Vars{"amount": a.p.tpv.dinero(-d)})
}

func (a *arqueoTPV) cuerpo(v tema.Variante, ancho float32) fyne.CanvasObject {
	p := a.p
	fondo, contado, okFondo, okContado := a.cifras()
	campo := func(clave string, obligatorio bool, e *ui.Entrada, ok bool) fyne.CanvasObject {
		fallo := ""
		if a.tocado && !ok {
			fallo = p.t("pos.amountInvalid")
		}
		e.Invalida = fallo != ""
		e.Inerte(a.cerrando)
		return ui.GrupoCampo(p.t(clave), obligatorio, e, "", fallo)
	}
	caja, _ := a.sesion.Data["caja"].(string)
	hijos := []fyne.CanvasObject{
		parrafoEn(caja+" · "+a.sesion.Ref, tema.TextoSM, ui.Normal, "text-muted", v, ancho),
		campo("pos.openingFloat", false, a.fondo, okFondo),
		campo("pos.countedCash", true, a.contado, okContado),
	}
	switch {
	case a.caja != nil:
		linea := func(clave, valor, tinta string, peso ui.Peso) fyne.CanvasObject {
			return extremos(ancho, func(libre float32) fyne.CanvasObject {
				rotulo := "text-muted"
				if peso != ui.Normal {
					rotulo = "text"
				}
				return parrafoEn(p.t(clave), tema.TextoSM, peso, rotulo, v, libre)
			}, ui.NuevoRotulo(valor, tema.TextoSM, peso, tinta))
		}
		resultado, tinta := SinValor, "text"
		if okFondo && okContado {
			d := DescuadreDe(contado, fondo, a.efectivo())
			resultado = a.rotulo(d)
			if d != 0 {
				tinta = "danger-text"
			}
		}
		hijos = append(hijos, fileteEn(v), columna(HuecoUno,
			linea("pos.cashSales", p.tpv.dinero(a.efectivo()), "text", ui.Normal),
			linea("pos.expectedCash", p.tpv.dinero(a.efectivo()+fondo), "text", ui.Normal),
			linea("pos.cashDifference", resultado, tinta, ui.SemiNegrita)))
	case a.fallo == "":
		b := ui.NuevosBloquesEsqueleto()
		hijos = append(hijos, b.Con(b.BloqueFraccion(1, 4*tema.Rem)))
	}
	if a.fallo != "" {
		hijos = append(hijos, avisoEn(a.fallo, ui.AyudaPeligro, ancho))
	}
	return columna(tema.Espacio(3), hijos...)
}

func (a *arqueoTPV) pie() []fyne.CanvasObject {
	cerrar := ui.NuevoBoton(a.p.t("ui.cancel"), a.d.Cerrar).Con(ui.Fantasma, ui.TallaMD)
	si := ui.NuevoBoton(a.p.t("pos.closeRegister"), a.preguntar).Con(ui.Primario, ui.TallaMD)
	cerrar.Inerte, si.Cargando, si.Inerte = a.cerrando, a.cerrando, a.caja == nil
	return []fyne.CanvasObject{cerrar, si}
}

func (a *arqueoTPV) preguntar() {
	a.tocado = true
	fondo, contado, okFondo, okContado := a.cifras()
	if a.caja == nil || a.cerrando || !okFondo || !okContado {
		a.d.pintar()
		return
	}
	efectivo := a.efectivo()
	resultado := a.rotulo(DescuadreDe(contado, fondo, efectivo))
	p, t := a.p, a.p.tpv
	p.confirmar(p.t("pos.closeRegister"), p.t("pos.closeConfirm", i18n.Vars{"result": resultado}), p.t("pos.closeRegister"), true, func() {
		a.cerrar(resultado, api.ERPCierreTPV{
			Sesion: a.sesion.ID, Efectivo: efectivo, Contado: contado,
			Nota: p.t("pos.closeNote", i18n.Vars{
				"counted": t.dinero(contado), "float": t.dinero(fondo), "cash": t.dinero(efectivo), "result": resultado,
			}),
		})
	})
}

// cerrar manda el arqueo. El servicio cierra y lo apunta, las dos cosas o ninguna, y solo si
// la caja sigue abierta y con el efectivo que se enseñó.
func (a *arqueoTPV) cerrar(resultado string, c api.ERPCierreTPV) {
	if a.cerrando {
		return
	}
	a.cerrando, a.fallo = true, ""
	a.d.NoDescartable = true
	a.d.pintar()
	p := a.p
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		_, err := p.svc.CerrarTPV(ctx, c)
		enHilo(func() {
			a.cerrando = false
			a.d.NoDescartable = false
			e, _ := errors.AsType[*api.Error](err)
			switch {
			case err == nil:
				a.d.Cerrar()
				p.avisar(ui.AvisoExito, p.t("pos.registerClosed", i18n.Vars{"result": resultado}))
				p.cajaCerradaTPV(c.Sesion)
				return
			case e != nil && e.Code() == "caja_cerrada":
				// La cerró otra persona mientras tanto: ya no hay nada que cerrar.
				a.d.Cerrar()
				p.avisar(ui.AvisoInfo, MensajeDeError(err, p.tr))
				p.cajaCerradaTPV(c.Sesion)
				return
			case e != nil && e.Code() == "caja_cambiada":
				// Entró otra venta: se vuelve a leer lo cobrado y se conserva lo escrito.
				a.caja = nil
				a.fallo = MensajeDeError(err, p.tr)
				a.leer()
			default:
				a.fallo = MensajeDeError(err, p.tr)
			}
			a.d.pintar()
		})
	})
}

// cajaCerradaTPV quita la caja del punto de venta y vuelve a pedir las que hay.
func (p *Pantalla) cajaCerradaTPV(id string) {
	t := p.tpv
	t.Sesiones = slices.DeleteFunc(slices.Clone(t.Sesiones), func(r Registro) bool { return r.ID == id })
	if t.Sesion == id {
		t.Sesion, t.operacion = "", ""
		t.aparcadas = nil
	}
	p.revision++
	p.olvidar(api.ERPModeloSesionTPV)
	p.cargarTPV()
}

// --- Las ventas aparcadas ---------------------------------------------------------

// aparcarTPV deja la cesta a un lado, en este dispositivo.
func (p *Pantalla) aparcarTPV() {
	t := p.tpv
	caja := t.nombreCaja()
	if !t.Editable() || len(t.Lineas) == 0 || caja == "" || t.Aparcadas == nil {
		return
	}
	v := VentaAparcada{
		ID: uuid.NewString(), Cuando: time.Now().UTC().Format(time.RFC3339), Cliente: t.Cliente, NombreCliente: t.NombreCliente,
	}
	for _, l := range t.Lineas {
		precio, _ := PrecioTPV(l.Producto)
		v.Lineas = append(v.Lineas, LineaAparcada{Producto: l.Producto.ID, Nombre: NombreDe(l.Producto), Cantidad: l.Cantidad, Precio: precio})
	}
	quedan, err := t.Aparcadas.Aparcar(caja, v)
	switch {
	case err != nil:
		t.Fallo = MensajeDeError(err, p.tr)
	case !slices.ContainsFunc(quedan, func(o VentaAparcada) bool { return o.ID == v.ID }):
		t.aparcadas, t.Fallo = quedan, t.t("park.full")
	default:
		t.aparcadas, t.Fallo = quedan, ""
		t.vaciarCesta()
		p.avisar(ui.AvisoExito, t.t("park.parked"))
	}
	p.Repintar()
}

// verAparcadasTPV enseña las de esta caja: recuperar una o descartarla.
func (p *Pantalla) verAparcadasTPV() {
	t := p.tpv
	caja := t.nombreCaja()
	if p.lienzo == nil || caja == "" || t.Aparcadas == nil {
		return
	}
	t.leerAparcadas() // otra ventana puede haber aparcado o recuperado
	d := p.nuevoDialogoVivo(t.t("park.title"), ui.DialogoMD)
	fallo, recuperando := "", ""
	d.Cuerpo = func(v tema.Variante, ancho float32) fyne.CanvasObject {
		bloqueada := len(t.Lineas) > 0 || t.Venta != nil
		hijos := []fyne.CanvasObject{parrafoEn(t.t("park.hint"), tema.TextoSM, ui.Normal, "text-muted", v, ancho)}
		if bloqueada && len(t.aparcadas) > 0 {
			hijos = append(hijos, avisoEn(t.t("park.currentFirst"), ui.AyudaAviso, ancho))
		}
		if fallo != "" {
			hijos = append(hijos, avisoEn(fallo, ui.AyudaPeligro, ancho))
		}
		if len(t.aparcadas) == 0 {
			x := ui.NuevoVacio(t.t("park.empty"), "")
			x.Compacto = true
			return columna(tema.Espacio(3), append(hijos, x)...)
		}
		filas := make([]fyne.CanvasObject, len(t.aparcadas))
		for i, a := range t.aparcadas {
			abrir := ui.NuevoBoton(t.t("action.open"), func() {
				if recuperando != "" {
					return
				}
				recuperando, fallo = a.ID, ""
				d.pintar()
				p.recuperarTPV(caja, a, func(motivo string) {
					recuperando, fallo = "", motivo
					if motivo == "" {
						d.Cerrar()
						return
					}
					d.pintar()
				})
			}).Con(ui.Secundario, ui.TallaSM)
			abrir.Inerte, abrir.Cargando = bloqueada || recuperando != "", recuperando == a.ID
			descartar := ui.NuevoBoton(t.t("form.discard"), func() {
				p.confirmar(t.t("form.discard"), t.t("park.discardConfirm"), t.t("form.discard"), true, func() {
					_, quedan, err := t.Aparcadas.Sacar(caja, a.ID)
					if err != nil {
						fallo = MensajeDeError(err, p.tr)
					} else {
						t.aparcadas = quedan
					}
					d.pintar()
					p.Repintar()
				})
			}).Con(ui.Fantasma, ui.TallaSM)
			descartar.Inerte = recuperando != ""
			filas[i] = container.New(ui.Margen{Arr: HuecoDos, Abj: HuecoDos}, p.filaAparcada(v, a, ancho, abrir, descartar))
		}
		return columna(tema.Espacio(3), append(hijos, listaConFiletes(v, filas...))...)
	}
	d.abrir()
}

func (p *Pantalla) filaAparcada(v tema.Variante, a VentaAparcada, ancho float32, botones ...fyne.CanvasObject) fyne.CanvasObject {
	t := p.tpv
	nombres := make([]string, len(a.Lineas))
	for i, l := range a.Lineas {
		nombres[i] = l.Nombre
	}
	cuando := a.Cuando
	if f, err := time.Parse(time.RFC3339, a.Cuando); err == nil {
		f = f.In(time.Local)
		cuando = i18n.FormatDate(t.loc, f) + " " + i18n.FormatTime(t.loc, f)
	}
	detalle := strings.Join([]string{cuando, t.t("park.items", i18n.Vars{"count": a.Unidades()}), t.dinero(a.Total())}, " · ")
	texto := func(w float32) fyne.CanvasObject {
		return columna(0, parrafoEn(cmp.Or(a.NombreCliente, strings.Join(nombres, ", ")), tema.TextoSM, ui.Medio, "text", v, w),
			parrafoEn(detalle, tema.TextoXS, ui.Normal, "text-muted", v, w))
	}
	if ancho < 24*tema.Rem { // `basis-48` y `flex-wrap`: en el teléfono los botones bajan
		return columna(HuecoDos, texto(ancho), flujo(ancho, botones...))
	}
	return extremos(ancho, texto, botones...)
}

// recuperarTPV trae una venta aparcada a la cesta con el precio y las existencias de AHORA, y
// dice lo que cambió. Primero se mira todo y solo entonces se saca de la lista: si el
// servicio no contesta, sigue aparcada. `listo` recibe el motivo si no se pudo.
func (p *Pantalla) recuperarTPV(caja string, a VentaAparcada, listo func(motivo string)) {
	t := p.tpv
	if p.svc == nil || !t.Editable() || len(t.Lineas) > 0 || t.Venta != nil {
		listo(t.t("park.currentFirst"))
		return
	}
	_, verExistencias := p.modeloVisible("existencia")
	t.Ocupado = true
	p.Repintar()
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		productos, existencias := map[string]Registro{}, map[string]string{}
		var fallo error
		for _, l := range a.Lineas {
			r, err := p.svc.Obtener(ctx, "producto", l.Producto)
			if e, es := errors.AsType[*api.Error](err); es && e.Status == http.StatusNotFound {
				continue // ya no existe
			}
			if err != nil {
				fallo = err
				break
			}
			productos[l.Producto] = r
			if !verExistencias {
				continue
			}
			hay, err := TraerTodas(ctx, p.svc, "existencia", api.ERPFiltro{Campo: "producto", Valor: l.Producto})
			if err != nil {
				fallo = err
				break
			}
			if len(hay.Registros) > 0 {
				cantidades := make([]string, len(hay.Registros))
				for i, x := range hay.Registros {
					cantidades[i] = texto(x.Data["existencias"])
				}
				existencias[l.Producto] = SumarCantidades(cantidades)
			}
		}
		enHilo(func() {
			t.Ocupado = false
			if fallo != nil {
				listo(MensajeDeError(fallo, p.tr))
				p.Repintar()
				return
			}
			lineas, avisos := RevisarAparcada(a, productos, existencias)
			estaba, quedan, err := t.Aparcadas.Sacar(caja, a.ID)
			switch {
			case err != nil:
				listo(MensajeDeError(err, p.tr))
			case !estaba:
				t.aparcadas = quedan
				listo(t.t("park.gone"))
			default:
				t.vaciarCesta()
				t.aparcadas, t.Lineas, t.avisosAparcada, t.Fallo = quedan, lineas, avisos, ""
				t.PonerCliente(a.Cliente, a.NombreCliente)
				p.avisar(ui.AvisoExito, t.t("park.recovered"))
				listo("")
			}
			p.Repintar()
		})
	})
}
