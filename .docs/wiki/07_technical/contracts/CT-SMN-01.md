---
wiki_contract: WIKI-CONTRACT-v1
id: CT-SMN-01
kind: contract
status: active
title: "Contrato público del package smnapi y la CLI smn"
links:
  supports: [RF-SMN-01, RF-SMN-02, RF-SMN-03, RF-SMN-04, RF-SMN-05, RF-SMN-06, RF-SMN-07, RF-SMN-08, RF-SMN-09, RF-SMN-10]
  code:
    - path: client.go
      role: behavior
    - path: session.go
      role: behavior
    - path: endpoints.go
      role: behavior
    - path: types.go
      role: behavior
    - path: helpers.go
      role: behavior
    - path: config.go
      role: behavior
    - path: cmd/smn/main.go
      role: behavior
---

# Contrato público del package smnapi y la CLI smn

## Consumidor

- `fgpaz/clima` (backend Go, superficie `api`) y cualquier otro programa Go que importe `github.com/fgpaz/smn-API`.
- Personas o scripts que ejecutan `smn` (superficie `cli`).

## Operaciones

### Go (`package smnapi`)

- **Construcción:** `New(opts ...Option) *Client`; opciones `WithBaseURL`, `WithHTTPClient`, `WithAPIKey`, `WithDeviceType`, `WithAttempts`, `WithBackoff`, `WithToken`; métodos `BaseURL()`, `Token()`, `User()`. La API key se toma de `SMN_APP_TOKEN` si no se pasa `WithAPIKey`.
- **Públicos:** `SearchLocations(ctx, text) ([]Location, error)`, `NearestLocation(ctx, lat, lon) (*LocationDetail, error)`.
- **Sesión:** `CreateUser(ctx) (*User, error)`, `Authenticate(ctx, username) (*User, error)`.
- **Pronóstico:** `Today(ctx, locationID) (*Today, error)`, `Weekly(ctx, locationID) (*Weekly, error)`, `ForecastMap(ctx) (*ForecastMap, error)`, `ForecastUpdates(ctx) (*ForecastUpdates, error)`.
- **Alertas y áreas:** `AreaMap(ctx) ([]Area, error)`, `Alerts(ctx, areaID) (*Alerts, error)`, `AllAlerts(ctx, areaID) (*Alerts, error)`, `ShortTermAlert(ctx, locationID) (*ShortTermAlert, error)`.
- **Imágenes:** `Radars(ctx) ([]Radar, error)`, `Satellites(ctx) ([]Satellite, error)`, `WRF(ctx) ([]NumericalModel, error)`.
- **Favoritos:** `Favorites(ctx) ([]Favorite, error)`, `AddFavorite(ctx, locationID) error`, `RemoveFavorite(ctx, locationID) error`, `PinFavorite(ctx, locationID) error`, `UnpinFavorite(ctx, locationID) error`.
- **Preferencias:** `SaveFavoriteLocation(ctx, smnAPIID) error`, `SaveLastLocation(ctx, lat, lon) (*LocationDetail, error)`, `SaveNotifications(ctx, pushToken, receivePush) error`.
- **Helpers:** `ResolveLocation(ctx, text) (*Location, error)`, `ResolveWithToday(ctx, text) (*ResolvedToday, error)`, `RankLocations(results, query) []Location`, `ApplyAlias(text) string`, `BaseName(name) string`, `IsStation(name) bool`, `SortFrames(urls) []string`, `LatestFrame(urls) string`, `NormalizeLocation`, `NormalizeLocationDetail`, `Geometry.Polygon()`, `Geometry.MultiPolygon()`.
- **Constantes:** `DefaultBaseURL`, `EnvAPIKey`, `EnvBaseURL`, `DeviceTypeAndroid`, `DeviceTypeIOS`, `AppTimeout`, `RefetchInterval`, `WeatherForecastRefetchInterval`, `AlertsRefetchInterval`, `ShortTermAlertRefetchInterval`, `HTTPCodeOK`, `HTTPCodeNoContent`, `HTTPCodeUnauthorized`, `HTTPCodeNotFound`, `HTTPCodeError`, `LocationAliases`, `StationMarkers`, `PollIntervals`, `APIKey()`, `ErrMissingAPIKey`.

### CLI (`smn`)

- `smn [--compact] [--base-url URL] [--token JWT] <comando> [argumentos]`
- Comandos: `search`, `nearest`, `resolve`, `today`, `weekly`, `areas`, `alerts`, `alerts-all`, `short-term`, `map`, `updates`, `radars`, `satellites`, `wrf`, `favorites list|add|remove|pin|unpin`, `save-favorite`, `save-last`, `save-notifications`, `auth`, `help`.
- Salida JSON por stdout; errores por stderr con prefijo `error:` y código de salida 1.

## Errores

- `ErrMissingAPIKey`: no hay API key configurada (`SMN_APP_TOKEN` vacío y sin `WithAPIKey`); las rutas protegidas devuelven este error sin hacer pedido HTTP y las públicas siguen funcionando.
- `*APIError{Method, Path, StatusCode, Body}`: se devuelve cuando la API responde un `4xx` inesperado o un `401/403` que persiste tras renovar el token.
- Error envuelto `smnapi: <MÉTODO> <ruta> failed after <N> attempts: <causa>`: cuando se agotan los reintentos ante `5xx` o fallo de red.
- Error de contexto (`context.Canceled`, `context.DeadlineExceeded`): si el contexto vence o se cancela.
- `smnapi: decode response of <MÉTODO> <ruta>: ...`: respuesta `2xx` con JSON inválido para el tipo esperado.
- `smnapi: geometry is not a Polygon` / `is not a MultiPolygon`: `Geometry.Polygon()`/`MultiPolygon()` con otro `type`.
- `404` y `2xx` sin cuerpo **no** son error: devuelven `(nil, nil)` / slice `nil` y `error == nil`.

## Compatibilidad

- Ruta del módulo y package: `github.com/fgpaz/smn-API` / `smnapi`.
- Requiere Go 1.22 o superior; cero dependencias externas.
- Los cambios de firma en métodos exportados, tipos o constantes son incompatibles: actualizar este contrato y los tests en el mismo cambio.
- La API del SMN es no oficial y puede cambiar sin aviso; si cambia, actualizar `docs/ENDPOINTS.md`, `types.go`, `config.go` y los tests.
- El cuerpo de `locations/favorites/{add,remove,pin,unpin}` es `[id]` (array JSON), no un objeto; se mantiene así por contrato con el SMN.
- El JWT no se persiste: quien necesite reutilizarlo puede guardar `c.Token()` y pasarlo con `WithToken`.
