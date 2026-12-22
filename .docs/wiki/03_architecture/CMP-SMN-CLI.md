---
wiki_contract: WIKI-CONTRACT-v1
id: CMP-SMN-CLI
kind: component
status: active
title: "CLI smn y ejemplo ejecutable"
links:
  supports: [RF-SMN-10]
  depends_on: [CMP-SMN-HTTP, CMP-SMN-SESSION, CMP-SMN-ENDPOINTS]
  decided_by: [ADR-SMN-01]
  code:
    - path: cmd/smn/main.go
      role: behavior
    - path: examples/quickstart/main.go
      role: example
---

# CLI smn y ejemplo ejecutable

## Responsabilidad

Ofrecer todos los endpoints y helpers del cliente desde la terminal con salida JSON predecible, y un ejemplo mínimo de uso como librería.

## Diseño elegido

- `cmd/smn/main.go` parsea flags globales en cualquier posición (`--compact`, `--base-url`, `--token`), arma el cliente (`smnapi.New` + opciones) y despacha el subcomando.
- Comandos: `search`, `nearest`, `resolve`, `today`, `weekly`, `areas`, `alerts`, `alerts-all`, `short-term`, `map`, `updates`, `radars`, `satellites`, `wrf`, `favorites list|add|remove|pin|unpin`, `save-favorite`, `save-last`, `save-notifications`, `auth`, `help`.
- Los comandos que aceptan lugar o id resuelven texto con `ResolveLocation`/`ResolveWithToday` y aceptan un número como id directo.
- La salida usa `json.Encoder` con `SetEscapeHTML(false)` e indentación de dos espacios (o compacta con `--compact`). Los errores van a `os.Stderr` como `error: ...` y el proceso sale con código 1; la ayuda sale con 0.
- `examples/quickstart/main.go` muestra `ResolveWithToday`, `ShortTermAlert` y `Alerts`.

## Dependencias

- `CMP-SMN-HTTP` — opciones y constantes del cliente.
- `CMP-SMN-SESSION` — sesión anónima usada por los comandos.
- `CMP-SMN-ENDPOINTS` — métodos y helpers invocados por cada subcomando.

## Restricciones

- La CLI no imprime el token salvo que el usuario ejecute `smn auth` (que devuelve la respuesta de `users/create`).
- Los mensajes de error de argumentos y de API no deben filtrar datos sensibles.
