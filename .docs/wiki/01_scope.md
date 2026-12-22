---
wiki_contract: WIKI-CONTRACT-v1
id: SMN-SCOPE
kind: scope
status: active
title: "Alcance de smn-API"
---

# Alcance de smn-API

## Objetivo

Proveer un cliente **Go propio y sin dependencias** (`github.com/fgpaz/smn-API`) que consulte todos los endpoints de la API móvil del Servicio Meteorológico Nacional de Argentina que usa la aplicación oficial `ar.gob.smn`, y documentar el inventario completo de esos endpoints con evidencia del APK.

## Propuesta de valor

Que un programa Go (hoy el backend `fgpaz/clima`) obtenga localidades, clima actual, pronóstico, alertas, avisos a corto plazo, imágenes, favoritos y preferencias del SMN con tipos estables y manejo automático de sesión, reintentos y respuestas vacías; y que cualquier desarrollador pueda saber qué método del cliente corresponde a cada endpoint del APK sin descompilarlo.

## Capacidades

- Buscar localidades por texto, aplicar alias conocidos, rankear resultados y resolver el lugar más cercano a coordenadas.
- Consultar condiciones actuales y pronóstico semanal por localidad.
- Consultar áreas de alerta, alertas por área, avisos a corto plazo (ACP), mapa de pronóstico y fechas de actualización.
- Listar y ordenar imágenes de radares, satélites y modelos WRF.
- Gestionar favoritos y preferencias del usuario anónimo del SMN.
- Crear y renovar automáticamente la sesión anónima (JWT) y tolerar fallas transitorias del servicio.
- Exponer todo por una CLI (`smn`) y documentar los 23 endpoints extraídos del APK en `docs/ENDPOINTS.md`.

## Actores

- **Programa Go consumidor** (p. ej. `fgpaz/clima`): importa `github.com/fgpaz/smn-API` (`package smnapi`) y llama a los métodos del cliente.
- **Persona o script en la terminal**: ejecuta `smn <comando>` para consultar cualquier endpoint.
- **Desarrollador**: consulta `docs/ENDPOINTS.md`, `README.md` y esta wiki para saber qué endpoint del APK da cada dato.

## Áreas funcionales

1. Lugares: búsqueda, alias, ranking, lugar más cercano.
2. Pronóstico: condiciones actuales, pronóstico semanal, mapa de temperaturas, fechas de actualización.
3. Alertas: áreas de alerta, alertas por área, alertas completas por área, ACP.
4. Imágenes: radares, satélites, WRF.
5. Usuario: favoritos y preferencias.
6. Sesión y transporte: usuario anónimo, JWT, reintentos, errores tipados.
7. Superficie de terminal: CLI `smn`.
8. Inventario documental: los 23 endpoints del APK con evidencia.

## Fuera de alcance

- Interfaz gráfica (web, escritorio o móvil).
- Servidor, proxy o API de red propia; el repositorio es una biblioteca Go y una CLI.
- Base de datos o persistencia propia (el cliente es sin estado; el JWT se cachea solo en memoria).
- Procesamiento de imágenes de radar/satélite/WRF o modelos meteorológicos propios.
- Login de usuarios reales del SMN con email y contraseña (solo usuario anónimo y, por completitud, el endpoint `authenticate`).
- Redistribución de los datos del SMN; solo se documenta y consume la API pública que usa la app oficial.
- Publicación como paquete en un registro externo.
