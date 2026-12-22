---
wiki_contract: WIKI-CONTRACT-v1
id: FL-SMN-02
kind: flow
status: active
title: "Consultar áreas, alertas por área y avisos a corto plazo"
links:
  fulfills: [RS-SMN-02]
---

# Consultar áreas, alertas por área y avisos a corto plazo

## Objetivo

Obtener las áreas de alerta del SMN, las alertas vigentes de un área y el aviso a corto plazo (ACP) de una localidad.

## Alcance

Cubre `AreaMap`, `Alerts`, `AllAlerts`, `ShortTermAlert` y el consumo de `ForecastMap` a nivel de polígonos ACP. No cubre el pronóstico puntual ni las imágenes.

## Actores

- Un programa Go que importa `github.com/fgpaz/smn-API` (package `smnapi`).
- La API móvil del SMN en `https://apimobilecloud.smn.gob.ar/api/`.

## Pre/postcondiciones

- **Pre:** se parte de una localidad con `LocationSMNAPIID` y `AreaSMNAPIID`, o de un `area_smn_api_id` conocido.
- **Post:** se obtienen `[]Area`, `*Alerts` o `*ShortTermAlert`; si no hay datos (`404` o cuerpo vacío), `nil` sin error.

## Secuencia

### P1 · Obtener las áreas de alerta

`AreaMap(ctx)` llama a `GET locations/areas/map` y devuelve las ~171 áreas con niveles, provincias, departamentos y geometría `MultiPolygon`.

### P2 · Ubicar el área de la localidad

Cada `Location` trae `AreaSMNAPIID` (`area_smn_api_id`). Ese es el id que usan las alertas por área; el `LocationSMNAPIID` no sirve para `alerts/*` (devuelve `404`).

### P3 · Pedir las alertas del área

`Alerts(ctx, areaID)` llama a `GET alerts/{area_id}` y devuelve `*Alerts` con `reports` y `warnings`.

### P4 · Pedir las alertas completas del área

`AllAlerts(ctx, areaID)` llama a `GET alerts/all/{area_id}`, que envuelve el mismo contenido en `{"alerts": {...}}`, y devuelve el objeto `Alerts` ya desenvuelto.

### P5 · Pedir el aviso a corto plazo

`ShortTermAlert(ctx, locationID)` llama a `GET alerts/short_term/{location_id}` con el **id de localidad**. Si no hay ACP activa la API responde `200` con cuerpo vacío y el cliente devuelve `nil, nil`.

### P6 · Consultar el mapa de pronóstico

`ForecastMap(ctx)` llama a `GET forecast/map` y devuelve los puntos de temperatura (`geojson`) y los polígonos ACP (`short_term_alerts`).

```mermaid
sequenceDiagram
participant App as Programa Go
participant C as smnapi.Client
participant S as API SMN
App->>C: P1 AreaMap(ctx)
C->>S: P1 GET locations/areas/map
S-->>C: []Area
App->>C: P3 Alerts(ctx, areaID)
C->>S: P3 GET alerts/{area_id}
S-->>C: Alerts
App->>C: P4 AllAlerts(ctx, areaID)
C->>S: P4 GET alerts/all/{area_id}
S-->>C: {alerts: Alerts}
App->>C: P5 ShortTermAlert(ctx, locationID)
C->>S: P5 GET alerts/short_term/{location_id}
S-->>C: ShortTermAlert o vacío
App->>C: P6 ForecastMap(ctx)
C->>S: P6 GET forecast/map
S-->>C: ForecastMap
```

## Restricciones ADR

- [ADR-SMN-02](../03_architecture/ADR-SMN-02.md): fuente y sesión anónima.
- [ADR-SMN-03](../03_architecture/ADR-SMN-03.md): ausencia de datos y reintentos.
