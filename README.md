# smn-API

Cliente en **Go** sin dependencias para la API móvil del **Servicio
Meteorológico Nacional (SMN)** de Argentina.

Cubre **todos los endpoints** encontrados en el APK oficial de Android
`ar.gob.smn` v0.1.0: búsqueda de localidades, lugar más cercano, condiciones
actuales, pronóstico semanal, mapa de temperaturas, actualizaciones, áreas y
alertas (incluidas ACP a corto plazo), radares, satélites, modelos WRF,
favoritos y preferencias del usuario.

> API no oficial: reproduce las rutas que usa la aplicación oficial de Android
> `ar.gob.smn`. Puede cambiar sin aviso.
> El inventario completo con evidencia, parámetros y respuestas reales está en
> [`docs/ENDPOINTS.md`](docs/ENDPOINTS.md).

## Estructura

| Ruta | Qué contiene |
| --- | --- |
| `client.go` | `Client`, opciones, transporte HTTP, reintentos con backoff, `APIError` |
| `session.go` | Usuario anónimo, JWT, renovación, `Token()`/`User()` |
| `endpoints.go` | Los 23 endpoints del APK con tipos Go |
| `types.go` | Tipos de respuesta y `Geometry`/`FeatureCollection` |
| `helpers.go` | Ranking, alias, normalización de lugares y orden de frames |
| `config.go` | Configuración y constantes (URL base, API key por entorno, timeouts, intervalos) |
| `cmd/smn/` | CLI `smn` |
| `examples/quickstart/` | Ejemplo ejecutable |
| `docs/ENDPOINTS.md` | Inventario completo de endpoints con evidencia y muestras reales |

## Uso como módulo Go

Requiere Go 1.22 o superior. No tiene dependencias externas.

```bash
go get github.com/fgpaz/smn-API
```

Con `SMN_APP_TOKEN` definida en el entorno (la API key propia que nos dio el SMN):

```go
package main

import (
	"context"
	"fmt"

	smnapi "github.com/fgpaz/smn-API"
)

func main() {
	c := smnapi.New()
	ctx := context.Background()

	// Busca, ranking de relevancia y alias ("Capital Federal" incluido).
	res, err := c.ResolveWithToday(ctx, "Bariloche")
	if err != nil || res == nil {
		panic(fmt.Sprint(err))
	}
	fmt.Println(res.Location.LocationName, res.Today.Temperature, "°C")

	// Alertas por área (el id de área es AreaSMNAPIID, no el id de localidad).
	alerts, err := c.Alerts(ctx, res.Location.AreaSMNAPIID)
	if err != nil {
		panic(err)
	}
	if alerts != nil {
		fmt.Println("reports:", len(alerts.Reports))
	}
}
```

Más ejemplos en [`examples/quickstart/main.go`](examples/quickstart/main.go).

## Línea de comandos

```bash
go run ./cmd/smn search "Buenos Aires"
go run ./cmd/smn nearest -34.6 -58.4
go run ./cmd/smn today "Bariloche"
go run ./cmd/smn weekly "Bariloche"
go run ./cmd/smn areas
go run ./cmd/smn alerts 762
go run ./cmd/smn alerts-all 762
go run ./cmd/smn short-term "Santa Fe"
go run ./cmd/smn map
go run ./cmd/smn updates
go run ./cmd/smn radars
go run ./cmd/smn satellites
go run ./cmd/smn wrf
go run ./cmd/smn favorites list
go run ./cmd/smn favorites add 137
go run ./cmd/smn favorites pin 137
go run ./cmd/smn favorites unpin 137
go run ./cmd/smn favorites remove 137
go run ./cmd/smn save-favorite 137
go run ./cmd/smn save-last -34.6 -58.4
go run ./cmd/smn save-notifications <push-token> false
go run ./cmd/smn auth
```

Flags globales: `--compact` (JSON en una línea), `--base-url URL`,
`--token JWT`.

## Autenticación

- Las rutas `locations/search/*` y `locations/coord` son públicas.
- El resto requiere un JWT anónimo que se obtiene en `POST users/create` con
  `device_type` y la API key propia del SMN que el SMN nos entregó
  directamente. El cliente lo obtiene y lo cachea automáticamente; el JWT
  vence a los 30 días y se renueva solo.
- La API key **no está en este repositorio**: se pasa con la variable de
  entorno `SMN_APP_TOKEN` (o con `smnapi.WithAPIKey`). Sin clave, las rutas
  públicas siguen funcionando y las protegidas devuelven `smnapi.ErrMissingAPIKey`
  sin hacer el pedido HTTP.
- URL base configurable con `SMN_BASE_URL` o `smnapi.WithBaseURL`.

## Endpoints cubiertos (23)

| Método | Ruta | Método Go | Descripción |
| --- | --- | --- | --- |
| GET | `locations/search/{texto}` | `SearchLocations` | Búsqueda difusa (público) |
| GET | `locations/coord?lat=&lon=` | `NearestLocation` | Lugar más cercano (público) |
| POST | `authenticate` | `Authenticate` | Refresh de token |
| POST | `users/create` | `CreateUser` | Usuario anónimo + JWT |
| POST | `users/notifications/save` | `SaveNotifications` | `{push_token, receive_push}` |
| POST | `users/favorite_location/save` | `SaveFavoriteLocation` | `{smn_api_id}` |
| POST | `users/last_location/save` | `SaveLastLocation` | `{lat, lon}` → localidad cercana |
| GET | `forecast/today/{location_id}` | `Today` | Condiciones actuales |
| GET | `forecast/weekly/{location_id}` | `Weekly` | Pronóstico semanal |
| GET | `forecast/map` | `ForecastMap` | Mapa de temperaturas + ACP |
| GET | `forecast/updates` | `ForecastUpdates` | Fechas de última actualización |
| GET | `locations/areas/map` | `AreaMap` | 171 áreas de alerta |
| GET | `alerts/{area_id}` | `Alerts` | Alertas del área |
| GET | `alerts/all/{area_id}` | `AllAlerts` | Alertas del área (envueltas en `alerts`) |
| GET | `alerts/short_term/{location_id}` | `ShortTermAlert` | Aviso a corto plazo (ACP) |
| GET | `radars/all` | `Radars` | Índice de radares |
| GET | `satellites/all` | `Satellites` | Índice de satélites |
| GET | `wrf/all` | `WRF` | Índice de modelos WRF |
| GET | `locations/favorites` | `Favorites` | Lista de favoritos |
| POST | `locations/favorites/add` | `AddFavorite` | Agrega favorito (`[id]`) |
| POST | `locations/favorites/remove` | `RemoveFavorite` | Quita favorito (`[id]`) |
| POST | `locations/favorites/pin` | `PinFavorite` | Fija favorito (`[id]`) |
| POST | `locations/favorites/unpin` | `UnpinFavorite` | Desfija favorito (`[id]`) |

## Comportamiento

- **Reintentos:** ante `5xx` o error de red reintenta con backoff exponencial
  (4 intentos por defecto, base 500 ms). El servicio del SMN devuelve `502`
  intermitentes.
- **404 o 200 sin cuerpo:** se devuelven como `nil` sin error (significa «sin
  datos»).
- **401/403:** el cliente invalida el JWT y lo renueva una vez.
- **Id de área vs. id de localidad:** `Alerts`/`AllAlerts` usan
  `area_smn_api_id`; `Today`/`Weekly`/`ShortTermAlert` usan
  `location_smn_api_id`.
- **Ranking:** `RankLocations` prioriza coincidencia exacta y de sufijo y
  penaliza estaciones (`Observatorio`, `Aeroparque`, etc.).
- **Alias:** `Capital Federal`, `CABA` y `Capital` se mapean localmente a
  `Ciudad Autónoma de Buenos Aires`.
- **Pronóstico semanal:** acepta la respuesta objeto (`{forecasts: [...]}`) y
  la forma histórica de array.
- **Imágenes:** las URLs expiran (~60 h). `LatestFrame`/`SortFrames` ordenan
  por el timestamp del nombre de archivo ignorando la firma de la query.
- **Favoritos:** el cuerpo `POST` debe ser un array JSON plano (`[137]`).
- **Ruta engañosa:** la ruta funcional de WRF es `/wrf/all` (no
  `/forecast/wrf/all`).

## Intervalos de actualización sugeridos

Tomados de las constantes de la app oficial:

| Recurso | Intervalo mínimo |
| --- | --- |
| Alertas a corto plazo (ACP) | 2 min (`ShortTermAlertRefetchInterval`) |
| Alertas por área | 5 min (`AlertsRefetchInterval`) |
| Condiciones actuales | 5 min (`WeatherForecastRefetchInterval`) |
| Pronóstico semanal | 15 min (`RefetchInterval`) |

## Tests

```bash
go test ./...                                    # unitarios (offline)
SMN_APP_TOKEN=<api-key> SMN_LIVE=1 go test ./... -run TestLive -v  # integración contra la API real
```

## Gobernanza, AE y wiki

- Política AE fuente: [`.docs/ae/repo-policy.yaml`](.docs/ae/repo-policy.yaml). `CLAUDE.md` y `AGENTS.md` son proyecciones generadas por el renderer de `ae-crear-politicas` (no se editan a mano).
- Wiki del producto (WIKI-CONTRACT-v1): [`.docs/wiki/00_governance.md`](.docs/wiki/00_governance.md).
- Inventario completo de endpoints y evidencia del APK: [`docs/ENDPOINTS.md`](docs/ENDPOINTS.md).

## Licencia

MIT. Proyecto independiente, sin afiliación con el SMN ni con el Gobierno de la
República Argentina.
