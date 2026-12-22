---
wiki_contract: WIKI-CONTRACT-v1
id: FL-SMN-05
kind: flow
status: active
title: "Consultar el SMN desde la terminal con la CLI smn"
links:
  fulfills: [RS-SMN-01]
---

# Consultar el SMN desde la terminal con la CLI smn

## Objetivo

Permitir que una persona o un script consulte cualquiera de los 23 endpoints desde la terminal y reciba JSON por stdout.

## Alcance

Cubre el binario `smn` (`cmd/smn/main.go`) y todos sus subcomandos y flags globales (`--compact`, `--base-url`, `--token`).

## Actores

- Una persona o un script que ejecuta `smn <comando> [argumentos]` (o `go run ./cmd/smn ...`).
- La API móvil del SMN a través del cliente Go.

## Pre/postcondiciones

- **Pre:** binario `smn` compilado (`go build ./cmd/smn`) o `go run ./cmd/smn`; salida a internet para los comandos que llaman al SMN.
- **Post:** imprime el resultado en JSON (indentado por defecto) por stdout y sale con código 0, o imprime `error: ...` por stderr y sale con código 1.

## Secuencia

### P1 · Ejecutar el comando

`smn [--compact] [--base-url URL] [--token JWT] <comando> [argumentos]`. Los flags globales se pueden escribir en cualquier posición; el primer argumento no-flag es el comando.

### P2 · Construir el cliente

Se llama a `smnapi.New()` y, si corresponde, `WithBaseURL` y `WithToken`. La API key propia del SMN se toma de `SMN_APP_TOKEN` (o `WithAPIKey`); sin clave, los comandos que usan rutas protegidas fallan con `ErrMissingAPIKey`.

### P3 · Resolver lugar o id

Comandos como `today`, `weekly`, `alerts`, `alerts-all` y `short-term` aceptan un nombre de lugar (se resuelve con alias y ranking) o un id numérico.

### P4 · Llamar al endpoint

Se invoca el método del cliente correspondiente al subcomando.

### P5 · Serializar la salida

Se serializa en JSON con `json.Encoder` sin escapar HTML: indentado con dos espacios, o en una línea si se pasó `--compact`. Ante error, se imprime en stderr y se devuelve código 1.

```mermaid
sequenceDiagram
participant P as Persona o script
participant CLI as smn (cmd/smn)
participant C as smnapi.Client
participant S as API SMN
P->>CLI: P1 smn today "Bariloche"
CLI->>C: P2 New()
CLI->>C: P3 ResolveWithToday(ctx, "Bariloche")
C->>S: P3/P4 GET locations/search, POST users/create, GET forecast/today
S-->>C: datos
C-->>CLI: ResolvedToday
CLI-->>P: P5 JSON por stdout (exit 0)
```

## Restricciones ADR

- [ADR-SMN-01](../03_architecture/ADR-SMN-01.md): la implementación propia es en Go.
- [ADR-SMN-02](../03_architecture/ADR-SMN-02.md): fuente y sesión anónima.
