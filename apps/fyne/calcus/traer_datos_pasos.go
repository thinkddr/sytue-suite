// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// Lo que pinta cada paso de «Traer datos de fuera».

// filasDeVista son las que se enseñan de lo que ha contestado el origen.
const filasDeVista = 50

var (
	reDireccion = expresion.Perezosa(`(?i)^https?://.+`)
	reLectura   = expresion.Perezosa(`(?i)^\s*(select|with)\b`)

	iconoOrigen = map[string]iconos.Icono{
		consulta.OrigenBases: iconos.BaseDeDatos, consulta.OrigenPostgres: iconos.BaseDeDatos,
		consulta.OrigenMySQL: iconos.BaseDeDatos, consulta.OrigenSQLServer: iconos.BaseDeDatos,
		consulta.OrigenREST: iconos.Globo, consulta.OrigenPasarela: iconos.Nube,
	}
	// origenesNuevos son los que se pueden conectar desde aquí.
	origenesNuevos = []struct{ clase, desc, nota string }{
		{consulta.OrigenBases, "extdata.source.bases.desc", "extdata.source.bases.note"},
		{consulta.OrigenREST, "extdata.source.api.desc", "extdata.source.api.note"},
		{consulta.OrigenPostgres, "extdata.source.pg.desc", "extdata.source.pg.note"},
		{consulta.OrigenMySQL, "extdata.source.pg.desc", "extdata.source.pg.note"},
		{consulta.OrigenSQLServer, "extdata.source.pg.desc", "extdata.source.pg.note"},
	}
	// credenciales son las formas de acreditarse ante una API: su rótulo (el de OAuth2 es el
	// nombre del estándar), su explicación, y cómo se llama su secreto y dónde está.
	credenciales = []credencial{
		{consulta.AuthOAuth, "", "extdata.auth.oauth2.hint", "", "extdata.secret.hint.oauth2"},
		{consulta.AuthClave, "extdata.auth.apiKey", "extdata.auth.apiKey.hint", "extdata.secret.apiKey", "extdata.secret.hint.apiKey"},
		{consulta.AuthToken, "extdata.auth.bearer", "extdata.auth.bearer.hint", "extdata.secret.token", "extdata.secret.hint.bearer"},
		{consulta.AuthBasica, "extdata.auth.basic", "extdata.auth.basic.hint", "extdata.secret.password", "extdata.secret.hint.basic"},
		{consulta.AuthNinguna, "extdata.auth.none", "extdata.auth.none.hint", "", ""},
	}
)

type credencial struct{ auth, clave, ayuda, secreto, donde string }

// claseDeTextos es la clase cuyos rótulos valen para ese origen: las bases de datos los
// comparten.
func claseDeTextos(clase string) string {
	if consulta.EsSQL(clase) {
		return consulta.OrigenPostgres
	}
	return clase
}

// pasos son los del asistente: el de acceso solo sale si el origen se está conectando ahora.
func (x *traerDatos) pasos() []ui.PasoAsistente {
	conVista := func() bool { return x.vista != nil }
	acceso := "extdata.access.description.credentials"
	if x.clase() == consulta.OrigenBases {
		acceso = "extdata.access.description.bases"
	}
	pasos := []ui.PasoAsistente{{
		Titulo: x.t("extdata.step.source"), Encabezado: x.t("extdata.source.heading"), Descripcion: x.t("extdata.source.intro"),
		PuedeSeguir: func() bool { return x.nuevo() || x.enUso() != nil },
	}}
	cuerpos := []func() fyne.CanvasObject{x.cuerpoOrigen}
	if x.nuevo() {
		pasos = append(pasos, ui.PasoAsistente{
			Titulo: x.t("extdata.step.access"), Encabezado: x.t("extdata.access.heading." + claseDeTextos(x.clase())), Descripcion: x.t(acceso),
			RotuloSiguiente: x.t("extdata.access.next"), PuedeSeguir: x.conexionLista, AlSiguiente: x.conectar,
		})
		cuerpos = append(cuerpos, x.cuerpoAcceso)
	}
	pasos = append(pasos,
		ui.PasoAsistente{
			Titulo: x.t("extdata.step.data"), Encabezado: x.t("extdata.query.heading"), Descripcion: x.t("extdata.query.description"),
			PuedeSeguir: conVista,
		},
		ui.PasoAsistente{
			Titulo: x.t("extdata.step.review"), Encabezado: x.t("extdata.review.heading"), Descripcion: x.t("extdata.review.description"),
			RotuloSiguiente: x.t("extdata.review.next"), AlSiguiente: x.insertar,
			PuedeSeguir: func() bool { _, ok := x.ancla(); return ok && conVista() },
		},
		ui.PasoAsistente{Titulo: x.t("extdata.step.done"), Encabezado: x.t("extdata.done.heading"), Terminal: true})
	cuerpos = append(cuerpos, x.cuerpoConsulta, x.cuerpoResumen, x.cuerpoListo)
	pasos[x.paso].Cuerpo = cuerpos[x.paso]()
	return pasos
}

func (x *traerDatos) conexionLista() bool { return x.conexion.Completo() }

func (x *traerDatos) secretoEn(id, rotulo string, valor func() *string) *ui.Entrada {
	e := x.campo(id, rotulo, "", valor, x.pintar)
	e.Contrasena(true)
	return e
}

func (x *traerDatos) tarjeta(id, titulo, desc, nota string, icono iconos.Icono) fyne.CanvasObject {
	c := piezaDe(&x.controlesDatos, "origen "+id, func() *ui.TarjetaEleccion { return ui.NuevaTarjetaEleccion("", "", nil) })
	c.Titulo, c.Descripcion, c.Nota, c.Icono, c.Ancho = titulo, desc, nota, icono, x.ancho
	c.Elegida, c.AlElegir = x.eleccion == id, func() { x.elegir(id) }
	return c
}

// ---- origen ----

// descripcionDe es `describeConnection`: a dónde va una conexión, para reconocerla.
func (x *traerDatos) descripcionDe(c consulta.Conexion) string {
	switch c.Clase {
	case consulta.OrigenPasarela:
		return x.t("extdata.conn.gatewayGeneric")
	case consulta.OrigenBases:
		return x.t("extdata.source.bases.desc")
	}
	if d := c.Direccion(); d != "" {
		return d
	}
	return x.t("extdata.conn.restGeneric")
}

func (x *traerDatos) cuerpoOrigen() fyne.CanvasObject {
	hueco := tema.Espacio(2)
	leyenda := func(clave string) fyne.CanvasObject {
		return ui.NuevoRotulo(x.t(clave), tema.TextoSM, ui.SemiNegrita, "text")
	}
	// Los orígenes solo se consultan: la hoja no escribe en ellos.
	filas := []fyne.CanvasObject{x.pista(ui.AyudaExito, x.t("dataflow.in.title"))}
	if x.sinLista != "" {
		filas = append(filas, columnaDe(hueco,
			x.ayuda(ui.AyudaPeligro, x.t("extdata.sourcesError"), x.sinLista),
			container.New(ui.Fila{}, x.boton("reintentar", x.t("editor.error.retry"), ui.Secundario, ui.TallaSM, x.buscar))))
	}
	if x.buscando {
		filas = append(filas, container.New(ui.Fila{Hueco: hueco}, ui.NuevaRueda(14, "text-muted", varianteActual()),
			ui.NuevoRotulo(x.t("extdata.source.searching"), tema.TextoSM, ui.Normal, "text-muted")))
	}
	if len(x.conexiones) > 0 {
		grupo := append(make([]fyne.CanvasObject, 0, 1+len(x.conexiones)), leyenda("extdata.source.existing"))
		for _, c := range x.conexiones {
			nota := "extdata.source.foot.noCred"
			if c.Clase == consulta.OrigenPasarela {
				nota = "extdata.source.foot.gateway"
			} else if c.ConCredencial {
				nota = "extdata.source.foot.hasCred"
			}
			grupo = append(grupo, x.tarjeta(c.ID, c.Nombre, x.descripcionDe(c), x.t(nota), iconoOrigen[c.Clase]))
		}
		filas = append(filas, columnaDe(hueco, grupo...))
	}
	grupo := append(make([]fyne.CanvasObject, 0, 1+len(origenesNuevos)), leyenda("extdata.connectNew"))
	for _, o := range origenesNuevos {
		grupo = append(grupo, x.tarjeta(nuevoOrigen+o.clase, x.lz.nombreOrigen(o.clase), x.t(o.desc), x.t(o.nota), iconoOrigen[o.clase]))
	}
	filas = append(filas, columnaDe(hueco, grupo...))
	if c := x.enUso(); c != nil && c.Editable() {
		b := x.boton("quitar", x.t("extdata.source.delete", i18n.Vars{"name": c.Nombre}), ui.Fantasma, ui.TallaSM, x.borrarOrigen).ConIcono(iconos.Papelera, 16)
		b.Inerte = x.ocupada
		filas = append(filas, columnaDe(hueco, container.New(ui.Fila{}, b), x.meta(x.t("extdata.source.deleteWarning"))))
	}
	return columnaDe(tema.Espacio(4), filas...)
}

// ---- acceso ----

// campoAcceso es un campo de la conexión nueva, con su rótulo.
func (x *traerDatos) campoAcceso(clave, marca string, valor *string, obligatorio bool, ayuda string) fyne.CanvasObject {
	return x.campoConError(clave, marca, valor, obligatorio, ayuda, "")
}

func (x *traerDatos) campoConError(clave, marca string, valor *string, obligatorio bool, ayuda, err string) fyne.CanvasObject {
	e := x.campo("acceso "+clave, x.t(clave), marca, func() *string { return valor }, x.pintar)
	return x.grupoCampo(e, obligatorio, ayuda, err)
}

func (x *traerDatos) grupoCampo(e *ui.Entrada, obligatorio bool, ayuda, err string) fyne.CanvasObject {
	if ayuda != "" {
		ayuda = x.t(ayuda)
	}
	e.Invalida = err != ""
	return grupoDe(e.Rotulo, obligatorio, e, ayuda, err, x.ancho)
}

// direccionMala es lo que se dice de una dirección que no lo parece, antes de mandarla.
func (x *traerDatos) direccionMala(s, clave string) string {
	if s = strings.TrimSpace(s); s == "" || reDireccion.MatchString(s) {
		return ""
	}
	return x.t(clave)
}

func (x *traerDatos) cuerpoAcceso() fyne.CanvasObject {
	f := &x.conexion
	secreto := func(rotulo, ayuda string) fyne.CanvasObject {
		return x.grupoCampo(x.secretoEn("acceso secreto", rotulo, func() *string { return &x.conexion.Secreto }), true, ayuda, "")
	}
	const nombre = "extdata.field.name"
	if f.Clase == consulta.OrigenBases {
		return columnaDe(tema.Espacio(5), x.campoAcceso(nombre, x.t("extdata.bases"), &f.Nombre, true, ""),
			secreto(x.t("extdata.bases.token"), "extdata.bases.tokenHint"))
	}
	filas := []fyne.CanvasObject{x.campoAcceso(nombre, x.t("extdata.field.name.placeholder."+claseDeTextos(f.Clase)), &f.Nombre, true, "extdata.field.name.hint")}
	rotulo, donde := x.t("extdata.secret.password"), "extdata.secret.hint.postgres"
	if consulta.EsSQL(f.Clase) {
		filas = append(filas, x.camposDePostgres()...)
	} else {
		cual := max(slices.IndexFunc(credenciales, func(c credencial) bool { return c.auth == f.Auth }), 0)
		filas = append(filas, x.camposDeAPI(cual)...)
		rotulo, donde = "Client secret", credenciales[cual].donde
		if s := credenciales[cual].secreto; s != "" {
			rotulo = x.t(s)
		}
	}
	if f.PideSecreto() {
		filas = append(filas, columnaDe(tema.Espacio(1), secreto(rotulo, donde), x.pista(ui.AyudaInfo, x.t("extdata.secret.stored"))))
	}
	return columnaDe(tema.Espacio(5), filas...)
}

func (x *traerDatos) camposDePostgres() []fyne.CanvasObject {
	f := &x.conexion
	modos := consulta.ModosCifrado(f.Clase)
	cifrado := x.selector("acceso cifrado", x.t("extdata.field.sslmode"), modos, max(slices.Index(modos, f.Cifrado), 0),
		func(i int) { x.conexion.Cifrado = modos[i]; x.pintar() })
	return []fyne.CanvasObject{
		enFila([]float32{0, tema.Espacio(28)},
			x.campoAcceso("extdata.field.host", x.t("extdata.field.host.placeholder"), &f.Servidor, true, "extdata.field.host.hint"),
			x.campoAcceso("extdata.field.port", consulta.PuertoDe(f.Clase), &f.Puerto, false, "")),
		enFila([]float32{0, 0},
			x.campoAcceso("extdata.field.database", "", &f.Base, true, ""),
			x.campoAcceso("extdata.field.username", "", &f.Usuario, true, "extdata.field.user.hint")),
		ui.GrupoCampo(cifrado.Rotulo, false, cifrado, x.t("extdata.field.sslmode.hint"), ""),
	}
}

// camposDeAPI son la dirección, cómo se acredita y lo que esa forma pide además del secreto.
func (x *traerDatos) camposDeAPI(cual int) []fyne.CanvasObject {
	f := &x.conexion
	opciones := make([]string, len(credenciales))
	for i, c := range credenciales {
		opciones[i] = "OAuth2 (client credentials)"
		if c.clave != "" {
			opciones[i] = x.t(c.clave)
		}
	}
	como := x.selector("acceso auth", x.t("extdata.field.auth"), opciones, cual, func(i int) { x.conexion.Auth = credenciales[i].auth; x.pintar() })
	out := []fyne.CanvasObject{
		x.campoConError("extdata.field.baseUrl", x.t("extdata.field.baseUrl.placeholder"), &f.URL, true, "extdata.field.baseUrl.hint", x.direccionMala(f.URL, "extdata.field.baseUrl.hint.invalid")),
		ui.GrupoCampo(como.Rotulo, false, como, x.t(credenciales[cual].ayuda), ""),
	}
	switch f.Auth {
	case consulta.AuthBasica:
		out = append(out, x.campoAcceso("extdata.field.username", "", &f.Usuario, false, ""))
	case consulta.AuthClave:
		sitios := []string{"header", "query"}
		donde, clave, marca := 0, "extdata.field.apiKeyName.header", "X-API-Key"
		if f.ClaveEn == sitios[1] {
			donde, clave, marca = 1, "extdata.field.apiKeyName.query", "api_key"
		}
		en := x.selector("acceso clave en", x.t("extdata.field.apiKeyIn"), []string{x.t("extdata.apiKeyIn.header"), x.t("extdata.apiKeyIn.query")}, donde,
			func(i int) { x.conexion.ClaveEn = sitios[i]; x.pintar() })
		out = append(out, enFila([]float32{tema.Espacio(44), 0}, ui.GrupoCampo(en.Rotulo, false, en, "", ""),
			x.campoAcceso(clave, marca, &f.ClaveNombre, true, "extdata.field.apiKeyName.hint")))
	case consulta.AuthOAuth:
		out = append(out,
			x.campoConError("extdata.field.tokenUrl", x.t("extdata.field.tokenUrl.placeholder"), &f.TokenURL, true, "extdata.field.tokenUrl.hint", x.direccionMala(f.TokenURL, "extdata.field.tokenUrl.hint.invalid")),
			x.campoAcceso("extdata.field.clientId", "", &f.ClienteID, true, "extdata.field.clientId.hint"),
			enFila([]float32{0, 0},
				x.campoAcceso("extdata.field.scope", "read:data", &f.Permisos, false, "extdata.field.scope.hint"),
				x.campoAcceso("extdata.field.audience", "", &f.Audiencia, false, "extdata.field.audience.hint")))
	}
	return out
}

// ---- datos ----

func (x *traerDatos) cuerpoConsulta() fyne.CanvasObject {
	var filas []fyne.CanvasObject
	hueco := tema.Espacio(2)
	if len(x.guardadas) > 0 {
		filas = append(filas, x.filaGuardadas())
	}
	filas = append(filas, x.camposDeConsulta()...)

	variante, rotulo := ui.Primario, "extdata.query.test"
	if x.vista != nil {
		variante, rotulo = ui.Secundario, "extdata.query.retest"
	}
	// Nace con borde y con su glifo: un botón decide al montarse si los lleva, y este pasa de
	// primario a secundario.
	piezaDe(&x.controlesDatos, "probar", func() *ui.Boton {
		b := ui.NuevoBoton("", nil).Con(ui.Secundario, ui.TallaMD).ConIcono(iconos.Buscar, 16)
		b.MinSize()
		return b
	})
	probar := x.boton("probar", x.t(rotulo), variante, ui.TallaMD, x.probar).ConIcono(iconos.Buscar, 16)
	probar.Inerte, probar.Cargando = x.probando || x.ocupada, x.probando
	filas = append(filas, container.New(ui.Fila{}, probar))
	if x.vista == nil && x.consejo == nil {
		filas = append(filas, x.meta(x.t("extdata.query.mustTest")))
	}
	if x.consejo != nil {
		filas = append(filas, x.bloqueConsejo())
	}
	if x.vista != nil {
		// Solo se guarda la que ya ha funcionado una vez.
		nombre := x.campo("nombre consulta", x.t("extdata.field.name"), x.t("extdata.query.namePlaceholder"), func() *string { return &x.nombre }, x.pintar)
		clave := "extdata.query.save"
		if x.guardada != "" {
			clave = "extdata.query.update"
		}
		guardar := x.boton("guardar consulta", x.t(clave), ui.Secundario, ui.TallaMD, x.guardarConsulta)
		guardar.Inerte = strings.TrimSpace(x.nombre) == "" || x.ocupada
		filas = append(filas,
			ui.GrupoCampo(nombre.Rotulo, false, container.New(ui.FilaAuto{Hueco: hueco, SaltoFila: hueco, Partir: true, Elastico: 1, Derecha: 2}, nombre, guardar), x.t("extdata.query.saveHint"), ""),
			x.ayuda(ui.AyudaExito, x.t("extdata.works"), x.t("extdata.preview.okBody")),
			x.tablaDeVista())
		if p := x.vista.Procedencia; p != nil {
			filas = append(filas, x.meta(x.t("extdata.bases.provenance")+": "+x.lz.textoProcedencia(*p)))
		}
	}
	return columnaDe(tema.Espacio(4), filas...)
}

// filaGuardadas elige una consulta ya guardada del origen, o una nueva.
func (x *traerDatos) filaGuardadas() fyne.CanvasObject {
	opciones, cual := make([]string, 0, 1+len(x.guardadas)), 0
	opciones = append(opciones, x.t("extdata.query.savedNew"))
	for i, g := range x.guardadas {
		opciones = append(opciones, g.Nombre)
		if g.ID == x.guardada {
			cual = i + 1
		}
	}
	sel := x.selector("guardadas", x.t("extdata.query.saved"), opciones, cual, func(i int) {
		var g consulta.Guardada
		if i > 0 {
			g = x.guardadas[i-1]
		}
		x.cargar(g)
		x.pintar()
	})
	fila := []fyne.CanvasObject{sel}
	if x.guardada != "" {
		b := x.boton("borrar consulta", x.t("extdata.query.deleteSaved"), ui.Secundario, ui.TallaSM, x.borrarConsulta).ConIcono(iconos.Papelera, 16)
		b.Inerte = x.ocupada
		fila = append(fila, b)
	}
	hueco := tema.Espacio(2)
	return ui.GrupoCampo(sel.Rotulo, false, container.New(ui.FilaAuto{Hueco: hueco, SaltoFila: hueco, Partir: true, Elastico: 1, Derecha: len(fila)}, fila...), x.t("extdata.query.savedHint"), "")
}

// camposDeConsulta es lo que se escribe para decir qué traer, según el origen.
func (x *traerDatos) camposDeConsulta() []fyne.CanvasObject {
	cambia := func() { x.vieja(); x.pintar() }
	campo := func(id, clave, marca string, valor func() *string) *ui.Entrada {
		return x.campo("consulta "+id, x.t(clave), marca, valor, cambia)
	}
	switch x.clase() {
	case consulta.OrigenBases:
		return []fyne.CanvasObject{x.meta(x.t("extdata.bases.queryNote"))}
	case consulta.OrigenPasarela:
		// La web rotula estos campos según la aplicación, en español fijo; aquí van los del
		// catálogo, que valen para todas.
		conjunto := campo("conjunto", "extdata.field.dataset", "", func() *string { return &x.que.Conjunto })
		texto := campo("texto", "extdata.field.sql", "", func() *string { return &x.que.Consulta })
		return []fyne.CanvasObject{
			ui.GrupoCampo(conjunto.Rotulo, false, conjunto, x.t("extdata.field.dataset.hint"), ""),
			ui.GrupoCampo(texto.Rotulo, false, texto, x.t("extdata.q.generic"), ""),
		}
	case consulta.OrigenPostgres, consulta.OrigenMySQL, consulta.OrigenSQLServer:
		sql := piezaDe(&x.controlesDatos, "consulta sql", func() *ui.AreaTexto { return ui.NuevaAreaTexto(x.t("extdata.field.sqlExample")) })
		sql.Rotulo, sql.Filas = x.t("extdata.field.sql"), 5
		atar(&sql.Entrada, func() *string { return &x.que.SQL }, cambia)
		err := ""
		if strings.TrimSpace(x.que.SQL) != "" && !reLectura.MatchString(x.que.SQL) {
			err = x.t("extdata.field.sql.hint.invalid")
		}
		sql.Invalida = err != ""
		return []fyne.CanvasObject{grupoDe(sql.Rotulo, true, sql, x.t("extdata.field.sql.hint"), err, x.ancho)}
	}
	metodos := []string{"GET", "POST"}
	metodo := x.selector("consulta metodo", x.t("extdata.field.method"), metodos, max(slices.Index(metodos, x.que.Metodo), 0), func(i int) { x.que.Metodo = metodos[i]; cambia() })
	ruta := campo("ruta", "extdata.field.path", x.t("extdata.field.path.placeholder"), func() *string { return &x.que.Ruta })
	raiz := campo("raiz", "extdata.field.rootPath", "data.items", func() *string { return &x.que.Raiz })
	ayuda := x.t("extdata.field.path.hint")
	if c := x.enUso(); c != nil && c.Direccion() != "" {
		ayuda = x.t("extdata.field.path.hint.preview", i18n.Vars{"method": x.que.Metodo, "url": c.Direccion() + x.que.Ruta})
	}
	return []fyne.CanvasObject{
		enFila([]float32{tema.Espacio(28), 0}, ui.GrupoCampo(metodo.Rotulo, false, metodo, "", ""), ui.GrupoCampo(ruta.Rotulo, false, ruta, ayuda, "")),
		x.camposDeParametros(cambia),
		ui.GrupoCampo(raiz.Rotulo, false, raiz, x.t("extdata.field.rootPath.hint"), ""),
	}
}

// camposDeParametros son los filtros de la URL de una API: nombre y valor.
func (x *traerDatos) camposDeParametros(cambia func()) fyne.CanvasObject {
	hueco := tema.Espacio(2)
	filas := []fyne.CanvasObject{
		ui.NuevoRotulo(x.t("query.parameters"), tema.TextoSM, ui.SemiNegrita, "text"),
		x.meta(x.t("extdata.params.hint")),
	}
	for i := range x.que.Parametros {
		n := strconv.Itoa(i)
		vars := i18n.Vars{"n": i + 1}
		clave := x.campo("parametro "+n, x.t("extdata.param.name", vars), x.t("extdata.param.name.placeholder"), func() *string { return &x.que.Parametros[i].Clave }, cambia)
		valor := x.campo("valor "+n, x.t("extdata.param.value", vars), x.t("extdata.param.value.placeholder"), func() *string { return &x.que.Parametros[i].Valor }, cambia)
		quitar := x.boton("quitar "+n, x.t("extdata.param.remove", vars), ui.Fantasma, ui.TallaSM, func() {
			x.que.Parametros = append(x.que.Parametros[:i:i], x.que.Parametros[i+1:]...)
			cambia()
		}).ConIcono(iconos.Cerrar, 16)
		quitar.SoloIcono = true
		filas = append(filas, container.New(&filaDeCampos{anchos: []float32{0, 0, quitar.MinSize().Width}, hueco: hueco, juntos: true, centro: true}, clave, valor, quitar))
	}
	anadir := x.boton("anadir parametro", x.t("extdata.param.add"), ui.Fantasma, ui.TallaSM, func() {
		x.que.Parametros = append(x.que.Parametros, consulta.Parametro{})
		x.pintar()
	}).ConIcono(iconos.Mas, 16)
	return columnaDe(hueco, append(filas, container.New(ui.Fila{}, anadir))...)
}

// bloqueConsejo cuenta un fallo como algo que se puede hacer, no como el error del origen.
func (x *traerDatos) bloqueConsejo() fyne.CanvasObject {
	hueco := tema.Espacio(2)
	filas := []fyne.CanvasObject{x.ayuda(ui.AyudaPeligro, x.consejo.titulo, x.consejo.accion)}
	c := x.enUso()
	switch {
	case x.consejo.arreglo == consulta.ArregloConexion:
		filas = append(filas, container.New(ui.Fila{}, x.boton("otro origen", x.t("extdata.advice.pickOther"), ui.Secundario, ui.TallaSM, func() { x.paso = 0; x.pintar() })))
	case x.consejo.arreglo != consulta.ArregloCredencial || c == nil || !c.Editable():
	case !x.renovando:
		filas = append(filas, container.New(ui.Fila{}, x.boton("renovar", x.t("extdata.secret.reenter"), ui.Secundario, ui.TallaSM, func() { x.renovando = true; x.pintar() })))
	default:
		nueva := x.secretoEn("credencial nueva", x.t("extdata.secret.new"), func() *string { return &x.secreto })
		guardar := x.boton("guardar credencial", x.t("extdata.secret.saveRetest"), ui.Primario, ui.TallaSM, x.renovar)
		guardar.Inerte, guardar.Cargando = strings.TrimSpace(x.secreto) == "" || x.ocupada, x.ocupada
		cancelar := x.boton("dejar credencial", x.t("action.cancel"), ui.Fantasma, ui.TallaSM, func() { x.renovando, x.secreto = false, ""; x.pintar() })
		filas = append(filas, ui.GrupoCampo(nueva.Rotulo, false, nueva, x.t("extdata.secret.hint"), ""),
			container.New(ui.Fila{Hueco: hueco}, guardar, cancelar))
	}
	return columnaDe(hueco, filas...)
}

// tablaDeVista son las primeras filas de lo que ha contestado el origen, y cuántas hay.
func (x *traerDatos) tablaDeVista() fyne.CanvasObject {
	return columnaDe(tema.Espacio(1.5), tablaDeMuestra(x.vista.Tabla, filasDeVista, x.ancho), x.meta(x.recuento(x.vista.Tabla, filasDeVista)))
}

// recuento es «120 filas · 4 columnas · se muestran las primeras 50».
func (x *traerDatos) recuento(t consulta.Tabla, tope int) string {
	out := x.t("extdata.rows", i18n.Vars{"count": len(t.Filas)}) + " · " + x.t("extdata.columns", i18n.Vars{"count": len(t.Columnas)})
	if len(t.Filas) > tope {
		out += " · " + x.t("extdata.preview.limited", i18n.Vars{"count": tope})
	}
	return out
}

// ---- resumen ----

//nolint:gosec // G101: son claves del catálogo, no credenciales
func (x *traerDatos) cuerpoResumen() fyne.CanvasObject {
	vacio := x.t("extdata.summary.empty")
	origen, credencial := vacio, "extdata.summary.cred.none"
	if c := x.enUso(); c != nil {
		origen = x.t("extdata.summary.sourceValue", i18n.Vars{"name": c.Nombre, "description": x.descripcionDe(*c)})
		switch {
		case c.Clase == consulta.OrigenBases:
			credencial = "extdata.summary.cred.bases"
		case c.Clase == consulta.OrigenPasarela:
			credencial = "extdata.summary.cred.gateway"
		case c.ConCredencial:
			credencial = "extdata.summary.cred.stored"
		}
	}
	var filas, columnas int
	if x.vista != nil {
		filas, columnas = len(x.vista.Filas), len(x.vista.Columnas)
	}
	medida := func(f int) i18n.Vars {
		return i18n.Vars{"rows": x.t("extdata.rows", i18n.Vars{"count": f}), "columns": x.t("extdata.columns", i18n.Vars{"count": columnas})}
	}
	resumen := ui.NuevoResumen(x.tr,
		ui.FilaResumen{Clave: x.t("extdata.summary.source"), Valor: origen, AlEditar: func() { x.paso = 0; x.pintar() }},
		ui.FilaResumen{Clave: x.t("extdata.summary.what"), Valor: x.queSeTrae(vacio), Mono: consulta.EsSQL(x.clase()), AlEditar: func() { x.paso--; x.pintar() }},
		ui.FilaResumen{Clave: x.t("layout.size"), Valor: x.t("extdata.summary.sizeValue", medida(filas))},
		ui.FilaResumen{Clave: x.t("extdata.summary.credentials"), Valor: x.t(credencial)},
	)
	resumen.Ventana = x.asistente.Ventana

	destino := x.campo("destino", x.t("extdata.review.target"), "", func() *string { return &x.destino }, x.pintar)
	err := ""
	if _, ok := x.ancla(); !ok {
		err = x.t("extdata.review.targetError")
	}
	destino.Invalida = err != ""
	opciones, cual := make([]string, len(aspecto.EstilosTabla)), 0
	for i, e := range aspecto.EstilosTabla {
		opciones[i] = x.t(e.Clave)
		if e.ID == x.estilo {
			cual = i
		}
	}
	estilo := x.selector("estilo", x.t("extdata.review.style"), opciones, cual, func(i int) { x.estilo = aspecto.EstilosTabla[i].ID; x.pintar() })
	w := min(tema.Espacio(52), x.ancho)
	return columnaDe(tema.Espacio(4), resumen,
		container.New(&filaDeCampos{anchos: []float32{w, w}, hueco: tema.Espacio(3)},
			grupoDe(destino.Rotulo, false, destino, "", err, w), ui.GrupoCampo(estilo.Rotulo, false, estilo, "", "")),
		// La cabecera también ocupa.
		x.ayuda(ui.AyudaAviso, x.t("extdata.overwrites"), x.t("extdata.review.overwriteBody", medida(filas+1))))
}

// queSeTrae es la línea «Qué se trae» del resumen.
func (x *traerDatos) queSeTrae(vacio string) string {
	oVacio := func(s string) string {
		if s == "" {
			return vacio
		}
		return s
	}
	switch x.clase() {
	case consulta.OrigenBases:
		if x.vista != nil && x.vista.Procedencia != nil {
			return x.lz.textoProcedencia(*x.vista.Procedencia)
		}
		return x.t("extdata.summary.what.bases")
	case consulta.OrigenPostgres, consulta.OrigenMySQL, consulta.OrigenSQLServer:
		return oVacio(strings.TrimSpace(x.que.SQL))
	case consulta.OrigenPasarela:
		var partes []string
		for _, p := range [][2]string{{"extdata.field.dataset", x.que.Conjunto}, {"extdata.field.sql", x.que.Consulta}} {
			if s := strings.TrimSpace(p[1]); s != "" {
				partes = append(partes, x.t("extdata.summary.whatValue", i18n.Vars{"label": x.t(p[0]), "value": s}))
			}
		}
		return oVacio(strings.Join(partes, " · "))
	}
	ruta := strings.TrimSpace(x.que.Ruta)
	if ruta == "" {
		ruta = "/"
	}
	vars := i18n.Vars{"method": x.que.Metodo, "path": ruta}
	if n := len(x.que.Parametros); n > 0 {
		vars["params"] = x.t("extdata.paramCount", i18n.Vars{"count": n})
		return x.t("extdata.summary.restValueParams", vars)
	}
	return x.t("extdata.summary.restValue", vars)
}

// ---- listo ----

func (x *traerDatos) cuerpoListo() fyne.CanvasObject {
	v := varianteActual()
	pasos := [...]struct{ titulo, texto string }{
		{"extdata.refreshAnytime", "extdata.done.step1.body"},
		{"extdata.keepOnlyWhatYouWant", "extdata.done.step2.body"},
		{"extdata.useLikeAnyTable", "extdata.done.step3.body"},
	}
	filas := append(make([]fyne.CanvasObject, 0, 1+len(pasos)),
		ui.NuevoParrafo(x.t("extdata.done.nextHeading"), tema.TextoMD, ui.SemiNegrita, "text", v))
	for i, paso := range pasos {
		n := strconv.Itoa(i + 1)
		circulo := canvas.NewCircle(tema.Color("bg-subtle", v))
		numero := container.New(ui.AltoFijo(tema.Espacio(6)), container.NewStack(circulo, container.NewCenter(ui.NuevoRotulo(n, tema.TextoXS, ui.SemiNegrita, "text-muted"))))
		filas = append(filas, container.New(&filaDeCampos{anchos: []float32{tema.Espacio(6), 0}, hueco: tema.Espacio(3), juntos: true}, numero, columnaDe(tema.Espacio(0.5),
			ui.NuevoParrafo(x.t(paso.titulo), tema.TextoSM, ui.Medio, "text", v),
			ui.NuevoParrafo(x.t(paso.texto), tema.TextoSM, ui.Normal, "text-muted", v))))
	}
	return columnaDe(tema.Espacio(4),
		x.ayuda(ui.AyudaExito, x.t("extdata.savedWithTable"), x.t("extdata.done.savedBody")),
		ui.DentroDeCaja(ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border", v), tema.RadioLG), ui.MargenXY(tema.Espacio(4), tema.Espacio(4)), columnaDe(tema.Espacio(3), filas...)),
		container.New(ui.Fila{}, x.boton("cerrar", x.t("action.close"), ui.Primario, ui.TallaMD, x.cerrar)))
}
