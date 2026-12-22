---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-06
kind: requirement
status: active
title: "Imágenes de radares, satélites y WRF"
links:
  implements: [FL-SMN-03]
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

# Imágenes de radares, satélites y WRF

## Propósito

Listar las imágenes disponibles de radares, satélites y modelos numéricos WRF con sus URLs prefirmadas, y ordenar los frames por fecha de captura.

## Comportamiento ordenado

- `Radars(ctx)` llama a `GET radars/all` y devuelve `[]Radar`: `identifier`, `radar`, `name`, `urls` (puede ser `[]`), `checksum`. En la prueba: 26 radares.
- `Satellites(ctx)` llama a `GET satellites/all` y devuelve `[]Satellite`: `identifier`, `region`, `name`, `urls`, `checksum`. En la prueba: 20 satélites.
- `WRF(ctx)` llama a `GET wrf/all` y devuelve `[]NumericalModel`: `title`, `list`. En la prueba: 4 modelos.
- Las URLs son prefirmadas (`X-Amz-Expires=216000`, 60 h) y se devuelven completas, tal como las entrega la API.
- `SortFrames(urls)` devuelve una copia ordenada cronológicamente por el nombre de archivo del último segmento del path, ignorando la query (`?...`) y el fragmento. No modifica la entrada.
- `LatestFrame(urls)` devuelve la última URL ordenada o `""` si la lista está vacía.

## Superficies

- `api` — un programa Go que importa `smnapi` — lista índices de imágenes, elige el frame más reciente y obtiene la URL firmada.

## Entradas/salidas tipadas

- Entrada: `ctx context.Context`, `urls []string`.
- Salida: `[]Radar`, `[]Satellite`, `[]NumericalModel`, `[]string`, `string`.

```go
type Radar struct {
	Identifier string   `json:"identifier"`
	Radar      string   `json:"radar"`
	Name       string   `json:"name"`
	URLs       []string `json:"urls"`
	Checksum   string   `json:"checksum"`
}
```

## Errores

### E1 · api_http_error

«smnapi: GET radars/all: HTTP 403»

Sin JWT válido la API responde `403`.

### E2 · retries_exhausted

«smnapi: GET satellites/all failed after 4 attempts: ...»

Los `5xx` se reintentan y al agotarse devuelven el error envuelto.

## Criterios de aceptación

1. `Radars`, `Satellites` y `WRF` llaman a `radars/all`, `satellites/all` y `wrf/all` con `Bearer` y devuelven las listas tipadas con las URLs completas.
2. `SortFrames` ordena cronológicamente por el nombre de archivo ignorando la query de la firma, sin modificar la entrada.
3. `LatestFrame` devuelve el último frame o `""` si la lista está vacía.
