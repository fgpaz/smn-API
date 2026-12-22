---
wiki_contract: WIKI-CONTRACT-v1
id: UJ-SMN-06
kind: journey
status: active
title: "Una persona reinterpreta una consulta intermitente desde la terminal"
surface: cli
links:
  experiences: [RS-SMN-03]
  stages: [FL-SMN-05, FL-SMN-06]
---

# Una persona reinterpreta una consulta intermitente desde la terminal

## Actor e intención

Una persona o un script lanza un comando cuando el SMN está teniendo un pico de errores y quiere que el comando le diga claramente qué pasó.

## Contexto y disparador

Ejecuta `smn today "Bariloche"` o `smn radars` y el servicio responde `502` de forma intermitente.

## Etapas

1. **Ejecutar el comando:** la CLI arma el cliente con los flags globales.
2. **Reintentos internos:** el cliente reintenta automáticamente con backoff ante `502`/error de red.
3. **Resultado:** si un reintento funciona, imprime el JSON y sale con 0; si se agotan los intentos, imprime `error: smnapi: ... failed after 4 attempts: ...` en stderr y sale con 1.
4. **Errores de datos:** un lugar inexistente imprime `error: no se encontró el lugar: ...` (o `sin observación activa para: ...`) y sale con 1.

## Éxito percibido

Entiende sin ambigüedad si la consulta funcionó (JSON y exit 0) o falló (mensaje claro y exit 1) y no necesita reintentar manualmente en caso de `502` aislados.

## Fuera del recorrido

- Cambiar la API del SMN.
- Uso programático desde Go.
