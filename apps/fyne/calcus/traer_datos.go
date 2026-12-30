// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"context"
	"errors"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// nuevoOrigen es el prefijo de lo elegido cuando no es un origen guardado: `new:rest`.
const nuevoOrigen = "new:"

// traerDatos es «Traer datos de fuera» (`ExternalDataModal.tsx`): elegir el origen, darle
// acceso si es nuevo, decir qué traer, probarlo de verdad y ponerlo en la hoja. Aquí está
// lo que sabe y lo que pide; lo que pinta cada paso, en traer_datos_pasos.go.
//
// ponytail: no se conecta desde aquí una aplicación de la pasarela de integraciones, que
// pide su catálogo de instancias; las que ya haya conectado la web sí se usan.
type traerDatos struct {
	controlesDatos
	svc       *api.Docs
	tr        *i18n.Translator // el catálogo común, para las piezas que lo piden
	d         *ui.Dialogo
	asistente *ui.Asistente
	cerrado   bool

	paso       int
	conexiones []consulta.Conexion
	buscando   bool
	// sinLista es por qué no se ha podido leer la lista de orígenes.
	sinLista string
	// eleccion es la conexión elegida, o nuevoOrigen y la clase de la que se va a conectar.
	eleccion string
	conexion consulta.FormConexion
	// guardando: el origen nuevo va de camino. ocupada: lo va una consulta o una credencial.
	guardando, ocupada bool

	que       consulta.FormConsulta
	guardadas []consulta.Guardada
	// guardada es la consulta cargada en el formulario; "" es una nueva.
	guardada, nombre string
	vista            *consulta.Resultado
	probando         bool
	consejo          *consejoDatos
	// renovando enseña el campo de la credencial nueva, que es secreto.
	renovando bool
	secreto   string
	// vez cambia con todo lo que deja vieja la prueba que esté en camino.
	vez int

	destino, estilo string
	insertado       bool
}

type consejoDatos struct {
	titulo, accion string
	arreglo        consulta.Arreglo
}

// botonTraer es «Obtener datos». Sin servicio —un libro del dispositivo— o en solo lectura
// no puede hacer nada.
func (lz *Lienzo) botonTraer(c *editor.Contexto) *editor.BotonCinta {
	b := editor.NuevoBotonCinta(iconos.EdBaseDatos, c.Traducir("data.getExternal"), lz.abrirTraer)
	b.Inerte = c.SoloLectura || !lz.Externos.HayConectores()
	return b
}

// abrirTraer abre el asistente sobre la celda elegida y pide los orígenes conectados.
func (lz *Lienzo) abrirTraer() {
	if lz.Libro.vetado(CmdDatosExternos) {
		lz.avisarProtegida(lz.Rejilla.sel)
		return
	}
	if x := lz.nuevoTraer(); x != nil {
		x.buscar()
	}
}

func (lz *Lienzo) nuevoTraer() *traerDatos {
	cv := fyne.CurrentApp().Driver().CanvasForObject(lz)
	if cv == nil || !lz.Externos.HayConectores() || lz.Rejilla.SoloLectura {
		return nil
	}
	tr, _ := i18n.New(i18n.Locale(region.Idioma), i18n.Common())
	c1, f1, _, _ := lz.Rejilla.Rango()
	x := &traerDatos{
		controlesDatos: controlesDatos{lz: lz, piezas: map[string]fyne.CanvasObject{}}, svc: lz.Externos, tr: tr,
		destino: textoRango(Celda{C: c1, F: f1}, Celda{C: c1, F: f1}), estilo: aspecto.EstilosTabla[0].ID,
	}
	x.asistente = ui.NuevoAsistente(tr)
	x.asistente.AlCambiar = func(n int) { x.paso = n; x.pintar() }
	x.d = ui.NuevoDialogo(lz.t("extdata.bringOutside", nil), x.asistente).Con(ui.DialogoLG, nil)
	x.d.RotuloCerrar = lz.t("ui.close", nil)
	x.d.AlCerrar = x.cerrar
	x.ponerPasos(cv.Size())
	x.d.Mostrar(cv)
	return x
}

// cerrar olvida lo tecleado, que puede llevar una credencial.
func (x *traerDatos) cerrar() {
	x.cerrado = true
	x.conexion, x.secreto, x.piezas = consulta.FormConexion{}, "", nil
	x.d.Cerrar()
}

func (x *traerDatos) pintar() {
	if cv := fyne.CurrentApp().Driver().CanvasForObject(x.lz); cv != nil && !x.cerrado {
		x.ponerPasos(cv.Size())
		x.asistente.Refresh()
		x.d.Recolocar()
	}
}

// ponerPasos deja el asistente en el paso en curso. Solo se arma el cuerpo de ese.
func (x *traerDatos) ponerPasos(ventana fyne.Size) {
	a := x.asistente
	x.ancho = ui.AnchoCuerpoTalla(ui.DialogoLG, ventana)
	a.Pasos, a.Ocupado, a.Ventana = x.pasos(), x.guardando, ventana.Width
	a.Actual, a.AlCancelar = x.paso, x.cerrar
	if x.insertado {
		a.AlCancelar = nil
	}
	x.d.NoDescartable = x.insertado
}

// fondo hace `pedir` fuera del hilo de la interfaz y, dentro, lo que devuelva. Con el
// asistente cerrado ya no hay a quién contárselo.
func (x *traerDatos) fondo(pedir func(context.Context) (volver func())) {
	x.lz.lanzar(func() {
		ctx, cancelar := context.WithTimeout(context.Background(), plazoConsulta)
		defer cancelar()
		volver := pedir(ctx)
		fyne.Do(func() {
			if !x.cerrado {
				volver()
				x.pintar()
			}
		})
	})
}

func (x *traerDatos) avisar(tono ui.TonoAviso, clave, detalle string) {
	if x.lz.AlAviso != nil {
		x.lz.AlAviso(tono, x.lz.t(clave, nil), detalle)
	}
}

// falloDeOrigen es lo que se dice cuando falla algo sobre los orígenes, no una consulta.
func (x *traerDatos) falloDeOrigen(err error) string {
	var e *api.Error
	if errors.As(err, &e) {
		return x.lz.t(consulta.MensajeDe(e.Code(), e.Status), nil)
	}
	return x.lz.t("extdata.msg.unreachable", nil)
}

// enUso es el origen guardado que se ha elegido, o nil.
func (x *traerDatos) enUso() *consulta.Conexion {
	i := slices.IndexFunc(x.conexiones, func(c consulta.Conexion) bool { return c.ID == x.eleccion })
	if i < 0 {
		return nil
	}
	return &x.conexiones[i]
}

func (x *traerDatos) nuevo() bool { return strings.HasPrefix(x.eleccion, nuevoOrigen) }

// clase es la del origen elegido, guardado o por conectar.
func (x *traerDatos) clase() string {
	if c := x.enUso(); c != nil {
		return c.Clase
	}
	return strings.TrimPrefix(x.eleccion, nuevoOrigen)
}

// ---- los orígenes ----

// buscar pide la lista de orígenes conectados.
func (x *traerDatos) buscar() {
	x.buscando, x.sinLista = true, ""
	x.pintar()
	x.fondo(func(ctx context.Context) func() {
		lista, err := x.svc.Conexiones(ctx)
		return func() {
			x.buscando = false
			if err != nil {
				x.sinLista = x.falloDeOrigen(err)
				return
			}
			x.conexiones = lista
		}
	})
}

// elegir cambia de origen y olvida la consulta del anterior.
func (x *traerDatos) elegir(eleccion string) {
	x.eleccion = eleccion
	x.conexion = consulta.FormConexion{Clase: x.clase(), Auth: consulta.AuthOAuth, ClaveEn: "header", Cifrado: consulta.ModosCifrado(x.clase())[0]}
	x.guardadas, x.consejo, x.renovando, x.secreto = nil, nil, false, ""
	x.cargar(consulta.Guardada{})
	if c := x.enUso(); c != nil {
		x.buscarConsultas(c.ID)
	}
	x.pintar()
}

// conectar guarda el origen nuevo y sigue con él: desde ahí es uno guardado más, y el paso
// de acceso desaparece —volver atrás y repetirlo dejaría dos iguales—.
func (x *traerDatos) conectar() {
	if x.guardando || !x.conexion.Completo() {
		return
	}
	x.guardando = true
	x.pintar()
	cuerpo := x.conexion.Cuerpo()
	x.fondo(func(ctx context.Context) func() {
		nueva, err := x.svc.CrearConexion(ctx, cuerpo)
		if err == nil && !nueva.Valida() {
			err = errSinOrigen
		}
		return func() { //nolint:contextcheck // lo que se pida después lleva su propio plazo
			x.guardando = false
			switch {
			case errors.Is(err, errSinOrigen):
				x.avisar(ui.AvisoPeligro, "extdata.error.saveSource", x.lz.t("extdata.error.noCreated", nil))
			case err != nil:
				x.avisar(ui.AvisoPeligro, "extdata.error.saveSource", x.falloDeOrigen(err))
			default:
				x.conexiones = append(x.conexiones, nueva)
				x.paso = 1
				x.elegir(nueva.ID)
			}
		}
	})
}

// errSinOrigen es que el servicio dice que sí y no devuelve el origen que ha creado.
var errSinOrigen = errors.New("la respuesta no trae el origen")

// borrarOrigen quita el origen elegido.
func (x *traerDatos) borrarOrigen() {
	c := x.enUso()
	if c == nil || x.ocupada {
		return
	}
	id := c.ID
	x.ocupada = true
	x.pintar()
	x.fondo(func(ctx context.Context) func() {
		err := x.svc.BorrarConexion(ctx, id)
		return func() { //nolint:contextcheck // lo que se pida después lleva su propio plazo
			x.ocupada = false
			if err != nil {
				x.avisar(ui.AvisoPeligro, "extdata.source.deleteError", x.falloDeOrigen(err))
				return
			}
			x.conexiones = slices.DeleteFunc(x.conexiones, func(c consulta.Conexion) bool { return c.ID == id })
			if x.eleccion == id {
				x.elegir("")
			}
			x.avisar(ui.AvisoExito, "extdata.source.deleted", "")
		}
	})
}

// renovar cambia la credencial del origen y vuelve a probar.
func (x *traerDatos) renovar() {
	c := x.enUso()
	if c == nil || x.ocupada || strings.TrimSpace(x.secreto) == "" {
		return
	}
	conexion, secreto := *c, x.secreto
	x.ocupada = true
	x.pintar()
	x.fondo(func(ctx context.Context) func() {
		err := x.svc.RenovarCredencial(ctx, conexion, secreto)
		return func() { //nolint:contextcheck // lo que se pida después lleva su propio plazo
			x.ocupada = false
			if err != nil {
				x.avisar(ui.AvisoPeligro, "extdata.secret.updateError", x.falloDeOrigen(err))
				return
			}
			x.renovando, x.secreto = false, ""
			if c := x.enUso(); c != nil {
				c.ConCredencial = true
			}
			x.avisar(ui.AvisoExito, "extdata.secret.updated", "")
			x.probar()
		}
	})
}

// ---- las consultas ----

// buscarConsultas pide las consultas guardadas de un origen. No poder leerlas no impide
// escribir una, así que no se dice.
func (x *traerDatos) buscarConsultas(id string) {
	x.fondo(func(ctx context.Context) func() {
		lista, err := x.svc.ConsultasDe(ctx, id)
		return func() {
			if err == nil && x.eleccion == id {
				x.guardadas = lista
				if i := slices.IndexFunc(lista, func(g consulta.Guardada) bool {
					return x.guardada == "" && x.nombre != "" && g.Nombre == strings.TrimSpace(x.nombre)
				}); i >= 0 {
					x.guardada = lista[i].ID // la que se acaba de guardar: otra vez «Guardar» la cambia
				}
			}
		}
	})
}

// cargar pone una consulta guardada en el formulario; la del cero, una nueva.
func (x *traerDatos) cargar(g consulta.Guardada) {
	x.guardada, x.nombre = g.ID, g.Nombre
	x.que = consulta.FormularioDe(g.Spec, x.clase())
	x.consejo = nil
	x.vieja()
}

// vieja olvida la vista previa: lo que se pide ya no es lo que se probó.
func (x *traerDatos) vieja() {
	x.vez++
	x.vista, x.probando = nil, false
}

// guardarConsulta guarda la consulta probada con su nombre, o cambia la cargada.
func (x *traerDatos) guardarConsulta() {
	c, nombre := x.enUso(), strings.TrimSpace(x.nombre)
	s, ok := x.que.Spec()
	if c == nil || !ok || nombre == "" || x.ocupada {
		return
	}
	id := c.ID
	g := consulta.Guardada{ID: x.guardada, Nombre: nombre, Spec: s}
	x.ocupada = true
	x.pintar()
	x.fondo(func(ctx context.Context) func() {
		err := x.svc.GuardarConsulta(ctx, id, g)
		return func() { //nolint:contextcheck // lo que se pida después lleva su propio plazo
			x.ocupada = false
			if err != nil {
				x.avisar(ui.AvisoPeligro, "extdata.query.saveError", x.falloDeOrigen(err))
				return
			}
			x.avisar(ui.AvisoExito, "extdata.query.savedOk", "")
			x.buscarConsultas(id)
		}
	})
}

// borrarConsulta quita la consulta cargada de las guardadas; la del formulario se queda.
func (x *traerDatos) borrarConsulta() {
	c, consultaID := x.enUso(), x.guardada
	if c == nil || consultaID == "" || x.ocupada {
		return
	}
	id := c.ID
	x.ocupada = true
	x.pintar()
	x.fondo(func(ctx context.Context) func() {
		err := x.svc.BorrarConsulta(ctx, id, consultaID)
		return func() {
			x.ocupada = false
			if err != nil {
				x.avisar(ui.AvisoPeligro, "extdata.query.deleteError", x.falloDeOrigen(err))
				return
			}
			x.guardadas = slices.DeleteFunc(x.guardadas, func(g consulta.Guardada) bool { return g.ID == consultaID })
			if x.guardada == consultaID {
				x.guardada = ""
			}
			x.avisar(ui.AvisoExito, "extdata.query.deletedOk", "")
		}
	})
}

// probar pide los datos y deja la vista previa, o qué hacer si no han venido.
func (x *traerDatos) probar() {
	c := x.enUso()
	if c == nil || x.probando {
		return
	}
	s, ok := x.que.Spec()
	if !ok {
		clave := "extdata.advice.incomplete.fields"
		if consulta.EsSQL(c.Clase) {
			clave = "extdata.advice.incomplete.sql"
		}
		x.consejo = &consejoDatos{x.lz.t("extdata.advice.incomplete.title", nil), x.lz.t(clave, nil), consulta.ArregloConsulta}
		x.pintar()
		return
	}
	x.vez++
	id, clase, vez := c.ID, c.Clase, x.vez
	x.probando, x.consejo = true, nil
	x.pintar()
	x.fondo(func(ctx context.Context) func() {
		datos, err := x.svc.EjecutarConsulta(ctx, id, s)
		return func() {
			if vez != x.vez {
				return // mientras tanto se ha cambiado la consulta o el origen
			}
			x.probando, x.vista = false, &datos
			if err != nil {
				titulo, accion, arreglo := x.lz.consejoExterno(err, clase)
				x.vista, x.consejo = nil, &consejoDatos{titulo, accion, arreglo}
			}
		}
	})
}

// ---- a la hoja ----

// ancla es la celda donde empezará la tabla: la primera de lo escrito.
func (x *traerDatos) ancla() (Celda, bool) {
	r, ok := formula.ParseRangeRef(x.destino)
	return Celda{C: r.C1, F: r.R1}, ok && r.C1 < MaxColumnas && r.R1 < MaxFilas
}

// insertar escribe lo probado en la hoja, con la consulta para poder actualizarlo.
func (x *traerDatos) insertar() {
	c := x.enUso()
	s, ok := x.que.Spec()
	ancla, vale := x.ancla()
	if c == nil || !ok || !vale || x.vista == nil {
		return
	}
	if x.lz.ponerExterna(x.lz.Libro.Activa(), DatosDeFuera{Ancla: ancla, Estilo: x.estilo, Conexion: c.ID, Spec: s, Datos: *x.vista}) {
		x.insertado = true
		x.paso++
		x.pintar()
	}
}
