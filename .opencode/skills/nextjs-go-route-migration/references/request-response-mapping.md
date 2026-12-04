# Request / Response Mapping

This is the practical translation table between `route.ts` and `route.go`.

## Summary

| Next.js | Go |
| --- | --- |
| `export async function GET(request: Request)` | `func GET(w http.ResponseWriter, r *http.Request)` |
| `export async function POST(request: Request)` | `func POST(w http.ResponseWriter, r *http.Request)` |
| `const { slug } = await params` | `r.PathValue("slug")` |
| `params.slug` for catch-all | `ParamValues(r, "slug")` |
| `request.nextUrl.searchParams.get("q")` | `r.URL.Query().Get("q")` |
| `request.nextUrl.searchParams.getAll("tag")` | `r.URL.Query()["tag"]` |
| `await request.json()` | `json.NewDecoder(r.Body)` |
| `await request.formData()` | `r.ParseMultipartForm(...)` |
| `await request.text()` | `io.ReadAll(r.Body)` |
| `request.headers.get("x")` | `r.Header.Get("x")` |
| `cookies()` | `r.Cookie("name")` |
| `(await cookies()).set(...)` | `http.SetCookie(w, ...)` |
| `NextResponse.json(data, { status })` | `Content-Type` + `WriteHeader` + `json.Encoder` |
| `NextResponse.redirect(url, status)` | `http.Redirect(w, r, url, status)` |
| `new Response(stream)` | `http.Flusher` + `r.Context().Done()` |
| `export const maxDuration = 30` | `const MaxDuration = 30` |
| `export const runtime = 'edge'` | unsupported |
| `export const revalidate = 60` | not applicable |
| `generateStaticParams` | not applicable |
| `after()` | no completion guarantee |
| `auth()` (Auth.js) | validate JWT/API key or trusted proxy header |
| Prisma/Drizzle | reimplement query in Go |

## JSON response

TypeScript:

```ts
return NextResponse.json({ post }, { status: 201 });
```

Go:

```go
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

writeJSON(w, http.StatusCreated, map[string]any{"post": post})
```

`json.Encoder` appends a newline. Compare JSON semantically in parity tests.

## Error envelope

Use one envelope everywhere:

```json
{
  "error": {
    "code": "not_found",
    "message": "Post not found"
  }
}
```

```go
type errorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	var body errorEnvelope
	body.Error.Code = code
	body.Error.Message = message
	writeJSON(w, status, body)
}
```

Do not use `http.Error` if the client expects JSON; it writes plain text.

## Request body

```go
r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
dec := json.NewDecoder(r.Body)
dec.DisallowUnknownFields()
if err := dec.Decode(&input); err != nil {
	writeError(w, http.StatusBadRequest, "invalid_json", "Invalid JSON body")
	return
}
if dec.More() {
	writeError(w, http.StatusBadRequest, "invalid_json", "Unexpected trailing data")
	return
}
```

## Forms

```go
r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
if err := r.ParseMultipartForm(1 << 20); err != nil {
	writeError(w, http.StatusBadRequest, "invalid_form", "Invalid form data")
	return
}
defer r.MultipartForm.RemoveAll()
name := r.FormValue("name")
```

For URL-encoded forms, use `r.ParseForm()`.

## Cookies

```go
theme := "light"
if cookie, err := r.Cookie("theme"); err == nil {
	theme = cookie.Value
}

http.SetCookie(w, &http.Cookie{
	Name:     "theme",
	Value:    "dark",
	Path:     "/",
	HttpOnly: true,
	Secure:   true,
	SameSite: http.SameSiteLaxMode,
})
```

Delete a cookie with the same name/path and a negative `MaxAge`.

## Headers

```go
accept := r.Header.Get("Accept-Language")
w.Header().Set("Content-Type", "text/plain; charset=utf-8")
w.Header().Add("Vary", "Accept-Language")
```

Set headers before the first body write.

## Redirects

```go
http.Redirect(w, r, "/login", http.StatusTemporaryRedirect)
```

## Streaming

```go
flusher, ok := w.(http.Flusher)
if !ok {
	writeError(w, http.StatusInternalServerError, "streaming_unavailable", "Streaming unavailable")
	return
}

w.Header().Set("Content-Type", "text/plain; charset=utf-8")
ticker := time.NewTicker(200 * time.Millisecond)
defer ticker.Stop()

for i := 0; i < 3; i++ {
	select {
	case <-r.Context().Done():
		return
	case <-ticker.C:
		fmt.Fprintf(w, "chunk %d\n", i+1)
		flusher.Flush()
	}
}
```

Platforms may buffer or time out streams.

## Cookies + auth

If you use cookie-based auth for writes:

- Validate the session/token in Go.
- Add CSRF protection.
- Set `HttpOnly`, `Secure`, and an appropriate `SameSite`.
- Remember that `http.SetCookie` output may differ in attribute order from `NextResponse.cookies.set`.

## HEAD and OPTIONS

Next handles these automatically:

- `HEAD` falls back to `GET` if no `HEAD` handler exists.
- `OPTIONS` returns `204` with an `Allow` header.
- Unmatched methods return `405`.

Test them explicitly; they are easy to forget in parity checks.

## Streaming / non-JSON content

Set the correct content type:

```go
w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
```

For webhooks, read the raw body before verifying a signature. JSON decoding can change the representation the provider signed.

## Testable handler shape

Keep the HTTP adapter thin and the logic testable:

```go
type HandlerFunc func(*Server, http.ResponseWriter, *http.Request)

func Handle(fn HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		srv, err := Default()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "store_unavailable", "Database unavailable")
			return
		}
		fn(srv, w, r)
	}
}
```

```go
// app/api/posts/[slug]/route.go
func GET(w http.ResponseWriter, r *http.Request) {
	api.Handle(api.GetPost)(w, r)
}
```

Tests call `srv.GetPost(rec, req)` directly with `httptest`.
