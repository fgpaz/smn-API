---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-03
kind: requirement
status: active
title: "Mapa de pronóstico y fechas de actualización"
links:
  implements: [FL-SMN-03]
  code:
    - path: endpoints.go
      role: behavior
    - path: types.go
      role: behavior
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Mapa de pronóstico y fechas de actualización

## Propósito

Obtener los puntos de temperatura del mapa nacional, los polígonos de avisos a corto plazo y las fechas de última actualización de los productos del SMN.

## Comportamiento ordenado

- `ForecastMap(ctx)` llama a `GET forecast/map` y devuelve `*ForecastMap`:
  - `GeoJSON FeatureCollection[ForecastPoint]`: `features[].geometry` (`Point`) y `properties{iconId, temperature, name}`.
  - `ShortTermAlerts FeatureCollection[ShortTermAlertFeature]`: `features[].geometry` (`Polygon`) y `properties{duration, title, zones}`.
- `ForecastUpdates(ctx)` llama a `GET forecast/updates` y devuelve `*ForecastUpdates`:
  - `last_current_forecast_update`, `last_alerts_update`, `last_alerts_warning_update`, `last_extreme_temp_update`, `last_alert_short_term_update`, `day_part_update`.
- `404` o respuesta vacía devuelve `nil, nil`.

## Superficies

- `api` — un programa Go que importa `smnapi` — consulta el mapa de temperaturas/ACP y las fechas de actualización.

## Entradas/salidas tipadas

- Entrada: `ctx context.Context`.
- Salida: `*ForecastMap`, `*ForecastUpdates`.

```go
type ForecastMap struct {
	GeoJSON         FeatureCollection[ForecastPoint]         `json:"geojson"`
	ShortTermAlerts FeatureCollection[ShortTermAlertFeature] `json:"short_term_alerts"`
}

type FeatureCollection[T any] struct {
	Type     string `json:"type"`
	Features []T    `json:"features"`
}
```

## Errores

### E1 · api_http_error

«smnapi: GET forecast/map: HTTP 403»

La API exige un JWT anónimo válido para estas rutas.

### E2 · retries_exhausted

«smnapi: GET forecast/updates failed after 4 attempts: ...»

Los `5xx` se reintentan con backoff y al agotarse devuelven el error envuelto.

## Criterios de aceptación

1. `ForecastMap` decodifica los puntos de temperatura tipados (`iconId`, `temperature`, `name`) y los polígonos ACP con `duration`, `title` y `zones`.
2. `ForecastUpdates` devuelve las fechas de última actualización y `day_part_update`.
3. Ante `5xx` reintenta con backoff y, si se agotan los intentos, devuelve error.
