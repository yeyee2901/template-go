# Minimum Template API

Directory structure:

```
.
├── go.mod
├── go.sum
├── main.go            # API entrypoint
├── Makefile           # optional, for convenience
├── README.md          # Must explain how to build your project & what the
│                        project does
├── config             # config definition
│   ├── config.go
│   └── config.yaml
├── handler
│   ├── handler.go     # contains http handlers
│   ├── models.go      # contains request & response models
│   └── validator.go   # contains validation rules for incoming req
├── middleware         # middlewares
│   └── middleware.go
├── swagger-markdown   # swagger description documentations
│   └── api.md
├── docs               # generated: swagger generated
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
└── log                # generated: log goes here
    └── server.log
```

## How To Run

- `make run` : to run the server locally
- `make swag`: to generate swagger documentations
- `make build` / `make`: builds the API for the target machine specified in `Makefile`

## Coding Patterns

### About HTTP Handlers

There are 2 ways people usually code a HTTP handler.

#### 1. Gigantic `App`

The first one is by using single master object, usually called `App`. This `App` object contains database connections, configuration object, and many more.

```go
type App struct {
  DBNumberOne *sqlx.DB
  DBNumberTwo *sqlx.DB
  Config *config.Config

  ServiceOne service.ServiceOne

  // ....
}
```

**PROS**: the obvious benefit of using this kind of approach is your codebase looks cleaner, because whenever you implement a new handler, you do it like this:

```go
func (a *App) HandleCreateUser(c *gin.Context) {
  // ...
}
```

**CONS**: All handlers gets all dependencies, whether they use it or not. For example, `HandleCreateUser` may only need to access a `DBNumberOne` & `Config`. The rest of the injected dependencies? You don't need them, but you can still access them regardless, this can create access violation across multiple business domains. Though, this is irrelevant if your codebase is properly "reviewed" by your code reviewer, preventing "unnecessary" access to a dependencies & ensuring isolations.

#### 2. Handler Closure

The second approach (which is used by this template), utilizes a function closure (yes, Golang understands function closure, much like in Javascript), and you get the proper parameter values when the closure / function callback is called.

```go
func HandleCreateUser(userService service.UserService, otherDependencies any) gin.HandlerFunc {
  return func(ctx *gin.Context) {
    // you can access it here
    userService.CreateUser()

    // and all the function parameter values when the function closure (handler)
    // is called by Gin
    otherDependencies
  }
}
```

**PROS**: You get proper isolation. Each handler only takes what it needs. This prevents handlers from accessing services that aren't meant to be accessed.

```go
engine := gin.New()
userService := service.UserService{}
otherDependencies := service.Other{}

// specifically state which dependencies this handler going to use
engine.POST(HandleCreateUser(userService, otherDependencies))
```

**CONS**: More verbose & more code writing since you specifically listed which dependencies a handler needs.
