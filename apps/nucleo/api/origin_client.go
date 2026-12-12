// SPDX-License-Identifier: Apache-2.0
package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// ErrExternalOrigin rejects discovery or credentials crossing an unapproved origin.
var ErrExternalOrigin = errors.New("api: external HTTPS origin rejected")

// PublicHTTPSClient extends the native transport for user-selected public services.
// Origins are exact, redirects and proxies are disabled, and default dialing pins
// public DNS results. An injected client is trusted application/test plumbing.
func PublicHTTPSClient(base *http.Client, origins ...string) (*http.Client, error) {
	allowed := make(map[string]struct{}, len(origins))
	for _, raw := range origins {
		origin, err := PublicHTTPSOrigin(raw)
		if err != nil {
			return nil, err
		}
		allowed[origin] = struct{}{}
	}
	var client http.Client
	if base != nil {
		client = *base
	} else {
		transport, ok := Transporte.(*http.Transport)
		if !ok {
			return nil, ErrExternalOrigin
		}
		t := transport.Clone()
		t.Proxy = nil
		t.DialContext = dialPublicHTTPS
		client.Transport = t
	}
	if client.Transport == nil {
		client.Transport = Transporte
	}
	client.Transport = originTransport{base: client.Transport, origins: allowed}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client, nil
}

// PublicHTTPSOrigin accepts an HTTPS authority without credentials or local IPs.
func PublicHTTPSOrigin(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" || strings.HasSuffix(u.Hostname(), ".") || strings.ContainsAny(u.Hostname(), "%\x00 ") {
		return "", ErrExternalOrigin
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return "", ErrExternalOrigin
	}
	if ip, err := netip.ParseAddr(host); err == nil && !publicAddress(ip) {
		return "", ErrExternalOrigin
	}
	return "https://" + strings.ToLower(u.Host), nil
}

type originTransport struct {
	base    http.RoundTripper
	origins map[string]struct{}
}

func (t originTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	origin, err := PublicHTTPSOrigin(r.URL.String())
	if err != nil {
		return nil, ErrExternalOrigin
	}
	if _, ok := t.origins[origin]; !ok {
		return nil, ErrExternalOrigin
	}
	return t.base.RoundTrip(r)
}

func publicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsValid() && ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !netip.MustParsePrefix("100.64.0.0/10").Contains(ip) && !netip.MustParsePrefix("198.18.0.0/15").Contains(ip)
}

func dialPublicHTTPS(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, ErrExternalOrigin
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		return nil, ErrExternalOrigin
	}
	for _, ip := range ips {
		if !publicAddress(ip) {
			return nil, ErrExternalOrigin
		}
	}
	dialer := net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}
	for _, ip := range ips {
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, ErrExternalOrigin
}

// FetchPublicHTTPSImage descarga una imagen rasterizada desde una URL pública HTTPS
// (puerto 443, sin credenciales ni IP privadas/reservadas), revalidando cada salto de
// redirección (hasta 6) y comprobando el formato rasterizado por firma binaria (sin SVG).
// Reutiliza PublicHTTPSOrigin y dialPublicHTTPS para no duplicar la validación anti-SSRF.
func FetchPublicHTTPSImage(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = 10 << 20
	}
	const maxRedirects = 6
	client, err := newPublicImageHTTPClient()
	if err != nil {
		return nil, err
	}
	actual := strings.TrimSpace(rawURL)
	for salto := 0; salto <= maxRedirects; salto++ {
		u, err := validatePublicHTTPSImageURL(actual)
		if err != nil {
			return nil, err
		}
		resp, err := doPublicImageRequest(ctx, client, u.String())
		if err != nil {
			return nil, err
		}
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			actual, err = nextImageRedirect(u, resp, salto, maxRedirects)
			if err != nil {
				return nil, err
			}
			continue
		}
		return readRasterImageResponse(resp, maxBytes)
	}
	return nil, fmt.Errorf("api: demasiadas redirecciones al bajar imagen")
}

func newPublicImageHTTPClient() (*http.Client, error) {
	transport, ok := Transporte.(*http.Transport)
	if !ok {
		return nil, ErrExternalOrigin
	}
	t := transport.Clone()
	t.Proxy = nil
	t.DialContext = dialPublicHTTPS
	return &http.Client{
		Transport:     t,
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

func validatePublicHTTPSImageURL(raw string) (*url.URL, error) {
	if _, err := PublicHTTPSOrigin(raw); err != nil {
		return nil, err
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Port() != "" && u.Port() != "443") {
		return nil, ErrExternalOrigin
	}
	return u, nil
}

func doPublicImageRequest(ctx context.Context, client *http.Client, target string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "image/webp,image/png,image/jpeg,image/gif,image/bmp,*/*;q=0.1")
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; SytueMail/1.0)")
	return client.Do(req)
}

func nextImageRedirect(u *url.URL, resp *http.Response, salto, maxRedirects int) (string, error) {
	loc := resp.Header.Get("Location")
	_ = resp.Body.Close()
	if loc == "" || salto == maxRedirects {
		return "", fmt.Errorf("api: demasiadas redirecciones al bajar imagen")
	}
	next, err := u.Parse(loc)
	if err != nil {
		return "", ErrExternalOrigin
	}
	return next.String(), nil
}

func readRasterImageResponse(resp *http.Response, maxBytes int64) ([]byte, error) {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api: imagen remota devolvió %d", resp.StatusCode)
	}
	ct := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	if ct == "image/svg+xml" {
		return nil, fmt.Errorf("api: formato de imagen no admitido: %s", ct)
	}
	if resp.ContentLength > maxBytes {
		return nil, fmt.Errorf("api: imagen demasiado grande")
	}
	datos, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(datos)) > maxBytes {
		return nil, fmt.Errorf("api: imagen demasiado grande")
	}
	if !esImagenRaster(datos) {
		return nil, fmt.Errorf("api: contenido remoto no es una imagen rasterizada")
	}
	return datos, nil
}

func esImagenRaster(datos []byte) bool {
	if len(datos) < 3 {
		return false
	}
	switch {
	case len(datos) >= 8 && bytes.Equal(datos[:8], []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}):
		return true // PNG
	case datos[0] == 0xff && datos[1] == 0xd8 && datos[2] == 0xff:
		return true // JPEG
	case len(datos) >= 6 && (bytes.Equal(datos[:6], []byte("GIF87a")) || bytes.Equal(datos[:6], []byte("GIF89a"))):
		return true // GIF
	case len(datos) >= 12 && bytes.Equal(datos[:4], []byte("RIFF")) && bytes.Equal(datos[8:12], []byte("WEBP")):
		return true // WebP
	case datos[0] == 'B' && datos[1] == 'M':
		return true // BMP
	case len(datos) >= 4 && bytes.Equal(datos[:4], []byte{0x00, 0x00, 0x01, 0x00}):
		return true // ICO
	}
	return false
}
