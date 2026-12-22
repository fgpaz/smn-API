---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-04
kind: requirement
status: active
title: "Áreas de alerta y alertas por área"
links:
  implements: [FL-SMN-02]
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

# Áreas de alerta y alertas por área

## Propósito

Obtener las áreas de alerta del SMN y las alertas vigentes de un área, con sus reportes, niveles, avisos diarios e instrucciones.

## Comportamiento ordenado

- `AreaMap(ctx)` llama a `GET locations/areas/map` y devuelve `[]Area` (~171). Cada `Area` tiene: `level`, `id`, `name`, `level_alert`, `level_warning`, `level_cold`, `level_heat`, `provinces[]{id, name, departments[]{id, name}}`, `alerts[]`, `warnings[]`, `alerts_events[]`, `warnings_events[]` y `geometry` (`MultiPolygon`).
- `Alerts(ctx, areaID)` llama a `GET alerts/{area_id}` (id de **área**, `area_smn_api_id`) y devuelve `*Alerts`:
  - `updated_date`, `updated_date_string`, `reports`, `warnings`.
  - `AlertReport`: `event_type{id, level, type, smn_api_id, name}`, `levels[]{description, instruction, level{enum, id, description, color}}`.
  - `AlertWarning`: `alert_date`, `alert_date_string`, `max_level`, `events[]{event, max_level, level_early_morning, level_morning, level_afternoon, level_night}`.
- `AllAlerts(ctx, areaID)` llama a `GET alerts/all/{area_id}`, desenvuelve `{"alerts": {...}}` y devuelve `*Alerts` con el mismo tipo.
- Un área sin alerta responde `200` con `reports: []` (no es error). Un id de localidad (p. ej. 4864) responde `404` y el cliente devuelve `nil, nil`.
- `Area.Geometry` es `Geometry{Type, Coordinates}`; `Geometry.MultiPolygon()` decodifica `[][][][]float64`.

## Superficies

- `api` — un programa Go que importa `smnapi` — lista las áreas y consulta alertas por id de área.

## Entradas/salidas tipadas

- Entrada: `ctx context.Context`, `areaID int`.
- Salida: `[]Area`, `*Alerts`.

```go
type Alerts struct {
	UpdatedDate       string         `json:"updated_date"`
	UpdatedDateString string         `json:"updated_date_string"`
	Reports            []AlertReport `json:"reports"`
	Warnings           []AlertWarning `json:"warnings"`
}
```

## Errores

### E1 · api_http_error

«smnapi: GET alerts/762: HTTP 403»

Un `401/403` tras renovar el token o cualquier otro `4xx` distinto de `404` produce `*APIError`. Nota: el `404` (por ejemplo al pasar un id de localidad) no es error: se devuelve `nil, nil`.

### E2 · retries_exhausted

«smnapi: GET locations/areas/map failed after 4 attempts: ...»

Si el servicio no responde tras los reintentos, se devuelve el error envuelto.

## Criterios de aceptación

1. `AreaMap` devuelve las áreas con niveles, provincias/departamentos y geometría `MultiPolygon` decodificable.
2. `Alerts(ctx, areaID)` consulta `alerts/{area_id}` y decodifica `reports` y `warnings` con sus niveles y períodos.
3. `AllAlerts(ctx, areaID)` consulta `alerts/all/{area_id}` y desenvuelve la clave `alerts`.
4. Un id de localidad en `Alerts`/`AllAlerts` (`404`) devuelve `(nil, nil)`.
