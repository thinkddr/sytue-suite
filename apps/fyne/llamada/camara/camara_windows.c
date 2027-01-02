// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

// La cámara de Windows: Media Foundation, con un IMFSourceReader que convierte a NV12
// (MF_SOURCE_READER_ENABLE_VIDEO_PROCESSING) y un hilo que lee en síncrono y deja el
// último fotograma en I420. Go lo lee a su ritmo, como en los demás sistemas.

#define COBJMACROS
#include <windows.h>
#include <mfapi.h>
#include <mfidl.h>
#include <mfreadwrite.h>
#include <mferror.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include "camara_windows.h"

static CRITICAL_SECTION mu, vida; // mu: el último fotograma; vida: abrir y cerrar
static INIT_ONCE unaVez = INIT_ONCE_STATIC_INIT;
static uint8_t *ultimo;
static int ultimoCap, ultimoAncho, ultimoAlto;
static long ultimaSec;
static HANDLE hilo;
// genActual sube al cerrar: un hilo de otra generación ya no escribe y sale.
static volatile LONG genActual;

// Lo de cada hilo lector, suyo: su referencia al lector y el tamaño de SU formato. Si el
// hilo no acaba a tiempo al cerrar (un ReadSample que no vuelve), nadie libera nada que
// use: lo suelta él al salir. Antes se liberaba el lector global con el hilo dentro.
typedef struct {
	IMFSourceReader *lector;
	UINT32 ancho, alto;
	INT32 paso;
	LONG gen;
} hiloCam;

static BOOL CALLBACK iniciar(PINIT_ONCE o, PVOID p, PVOID *c) {
	InitializeCriticalSection(&mu);
	InitializeCriticalSection(&vida);
	return TRUE;
}

static DWORD WINAPI leerSiempre(LPVOID p) {
	hiloCam *c = p;
	HRESULT co = CoInitializeEx(NULL, COINIT_MULTITHREADED);
	HRESULT mf = MFStartup(MF_VERSION, MFSTARTUP_NOSOCKET);
	while (genActual == c->gen) {
		DWORD flujo, banderas;
		LONGLONG t;
		IMFSample *m = NULL;
		if (FAILED(IMFSourceReader_ReadSample(c->lector, MF_SOURCE_READER_FIRST_VIDEO_STREAM, 0, &flujo, &banderas, &t, &m))) break;
		if (banderas & MF_SOURCE_READERF_ENDOFSTREAM) { if (m) IMFSample_Release(m); break; }
		if (m == NULL) continue;
		IMFMediaBuffer *b = NULL;
		if (SUCCEEDED(IMFSample_ConvertToContiguousBuffer(m, &b))) {
			BYTE *d; DWORD n;
			if (SUCCEEDED(IMFMediaBuffer_Lock(b, &d, NULL, &n))) {
				UINT32 anchoMF = c->ancho, altoMF = c->alto;
				INT32 paso = c->paso != 0 ? c->paso : (INT32)anchoMF;
				int absPaso = paso < 0 ? -paso : paso;
				int w = (int)anchoMF & ~1, h = (int)altoMF & ~1, tam = w * h * 3 / 2;
				if (absPaso >= w && (DWORD)((size_t)absPaso * (size_t)altoMF * 3 / 2) <= n) {
					EnterCriticalSection(&mu);
					if (genActual == c->gen && ultimoCap < tam) { free(ultimo); ultimo = malloc(tam); ultimoCap = ultimo ? tam : 0; }
					if (genActual == c->gen && ultimo) {
						for (int f = 0; f < h; f++) {
							int srcF = paso < 0 ? ((int)altoMF - 1 - f) : f;
							memcpy(ultimo + f * w, d + (size_t)srcF * (size_t)absPaso, w);
						}
						const uint8_t *uv = d + (size_t)absPaso * (size_t)altoMF;
						uint8_t *u = ultimo + w * h, *v = u + (w / 2) * (h / 2);
						for (int f = 0; f < h / 2; f++) {
							int srcF = paso < 0 ? ((int)(altoMF / 2) - 1 - f) : f;
							const uint8_t *filaUV = uv + (size_t)srcF * (size_t)absPaso;
							for (int x = 0; x < w / 2; x++) {
								u[f * (w / 2) + x] = filaUV[2 * x];
								v[f * (w / 2) + x] = filaUV[2 * x + 1];
							}
						}
						ultimoAncho = w; ultimoAlto = h; ultimaSec++;
					}
					LeaveCriticalSection(&mu);
				}
				IMFMediaBuffer_Unlock(b);
			}
			IMFMediaBuffer_Release(b);
		}
		IMFSample_Release(m);
	}
	IMFSourceReader_Release(c->lector);
	free(c);
	if (SUCCEEDED(mf)) MFShutdown();
	if (SUCCEEDED(co)) CoUninitialize();
	return 0;
}

static IMFActivate **enumerar(UINT32 *n) {
	IMFAttributes *a = NULL;
	IMFActivate **ds = NULL;
	*n = 0;
	if (FAILED(MFCreateAttributes(&a, 1))) return NULL;
	IMFAttributes_SetGUID(a, &MF_DEVSOURCE_ATTRIBUTE_SOURCE_TYPE, &MF_DEVSOURCE_ATTRIBUTE_SOURCE_TYPE_VIDCAP_GUID);
	if (FAILED(MFEnumDeviceSources(a, &ds, n))) ds = NULL;
	IMFAttributes_Release(a);
	return ds;
}

static int abrirCam(const wchar_t *id, int ancho, int alto, int fps);

int sytueCamAbrir(const wchar_t *id, int ancho, int alto, int fps) {
	InitOnceExecuteOnce(&unaVez, iniciar, NULL, NULL);
	EnterCriticalSection(&vida);
	sytueCamCerrar();
	int r = abrirCam(id, ancho, alto, fps);
	LeaveCriticalSection(&vida);
	return r;
}

static int abrirCam(const wchar_t *id, int ancho, int alto, int fps) {
	HRESULT co = CoInitializeEx(NULL, COINIT_MULTITHREADED);
	int res = -1;
	if (FAILED(MFStartup(MF_VERSION, MFSTARTUP_NOSOCKET))) {
		if (SUCCEEDED(co)) CoUninitialize();
		return -1;
	}
	UINT32 n;
	IMFActivate **ds = enumerar(&n);
	if (ds == NULL || n == 0) { CoTaskMemFree(ds); goto fin; }
	IMFActivate *elegido = ds[0];
	for (UINT32 i = 0; id != NULL && id[0] != 0 && i < n; i++) {
		WCHAR *enlace = NULL; UINT32 largo;
		if (SUCCEEDED(IMFActivate_GetAllocatedString(ds[i], &MF_DEVSOURCE_ATTRIBUTE_SOURCE_TYPE_VIDCAP_SYMBOLIC_LINK, &enlace, &largo))) {
			if (wcscmp(enlace, id) == 0) elegido = ds[i];
			CoTaskMemFree(enlace);
		}
	}
	IMFMediaSource *fuente = NULL;
	HRESULT hr = IMFActivate_ActivateObject(elegido, &IID_IMFMediaSource, (void **)&fuente);
	for (UINT32 i = 0; i < n; i++) IMFActivate_Release(ds[i]);
	CoTaskMemFree(ds);
	// E_ACCESSDENIED: Configuración > Privacidad > Cámara la tiene apagada para las apps.
	if (hr == E_ACCESSDENIED) { res = -2; goto fin; }
	if (FAILED(hr)) goto fin;
	IMFAttributes *a = NULL;
	IMFSourceReader *lector = NULL;
	MFCreateAttributes(&a, 1);
	IMFAttributes_SetUINT32(a, &MF_SOURCE_READER_ENABLE_VIDEO_PROCESSING, TRUE);
	hr = MFCreateSourceReaderFromMediaSource(fuente, a, &lector);
	IMFAttributes_Release(a);
	IMFMediaSource_Release(fuente);
	if (FAILED(hr)) goto fin;
	IMFMediaType *t = NULL;
	MFCreateMediaType(&t);
	IMFMediaType_SetGUID(t, &MF_MT_MAJOR_TYPE, &MFMediaType_Video);
	IMFMediaType_SetGUID(t, &MF_MT_SUBTYPE, &MFVideoFormat_NV12);
	// MFSetAttributeSize y MFSetAttributeRatio son en línea de C++: en C es el UINT64
	// con el primero en la mitad alta.
	IMFMediaType_SetUINT64(t, &MF_MT_FRAME_SIZE, ((UINT64)(UINT32)ancho << 32) | (UINT32)alto);
	if (fps > 0) IMFMediaType_SetUINT64(t, &MF_MT_FRAME_RATE, ((UINT64)(UINT32)fps << 32) | 1);
	hr = IMFSourceReader_SetCurrentMediaType(lector, MF_SOURCE_READER_FIRST_VIDEO_STREAM, NULL, t);
	IMFMediaType_Release(t);
	if (FAILED(hr)) {
		// Sin ese tamaño: NV12 al que tenga la cámara.
		MFCreateMediaType(&t);
		IMFMediaType_SetGUID(t, &MF_MT_MAJOR_TYPE, &MFMediaType_Video);
		IMFMediaType_SetGUID(t, &MF_MT_SUBTYPE, &MFVideoFormat_NV12);
		hr = IMFSourceReader_SetCurrentMediaType(lector, MF_SOURCE_READER_FIRST_VIDEO_STREAM, NULL, t);
		IMFMediaType_Release(t);
		if (FAILED(hr)) { IMFSourceReader_Release(lector); goto fin; }
	}
	hiloCam *c = calloc(1, sizeof *c);
	if (c == NULL) { IMFSourceReader_Release(lector); goto fin; }
	c->lector = lector; // la referencia pasa al hilo
	c->gen = genActual;
	IMFMediaType *actual = NULL;
	if (SUCCEEDED(IMFSourceReader_GetCurrentMediaType(lector, MF_SOURCE_READER_FIRST_VIDEO_STREAM, &actual))) {
		UINT64 tam = 0;
		IMFMediaType_GetUINT64(actual, &MF_MT_FRAME_SIZE, &tam);
		c->ancho = (UINT32)(tam >> 32);
		c->alto = (UINT32)tam;
		UINT32 paso = 0;
		if (SUCCEEDED(IMFMediaType_GetUINT32(actual, &MF_MT_DEFAULT_STRIDE, &paso))) {
			c->paso = (INT32)paso;
		}
		IMFMediaType_Release(actual);
	}
	hilo = CreateThread(NULL, 0, leerSiempre, c, 0, NULL);
	if (hilo == NULL) { IMFSourceReader_Release(lector); free(c); goto fin; }
	res = 0;
fin:
	MFShutdown();
	if (SUCCEEDED(co)) CoUninitialize();
	return res;
}

int sytueCamLeer(uint8_t *dst, int cap, int *ancho, int *alto, long *secuencia) {
	InitOnceExecuteOnce(&unaVez, iniciar, NULL, NULL);
	int r = 0;
	EnterCriticalSection(&mu);
	*ancho = ultimoAncho; *alto = ultimoAlto;
	int n = ultimoAncho * ultimoAlto * 3 / 2;
	if (ultimo && ultimaSec != *secuencia && n > 0 && n <= cap) {
		memcpy(dst, ultimo, n);
		*secuencia = ultimaSec;
		r = 1;
	}
	LeaveCriticalSection(&mu);
	return r;
}

void sytueCamCerrar(void) {
	InitOnceExecuteOnce(&unaVez, iniciar, NULL, NULL);
	EnterCriticalSection(&vida);
	InterlockedIncrement(&genActual);
	if (hilo) {
		// Sin INFINITE: una cámara que deja de dar fotogramas colgaría a quien cierra. Si
		// no acaba a tiempo, el hilo sigue con su referencia al lector y la suelta él.
		WaitForSingleObject(hilo, 2000);
		CloseHandle(hilo);
		hilo = NULL;
	}
	EnterCriticalSection(&mu);
	ultimoAncho = ultimoAlto = 0;
	LeaveCriticalSection(&mu);
	LeaveCriticalSection(&vida);
}

int sytueCamLista(wchar_t *dst, int cap) {
	if (dst == NULL || cap <= 0) return 0;
	dst[0] = 0;
	HRESULT co = CoInitializeEx(NULL, COINIT_MULTITHREADED);
	if (FAILED(MFStartup(MF_VERSION, MFSTARTUP_NOSOCKET))) {
		if (SUCCEEDED(co)) CoUninitialize();
		return 0;
	}
	UINT32 n;
	IMFActivate **ds = enumerar(&n);
	int usado = 0;
	for (UINT32 i = 0; ds && i < n; i++) {
		WCHAR *enlace = NULL, *nombre = NULL; UINT32 l1, l2;
		IMFActivate_GetAllocatedString(ds[i], &MF_DEVSOURCE_ATTRIBUTE_SOURCE_TYPE_VIDCAP_SYMBOLIC_LINK, &enlace, &l1);
		IMFActivate_GetAllocatedString(ds[i], &MF_DEVSOURCE_ATTRIBUTE_FRIENDLY_NAME, &nombre, &l2);
		if (enlace && nombre && usado + (int)(l1 + l2) + 3 < cap) {
			int k = swprintf(dst + usado, cap - usado, L"%ls\t%ls\n", enlace, nombre);
			if (k > 0 && usado + k < cap) {
				usado += k;
			}
		}
		CoTaskMemFree(enlace);
		CoTaskMemFree(nombre);
		IMFActivate_Release(ds[i]);
	}
	CoTaskMemFree(ds);
	MFShutdown();
	if (SUCCEEDED(co)) CoUninitialize();
	return usado;
}
