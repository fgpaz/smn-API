---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-05
kind: requirement
status: active
title: "Aviso a corto plazo (ACP) por localidad"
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

# Aviso a corto plazo (ACP) por localidad

## Propósito

Obtener el aviso meteorológico a corto plazo (ACP) vigente para una localidad específica.

## Comportamiento ordenado

- `ShortTermAlert(ctx, locationID)` llama a `GET alerts/short_term/{location_id}` con `Authorization: Bearer <JWT>`.
- El parámetro es el **id de localidad** (`location_smn_api_id`, p. ej. 2195 = Santa Fe Capital). Pasar un id de área devuelve `200` con cuerpo vacío.
- Si hay ACP activa devuelve `*ShortTermAlert`: `id`, `date`, `end_date`, `severity`, `title`, `instructions`, `partial`, `geometry` (`Polygon`), `zones`.
- Cuando no hay ACP responde `200` con cuerpo vacío; el cliente devuelve `nil, nil`.
- `Geometry.Polygon()` decodifica `[][][]float64` y devuelve error si `Geometry.Type` no es `"Polygon"`.

## Superficies

- `api` — un programa Go que importa `smnapi` — consulta el ACP de una localidad por id.

## Entradas/salidas tipadas

- Entrada: `ctx context.Context`, `locationID int`.
- Salida: `*ShortTermAlert`.

```go
type ShortTermAlert struct {
	ID           int      `json:"id"`
	Date         string   `json:"date"`
	EndDate      string   `json:"end_date"`
	Severity     string   `json:"severity"`
	Title        string   `json:"title"`
	Instructions string   `json:"instructions"`
	Partial      bool     `json:"partial"`
	Geometry     Geometry `json:"geometry"`
	Zones        string   `json:"zones"`
}
```

## Errores

### E1 · api_http_error

«smnapi: GET alerts/short_term/2195: HTTP 403»

Sin JWT válido la API responde `403`.

### E2 · geometry_not_polygon

«smnapi: geometry is not a Polygon»

`Geometry.Polygon()` falla si la geometría recibida no declara `type: "Polygon"`.

## Criterios de aceptación

1. `ShortTermAlert` llama a `alerts/short_term/{location_id}` con el id de localidad y decodifica el aviso con su geometría `Polygon`.
2. Cuando no hay ACP (`200` con cuerpo vacío) devuelve `(nil, nil)`.
3. `Geometry.Polygon()` decodifica las coordenadas y falla si la geometría no es `Polygon`.
