---
wiki_contract: WIKI-CONTRACT-v1
id: UJ-SMN-02
kind: journey
status: active
title: "Una persona consulta el SMN desde la terminal"
surface: cli
links:
  experiences: [RS-SMN-01]
  stages: [FL-SMN-05]
---

# Una persona consulta el SMN desde la terminal

## Actor e intención

Una persona o un script quiere ver el clima de un lugar, el pronóstico o una alerta desde la terminal sin escribir código Go.

## Contexto y disparador

Tiene compilado el binario `smn` (o usa `go run ./cmd/smn`) y ejecuta un subcomando, por ejemplo `smn today "Bariloche"` o `smn --compact updates`.

## Etapas

1. **Ejecutar el comando:** `smn [--compact] [--base-url URL] [--token JWT] <comando> [argumentos]`.
2. **Construir el cliente:** la CLI instancia `smnapi.New()` y aplica los flags globales.
3. **Resolver lugar o id:** si el comando espera un lugar, se resuelve por nombre; si recibe un número, se usa como id.
4. **Llamar al endpoint:** se invoca el método del cliente correspondiente.
5. **Leer el JSON:** la salida es JSON por stdout (indentado o en una línea con `--compact`); si hay error, va a stderr con `error:` y el código de salida es 1.

## Éxito percibido

Ve la respuesta del endpoint en JSON legible por humanos o procesable por scripts, con código de salida 0; ante un problema entiende el error por stderr y el código 1.

## Fuera del recorrido

- Uso como biblioteca desde código Go.
- Interfaces gráficas.
