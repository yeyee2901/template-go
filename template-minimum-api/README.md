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
