---
wiki_contract: WIKI-CONTRACT-v1
id: TECH-SMN-01
kind: technical
status: active
title: "API móvil del SMN: proveedor, sesión anónima y respuestas"
links:
  supports: [RF-SMN-01, RF-SMN-02, RF-SMN-03, RF-SMN-04, RF-SMN-05, RF-SMN-06, RF-SMN-07, RF-SMN-08, RF-SMN-09]
  code:
    - path: docs/ENDPOINTS.md
      role: documentation
    - path: config.go
      role: behavior
    - path: client.go
      role: behavior
    - path: session.go
      role: behavior
---

# API móvil del SMN: proveedor, sesión anónima y respuestas

## Resumen

- **Proveedor:** Servicio Meteorológico Nacional (SMN) de Argentina, API móvil usada por la app oficial `ar.gob.smn` v0.1.0 (versionCode 11).
- **URL base:** `https://apimobilecloud.smn.gob.ar/api/` (encontrada en `classes.dex` y `resources.arsc` del APK). Se puede cambiar con `SMN_BASE_URL` o `WithBaseURL`.
- **Origen del inventario:** bundle Hermes `assets/index.android.bundle` descompilado; 8 servicios y **23 endpoints**. El detalle completo con método, ruta, parámetros, cuerpos, respuestas reales y notas está en `docs/ENDPOINTS.md`.
- **Autenticación:**
  - Rutas públicas: `locations/search/{texto}` y `locations/coord?lat=&lon=`.
  - `POST users/create` con `{"device_type":"ANDROID","password":"<API key del SMN>"}` devuelve `{"token": "<JWT HS512>", "role":"USER_ANONYMOUS", "username":"anonymous…@null"}`; `exp = iat + 2.592.000 s` (30 días). La API key es propia y fue entregada directamente por el SMN; se configura con `SMN_APP_TOKEN` o `WithAPIKey` y no está en el repositorio. El campo JSON del API se llama `password`, pero su valor es esa API key nuestra.
  - El JWT se envía como `Authorization: Bearer <token>`; los encabezados que usa la app son `Accept: application/json` y `Content-Type: application/json` en POST; timeout de la app: 40.000 ms.
  - `POST authenticate` con `{"password","username"}` renueva el token (con el usuario anónimo responde `204` sin cuerpo).
  - `users/create` se reintenta en la app con `retry: 3`, `retryDelay: 2000` ms.
- **Códigos y ausencia de datos:**
  - `200` con datos; `200` con cuerpo vacío y `404` = sin datos (el cliente devuelve `nil, nil`).
  - `403` sin token; `401` no autorizado; `500` error; en la práctica hubo `502 bad gateway` intermitentes.
  - `200` en `alerts/{area}` de un área sin alerta con `reports: []`.
- **Ids:**
  - `LocationSMNAPIID` (`location_smn_api_id`) se usa en `forecast/today/{id}`, `forecast/weekly/{id}`, `alerts/short_term/{id}` y en `locations/favorites/{add,remove,pin,unpin}` (cuerpo `[id]`).
  - `AreaSMNAPIID` (`area_smn_api_id`) se usa en `alerts/{area_id}` y `alerts/all/{area_id}`. Pasar un id de localidad ahí da `404`.
- **Respuestas notables:**
  - `locations/search/{texto}`: `[{location_smn_api_id, location_name, location_province, area_smn_api_id}]`, en orden arbitrario. `Capital Federal` devuelve `[]`; el alias es del cliente.
  - `locations/coord`: `{coord{lat,lon}, department, id, name, province, ref{area_id, location_id, station{distance,id,name}}, type}`.
  - `forecast/today/{id}`: `updated_date`, `updated_date_string`, `humidity`, `pressure`, `feels_like` (nullable), `temperature`, `visibility`, `weather_description`, `weather_icon_id`, `wind_deg`, `wind_direction`, `wind_speed`, `station_name`, `station_distance`, `location_smn_api_id`, `location_province`, `location_name`, `area_smn_api_id`, `antartida`.
  - `forecast/weekly/{id}`: `{updated_date, updated_date_string, forecasts:[{forecast_date, forecast_date_string, temp_min, temp_max, early_morning, morning, afternoon, night}]}`; cada período tiene `temperature`, `weather_description`, `weather_icon_id`, `rain_probability_range`, `wind_deg`, `wind_direction`, `wind_speed_range`, `wind_gust_range` o es `null`.
  - `forecast/map`: `{geojson: FeatureCollection<Point>{iconId, temperature, name}, short_term_alerts: FeatureCollection<Polygon>{duration, title, zones}}`.
  - `forecast/updates`: `{last_current_forecast_update, last_alerts_update, last_alerts_warning_update, last_extreme_temp_update, last_alert_short_term_update, day_part_update}`.
  - `locations/areas/map`: ~171 áreas `{level, id, name, level_alert, level_warning, level_cold, level_heat, provinces[], alerts[], warnings[], alerts_events[], warnings_events[], geometry}`; `geometry` es `MultiPolygon`.
  - `alerts/{area_id}`: `{updated_date, updated_date_string, reports[], warnings[]}`; `alerts/all/{area_id}`: `{"alerts": {...}}` con el mismo contenido.
  - `alerts/short_term/{location_id}`: `{id, date, end_date, severity, title, instructions, partial, geometry(Polygon), zones}` o cuerpo vacío.
  - `radars/all`: 26 items `{identifier, radar, name, urls[], checksum}`; `satellites/all`: 20 items `{identifier, region, name, urls[], checksum}`; `wrf/all`: 4 items `{title, list[]}`. Las URLs son prefirmadas con `X-Amz-Expires=216000` (60 h).
  - `locations/favorites`: `[{location_smn_api_id, location_name, location_province, area_smn_api_id, has_pin}]`.
  - `locations/favorites/{add,remove,pin,unpin}`: `POST` con cuerpo `[id]` (array JSON plano) → `200` vacío.
  - `users/notifications/save`: `{push_token, receive_push}` → `200` vacío; `users/favorite_location/save`: `{smn_api_id}`; `users/last_location/save`: `{lat, lon}` → `LocationDetail`.
- **Intervalos de refresco de la app:** general 900.000 ms (15 min), pronóstico 300.000 ms (5 min), alertas 300.000 ms (5 min), ACP 120.000 ms (2 min).
- **Zona horaria de las fechas sin desplazamiento:** hora argentina (ART, UTC-3). La app parsea `updated_date`, `date` y `end_date` con `moment(texto, 'YYYY-MM-DD HH:mm:SS')` sin conversión; a las 21:59:40 UTC (18:59:40 ART) la API devolvió `alerts/short_term` vigente 18:05–19:05 y `day_part_update: "NIGHT"`. Las URLs de imágenes en cambio usan UTC con sufijo `Z` (`..._213854Z.png`).
- **Períodos del pronóstico:** `early_morning` = Madrugada 00:00–06:00, `morning` = Mañana 06:00–12:00, `afternoon` = Tarde 12:00–18:00, `night` = Noche 18:00–24:00 (texto de ayuda de la app; las primeras 48 h tienen 4 rangos por día y los días siguientes 2).
- **Niveles de alerta:** `1 NO_AVISO green`, `3 ALERTA_RIESGO_POTENCIAL yellow`, `4 ALERTA_PELIGROSO orange`, `5 ALERTA_MUY_PELIGROSO red` (los ids 1/3/4 y colores observados en vivo; el 5 definido en el enum del APK y la escala `isHigherRisk`, no observado en vivo). Las advertencias se muestran en violeta. El detalle con evidencia está en `docs/ENDPOINTS.md`.
- **Rarezas:**
  - La ruta funcional de WRF es `/wrf/all`, no `/forecast/wrf/all`.
  - `locations/favorites/*` espera `[id]`, no `{"id": id}`.
  - `forecast/weekly` puede llegar como objeto o como array (forma histórica).
  - `locations/coord` históricamente llegó como array de un elemento.
  - `locations/search` es difuso y sin orden útil: hace falta ranking.
  - El APK también contiene URLs de mapas base ajenas al SMN (IGN `wms.ign.gob.ar` y `tile.openstreetmap.org`) y un `googleApiClient` con `googleApiUrl` sin endpoints SMN en el bundle.

## Mapa de componentes

| Componente | Archivos | Qué aporta a este aspecto |
| --- | --- | --- |
| `CMP-SMN-HTTP` | `client.go`, `config.go` | Constantes de la app, URL base, API key por entorno, timeout, reintentos y `APIError`. |
| `CMP-SMN-SESSION` | `session.go` | Usuario anónimo, JWT `users/create`, cacheo, vencimiento y `authenticate`. |
| `CMP-SMN-ENDPOINTS` | `endpoints.go`, `types.go`, `helpers.go` | Métodos y tipos de los 23 endpoints y helpers de ranking/alias/frames. |
| `CMP-SMN-CLI` | `cmd/smn/main.go` | Exposición de todos los endpoints por terminal. |
| Documentación | `docs/ENDPOINTS.md` | Evidencia del APK y muestras reales por endpoint. |
