---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-07
kind: requirement
status: active
title: "Favoritos y preferencias del usuario SMN"
links:
  implements: [FL-SMN-04]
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

# Favoritos y preferencias del usuario SMN

## Propósito

Gestionar los favoritos y las preferencias del usuario anónimo del SMN.

## Comportamiento ordenado

- `Favorites(ctx)` llama a `GET locations/favorites` y devuelve `[]Favorite` (`location_smn_api_id`, `location_name`, `location_province`, `area_smn_api_id`, `has_pin`).
- `AddFavorite`, `RemoveFavorite`, `PinFavorite` y `UnpinFavorite` llaman a `POST locations/favorites/{add|remove|pin|unpin}` con cuerpo JSON `[id]` (`Content-Type: application/json`) y esperan `200` con cuerpo vacío.
- `SaveFavoriteLocation(ctx, smnAPIID)` llama a `POST users/favorite_location/save` con `{"smn_api_id": id}`.
- `SaveLastLocation(ctx, lat, lon)` llama a `POST users/last_location/save` con `{"lat": lat, "lon": lon}` y devuelve el `*LocationDetail` de la localidad más cercana.
- `SaveNotifications(ctx, pushToken, receivePush)` llama a `POST users/notifications/save` con `{"push_token": pushToken, "receive_push": receivePush}`.
- Todos usan `Authorization: Bearer <JWT>`; `404` o `200` vacío se tratan como éxito sin datos.

## Superficies

- `api` — un programa Go que importa `smnapi` — lee y modifica favoritos y preferencias del usuario anónimo.

## Entradas/salidas tipadas

- Entrada: `ctx context.Context`, `locationID int`, `smnAPIID int`, `lat, lon float64`, `pushToken string`, `receivePush bool`.
- Salida: `[]Favorite`, `error`, `*LocationDetail`.

```go
type Favorite struct {
	LocationSMNAPIID int    `json:"location_smn_api_id"`
	LocationName      string `json:"location_name"`
	LocationProvince  string `json:"location_province"`
	AreaSMNAPIID      int    `json:"area_smn_api_id"`
	HasPin             bool   `json:"has_pin"`
}
```

## Errores

### E1 · api_http_error

«smnapi: POST locations/favorites/add: HTTP 403»

Una sesión rechazada tras renovar o un `4xx` inesperado devuelve `*APIError`.

### E2 · retries_exhausted

«smnapi: POST users/last_location/save failed after 4 attempts: ...»

Los `5xx` y errores de red se reintentan; al agotarse se devuelve el error envuelto.

## Criterios de aceptación

1. Las mutaciones de favoritos envían un array JSON plano `[id]` con `Content-Type: application/json` a `locations/favorites/{add,remove,pin,unpin}`.
2. `Favorites` devuelve la lista con `has_pin`.
3. `SaveNotifications` y `SaveFavoriteLocation` envían los cuerpos exactos (`{"push_token":...,"receive_push":...}` y `{"smn_api_id":...}`).
4. `SaveLastLocation` envía `{"lat":...,"lon":...}` y devuelve la `*LocationDetail` de la localidad más cercana.
