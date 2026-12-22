---
wiki_contract: WIKI-CONTRACT-v1
id: RS-SMN-02
kind: outcome
status: active
title: "Cobertura completa y documentada de los endpoints del APK oficial"
---

# Cobertura completa y documentada de los endpoints del APK oficial

## Resultado observable

Cada endpoint que aparece en el APK oficial `ar.gob.smn` v0.1.0 tiene su método tipado en el cliente Go, su comando en la CLI y su fila en `docs/ENDPOINTS.md` con método, ruta, parámetros o cuerpo, forma de respuesta, autenticación y evidencia de prueba en vivo.

## Beneficiario

Quien necesite un dato del SMN: encuentra en el repositorio qué endpoint lo provee y cómo llamarlo sin descompilar el APK.

## Criterios de éxito

- Los 23 endpoints detectados en las 8 clases de servicio del bundle están implementados y testeados.
- `docs/ENDPOINTS.md` documenta método, ruta, auth, parámetros/cuerpo, respuesta y notas de cada uno.
- Las rutas que necesitan id de área y las que necesitan id de localidad están distinguidas y verificadas.
- Las rarezas observadas (favoritos con array `[id]`, 404 o 200 vacío = sin datos, URLs prefirmadas ~60 h, `wrf/all`) están documentadas y cubiertas por tests.

## Fuera de alcance del RS

- Endpoints de terceros que no sean del SMN (por ejemplo, tiles de mapas IGN/OpenStreetMap).
- Endpoints que no estén en el APK v0.1.0.
