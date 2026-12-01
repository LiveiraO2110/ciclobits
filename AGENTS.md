# AGENTS.md

Guia para agentes de IA (Claude Code, Codex, Copilot etc.) trabalhando neste repositório.

## Visão geral

**Ciclobits PCP** — sistema de Planejamento e Controle da Produção para uma fábrica fictícia de bicicletas. Projeto acadêmico (Análise e Projeto de Sistemas — UNISC, 2026). Backend com todas as rotas do contrato implementadas.

- **Backend:** Go + Gin + GORM, banco SQLite (driver puro-Go `github.com/glebarez/sqlite`, sem CGO).
- **Frontend:** Vue + JavaScript (pasta `frontend/` ainda vazia).
- **Contrato da API:** `docs/openapi.yaml` — **fonte da verdade** para rotas, schemas e regras de negócio.

Idioma: código de domínio, comentários, commits e documentação em **português**.

## Estrutura

```text
backend/
├── cmd/api/main.go              # entrypoint: carrega .env, abre DB, monta App, sobe Gin
├── internal/
│   ├── bootstrap/
│   │   ├── app.go               # struct App com todos os módulos (injeção de dependência manual)
│   │   └── modules/             # um arquivo por módulo; NewX(db) monta repos → use cases → controller
│   ├── routes/routes.go         # rotas sob /api/v1
│   ├── db/
│   │   ├── database.go          # NewDb() a partir de DB_DSN
│   │   └── migrations/up.go     # programa de migração (package main, ainda vazio)
│   └── app/
│       ├── controller/          # handlers HTTP (Gin), um <nome>_controller.go por módulo
│       ├── use_case/<modulo>/   # regras de negócio, um arquivo por caso de uso (package usecase)
│       ├── dto/                 # structs de resposta JSON (<nome>_response.go)
│       ├── entity/              # entidades de domínio
│       └── persistence/
│           ├── model/           # modelos GORM
│           ├── mapper/          # conversão model <-> entity e entity -> DTO
│           └── repository/      # acesso a dados, um <nome>_repository.go por model
└── data/seed/*.json             # carga inicial do banco
docs/openapi.yaml                # contrato da API
```

### Módulos

Cada módulo em `bootstrap/modules/` expõe apenas o campo `Controller` e está registrado no `App`:

| Módulo | Controller | Pasta de use cases | Rotas do contrato |
|---|---|---|---|
| `Produto` | `ProdutoController` | `produto` | `/produtos`, `/produtos/{codigo}`, `/produtos/{codigo}/simulacao` |
| `EstruturaProduto` | `EstruturaProdutoController` | `produto` | `/produtos/{codigo}/estrutura` |
| `Pedido` | `PedidoController` | `pedido` | `/pedidos`, `/pedidos/{numero}` |
| `Material` | `MaterialController` | `material` | `/materiais` |
| `Estoque` | `EstoqueController` | `estoque` | `/estoque`, `/estoque/{material}/entrada` |
| `Necessidade` | `NecessidadeController` | `necessidade` | `/necessidades/calcular` |
| `OrdensProducao` | `OrdemProducaoController` | `ordem_producao` | `/ordens-producao/**` (inclui apontamentos) |
| `LinhaProducao` | `LinhaProducaoController` | `linha_producao` | `/linhas-producao`, `/linhas-producao/{codigo}` |
| `Recurso` | `RecursoController` | `recurso` | `/recursos` |
| `Dashboard` | `DashboardController` | `dashboard` | `/dashboard` |
| `Administracao` | `AdministracaoController` | `administracao` | `/admin/restaurar-dados` |

### Estado atual da implementação

- Todas as operações do contrato estão implementadas de ponta a ponta (com testes unitários e de integração): `/produtos` (listar, obter, estrutura, simulação), `/materiais`, `/pedidos/**`, `/estoque/**`, `/dashboard`, `/necessidades/calcular`, `/linhas-producao/**`, `/ordens-producao/**` (inclui apontamentos) e `/admin/restaurar-dados`. Rotas registradas em `routes.go`.
- `RestaurarDados` recebe o `*gorm.DB` diretamente (sem repository), pois atua sobre todas as tabelas em uma transação.

### Peças compartilhadas

- `internal/app/erro`: erro de aplicação no formato do schema `Erro`. Use cases retornam `erro.RequisicaoInvalida` (400), `NaoEncontrado` (404), `Conflito` (409) ou `RegraDeNegocio` (422); o controller responde com `responderErro(c, err)` (`controller/resposta.go`). Qualquer outro erro vira 500.
- `internal/app/use_case/regras`: regras usadas por mais de um use case — data de referência, necessidade de material, saldo livre, status/transições de ordem, carga da linha e o `Cenario` (pedidos + ordens + estrutura + estoque) que calcula `atrasada`, `dias_de_folga`, `aviso_material` e as faltas por pedido (reserva do saldo livre por prazo de entrega). Reutilize-o em `/necessidades` e `/pedidos`.
- Data de referência: variável opcional `DATA_REFERENCIA` (AAAA-MM-DD) no `.env`; se ausente, usa a data atual no fuso local do sistema (Docker: `TZ`, padrão `America/Sao_Paulo`). Use `regras.DataReferencia()` nas regras de negócio.

A modelagem do banco ainda **não está definida**: não documente tabelas/colunas aqui nem no README até a equipe fechar o modelo.

### Fluxo de uma feature

`routes` → `controller` → `use_case` → `repository` → `model` (GORM). O `mapper` converte `model` ↔ `entity` (no use case) e `entity` → `dto` (no controller). Ao implementar uma operação:

1. Model em `persistence/model/<nome>_model.go`, entity em `entity/<nome>_entity.go`, DTO em `dto/<nome>_response.go`, mapper em `persistence/mapper/<nome>_mapper.go`.
2. Método de acesso a dados no repository (recebe/retorna `model`).
3. Método no use case em `use_case/<modulo>/<acao>.go` (ex.: `listar.go`, `criar.go`): aplica as regras e retorna `entity`. Todos os pacotes se chamam `usecase`; importe com alias, ex.: `usecase "ciclobits/internal/app/use_case/pedido"`.
4. Handler no controller do módulo: lê parâmetros, chama o use case e responde com o DTO ou o schema `Erro`.
5. Se surgir um novo use case/dependência, instanciar em `bootstrap/modules/<nome>.go` e passá-lo ao construtor do controller.
6. Registrar a rota em `routes/routes.go` (`app.<Modulo>.Controller.<Handler>`), seguindo exatamente o `openapi.yaml`.

## Comandos

Tudo via Docker, na raiz: `docker compose up --build` (backend roda migração + API; frontend em :5173). Variáveis em `.env.example` (opcionais, com padrões no `compose.yaml`).

Sem Docker, a partir de `backend/`:

```bash
cp .env.example .env        # opcional; sem .env, DB_DSN=ciclobits.db e PORT=8080
go run ./internal/db/migrations   # cria tabelas e carrega o seed (-reset recarrega)
go run ./cmd/api            # sobe a API em :8080 (GET /api/v1/ping)
go build ./...
go vet ./...
go test ./...
gofmt -w .
```

O `.env` é opcional (o `main.go` só registra um aviso). Arquivos `.env` e `*.db` são ignorados pelo git; os `.env.example` são versionados.

## Convenções da API (resumo do openapi.yaml)

- Base: `http://localhost:8080/api/v1`.
- Campos JSON em `snake_case`, sem acentos, iguais aos dos arquivos em `data/seed/`.
- Datas `AAAA-MM-DD`; quantidades nunca negativas; campos `readOnly` são calculados pelo backend.
- Erros no schema `Erro`: `400` malformado, `404` não encontrado, `409` conflito, `422` regra de negócio.
- "Hoje" = data de referência do sistema (`GET /dashboard` → `data_referencia`), **não** o relógio do servidor.

Regras de negócio centrais:

- Necessidade de material = qtd. a produzir × `quantidade` × (1 + `perda_percentual` / 100).
- Saldo livre = `quantidade_disponivel` − `quantidade_reservada`.
- Qtd. a produzir de um pedido = `quantidade` − Σ `quantidade_produzida` das ordens vinculadas.
- Reserva de estoque: atende primeiro o pedido com `data_entrega` mais próxima.
- Ciclo do pedido: nasce `aceito` (sem ordem) → `pendente` ao criar a 1ª ordem vinculada → `em_producao` no 1º apontamento de ordem vinculada; as transições automáticas só avançam. `GET /pedidos?atendivel=true|false` filtra por `materiais`.
- "Atrasada" não é status persistido: é calculado (`data_fim_prevista` < data de referência e ordem não concluída/cancelada).

## Pontos de atenção

- O banco é **SQLite**: não usar sintaxe específica de PostgreSQL (ex.: o operador regex `~` em `CHECK`).
- Pacote de UUID é `github.com/google/uuid`.
- Timestamps dos models seguem o padrão do GORM: `CreatedAt`, `UpdatedAt` e `DeletedAt gorm.DeletedAt` (soft delete).
- Ao alterar o contrato, atualize `docs/openapi.yaml` junto com o código.
- Dados de seed foram gerados com apoio de IA e devem ser revisados pela equipe.
