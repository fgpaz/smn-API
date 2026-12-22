---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-01
kind: requirement
status: active
title: "Búsqueda, ranking y lugar más cercano"
links:
  implements: [FL-SMN-01]
  code:
    - path: endpoints.go
      role: behavior
    - path: helpers.go
      role: behavior
    - path: types.go
      role: behavior
    - path: client_test.go
      role: test
    - path: live_test.go
      role: test
---

# Búsqueda, ranking y lugar más cercano

## Propósito

Encontrar la localidad del SMN que corresponde a un texto libre o a un par de coordenadas, y entregarla normalizada con su `location_smn_api_id` y su `area_smn_api_id`.

## Comportamiento ordenado

- `SearchLocations(ctx, text)` llama a `GET locations/search/{text}` con `url.PathEscape`, sin `Authorization`, y devuelve `[]Location` tal cual la API. Encabezados: `Accept: application/json`.
- `NearestLocation(ctx, lat, lon)` llama a `GET locations/coord?lat=&lon=` (público). Los números se formatean sin notación científica (`strconv.FormatFloat(v, 'f', -1, 64)`).
- `NearestLocation` acepta la respuesta objeto documentada o un array de un elemento (forma histórica) y devuelve `*LocationDetail`; `404` o vacío devuelve `nil, nil`.
- `BaseName(name)` quita un sufijo parentizado de departamento, por ejemplo `"San Carlos de Bariloche (Bariloche)"` → `"San Carlos de Bariloche"`.
- `IsStation(name)` devuelve verdadero si el nombre contiene alguno de los marcadores de `StationMarkers` (`observatorio`, `aeroparque`, `aeropuerto`, `estación`, `estacion`, `base`, `faro`), sin distinguir mayúsculas.
- `RankLocations(results, query)` ordena de mayor a menor puntaje sin modificar la entrada: nombre base igual a la consulta `+100`; base que contiene la consulta `+40`; consulta que contiene la base `+30`; base sin espacios igual a la consulta `+20`; base que termina con la consulta (sin ser igual) `+10`; provincia igual a la consulta `+15`; estación `-25`; nombre sin paréntesis `+5`. El orden es estable ante empates.
- `ApplyAlias(text)` mapea `LocationAliases`: `capital federal`, `caba` y `capital` → `Ciudad Autónoma de Buenos Aires` (sin distinguir mayúsculas).
- `ResolveLocation(ctx, text)` aplica `ApplyAlias`, llama a `SearchLocations` y devuelve la primera `*Location` de `RankLocations`, o `nil` si no hay resultados.
- `ResolveWithToday(ctx, text)` recorre los candidatos rankeados llamando a `Today` hasta encontrar uno con datos y devuelve `*ResolvedToday{Location, Today}`, o `nil`.
- `Location.Place()` y `LocationDetail.Place()` (y `NormalizeLocation`/`NormalizeLocationDetail`) devuelven `Place{ID, Name, Province, Department, AreaID, Station}`.

## Superficies

- `api` — un programa Go que importa `smnapi` — busca localidades, las rankea, resuelve alias y obtiene el lugar más cercano a una coordenada.

## Entradas/salidas tipadas

- Entrada: `ctx context.Context`, `text string`, `lat float64`, `lon float64`, `results []Location`, `query string`.
- Salida: `[]Location`, `*LocationDetail`, `*Location`, `*ResolvedToday` (`{Location Location; Today *Today}`), `[]Location` rankeado, `string`, `bool`, `Place`.

```go
type Location struct {
	LocationSMNAPIID int    `json:"location_smn_api_id"`
	LocationName      string `json:"location_name"`
	LocationProvince  string `json:"location_province"`
	AreaSMNAPIID      int    `json:"area_smn_api_id"`
	HasPin             bool   `json:"has_pin,omitempty"`
}

type LocationDetail struct {
	Coord      Coord       `json:"coord"`
	Department string      `json:"department"`
	ID         int         `json:"id"`
	Name       string      `json:"name"`
	Province   string      `json:"province"`
	Ref        LocationRef `json:"ref"`
	Type       string      `json:"type"`
}
```

## Errores

### E1 · api_http_error

«smnapi: GET forecast/today/137: HTTP 403»

Cualquier status distinto de 2xx/404 (y de 401/403 en llamadas públicas) devuelve `*APIError` con `Method`, `Path`, `StatusCode` y `Body`.

### E2 · retries_exhausted

«smnapi: GET locations/search/... failed after 4 attempts: ...»

Si se agotan los reintentos por `5xx` o error de red, se devuelve un error que envuelve la última falla.

### E3 · decode_error

«smnapi: decode response of GET locations/coord: ...»

Si la respuesta JSON no se puede decodificar en el tipo pedido se devuelve un error con método y ruta.

## Criterios de aceptación

1. `SearchLocations` codifica el texto en el path y no envía `Authorization`.
2. `NearestLocation` envía `lat` y `lon` en la query, decodifica `LocationDetail` con área y estación, y acepta objeto o array.
3. `RankLocations` prioriza coincidencia exacta o de sufijo, penaliza estaciones y no modifica la lista de entrada.
4. `ApplyAlias`, `BaseName` e `IsStation` aplican los alias y marcadores definidos.
5. `ResolveWithToday` cae al siguiente candidato cuando el primero no tiene observación activa.
