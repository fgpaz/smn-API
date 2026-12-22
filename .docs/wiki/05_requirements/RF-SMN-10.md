---
wiki_contract: WIKI-CONTRACT-v1
id: RF-SMN-10
kind: requirement
status: active
title: "CLI smn con todos los comandos"
links:
  implements: [FL-SMN-05]
  code:
    - path: cmd/smn/main.go
      role: behavior
    - path: examples/quickstart/main.go
      role: example
---

# CLI smn con todos los comandos

## Propósito

Exponer todos los endpoints y helpers del cliente en un comando de terminal `smn` con salida JSON predecible.

## Comportamiento ordenado

- Uso: `smn [--compact] [--base-url URL] [--token JWT] <comando> [argumentos]`.
- Flags globales (en cualquier posición): `--compact` (JSON en una línea), `--base-url URL`, `--token JWT`.
- Comandos:
  - Búsqueda y lugares: `search <texto>`, `nearest <lat> <lon>`, `resolve <lugar>`, `today <lugar>`, `weekly <lugar>`.
  - Alertas: `areas`, `alerts <lugar|area-id>`, `alerts-all <lugar|area-id>`, `short-term <lugar|location-id>`, `map`, `updates`.
  - Imágenes: `radars`, `satellites`, `wrf`.
  - Favoritos y preferencias: `favorites list|add <id>|remove <id>|pin <id>|unpin <id>`, `save-favorite <location-id>`, `save-last <lat> <lon>`, `save-notifications <push-token> <true|false>`.
  - Usuario: `auth`.
  - Ayuda: `help`, `-h`, `--help`.
- `search` aplica `RankLocations` antes de imprimir.
- `today` imprime `{"location": Place, "today": Today}`; `weekly` imprime `{"location": Place, "weekly": Weekly}`; `alerts`/`alerts-all` imprimen `{"location": Place, "alerts": Alerts}`; `short-term` imprime `{"location": Place, "short_term_alert": ShortTermAlert}`.
- Los errores se imprimen en stderr como `error: <mensaje>` (y `respuesta: <body>` si es `*APIError` con cuerpo) y el proceso termina con código 1. Los errores de argumentos devuelven código 1; `help` devuelve 0.
- La salida JSON usa `json.Encoder` con `SetEscapeHTML(false)`: no escapa `<`, `>` ni `&`, y conserva acentos.

## Superficies

- `cli` — una persona o un script en la terminal — ejecuta `smn <comando>` y recibe JSON por stdout.

## Entradas/salidas tipadas

- Entrada: argumentos de línea de comandos (`argv []string`).
- Salida: JSON por `os.Stdout`; errores por `os.Stderr`; código de salida `0`, `1` o `2`.

## Errores

### E1 · cli_error_exit

«error: no se encontró el lugar: <lugar>»

Cualquier error de argumentos, red o API se imprime en stderr y se devuelve código 1.

## Criterios de aceptación

1. `search`, `nearest` y `resolve` consultan el cliente y devuelven JSON por stdout.
2. `today` y `weekly` resuelven el lugar y muestran clima actual y pronóstico.
3. `areas`, `alerts`, `alerts-all`, `short-term`, `map` y `updates` consultan sus endpoints.
4. `radars`, `satellites` y `wrf` listan las imágenes correspondientes.
5. `favorites list|add|remove|pin|unpin`, `save-favorite`, `save-last`, `save-notifications` y `auth` operan sobre el usuario anónimo.
6. `--compact` imprime JSON en una línea; `--base-url` y `--token` cambian destino y token; un error imprime en stderr y sale con código 1.
