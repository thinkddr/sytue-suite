// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLasPaginasEscritasSeLeenComoEnLaWeb: el orden, las repeticiones y los rangos al
// revés se conservan; lo que no es del documento no cuenta, y un número enorme no cuelga.
func TestLasPaginasEscritasSeLeenComoEnLaWeb(t *testing.T) {
	for escritas, quiero := range map[string][]int{
		"":                nil,
		"1,3,5-8":         {1, 3, 5, 6, 7, 8},
		" 8-5 , 2":        {8, 7, 6, 5, 2},
		"3,3":             {3, 3},
		"9-12":            {9, 10},
		"0,11,x,-3,2-":    nil,
		"9-2000000000":    {9, 10},
		"2000000000-9,1":  {10, 9, 1},
		"2--4,1-2-3, ,10": {10},
	} {
		if got := expandirPaginas(escritas, 10); !slices.Equal(got, quiero) {
			t.Errorf("%q son %v; quiero %v", escritas, got, quiero)
		}
	}
	for _, c := range []struct {
		escritas string
		n        int
		quiero   string
	}{
		{"", 4, "4"}, {"4", 2, "4,2"}, {"4,2,", 1, "4,2,1"}, {"4,2,1", 2, "4,1"}, {"5-8", 6, "5,7,8"},
	} {
		if got := alternarPagina(c.escritas, c.n, 10); got != c.quiero {
			t.Errorf("pulsar la %d con %q deja %q; quiero %q", c.n, c.escritas, got, c.quiero)
		}
	}
	orden := []int{1, 2, 3, 4}
	if a, b := moverPagina(orden, 0, 2), moverPagina(orden, 3, 0); !slices.Equal(a, []int{2, 3, 1, 4}) || !slices.Equal(b, []int{4, 1, 2, 3}) {
		t.Errorf("mover deja %v y %v", a, b)
	}
	if got := moverPagina(orden, 1, 4); !slices.Equal(got, orden) {
		t.Errorf("mover fuera de la lista la cambia: %v", got)
	}
}

// TestElEncargoAlMotor: lo que se manda y la cuenta que se enseña antes de crear nada.
func TestElEncargoAlMotor(t *testing.T) {
	for _, c := range []struct {
		nombre string
		e      encargoPDF
		campos map[string]string // nil: aún no se puede pedir
		previa string
		vars   i18n.Vars
	}{
		{"sin páginas", encargoPDF{op: api.PDFExtraer, total: 5}, nil, "", nil},
		{
			"extraer conserva el orden",
			encargoPDF{op: api.PDFExtraer, paginas: "3,1", total: 5},
			map[string]string{"op": "extraer", "paginas": "3,1"},
			"pdf.preview.extraer",
			i18n.Vars{"count": 2, "total": 5},
		},
		{
			"reordenar parte del documento entero y se pide como extraer",
			encargoPDF{op: pdfReordenar, total: 3},
			map[string]string{"op": "extraer", "paginas": "1,2,3"},
			"pdf.preview.reordenar",
			i18n.Vars{"count": 3},
		},
		{
			"borrar dos veces la misma borra una",
			encargoPDF{op: api.PDFBorrar, paginas: "2,2", total: 5},
			map[string]string{"op": "borrar", "paginas": "2,2"},
			"pdf.preview.borrar",
			i18n.Vars{"count": 1, "resto": 4, "total": 5},
		},
		{
			"girar lleva los grados",
			encargoPDF{op: api.PDFRotar, paginas: "1", grados: 270, total: 5},
			map[string]string{"op": "rotar", "paginas": "1", "grados": "270"},
			"pdf.preview.rotar",
			i18n.Vars{"count": 1, "total": 5},
		},
		{
			"sin índice manda lo escrito y no cuenta",
			encargoPDF{op: api.PDFExtraer, paginas: "1-3"},
			map[string]string{"op": "extraer", "paginas": "1-3"},
			"", nil,
		},
		{"una marca de agua sin texto", encargoPDF{op: pdfMarcaAgua, texto: " ", total: 5}, nil, "pdf.preview.capa", i18n.Vars{"count": 5}},
		{
			"numerar tiene su formato",
			encargoPDF{op: pdfNumerar, paginas: "1", total: 5},
			map[string]string{"op": "numerar", "texto": ""},
			"pdf.preview.capa",
			i18n.Vars{"count": 5},
		},
		{
			"Bates",
			encargoPDF{op: pdfBates, texto: "ACME-", desde: " 7 ", digitos: "seis", total: 5},
			map[string]string{"op": "bates", "texto": "ACME-", "desde": "7", "digitos": ""},
			"pdf.preview.capa",
			i18n.Vars{"count": 5},
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if c.e.completo() != (c.campos != nil) {
				t.Fatalf("completo = %v", c.e.completo())
			}
			if got := c.e.campos(); c.campos != nil && !maps.Equal(got, c.campos) {
				t.Errorf("al motor va %v; quiero %v", got, c.campos)
			}
			if clave, vars := c.e.previa(); clave != c.previa || !maps.Equal(vars, c.vars) {
				t.Errorf("la previa es %q %v; quiero %q %v", clave, vars, c.previa, c.vars)
			}
		})
	}
}

// motorDePaginas es el motor de PDF de mentira: un documento de cuatro páginas, y lo último
// que se le ha pedido.
type motorDePaginas struct {
	campos  map[string]string
	entra   string
	rechaza bool
}

func (m *motorDePaginas) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.URL.Path == "/api/v1/pdf/content" {
			_, _ = io.WriteString(w, `{"total":4,"paginas":[{"numero":1,"extracto":"Portada"},{"numero":2,"extracto":""},{"numero":3,"extracto":"Anexo"},{"numero":4,"extracto":"Firmas"}]}`)
			return
		}
		if m.rechaza {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":"bad_request","message":"Page 9 does not exist."}`)
			return
		}
		m.campos = map[string]string{}
		for k, v := range r.MultipartForm.Value {
			m.campos[k] = v[0]
		}
		if f, _, err := r.FormFile("file"); err == nil {
			b, _ := io.ReadAll(f)
			m.entra = string(b)
		}
		_, _ = io.WriteString(w, "%PDF-nuevo")
	}))
	t.Cleanup(srv.Close)
	return srv
}

func pantallaConPDF(t *testing.T, m *motorDePaginas) (*Pantalla, *driveMemoria) {
	t.Helper()
	d := nuevoDriveMemoria(carpetaMem("c", "raiz", "Contratos"), ficheroMem("f", "raiz", "contrato.pdf", "%PDF-a"), ficheroMem("x", "raiz", "notas.txt", "X"))
	p := pantallaCon(t, d)
	p.ConPDF(api.NewPDF(m.servidor(t).URL, d.servidor(t).URL, sesionDoble{}, nil))
	return p, d
}

// TestOrganizarSoloSeOfreceEnUnPDF: ni en otro fichero, ni en una carpeta, ni sin red, ni
// sin quien procese el PDF.
func TestOrganizarSoloSeOfreceEnUnPDF(t *testing.T) {
	p, _ := pantallaConPDF(t, &motorDePaginas{})
	rotulo := p.tr.T("pdf.organize", nil)
	ofrece := func(id string, sinRed bool) bool {
		return slices.ContainsFunc(p.AccionesDe(p.elementoDePrueba(t, id), sinRed, false), func(a accionMenu) bool { return a.texto == rotulo })
	}
	if !ofrece("f", false) {
		t.Error("no se ofrece en un PDF")
	}
	if ofrece("x", false) || ofrece("c", false) || ofrece("f", true) {
		t.Error("se ofrece donde no se puede")
	}
	p.ConPDF(nil)
	if ofrece("f", false) {
		t.Error("se ofrece sin cliente de PDF")
	}
}

// TestReordenarUnPDFCreaOtroJuntoAlOriginal: el diálogo lee el índice, deja mover una
// página con la flecha del asa, con su botón y arrastrando, cuenta lo que va a salir y
// guarda el resultado como fichero nuevo.
func TestReordenarUnPDFCreaOtroJuntoAlOriginal(t *testing.T) {
	m := &motorDePaginas{}
	p, d := pantallaConPDF(t, m)
	o := p.pedirOrganizar(p.elementoDePrueba(t, "f"))
	if o == nil || o.total != 4 || len(o.elegibles) != 4 {
		t.Fatalf("el índice no llega: %+v", o)
	}
	if !o.crear.Inerte {
		t.Error("deja crear sin haber elegido páginas")
	}

	o.elegir(pdfReordenar)
	if o.crear.Inerte || !slices.Equal(o.orden.orden, []int{1, 2, 3, 4}) || !o.reordenables.Visible() {
		t.Fatalf("reordenar no parte del documento entero: %v", o.orden.orden)
	}
	o.orden.filas[0].asa.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	if got := o.escritas.Texto(); got != "2,3,4,1" {
		t.Fatalf("Fin sobre el asa de la primera deja %q", got)
	}
	o.orden.filas[2].subir.Tapped(nil)
	if got := o.escritas.Texto(); got != "2,4,3,1" {
		t.Fatalf("subir la tercera deja %q", got)
	}
	if o.orden.filas[1].rotulo.Texto != p.tr.T("pdf.pageN", i18n.Vars{"n": 4}) || o.orden.filas[1].extracto.Texto != "Firmas" {
		t.Errorf("la fila no se ha puesto al día: %q", o.orden.filas[1].rotulo.Texto)
	}
	// Arrastrar la última hasta la primera fila.
	arriba := fyne.CurrentApp().Driver().AbsolutePositionForObject(o.orden.columna).AddXY(5, 5)
	asa := o.orden.filas[3].asa
	asa.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{AbsolutePosition: arriba}})
	if !o.orden.filas[0].marcada {
		t.Error("no se ve dónde va a caer")
	}
	asa.DragEnd()
	if got := o.escritas.Texto(); got != "1,2,4,3" || o.orden.filas[0].marcada {
		t.Fatalf("arrastrar deja %q", got)
	}
	if quiero := p.tr.T("pdf.preview.reordenar", i18n.Vars{"count": 4}); o.resultado != quiero {
		t.Errorf("la línea del resultado es %q", o.resultado)
	}

	o.enviar()
	if m.campos["op"] != api.PDFExtraer || m.campos["paginas"] != "1,2,4,3" || m.entra != "%PDF-a" {
		t.Errorf("al motor llega %v con %q", m.campos, m.entra)
	}
	nuevo := "contrato (" + p.tr.T("pdf.name.reordenar", nil) + ").pdf"
	igualArbol(t, d, "Contratos/", "contrato.pdf=%PDF-a", nuevo+"=%PDF-nuevo", "notas.txt=X")
	if o.d.Abierto() {
		t.Error("el diálogo no se cierra")
	}
	if a := ultimoAviso(p); a.Tono != ui.AvisoExito || a.Titulo != p.tr.T("pdf.done", i18n.Vars{"name": nuevo}) ||
		a.Descripcion != p.tr.T("pdf.doneWhere", i18n.Vars{"name": "contrato.pdf"}) {
		t.Errorf("el aviso es %+v", a)
	}
}

// TestElegirPaginasPulsandolas: pulsar marca y desmarca en el orden en que se pulsa, y lo
// elegido sirve para la operación siguiente. Si el motor lo rechaza, se dice y el diálogo
// sigue abierto con lo escrito.
func TestElegirPaginasPulsandolas(t *testing.T) {
	m := &motorDePaginas{rechaza: true}
	p, d := pantallaConPDF(t, m)
	o := p.pedirOrganizar(p.elementoDePrueba(t, "f"))
	pulsar := func(n int) {
		for _, x := range o.elegibles[n-1].caja.Objects {
			if f, ok := x.(*ui.FilaPulsable); ok {
				f.Tapped(nil)
			}
		}
	}
	pulsar(3)
	pulsar(1)
	pulsar(4)
	pulsar(1)
	if got := o.escritas.Texto(); got != "3,4" || !o.elegibles[2].marcada || o.elegibles[0].marcada {
		t.Fatalf("pulsar 3, 1, 4 y 1 deja %q", got)
	}
	o.elegir(api.PDFRotar)
	if o.reordenables.Visible() && slices.Contains(o.campos.Objects, fyne.CanvasObject(o.reordenables)) {
		t.Error("girar ofrece un orden que no hace nada")
	}
	o.enviar()
	if a := ultimoAviso(p); a.Tono != ui.AvisoPeligro || a.Titulo != p.tr.T("pdf.failed", nil) || !strings.Contains(a.Descripcion, "Page 9") {
		t.Errorf("el rechazo se cuenta como %+v", a)
	}
	if !o.d.Abierto() || o.escritas.Texto() != "3,4" || o.crear.Cargando || len(o.datos) == 0 {
		t.Error("tras un rechazo no se puede volver a intentar")
	}
	igualArbol(t, d, "Contratos/", "contrato.pdf=%PDF-a", "notas.txt=X")
}
