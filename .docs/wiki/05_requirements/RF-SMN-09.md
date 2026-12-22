---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-09
kind: requirement
status: active
title: "Transporte HTTP tolerante a fallas y semántica de errores"
links:
  implements: [FL-SMN-06]
  code:
    - path: client.go
      role: behavior
    - path: config.go
      role: behavior
    - path: client_test.go
      role: test
---

# Transporte HTTP tolerante a fallas y semántica de errores

## Propósito

Centralizar la configuración del cliente, los encabezados HTTP, los reintentos, la interpretación de códigos de estado y los errores tipados que usan todos los endpoints.

## Comportamiento ordenado

- `New(opts...)` fija: `baseURL` = `SMN_BASE_URL` o `https://apimobilecloud.smn.gob.ar/api/`; `http.Client` con timeout de 40 s (`AppTimeout`); `apiKey` = `SMN_APP_TOKEN` (vacío si no está definida: no hay clave embebida en el repositorio); `deviceType` = `ANDROID`; 4 intentos; backoff base de 500 ms.
- La API key es propia y la entregó directamente el SMN. Si falta, `CreateUser`, `Authenticate` y las llamadas autenticadas devuelven `ErrMissingAPIKey` sin hacer pedido HTTP; las rutas públicas siguen funcionando.
- Opciones: `WithBaseURL`, `WithHTTPClient`, `WithAPIKey`, `WithDeviceType`, `WithAttempts`, `WithBackoff`, `WithToken`.
- `BaseURL()` devuelve la URL efectiva (siempre terminada en `/`).
- Cada pedido envía `Accept: application/json`, `User-Agent: smn-API/1.0 (+https://github.com/fgpaz/smn-API)`, `Content-Type: application/json` cuando hay cuerpo y `Authorization: Bearer <token>` cuando corresponde.
- Ante error de red/lectura o status `>= 500` se reintenta hasta `attempts` veces esperando `backoff × 2^intento` (respetando la cancelación del contexto). Si se agotan, devuelve un error que envuelve el último fallo.
- `404` y `2xx` con cuerpo vacío → `(nil, nil)`.
- `401/403` en llamadas autenticadas → invalida el token y reintenta una vez; si persiste, `*APIError`.
- Otros `4xx` → `*APIError{Method, Path, StatusCode, Body}` sin reintentar.
- JSON inválido → error con método y ruta.
- Constantes exportadas: `DefaultBaseURL`, `EnvAPIKey` (`SMN_APP_TOKEN`), `EnvBaseURL` (`SMN_BASE_URL`), `DeviceTypeAndroid`, `DeviceTypeIOS`, `AppTimeout` (40 s), `RefetchInterval` (15 min), `WeatherForecastRefetchInterval` (5 min), `AlertsRefetchInterval` (5 min), `ShortTermAlertRefetchInterval` (2 min), `HTTPCodeOK` (200), `HTTPCodeNoContent` (204), `HTTPCodeUnauthorized` (401), `HTTPCodeNotFound` (404), `HTTPCodeError` (500), `LocationAliases`, `StationMarkers`, `PollIntervals`.
- `APIKey()` devuelve el valor de `SMN_APP_TOKEN`; `ErrMissingAPIKey` es el error tipado cuando no hay API key.

## Superficies

- `api` — un programa Go que importa `smnapi` — configura el cliente y recibe resultados o `*APIError`.

## Entradas/salidas tipadas

- Entrada: `Option` (funciones `With*`), `context.Context`.
- Salida: resultados tipados de cada endpoint, `*APIError{Method string, Path string, StatusCode int, Body string}`, `error`.

```go
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}
```

## Errores

### E1 · api_http_error

«smnapi: GET forecast/today/137: HTTP 400: bad request body»

Cualquier `4xx` no cubierto por la renovación de token o la ausencia de datos devuelve `*APIError` con método, ruta, código y cuerpo (recortado a 300 caracteres en el mensaje).

### E2 · retries_exhausted

«smnapi: GET radars/all failed after 4 attempts: smnapi: GET radars/all: HTTP 500»

Cuando todos los intentos terminan en `5xx` o error de red.

### E3 · context_cancelled

«context canceled»

Si el contexto se cancela durante un reintento, se devuelve el error del contexto.

## Criterios de aceptación

1. Ante `5xx` reintenta con backoff exponencial y devuelve el resultado si un intento posterior tiene éxito.
2. Si se agotan los intentos devuelve un error que envuelve el último fallo.
3. `404` y `200` sin cuerpo se devuelven como `(nil, nil)`.
4. Un `4xx` distinto de `404/401/403` devuelve `*APIError` con método, ruta, código y cuerpo, sin reintentar.
5. `New` aplica los valores por defecto (URL base, tipo de dispositivo, timeout, intentos, backoff) y las opciones y variables de entorno los sobrescriben; la API key sale de `SMN_APP_TOKEN` o `WithAPIKey`, y sin clave las rutas protegidas devuelven `ErrMissingAPIKey` sin hacer pedido HTTP.
6. Las constantes de tiempo, intervalos, códigos HTTP, alias y marcadores de estación tienen los valores extraídos de la app oficial; no hay ninguna API key embebida en el código.
