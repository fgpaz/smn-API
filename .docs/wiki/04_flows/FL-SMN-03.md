---
wiki_contract: WIKI-CONTRACT-v1
id: FL-SMN-03
kind: flow
status: active
title: "Obtener imágenes y datos auxiliares del SMN"
links:
  fulfills: [RS-SMN-02]
---

# Obtener imágenes y datos auxiliares del SMN

## Objetivo

Listar los índices de radares, satélites y modelos WRF con URLs prefirmadas, y consultar las fechas de última actualización y el mapa de pronóstico.

## Alcance

Cubre `Radars`, `Satellites`, `WRF`, `SortFrames`, `LatestFrame`, `ForecastUpdates` y `ForecastMap`.

## Actores

- Un programa Go que importa `github.com/fgpaz/smn-API` (package `smnapi`).
- La API móvil del SMN en `https://apimobilecloud.smn.gob.ar/api/`.

## Pre/postcondiciones

- **Pre:** hay sesión anónima (el cliente la obtiene sola).
- **Post:** se obtienen `[]Radar` (26), `[]Satellite` (20), `[]NumericalModel` (4), `*ForecastUpdates` y `*ForecastMap`.

## Secuencia

### P1 · Listar radares

`Radars(ctx)` llama a `GET radars/all` y devuelve `[]Radar` con `identifier`, `radar`, `name`, `urls` y `checksum`.

### P2 · Listar satélites

`Satellites(ctx)` llama a `GET satellites/all` y devuelve `[]Satellite` con `identifier`, `region`, `name`, `urls` y `checksum`.

### P3 · Listar modelos WRF

`WRF(ctx)` llama a `GET wrf/all` (no `/forecast/wrf/all`) y devuelve `[]NumericalModel` con `title` y `list`.

### P4 · Elegir el último frame

`SortFrames(urls)` ordena las URLs por el timestamp del nombre de archivo ignorando la query de la firma; `LatestFrame(urls)` devuelve la última o `""` si no hay URLs. Las URLs prefirmadas vencen a las ~60 h, por lo que hay que volver a pedir el índice periódicamente.

### P5 · Consultar actualizaciones y mapa

`ForecastUpdates(ctx)` llama a `GET forecast/updates` (fechas de última actualización de pronóstico, alertas, temperaturas extremas y ACP, y `day_part_update`); `ForecastMap(ctx)` llama a `GET forecast/map`.

```mermaid
sequenceDiagram
participant App as Programa Go
participant C as smnapi.Client
participant S as API SMN
App->>C: P1 Radars(ctx)
C->>S: P1 GET radars/all
S-->>C: []Radar
App->>C: P2 Satellites(ctx)
C->>S: P2 GET satellites/all
S-->>C: []Satellite
App->>C: P3 WRF(ctx)
C->>S: P3 GET wrf/all
S-->>C: []NumericalModel
App->>C: P4 SortFrames / LatestFrame
App->>C: P5 ForecastUpdates(ctx)
C->>S: P5 GET forecast/updates
S-->>C: ForecastUpdates
```

## Restricciones ADR

- [ADR-SMN-02](../03_architecture/ADR-SMN-02.md): fuente y sesión anónima.
- [ADR-SMN-03](../03_architecture/ADR-SMN-03.md): reintentos y ausencia de datos.
