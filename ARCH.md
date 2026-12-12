# Arquitetura — movie-rentals-go-api

Layout alinhado ao piloto [books-go-api/ARCH.md](../books-go-api/ARCH.md) e ao guia [go-test-example/ARCH.md](../go-test-example/ARCH.md).

| Camada | Pacote | Responsabilidade |
|--------|--------|------------------|
| Domain | `internal/domain` | Entidades e regras puras (multas por atraso, sem HTTP/SQL/config) |
| Ports | `internal/ports` | Interfaces consumidas pelos casos de uso |
| Application | `internal/application` | Casos de uso e DTOs |
| Infrastructure | `internal/infrastructure/...` | SQLite, HTTP, JWT, ViaCEP, config (`FINE_PER_DAY_CENTS`) |
| Composição | `internal/app/wire.go`, `cmd/api/main.go` | Montagem de dependências |

Fluxo de dependência: handlers → application → ports + domain; adapters de infraestrutura implementam `ports`. A taxa de multa é lida em `wire` a partir de `config` e injetada em `RentalsService`.