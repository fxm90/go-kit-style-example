# go-kit-style-example

![go-kit-style-example](./assets/header-image.png)

A minimal Go service laid out in the [Go kit](https://gokit.io) style, using only the standard library.

| Layer     | Package              | Responsibility                                    | Middleware shape                  |
| --------- | -------------------- | ------------------------------------------------- | --------------------------------- |
| Transport | `greeting/transport` | HTTP routing, decoding, status codes              | `func(http.Handler) http.Handler` |
| Endpoint  | `greeting/endpoint`  | Adapts one service method to a generic `Endpoint` | `func(Endpoint) Endpoint`         |
| Service   | `greeting/service`   | Business logic, no HTTP or JSON                   | Decorator implementing `Service`  |

Each layer converts the request before passing it on:

```mermaid
sequenceDiagram
    participant C as Client
    participant T as Transport
    participant E as Endpoint
    participant S as Service

    C->>T: POST /greetings {"name":"Felix"}
    T->>E: GreetRequest{Name: "Felix"}
    E->>S: Greet(ctx, "Felix")
    S-->>E: "Hello, Felix!"
    E-->>T: GreetResponse{Greeting: "Hello, Felix!"}
    T-->>C: 200 {"greeting":"Hello, Felix!"}
```

Each layer has a logging middleware, so a valid request logs one line per layer.

## Run

```sh
go run ./cmd/greeter
curl -i -X POST localhost:8080/greetings -d '{"name":"Felix"}'
curl -i -X POST localhost:8080/greetings -d '{"name":""}'
```

## Test

```sh
go test ./...
```
