---
wiki_contract: WIKI-CONTRACT-v1
id: RS-SMN-01
kind: outcome
status: active
title: "Consultar el SMN desde Go y desde la terminal sin dependencias"
---

# Consultar el SMN desde Go y desde la terminal sin dependencias

## Resultado observable

Un programa Go importa `github.com/fgpaz/smn-API`, crea un cliente con `smnapi.New()` y obtiene datos reales del SMN (localidad, clima actual, pronóstico) sin instalar paquetes de terceros; una persona obtiene lo mismo ejecutando `smn <comando>` en la terminal.

## Beneficiario

Desarrolladores y servicios propios en Go que necesitan datos meteorológicos oficiales de Argentina, en particular el backend `fgpaz/clima`.

## Criterios de éxito

- `go get github.com/fgpaz/smn-API` compila con Go 1.22+ sin dependencias externas (solo biblioteca estándar).
- Con unas pocas líneas de Go se resuelve un lugar (`ResolveWithToday`) y se obtiene su clima actual y su pronóstico semanal.
- La CLI `smn` permite consultar los 23 endpoints con salida JSON.
- El repo es propio (`fgpaz/smn-API`), no es fork y tiene licencia MIT.

## Fuera de alcance del RS

- Interfaz gráfica, servidor propio y persistencia local.
- Datos que el SMN no publique en la API móvil del APK.
