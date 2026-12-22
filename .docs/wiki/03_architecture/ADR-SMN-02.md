---
wiki_contract: WIKI-CONTRACT-v1
id: ADR-SMN-02
kind: decision
status: active
title: "Fuente única en la API móvil del APK oficial con JWT anónimo"
approved_by: "Gabriel Paz"
approved_at: "2026-12-22"
approval_evidence: "Pedido de Gabriel (2026-12-22): «basado en esto: https://github.com/nixietab/smn-API ... usar todos los endpoints y extracción de datos de Argentina» y «extraigas TODOS los endpoints que aparezcan en el apk»."
links:
  affects: [FL-SMN-01, FL-SMN-02, FL-SMN-03, FL-SMN-04, FL-SMN-06, RF-SMN-01, RF-SMN-02, RF-SMN-03, RF-SMN-04, RF-SMN-05, RF-SMN-06, RF-SMN-07, RF-SMN-08, RF-SMN-09]
---

# Fuente única en la API móvil del APK oficial con JWT anónimo

## Contexto

La app oficial `ar.gob.smn` (v0.1.0, versionCode 11) consume la API `https://apimobilecloud.smn.gob.ar/api/`. El bundle Hermes `assets/index.android.bundle` define 8 servicios con 23 endpoints; la URL base está en `classes.dex`/`resources.arsc`. Las rutas protegidas exigen un JWT anónimo que se obtiene con `POST users/create` usando `device_type` y la API key propia que nos entregó directamente el SMN. El inventario completo está en `docs/ENDPOINTS.md`.

> **Corrección (2026-12-22):** una versión anterior de esta wiki atribuyó la API key a una constante embebida en el APK de la app oficial. Eso era incorrecto: nunca extrajimos una API key de ninguna app. La API key es propia y fue entregada directamente por el SMN; el nombre y la procedencia anteriores fueron un error de carga de este agente. El repositorio público no contiene la clave.

## Decisión

- Se usa esa API móvil como única fuente de datos, con la misma URL base y el mismo flujo de sesión anónima que la app oficial.
- La API key es propia, la entregó directamente el SMN y no se versiona en el repositorio: se inyecta con la variable de entorno `SMN_APP_TOKEN` o con `WithAPIKey` (ver [CMP-SMN-HTTP](CMP-SMN-HTTP.md)).
- El cliente obtiene el JWT automáticamente (`ensureToken` → `POST users/create`), lo cachea en memoria, lee el `exp` del JWT sin verificar firma y lo renueva cuando vence o cuando la API responde `401/403`.
- Todos los endpoints del APK se implementan, incluidos los auxiliares (`users/notifications/save`, `users/favorite_location/save`, `users/last_location/save`, `forecast/updates`, `authenticate`).
- Las particularidades observadas se fijan como comportamiento del cliente: `alerts/{area_id}` y `alerts/all/{area_id}` usan `area_smn_api_id`; `alerts/short_term/{location_id}` usa `location_smn_api_id`; los favoritos usan cuerpo JSON `[id]`; `wrf/all` (no `forecast/wrf/all`).

## Consecuencias

- El cliente cubre la totalidad de lo que la app oficial puede pedir, con tipos Go para cada respuesta.
- Dependemos de un servicio no oficial sin contrato de estabilidad: si el SMN cambia rutas o respuestas hay que actualizar `docs/ENDPOINTS.md`, los tipos y los tests.
- Las URLs de imágenes son prefirmadas y vencen a las ~60 h, por lo que hay que volver a consultar los índices antes de usar una URL vieja.
- La integración en `fgpaz/clima` fue confirmada por Gabriel el 2026-12-22 tras consultar el alcance.

## Alternativas descartadas

- **Web pública `www.smn.gob.ar` (usada hoy por `internal/fuente/smn/adaptador.go` de Clima)**: solo cubre alertas públicas; no da clima actual por localidad, pronóstico semanal, mapa, imágenes ni favoritos.
- **Reimplementar la lógica de descompilación del APK en tiempo de ejecución**: innecesario; el inventario ya está extraído y documentado.
- **Scraping de la app o de sitios de terceros**: menos fiable y con términos de uso ajenos.

## Revisar si

- El SMN cambia la URL base, la API key, las rutas o la forma de las respuestas.
- Se agrega un convenio o licencia oficial de uso de datos del SMN.
