---
wiki_contract: WIKI-CONTRACT-v1
id: ARCH-SMN-01
kind: architecture
status: active
title: "Arquitectura de smn-API"
---

# Arquitectura de smn-API

## Contexto

`smn-API` es un módulo Go (`github.com/fgpaz/smn-API`, package `smnapi`) más una CLI (`cmd/smn`). Reproduce las rutas HTTP de la API móvil del SMN que usa la aplicación oficial de Android `ar.gob.smn` v0.1.0, en la que se relevaron 23 endpoints repartidos en 8 servicios. El backend `fgpaz/clima` y cualquier otro programa Go lo consumen importándolo; una persona puede usar la CLI.

```mermaid
C4Context
title smn-API - contexto
Person(dev, "Desarrollador / script", "Ejecuta la CLI smn en la terminal")
System(clima, "fgpaz/clima", "Backend Go que consume smn-API")
System(smnapi, "smn-API", "Módulo Go smnapi y CLI smn")
System_Ext(api, "API móvil del SMN", "https://apimobilecloud.smn.gob.ar/api/")
System_Ext(apk, "APK oficial ar.gob.smn v0.1.0", "Fuente del inventario de endpoints")
Rel(clima, smnapi, "importa github.com/fgpaz/smn-API")
Rel(dev, smnapi, "ejecuta smn <comando>")
Rel(smnapi, api, "HTTPS + JWT anónimo")
Rel(smnapi, apk, "documenta sus 23 endpoints")
```

## Contenedores (C4)

```mermaid
C4Container
title smn-API - contenedores
Container(cli, "CLI smn", "Go, cmd/smn/main.go", "Expone los 23 endpoints y helpers por terminal")
Container(endpoints, "Endpoints y tipos", "Go, endpoints.go, types.go, helpers.go", "Métodos tipados, ranking, alias, orden de frames")
Container(session, "Sesión anónima", "Go, session.go", "users/create, caché y renovación del JWT")
Container(transport, "Transporte HTTP", "Go, client.go, config.go", "Reintentos con backoff, semántica 404/vacío, APIError")
Container(docs, "Inventario de endpoints", "Markdown, docs/ENDPOINTS.md", "Evidencia del APK y respuestas reales")
System_Ext(api, "API móvil del SMN", "HTTPS, apimobilecloud.smn.gob.ar")
Rel(cli, endpoints, "llama")
Rel(endpoints, session, "pide sesión")
Rel(endpoints, transport, "envía HTTP")
Rel(session, transport, "envía HTTP")
Rel(transport, api, "HTTPS + Bearer")
Rel(docs, api, "documenta")
```

Los componentes y sus límites están en [CMP-SMN-HTTP](03_architecture/CMP-SMN-HTTP.md), [CMP-SMN-SESSION](03_architecture/CMP-SMN-SESSION.md), [CMP-SMN-ENDPOINTS](03_architecture/CMP-SMN-ENDPOINTS.md) y [CMP-SMN-CLI](03_architecture/CMP-SMN-CLI.md).

## Decisiones clave

- [ADR-SMN-01](03_architecture/ADR-SMN-01.md): implementación propia en Go, no un fork ni un wrapper del cliente Python de referencia.
- [ADR-SMN-02](03_architecture/ADR-SMN-02.md): fuente única en la API móvil del APK oficial (`apimobilecloud.smn.gob.ar/api/`) con JWT anónimo de `users/create`.
- [ADR-SMN-03](03_architecture/ADR-SMN-03.md): `404` y `200` sin cuerpo significan «sin datos»; reintentos con backoff ante `5xx`/red; renovación de token ante `401/403`; `*APIError` para el resto de `4xx`.

La matriz de diseño RF × componentes se genera en [rf-dp-coupling.md](03_architecture/rf-dp-coupling.md) y no se edita a mano.
