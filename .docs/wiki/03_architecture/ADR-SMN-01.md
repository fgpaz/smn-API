---
wiki_contract: WIKI-CONTRACT-v1
id: ADR-SMN-01
kind: decision
status: active
title: "Implementación propia en Go en lugar de fork del cliente Python de referencia"
approved_by: "Gabriel Paz"
approved_at: "2026-12-22"
approval_evidence: "Instrucción directa de Gabriel en el hilo T3 8625d23f (2026-12-22): «nosotros usamos go»; pedido previo: repo fgpaz/smn-API propio y no fork."
links:
  affects: [FL-SMN-01, FL-SMN-02, FL-SMN-03, FL-SMN-04, FL-SMN-05, FL-SMN-06, RF-SMN-01, RF-SMN-02, RF-SMN-03, RF-SMN-04, RF-SMN-05, RF-SMN-06, RF-SMN-07, RF-SMN-08, RF-SMN-09, RF-SMN-10]
---

# Implementación propia en Go en lugar de fork del cliente Python de referencia

## Contexto

Gabriel pidió un repositorio propio `fgpaz/smn-API` basado en `https://github.com/nixietab/smn-API` (cliente Python de la API móvil del SMN) para consultar todos los endpoints de Argentina sin depender de terceros. La primera entrega se hizo en Python; luego Gabriel aclaró que «nosotros usamos go» y pidió integrar todo en las APIs internas en Go.

## Decisión

El repositorio `fgpaz/smn-API` es un módulo Go propio (`module github.com/fgpaz/smn-API`, package `smnapi`, Go 1.22+) sin dependencias externas, escrito desde cero, con CLI en `cmd/smn`. Reemplaza la implementación Python anterior, que se eliminó para mantener una sola fuente de verdad. El repo no es fork (`isFork: false`), es público, licencia MIT y todo su contenido es nuestro.

## Consecuencias

- El consumidor natural (el backend `fgpaz/clima`, escrito en Go) puede importar el módulo directamente con `go get github.com/fgpaz/smn-API`.
- La superficie pública queda tipada en Go: 23 métodos de endpoint, helpers y constantes, documentados en [TECH-SMN-02](../07_technical/TECH-SMN-02.md) y [CT-SMN-01](../07_technical/contracts/CT-SMN-01.md).
- Se pierde la CLI Python anterior; no había consumidores externos conocidos al momento del cambio.
- Sin dependencias: solo biblioteca estándar de Go.

## Alternativas descartadas

- **Fork del repo `nixietab/smn-API`**: Gabriel pidió explícitamente que no sea fork y que todo parezca y sea 100% nuestro.
- **Mantener Python y agregar Go en paralelo**: duplicaría las fuentes de verdad y el mantenimiento; Gabriel indicó que el stack es Go.
- **Wrapper de la web pública del SMN en lugar de la API móvil**: no cubre los 23 endpoints (clima actual, pronóstico, imágenes, favoritos) que solo expone la API móvil.

## Revisar si

- Aparece otro consumidor que necesite Python o un binding distinto.
- Se decide publicar el módulo en un registro externo o cambiar el path del módulo.
