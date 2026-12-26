// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Lo que hace un botón se lee, y lo que no es de aquí se dice.
func TestLeerLoQueHaceUnBoton(t *testing.T) {
	boton := func(accion string) string {
		return `<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (b) /Rect [10 140 80 160] /MK << /CA (Vale) >> ` + accion + ` >>`
	}
	web := AccionDeBoton{Hace: "web", AdondeLleva: AdondeLleva{URL: "https://example.org/a", Destino: -1}}
	otros := []string{
		`<< /FT /Tx /T (cliente) /Kids [7 0 R 8 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /T (nombre) /Rect [10 10 80 30] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /T (nif) /Rect [10 40 80 60] >>`,
		`<< /FT /Tx /T (uno) /Kids [10 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 9 0 R /Rect [10 70 80 90] >>`,
		`<< /FT /Tx /T (dos) /Kids [12 0 R 13 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 11 0 R /Rect [10 100 80 120] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 11 0 R /Rect [100 100 180 120] >>`,
		`<< /Type /Annot /Subtype /Circle /T (Ana) /Rect [200 100 280 120] >>`, // /T es quien lo puso
	}
	oculta := func(hace string, muestra, oculta []string) AccionDeBoton {
		return AccionDeBoton{Hace: hace, Muestra: muestra, Oculta: oculta}
	}
	for escrita, quiero := range map[string]AccionDeBoton{
		``:                                  {},
		`/AA << /E << /S /JavaScript >> >>`: {}, // al pasar por encima no es pulsarlo
		`/A << /S /ResetForm >>`:            {Hace: "restablecer"},
		`/AA << /U << /S /URI /URI (https://example.org/a) >> >>`:                              web,
		`/AA << /D << /S /URI /URI (https://example.org/a) >> >>`:                              web,
		`/A << /S /GoTo /D [3 0 R /Fit] >>`:                                                    {Hace: "pagina"},
		`/A << /S /GoTo /D (nada) >>`:                                                          {Hace: "otra"},
		`/A << /S /URI /URI (javascript:alert\(1\)) >>`:                                        {Hace: "otra"},
		`/A << /S /JavaScript /JS (print\(\)) >>`:                                              {Hace: "otra"},
		`/A << /S /ResetForm /Next << /S /JavaScript /JS (print\(\)) >> >>`:                    {Hace: "otra"},
		`/A << /S /ResetForm >> /AA << /U << /S /URI /URI (https://example.org/a) >> >>`:       {Hace: "otra"},
		`/A << /S /URI /URI (https://example.org/a) >> /AA << /X << /S /Named /N /Print >> >>`: web,
		`/A << /S /Named /N /NextPage >>`:                                                      {Hace: "siguiente"},
		`/A << /S /Named /N /PrevPage >>`:                                                      {Hace: "anterior"},
		`/A << /S /Named /N /FirstPage >>`:                                                     {Hace: "primera"},
		`/A << /S /Named /N /LastPage >>`:                                                      {Hace: "ultima"},
		`/AA << /U << /S /Named /N /Print >> >>`:                                               {Hace: "imprimir"},
		`/A << /S /Named /N /SaveAs >>`:                                                        {Hace: "otra"},
		`/A << /S /Named >>`:                                                                   {Hace: "otra"},
		// /T es un nombre, un campo, su único sitio o una lista de ellos, y sin /H se oculta.
		`/A << /S /Hide /T (cliente) >>`:                                                              oculta("ocultar", nil, []string{"cliente.nif", "cliente.nombre"}),
		`/A << /S /Hide /T 7 0 R /H true >>`:                                                          oculta("ocultar", nil, []string{"cliente.nombre"}),
		`/A << /S /Hide /T [6 0 R 10 0 R (dos)] /H false >>`:                                          oculta("ocultar", []string{"cliente.nif", "cliente.nombre", "dos", "uno"}, nil),
		`/A << /S /Hide /T 14 0 R >>`:                                                                 {Hace: "otra"},
		`/A << /S /Hide /T [(uno) 14 0 R] >>`:                                                         oculta("otra", nil, []string{"uno"}),
		`/A << /S /Hide /T 12 0 R >>`:                                                                 {Hace: "otra"}, // de los dos sitios, uno
		`/A << /S /Hide /T [(uno) (nadie)] >>`:                                                        oculta("ocultar", nil, []string{"uno"}),
		`/A << /S /Hide /T (cliente) /Next << /S /Hide /T (cliente.nif) /H false >> >>`:               oculta("ocultar", []string{"cliente.nif"}, []string{"cliente.nombre"}),
		`/A << /S /Hide /T (cliente.nif) /Next << /S /Hide /T (cliente) /H false >> >>`:               oculta("ocultar", []string{"cliente.nif", "cliente.nombre"}, nil),
		`/A << /S /Hide /T (nadie) >>`:                                                                {Hace: "otra"},
		`/A << /S /Hide /T [] >>`:                                                                     {Hace: "otra"},
		`/A << /S /Hide >>`:                                                                           {Hace: "otra"},
		`/A << /S /Hide /T (uno) /Next << /S /Hide /T (dos) /H false >> >>`:                           oculta("ocultar", []string{"dos"}, []string{"uno"}),
		`/A << /S /Hide /T [(uno) (dos)] /Next << /S /Hide /T (dos) /H false >> >>`:                   oculta("ocultar", []string{"dos"}, []string{"uno"}),
		`/A << /S /JavaScript /JS (print\(\)) /Next [<< /S /Hide /T (uno) >> << /S /ResetForm >>] >>`: oculta("otra", nil, []string{"uno"}),
		`/A << /S /Hide /T (uno) >> /AA << /D << /S /Hide /T (dos) /H false >> >>`:                    oculta("ocultar", []string{"dos"}, []string{"uno"}),
	} {
		c := campoDe(t, reabrir(t, formularioDe(t, append([]string{boton(escrita)}, otros...)...)), "b")
		got := AccionDeBoton{}
		if c.Sitios[0].Accion != nil {
			got = *c.Sitios[0].Accion
		}
		if !reflect.DeepEqual(got, quiero) || *c.Sitios[0].Rotulo != "Vale" {
			t.Errorf("%s se lee %+v, con %q", escrita, got, *c.Sitios[0].Rotulo)
		}
	}
}

// formularioDe es una hoja con esos campos, uno por objeto a partir del 5.
func formularioDe(t *testing.T, campos ...string) []byte {
	t.Helper()
	return formularioEn(t, "", campos...)
}

// formularioEn es formularioDe con eso más en el diccionario de la hoja.
func formularioEn(t *testing.T, pagina string, campos ...string) []byte {
	t.Helper()
	var refs strings.Builder
	for i := range campos {
		fmt.Fprintf(&refs, "%d 0 R ", 5+i)
	}
	return pdfMinimo(t, `<< /Size 99 /Root 1 0 R >>`, append([]string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [` + refs.String() + `] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R /Annots [` + refs.String() + `] ` + pagina + ` >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
	}, campos...))
}

// El texto y la acción se cambian; la de pasar por encima se queda, y la que había no.
func TestCambiarUnBoton(t *testing.T) {
	doc := reabrir(t, formularioDe(t,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (b) /Rect [10 140 80 160] /MK << /CA (Vale) /BG [1 1 0] >> `+
			`/A << /S /ResetForm >> /AA << /E << /S /Named /N /Print >> /U << /S /Named /N /Print >> /D << /S /Named /N /Print >> >> /AP << /N 6 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 70 20] /Length 0 >>\nstream\n\nendstream"))
	for _, x := range []struct {
		pide, queda AccionDeBoton
		tipo        pdfName
	}{
		{AccionDeBoton{Hace: "restablecer"}, AccionDeBoton{Hace: "restablecer"}, "ResetForm"},
		{
			AccionDeBoton{Hace: "web", AdondeLleva: AdondeLleva{URL: "www.example.org"}},
			AccionDeBoton{Hace: "web", AdondeLleva: AdondeLleva{URL: "https://www.example.org", Destino: -1}},
			"URI",
		},
		{
			AccionDeBoton{Hace: "web", AdondeLleva: AdondeLleva{URL: "ana@example.org"}},
			AccionDeBoton{Hace: "web", AdondeLleva: AdondeLleva{URL: "mailto:ana@example.org", Destino: -1}},
			"URI",
		},
		{AccionDeBoton{Hace: "pagina", AdondeLleva: AdondeLleva{URL: "no se mira"}}, AccionDeBoton{Hace: "pagina"}, "GoTo"},
		{AccionDeBoton{Hace: "imprimir"}, AccionDeBoton{Hace: "imprimir"}, "Named"},
		{AccionDeBoton{Hace: "ultima", Oculta: []string{"b"}}, AccionDeBoton{Hace: "ultima"}, "Named"},
		{AccionDeBoton{Hace: "ocultar", Oculta: []string{"b"}}, AccionDeBoton{Hace: "ocultar", Oculta: []string{"b"}}, "Hide"},
		{AccionDeBoton{Hace: "ocultar", Muestra: []string{"b"}}, AccionDeBoton{Hace: "ocultar", Muestra: []string{"b"}}, "Hide"},
	} {
		con := cambiarCampos(t, doc, CampoCambiado{Nombre: "b", Rotulo: ptr("Un texto"), Accion: &x.pide})
		s := campoDe(t, con, "b").Sitios[0]
		if s.Accion == nil || !reflect.DeepEqual(*s.Accion, x.queda) || *s.Rotulo != "Un texto" || s.Fondo != "#ffff00" {
			t.Errorf("%+v queda %+v", x.pide, s)
		}
		dict := objetoDeCampo(t, con, "b")
		a, _ := con.resolver(dict["A"]).(pdfDict)
		aa, _ := con.resolver(dict["AA"]).(pdfDict)
		if a["S"] != x.tipo || aa["E"] == nil || aa["U"] != nil || aa["D"] != nil || dict["Dest"] != nil || dict["Contents"] != nil {
			t.Errorf("%+v se escribe %v", x.pide, dict)
		}
		if !seLeeEnLaHoja(t, con, "Un texto") {
			t.Errorf("no se dibuja: %+v", s)
		}
	}
	sin := cambiarCampos(t, doc, CampoCambiado{Nombre: "b", Accion: &AccionDeBoton{}})
	if s := campoDe(t, sin, "b").Sitios[0]; s.Accion != nil || *s.Rotulo != "Vale" {
		t.Errorf("sin acción queda %+v", s)
	}
	for _, a := range []AccionDeBoton{
		{Hace: "otra"},
		{Hace: "web"},
		{Hace: "web", AdondeLleva: AdondeLleva{URL: "file:///etc/passwd"}},
		{Hace: "web", AdondeLleva: AdondeLleva{URL: "javascript:alert(1)"}},
		{Hace: "pagina", AdondeLleva: AdondeLleva{Destino: 1}},
		{Hace: "ocultar"},
		{Hace: "ocultar", Muestra: []string{"b"}, Oculta: []string{"nadie"}},
		{Hace: "ocultar", Muestra: []string{"nadie"}},
	} {
		if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "b", Accion: &a}}); err == nil {
			t.Errorf("%+v tenía que fallar", a)
		}
	}
	if _, err := CambiarCamposPDF(formularioDeSitios(t), []CampoCambiado{{Nombre: "nombre", Rotulo: ptr("x")}}); err == nil {
		t.Error("un campo de texto no tiene rótulo")
	}
}

// Cada sitio de un botón es suyo; sin decir cuál, se cambian todos.
func TestLosSitiosDeUnBoton(t *testing.T) {
	doc := reabrir(t, pdfMinimo(t, `<< /Size 99 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /DA (/Helv 10 Tf 0 g) /Fields [5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R /Annots [6 0 R 7 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /FT /Btn /Ff 65536 /T (b) /Kids [6 0 R 7 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [10 140 80 160] /MK << /CA (Uno) >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [10 100 80 120] /MK << /CA (Dos) >> /A << /S /ResetForm >> >>`,
	}))
	ver := func(d *PDFDoc) (out [2]string) {
		for i, s := range campoDe(t, d, "b").Sitios {
			if out[i] = *s.Rotulo; s.Accion != nil {
				out[i] += " " + s.Accion.Hace
			}
		}
		return out
	}
	if got := ver(doc); got != [2]string{"Uno", "Dos restablecer"} {
		t.Fatalf("se lee %q", got)
	}
	if a := objetoDeCampo(t, cambiarCampos(t, reabrir(t, formularioDe(t,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (b) /Rect [10 140 80 160] /AA << /U << /S /ResetForm >> >> >>`)),
		CampoCambiado{Nombre: "b", Accion: &AccionDeBoton{}}), "b"); a["AA"] != nil {
		t.Errorf("queda un /AA vacío: %v", a)
	}
	pagina := &AccionDeBoton{Hace: "pagina"}
	if got := ver(cambiarCampos(t, doc, CampoCambiado{Nombre: "b", Sitio: ptr(0), Rotulo: ptr("Tres"), Accion: pagina})); got != [2]string{"Tres pagina", "Dos restablecer"} {
		t.Errorf("con sitio, %q", got)
	}
	if got := ver(cambiarCampos(t, doc, CampoCambiado{Nombre: "b", Rotulo: ptr("Tres"), Accion: pagina})); got != [2]string{"Tres pagina", "Tres pagina"} {
		t.Errorf("sin sitio, %q", got)
	}
}

// El texto de un botón que enseña una imagen no se vería: no se ofrece ni se cambia.
func TestUnBotonConImagenNoTieneTexto(t *testing.T) {
	for _, x := range [][2]string{
		{`/TP 1 /I 6 0 R`, ``},
		{``, `/Resources << /XObject << /Im0 7 0 R >> >>`}, // la imagen, solo en el dibujo
	} {
		doc := reabrir(t, formularioDe(t,
			`<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (b) /Rect [10 140 80 160] /MK << /CA (Vale) `+x[0]+` >> /AP << /N 6 0 R >> >>`,
			"<< /Type /XObject /Subtype /Form /BBox [0 0 70 20] /Length 0 "+x[1]+" >>\nstream\n\nendstream",
			"<< /Type /XObject /Subtype /Form /BBox [0 0 70 20] /Length 0 >>\nstream\n\nendstream"))
		if s := campoDe(t, doc, "b").Sitios[0]; s.Rotulo != nil {
			t.Errorf("rótulo = %q", *s.Rotulo)
		}
		if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "b", Rotulo: ptr("Otro")}}); err == nil {
			t.Error("cambia un texto que no se ve")
		}
		cambiarCampos(t, doc, CampoCambiado{Nombre: "b", Accion: &AccionDeBoton{Hace: "restablecer"}})
	}
}

// El valor por defecto se escribe como lo lee «Restablecer», y el campo que enseñaba el de
// antes enseña el nuevo.
func TestCambiarElValorPorDefecto(t *testing.T) {
	doc := reabrir(t, formularioConDefectos(t))
	quiero := map[string][2]string{ // nombre: por defecto y valor
		"cliente.nombre": {"Eva", "Luis"},
		"notas":          {"nada", "apunte"},
		"acepto":         {"Yes", "Yes"},
		"talla":          {"M", "M"},
		"sabores":        {"Fresa", "Fresa"},
	}
	cambios := make([]CampoCambiado, 0, len(quiero))
	for nombre, x := range quiero {
		cambios = append(cambios, CampoCambiado{Nombre: nombre, PorDefecto: &x[0]})
	}
	con := cambiarCampos(t, doc, cambios...)
	for nombre, x := range quiero {
		if c := campoDe(t, con, nombre); c.PorDefecto != x[0] || c.Valor != x[1] {
			t.Errorf("%s = %q, por defecto %q", nombre, c.Valor, c.PorDefecto)
		}
	}
	out, err := RestablecerFormularioPDF(con, Restablecimiento{})
	if err != nil {
		t.Fatal(err)
	}
	con = abrir(t, out)
	for nombre, x := range quiero {
		if c := campoDe(t, con, nombre); c.Valor != x[0] {
			t.Errorf("al restablecer, %s = %q", nombre, c.Valor)
		}
	}
	// Ahora todos enseñan el suyo: el nuevo se ve, y sin ninguno se quedan vacíos.
	sin := cambiarCampos(t, con, CampoCambiado{Nombre: "notas", PorDefecto: ptr("Otra cosa")},
		CampoCambiado{Nombre: "notas", NuevoNombre: ptr("apuntes")},
		CampoCambiado{Nombre: "cliente.nombre", PorDefecto: ptr("Sol")}, CampoCambiado{Nombre: "cliente.nombre", Borrar: true},
		CampoCambiado{Nombre: "acepto", PorDefecto: ptr("")}, CampoCambiado{Nombre: "talla", PorDefecto: ptr("")},
		CampoCambiado{Nombre: "sabores", PorDefecto: ptr("")})
	if c := campoDe(t, sin, "apuntes"); c.Valor != "Otra cosa" || !seLeeEnLaHoja(t, sin, "Otra cosa") {
		t.Errorf("apuntes = %q", c.Valor)
	}
	if solo := cambiarCampos(t, con, CampoCambiado{Nombre: "notas", PorDefecto: ptr("a")}, CampoCambiado{Nombre: "notas", Borrar: true}); hayCampo(solo, "notas") {
		t.Error("cambiado y borrado a la vez, sigue ahí")
	}
	for _, nombre := range []string{"acepto", "talla", "sabores"} {
		c := campoDe(t, sin, nombre)
		if objetoDeCampo(t, sin, nombre)["DV"] != nil || c.marca(c.Valor) && nombre != "sabores" || nombre == "sabores" && c.Valor != "" {
			t.Errorf("%s = %q, /DV %v", nombre, c.Valor, objetoDeCampo(t, sin, nombre)["DV"])
		}
	}
}

// La opción que cambia de nombre y se marca de entrada a la vez se dice con el de antes.
func TestPorDefectoYOtroNombreDeOpcion(t *testing.T) {
	variado := rellenarVariado(t, map[string]string{"nif": "1"})
	for nombre, antes := range map[string]string{"sexo": "1", "pago": "Efectivo"} {
		doc := cambiarCampos(t, variado, CampoCambiado{Nombre: nombre, Sitio: ptr(1), Opcion: ptr(" Otra "), PorDefecto: &antes})
		if c := campoDe(t, doc, nombre); c.PorDefecto != "Otra" || c.Valor != "Otra" || !c.Sitios[1].Marcado {
			t.Errorf("%s = %q, por defecto %q", nombre, c.Valor, c.PorDefecto)
		}
	}
}

func TestUnValorPorDefectoQueNoVale(t *testing.T) {
	doc := reabrir(t, formularioConReglas(t))
	var rechazo *CampoRechazado
	if _, err := CambiarCamposPDF(doc, []CampoCambiado{{Nombre: "importe", PorDefecto: ptr("doce")}}); !errors.As(err, &rechazo) {
		t.Errorf("doce euros: %v", err)
	}
	// Con el formato que se le pone a la vez.
	con := cambiarCampos(t, doc, CampoCambiado{Nombre: "importe", Formato: &FormatoPuesto{}, PorDefecto: ptr("doce")})
	if v := campoDe(t, con, "importe").PorDefecto; v != "doce" {
		t.Errorf("sin formato, %q", v)
	}
	variado := rellenarVariado(t, map[string]string{"nif": "1"})
	if _, err := CambiarCamposPDF(variado, []CampoCambiado{{Nombre: "nif", PorDefecto: ptr("0123456789")}}); !errors.Is(err, ErrLargoDeCampo) {
		t.Errorf("diez letras en nueve casillas: %v", err)
	}
	for _, nombre := range []string{"pais", "sexo", "idiomas"} {
		if _, err := CambiarCamposPDF(variado, []CampoCambiado{{Nombre: nombre, PorDefecto: ptr("Marte")}}); err == nil {
			t.Errorf("%s: vale una opción que no está", nombre)
		}
	}
	if c := campoDe(t, cambiarCampos(t, variado, CampoCambiado{Nombre: "pais", PorDefecto: ptr("Francia")}), "pais"); c.PorDefecto != "Francia" || c.Valor != "Italia" {
		t.Errorf("pais = %q, por defecto %q", c.Valor, c.PorDefecto)
	}
	boton := reabrir(t, formularioDe(t, `<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 65536 /T (b) /Rect [10 140 80 160] >>`))
	if _, err := CambiarCamposPDF(boton, []CampoCambiado{{Nombre: "b", PorDefecto: ptr("x")}}); err == nil {
		t.Error("un botón no tiene valor")
	}
	// Tampoco vale cuando el campo enseña otra cosa y no se va a ver.
	lleno := cambiarCampos(t, con, CampoCambiado{Nombre: "importe", PorDefecto: ptr("")})
	out, err := RellenarFormularioPDF(lleno, map[string]string{"importe": "5"})
	if err != nil {
		t.Fatal(err)
	}
	numero := cambiarCampos(t, abrir(t, out), CampoCambiado{Nombre: "importe", Formato: &FormatoPuesto{Clase: "numero"}})
	if _, err := CambiarCamposPDF(numero, []CampoCambiado{{Nombre: "importe", PorDefecto: ptr("doce")}}); !errors.As(err, &rechazo) {
		t.Errorf("doce, con un 5 puesto: %v", err)
	}
	// En un desplegable en el que se escribe vale lo que no está en la lista.
	libre := reabrir(t, formularioDe(t, `<< /Type /Annot /Subtype /Widget /FT /Ch /Ff 393216 /T (d) /Opt [(Uno)] /V (Uno) /Rect [10 140 80 160] >>`))
	if c := campoDe(t, cambiarCampos(t, libre, CampoCambiado{Nombre: "d", PorDefecto: ptr("Otro")}), "d"); c.PorDefecto != "Otro" || c.Valor != "Uno" {
		t.Errorf("d = %q, por defecto %q", c.Valor, c.PorDefecto)
	}
	// Un total no se cambia por su valor por defecto.
	suma := CuentaDeCampo{Operacion: "suma", Campos: []string{"nif"}}
	total := cambiarCampos(t, variado, CampoCambiado{Nombre: "importe", Cuenta: &suma, PorDefecto: ptr("7")})
	if c := campoDe(t, total, "importe"); c.Valor != "1" || c.PorDefecto != "7" || !reflect.DeepEqual(c.Cuenta, &suma) {
		t.Errorf("importe = %q", c.Valor)
	}
}
