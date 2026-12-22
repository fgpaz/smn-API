---
wiki_contract: WIKI-CONTRACT-v1
id: CMP-SMN-ENDPOINTS
kind: component
status: active
title: "Los 23 endpoints, tipos de respuesta y helpers"
links:
  supports: [RF-SMN-01, RF-SMN-02, RF-SMN-03, RF-SMN-04, RF-SMN-05, RF-SMN-06, RF-SMN-07]
  depends_on: [CMP-SMN-HTTP, CMP-SMN-SESSION]
  decided_by: [ADR-SMN-02]
  code:
    - path: endpoints.go
      role: behavior
    - path: types.go
      role: behavior
    - path: helpers.go
      role: behavior
---

# Los 23 endpoints, tipos de respuesta y helpers

## Responsabilidad

Exponer un método Go tipado por cada endpoint del APK oficial y la lógica auxiliar de ranking, alias, normalización de lugares y orden de frames.

## Diseño elegido

- `endpoints.go`: 23 métodos sobre `*Client` que llaman a `request`:
  - públicos: `SearchLocations`, `NearestLocation`;
  - pronóstico: `Today`, `Weekly`, `ForecastMap`, `ForecastUpdates`;
  - alertas y áreas: `AreaMap`, `Alerts`, `AllAlerts`, `ShortTermAlert`;
  - imágenes: `Radars`, `Satellites`, `WRF`;
  - favoritos: `Favorites`, `AddFavorite`, `RemoveFavorite`, `PinFavorite`, `UnpinFavorite`;
  - usuario: `SaveFavoriteLocation`, `SaveLastLocation`, `SaveNotifications`.
  - La sesión aporta `CreateUser` y `Authenticate`, con lo que se cubren los 23 endpoints del inventario.
- `types.go`: structs de todas las respuestas (`Location`, `LocationDetail`, `Today`, `Weekly`, `DailyForecast`, `ForecastPeriod`, `ForecastMap`, `ForecastPoint`, `ShortTermAlertFeature`, `ForecastUpdates`, `Alerts`, `AlertReport`, `AlertLevel`, `AlertWarning`, `ShortTermAlert`, `Area`, `Radar`, `Satellite`, `NumericalModel`, `Favorite`, `User`), `Geometry` con `Polygon()`/`MultiPolygon()`, `FeatureCollection[T]`, y `UnmarshalJSON` tolerantes en `Weekly` (objeto o array) y `LocationDetail` (objeto o array).
- `helpers.go`: `Place`, `NormalizeLocation`, `NormalizeLocationDetail`, `BaseName`, `IsStation`, `RankLocations`, `SortFrames`, `LatestFrame`, `ApplyAlias`, `ResolveLocation`, `ResolveWithToday`.

## Dependencias

- `CMP-SMN-HTTP` — usa la configuración y los tipos de error del transporte.
- `CMP-SMN-SESSION` — usa `request` para obtener sesión anónima, adjuntar el JWT y manejar `404`/`401`/`403`/`4xx`.

## Restricciones

- Las rutas se escriben exactamente como en el APK: `alerts/{area_id}`, `alerts/all/{area_id}` y `alerts/short_term/{location_id}`; `wrf/all` (no `forecast/wrf/all`).
- El cuerpo de las mutaciones de favoritos es un array JSON plano `[id]`, nunca un objeto.
- No se modifican las listas de entrada en `RankLocations` ni en `SortFrames`.
- `ResolveLocation`/`ResolveWithToday` aplican solo los alias de `LocationAliases`; no inventan localidades.
