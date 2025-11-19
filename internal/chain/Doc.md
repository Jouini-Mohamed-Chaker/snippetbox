# Chain - Internal Middleware Chaining Package

Internal package for composing HTTP middleware handlers in a clean, readable way.

## Overview

Simplifies middleware composition from nested functions:

```go
handler := middleware1(middleware2(middleware3(finalHandler)))
```

To a cleaner chain:

```go
handler := chain.New(middleware1, middleware2, middleware3).Then(finalHandler)
```

## Usage

### Basic Chain

```go
func routes(app *application) http.Handler {
    mux := http.NewServeMux()
    
    mux.HandleFunc("/", app.home)
    mux.HandleFunc("/snippet/view", app.snippetView)
    
    standardMiddleware := chain.New(app.recoverPanic, app.logRequest, secureHeaders)
    
    return standardMiddleware.Then(mux)
}
```

### Reusable Chains

```go
stdChain := chain.New(recoverPanic, logRequest, secureHeaders)

apiChain := stdChain.Append(corsMiddleware, rateLimiter)
adminChain := stdChain.Append(authMiddleware, requireAdmin)

mux.Handle("/api/", apiChain.Then(apiHandler))
mux.Handle("/admin/", adminChain.Then(adminHandler))
mux.Handle("/", stdChain.Then(publicHandler))
```

### Using ThenFunc

```go
myHandler := func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Response"))
}

handler := chain.New(middleware1, middleware2).ThenFunc(myHandler)
```

## API

### Constructor Type

```go
type Constructor func(http.Handler) http.Handler
```

### New

```go
func New(constructors ...Constructor) Chain
```

Creates a new middleware chain.

### Then

```go
func (c Chain) Then(h http.Handler) http.Handler
```

Applies middleware chain to a handler. Middleware executes in the order provided. If `h` is nil, uses `http.DefaultServeMux`.

```go
// Request flow: m1 → m2 → m3 → handler
handler := chain.New(m1, m2, m3).Then(handler)
```

### ThenFunc

```go
func (c Chain) ThenFunc(fn http.HandlerFunc) http.Handler
```

Same as `Then()` but accepts `http.HandlerFunc`.

### Append

```go
func (c Chain) Append(constructors ...Constructor) Chain
```

Returns new chain with additional middleware appended. Original chain unchanged.

```go
baseChain := chain.New(m1, m2)
extendedChain := baseChain.Append(m3, m4)
```

### Extend

```go
func (c Chain) Extend(other Chain) Chain
```

Returns new chain combining two chains. Original chains unchanged.

```go
chain1 := chain.New(m1, m2)
chain2 := chain.New(m3, m4)
combined := chain1.Extend(chain2)  // m1 → m2 → m3 → m4
```

## Request Flow

Request flows through middleware in order, response flows back in reverse:

```
Request → m1 → m2 → m3 → handler → m3 → m2 → m1 → Response
```

Each middleware can:
- Process request before calling `next.ServeHTTP()`
- Process response after calling `next.ServeHTTP()`
- Short-circuit by not calling `next.ServeHTTP()`

## Patterns

### Route Groups

```go
publicChain := chain.New(logRequest, secureHeaders)
apiChain := publicChain.Append(corsMiddleware, rateLimiter)
adminChain := publicChain.Append(requireAuth, requireAdmin)

mux.Handle("/", publicChain.Then(homeHandler))
mux.Handle("/api/", apiChain.Then(apiHandler))
mux.Handle("/admin/", adminChain.Then(adminHandler))
```

### Conditional Middleware

```go
middleware := chain.New(app.logRequest)

if app.config.useAuth {
    middleware = middleware.Append(app.requireAuth)
}

return middleware.Then(app.handler)
```

## Notes

- Middleware order matters
- Chains are immutable - `Append()` and `Extend()` return new chains
- Create base chains for common middleware combinations