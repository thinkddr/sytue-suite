// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/consulta"
)

// conectores hace de servicio de documentos para el asistente: contesta por «MÉTODO ruta» y
// apunta lo que le llega con su cuerpo. Una respuesta que empieza por tres cifras es un error
// con ese estado; sin respuesta, 204.
type conectores struct {
	respuestas map[string]string
	visto      []string
}

func (s *conectores) docs(t *testing.T) *api.Docs {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		clave := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/v1/connectors")
		s.visto = append(s.visto, strings.TrimSpace(clave+" "+string(cuerpo)))
		out := s.respuestas[clave]
		w.Header().Set("Content-Type", "application/json")
		switch {
		case out == "":
			w.WriteHeader(http.StatusNoContent)
			return
		case out[0] != '{':
			w.WriteHeader(int(out[0]-'0')*100 + int(out[1]-'0')*10 + int(out[2]-'0'))
			out = out[3:]
		}
		_, _ = io.WriteString(w, out)
	}))
	t.Cleanup(srv.Close)
	return api.NewDocs(srv.URL, nil, nil)
}

// ultimo es lo último que ha llegado que empieza así.
func (s *conectores) ultimo(prefijo string) string {
	for _, v := range slices.Backward(s.visto) {
		if strings.HasPrefix(v, prefijo) {
			return v
		}
	}
	return ""
}

const (
	dosOrigenes = `{"connections":[{"id":"c1","name":"Ventas","kind":"rest","config":{"base_url":"https://api.test"},"has_credentials":true,"can_edit":true},` +
		`{"id":"c2","name":"Ajena","kind":"postgres","config":{"host":"db.test","user":"u","database":"d"},"has_credentials":true,"can_edit":false}]}`
	dosFilas = `{"columns":[{"name":"n","type":"text"},{"name":"v","type":"number"}],"rows":[["a",1],["b",2]]}`
)

// asistente abre «Traer datos de fuera» sobre una hoja vacía, con B2 elegida.
func asistente(t *testing.T, s *conectores) (*Lienzo, *traerDatos) {
	t.Helper()
	c := lienzoTraducido(t)
	c.Externos = s.docs(t)
	c.lanzar = func(f func()) { f() }
	w := test.NewTempWindow(t, c)
	w.Resize(fyne.NewSize(1000, 800))
	c.Rejilla.Seleccionar(1, 1, false)
	x := c.nuevoTraer()
	if x == nil {
		t.Fatal("el asistente no se abre")
	}
	x.buscar()
	return c, x
}

// escribir teclea en el campo del paso en curso que lleva ese rótulo.
func escribir(t *testing.T, x *traerDatos, rotulo, texto string) *ui.Entrada {
	t.Helper()
	for _, o := range todos(x.asistente) {
		if e, ok := o.(*ui.Entrada); ok && e.Rotulo == rotulo {
			e.PonerTexto(texto)
			return e
		}
	}
	t.Fatalf("no hay campo %q en el paso %d", rotulo, x.paso)
	return nil
}

// botonDe es el del paso en curso con ese rótulo, o nil.
func botonDe(x *traerDatos, rotulo string) *ui.Boton {
	for _, o := range todos(x.asistente) {
		if b, ok := o.(*ui.Boton); ok && b.Texto == rotulo {
			return b
		}
	}
	return nil
}

func pulsar(t *testing.T, x *traerDatos, rotulo string) {
	t.Helper()
	b := botonDe(x, rotulo)
	if b == nil || b.Inerte {
		t.Fatalf("no se puede pulsar %q en el paso %d", rotulo, x.paso)
	}
	b.Tapped(nil)
}

func elegirTarjeta(t *testing.T, x *traerDatos, titulo string) {
	t.Helper()
	for _, o := range todos(x.asistente) {
		if c, ok := o.(*ui.TarjetaEleccion); ok && c.Titulo == titulo {
			c.Tapped(nil)
			return
		}
	}
	t.Fatalf("no está el origen %q", titulo)
}

func TestTraerDatosDeUnaAPINueva(t *testing.T) {
	s := &conectores{respuestas: map[string]string{
		"GET /":         dosOrigenes,
		"POST /":        `{"connection":{"id":"c3","name":"Tickets","kind":"rest","config":{"base_url":"https://t.test","auth":{"type":"bearer"}},"has_credentials":true}}`,
		"POST /execute": dosFilas,
	}}
	c, x := asistente(t, s)
	// Los que ya hay, antes que los que se pueden conectar.
	var tarjetas []string
	for _, o := range todos(x.asistente) {
		if k, ok := o.(*ui.TarjetaEleccion); ok {
			tarjetas = append(tarjetas, k.Titulo)
		}
	}
	if got := strings.Join(tarjetas, "|"); got != "Ventas|Ajena|Sytue Dashboards|Una API en internet|Una base de datos PostgreSQL|MySQL / MariaDB|SQL Server / Azure SQL" {
		t.Errorf("orígenes: %s", got)
	}
	if !botonDe(x, "Continuar").Inerte {
		t.Error("se puede seguir sin elegir origen")
	}

	elegirTarjeta(t, x, "Una API en internet")
	pulsar(t, x, "Continuar")
	x.conexion.Auth = consulta.AuthToken
	x.pintar()
	escribir(t, x, "Nombre", "Tickets")
	escribir(t, x, "Dirección de la API", "t.test")
	if !strings.Contains(textoDeLaVentana(x.asistente), "Tiene que empezar por https://") {
		t.Error("una dirección sin https no se dice")
	}
	escribir(t, x, "Dirección de la API", "https://t.test")
	if !botonDe(x, "Guardar y continuar").Inerte {
		t.Error("se puede guardar sin la credencial")
	}
	secreto := escribir(t, x, "Token", "inventado-1")
	if !secreto.EsContrasena() {
		t.Error("la credencial se lee en pantalla")
	}
	pulsar(t, x, "Guardar y continuar")
	if got := s.ultimo("POST / "); got != `POST / {"name":"Tickets","kind":"rest","config":{"auth":{"type":"bearer"},"base_url":"https://t.test"},"credentials":{"secret":"inventado-1"}}` {
		t.Errorf("crea %s", got)
	}
	// Ya es un origen más: el paso de acceso desaparece y no se puede crear dos veces.
	if x.paso != 1 || len(x.asistente.Pasos) != 4 || x.eleccion != "c3" || x.conexion.Secreto != "" {
		t.Fatalf("queda en el paso %d de %d con %q", x.paso, len(x.asistente.Pasos), x.eleccion)
	}

	escribir(t, x, "Ruta", "/v1/tickets")
	pulsar(t, x, "Añadir parámetro")
	escribir(t, x, "Nombre del parámetro 1", "desde")
	escribir(t, x, "Valor del parámetro 1", "2026")
	if !botonDe(x, "Continuar").Inerte {
		t.Error("se puede seguir sin probar")
	}
	pulsar(t, x, "Probar")
	if got := s.ultimo("POST /execute"); got != `POST /execute {"connection_id":"c3","query":{"rest":{"path":"/v1/tickets","query":{"desde":"2026"}}}}` {
		t.Errorf("prueba %s", got)
	}
	if txt := textoDeLaVentana(x.asistente); !strings.Contains(txt, "2 filas · 2 columnas") {
		t.Errorf("la vista previa dice %s", txt)
	}
	pulsar(t, x, "Continuar")
	if txt := textoDeLaVentana(x.asistente); !strings.Contains(txt, "GET /v1/tickets · 1 parámetro") || !strings.Contains(txt, "3 filas") {
		t.Errorf("el resumen dice %s", txt)
	}
	escribir(t, x, "Celda donde empieza la tabla", "nada")
	if !botonDe(x, "Insertar en la hoja").Inerte {
		t.Error("se puede insertar en una celda que no existe")
	}
	escribir(t, x, "Celda donde empieza la tabla", "d5")
	pulsar(t, x, "Insertar en la hoja")

	if got := htmlDe(c.Libro, 0, "D5", "E5", "D6", "E7"); got != "n|v|a|2" {
		t.Errorf("la hoja tiene %s", got)
	}
	doc := c.Serializar()
	if strings.Contains(doc, "inventado") {
		t.Error("la credencial está en el documento")
	}
	var web struct {
		Sheets []struct {
			ExternalTables []map[string]any `json:"externalTables"` //nolint:tagliatelle // el JSON es el de la web
			Tables         []map[string]any `json:"tables"`
		} `json:"sheets"`
	}
	if err := json.Unmarshal([]byte(doc), &web); err != nil {
		t.Fatal(err)
	}
	e := web.Sheets[0].ExternalTables[0]
	delete(e, "refreshedAt")
	if b, _ := json.Marshal(e); string(b) != `{"anchor":"D5","connectionId":"c3","spec":{"rest":{"path":"/v1/tickets","query":{"desde":"2026"}}},"table":"Tabla1"}` {
		t.Errorf("la web leerá %s", b)
	}
	if web.Sheets[0].Tables[0]["style"] != "slate" || web.Sheets[0].Tables[0]["range"] != "D5:E7" {
		t.Errorf("la tabla es %v", web.Sheets[0].Tables[0])
	}
	if !lienzoDePrueba().Cargar(doc) {
		t.Error("el libro que sale no se vuelve a abrir")
	}
	// Hecho: ya no se vuelve atrás ni se cierra sin querer.
	if botonDe(x, "Atrás") != nil || botonDe(x, "Cancelar") != nil || !x.d.NoDescartable {
		t.Error("tras insertar se puede volver atrás")
	}
	pulsar(t, x, "Cerrar")
	if x.d.Abierto() || x.conexion.Secreto != "" {
		t.Error("«Cerrar» no cierra")
	}
}

func TestTraerDatosDeSytueBases(t *testing.T) {
	s := &conectores{respuestas: map[string]string{
		"POST /":        `{"connection":{"id":"b1","name":"CRM","kind":"bases","config":{},"has_credentials":true}}`,
		"POST /execute": deLaBase,
	}}
	c, x := asistente(t, s)
	elegirTarjeta(t, x, "Sytue Dashboards")
	pulsar(t, x, "Continuar")
	escribir(t, x, "Nombre", "CRM")
	escribir(t, x, "Token de la conexión", "otra-cosa")
	if !botonDe(x, "Guardar y continuar").Inerte {
		t.Error("vale un token que no es de Sytue Dashboards")
	}
	escribir(t, x, "Token de la conexión", "sbc_inventado")
	pulsar(t, x, "Guardar y continuar")
	pulsar(t, x, "Probar")
	if got := s.ultimo("POST /execute"); got != `POST /execute {"connection_id":"b1","query":{"bases":{}}}` {
		t.Errorf("prueba %s", got)
	}
	if txt := textoDeLaVentana(x.asistente); !strings.Contains(txt, "CRM · Clientes — concedido por Eva") {
		t.Errorf("no dice de dónde vienen: %s", txt)
	}
	pulsar(t, x, "Continuar")
	pulsar(t, x, "Insertar en la hoja")
	es := c.Libro.Externas()
	if len(es) != 1 || es[0].Procedencia == nil || es[0].Procedencia.Base != "CRM" || es[0].Ancla != "B2" || htmlDe(c.Libro, 0, "B2", "B3") != "z|5" {
		t.Errorf("queda %+v", es)
	}
}

func TestLasConsultasGuardadasSonDelOrigen(t *testing.T) {
	s := &conectores{respuestas: map[string]string{
		"GET /":           dosOrigenes,
		"GET /c1/queries": `{"queries":[{"id":"q1","name":"Mes","spec":{"rest":{"path":"/mes","query":{"m":"1"}}}}]}`,
		"POST /execute":   dosFilas,
	}}
	_, x := asistente(t, s)
	elegirTarjeta(t, x, "Ventas")
	pulsar(t, x, "Continuar")
	if len(x.guardadas) != 1 {
		t.Fatalf("guardadas: %+v", x.guardadas)
	}
	sel := x.piezas["guardadas"].(*ui.Selector)
	if strings.Join(sel.Opciones, "|") != "Consulta nueva|Mes" {
		t.Errorf("ofrece %v", sel.Opciones)
	}
	sel.AlElegir(1)
	if x.que.Ruta != "/mes" || len(x.que.Parametros) != 1 {
		t.Errorf("carga %+v", x.que)
	}
	if botonDe(x, "Guardar cambios") != nil {
		t.Error("se puede guardar una consulta que no se ha probado")
	}
	pulsar(t, x, "Probar")
	pulsar(t, x, "Guardar cambios")
	if got := s.ultimo("PATCH "); got != `PATCH /c1/queries/q1 {"name":"Mes","spec":{"rest":{"path":"/mes","query":{"m":"1"}}}}` {
		t.Errorf("guarda %s", got)
	}
	// Cambiar lo que se pide deja vieja la vista previa.
	escribir(t, x, "Ruta", "/otra")
	if x.vista != nil || !botonDe(x, "Continuar").Inerte {
		t.Error("tras cambiar la consulta se sigue con los datos de antes")
	}
	// Una nueva se crea una vez: guardarla otra vez la cambia.
	sel.AlElegir(0)
	pulsar(t, x, "Probar")
	escribir(t, x, "Nombre", "Todo")
	s.respuestas["GET /c1/queries"] = `{"queries":[{"id":"q1","name":"Mes","spec":{"rest":{}}},{"id":"q2","name":"Todo","spec":{"rest":{}}}]}`
	pulsar(t, x, "Guardar consulta")
	if s.ultimo("POST /c1/queries") == "" || x.guardada != "q2" || botonDe(x, "Guardar cambios") == nil {
		t.Errorf("tras guardarla está cargada %q", x.guardada)
	}
	pulsar(t, x, "Eliminar")
	if s.ultimo("DELETE ") != "DELETE /c1/queries/q2" || x.guardada != "" || len(x.guardadas) != 1 {
		t.Errorf("al borrarla queda %q de %v", x.guardada, x.guardadas)
	}
	// La lista de otro origen no se mezcla.
	x.elegir("c2")
	if len(x.guardadas) != 0 || x.vista != nil {
		t.Error("al cambiar de origen quedan las consultas del anterior")
	}
}

func TestUnaPruebaQueFallaDiceQueHacer(t *testing.T) {
	caida := `502{"code":"upstream_error","message":"x"}`
	s := &conectores{respuestas: map[string]string{"GET /": dosOrigenes, "POST /execute": caida}}
	_, x := asistente(t, s)
	elegirTarjeta(t, x, "Ventas")
	pulsar(t, x, "Continuar")
	pulsar(t, x, "Probar")
	if x.vista != nil || !strings.Contains(textoDeLaVentana(x.asistente), "La API ha respondido con un error.") {
		t.Error("el fallo no se cuenta")
	}
	pulsar(t, x, "Volver a introducir la credencial")
	escribir(t, x, "Nueva credencial", "inventado-2")
	s.respuestas["POST /execute"] = dosFilas
	pulsar(t, x, "Guardar y volver a probar")
	if got := s.ultimo("PATCH "); !strings.HasPrefix(got, "PATCH /c1/ ") || !strings.Contains(got, `"credentials":{"secret":"inventado-2"}`) {
		t.Errorf("renueva con %s", got)
	}
	if x.vista == nil || x.secreto != "" || x.renovando {
		t.Error("tras renovar no se vuelve a probar, o la credencial sigue en el formulario")
	}

	// La credencial de un origen ajeno no se puede cambiar: no se ofrece.
	s.respuestas["POST /execute"] = caida
	x.elegir("c2")
	x.que.SQL = "select 1"
	x.probar()
	if botonDe(x, "Volver a introducir la credencial") != nil {
		t.Error("se ofrece cambiar la credencial de un origen ajeno")
	}
	s.respuestas["POST /execute"] = `404{"code":"not_found"}`
	x.probar()
	pulsar(t, x, "Elegir otro origen")
	if x.paso != 0 {
		t.Error("«Elegir otro origen» no vuelve a los orígenes")
	}
	if botonDe(x, "Eliminar «Ajena»") != nil {
		t.Error("se ofrece borrar un origen ajeno")
	}
	// Una consulta vacía no llega a pedirse.
	x.elegir("c2")
	n := len(s.visto)
	x.probar()
	if len(s.visto) != n || x.consejo == nil {
		t.Error("se pide una consulta sin escribir")
	}
	x.elegir("c1")
	x.pintar()
	pulsar(t, x, "Eliminar «Ventas»")
	if s.ultimo("DELETE ") != "DELETE /c1/" || x.eleccion != "" || len(x.conexiones) != 1 {
		t.Errorf("al borrar el origen queda %q de %d", x.eleccion, len(x.conexiones))
	}
}

func TestLaRespuestaTardiaNoCuenta(t *testing.T) {
	s := &conectores{respuestas: map[string]string{
		"GET /": dosOrigenes, "POST /execute": dosFilas,
		"GET /c1/queries": `{"queries":[{"id":"q1","name":"Mes","spec":{"rest":{}}}]}`,
	}}
	c, x := asistente(t, s)
	var camino []func()
	c.lanzar = func(f func()) { camino = append(camino, f) }
	llega := func() { // la primera que se pidió, la última
		for _, f := range slices.Backward(camino) {
			f()
		}
		camino = nil
	}
	// Las consultas guardadas de un origen que ya no es el elegido.
	x.elegir("c1")
	x.elegir("c2")
	llega()
	if len(x.guardadas) != 0 {
		t.Errorf("salen las consultas de otro origen: %v", x.guardadas)
	}
	// Los datos de una consulta que ya no es la escrita.
	x.elegir("c1")
	x.probar()
	x.que.Ruta = "/otra"
	x.vieja()
	llega()
	if x.vista != nil || x.probando {
		t.Error("se enseñan los datos de una consulta que ya no es la escrita")
	}
	// Con el asistente cerrado, lo que llegue no toca nada, y la credencial se olvida.
	x.probar()
	x.secreto = "inventado-3"
	x.cerrar()
	llega()
	if x.vista != nil || x.secreto != "" || len(c.Libro.f.hojas[0].celdas) != 0 {
		t.Error("la respuesta llega a un asistente cerrado, o la credencial sigue ahí")
	}
}

func TestSinListaDeOrigenesSePuedeReintentar(t *testing.T) {
	s := &conectores{respuestas: map[string]string{"GET /": `429{"code":"too_many_requests"}`}}
	_, x := asistente(t, s)
	if txt := textoDeLaVentana(x.asistente); !strings.Contains(txt, "No se ha podido leer la lista de orígenes") || !strings.Contains(txt, "Demasiadas ejecuciones seguidas") {
		t.Errorf("dice %s", txt)
	}
	s.respuestas["GET /"] = dosOrigenes
	pulsar(t, x, "Reintentar")
	if len(x.conexiones) != 2 || x.sinLista != "" {
		t.Errorf("tras reintentar hay %d", len(x.conexiones))
	}
}

func TestObtenerDatosSoloDondeSePuede(t *testing.T) {
	c := lienzoTraducido(t)
	c.lanzar = func(f func()) { f() }
	ctx := &editor.Contexto{Tipo: editor.Hoja, Lienzo: c, Zoom: 100, T: c.T}
	boton := func() *editor.BotonCinta { return botonDeCinta(c.cuerpoDatos(ctx), "Obtener datos externos") }
	if b := boton(); b == nil || !b.Inerte {
		t.Fatal("sin servicio se ofrece traer datos")
	}
	s := &conectores{}
	c.Externos = s.docs(t)
	if boton().Inerte {
		t.Error("con servicio no se ofrece")
	}
	if ctx.SoloLectura = true; !boton().Inerte {
		t.Error("en solo lectura se ofrece")
	}
	ctx.SoloLectura = false
	avisos := 0
	c.AlAviso = func(ui.TonoAviso, string, string) { avisos++ }
	c.Libro.h().proteccion = &Proteccion{}
	boton().Tapped(nil)
	if avisos != 1 || len(s.visto) != 0 {
		t.Errorf("con la hoja protegida avisa %d veces y pide %v", avisos, s.visto)
	}
}

func TestLosCamposVanLadoALadoSiCaben(t *testing.T) {
	a, b := ui.NuevaEntrada(""), ui.NuevaEntrada("")
	f := &filaDeCampos{anchos: []float32{0, 100}, hueco: 10}
	objs := []fyne.CanvasObject{a, b}
	f.Layout(objs, fyne.NewSize(400, 100))
	if a.Size().Width != 290 || b.Position().X != 300 || b.Position().Y != 0 {
		t.Errorf("a 400: %v y %v en %v", a.Size(), b.Size(), b.Position())
	}
	antes := f.MinSize(objs).Height
	f.Layout(objs, fyne.NewSize(250, 200))
	if a.Size().Width != 250 || b.Position().Y != a.Size().Height+10 || f.MinSize(objs).Height <= antes {
		t.Errorf("a 250 no van uno por fila: %v en %v", b.Size(), b.Position())
	}
	f = &filaDeCampos{anchos: []float32{0, 24}, juntos: true, centro: true}
	bajo := ui.NuevoRotulo("=", tema.TextoXS, ui.Normal, "text")
	objs = []fyne.CanvasObject{a, bajo}
	f.Layout(objs, fyne.NewSize(120, 36))
	if bajo.Position().X != 96 || bajo.Position().Y != (a.Size().Height-bajo.Size().Height)/2 {
		t.Errorf("juntos y centrados: %v en %v", a.Size(), bajo.Position())
	}
	largo := strings.Repeat("no vale ", 30)
	if g := grupoDe("Nombre", true, a, "", largo, 250); g.MinSize().Width > 250 {
		t.Errorf("un error largo ensancha el campo a %v", g.MinSize().Width)
	}
}
