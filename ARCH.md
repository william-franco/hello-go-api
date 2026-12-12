# Arquitetura — hello-go-api

Layout alinhado ao guia [go-test-example/ARCH.md](../go-test-example/ARCH.md) e ao [books-go-api](../books-go-api) (versão mínima: apenas health e hello).

| Camada | Pacote | Responsabilidade |
|--------|--------|------------------|
| Domain | `internal/domain` | Regra de saudação (`Greet`) sem HTTP |
| Application | `internal/application` | Caso de uso hello e DTOs |
| Infrastructure | `internal/infrastructure/...` | HTTP (handlers, router, middleware), config |
| Composição | `internal/app/wire.go`, `cmd/api/main.go` | Montagem de dependências |

Não há `internal/ports`: hello não depende de repositórios nem serviços externos.

Fluxo de dependência: handlers → application → domain; `cmd/api/main.go` chama `app.BuildRouter()`.