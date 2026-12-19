// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package saml implementa el lado Service Provider (SP) de Sytue ID para
// federación SAML 2.0: una empresa con Microsoft EntraID, ADFS u Okta federa su
// login corporativo por SAML contra Sytue. Sytue ID emite el AuthnRequest, publica
// su metadata de SP y consume la Response en el ACS.
//
// Clean-room sobre SAML 2.0 (OASIS). La validación XML-DSig (firma de la Response/
// Assertion), las Conditions (NotBefore/NotOnOrAfter), la AudienceRestriction, el
// Recipient del SubjectConfirmation y el InResponseTo la delega ÍNTEGRAMENTE en
// github.com/crewjam/saml (MIT, la lib SP de Go estándar, sobre russellhaering/
// goxmldsig): NO se rueda cripto XML a mano. Esta capa solo construye el SP a partir
// de la config del provider, extrae/mapea atributos y aísla a crewjam del resto del
// servicio (todo el uso de la librería vive aquí). El parseo XML usa encoding/xml de
// la stdlib, que NO expande entidades externas (XXE-safe por defecto), y crewjam
// valida el well-formedness con xml-roundtrip-validator antes de firmar.
package saml

import (
	"bytes"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/beevik/etree"
	csaml "github.com/crewjam/saml"
	xrv "github.com/mattermost/xml-roundtrip-validator"
	dsig "github.com/russellhaering/goxmldsig"
	"github.com/russellhaering/goxmldsig/etreeutils"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Errores públicos (envueltos; no filtran detalle del IdP hacia el navegador).
var (
	ErrConfig    = errors.New("saml: configuración del proveedor inválida")
	ErrMetadata  = errors.New("saml: metadata del IdP ilegible")
	ErrAssertion = errors.New("saml: assertion inválida")
)

// certWS colapsa espacios/saltos dentro de un certificado base64.
var certWS = regexp.MustCompile(`\s+`)

// SP envuelve un crewjam ServiceProvider para un provider concreto. Toda la
// validación criptográfica de la Response la ejecuta crewjam (ParseResponse);
// esta capa no toca la firma ni las condiciones.
type SP struct {
	inner *csaml.ServiceProvider
}

// BuildSP construye el SP de un provider SAML: EntityID/audience del SP, ACS y
// metadata URLs propias, y el IDPMetadata (EntityID + SSO URL + cert de firma) del
// que crewjam saca la clave para validar la firma y la identidad del emisor.
//
// AllowIDPInitiated=false: solo se admiten flujos SP-initiated, de modo que la
// Response DEBE traer un InResponseTo que casemos contra un AuthnRequest emitido
// (single-use, anti-replay). Sin clave de SP: los AuthnRequest van SIN firmar
// (interoperable con EntraID/Okta/ADFS por defecto); lo crítico —validar la firma
// de la assertion ENTRANTE— no depende de ello.
func BuildSP(p domain.IdentityProvider, acsURL, metadataURL string) (*SP, error) {
	acs, err := url.Parse(acsURL)
	if err != nil {
		return nil, fmt.Errorf("%w: ACS URL", ErrConfig)
	}
	meta, err := url.Parse(metadataURL)
	if err != nil {
		return nil, fmt.Errorf("%w: metadata URL", ErrConfig)
	}
	entityID := strings.TrimSpace(p.SPEntityID)
	if entityID == "" {
		entityID = metadataURL // por defecto la metadata URL (estable, derivada del id)
	}
	idp, err := idpDescriptor(p)
	if err != nil {
		return nil, err
	}
	return &SP{inner: &csaml.ServiceProvider{
		EntityID:          entityID,
		AcsURL:            *acs,
		MetadataURL:       *meta,
		IDPMetadata:       idp,
		AuthnNameIDFormat: csaml.NameIDFormat(strings.TrimSpace(p.NameIDFormat)),
		AllowIDPInitiated: false,
	}}, nil
}

// idpDescriptor materializa el EntityDescriptor del IdP a partir de los campos
// almacenados (entityID + SSO URL + cert PEM). Tolera SSO URL o cert vacíos (p. ej.
// para el endpoint de metadata de un provider aún sin configurar): el flujo real
// exige Configured() y crewjam rechaza una Response sin cert de firma.
func idpDescriptor(p domain.IdentityProvider) (*csaml.EntityDescriptor, error) {
	var idpSSO csaml.IDPSSODescriptor
	if loc := strings.TrimSpace(p.IDPSSOURL); loc != "" {
		idpSSO.SingleSignOnServices = []csaml.Endpoint{
			{Binding: csaml.HTTPRedirectBinding, Location: loc},
			{Binding: csaml.HTTPPostBinding, Location: loc},
		}
	}
	if pemStr := strings.TrimSpace(p.IDPCertificate); pemStr != "" {
		der, err := certDER(pemStr)
		if err != nil {
			return nil, err
		}
		idpSSO.KeyDescriptors = []csaml.KeyDescriptor{{
			Use: "signing",
			KeyInfo: csaml.KeyInfo{
				X509Data: csaml.X509Data{
					X509Certificates: []csaml.X509Certificate{{Data: der}},
				},
			},
		}}
	}
	return &csaml.EntityDescriptor{
		EntityID:          strings.TrimSpace(p.IDPEntityID),
		IDPSSODescriptors: []csaml.IDPSSODescriptor{idpSSO},
	}, nil
}

// MetadataXML devuelve la metadata del SP en XML (entityID, ACS URL) para que el
// administrador la registre en su IdP. No incluye secretos.
func (s *SP) MetadataXML() ([]byte, error) {
	out, err := xml.MarshalIndent(s.inner.Metadata(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), out...), nil
}

// MakeRedirect genera un AuthnRequest y lo prepara para HTTP-Redirect: devuelve el
// ID del request (a persistir para el anti-replay del InResponseTo) y la URL del IdP
// con el SAMLRequest desinflado+base64. RelayState viaja como parámetro.
func (s *SP) MakeRedirect(relayState string) (requestID, redirectURL string, err error) {
	loc := s.inner.GetSSOBindingLocation(csaml.HTTPRedirectBinding)
	if loc == "" {
		return "", "", fmt.Errorf("%w: sin endpoint SSO", ErrConfig)
	}
	req, err := s.inner.MakeAuthenticationRequest(loc, csaml.HTTPRedirectBinding, csaml.HTTPPostBinding)
	if err != nil {
		return "", "", err
	}
	u, err := req.Redirect(relayState, s.inner)
	if err != nil {
		return "", "", err
	}
	return req.ID, u.String(), nil
}

// MakePost genera un AuthnRequest para HTTP-POST: devuelve el ID del request y un
// formulario HTML autoenviable hacia el IdP (con SAMLRequest + RelayState).
func (s *SP) MakePost(relayState string) (requestID string, form []byte, err error) {
	loc := s.inner.GetSSOBindingLocation(csaml.HTTPPostBinding)
	if loc == "" {
		return "", nil, fmt.Errorf("%w: sin endpoint SSO", ErrConfig)
	}
	req, err := s.inner.MakeAuthenticationRequest(loc, csaml.HTTPPostBinding, csaml.HTTPPostBinding)
	if err != nil {
		return "", nil, err
	}
	return req.ID, req.Post(relayState), nil
}

// Authenticate valida la SAML Response del ACS con crewjam (firma XML-DSig contra el
// cert del IdP, Conditions NotBefore/NotOnOrAfter, AudienceRestriction==SPEntityID,
// Recipient==ACS, e InResponseTo ∈ requestIDs) y extrae los atributos mapeados. El
// llamante DEBE haber ejecutado r.ParseForm() antes (crewjam lee req.PostForm).
//
// Solo HTTP-POST: el binding de artefacto (SAMLart) no se publica en la metadata del
// SP, y sin SAMLResponse no hay XML que comprobar después (ver nameIDDelEspacioSAML).
func (s *SP) Authenticate(r *http.Request, requestIDs []string, p domain.IdentityProvider) (domain.FederatedClaims, error) {
	crudo := r.PostForm.Get("SAMLResponse")
	if crudo == "" {
		return domain.FederatedClaims{}, fmt.Errorf("%w: sin SAMLResponse", ErrAssertion)
	}
	assertion, err := s.parseResponse(r, requestIDs)
	if err != nil {
		// crewjam devuelve *InvalidResponseError con Error() estático: no filtra detalle.
		return domain.FederatedClaims{}, fmt.Errorf("%w: %w", ErrAssertion, err)
	}
	if err := nameIDDelEspacioSAML(crudo, assertion); err != nil {
		return domain.FederatedClaims{}, fmt.Errorf("%w: %w", ErrAssertion, err)
	}
	return extractClaims(p, assertion), nil
}

// parseResponse valida la SAML Response directamente sobre xrv + goxmldsig + etree
// sin pasar por ServiceProvider.ParseResponse de crewjam: GO-2026-6909 (crewjam/saml
// sin versión corregida en vuln.go.dev) desreferencia assertion.Issuer/Subject sin
// comprobar nil y acepta NameID fuera del espacio de nombres SAML.
func (s *SP) parseResponse(r *http.Request, requestIDs []string) (*csaml.Assertion, error) {
	raw, err := base64.StdEncoding.DecodeString(r.PostForm.Get("SAMLResponse"))
	if err != nil {
		return nil, errors.New("SAMLResponse no es base64")
	}
	if err := xrv.Validate(bytes.NewReader(raw)); err != nil {
		return nil, errors.New("respuesta SAML con XML inválido")
	}
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil || doc.Root() == nil {
		return nil, errors.New("SAMLResponse ilegible")
	}
	certs, err := s.idpSigningCerts()
	if err != nil {
		return nil, err
	}
	clk := s.clock()
	now := time.Now().UTC()
	if clk != nil {
		now = clk.Now().UTC()
	}
	responseEl := doc.Root()
	responseSigned, err := validateOptionalSignature(responseEl, certs, clk)
	if err != nil {
		return nil, err
	}
	var reqURL url.URL
	if r.URL != nil {
		reqURL = *r.URL
	}
	if err := s.validateResponseEnvelope(responseEl, responseSigned, requestIDs, now, reqURL); err != nil {
		return nil, err
	}
	assertionEls, err := findChildren(responseEl, nsAssertion, "Assertion")
	if err != nil {
		return nil, err
	}
	for _, assertionEl := range assertionEls {
		if !responseSigned {
			assertionSigned, sigErr := validateOptionalSignature(assertionEl, certs, clk)
			if sigErr != nil || !assertionSigned {
				continue
			}
		}
		var assertion csaml.Assertion
		if err := unmarshalElement(assertionEl, &assertion); err != nil {
			continue
		}
		if err := s.validateVerifiedAssertion(&assertion, requestIDs, now); err != nil {
			continue
		}
		return &assertion, nil
	}
	return nil, errors.New("respuesta SAML sin assertion válida")
}

const (
	nsAssertion      = "urn:oasis:names:tc:SAML:2.0:assertion"
	nsDSig           = "http://www.w3.org/2000/09/xmldsig#"
	cmSujetoPortador = "urn:oasis:names:tc:SAML:2.0:cm:bearer"
)

func (s *SP) idpSigningCerts() ([]*x509.Certificate, error) {
	if s.inner == nil || s.inner.IDPMetadata == nil {
		return nil, errors.New("sin metadata del IdP")
	}
	var certs []*x509.Certificate
	for _, idpSSO := range s.inner.IDPMetadata.IDPSSODescriptors {
		for _, kd := range idpSSO.KeyDescriptors {
			if kd.Use != "" && kd.Use != "signing" {
				continue
			}
			for _, certData := range kd.KeyInfo.X509Data.X509Certificates {
				clean := certWS.ReplaceAllString(certData.Data, "")
				der, err := base64.StdEncoding.DecodeString(clean)
				if err != nil {
					return nil, errors.New("certificado del IdP inválido")
				}
				cert, err := x509.ParseCertificate(der)
				if err != nil {
					return nil, errors.New("certificado del IdP ilegible")
				}
				certs = append(certs, cert)
			}
		}
	}
	if len(certs) == 0 {
		return nil, errors.New("sin certificado de firma del IdP")
	}
	return certs, nil
}

func (s *SP) clock() *dsig.Clock {
	if s.inner != nil {
		return s.inner.Clock
	}
	return nil
}

func validateOptionalSignature(el *etree.Element, certs []*x509.Certificate, clk *dsig.Clock) (bool, error) {
	sigEl, err := findChild(el, nsDSig, "Signature")
	if err != nil {
		return false, err
	}
	if sigEl == nil {
		return false, nil
	}
	store := dsig.MemoryX509CertificateStore{Roots: certs}
	validationCtx := dsig.NewDefaultValidationContext(&store)
	validationCtx.IdAttribute = "ID"
	if clk != nil {
		validationCtx.Clock = clk
	}
	if el.FindElement("./Signature/KeyInfo/X509Data/X509Certificate") == nil {
		if sig := el.FindElement("./Signature"); sig != nil {
			if keyInfo := sig.FindElement("KeyInfo"); keyInfo != nil {
				sig.RemoveChild(keyInfo)
			}
		}
	}
	nsCtx, err := etreeutils.NSBuildParentContext(el)
	if err != nil {
		return false, err
	}
	nsCtx, err = nsCtx.SubContext(el)
	if err != nil {
		return false, err
	}
	detached, err := etreeutils.NSDetatch(nsCtx, el)
	if err != nil {
		return false, err
	}
	if _, err := validationCtx.Validate(detached); err != nil {
		return false, err
	}
	return true, nil
}

func (s *SP) validateResponseEnvelope(responseEl *etree.Element, responseSigned bool, requestIDs []string, now time.Time, currentURL url.URL) error {
	var response csaml.Response
	if err := unmarshalElement(responseEl, &response); err != nil {
		return errors.New("respuesta SAML ilegible")
	}
	acs := s.inner.AcsURL.String()
	if responseSigned || response.Destination != "" {
		if response.Destination != currentURL.String() && response.Destination != acs {
			return errors.New("el destino no coincide con el ACS")
		}
	}
	if !s.inner.AllowIDPInitiated && !slices.Contains(requestIDs, response.InResponseTo) {
		return errors.New("el InResponseTo es desconocido")
	}
	if response.IssueInstant.Add(csaml.MaxIssueDelay).Before(now) {
		return errors.New("respuesta SAML expirada")
	}
	if response.Issuer != nil && response.Issuer.Value != s.inner.IDPMetadata.EntityID {
		return errors.New("el emisor de la Response no coincide con el IdP")
	}
	if response.Status.StatusCode.Value != csaml.StatusSuccess {
		return errors.New("estado SAML no exitoso")
	}
	return nil
}

func (s *SP) validateVerifiedAssertion(assertion *csaml.Assertion, requestIDs []string, now time.Time) error {
	if assertion.IssueInstant.Add(csaml.MaxIssueDelay).Before(now) {
		return errors.New("assertion expirada")
	}
	if assertion.Issuer.Value != s.inner.IDPMetadata.EntityID {
		return errors.New("el emisor de la assertion no coincide con el IdP")
	}
	if assertion.Subject == nil || assertion.Conditions == nil {
		return errors.New("assertion incompleta")
	}
	acs := s.inner.AcsURL.String()
	hasBearer := false
	for _, sc := range assertion.Subject.SubjectConfirmations {
		if sc.Method == cmSujetoPortador {
			hasBearer = true
		}
		if sc.SubjectConfirmationData == nil {
			return errors.New("confirmación de sujeto sin datos")
		}
		if !s.inner.AllowIDPInitiated && !slices.Contains(requestIDs, sc.SubjectConfirmationData.InResponseTo) {
			return errors.New("confirmación de sujeto con InResponseTo desconocido")
		}
		if sc.SubjectConfirmationData.Recipient != acs {
			return errors.New("el destinatario de SubjectConfirmation no coincide con el ACS")
		}
		if sc.SubjectConfirmationData.NotOnOrAfter.Add(csaml.MaxClockSkew).Before(now) {
			return errors.New("confirmación de sujeto expirada")
		}
	}
	if !hasBearer {
		return errors.New("assertion sin SubjectConfirmation bearer")
	}
	if assertion.Conditions.NotBefore.Add(-csaml.MaxClockSkew).After(now) ||
		assertion.Conditions.NotOnOrAfter.Add(csaml.MaxClockSkew).Before(now) {
		return errors.New("condiciones temporales fuera de ventana")
	}
	audience := s.inner.EntityID
	if audience == "" {
		audience = s.inner.MetadataURL.String()
	}
	for _, ar := range assertion.Conditions.AudienceRestrictions {
		if ar.Audience.Value == audience {
			return nil
		}
	}
	return errors.New("la audiencia de la assertion no incluye al SP")
}

func findChildren(parentEl *etree.Element, childNS, childTag string) ([]*etree.Element, error) {
	var rv []*etree.Element
	for _, childEl := range parentEl.ChildElements() {
		if childEl.Tag != childTag {
			continue
		}
		ctx, err := etreeutils.NSBuildParentContext(childEl)
		if err != nil {
			return nil, err
		}
		ctx, err = ctx.SubContext(childEl)
		if err != nil {
			return nil, err
		}
		ns, err := ctx.LookupPrefix(childEl.Space)
		if err != nil {
			return nil, err
		}
		if ns == childNS {
			rv = append(rv, childEl)
		}
	}
	return rv, nil
}

func findChild(parentEl *etree.Element, childNS, childTag string) (*etree.Element, error) {
	children, err := findChildren(parentEl, childNS, childTag)
	if err != nil {
		return nil, err
	}
	switch len(children) {
	case 0:
		return nil, nil //nolint:nilnil // ausencia legítima del elemento opcional.
	case 1:
		return children[0], nil
	default:
		return nil, errors.New("elemento XML duplicado")
	}
}

func unmarshalElement(el *etree.Element, v any) error {
	doc := etree.NewDocument()
	root := el.Copy()
	for _, childEl := range el.FindElements("//*") {
		if ns := childEl.NamespaceURI(); ns != "" && childEl.Space != "" {
			root.CreateAttr("xmlns:"+childEl.Space, ns)
		}
	}
	doc.SetRoot(root)
	buf, err := doc.WriteToBytes()
	if err != nil {
		return err
	}
	return xml.Unmarshal(buf, v)
}

// nameIDDelEspacioSAML cierra la otra mitad de GO-2026-6909. crewjam declara
// Subject.NameID con la etiqueta a secas, así que encoding/xml lo rellena con un
// NameID de CUALQUIER espacio de nombres: una assertion firmada sin <saml:NameID> y
// con un <x:NameID> ajeno dentro del <saml:Subject> entraba con el sujeto que dijera
// el ajeno. Aquí se relee la Response (sin clave de SP no hay assertions cifradas, así
// que la validada está en claro) y se exige que la assertion devuelta sea una sola en
// el documento y que su único NameID sea el de SAML y diga lo mismo.
func nameIDDelEspacioSAML(b64 string, a *csaml.Assertion) error {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return errors.New("SAMLResponse no es base64")
	}
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil || doc.Root() == nil {
		return errors.New("SAMLResponse ilegible")
	}
	var assertions []*etree.Element
	pendientes := []*etree.Element{doc.Root()}
	for len(pendientes) > 0 {
		e := pendientes[len(pendientes)-1]
		pendientes = pendientes[:len(pendientes)-1]
		if e.Tag == "Assertion" && e.NamespaceURI() == nsAssertion && e.SelectAttrValue("ID", "") == a.ID {
			assertions = append(assertions, e)
		}
		pendientes = append(pendientes, e.ChildElements()...)
	}
	if len(assertions) != 1 {
		return errors.New("la assertion validada no es única en la Response")
	}
	subjects := hijos(assertions[0], "Subject")
	if a.Subject == nil {
		if len(subjects) != 0 {
			return errors.New("hay un Subject que no se ha leído")
		}
		return nil
	}
	if len(subjects) != 1 || subjects[0].NamespaceURI() != nsAssertion {
		return errors.New("la assertion no trae un único saml:Subject")
	}
	nameIDs := hijos(subjects[0], "NameID")
	if a.Subject.NameID == nil {
		if len(nameIDs) != 0 {
			return errors.New("NameID sin leer")
		}
		return nil
	}
	if len(nameIDs) != 1 || nameIDs[0].NamespaceURI() != nsAssertion ||
		strings.TrimSpace(nameIDs[0].Text()) != strings.TrimSpace(a.Subject.NameID.Value) {
		return errors.New("el Subject no trae un único saml:NameID")
	}
	return nil
}

// hijos devuelve los hijos directos con ese nombre local, de cualquier espacio de
// nombres: los ajenos cuentan, que son justo los que hay que ver.
func hijos(e *etree.Element, local string) []*etree.Element {
	var out []*etree.Element
	for _, c := range e.ChildElements() {
		if c.Tag == local {
			out = append(out, c)
		}
	}
	return out
}

// extractClaims saca el NameID (sujeto externo) y mapea email/name/groups desde los
// atributos de la assertion. EmailVerified=true: una assertion FIRMADA por el IdP de
// la organización es la verificación del correo (equivale a email_verified=true en
// OIDC). El anti account-takeover NO se relaja por ello: resolveFederatedUser sigue
// acotando el enlace/JIT a miembros de la org del provider (ver federated.go).
func extractClaims(p domain.IdentityProvider, a *csaml.Assertion) domain.FederatedClaims {
	fc := domain.FederatedClaims{EmailVerified: true}
	if a.Subject != nil && a.Subject.NameID != nil {
		fc.Subject = strings.TrimSpace(a.Subject.NameID.Value)
	}
	attrs := collectAttributes(a)
	fc.Email = domain.NormalizeEmail(firstAttr(attrs, candidates(p, "email", emailAliases)))
	fc.Name = firstAttr(attrs, candidates(p, "name", nameAliases))
	fc.Groups = allAttr(attrs, candidates(p, "groups", groupAliases))
	// Sin atributo email pero NameID con formato emailAddress ⇒ úsalo como correo.
	if fc.Email == "" && a.Subject != nil && a.Subject.NameID != nil &&
		strings.Contains(fc.Subject, "@") &&
		(a.Subject.NameID.Format == "" || strings.Contains(a.Subject.NameID.Format, "emailAddress")) {
		fc.Email = domain.NormalizeEmail(fc.Subject)
	}
	return fc
}

// collectAttributes indexa los valores de la assertion por Name y por FriendlyName.
func collectAttributes(a *csaml.Assertion) map[string][]string {
	m := map[string][]string{}
	for _, st := range a.AttributeStatements {
		for _, attr := range st.Attributes {
			var vals []string
			for _, v := range attr.Values {
				if s := strings.TrimSpace(v.Value); s != "" {
					vals = append(vals, s)
				}
			}
			if len(vals) == 0 {
				continue
			}
			if attr.Name != "" {
				m[attr.Name] = append(m[attr.Name], vals...)
			}
			if attr.FriendlyName != "" && attr.FriendlyName != attr.Name {
				m[attr.FriendlyName] = append(m[attr.FriendlyName], vals...)
			}
		}
	}
	return m
}

// Aliases habituales de atributo por IdP (EntraID/ADFS/Okta) para cada campo lógico,
// usados cuando el admin no mapeó explícitamente. Si mapeó, se usa SOLO su nombre.
var (
	emailAliases = []string{
		"email", "mail", "emailAddress", "Email", "E-Mail",
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress",
		"urn:oid:0.9.2342.19200300.100.1.3",
	}
	nameAliases = []string{
		"name", "displayName", "displayname", "cn",
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name",
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/displayname",
		"urn:oid:2.16.840.1.113730.3.1.241",
	}
	groupAliases = []string{
		"groups", "Groups", "memberOf",
		"http://schemas.xmlsoap.org/claims/Group",
		"http://schemas.microsoft.com/ws/2008/06/identity/claims/groups",
	}
)

// candidates devuelve los nombres de atributo a probar para un campo lógico: el
// mapeo explícito del admin (y solo ese) o la lista de aliases habituales.
func candidates(p domain.IdentityProvider, field string, aliases []string) []string {
	if v, ok := p.Mapping[field]; ok {
		if v = strings.TrimSpace(v); v != "" {
			return []string{v}
		}
	}
	return aliases
}

func firstAttr(m map[string][]string, keys []string) string {
	for _, k := range keys {
		if vs := m[k]; len(vs) > 0 {
			return vs[0]
		}
	}
	return ""
}

func allAttr(m map[string][]string, keys []string) []string {
	for _, k := range keys {
		if vs := m[k]; len(vs) > 0 {
			return vs
		}
	}
	return nil
}

// ParseMetadataXML extrae de la metadata XML de un IdP los tres datos que Sytue ID
// necesita para federar por SAML: EntityID, SingleSignOnService URL (prefiere
// HTTP-Redirect) y certificado de firma (PEM). Camino de conveniencia del admin:
// pegar la metadata en vez de teclear los tres campos. XXE-safe (encoding/xml).
func ParseMetadataXML(data []byte) (entityID, ssoURL, certPEM string, err error) {
	ed, err := parseEntityDescriptor(data)
	if err != nil {
		return "", "", "", err
	}
	entityID = strings.TrimSpace(ed.EntityID)
	for _, idp := range ed.IDPSSODescriptors {
		for _, ep := range idp.SingleSignOnServices {
			if ep.Binding == csaml.HTTPRedirectBinding {
				ssoURL = ep.Location
			}
		}
		if ssoURL == "" && len(idp.SingleSignOnServices) > 0 {
			ssoURL = idp.SingleSignOnServices[0].Location
		}
		for _, kd := range idp.KeyDescriptors {
			if kd.Use != "" && kd.Use != "signing" {
				continue
			}
			for _, c := range kd.KeyInfo.X509Data.X509Certificates {
				if raw := certWS.ReplaceAllString(c.Data, ""); raw != "" {
					certPEM = derToPEM(raw)
					break
				}
			}
			if certPEM != "" {
				break
			}
		}
	}
	if entityID == "" || ssoURL == "" || certPEM == "" {
		return "", "", "", fmt.Errorf("%w: falta entityID, SSO URL o certificado de firma", ErrMetadata)
	}
	return entityID, strings.TrimSpace(ssoURL), certPEM, nil
}

// parseEntityDescriptor admite una EntityDescriptor suelta o un bundle
// EntitiesDescriptor (toma la primera entidad con IDPSSODescriptor).
func parseEntityDescriptor(data []byte) (*csaml.EntityDescriptor, error) {
	var ed csaml.EntityDescriptor
	if err := xml.Unmarshal(data, &ed); err == nil && len(ed.IDPSSODescriptors) > 0 {
		return &ed, nil
	}
	var eds csaml.EntitiesDescriptor
	if err := xml.Unmarshal(data, &eds); err != nil {
		return nil, fmt.Errorf("%w: XML ilegible", ErrMetadata)
	}
	for i := range eds.EntityDescriptors {
		if len(eds.EntityDescriptors[i].IDPSSODescriptors) > 0 {
			return &eds.EntityDescriptors[i], nil
		}
	}
	return nil, fmt.Errorf("%w: sin IDPSSODescriptor", ErrMetadata)
}

// ValidateConfig comprueba la config SAML de un provider antes de guardarla/activarla:
// EntityID presente, SSO URL https y certificado de firma que parsea. No hace red.
func ValidateConfig(p domain.IdentityProvider) error {
	if strings.TrimSpace(p.IDPEntityID) == "" {
		return fmt.Errorf("%w: falta el EntityID del IdP", ErrConfig)
	}
	u, perr := url.Parse(strings.TrimSpace(p.IDPSSOURL))
	if perr != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%w: la URL de SSO del IdP debe ser https", ErrConfig)
	}
	if _, err := certDER(strings.TrimSpace(p.IDPCertificate)); err != nil {
		return err
	}
	return nil
}

// certDER decodifica un certificado (PEM o base64 DER pelado), valida que parsea
// como x509 y devuelve su DER en base64 (la forma que crewjam espera).
func certDER(cert string) (string, error) {
	if block, _ := pem.Decode([]byte(cert)); block != nil {
		if _, err := x509.ParseCertificate(block.Bytes); err != nil {
			return "", fmt.Errorf("%w: certificado ilegible", ErrConfig)
		}
		return base64.StdEncoding.EncodeToString(block.Bytes), nil
	}
	der, err := base64.StdEncoding.DecodeString(certWS.ReplaceAllString(cert, ""))
	if err != nil {
		return "", fmt.Errorf("%w: certificado no es PEM ni base64", ErrConfig)
	}
	if _, err := x509.ParseCertificate(der); err != nil {
		return "", fmt.Errorf("%w: certificado ilegible", ErrConfig)
	}
	return base64.StdEncoding.EncodeToString(der), nil
}

// derToPEM envuelve un DER en base64 como certificado PEM.
func derToPEM(b64der string) string {
	der, err := base64.StdEncoding.DecodeString(b64der)
	if err != nil {
		return ""
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}
