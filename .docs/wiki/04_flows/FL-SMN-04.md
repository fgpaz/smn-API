---
wiki_contract: WIKI-CONTRACT-v1
id: FL-SMN-04
kind: flow
status: active
title: "Gestionar favoritos y preferencias del usuario SMN"
links:
  fulfills: [RS-SMN-02]
---

# Gestionar favoritos y preferencias del usuario SMN

## Objetivo

Leer y modificar los favoritos (agregar, quitar, fijar, desfijar) y las preferencias del usuario anónimo del SMN (localidad favorita, última ubicación y notificaciones).

## Alcance

Cubre `Favorites`, `AddFavorite`, `RemoveFavorite`, `PinFavorite`, `UnpinFavorite`, `SaveFavoriteLocation`, `SaveLastLocation` y `SaveNotifications`.

## Actores

- Un programa Go que importa `github.com/fgpaz/smn-API` (package `smnapi`).
- La API móvil del SMN en `https://apimobilecloud.smn.gob.ar/api/`.

## Pre/postcondiciones

- **Pre:** el cliente tiene una sesión anónima (la crea sola en el primer pedido).
- **Post:** el estado de favoritos y preferencias del usuario anónimo quedó actualizado en el SMN.

## Secuencia

### P1 · Listar favoritos

`Favorites(ctx)` llama a `GET locations/favorites` y devuelve `[]Favorite` (incluye `HasPin`).

### P2 · Modificar favoritos

`AddFavorite(ctx, id)`, `RemoveFavorite(ctx, id)`, `PinFavorite(ctx, id)` y `UnpinFavorite(ctx, id)` llaman a `POST locations/favorites/{add|remove|pin|unpin}` con cuerpo JSON `[id]` y `Content-Type: application/json`. La respuesta es `200` vacío.

### P3 · Guardar localidad favorita

`SaveFavoriteLocation(ctx, smnAPIID)` llama a `POST users/favorite_location/save` con `{"smn_api_id": id}`.

### P4 · Guardar última ubicación

`SaveLastLocation(ctx, lat, lon)` llama a `POST users/last_location/save` con `{"lat": lat, "lon": lon}` y devuelve el `*LocationDetail` de la localidad más cercana.

### P5 · Guardar preferencia de notificaciones

`SaveNotifications(ctx, pushToken, receivePush)` llama a `POST users/notifications/save` con `{"push_token": "...", "receive_push": false}`.

```mermaid
sequenceDiagram
participant App as Programa Go
participant C as smnapi.Client
participant S as API SMN
App->>C: P1 Favorites(ctx)
C->>S: P1 GET locations/favorites
S-->>C: []Favorite
App->>C: P2 AddFavorite(ctx, id)
C->>S: P2 POST locations/favorites/add [id]
S-->>C: 200 vacío
App->>C: P3 SaveFavoriteLocation(ctx, id)
C->>S: P3 POST users/favorite_location/save {smn_api_id}
S-->>C: 200 vacío
App->>C: P4 SaveLastLocation(ctx, lat, lon)
C->>S: P4 POST users/last_location/save {lat, lon}
S-->>C: LocationDetail
App->>C: P5 SaveNotifications(ctx, token, receive)
C->>S: P5 POST users/notifications/save
S-->>C: 200 vacío
```

## Restricciones ADR

- [ADR-SMN-02](../03_architecture/ADR-SMN-02.md): fuente y sesión anónima.
- [ADR-SMN-03](../03_architecture/ADR-SMN-03.md): reintentos y semántica de errores.
