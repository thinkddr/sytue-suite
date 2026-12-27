// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las etiquetas JSON de este fichero son las del informe que contesta el motor
// (`/pdf/verify`, `domain.FirmaVerificada`), no las de la casa: ver el aviso de api.go.
//
//nolint:tagliatelle // las etiquetas son las del motor, no nuestras
package certipdf

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
La VERIFICACIÓN de las firmas del panel «Firmas» (`Firmas` y `FirmaVerificadaFicha` de
`pdf/Paneles.tsx`, y `pdf/verificacion.ts`).

TODO el juicio —integridad, cambios posteriores, sello de tiempo, cadena contra las
anclas del despliegue, la lista de confianza de la UE o las raíces del sistema— es del
motor (`apps/nucleo/pdf/pdfverificar.go`, `pdfconfianza.go`).
Aquí solo se traduce a claves del catálogo y a un tono, como en la web, para que una
firma que falla no se pinte nunca igual que una que no se sabe comprobar.

Lo que NO hace el motor, y la pantalla dice siempre debajo del informe (`pdf.verify.
revocation`): consultar si un certificado ha sido revocado (OCSP, CRL).

Verificar cuesta —cada firma resume el fichero entero y compara las revisiones—, así que
es un botón y no algo que corra al abrir el panel.
*/

// Veredicto es el de una firma, tal y como lo da el motor (`Veredicto*` de dominio).
type Veredicto string

// Los cuatro veredictos.
const (
	VeredictoValida        Veredicto = "valida"
	VeredictoIndeterminada Veredicto = "indeterminada"
	VeredictoModificada    Veredicto = "modificada"
	VeredictoInvalida      Veredicto = "invalida"
)

// CertificadoLeido es un certificado del informe.
type CertificadoLeido struct {
	Sujeto       string `json:"sujeto"`
	Organizacion string `json:"organizacion,omitempty"`
	Emisor       string `json:"emisor"`
	Serie        string `json:"serie"`
	Desde        string `json:"desde"`
	Hasta        string `json:"hasta"`
	Cualificado  bool   `json:"cualificado,omitempty"`
	// DispositivoSeguro es que la clave vive en un dispositivo seguro de creación.
	DispositivoSeguro bool `json:"dispositivo_seguro,omitempty"`
}

// FuenteConfianza es quién respalda una cadena de confianza (ADR 0094): las anclas
// configuradas («anclas»), la lista de confianza de la UE («lista_ue», con país, prestador
// y servicio) o el almacén del sistema («sistema»).
type FuenteConfianza struct {
	Tipo      string `json:"tipo"`
	Pais      string `json:"pais,omitempty"`
	Prestador string `json:"prestador,omitempty"`
	Servicio  string `json:"servicio,omitempty"`
	// Copia es de cuándo es la copia de la lista nacional que lo dice.
	Copia         string `json:"copia,omitempty"`
	CopiaCaducada bool   `json:"copia_caducada,omitempty"`
}

// EstadoListaUE es lo que el informe dice de la lista de la UE si está activada; sin
// ella, no viene.
type EstadoListaUE struct {
	// Disponible falso: activada, pero sin ninguna copia verificada todavía; no se usó.
	Disponible bool   `json:"disponible"`
	Copia      string `json:"copia,omitempty"`
	// DeCache: la copia es la última guardada, porque esta vez no se pudo renovar.
	DeCache  bool `json:"de_cache,omitempty"`
	Caducada bool `json:"caducada,omitempty"`
	Paises   int  `json:"paises,omitempty"`
	// Fuera son los países cuya lista no se pudo verificar.
	Fuera []string `json:"fuera,omitempty"`
}

// SelloLeido es el sello de tiempo (RFC 3161) de una firma.
type SelloLeido struct {
	Fecha     string `json:"fecha,omitempty"`
	Autoridad string `json:"autoridad,omitempty"`
	Integro   bool   `json:"integro"`
	// Confianza es «confiable», «no_confiable» o «sin_anclas»; Fuente, quién respalda a
	// la autoridad si es de confianza.
	Confianza string           `json:"confianza"`
	Fuente    *FuenteConfianza `json:"fuente,omitempty"`
}

// CambiosPosteriores es lo que se añadió al fichero DESPUÉS de firmar.
type CambiosPosteriores struct {
	BytesFirmados int `json:"bytes_firmados"`
	BytesTotales  int `json:"bytes_totales"`
	Revisiones    int `json:"revisiones"`
	// Alcance es «ninguno», «permitidos» (otras firmas, datos de validación), «formulario»
	// (solo se rellenaron campos, que la firma permite) u «otros».
	Alcance string `json:"alcance"`
	Paginas []int  `json:"paginas,omitempty"`
	Objetos int    `json:"objetos,omitempty"`
	// Comentarios son las páginas con comentarios añadidos, cambiados o quitados que una
	// certificación /P 3 permite: no cambian el veredicto, pero lo que se ve ya no es solo
	// lo certificado.
	Comentarios []int `json:"comentarios,omitempty"`
}

// FirmaVerificada es una firma con su veredicto y lo que se comprobó. Lleva lo que la
// firma declara ([FirmaLeida]) y, además, lo que el motor verificó.
type FirmaVerificada struct {
	FirmaLeida
	Tipo      string             `json:"tipo"`
	Veredicto Veredicto          `json:"veredicto"`
	Motivos   []string           `json:"motivos,omitempty"`
	Integra   bool               `json:"integra"`
	Firmante  *CertificadoLeido  `json:"firmante,omitempty"`
	Cadena    []CertificadoLeido `json:"cadena,omitempty"`
	// Confianza es la de la cadena; FuenteConfianza, quién la respalda si es de
	// confianza; Nivel, «cualificada» si la lista de la UE la respalda como tal.
	Confianza       string             `json:"confianza"`
	FuenteConfianza *FuenteConfianza   `json:"fuente_confianza,omitempty"`
	Nivel           string             `json:"nivel,omitempty"`
	HoraReferencia  string             `json:"hora_referencia,omitempty"`
	Sello           *SelloLeido        `json:"sello,omitempty"`
	Cambios         CambiosPosteriores `json:"cambios"`
	Certificacion   int                `json:"certificacion,omitempty"`
	// Revocacion es lo que dicen los datos de revocación, incrustados o preguntados en
	// línea («vigente» o «revocado»); vacío si no hay ninguno que decida.
	Revocacion      string `json:"revocacion,omitempty"`
	RevocacionFecha string `json:"revocacion_fecha,omitempty"`
	// RevocacionOrigen es de dónde sale Revocacion: «incrustada» (el PDF) o «en_linea»
	// (la consulta al emisor, ADR 0093). RevocacionFuente es «ocsp» o «crl».
	RevocacionOrigen string `json:"revocacion_origen,omitempty"`
	RevocacionFuente string `json:"revocacion_fuente,omitempty"`
	// RevocacionMotivo es el motivo de una baja (RFC 5280 §5.3.1); vacío si no lo dice.
	RevocacionMotivo string `json:"revocacion_motivo,omitempty"`
	// RevocacionNoComprobada es, con la consulta en línea encendida, por qué no decidió.
	// No cambia el veredicto.
	RevocacionNoComprobada string `json:"revocacion_no_comprobada,omitempty"`
}

// InformeVerificacion es la respuesta de `/pdf/verify`.
type InformeVerificacion struct {
	Firmas []FirmaVerificada `json:"firmas"`
	// Anclas es falso cuando el despliegue no tiene en quién confiar: la identidad no
	// se juzga, y la pantalla lo dice.
	Anclas bool `json:"anclas"`
	// RevocacionEnLinea es si la revocación que el PDF no trae se pregunta en línea
	// (ADR 0093). Falso en un motor que aún no lo sabe hacer: entonces no se pregunta.
	RevocacionEnLinea bool           `json:"revocacion_en_linea,omitempty"`
	ListaUE           *EstadoListaUE `json:"lista_ue,omitempty"`
}

// Verificar es `op: verificar`: el informe de cada firma del documento abierto.
func (d *Documento) Verificar(ctx context.Context) (InformeVerificacion, error) {
	var r InformeVerificacion
	err := d.Leer(ctx, "/pdf/verify", nil, &r)
	return r, err
}

// motivosDelCatalogo son las claves de `domain.Motivo*`, por su código estable.
var motivosDelCatalogo = map[string]string{
	"rango":              "pdf.verify.reason.rango",
	"formato":            "pdf.verify.reason.formato",
	"integridad":         "pdf.verify.reason.integridad",
	"certificacion":      "pdf.verify.reason.certificacion",
	"cambios":            "pdf.verify.reason.cambios",
	"sin_anclas":         "pdf.verify.reason.sin_anclas",
	"no_confiable":       "pdf.verify.reason.no_confiable",
	"caducado":           "pdf.verify.reason.caducado",
	"sello_invalido":     "pdf.verify.reason.sello_invalido",
	"sello_no_confiable": "pdf.verify.reason.sello_no_confiable",
	"limite":             "pdf.verify.reason.limite",
	"serie_negativa":     "pdf.verify.reason.serie_negativa",
	"sin_atributos":      "pdf.verify.reason.sin_atributos",
	"algoritmo_debil":    "pdf.verify.reason.algoritmo_debil",
	"revocado":           "pdf.verify.reason.revocado",
	"formulario_relleno": "pdf.verify.reason.formulario_relleno",
}

// claveDeMotivo es la clave del texto de un motivo; uno que el motor añada y aquí no se
// conozca cae en el genérico en vez de enseñar un código en bruto.
func claveDeMotivo(m string) string {
	if c, ok := motivosDelCatalogo[m]; ok {
		return c
	}
	return motivosDelCatalogo["formato"]
}

// claveDeVeredicto es la clave del rótulo de un veredicto; uno desconocido cae en
// «sin determinar», que ni acusa ni da el visto bueno.
func claveDeVeredicto(v Veredicto) string {
	switch v {
	case VeredictoValida, VeredictoModificada, VeredictoInvalida:
		return "pdf.verify.verdict." + string(v)
	case VeredictoIndeterminada:
	}
	return "pdf.verify.verdict.indeterminada"
}

// tintaDeVeredicto es el token de la tinta del veredicto. Solo «válida» es verde;
// «indeterminada» no es un fallo ni un visto bueno, así que se queda en la tinta normal
// (`tonoDeVeredicto` de la web).
func tintaDeVeredicto(v Veredicto) string {
	switch v {
	case VeredictoValida:
		return "success-text"
	case VeredictoModificada, VeredictoInvalida:
		return "danger-text"
	case VeredictoIndeterminada:
	}
	return "text"
}

// motivosDeBaja son las claves de los motivos de baja de un certificado, por el código
// estable del motor.
var motivosDeBaja = map[string]string{
	"clave_comprometida":               "pdf.verify.revocationReason.clave_comprometida",
	"autoridad_comprometida":           "pdf.verify.revocationReason.autoridad_comprometida",
	"afiliacion_cambiada":              "pdf.verify.revocationReason.afiliacion_cambiada",
	"sustituido":                       "pdf.verify.revocationReason.sustituido",
	"cese_de_actividad":                "pdf.verify.revocationReason.cese_de_actividad",
	"suspendido":                       "pdf.verify.revocationReason.suspendido",
	"privilegio_retirado":              "pdf.verify.revocationReason.privilegio_retirado",
	"autoridad_atributos_comprometida": "pdf.verify.revocationReason.autoridad_atributos_comprometida",
}

// lineaDeFicha es una línea de la ficha: su clave, sus variables y su tinta
// (`lineasDeRevocacion` de la web).
type lineaDeFicha struct {
	clave string
	vars  i18n.Vars
	tinta string
}

// lineasDeRevocacion es lo que la ficha dice de la revocación: no revocado o revocado
// (con fecha, fuente si se preguntó en línea, y motivo), o que no se pudo comprobar en
// línea, que NO invalida. Sin nada que decir, ninguna línea.
func lineasDeRevocacion(fi FirmaVerificada, l i18n.Locale) []lineaDeFicha {
	date := fechaCorta(fi.RevocacionFecha, l)
	source := "OCSP"
	if fi.RevocacionFuente == "crl" {
		source = "CRL"
	}
	enLinea := fi.RevocacionOrigen == "en_linea"
	switch fi.Revocacion {
	case "vigente":
		if enLinea {
			return []lineaDeFicha{{"pdf.verify.notRevokedOnline", i18n.Vars{"source": source, "date": date}, "text-subtle"}}
		}
		return []lineaDeFicha{{"pdf.verify.notRevoked", i18n.Vars{"date": date}, "text-subtle"}}
	case "revocado":
		out := []lineaDeFicha{{"pdf.verify.revokedEmbedded", i18n.Vars{"date": date}, "danger-text"}}
		if enLinea {
			out[0] = lineaDeFicha{"pdf.verify.revokedOnline", i18n.Vars{"date": date, "source": source}, "danger-text"}
		}
		if c, ok := motivosDeBaja[fi.RevocacionMotivo]; ok {
			out = append(out, lineaDeFicha{clave: c, tinta: "text-subtle"})
		}
		return out
	}
	if fi.RevocacionNoComprobada != "" {
		return []lineaDeFicha{{clave: "pdf.verify.revocationUnchecked", tinta: "text-subtle"}}
	}
	return nil
}

// claveDelPieDeRevocacion es el descargo del pie: si la revocación que falta se
// pregunta en línea, o no.
func claveDelPieDeRevocacion(informe *InformeVerificacion) string {
	if informe != nil && informe.RevocacionEnLinea {
		return "pdf.verify.revocationOnline"
	}
	return "pdf.verify.revocation"
}

// texto es una clave del catálogo con sus variables.
type texto struct {
	clave string
	vars  i18n.Vars
}

// textoDeFuente es `textoDeFuente` de la web: quién respalda la cadena. Una fuente que el
// motor añada y aquí no se conozca no se enseña: decir «de confianza» con un porqué
// inventado es justo lo que esta línea está para evitar.
func textoDeFuente(f *FuenteConfianza) (texto, bool) {
	if f == nil {
		return texto{}, false
	}
	switch f.Tipo {
	case "anclas":
		return texto{clave: "pdf.verify.source.anchors"}, true
	case "lista_ue":
		return texto{clave: "pdf.verify.source.eu", vars: i18n.Vars{"country": f.Pais, "provider": f.Prestador, "service": f.Servicio}}, true
	case "sistema":
		return texto{clave: "pdf.verify.source.system"}, true
	}
	return texto{}, false
}

// avisoDeListaUE es `avisoDeListaUE` de la web: la línea de la lista de la UE bajo el
// informe —sin copia (no se usó), caducada, la guardada porque no se pudo renovar, o al
// día—. Sin la lista activada, nada.
func avisoDeListaUE(e *EstadoListaUE, l i18n.Locale) (texto, bool) {
	switch {
	case e == nil:
		return texto{}, false
	case !e.Disponible:
		return texto{clave: "pdf.verify.euList.none"}, true
	}
	vars := i18n.Vars{"date": fechaCorta(e.Copia, l)}
	switch {
	case e.Caducada:
		return texto{clave: "pdf.verify.euList.stale", vars: vars}, true
	case e.DeCache:
		return texto{clave: "pdf.verify.euList.offline", vars: vars}, true
	}
	return texto{clave: "pdf.verify.euList.copy", vars: vars}, true
}

// rangoDePaginas es «3, 5-7, 9»: las páginas cambiadas sin una lista interminable.
func rangoDePaginas(paginas []int) string {
	orden := slices.Compact(slices.Sorted(slices.Values(paginas)))
	var trozos []string
	for i := 0; i < len(orden); {
		j := i
		for j+1 < len(orden) && orden[j+1] == orden[j]+1 {
			j++
		}
		if j > i {
			trozos = append(trozos, strconv.Itoa(orden[i])+"-"+strconv.Itoa(orden[j]))
		} else {
			trozos = append(trozos, strconv.Itoa(orden[i]))
		}
		i = j + 1
	}
	return strings.Join(trozos, ", ")
}

// fechaCorta es la fecha ISO del motor como fecha y hora legibles (`dateStyle: 'medium',
// timeStyle: 'short'`, en la zona de quien mira); si no se puede leer, se deja tal cual.
func fechaCorta(iso string, l i18n.Locale) string {
	t, ok := enSuZona(iso)
	if !ok {
		return iso
	}
	return i18n.FormatDateTime(idiomaDeFechas(l), t)
}

// enSuZona es una fecha ISO del motor en la zona de quien mira, si se puede leer.
func enSuZona(iso string) (time.Time, bool) {
	zona := zonaDeFechas
	if zona == nil {
		zona = time.Local
	}
	for _, forma := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(forma, iso); err == nil {
			return t.In(zona), true
		}
	}
	return time.Time{}, false
}

func idiomaDeFechas(l i18n.Locale) i18n.Locale {
	if !i18n.IsLocale(string(l)) {
		return i18n.Default
	}
	return l
}

// zonaDeFechas fija la zona de enSuZona en las pruebas; nil es la del equipo. Antes
// la prueba reasignaba time.Local, y el detector de carreras lo pillaba contra el
// time.Now() de las conexiones HTTP que otras pruebas dejaban vivas.
var zonaDeFechas *time.Location

// ---- El panel ----

// estadoVerificacion es el `estado` del componente de la web.
type estadoVerificacion uint8

const (
	verificacionLista estadoVerificacion = iota
	verificacionTrabajando
	verificacionFallida
)

// panelFirmas es el estado del panel «Firmas»: sobrevive a cambiar de pestaña, como el
// componente montado de la web.
type panelFirmas struct {
	l *PanelLateral

	informe *InformeVerificacion
	estado  estadoVerificacion
	// version cambia cuando el documento deja de ser el que se verificó: un informe que
	// llegue de antes no vale, y uno ya recibido se tira.
	version int
	// sellarLTV es la casilla de sellar el documento al añadir la validación a largo plazo.
	sellarLTV bool
	// comparando es la firma con la que se compara, contada desde uno; pararComparacion lo deja, y
	// alComparar es por qué no se ha podido. guardarTurno y mantenerComparacion evitan que la
	// recarga al guardar antes de comparar cancele la comparación que se acaba de pedir.
	comparando          int
	pararComparacion    context.CancelFunc
	alComparar          string
	guardarTurno        int
	mantenerComparacion *Documento

	vista *fyne.Container
}

func (l *PanelLateral) firmas() fyne.CanvasObject {
	if l.firmasP == nil {
		l.firmasP = &panelFirmas{l: l, vista: container.New(ui.Columna{Hueco: tema.Espacio(2)})}
	}
	l.firmasP.rehacer()
	return l.firmasP.vista
}

// olvidar tira el informe: el documento ha cambiado y el veredicto era de otro fichero.
// (La web lo conserva mientras no cambie la ruta; aquí un cambio en el sitio es otro
// fichero, y enseñar «Válida» sobre bytes que ya no son los verificados es lo único que
// esta pantalla no puede permitirse.)
func (f *panelFirmas) olvidar() {
	f.informe, f.estado = nil, verificacionLista
	f.version++
	if f.mantenerComparacion != nil && f.l.pant != nil && f.l.pant.doc == f.mantenerComparacion {
		return
	}
	f.alComparar = ""
	f.dejarDeComparar()
}

func (f *panelFirmas) dejarDeComparar() {
	f.guardarTurno++
	f.mantenerComparacion = nil
	if f.comparando > 0 {
		if f.pararComparacion != nil {
			f.pararComparacion()
			f.pararComparacion = nil
		}
		f.comparando = 0
	}
}

// compararCon enseña qué ha cambiado desde esa firma, contada desde uno. Pulsado otra vez, para.
// Si había respuestas o textos sin guardar, los guarda antes para que la comparación los refleje.
func (f *panelFirmas) compararCon(firma int) {
	otra := f.comparando != firma
	f.dejarDeComparar()
	f.alComparar = ""
	if p := f.l.pant; otra && p != nil && p.doc != nil {
		f.comparando = firma
		doc, turno := p.doc, f.guardarTurno
		iniciar := func() {
			if p.doc != doc || f.guardarTurno != turno || f.comparando != firma {
				return
			}
			f.pararComparacion = p.compararCon(&comparador{abierto: p.doc, firma: firma}, func(v *vistaComparada, err error) {
				f.comparando, f.pararComparacion, f.mantenerComparacion = 0, nil, nil
				if err != nil {
					f.alComparar = p.falloAlComparar(err)
				} else {
					p.ponerComparada(v)
				}
				f.rehacer()
			})
			f.rehacer()
		}
		if p.HayRespuestas() {
			f.mantenerComparacion = doc
			p.guardarRelleno(func(ok bool) {
				if p.doc != doc || f.guardarTurno != turno || f.comparando != firma {
					return
				}
				if !ok {
					f.comparando, f.mantenerComparacion = 0, nil
					f.rehacer()
					return
				}
				iniciar()
			})
		} else {
			iniciar()
		}
	}
	f.rehacer()
}

func (f *panelFirmas) t(clave string) string { return f.l.t(clave, nil) }

// verificar manda el documento al motor y, al volver, enseña el informe.
func (f *panelFirmas) verificar() {
	p := f.l.pant
	if p == nil || p.doc == nil || f.estado == verificacionTrabajando {
		return
	}
	f.estado = verificacionTrabajando
	f.rehacer()
	doc, version := p.doc, f.version
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		informe, err := doc.Verificar(ctx)
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc || f.version != version {
				return
			}
			if err != nil {
				f.estado = verificacionFallida
			} else {
				f.informe, f.estado = &informe, verificacionLista
			}
			f.rehacer()
		})
	}()
}

// rehacer recompone el panel con su estado; el contenedor es el MISMO objeto, así que
// el desplazamiento no vuelve arriba al llegar el informe o al ponerse a verificar.
func (f *panelFirmas) rehacer() {
	if f.informe != nil && len(f.informe.Firmas) > 0 {
		f.vista.Objects = f.vistaDelInforme()
	} else {
		f.vista.Objects = f.vistaDeLoDeclarado()
	}
	f.vista.Refresh()
}

// pie es `text-text-subtle border-border text-2xs mt-1 border-t pt-2`: el descargo, con
// su línea encima.
func (f *panelFirmas) pie(texto string) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	nota := ui.NuevoParrafo(texto, tema.Texto2XS, ui.Normal, "text-subtle", v).A(anchoUtil())
	return container.New(ui.Margen{Arr: tema.Espacio(1)},
		container.New(conLineaArriba{sep: tema.Espacio(2)}, filetePanel(), nota))
}

// vistaDeLoDeclarado es lo que la firma DECLARA —quién, por qué, cuándo y si cubre el
// fichero entero—, con el botón que lo verifica y el descargo de lo que esto no
// comprueba. Sin firmas, solo dice que no las hay.
func (f *panelFirmas) vistaDeLoDeclarado() []fyne.CanvasObject {
	l := f.l
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	dentro := anchoUtil() - 2*tema.Borde - 2*tema.Espacio(2)
	if len(l.c.Firmas) == 0 {
		return []fyne.CanvasObject{parrafoVacio(l.t("pdf.signatures.empty", nil), anchoUtil())}
	}
	var partes []fyne.CanvasObject
	for _, fi := range l.c.Firmas {
		nombre := fi.Nombre
		if nombre == "" {
			nombre = l.t("pdf.signatures.unnamed", nil)
		}
		lineas := []fyne.CanvasObject{ui.NuevoParrafo(nombre, tema.TextoXS, ui.Medio, "text", v).A(dentro)}
		if fi.Motivo != "" {
			lineas = append(lineas, ui.NuevoParrafo(fi.Motivo, tema.Texto2XS, ui.Normal, "text-muted", v).A(dentro))
		}
		if fi.Fecha != "" {
			lineas = append(lineas, ui.NuevoParrafo(fi.Fecha, tema.Texto2XS, ui.Normal, "text-subtle", v).A(dentro))
		}
		// Lo que de verdad hay que mirar: si cubre el fichero ENTERO. Si no, alguien
		// añadió algo después de firmar, que es el truco para colar una cláusula.
		rotulo, tinta := "pdf.signatures.partial", "danger-text"
		if fi.CubreTodo {
			rotulo, tinta = "pdf.signatures.covers", "success-text"
		}
		veredicto := ui.NuevoParrafo(l.t(rotulo, nil), tema.Texto2XS, ui.Normal, tinta, v).A(dentro)
		lineas = append(lineas, container.New(ui.Margen{Arr: tema.Espacio(1)}, veredicto))
		partes = append(partes, nuevoRecuadro(container.New(ui.Columna{}, lineas...)))
	}

	rotulo := f.t("pdf.verify.run")
	if f.estado == verificacionTrabajando {
		rotulo = f.t("pdf.verify.running")
	}
	boton := ui.NuevoBoton(rotulo, f.verificar).Con(ui.Primario, ui.TallaSM)
	boton.Inerte = f.estado == verificacionTrabajando
	partes = append(partes, boton)
	if f.estado == verificacionFallida {
		// `role="alert"`: el párrafo se anuncia por su texto (ui.Parrafo es texto accesible).
		partes = append(partes, ui.NuevoParrafo(f.t("pdf.verify.error"), tema.TextoXS, ui.Normal, "danger-text", v).A(anchoUtil()))
	}
	partes = append(partes, f.pie(f.t("pdf.signatures.disclaimer")))
	if local := f.anclasLocales(true); local != nil {
		partes = append(partes, container.New(ui.Columna{Hueco: tema.Espacio(1)}, local...))
	}
	return append(partes, f.seccionLTV())
}

// seccionLTV es «Añadir validación a largo plazo», el botón de Acrobat y de Foxit
// (`ValidacionLargoPlazo` de la web): el motor anexa la cadena y la revocación de cada
// firma en un /DSS (PAdES B-LT) y, con la autoridad de sellado de la edición local y la
// casilla marcada, un sello de documento que lo cubre (B-LTA). Lo firmado no cambia
// —todo va detrás—, así que se queda en el mismo fichero; al volver a leerlo, el panel
// tira el informe (olvidar), que ya no dice lo que hay dentro.
func (f *panelFirmas) seccionLTV() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := anchoUtil()
	partes := []fyne.CanvasObject{
		ui.NuevoParrafo(f.t("pdf.ltv.title"), tema.TextoXS, ui.Medio, "text", v).A(ancho),
		ui.NuevoParrafo(f.t("pdf.ltv.help"), tema.Texto2XS, ui.Normal, "text-muted", v).A(ancho),
	}
	if autoridad := f.autoridadDeSello(); autoridad != "" {
		casilla := casillaDeFirma(f.l.t("pdf.ltv.stamp", i18n.Vars{"authority": autoridad}),
			f.sellarLTV, func(b bool) { f.sellarLTV = b })
		casilla.ancho = ancho // el rótulo es largo: se parte en renglones dentro del panel
		partes = append(partes, casilla)
	}
	boton := ui.NuevoBoton(f.t("pdf.ltv.run"), f.validacionLargoPlazo).Con(ui.Secundario, ui.TallaSM)
	boton.Inerte = f.l.pant != nil && f.l.pant.Trabajando
	partes = append(partes, boton)
	return container.New(ui.Margen{Arr: tema.Espacio(1)},
		container.New(conLineaArriba{sep: tema.Espacio(3)}, filetePanel(),
			container.New(ui.Columna{Hueco: tema.Espacio(2)}, partes...)))
}

// autoridadDeSello es el nombre de la autoridad de sellado que la persona eligió en la
// edición local, o "" sin ella (y siempre en la conectada, que no la ofrece aquí).
func (f *panelFirmas) autoridadDeSello() string {
	p := f.l.pant
	if p == nil || p.SelloDeTiempo == nil || p.SelloDeTiempo.Leer == nil {
		return ""
	}
	actual, lista := p.SelloDeTiempo.Leer()
	for _, a := range lista {
		if a.URL == actual && a.Nombre != "" {
			return a.Nombre
		}
	}
	return actual
}

// validacionLargoPlazo pide al motor la validación a largo plazo del documento abierto.
func (f *panelFirmas) validacionLargoPlazo() {
	p := f.l.pant
	if p == nil || p.Trabajando {
		return
	}
	c := api.PDFCambio{Op: "validacion"}
	if f.sellarLTV && f.autoridadDeSello() != "" {
		c.Campos = map[string]string{"sellar": "1"}
	}
	p.Aplicar(c, p.t("pdf.saved.annotated"), nil)
}

// vistaDelInforme es una ficha por firma verificada, la nota de que no hay en quién
// confiar si es el caso, y SIEMPRE la de la revocación.
func (f *panelFirmas) vistaDelInforme() []fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	partes := make([]fyne.CanvasObject, 0, len(f.informe.Firmas)+2)
	for i, fi := range f.informe.Firmas {
		partes = append(partes, nuevoRecuadro(f.ficha(fi, i+1)))
	}
	if f.alComparar != "" {
		partes = append(partes, ui.NuevoParrafo(f.alComparar, tema.TextoXS, ui.Normal, "danger-text", v).A(anchoUtil()))
	}
	pie := f.pie(f.t(claveDelPieDeRevocacion(f.informe)))
	if local := f.anclasLocales(false); local != nil {
		// En la edición local las anclas son de la persona: se dice dónde y cómo cambiarlas.
		return append(partes, pie, container.New(ui.Columna{Hueco: tema.Espacio(1)}, local...), f.seccionLTV())
	}
	nota := func(s string) fyne.CanvasObject {
		return ui.NuevoParrafo(s, tema.Texto2XS, ui.Normal, "text-muted", v).A(anchoUtil())
	}
	// Con la lista de la UE activada, su línea dice de cuándo es la copia (o que aún no
	// hay ninguna y no se usó) en lugar del «sin lista de confianza».
	if aviso, ok := avisoDeListaUE(f.informe.ListaUE, f.l.idioma()); ok {
		partes = append(partes, nota(f.l.t(aviso.clave, aviso.vars)))
	} else if !f.informe.Anclas {
		partes = append(partes, nota(f.t("pdf.verify.noAnchors")))
	}
	if e := f.informe.ListaUE; e != nil && len(e.Fuera) > 0 {
		partes = append(partes, nota(f.l.t("pdf.verify.euList.out", i18n.Vars{"countries": strings.Join(e.Fuera, ", ")})))
	}
	return append(partes, pie, f.seccionLTV())
}

// ficha es `FirmaVerificadaFicha`: el veredicto, en TEXTO y no solo en color, encabeza la
// ficha; después, el nombre, el porqué, el certificado, el sello y los cambios.
func (f *panelFirmas) ficha(fi FirmaVerificada, cual int) fyne.CanvasObject {
	l := f.l
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	dentro := anchoUtil() - 2*tema.Borde - 2*tema.Espacio(2)
	loc := l.idioma()
	linea := func(texto, tinta string, arriba float32) fyne.CanvasObject {
		p := ui.NuevoParrafo(texto, tema.Texto2XS, ui.Normal, tinta, v).A(dentro)
		if arriba == 0 {
			return p
		}
		return container.New(ui.Margen{Arr: arriba}, p)
	}

	nombre := fi.Nombre
	if nombre == "" && fi.Firmante != nil {
		nombre = fi.Firmante.Sujeto
	}
	if nombre == "" {
		nombre = l.t("pdf.signatures.unnamed", nil)
	}
	lineas := []fyne.CanvasObject{
		ui.NuevoParrafo(l.t(claveDeVeredicto(fi.Veredicto), nil), tema.TextoXS, ui.Medio, tintaDeVeredicto(fi.Veredicto), v).A(dentro),
		ui.NuevoParrafo(nombre, tema.TextoXS, ui.Medio, "text", v).A(dentro),
	}
	for _, m := range fi.Motivos {
		lineas = append(lineas, linea(l.t(claveDeMotivo(m), nil), "text-muted", tema.Espacio(0.5)))
	}
	if c := fi.Firmante; c != nil {
		lineas = append(lineas,
			linea(l.t("pdf.verify.certificate", i18n.Vars{"subject": c.Sujeto, "issuer": c.Emisor}), "text-muted", tema.Espacio(1)),
			linea(l.t("pdf.verify.validity", i18n.Vars{"from": fechaCorta(c.Desde, loc), "to": fechaCorta(c.Hasta, loc)}), "text-subtle", 0))
	}
	// Quién respalda al firmante: la confianza sin su porqué no deja distinguir unas
	// anclas propias de la lista de la UE.
	if fuente, ok := textoDeFuente(fi.FuenteConfianza); ok && fi.Confianza == "confiable" {
		lineas = append(lineas, linea(l.t("pdf.verify.trust", i18n.Vars{"source": l.t(fuente.clave, fuente.vars)}), "text-subtle", 0))
		if fi.Nivel == "cualificada" {
			lineas = append(lineas, linea(l.t("pdf.verify.qualified", nil), "text-muted", 0))
		}
		if fi.FuenteConfianza.CopiaCaducada {
			lineas = append(lineas, linea(l.t("pdf.verify.source.stale", i18n.Vars{"country": fi.FuenteConfianza.Pais}), "text-muted", 0))
		}
	}
	if s := fi.Sello; s != nil && s.Integro {
		lineas = append(lineas, linea(l.t("pdf.verify.timestamp",
			i18n.Vars{"authority": s.Autoridad, "date": fechaCorta(s.Fecha, loc)}), "text-subtle", 0))
		if fuente, ok := textoDeFuente(s.Fuente); ok && s.Confianza == "confiable" {
			lineas = append(lineas, linea(l.t("pdf.verify.trustTimestamp", i18n.Vars{"source": l.t(fuente.clave, fuente.vars)}), "text-subtle", 0))
		}
	} else {
		lineas = append(lineas, linea(l.t("pdf.verify.noTimestamp", nil), "text-subtle", 0))
	}
	for _, r := range lineasDeRevocacion(fi, loc) {
		lineas = append(lineas, linea(l.t(r.clave, r.vars), r.tinta, 0))
	}
	for _, r := range lineasDeCambios(fi.Cambios) {
		lineas = append(lineas, linea(l.t(r.clave, r.vars), r.tinta, 0))
	}
	if fi.Cambios.Alcance != "ninguno" {
		rotulo := l.t("pdf.compare.sinceSigned", nil)
		if f.comparando == cual {
			rotulo = l.t("pdf.working", nil) + " · " + l.t("pdf.autoscroll.stop", nil)
		}
		b := NuevaAccion(rotulo, func() { f.compararCon(cual) }).ConBorde()
		b.Peso, b.PY, b.Sobre = ui.Normal, tema.Espacio(1), fondoPanel
		b.Ancho, b.Envuelto = min(b.MinSize().Width, dentro), true
		lineas = append(lineas, container.New(ui.Margen{Arr: tema.Espacio(2)}, container.New(alPrincipio{}, paraElDedo(b))))
	}
	return container.New(ui.Columna{}, lineas...)
}

// lineasDeCambios: lo que se tocó después de firmar. Lo admitido va en gris, y con
// las páginas comentadas si las hay; lo que rompe la firma, en rojo.
func lineasDeCambios(c CambiosPosteriores) []lineaDeFicha {
	var out []lineaDeFicha
	switch {
	case len(c.Comentarios) > 0:
		out = append(out, lineaDeFicha{"pdf.verify.changesComments", i18n.Vars{"pages": rangoDePaginas(c.Comentarios)}, "text-subtle"})
	case c.Alcance == "permitidos":
		out = append(out, lineaDeFicha{clave: "pdf.verify.changesAllowed", tinta: "text-subtle"})
	}
	if len(c.Paginas) > 0 {
		out = append(out, lineaDeFicha{"pdf.verify.changesPages", i18n.Vars{"pages": rangoDePaginas(c.Paginas)}, "danger-text"})
	}
	if c.Objetos > 0 {
		out = append(out, lineaDeFicha{clave: "pdf.verify.changesObjects", tinta: "danger-text"})
	}
	return out
}
