package store

// seedPosts is the demo content inserted on first run. Keeping it in Go avoids
// runtime file reads (Next does not trace those for Go handlers); the schema is
// embedded for the same reason.
var seedPosts = []struct {
	Slug      string
	Title     string
	Excerpt   string
	Body      string
	Tags      []string
	Published bool
	CreatedAt string
	UpdatedAt string
}{
	{
		Slug:    "nextjs-16-5-go-route-handlers",
		Title:   "Next.js 16.5: Go Route Handlers en el App Router",
		Excerpt: "Un archivo route.go alcanza para escribir endpoints con net/http dentro de Next.js. Qué funciona, qué no, y por qué es experimental.",
		Tags:    []string{"nextjs", "go", "experimental"},
		Body: `Next.js 16.5 abrió una puerta que parecía cerrada: escribir Route Handlers en Go sin abandonar el App Router. La convención es simple. En cualquier carpeta de **app/** agregás un archivo **route.go** y exportás funciones llamadas **GET**, **POST**, **PUT**, **PATCH**, **DELETE**, **HEAD** u **OPTIONS**.

~~~go
package route

import (
    "encoding/json"
    "net/http"
)

func GET(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "message": "Hello from Go!",
    })
}
~~~

Para habilitarlo necesitás **experimental.goRoutes** en **next.config.ts**, Turbopack y Go 1.24 o superior en el PATH. En desarrollo cada route se compila por separado. En **next build** todas las routes Go se compilan en un único ejecutable y **next start** lo corre sin necesitar el toolchain.

La letra chica importa. Las routes Go siempre son dinámicas: no hay ISR, generateStaticParams ni export estático. Tampoco podés compartir la URL con un **route.ts** o una página. Y en producción todas las routes viven en un mismo proceso, así que el estado global se comparte.

Este blog usa exactamente ese modelo: la UI sigue en TypeScript y React, y la API de posts vive en Go. Es una forma concreta de medir el costo real de migrar una ruta sin mover toda la aplicación.`,
		Published: true,
		CreatedAt: "2026-12-02T09:00:00Z",
		UpdatedAt: "2026-12-02T09:00:00Z",
	},
	{
		Slug:    "migrating-typescript-api-to-go",
		Title:   "Migrar una API de TypeScript a Go sin romper el contrato",
		Excerpt: "El mapeo de Request/Response a net/http es la parte fácil. Lo difícil es congelar el contrato, mover los datos y probar la paridad.",
		Tags:    []string{"go", "migration", "nextjs"},
		Body: `La primera tentación al migrar una ruta es traducir el handler línea por línea. Funciona para un endpoint de juguete, pero falla cuando hay autenticación, validación, cookies y una base de datos de por medio. El orden que mejor resultado da es otro.

Primero congelá el contrato. Antes de tocar el **route.ts**, capturá respuestas reales para una matriz de requests: listado, detalle, 404, body inválido, usuario sin permiso. Guardalas como fixtures. Esas fixtures son tu red de seguridad y, además, documentan el comportamiento que la UI ya consume.

Segundo, separá la lógica del adaptador. El **route.go** debería ser un wrapper de pocas líneas que llama a un paquete **internal/api**. Ahí viven la validación, los errores y el acceso a datos. Ese paquete sí se puede testear con **httptest** y no depende de los directorios con corchetes que Next usa para las rutas dinámicas.

Tercero, reimplementá el acceso a datos. Prisma o Drizzle no se pueden invocar desde Go. Si el modelo es chico, un **database/sql** con SQL explícito es suficiente. Si es grande, conviene extraer un servicio o aceptar que la migración no es rentable todavía.

El mapeo básico queda así:

- **request.nextUrl.searchParams** pasa a **r.URL.Query()**.
- **await params** pasa a **r.PathValue("slug")**.
- **await request.json()** pasa a **json.NewDecoder** con **http.MaxBytesReader**.
- **NextResponse.json** pasa a headers, WriteHeader y json.Encoder.
- **cookies()** pasa a **r.Cookie** y **http.SetCookie**.
- **redirect()** pasa a **http.Redirect**.

La paridad no es solo el body. Revisá status codes, headers, formato de errores y el comportamiento automático de HEAD y OPTIONS. Ahí aparecen las diferencias que rompen clientes sin que los tests felices las detecten.`,
		Published: true,
		CreatedAt: "2026-11-28T14:30:00Z",
		UpdatedAt: "2026-11-28T14:30:00Z",
	},
	{
		Slug:    "sqlite-pure-go-cgo",
		Title:   "SQLite pure-Go: CGO deshabilitado sin drama",
		Excerpt: "Next compila las routes Go con CGO_ENABLED=0. Eso descarta mattn/go-sqlite3 y convierte a modernc.org/sqlite en la opción natural.",
		Tags:    []string{"go", "sqlite", "performance"},
		Body: `El detalle que más sorprende al principio es que **next build** compila las routes Go con CGO deshabilitado. No es una decisión arbitraria: el ejecutable tiene que ser portable y no depender de una toolchain de C. La consecuencia práctica es inmediata: **github.com/mattn/go-sqlite3** no compila.

La alternativa es **modernc.org/sqlite**, una implementación pure-Go de SQLite. La uso en este blog con **database/sql** y funciona sin CGO. El binario crece, pero el build es reproducible y no necesita libraries del sistema.

~~~go
db, err := sql.Open("sqlite", path)
if err != nil {
    return err
}
db.SetMaxOpenConns(1)
db.Exec("PRAGMA journal_mode=WAL;")
db.Exec("PRAGMA busy_timeout=5000;")
db.Exec("PRAGMA foreign_keys=ON;")
~~~

Dos detalles de operación. El primero: en **next dev** cada route puede correr en su propio proceso, así que no confíes en estado en memoria compartido. SQLite con WAL y busy_timeout maneja varios procesos lectores y un escritor. El segundo: el build no descarga dependencias. Corré **go mod download** en CI y commiteá **go.sum**.

También hay una trampa específica de Next. Los directorios dinámicos como **app/api/posts/[slug]** no son import paths válidos para Go. **go mod tidy** y **go test ./...** fallan con un error de “invalid char '['”. La solución es mantener todos los imports de terceros dentro de **internal/** y testear con **go test ./internal/...**. Para ordenar el módulo, un script que corre tidy en una copia temporal sin los corchetes evita el problema.`,
		Published: true,
		CreatedAt: "2026-11-21T11:15:00Z",
		UpdatedAt: "2026-11-21T11:15:00Z",
	},
	{
		Slug:    "go-single-process-production",
		Title:   "El proceso único de Go en producción (y sus trampas)",
		Excerpt: "En next build todas las routes Go comparten un ejecutable. Eso simplifica el deploy, pero cambia las reglas del estado global.",
		Tags:    []string{"go", "architecture", "nextjs"},
		Body: `En desarrollo, Next compila cada route Go por separado. En producción, **next build** junta todas las routes en un solo ejecutable y **next start** lo corre como un único proceso. Es una diferencia de modelo mental que conviene tener presente desde el día uno.

Lo bueno: un solo binario, un solo proceso, menos overhead. Lo delicado: todo lo que sea global se comparte. Las funciones **init**, las variables de paquete, los registros en **http.DefaultServeMux**, las definiciones de **flag** y las métricas en un registry global pueden chocar si dos routes hacen lo mismo dos veces.

La regla práctica es simple: el estado de una request vive en la request. Si necesitás inicialización compartida, hacela una sola vez en un paquete **internal/** con **sync.Once** y manejá el error por request. No registres handlers en el mux global desde una route. No uses flags globales para configuración. No asumas que cada route tiene su propio proceso en producción.

También cambia la observabilidad. Un panic en un handler aborta la conexión. Si querés un 500 limpio, envolvé los handlers con un middleware de recovery que revise si los headers ya se enviaron. Los logs de **log/slog** salen por el stderr del proceso Go y Next los muestra junto al resto.

El deploy tiene sus propios límites: el build apunta al OS y arquitectura de la máquina que compila, CGO está deshabilitado y los adapters necesitan soportar **runtime: 'go'**. Para self-hosting con **next start** o **output: 'standalone'** alcanza; para serverless hay que revisar caso por caso.`,
		Published: true,
		CreatedAt: "2026-11-14T16:45:00Z",
		UpdatedAt: "2026-11-14T16:45:00Z",
	},
	{
		Slug:    "route-handlers-request-response",
		Title:   "Del Request de Next.js al ResponseWriter de Go",
		Excerpt: "Una tabla de equivalencias para migrar params, query, body, cookies, headers, redirects y streaming sin perder el contrato.",
		Tags:    []string{"nextjs", "go", "api"},
		Body: `La API de **route.ts** está construida sobre Web Request y Web Response. **route.go** usa **net/http**. La traducción es mecánica casi todo el tiempo, pero hay que conocer las diferencias para no cambiar el contrato sin querer.

Params y query:

- **const { slug } = await params** equivale a **r.PathValue("slug")**.
- Para catch-all, Next genera **ParamValues(r, "slug")**, que devuelve los segmentos decodificados.
- **request.nextUrl.searchParams.get("q")** equivale a **r.URL.Query().Get("q")**.
- **searchParams.getAll("tag")** equivale a **r.URL.Query()["tag"]**.

Body y headers:

- **await request.json()** equivale a **json.NewDecoder(r.Body)**. Agregá **http.MaxBytesReader** para limitar el tamaño.
- **await request.formData()** equivale a **r.ParseMultipartForm** o **r.ParseForm**.
- **request.headers.get("x")** equivale a **r.Header.Get("x")**.
- **cookies()** equivale a **r.Cookie("name")**; para escribir, **http.SetCookie**.

Respuesta y streaming:

- **NextResponse.json(data, { status })** equivale a setear Content-Type, **w.WriteHeader(status)** y **json.NewEncoder(w).Encode(data)**.
- **NextResponse.redirect(url)** equivale a **http.Redirect**.
- Un **ReadableStream** se reemplaza con **http.Flusher** y **r.Context().Done()** para cortar si el cliente se desconecta.

Dos diferencias que suelen morder. Primero, **json.Encoder** agrega un salto de línea al final; si comparás bytes contra **NextResponse.json**, vas a ver un diff que no importa. Segundo, el formato de errores de **http.Error** es texto plano, no JSON. Si la UI espera un envelope JSON, escribí un helper propio y usalo en todos los handlers.

Por último, los headers se escriben antes de **WriteHeader**. Si tu handler setea un header después de escribir el body, el cliente nunca lo va a ver.`,
		Published: true,
		CreatedAt: "2026-11-07T08:20:00Z",
		UpdatedAt: "2026-11-07T08:20:00Z",
	},
	{
		Slug:    "when-not-to-migrate-to-go",
		Title:   "Cuándo NO migrar una ruta a Go",
		Excerpt: "Go Route Handlers es una herramienta para workloads concretos, no una excusa para reescribir toda la API. Estos son los casos donde conviene frenar.",
		Tags:    []string{"go", "architecture", "opinion"},
		Body: `Que se pueda no significa que convenga. Migrar una ruta a Go tiene un costo real: otro lenguaje, otra toolchain, otra capa de tests y una base de datos que hay que reimplementar. Vale la pena cuando el workload lo justifica, no por moda.

Buenos candidatos:

- Webhooks de alto throughput con validación de firma y escritura simple.
- Proxies o agregadores que hacen mucho I/O y poca transformación de datos.
- Procesamiento intensivo de JSON, CSV o metadata.
- Endpoints con SQL estable y un contrato chico.
- Health checks, feeds RSS y respuestas no-UI.

Malos candidatos:

- Routes que dependen de **runtime: 'edge'**. Go no corre en ese runtime.
- WebSockets o HTTP trailers. No están soportados.
- ISR, **generateStaticParams** o **output: 'export'**. Las routes Go son siempre dinámicas.
- Server Actions o renderizado de React. Eso sigue en Node.
- Autenticación atada a una librería JS como Auth.js. Go no puede llamar **auth()**; hay que validar el token o inyectar headers desde **proxy.ts**.
- Modelos grandes de Prisma o Drizzle con relaciones complejas. Reimplementar el ORM en SQL puede costar más que el beneficio.
- Plataformas serverless sin adapter que soporte **runtime: 'go'**.
- Routes que son principalmente una llamada a otro paquete JavaScript.

Un buen ejercicio es puntuar cada ruta con cuatro ejes: volumen, costo de CPU, complejidad del contrato y dependencia del ecosistema JS. Si el volumen y el CPU son altos pero el contrato es chico, Go brilla. Si el contrato es grande y el equipo vive en TypeScript, probablemente no.

La feature todavía es experimental. Para producción conviene esperar estabilidad, soporte de adapters y una estrategia clara de rollback. Mientras tanto, un endpoint de Go al lado de la API existente es una forma de bajo riesgo para medir latencia, CPU y experiencia de mantenimiento.`,
		Published: true,
		CreatedAt: "2026-10-30T10:00:00Z",
		UpdatedAt: "2026-10-30T10:00:00Z",
	},
}
