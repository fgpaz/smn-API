---
id: GOV-SMN-API
kind: governance
status: active
language: es
title: "Gobierno de la wiki de smn-API"
---

# Gobierno de la wiki de smn-API

```yaml
wiki_contract: WIKI-CONTRACT-v1
version: 1
language: es
traits:
  exposes_api: "El package Go smnapi y la CLI smn son la superficie pública que consume fgpaz/clima y otros clientes; el contrato está en CT-SMN-01."
layer_exceptions: []
```

## Autoridad y alcance

- La wiki canónica de este repositorio vive en `.docs/wiki/` y sigue `WIKI-CONTRACT-v1` (modelo 1.8).
- La política AE fuente es `.docs/ae/repo-policy.yaml`; `CLAUDE.md` y `AGENTS.md` son proyecciones generadas por el renderer de `ae-crear-politicas` y nunca se editan a mano.
- Gabriel Paz es dueño de las decisiones de producto, alcance y arquitectura.
- El idioma de los documentos es español; los identificadores, rutas y comandos quedan exactos.
- Los índices y matrices (RS, FL, RF × TP, UJ) se derivan a pedido con mi-lsp (`mi-lsp nav wiki ...`) y `wiki-graph.mjs`; no se mantienen archivos índice escritos a mano.
- La página derivada `03_architecture/rf-dp-coupling.md` se regenera con `wiki-architecture/scripts/rf-coupling.mjs --write`; nunca se edita a mano.

## Traits

Solo se declara `exposes_api`:

- `exposes_api`: el módulo Go `github.com/fgpaz/smn-API` (package `smnapi`) y la CLI `smn` son la superficie pública que consumen otros proyectos (hoy `fgpaz/clima`). Su contrato está en [CT-SMN-01](07_technical/contracts/CT-SMN-01.md).

No aplican (y por eso no se declaran):

- `has_ui`: no hay interfaz gráfica; el producto es una biblioteca Go y un comando de terminal.
- `stores_data`: el cliente es sin estado; no tiene base de datos ni persistencia propia. Los favoritos y preferencias viven en el usuario anónimo del SMN, y el JWT solo se cachea en memoria.
- `sold_product`: es una herramienta interna, no un producto que se venda.

## Reglas de la wiki

- Prefijo de identificadores: `SMN` (`RS-SMN-*`, `FL-SMN-*`, `RF-SMN-*`, `TP-SMN-*`, `CMP-SMN-*`, `ADR-SMN-*`, `TECH-SMN-*`, `CT-SMN-*`, `UJ-SMN-*`).
- Los documentos en estado `active` describen comportamiento implementado y verificado en el repo.
- `docs/ENDPOINTS.md` es el inventario canónico de endpoints extraídos del APK; la wiki lo referencia y lo cubre por requisitos.
