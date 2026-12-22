---
wiki_contract: WIKI-CONTRACT-v1
id: UJ-SMN-04
kind: journey
status: active
title: "Un desarrollador o script prueba cualquier endpoint desde la CLI"
surface: cli
links:
  experiences: [RS-SMN-02]
  stages: [FL-SMN-05]
---

# Un desarrollador o script prueba cualquier endpoint desde la CLI

## Actor e intención

Un desarrollador quiere explorar o automatizar cualquiera de los 23 endpoints desde la terminal, con salida JSON comparable.

## Contexto y disparador

Ejecuta `smn help` o lee `README.md` / `docs/ENDPOINTS.md` y prueba comandos como `smn alerts 762`, `smn short-term "Santa Fe"`, `smn favorites list` o `smn save-last -34.6 -58.4`.

## Etapas

1. **Ver los comandos:** `smn help` lista usos y flags globales.
2. **Elegir el comando y sus argumentos:** lugar, id de área o id de localidad según corresponda.
3. **Obtener la salida:** JSON por stdout, indentado o compacto con `--compact`.
4. **Capturar errores:** si algo falla, `error: ...` en stderr y código de salida 1.

## Éxito percibido

Cada endpoint del inventario se puede invocar desde la terminal y su salida se puede parsear como JSON.

## Fuera del recorrido

- Aplicaciones con interfaz gráfica.
- Pruebas automáticas de la CLI (no existen; se documenta la ejecución manual).
