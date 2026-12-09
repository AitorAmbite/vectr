# VECTR // HTTP CLIENT

Cliente HTTP de escritorio nativo, ultrarrápido y sin bloat construido con **Wails v3 (Go)** + **Vue 3 (TypeScript)**. Diseñado con estética empresarial de bordes rectos (`0px`) y enfocado únicamente en lo funcional.

## Características

- **Motor HTTP nativo en Go**: HTTP/2 con connection pooling, cancelación en vuelo (`ABORT`), desglose de latencia `net/http/httptrace` (**DNS · TCP · TLS · TTFB · Download**), mini **Benchmark / Load Tester** concurrente (`BENCH` con `req/s` y `p50/p95/p99`), timeouts configurables, control de redirects y TLS opcional por petición.
- **Request Builder completo**: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`, query params, headers con toggle on/off, body (`NONE`, `JSON` con validador y formateador, `RAW`, `URLENCODED`, `MULTIPART` con selector nativo de archivos) y autenticación (`Bearer`, `Basic`, `API Key` en header o query).
- **Entornos y variables**: interpolación `{{variable}}` en URL, params, headers, auth y body.
- **Colecciones e historial local**: persistencia atómica en `~/.config/vectr/workspace.json` (`0600`), importación (**OpenAPI 3.x / Swagger 2.0 por URL o archivo, Postman Collection v2.1 y VECTR JSON**), exportación JSON nativa (`EXPORT`), renombrado inline de colecciones, duplicado rápido de peticiones, búsqueda instantánea y multi-pestañas.
- **Command Palette (`Ctrl+K`)**: navegación y acciones completas desde teclado (buscar endpoints, cambiar de entorno, lanzar benchmark, importar OpenAPI/cURL, cambiar tema/layout).
- **Import / Export cURL**: parseo directo de comandos cURL y exportación con escapado POSIX seguro.
- **Interfaz empresarial redimensionable**: paneles arrastrables (sidebar y split Request/Response en modo horizontal `H` o vertical `V`, doble clic para resetear), tema **Dark / Light** y visor JSON con resaltado sin `v-html`, números de línea, filtro en tiempo real y guardado de respuesta a disco (`SAVE`).

## Atajos de teclado

| Atajo | Acción |
| --- | --- |
| `Ctrl+K` | Abrir Command Palette |
| `Ctrl+Enter` | Enviar petición activa |
| `Ctrl+S` | Guardar petición en colección |
| `Ctrl+T` | Nueva pestaña |
| `Ctrl+W` | Cerrar pestaña activa |

## Seguridad

- Validación estricta de headers según RFC 7230 (`httpguts`).
- Solo esquemas `http` y `https` permitidos (incluyendo validación en cada salto de redirect).
- Limpieza automática de `Authorization`, `Cookie` y `API Key` en redirects cross-origin.
- Límite de lectura de respuesta de `10 MB` para evitar OOM.
- Redacción de credenciales literales antes de guardar entradas en el historial (preservando referencias `{{variable}}`).
- Escritura atómica en disco (`os.CreateTemp` + `0600` + `Sync` + `Rename`).
- Política `Content-Security-Policy` restrictiva en el WebView y renderizado JSON sin `v-html`.
- El bridge HTTP de desarrollo está aislado tras el build tag `devbridge` y no se compila en producción.

## Descargar para Windows

Descarga `vectr-windows-amd64.zip` desde la [última release](https://github.com/AitorAmbite/vectr/releases/latest), extrae el ZIP y ejecuta `vectr.exe`. Requiere Windows x64 y [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/).

El ejecutable no está firmado digitalmente; Windows puede mostrar una advertencia de SmartScreen. Cada push o merge en `main` publica una nueva release después de pasar los tests y compilar en Windows, con nombres como `Release v0.0.1`. La versión empieza en `v0.0.1` e incrementa el último número del mayor tag `vX.Y.Z` existente. Las PR validan el mismo build sin publicar. También puedes lanzar el workflow **Windows release** manualmente en `main` o subir un tag `vX.Y.Z` para publicar una versión concreta. Se incluye `SHA256SUMS.txt` para verificar el ZIP.

## Requisitos de desarrollo

- **Go** `1.24+`
- **Node.js** + **pnpm**
- **Wails v3 CLI** (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`)
- **Linux**: `webkit2gtk-4.1` y `gtk3`

## Compilar y ejecutar

```bash
# Instalar dependencias del frontend
pnpm --dir frontend install

# Compilar frontend (typecheck + Vite producción)
pnpm --dir frontend build

# Compilar binario nativo
go build -trimpath -ldflags="-s -w" -o bin/vectr .

# Ejecutar
./bin/vectr
```

### Desarrollo y tests

```bash
# Ejecutar tests de Go con detector de carreras
go test -race -v ./internal/... ./services/...

# Regenerar bindings TypeScript de Wails v3 tras cambiar services/
wails3 generate bindings -ts -d frontend/bindings

# Modo desarrollo nativo con Wails v3
wails3 dev
```

## Estructura del proyecto

```text
├── main.go                     # Entrada Wails v3 (ventana nativa + assets embebidos)
├── devbridge_disabled.go       # No-op en builds de producción
├── devbridge_enabled.go        # Bridge HTTP loopback opcional (-tags devbridge)
├── services/
│   └── apiservice.go           # Servicio expuesto a Vue 3 vía bindings de Wails v3
├── internal/
│   ├── models/models.go        # Estructuras de dominio compartidas
│   ├── httpclient/
│   │   ├── engine.go           # Motor HTTP nativo, pooling, timeouts y seguridad
│   │   └── curl.go             # Import/Export cURL
│   └── storage/store.go        # Almacenamiento local atómico JSON (0600)
└── frontend/
    └── src/
        ├── App.vue             # Workbench principal, pestañas y paneles redimensionables
        ├── api.ts              # Cliente Wails v3 / dev-bridge
        ├── styles/enterprise.css
        ├── utils/format.ts     # Formateo y tokenizador JSON seguro
        └── components/         # Sidebar, RequestPane, ResponsePane, KeyValueGrid, Modals
```
