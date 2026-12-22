---
wiki_contract: WIKI-CONTRACT-v1
id: UJ-SMN-03
kind: journey
status: active
title: "Un programa Go recorre todos los datos que expone el APK del SMN"
surface: api
links:
  experiences: [RS-SMN-02]
  stages: [FL-SMN-02, FL-SMN-03, FL-SMN-04]
---

# Un programa Go recorre todos los datos que expone el APK del SMN

## Actor e intención

Un programa Go quiere usar cualquier dato que la app oficial del SMN puede pedir: áreas y alertas, ACP, mapa de pronóstico, imágenes, actualizaciones, favoritos y preferencias.

## Contexto y disparador

El programa necesita saber qué da cada endpoint y cómo llamarlo; lee `docs/ENDPOINTS.md` y esta wiki, y luego usa el método correspondiente de `smnapi`.

## Etapas

1. **Consultar alertas y áreas:** `AreaMap` lista las áreas; `Alerts` y `AllAlerts` reciben el id de área; un área sin alertas devuelve `reports: []`.
2. **Consultar el aviso a corto plazo:** `ShortTermAlert` recibe el id de localidad y devuelve `nil` si no hay ACP activa.
3. **Consultar mapa e imágenes:** `ForecastMap` trae puntos de temperatura y polígonos ACP; `Radars`, `Satellites` y `WRF` traen índices con URLs prefirmadas; `ForecastUpdates` trae las fechas de actualización.
4. **Ordenar frames:** `SortFrames` y `LatestFrame` eligen la imagen más reciente por el timestamp del nombre de archivo.
5. **Gestionar favoritos y preferencias:** `Favorites`, `AddFavorite`, `RemoveFavorite`, `PinFavorite`, `UnpinFavorite`, `SaveFavoriteLocation`, `SaveLastLocation` y `SaveNotifications` operan sobre el usuario anónimo.

## Éxito percibido

El programa puede obtener cualquier dato que aparece en el inventario de `docs/ENDPOINTS.md` con un método tipado, y distingue «sin datos» (`nil`) de un error.

## Fuera del recorrido

- Descargar o procesar las imágenes (el cliente devuelve las URLs).
- Datos que no estén en el APK v0.1.0.
