---
wiki_contract: WIKI-CONTRACT-v1
id: FL-SMN-01
kind: flow
status: active
title: "Resolver un lugar y obtener clima actual y pronóstico"
links:
  fulfills: [RS-SMN-01]
---

# Resolver un lugar y obtener clima actual y pronóstico

## Objetivo

Dado un nombre de lugar, obtener la localidad del SMN que mejor coincide, su clima actual y su pronóstico semanal usando el cliente Go.

## Alcance

Cubre `SearchLocations`, `NearestLocation`, `ResolveLocation`, `ResolveWithToday`, `RankLocations`, `ApplyAlias`, `Today` y `Weekly`. No cubre alertas ni imágenes (ver [FL-SMN-02](FL-SMN-02.md) y [FL-SMN-03](FL-SMN-03.md)).

## Actores

- Un programa Go que importa `github.com/fgpaz/smn-API` (package `smnapi`).
- La API móvil del SMN en `https://apimobilecloud.smn.gob.ar/api/`.

## Pre/postcondiciones

- **Pre:** Go 1.22+, salida a internet hacia `apimobilecloud.smn.gob.ar`.
- **Post:** si hay datos, se obtiene una `Location` con `LocationSMNAPIID` y `AreaSMNAPIID`, un `*Today` y un `*Weekly`; si no hay observación activa para ningún candidato, `ResolveWithToday` devuelve `nil`.

## Secuencia

### P1 · Crear el cliente

El programa llama a `smnapi.New()`. Se fijan la URL base (`https://apimobilecloud.smn.gob.ar/api/`), la API key propia del SMN leída de `SMN_APP_TOKEN` (o `WithAPIKey`; el repo no contiene la clave), el tipo de dispositivo `ANDROID`, timeout de 40 s, 4 intentos y backoff base de 500 ms.

### P2 · Resolver el lugar

`ResolveWithToday(ctx, "Bariloche")` aplica `ApplyAlias`, llama a `SearchLocations` (`GET locations/search/{texto}`, público) y ordena los resultados con `RankLocations`.

### P3 · Obtener sesión anónima

Antes del primer pedido autenticado, `request` llama a `ensureToken`: si no hay token vigente, `createUser` hace `POST users/create` con `{"device_type":"ANDROID","password":"…"}` y guarda el JWT y su `exp`.

### P4 · Consultar el clima actual

Por cada candidato rankeado se llama a `Today` (`GET forecast/today/{location_id}` con `Authorization: Bearer <JWT>`). Si el primero responde `404` o vacío, se prueba el siguiente.

### P5 · Consultar el pronóstico semanal

`Weekly(ctx, location_id)` llama a `GET forecast/weekly/{location_id}` y normaliza la respuesta a `*Weekly` (`updated_date`, `updated_date_string`, `forecasts`).

### P6 · Entregar y manejar errores

El programa recibe los objetos tipados o un error: `*APIError` para status inesperados, error envuelto si se agotan los reintentos, o error de contexto si se cancela.

```mermaid
sequenceDiagram
participant App as Programa Go
participant C as smnapi.Client
participant S as API SMN
App->>C: P1 New()
App->>C: P2 ResolveWithToday(ctx, lugar)
C->>S: P2 GET locations/search/{texto}
S-->>C: []Location
C->>S: P3 POST users/create
S-->>C: {token, role, username}
C->>S: P4 GET forecast/today/{id}
S-->>C: Today
C->>S: P5 GET forecast/weekly/{id}
S-->>C: Weekly
C-->>App: P6 ResolvedToday o error
```

## Restricciones ADR

- [ADR-SMN-02](../03_architecture/ADR-SMN-02.md): la fuente es la API móvil del APK oficial con JWT anónimo.
- [ADR-SMN-03](../03_architecture/ADR-SMN-03.md): `404`/cuerpo vacío = sin datos; reintentos y renovación de token.
