# Inventario completo de endpoints de la API móvil del SMN

Extraído del APK oficial de Android **`ar.gob.smn` v0.1.0** (versionCode 11,
minSdk 26, targetSdk 35, SHA-256
`C6A1E75D59D89F18FBA1F92DC7A61528D2E2F6F9A56CF2211AC68B1B5C8B8E40`).

## Cómo se extrajo

1. Se desempaquetó el APK y se descompiló el bundle Hermes
   `assets/index.android.bundle` (5.108.428 bytes) a JavaScript legible.
2. Se recorrieron todas las llamadas a `apiRequest` del bundle: hay **26
   llamadas** repartidas en **8 clases de servicio** que definen **23
   endpoints** distintos.
3. La URL base `https://apimobilecloud.smn.gob.ar/api/` está en los recursos
   nativos (`classes.dex` y `resources.arsc`), no en el bundle.
4. Cada endpoint se probó contra la API real el **2026-12-22** (ver al final).
5. La **API key usada para autenticar no proviene del APK**: es una credencial propia que el SMN nos entregó directamente, y no se guarda en este repositorio (se pasa por `SMN_APP_TOKEN`).

### Servicios encontrados en el bundle

| Servicio (`Original name`) | Línea en el bundle descompilado | Endpoints |
| --- | --- | --- |
| `LocationsService` | 410449 | 8 |
| `AuthenticateService` | 425397 | 1 |
| `UserService` | 425547 | 4 |
| `WeatherService` | 461547 | 4 |
| `WeatherAlertsService` | 501305 | 3 |
| `RadarService` | 786690 | 1 |
| `SatelliteService` | 790112 | 1 |
| `NumericalModelService` | 800131 | 1 |
| **Total** | | **23** |

### Constantes y comportamiento del cliente oficial

Extraídas del objeto de constantes y del interceptor Axios del bundle:

| Constante / comportamiento | Valor |
| --- | --- |
| URL base (`apiUrl`) | `https://apimobilecloud.smn.gob.ar/api/` |
| `timeout` | `40000` ms (`TIME_OUT`) |
| `withCredentials` | `true` |
| API key del SMN | Es propia y la entregó directamente el SMN. **No está en este repositorio**: se configura con `SMN_APP_TOKEN` (o `smnapi.WithAPIKey`). |
| Header en cada request | `Accept: application/json` |
| Header autenticado | `Authorization: Bearer <JWT>` |
| `REFETCH_INTERVAL` | `900000` ms (15 min) |
| `WEATHER_FORECAST_REFETCH_INTERVAL` | `300000` ms (5 min) |
| `ALERTS_REFETCH_INTERVAL` | `300000` ms (5 min) |
| `SHORT_TERM_ALERT_REFETCH_INTERVAL` | `120000` ms (2 min) |
| `HTTP_CODE` | `OK: 200`, `NO_CONTENT: 204`, `UNAUTHORIZED: 401`, `ERROR: 500` |
| `DeviceTypeEnum` | `ANDROID`, `IOS` |

### Autenticación

- `POST users/create` con `{"device_type":"ANDROID","password":"<API key del SMN>"}`
  crea un usuario anónimo y devuelve:
  ```json
  {"token":"<JWT HS512>","role":"USER_ANONYMOUS","username":"anonymous2261071@null"}
  ```
  El JWT trae `exp = iat + 2592000` (30 días).
- La **API key del SMN** es propia y fue entregada directamente por el SMN. El
  repositorio no guarda su valor: se pasa con la variable de entorno
  `SMN_APP_TOKEN` (o `smnapi.WithAPIKey`). El campo JSON del pedido se llama
  `password`, pero el valor es esa API key nuestra.
- Las rutas `locations/search/*` y `locations/coord` son **públicas**: no
  necesitan token.
- El resto responde **`403`** (cuerpo vacío) sin `Authorization: Bearer …`.
- `POST authenticate` con `{"password":"<API key del SMN>","username":"<username>"}`
  es el refresh de token de la app; con el usuario anónimo responde `204` sin
  cuerpo.
- `404` y `200` con cuerpo vacío significan «sin datos», no error.
- El servicio devuelve `502 Bad Gateway` de forma intermitente; conviene
  reintentar con backoff.

---

## Resumen de los 23 endpoints

| # | Método | Ruta | Método en la app | Parámetros / cuerpo | Respuesta | Auth | Probado en vivo |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | GET | `locations/coord` | `LocationsService.getLocationByCoordinates(lat, lon)` | query `lat`, `lon` | `LocationDetail` | Público | 200 |
| 2 | GET | `locations/areas/map` | `LocationsService.getAllAreas()` | — | `[]Area` (~171) | Bearer | 200 |
| 3 | GET | `locations/search/{texto}` | `LocationsService.searchLocations(texto)` | path `texto` (encodeURI) | `[]Location` | Público | 200 |
| 4 | GET | `locations/favorites` | `LocationsService.getLocations()` | — | `[]Favorite` | Bearer | 200 |
| 5 | POST | `locations/favorites/add` | `LocationsService.addLocation({smnLocationsId})` | cuerpo `[id]` | vacío | Bearer | 200 |
| 6 | POST | `locations/favorites/remove` | `LocationsService.removeLocation({smnLocationsId})` | cuerpo `[id]` | vacío | Bearer | 200 |
| 7 | POST | `locations/favorites/pin` | `LocationsService.addPinToLocations({smnLocationsId})` | cuerpo `[id]` | vacío | Bearer | 200 |
| 8 | POST | `locations/favorites/unpin` | `LocationsService.removePinToLocations({smnLocationsId})` | cuerpo `[id]` | vacío | Bearer | 200 |
| 9 | POST | `authenticate` | `AuthenticateService.authenticate(data)` | `{password, username}` | `204` vacío (anónimo) | Público | 204 |
| 10 | POST | `users/create` | `UserService.createUser(data)` | `{device_type, password, push_token?, receive_push?}` | `User` | Público | 200 |
| 11 | POST | `users/notifications/save` | `UserService.saveNotifications(data)` | `{push_token, receive_push}` | vacío | Bearer | 200 |
| 12 | POST | `users/favorite_location/save` | `UserService.saveFavoriteLocation(data)` | `{smn_api_id}` | vacío | Bearer | 200 |
| 13 | POST | `users/last_location/save` | `UserService.saveLastLocation(data)` | `{lat, lon}` | `LocationDetail` | Bearer | 200 |
| 14 | GET | `forecast/today/{location_id}` | `WeatherService.getTodayWeatherForecast(id)` | path id de localidad | `Today` | Bearer | 200 |
| 15 | GET | `forecast/weekly/{location_id}` | `WeatherService.getWeeklyWeatherForecast(id)` | path id de localidad | `Weekly` | Bearer | 200 |
| 16 | GET | `forecast/map` | `WeatherService.getWeatherForecastMap()` | — | `ForecastMap` | Bearer | 200 |
| 17 | GET | `forecast/updates` | `WeatherService.getForecastUpdates()` | — | `ForecastUpdates` | Bearer | 200 |
| 18 | GET | `alerts/{area_id}` | `WeatherAlertsService.getAlertsByArea(areaId)` | path **id de área** | `Alerts` | Bearer | 200 / 404 |
| 19 | GET | `alerts/all/{area_id}` | `WeatherAlertsService.getAlertsAllByArea(areaId)` | path **id de área** | `{"alerts": Alerts}` | Bearer | 200 / 404 |
| 20 | GET | `alerts/short_term/{location_id}` | `WeatherAlertsService.getShortTermAlert(locationId)` | path **id de localidad** | `ShortTermAlert` o vacío | Bearer | 200 |
| 21 | GET | `radars/all` | `RadarService` | — | `[]Radar` (26) | Bearer | 200 |
| 22 | GET | `satellites/all` | `SatelliteService` | — | `[]Satellite` (20) | Bearer | 200 |
| 23 | GET | `wrf/all` | `NumericalModelService` | — | `[]NumericalModel` (4) | Bearer | 200 |

---

## Detalle por grupo

### 1. Lugares (`LocationsService`)

#### 1. `GET locations/coord?lat={lat}&lon={lon}` — público
Parámetros: `lat`, `lon` (query).

Respuesta real (`lat=-41.1335&lon=-71.3103`):
```json
{
  "coord": {"lat": -41.1505, "lon": -71.2932},
  "department": "Bariloche",
  "id": 137,
  "name": "San Carlos de Bariloche",
  "province": "Río Negro",
  "ref": {
    "area_id": 832,
    "location_id": 137,
    "station": {"distance": 10.83, "id": 87765, "name": "BARILOCHE AERO"}
  },
  "type": "Ciudad"
}
```
Notas:
- `id` es el `location_smn_api_id`; `ref.area_id` es el `area_smn_api_id`.
- El cliente acepta también una respuesta en forma de array de un elemento (forma
  histórica).

#### 2. `GET locations/areas/map` — Bearer
Sin parámetros. Devuelve las **171 áreas** de alerta.

Claves de cada área: `level`, `id`, `name`, `level_alert`, `level_warning`,
`level_cold`, `level_heat`, `provinces[]` (`{id, name, departments[]{id, name}}`),
`alerts[]`, `warnings[]`, `alerts_events[]`, `warnings_events[]`, `geometry`
(`MultiPolygon` en las 171 áreas).

Ejemplo (sin `geometry`):
```json
{
  "level": "ALERTA_RIESGO_POTENCIAL",
  "id": 3330,
  "name": "CACHI",
  "level_alert": "ALERTA_RIESGO_POTENCIAL",
  "level_warning": "NO_AVISO",
  "level_cold": "SIN_EFECTO",
  "level_heat": "MODERADO_ALTO",
  "provinces": [{"id": 66, "name": "Salta", "departments": [{"id": 484, "name": "Valles de Cachi"}]}],
  "alerts": ["ALERTA_RIESGO_POTENCIAL", "NO_AVISO", "NO_AVISO"],
  "warnings": ["NO_AVISO", "NO_AVISO", "NO_AVISO"],
  "alerts_events": [{"TORMENTAS": "ALERTA_RIESGO_POTENCIAL"}, {}, {}],
  "warnings_events": [{"TORMENTAS": "ALERTA_RIESGO_POTENCIAL"}, {}, {}],
  "geometry": {"type": "MultiPolygon", "coordinates": [[[[-65.76, -24.04], "..."]]]}
}
```
Niveles observados: `NO_AVISO` (76), `ALERTA_RIESGO_POTENCIAL` (59),
`ALERTA_PELIGROSO` (36).

#### 3. `GET locations/search/{texto}` — público
El texto va en el path, con `encodeURI` (en Go, `url.PathEscape`). Ejemplo:
`locations/search/Bariloche` →
```json
[{"location_smn_api_id": 137, "location_name": "San Carlos de Bariloche (Bariloche)", "location_province": "Río Negro", "area_smn_api_id": 832}]
```
Notas:
- Los resultados llegan en orden arbitrario: "Rosario" devuelve primero
  localidades de Salta y San Juan antes que Rosario (Santa Fe).
- "Capital Federal" no resuelve (`[]`); la app/este cliente mapea el alias a
  "Ciudad Autónoma de Buenos Aires".
- Sin coincidencias: `200` con `[]`.

#### 4–8. Favoritos
- `GET locations/favorites` → lista de favoritos; agrega `"has_pin"`:
  ```json
  [{"location_smn_api_id":137,"location_name":"San Carlos de Bariloche (Bariloche)","location_province":"Río Negro","area_smn_api_id":832,"has_pin":false}]
  ```
- `POST locations/favorites/{add|remove|pin|unpin}` con cuerpo **array JSON
  plano** `[137]` (no objeto), `Content-Type: application/json`. Respuesta:
  `200` con cuerpo vacío.
- `pin`/`unpin` cambian `has_pin` en el siguiente `GET locations/favorites`.
- Agregar un id inexistente (`[999999999]`) responde `200` vacío y no lo agrega.

### 2. Autenticación (`AuthenticateService`, `UserService`)

#### 9. `POST authenticate`
Cuerpo `{"password":"<API key del SMN>","username":"<username>"}`.
Con usuario anónimo: `204 No Content` sin cuerpo.

#### 10. `POST users/create`
Cuerpo (lo que manda la app):
```json
{"device_type":"ANDROID","password":"<API key del SMN>","push_token":"<fcm>","receive_push":true}
```
`push_token` y `receive_push` son opcionales; el cliente de este repo manda solo
`device_type` y `password`.
Respuesta:
```json
{"token":"<JWT>","role":"USER_ANONYMOUS","username":"anonymous2261071@null"}
```
La app reintenta este endpoint (`retry: 3`, `retryDelay: 2000` ms).

#### 11. `POST users/notifications/save`
Cuerpo `{"push_token":"<token>","receive_push":true}` → `200` vacío.

#### 12. `POST users/favorite_location/save`
Cuerpo `{"smn_api_id":137}` → `200` vacío.

#### 13. `POST users/last_location/save`
Cuerpo `{"lat":-34.6,"lon":-58.4}` → `200` con el mismo `LocationDetail` que
`locations/coord` (localidad más cercana):
```json
{"coord":{"lat":-34.6217,"lon":-58.4258},"department":"CABA","id":4864,"name":"Ciudad Autónoma de Buenos Aires","province":"CABA","ref":{"area_id":762,"location_id":4864,"station":{"distance":6.38,"id":87585,"name":"BUENOS AIRES OBSERVATORIO"}},"type":"Ciudad"}
```

### 3. Pronóstico (`WeatherService`)

#### 14. `GET forecast/today/{location_id}` — Bearer
Ejemplo (`137`):
```json
{
  "updated_date": "2026-12-22 16:00:00",
  "updated_date_string": "martes 22 de diciembre",
  "humidity": 68.00,
  "pressure": 911.30,
  "feels_like": null,
  "temperature": 13.10,
  "visibility": 8.00,
  "weather_description": "Mayormente nublado con lluvia débil",
  "weather_icon_id": 72,
  "wind_deg": 270.00,
  "wind_direction": "Oeste",
  "wind_speed": 32.00,
  "station_name": "BARILOCHE AERO",
  "station_distance": 10.83,
  "location_smn_api_id": 137,
  "location_province": "Río Negro",
  "location_name": "San Carlos de Bariloche",
  "area_smn_api_id": 832,
  "antartida": false
}
```
`feels_like` puede ser `null`. Un id inexistente (`999999999`) responde `404`
vacío.

#### 15. `GET forecast/weekly/{location_id}` — Bearer
Respuesta:
```json
{
  "updated_date": "2026-12-22 10:54:13",
  "updated_date_string": "martes 22 de diciembre de 2026",
  "forecasts": [{
    "forecast_date": "2026-12-22",
    "forecast_date_string": "mar. 22",
    "temp_min": 9.0,
    "temp_max": 15.0,
    "early_morning": null,
    "morning": null,
    "afternoon": {
      "temperature": 15.0,
      "weather_description": "Lluvias aisladas",
      "weather_icon_id": 72,
      "rain_probability_range": [40, 70],
      "wind_deg": 292.5,
      "wind_direction": "O",
      "wind_speed_range": [23, 31],
      "wind_gust_range": [60, 69]
    },
    "night": { "...": "misma forma que afternoon" }
  }]
}
```
Cada período (`early_morning`, `morning`, `afternoon`, `night`) puede ser
`null`. El cliente también acepta la forma antigua de array plano de días.

#### 16. `GET forecast/map` — Bearer
Claves: `geojson` (FeatureCollection de puntos de localidades) y
`short_term_alerts` (FeatureCollection de polígonos de ACP).
```json
{
  "geojson": {
    "type": "FeatureCollection",
    "features": [
      {"type": "Feature", "geometry": {"type": "Point", "coordinates": [-68.0, -38.93]},
       "properties": {"iconId": 13, "temperature": 28.8, "name": "Cipolletti"}}
    ]
  },
  "short_term_alerts": {
    "type": "FeatureCollection",
    "features": [
      {"type": "Feature", "geometry": {"type": "Polygon", "coordinates": [[[-62.21, -31.32], "..."]]},
       "properties": {
         "duration": "Publicado a las 16:02 Aviso válido por 2h",
         "title": "TORMENTAS SEVERAS CON LLUVIAS INTENSAS, RAFAGAS Y CAIDA DE GRANIZO. ",
         "zones": "SANTA FE: Castellanos - Garay - La Capital - Las Colonias - San Justo - San Martin. - CORDOBA: San Justo. - ENTRE RIOS: Parana."
       }}
    ]
  }
}
```
En la prueba: 177 puntos de temperatura y 1 polígono ACP activo.

#### 17. `GET forecast/updates` — Bearer
```json
{
  "last_current_forecast_update": "2026-12-22 17:00",
  "last_alerts_update": "2026-12-22 10:55",
  "last_alerts_warning_update": "2026-12-22 10:55",
  "last_extreme_temp_update": "2026-12-21 18:09",
  "last_alert_short_term_update": "2026-12-22 16:02",
  "day_part_update": "AFTERNOON"
}
```

### 4. Alertas (`WeatherAlertsService`)

> **Ojo con los ids:** `alerts/{id}` y `alerts/all/{id}` reciben el **id de área**
> (`area_smn_api_id`, p. ej. 762 para CABA). `alerts/short_term/{id}` recibe el
> **id de localidad** (`location_smn_api_id`, p. ej. 2195 para Santa Fe Capital).

#### 18. `GET alerts/{area_id}` — Bearer
Devuelve el objeto de alertas plano. Ejemplo abreviado (`762`):
```json
{
  "updated_date": "2026-12-22 10:55:51",
  "updated_date_string": "martes 22 de diciembre de 2026",
  "reports": [{
    "event_type": {"id": 41, "level": "TORMENTAS", "type": "TORMENTAS", "smn_api_id": 41, "name": "Tormentas"},
    "levels": [{
      "description": "El área será afectada por tormentas de variada intensidad, ...",
      "instruction": "1- Evitá salir...",
      "level": {"enum": "ALERTA_RIESGO_POTENCIAL", "id": 3, "description": "Alerta Riesgo potencial", "color": "yellow"}
    }]
  }],
  "warnings": [{
    "alert_date": "2026-12-22",
    "alert_date_string": "mar. 22",
    "max_level": {"enum": "ALERTA_RIESGO_POTENCIAL", "id": 3, "description": "Alerta Riesgo potencial", "color": "yellow"},
    "events": [{
      "event": {"id": 41, "level": "TORMENTAS", "type": "TORMENTAS", "smn_api_id": 41, "name": "Tormentas"},
      "max_level": {"enum": "ALERTA_RIESGO_POTENCIAL", "id": 3, "description": "Alerta Riesgo potencial", "color": "yellow"},
      "level_early_morning": null,
      "level_morning": null,
      "level_afternoon": {"enum": "NO_AVISO", "id": 1, "description": "No aviso", "color": "green"},
      "level_night": {"enum": "ALERTA_RIESGO_POTENCIAL", "id": 3, "description": "Alerta Riesgo potencial", "color": "yellow"}
    }]
  }]
}
```
Niveles que conoce la app: `NO_AVISO`, `ALERTA_RIESGO_POTENCIAL`,
`ALERTA_PELIGROSO` (la app también define niveles de temperatura extrema:
`NO_APLICA`, `SIN_EFECTO`, `LEVE_MODERADO`, `MODERADO_ALTO`, `ALTO_EXTREMO`).
Un área sin alerta responde `200` con `reports: []`. Un id de localidad
(`4864`) responde `404` vacío.

#### 19. `GET alerts/all/{area_id}` — Bearer
Mismo contenido que `alerts/{area_id}`, pero envuelto en la clave `alerts`:
```json
{"alerts": {"updated_date": "2026-12-22 10:55:51", "updated_date_string": "martes 22 de diciembre de 2026", "reports": [ ... ], "warnings": [ ... ]}}
```

#### 20. `GET alerts/short_term/{location_id}` — Bearer
Aviso a corto plazo (ACP) para una **localidad**. Cuando hay ACP activa:
```json
{
  "id": 35386,
  "date": "2026-12-22 16:02:00",
  "end_date": "2026-12-22 18:02:00",
  "severity": "N",
  "title": "TORMENTAS SEVERAS CON LLUVIAS INTENSAS, RAFAGAS Y CAIDA DE GRANIZO. ",
  "instructions": "1- Seguí las instrucciones de las autoridades locales. ...",
  "partial": true,
  "geometry": {"type": "Polygon", "coordinates": [[[-62.21, -31.32], [-62.18, -30.95], [-60.22, -30.84], [-59.91, -31.46], [-60.23, -31.8], [-62.16, -31.73]]]},
  "zones": "SANTA FE: Castellanos - Garay - La Capital - Las Colonias - San Justo - San Martin. - CORDOBA: San Justo. - ENTRE RIOS: Parana."
}
```
Cuando no hay ACP para esa localidad responde `200` con cuerpo vacío (0
bytes). Pasar un id de área devuelve vacío.

### 5. Imágenes (`RadarService`, `SatelliteService`, `NumericalModelService`)

Las URLs de las imágenes son prefirmadas (expiran a las 60 h: `X-Amz-Expires=216000`).

#### 21. `GET radars/all` — Bearer
26 elementos:
```json
{
  "identifier": "RMA18_240",
  "radar": "RMA18",
  "name": "Santa Isabel (La Pampa)",
  "urls": ["https://smn-prod....r2.cloudflarestorage.com/smn-prod/radar/.../RMA18_240_ZH_CMAX_20261222_202309Z.png?X-Amz-..."],
  "checksum": "629d08ee9fd0ea130c8460080cbfd5055a59cc0701aa9e1f2c18c6e4c895227b"
}
```
Algunos radares tienen `urls: []`.

#### 22. `GET satellites/all` — Bearer
20 elementos:
```json
{
  "identifier": "VIS_C02_CEN_ALTA",
  "region": "Sectorizada Centro",
  "name": "Visible",
  "urls": ["https://smn-prod....r2.cloudflarestorage.com/smn-prod/satelite/.../VIS_C02_CEN_ALTA_20261222_162020Z.jpg?X-Amz-..."],
  "checksum": "776e6a727afa4bfa05c276ad66ab77e3b9a8a04b6108f2dbe533d3533d7e0a49"
}
```

#### 23. `GET wrf/all` — Bearer
4 elementos:
```json
{
  "title": "00 UTC",
  "list": ["https://smn-prod....r2.cloudflarestorage.com/smn-prod/wrf/1797924898828/W_cmet_precipacum_ar_00UTC01.png?X-Amz-..."]
}
```
La ruta funcional es `/wrf/all` (no `/forecast/wrf/all`).

### Otros recursos del bundle (no son endpoints de la API SMN)

- Mapas base: `https://wms.ign.gob.ar/geoserver/gwc/service/tms/1.0.0/capabaseargenmap@EPSG%3A3857@png/{z}/{x}/{-y}.png`,
  `.../mapabase_gris@...`, y `https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png`.
- Existe un `googleApiClient` con `googleApiUrl` pero el bundle no define
  endpoints de la API SMN ahí; no se usó.

---

## Zona horaria, períodos del pronóstico y niveles de alerta

### Zona horaria de las fechas sin desplazamiento

**Respuesta: hora argentina (ART, UTC-3).**

Evidencia:
- En el bundle, la app parsea `updated_date`, `date` y `end_date` con
  `moment(texto, 'YYYY-MM-DD HH:mm:SS')` sin conversión de zona (por ejemplo
  en `ShortTermAlertComponent` y `WeeklyForecast`), es decir, hora local del
  dispositivo.
- La API no agrega desplazamiento ni sufijo en esas fechas, pero sus valores
  son hora local: el 2026-12-22 a las **21:59:40 UTC (18:59:40 ART)**, con
  `Date: Tue, 22 Dec 2026 21:59:41 GMT` en los encabezados HTTP, la API
  devolvió:
  - `GET alerts/short_term/4298` (Pinamar): `date: "2026-12-22 18:05:00"`,
    `end_date: "2026-12-22 19:05:00"` — vigente a las 18:59 ART, ya vencida a
    las 21:59 UTC.
  - `GET forecast/updates`: `last_current_forecast_update: "2026-12-22 18:00"`,
    `last_alert_short_term_update: "2026-12-22 18:40"`,
    `day_part_update: "NIGHT"` (a las 18:59 ART).
  - `GET forecast/today/137`: `updated_date: "2026-12-22 18:00:00"`.
  - `GET forecast/map` → `short_term_alerts.features[].properties.duration`:
    `"Publicado a las 18:40 Aviso válido por 1h"`.
- En contraste, los nombres de archivo de las imágenes (radares, satélites)
  usan **UTC con sufijo `Z`**: `RMA9_240_ZH_CMAX_20261222_213854Z.png` a las
  18:38 ART.

Conclusión práctica: interpretar las fechas de `alerts`, `alerts/all`,
`alerts/short_term`, `forecast/today`, `forecast/weekly` y `forecast/updates`
como `America/Argentina/Buenos_Aires` (UTC-3, sin horario de verano).

### Límites horarios de `early_morning`, `morning`, `afternoon` y `night`

Datos del texto de ayuda de la propia app (`weeklyForecast.tooltipInfo`, en el
bundle descompilado):

> Se utilizan cuatro rangos diarios de pronóstico durante las primeras 48 horas
> y dos rangos para los siguientes días. Cada rango representa el pronóstico
> más significativo para un período de 6 horas.
>
> Los rangos se dividen en:
>
> Madrugada (M): de 0 a 6 h
> Mañana (M): de 6 a 12 h
> Tarde (T): de 12 a 18 h
> Noche (N): de 18 a 0 h

| Campo JSON | Etiqueta en la app | Rango horario |
| --- | --- | --- |
| `early_morning` | Madrugada (M) | 00:00–06:00 |
| `morning` | Mañana (M) | 06:00–12:00 |
| `afternoon` | Tarde (T) | 12:00–18:00 |
| `night` | Noche (N) | 18:00–24:00 |

Coincide con `day_part_update`: `"AFTERNOON"` a las 17:40 ART y `"NIGHT"` a
las 18:59 ART.

### Tabla de niveles de alerta

Todos los niveles observados en vivo el 2026-12-22 (consultando las 171 áreas
de `GET alerts/{area_id}`) más los definidos en el bundle:

| id | enum | descripción | `color` de la API | Color en la app | Observación |
| --- | --- | --- | --- | --- | --- |
| 1 | `NO_AVISO` | No aviso | `green` | `greenLevel` `rgba(100, 195, 152, 1)` | Verde = sin aviso |
| 3 | `ALERTA_RIESGO_POTENCIAL` | Alerta Riesgo potencial | `yellow` | `yellowLevel` `rgba(249, 212, 108, 1)` | Amarillo |
| 4 | `ALERTA_PELIGROSO` | Alerta Peligroso | `orange` | `orangeLevel` `rgba(232, 152, 80, 1)` | Naranja |
| 5 | `ALERTA_MUY_PELIGROSO` | (no observado en vivo) | (no observado en vivo; la app lo pinta rojo) | `redLevel` `rgba(203, 93, 100, 1)` | Rojo; definido en el bundle |

Evidencia:
- API en vivo: `GET alerts/{area_id}` de las 171 áreas devolvió objetos
  `level`/`max_level` con `{id, enum, description, color}`: `1/NO_AVISO/green`,
  `3/ALERTA_RIESGO_POTENCIAL/yellow`, `4/ALERTA_PELIGROSO/orange`.
- Bundle, enum `WeatherLevelEnum`: `NO_AVISO`, `ALERTA_RIESGO_POTENCIAL`,
  `ALERTA_PELIGROSO`, `ALERTA_MUY_PELIGROSO`.
- Bundle, escala de riesgo `isHigherRisk`: `{'ALERTA_RIESGO_POTENCIAL': 3,
  'ALERTA_PELIGROSO': 4, 'ALERTA_MUY_PELIGROSO': 5}` (los ids 3 y 4 coinciden
  con la API; el 5 es el de `ALERTA_MUY_PELIGROSO`).
- Bundle, `getAlertLevelColor`: `Safe → greenLevel`, `PotentialRisk →
  yellowLevel`, `Dangerous → orangeLevel`, `VeryDangerous → redLevel`.
- No se observó ningún nivel con id 2 ni ningún enum extra en el APK.
- Las **advertencias** (`warnings`) no tienen niveles de intensidad: la app las
  muestra en violeta (`violetLevel` `rgba(137, 135, 192, 1)`, función
  `getWarningLevelColor`) y el tooltip de la app dice: «Las advertencias no
  tienen niveles de intensidad y todas se indican en color violeta.»
- Las **temperaturas extremas** (`level_cold` / `level_heat` de
  `locations/areas/map`) usan otro enum del bundle: `NO_APLICA`, `SIN_EFECTO`,
  `LEVE_MODERADO`, `MODERADO_ALTO`, `ALTO_EXTREMO`.

---

## Verificación en vivo (2026-12-22)

Cada endpoint se probó contra `https://apimobilecloud.smn.gob.ar/api` con el
cliente Go de este repositorio:

- Tests unitarios (sin red): `go test ./...` → 21 tests OK.
- Tests de integración reales:
  `SMN_APP_TOKEN=<api-key> SMN_LIVE=1 go test ./... -run TestLive -v` →
  7 tests OK (incluyen los 23 métodos del cliente).
- Ejemplos de CLI:
  ```bash
  go run ./cmd/smn today "Bariloche"
  go run ./cmd/smn weekly "Bariloche"
  go run ./cmd/smn alerts 762
  go run ./cmd/smn alerts-all 762
  go run ./cmd/smn short-term "Santa Fe"
  go run ./cmd/smn map
  go run ./cmd/smn updates
  go run ./cmd/smn radars
  go run ./cmd/smn satellites
  go run ./cmd/smn wrf
  go run ./cmd/smn favorites list
  ```
- Observado durante las pruebas: `502 Bad Gateway` intermitentes del servicio
  del SMN; el cliente reintenta con backoff exponencial (4 intentos por
  defecto).
