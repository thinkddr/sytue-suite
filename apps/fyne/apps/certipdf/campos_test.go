// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"io"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// casiTexto es `cerca` con la holgura de una medida que sale de medir texto (±0,2).
func casiTexto(t *testing.T, que string, got, quiero float32) {
	t.Helper()
	if math.Abs(float64(got-quiero)) > 0.2 {
		t.Errorf("%s: %g; la web, %g", que, got, quiero)
	}
}

// documentoConCampos es el del arnés en `modo=campos`: los dos campos de siempre más un
// desplegable de etiqueta larga, un texto de varias líneas y una firma.
func documentoConCampos() *Contenido {
	c := documentoDePrueba()
	c.Campos = append(c.Campos,
		Campo{Nombre: "provincia", Etiqueta: "Provincia de residencia habitual del solicitante", Tipo: "desplegable", Opciones: []string{"Madrid", "Sevilla"}, Pagina: 1},
		Campo{Nombre: "notas", Etiqueta: "Observaciones", Tipo: "texto", Valor: "Sin cambios", Pagina: 1, VariasLineas: true},
		Campo{Nombre: "firma1", Etiqueta: "Firma", Tipo: "firma", Pagina: 2},
	)
	return c
}

// TestLosCamposSeColocanComoEnLaWeb: Paneles.tsx real en Chromium, CSS1Compat,
// Figtree cargada y raíz16. Encima, «Resaltar los campos» (16 y el hueco de 8). Etiquetas
// de16, NIF en195 de271×26, casilla247, select287 de26, textarea337 de58 y firma425. Los botones encogen hasta min-content;
// su fila mide62 de alto y Aplanar se sale a la derecha, como en la web.
func TestLosCamposSeColocanComoEnLaWeb(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoConCampos(), PanelCampos)
	defer w.Close()
	if p.panel.camposP == nil {
		t.Fatal("el panel de campos no se ha montado")
	}
	var entradas []*ui.Entrada
	var area *ui.AreaTexto
	var selector *ui.Selector
	var casilla *casillaNativa
	acciones := map[string][]*Accion{}
	var asterisco *ui.Rotulo
	todos(p.panel.raiz, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Entrada:
			entradas = append(entradas, x)
		case *ui.AreaTexto:
			area = x
		case *ui.Selector:
			selector = x
		case *casillaNativa:
			casilla = x
		case *Accion:
			acciones[x.Texto] = append(acciones[x.Texto], x)
		case *ui.Rotulo:
			if x.Texto == "*" {
				asterisco = x
			}
		}
	})
	caja := func(que string, o fyne.CanvasObject, x, y, ancho, alto float32) {
		t.Helper()
		a := absoluta(o)
		cerca(t, que+" x", a.X, x)
		cerca(t, que+" y", a.Y, y)
		cerca(t, que+" ancho", o.Size().Width, ancho)
		cerca(t, que+" alto", o.Size().Height, alto)
	}
	firmar := acciones["Firmar aquí"]
	if len(entradas) != 1 || area == nil || selector == nil || casilla == nil || len(firmar) != 1 {
		t.Fatalf("faltan controles: %d entradas, área %v, selector %v, casilla %v, %d «Firmar aquí»",
			len(entradas), area != nil, selector != nil, casilla != nil, len(firmar))
	}
	caja("el NIF", entradas[0], 8, 195, 271, 26)
	// El campo de firma no se escribe: se firma, en el sitio de la entrada que era.
	caja("la firma", firmar[0], 8, 425, 271, 26)
	caja("el desplegable", selector, 8, 287, 271, 26)
	caja("el área", area, 8, 337, 271, 58)
	cerca(t, "la casilla x", absoluta(casilla).X, 8)
	cerca(t, "la casilla y", absoluta(casilla).Y, 247)
	if asterisco == nil {
		t.Fatal("el NIF es obligatorio y no lleva su asterisco")
	}
	casiTexto(t, "el asterisco x", absoluta(asterisco).X, 28.344)

	if ir := acciones["Página 1"]; len(ir) != 2 {
		t.Errorf("hay %d «Página 1»; la web pone dos (NIF y acepto)", len(ir))
	} else {
		casiTexto(t, "«Página 1» x", absoluta(ir[0]).X, 236.688)
		cerca(t, "«Página 1» y", absoluta(ir[0]).Y, 179)
	}
	for _, b := range []struct {
		texto    string
		x, ancho float32
	}{
		{"Guardar las respuestas", 8, 76.609},
		{"Exportar los datos", 92.609, 64.234},
		{"Importar datos…", 164.844, 66.422},
		{"Aplanar", 239.266, 59.938},
	} {
		a := acciones[b.texto]
		if len(a) != 1 {
			t.Errorf("no está «%s»", b.texto)
			continue
		}
		casiTexto(t, b.texto+" x", absoluta(a[0]).X, b.x)
		cerca(t, b.texto+" y", absoluta(a[0]).Y, 463)
		casiTexto(t, b.texto+" ancho", a[0].Size().Width, b.ancho)
		cerca(t, b.texto+" alto", a[0].Size().Height, 62)
	}
	if n := len(lineasAccion(acciones["Importar datos…"][0])); n != 2 {
		t.Errorf("«Importar datos…» va en %d renglones; en la web, dos", n)
	}
}

// TestDetectarCamposSeColocaComoEnLaWeb: DetectarCampos real en Chromium a rem16.
// Párrafos en159 y183, Buscar en12,239 de174,39063×30. Con tres propuestas:
// filas de24 en263/291/319 y botones en351, Crear131,60938 y Cancelar65,34375.
func TestDetectarCamposSeColocaComoEnLaWeb(t *testing.T) {
	c := documentoDePrueba()
	c.Campos = nil
	p, w := pantallaConDocumento(t, c, PanelCampos)
	defer w.Close()
	d := p.panel.camposP
	if d == nil || d.detectar == nil {
		t.Fatal("sin campos no se ofrece buscarlos")
	}
	if got := d.detectar.Texto; got != "Buscar campos en la página 1" {
		t.Errorf("el botón dice %q", got)
	}
	a := absoluta(d.detectar)
	cerca(t, "el botón x", a.X, 12)
	cerca(t, "el botón y", a.Y, 239)
	casiTexto(t, "el botón ancho", d.detectar.Size().Width, 178.109)
	cerca(t, "el botón alto", d.detectar.Size().Height, 30)

	d.propuestas = []Propuesta{
		{Tipo: "texto", Etiqueta: "Nombre y apellidos"},
		{Tipo: "casilla"},
		{Tipo: "firma", Etiqueta: "Firma del solicitante, con fecha y lugar de expedición"},
	}
	d.rehacer()
	w.Resize(fyne.NewSize(1280, 801))
	w.Resize(fyne.NewSize(1280, 800))
	acciones := map[string]*Accion{}
	var tipos []*ui.Rotulo
	todos(w.Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *Accion:
			acciones[x.Texto] = x
		case *ui.Rotulo:
			if x.Texto == "Texto" || x.Texto == "Casilla" || x.Texto == "Firma" {
				tipos = append(tipos, x)
			}
		}
	})
	if len(tipos) != 3 {
		t.Fatalf("hay %d filas de propuesta; tres en la web", len(tipos))
	}
	// El rótulo del tipo va en la fila con su `py-1`: la fila empieza 4 px más arriba.
	for i, y := range []float32{263, 291, 319} {
		cerca(t, "la fila "+tipos[i].Texto, absoluta(tipos[i]).Y-4, y)
	}
	casiTexto(t, "«Firma» x", absoluta(tipos[2]).X, 238.578)
	for _, b := range []struct {
		texto    string
		x, ancho float32
	}{{"Crear estos campos", 12, 132.297}, {"Cancelar", 152.297, 65.34375}} {
		x := acciones[b.texto]
		if x == nil {
			t.Fatalf("no está «%s»", b.texto)
		}
		casiTexto(t, b.texto+" x", absoluta(x).X, b.x)
		cerca(t, b.texto+" y", absoluta(x).Y, 351)
		casiTexto(t, b.texto+" ancho", x.Size().Width, b.ancho)
		cerca(t, b.texto+" alto", x.Size().Height, 30)
	}
}

// TestGuardarMandaSoloLoQueCambio: `op: rellenar` lleva los campos cuyo valor difiere
// del que trae el documento, y nada más; sin cambios, no hay nada que mandar.
func TestGuardarMandaSoloLoQueCambio(t *testing.T) {
	campos := documentoConCampos().Campos
	valores := map[string]string{"nif": "", "acepto": "Off", "provincia": "Sevilla", "notas": "Sin cambios", "firma1": ""}
	if got := cambiosDe(campos, valores, nil); !maps.Equal(got, map[string]string{"provincia": "Sevilla"}) {
		t.Errorf("se mandaría %v; solo cambió la provincia", got)
	}
	valores["provincia"] = ""
	if got := cambiosDe(campos, valores, nil); len(got) != 0 {
		t.Errorf("sin cambios se mandaría %v", got)
	}
}

// TestListaMultipleJuntaLasElegidasEnElOrdenDeLaLista: el valor que se manda es el
// que el motor lee y escribe, una opción por línea y en el orden de la lista, se
// marquen en el orden que se marquen.
func TestListaMultipleJuntaLasElegidasEnElOrdenDeLaLista(t *testing.T) {
	opciones := []string{"Castellano", "Frances", "Italiano"}
	v := conOpcionDeLista(opciones, "", "Italiano", true)
	v = conOpcionDeLista(opciones, v, "Castellano", true)
	if v != "Castellano\nItaliano" {
		t.Fatalf("valor = %q", v)
	}
	if v = conOpcionDeLista(opciones, v, "Castellano", false); v != "Italiano" {
		t.Fatalf("al desmarcar, valor = %q", v)
	}
	if v = conOpcionDeLista(opciones, v, "Italiano", false); v != "" {
		t.Fatalf("sin ninguna, valor = %q", v)
	}
}

// motorDeCampos finge `/pdf/form` con `op: detectar`: apunta qué se pidió y propone dos.
type motorDeCampos struct{ op, pagina string }

func (m *motorDeCampos) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(1 << 20)
	switch r.URL.Path {
	case "/api/v1/pdf/content":
		_, _ = io.WriteString(w, `{"paginas":[{"numero":1,"ancho":100,"alto":140,"caja":[0,0,100,140]},
			{"numero":2,"ancho":100,"alto":140,"caja":[0,0,100,140]}],"total":2}`)
	case "/api/v1/pdf/form":
		m.op, m.pagina = r.FormValue("op"), r.FormValue("pagina")
		_, _ = io.WriteString(w, `{"propuestas":[{"tipo":"texto","pagina":1,"rect":[1,2,3,4],"etiqueta":"DNI"},{"tipo":"casilla","pagina":1,"rect":[5,6,7,8]}]}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// TestDetectarPideLaPaginaQueSeMira: buscar manda `op: detectar` con la página que se
// está mirando, y lo que el motor propone se enseña con «Crear estos campos».
func TestDetectarPideLaPaginaQueSeMira(t *testing.T) {
	m := &motorDeCampos{}
	srv := httptest.NewServer(m)
	defer srv.Close()
	pdf := api.NewPDF(srv.URL, srv.URL, nil, nil)
	doc := &Documento{pdf: pdf, ruta: "/PDF/a.pdf", fichero: api.File{Name: "a.pdf"}, datos: []byte("%PDF-")}

	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	listo := make(chan struct{}, 8)
	p.trasRed = func() { listo <- struct{}{} }
	p.Abrir(doc)
	esperarRed(t, listo) // el contenido
	esperarRed(t, listo) // el primer lote, que el motor fingido no dibuja
	p.panel.Abrir(PanelCampos)
	p.panel.PaginaActual = 2
	p.panel.RefrescarActual()
	d := p.panel.camposP
	if d == nil || d.detectar == nil || d.detectar.Texto != "Buscar campos en la página 2" {
		t.Fatal("el botón no dice la página que se mira")
	}
	d.buscar()
	esperarRed(t, listo)
	for d.buscando {
		esperarRed(t, listo)
	}
	if m.op != "detectar" || m.pagina != "2" {
		t.Errorf("se pidió op=%q pagina=%q; tiene que ser detectar en la 2", m.op, m.pagina)
	}
	if len(d.propuestas) != 2 || d.propuestas[0].Etiqueta != "DNI" {
		t.Errorf("las propuestas son %+v", d.propuestas)
	}
}

// Restablecer hace lo mismo que la web (`restablecerCampos`) y que el motor: cada campo
// que alcanza la acción vuelve a su valor por defecto; firmas y botones, no.
func TestRestablecerVuelveALosValoresPorDefecto(t *testing.T) {
	campos := []Campo{
		{Nombre: "cliente.nombre", Tipo: "texto", PorDefecto: "Ana"},
		{Nombre: "notas", Tipo: "texto"},
		{Nombre: "acepto", Tipo: "casilla"},
		{Nombre: "firma", Tipo: "firma"},
		{Nombre: "borrar", Tipo: "boton"},
	}
	rellenos := map[string]string{"cliente.nombre": "Luis", "notas": "apunte", "acepto": "si", "firma": "Firmado", "borrar": "x"}
	con := func(cambios map[string]string) map[string]string {
		out := maps.Clone(rellenos)
		maps.Copy(out, cambios)
		return out
	}
	for _, c := range []struct {
		r      Restablecimiento
		quiero map[string]string
	}{
		{Restablecimiento{}, con(map[string]string{"cliente.nombre": "Ana", "notas": "", "acepto": ""})},
		{Restablecimiento{Campos: []string{"cliente", "acepto"}}, con(map[string]string{"cliente.nombre": "Ana", "acepto": ""})},
		{Restablecimiento{Campos: []string{"cliente"}, Excepto: true}, con(map[string]string{"notas": "", "acepto": ""})},
		{Restablecimiento{Campos: []string{"client"}}, rellenos},
	} {
		if got := restablecerCampos(campos, rellenos, c.r); !maps.Equal(got, c.quiero) {
			t.Errorf("%+v: quedó %v, quería %v", c.r, got, c.quiero)
		}
	}
	if rellenos["notas"] != "apunte" {
		t.Fatal("restablecer tocó el mapa de entrada")
	}
}

// TestElCampoAvisaDeLoQueElFormularioNoAdmite: debajo del campo, el ejemplo de lo que
// pide; al escribir algo que no encaja, el aviso y el borde de `aria-invalid`; y lo que
// el motor no admitió al guardar, con el aviso del propio impreso, hasta que se cambia.
func TestElCampoAvisaDeLoQueElFormularioNoAdmite(t *testing.T) {
	c := documentoDePrueba()
	dieciocho, noventaYNueve := 18.0, 99.0
	c.Campos = []Campo{
		{Nombre: "fecha", Tipo: "texto", Formato: &FormatoCampo{Clase: "fecha", Ejemplo: "31/12/2026", Admite: `^\D*(?:\d+\D+){2,2}\d+\D*$`}},
		{Nombre: "edad", Tipo: "texto", Valor: "5", Formato: &FormatoCampo{Minimo: &dieciocho, Maximo: &noventaYNueve}},
		{Nombre: "correo", Tipo: "texto"},
	}
	p, w := pantallaConDocumento(t, c, PanelCampos)
	defer w.Close()
	mirar := func() ([]*ui.Entrada, []string) {
		var entradas []*ui.Entrada
		var textos []string
		todos(p.panel.raiz, func(o fyne.CanvasObject) {
			switch x := o.(type) {
			case *ui.Entrada:
				entradas = append(entradas, x)
			case *ui.Parrafo:
				if x.Visible() && x.Escalon == tema.Texto2XS && x.Texto != "" {
					textos = append(textos, x.Texto)
				}
			}
		})
		if len(entradas) != 3 {
			t.Fatalf("hay %d campos de texto", len(entradas))
		}
		return entradas, textos
	}
	comprobar := func(que string, quiero []string, invalidas [3]bool) {
		t.Helper()
		entradas, textos := mirar()
		if !slices.Equal(textos, quiero) {
			t.Errorf("%s: debajo de los campos dice %q; quería %q", que, textos, quiero)
		}
		for i, e := range entradas {
			if e.Invalida != invalidas[i] {
				t.Errorf("%s: el campo %d tiene aria-invalid=%v", que, i, e.Invalida)
			}
		}
	}
	escribir := func(i int, texto string) {
		entradas, _ := mirar()
		fyne.DoAndWait(func() { entradas[i].PonerTexto(texto) })
	}

	// Lo que traía el documento no se comprueba: «5» no está entre 18 y 99, y nadie lo tocó.
	comprobar("al abrir", []string{"Por ejemplo: 31/12/2026"}, [3]bool{})
	escribir(0, "31/12")
	escribir(1, "17")
	comprobar("al escribir", []string{"No tiene el formato que pide el formulario.", "Tiene que estar entre 18 y 99."}, [3]bool{true, true, false})
	escribir(0, "31/12/2026")
	escribir(1, "18")
	comprobar("ya bien", []string{"Por ejemplo: 31/12/2026"}, [3]bool{})

	fyne.DoAndWait(func() {
		p.panel.respuestas().rechazar(campoRechazado(&api.Error{
			Status: http.StatusUnprocessableEntity,
			Body:   `{"code":"pdf_field_invalid","message":"x","params":{"field":"correo","alert":"Falta la arroba"}}`,
		}))
	})
	comprobar("al no admitirlo el motor", []string{"Por ejemplo: 31/12/2026", "Falta la arroba"}, [3]bool{false, false, true})
	escribir(2, "ana@example.com")
	comprobar("al cambiarlo", []string{"Por ejemplo: 31/12/2026"}, [3]bool{})
	if p.panel.respuestas().rechazo != nil {
		t.Error("el rechazo sigue en la pantalla después de cambiar el valor")
	}
}

// TestReparoDeValorEsElDeLaWeb: `reparoDeValor` de campos.ts, con el número leído como
// lo lee el motor.
func TestReparoDeValorEsElDeLaWeb(t *testing.T) {
	cero, diez := 0.0, 10.0
	for _, c := range []struct {
		f      *FormatoCampo
		valor  string
		quiero string
	}{
		{nil, "x", ""},
		{&FormatoCampo{Admite: `^\d+$`}, "", ""},
		{&FormatoCampo{Admite: `^\d+$`}, "12a", "formato"},
		{&FormatoCampo{Admite: `(`}, "x", ""},
		{&FormatoCampo{Minimo: &cero, Maximo: &diez}, "10,5", "rango"},
		{&FormatoCampo{Minimo: &cero, Maximo: &diez}, " 10 ", ""},
		{&FormatoCampo{Minimo: &cero, Maximo: &diez}, "abc", ""},
		{&FormatoCampo{Minimo: &cero, Maximo: &diez}, "1.000,5", ""},
		{&FormatoCampo{Minimo: &cero}, "-1", "minimo"},
		{&FormatoCampo{Maximo: &diez}, "1e3", "maximo"},
	} {
		if got := reparoDeValor(c.f, c.valor); got != c.quiero {
			t.Errorf("reparoDeValor(%+v, %q) = %q, quería %q", c.f, c.valor, got, c.quiero)
		}
	}
	if campoRechazado(&api.Error{Status: 400, Body: `{"code":"pdf_xfa_dynamic","params":{"field":"x"}}`}) != nil {
		t.Error("otro fallo señala un campo")
	}
}

// TestFirmarEnUnCampoDeFirma: pulsar «Firmar aquí» en un campo de firma vacío abre
// «Firmar» solo con certificado, dice lo que pide el campo, deja el motivo entre los del
// formulario y la certificación como la pide; lo que se manda lleva el campo. Ya firmado,
// el campo lo dice y no se ofrece firmar.
func TestFirmarEnUnCampoDeFirma(t *testing.T) {
	c := documentoDePrueba()
	pide := &FirmaDelCampo{Motivos: []string{"Conforme", "Con reservas"}, MotivoFijo: true, Certifica: 2, ExigeSello: true}
	c.Campos = []Campo{
		{Nombre: "cliente", Etiqueta: "Firma del cliente", Tipo: "firma", Pagina: 0, Rect: Rect{20, 20, 200, 80}, Firma: pide},
		{Nombre: "notario", Tipo: "firma", Pagina: 1, Firma: &FirmaDelCampo{Firmado: true}},
	}
	p, w := pantallaConDocumento(t, c, PanelCampos)
	defer w.Close()
	p.doc = &Documento{}
	var firmar []*Accion
	firmado := false
	todos(w.Content(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *Accion:
			if x.Texto == "Firmar aquí" {
				firmar = append(firmar, x)
			}
		case *ui.Parrafo:
			firmado = firmado || x.Texto == "Firmado"
		}
	})
	if len(firmar) != 1 || !firmado {
		t.Fatalf("«Firmar aquí» en el vacío y «Firmado» en el firmado: %d botones, firmado %v", len(firmar), firmado)
	}
	firmar[0].Tapped(nil)
	capa := w.Canvas().Overlays().Top()
	if capa == nil || p.dialogo == nil {
		t.Fatal("«Firmar aquí» no abre «Firmar»")
	}
	var objs []fyne.CanvasObject
	todos(capa, func(o fyne.CanvasObject) { objs = append(objs, o) })
	acc := accionesDe(objs)
	if len(acc["Con certificado"]) != 1 || len(acc["A mano"]) != 0 || len(acc["Con mi aplicación oficial"]) != 0 {
		t.Error("en un campo solo se firma con certificado")
	}
	var textos []string
	var motivos *ui.Selector
	var certificar *casillaNativa
	for _, o := range objs {
		switch x := o.(type) {
		case *ui.Parrafo:
			textos = append(textos, x.Texto)
		case *ui.Selector:
			motivos = x
		case *casillaNativa:
			if x.rotulo == "Bloquear el documento después de firmar" {
				certificar = x
			}
		}
	}
	for _, quiero := range []string{
		"Se firma en el campo «Firma del cliente» del documento, en su sitio y con su tamaño.",
		"Quien preparó el documento pide que esta firma lo certifique.",
		"Este campo exige un sello de tiempo: sin autoridad de sellado no se puede firmar.",
	} {
		if !slices.Contains(textos, quiero) {
			t.Errorf("falta «%s»", quiero)
		}
	}
	if motivos == nil || motivos.Elegida != 0 {
		t.Error("con motivo fijo, se elige entre los del formulario")
	}
	if certificar == nil || !certificar.marcada || !certificar.Inerte {
		t.Error("el campo pide certificar: la casilla lo enseña y no se toca")
	}

	d := nuevoDialogoFirmar(p.dialogo).enCampo(&c.Campos[0])
	d.pkcs12 = ficheroElegido{nombre: "yo.p12", datos: []byte("P12")}
	datos, _ := d.cambio().Datos.(map[string]any)
	if datos["Campo"] != "cliente" || datos["Motivo"] != "Conforme" || datos["Bloquear"] != true ||
		datos["Pagina"] != 0 || datos["Rect"] != (Rect{20, 20, 200, 80}) {
		t.Errorf("lo que se manda: %+v", datos)
	}
	if o := d.opcionesDeFirma(); o.Campo != "cliente" || !o.Bloquear {
		t.Errorf("con el certificado del sistema: %+v", o)
	}
	// Sin sello no se ofrece seguir donde el campo lo exige.
	d.sistema.selloCaido = true
	var botones []string
	todos(d.botonesSistema(), func(o fyne.CanvasObject) {
		if a, ok := o.(*Accion); ok {
			botones = append(botones, a.Texto)
		}
	})
	if slices.Contains(botones, "Firmar sin sello") || len(botones) != 1 {
		t.Errorf("con la autoridad caída en un campo que exige sello: %v", botones)
	}
}
