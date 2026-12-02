# Ciclobits PCP

Sistema de Planejamento e Controle da Produção (PCP) desenvolvido para uma indústria fictícia de bicicletas, como projeto acadêmico da disciplina de **Análise e Projeto de Sistemas** do curso de Ciência da Computação da UNISC.

## Sobre o projeto

A **Ciclobits** é uma empresa fictícia especializada na fabricação e montagem de bicicletas urbanas, mountain bikes e bicicletas infantis.

O sistema tem como objetivo auxiliar no planejamento, organização e acompanhamento da produção, centralizando informações sobre pedidos de clientes, produtos, matérias-primas, estoque, recursos produtivos e ordens de produção.

A aplicação permitirá acompanhar o andamento da fabricação, calcular a necessidade de materiais, verificar a disponibilidade de estoque e organizar a programação da produção, considerando os prazos de entrega e a capacidade produtiva.

## Integrantes
- Gabriel Oliveira Schwerz
- Leonardo André Müller
- Lucas Eduardo Garth
- Alan Werner
- Heloiza Dettenborn

## Tecnologias utilizadas

O projeto será desenvolvido utilizando as seguintes tecnologias:

- **Backend:** Go (Golang)
- **Frontend:** Vue com Javascript
- **Banco de dados:** SQLite
- **Comunicação:** API REST
- **Controle de versão:** Git e GitHub

## Pré-requisitos

Com Docker, basta ter o **Docker** (com Compose) instalado. Para executar sem Docker, será necessário ter instalado:

- **Go:** versão 1.27 ou superior
- **Node.js:** versão 20 ou superior
- **npm:** gerenciador de pacotes do Node.js
- **Git:** para clonar o repositório

O banco de dados SQLite será inicializado automaticamente pelo backend, não sendo necessária a instalação de um servidor de banco de dados.

## Estrutura do projeto

```text
ciclobits/
├── backend/
│   ├── cmd/
│   ├── internal/
│   └── data/
├── frontend/
├── compose.yaml
├── .env.example
└── README.md
```

- `backend/`: API REST, regras de negócio, persistência e inicialização do banco de dados.
- `frontend/`: interface web desenvolvida com Vue e JavaScript.

## Base de dados

A aplicação utilizará arquivos JSON para a carga inicial do banco de dados, contendo informações fictícias sobre:

- Produtos e suas estruturas de fabricação;
- Materiais e componentes;
- Estoque de materiais;
- Recursos produtivos;
- Pedidos de clientes;
- Ordens de produção.

Na primeira execução, o backend será responsável por criar as tabelas e importar os dados para o SQLite. As alterações realizadas posteriormente serão persistidas no banco de dados.

## Execução do projeto

### Com Docker (recomendado)

Requer apenas o [Docker](https://docs.docker.com/get-docker/) com o plugin Compose. Na raiz do repositório:

```bash
docker compose up --build
```

- Frontend: <http://localhost:5173>
- API: <http://localhost:8080/api/v1> (teste: `GET /api/v1/ping`)

Ao subir, o container do backend executa a migração (`internal/db/migrations`), que cria as tabelas e carrega o seed se o banco estiver vazio, e em seguida inicia a API (`cmd/api`). O frontend é servido por um nginx que encaminha `/api/v1` para o backend.

O banco SQLite fica no volume `dados`, então os dados persistem entre execuções. Comandos úteis:

```bash
docker compose up -d --build                                  # sobe em segundo plano
docker compose logs -f backend                                # acompanha os logs da API
docker compose exec backend ./migrate -reset                  # apaga os dados e recarrega o seed
docker compose down                                           # para os containers
docker compose down -v                                        # para e apaga o banco (volume)
```

#### Variáveis de ambiente

Não é preciso criar nenhum arquivo: todas as variáveis têm valor padrão no `compose.yaml`. Para alterá-las, copie o exemplo e edite:

```bash
cp .env.example .env
```

| Variável | Padrão | Descrição |
|---|---|---|
| `BACKEND_PORT` | `8080` | Porta da API no host |
| `FRONTEND_PORT` | `5173` | Porta do frontend no host |
| `DB_DSN` | `/app/dados/ciclobits.db` | Arquivo SQLite dentro do container |
| `TZ` | `America/Sao_Paulo` | Fuso horário usado para determinar a data atual |
| `DATA_REFERENCIA` | data atual do sistema | Opcional; use `AAAA-MM-DD` para fixar "hoje" nas regras de negócio |
| `GIN_MODE` | `release` | `debug` ou `release` |

### Sem Docker

Backend (na pasta `backend/`; o `.env` é opcional, sem ele valem os padrões de `backend/.env.example`):

```bash
cp .env.example .env
go run ./internal/db/migrations   # cria as tabelas e carrega o seed
go run ./cmd/api                  # sobe a API em :8080
```

Frontend (em outro terminal, na pasta `frontend/`):

```bash
npm ci
npm run dev                       # http://localhost:5173, encaminha /api/v1 para :8080
```

## Uso de Inteligência Artificial

O projeto conta com o apoio do ChatGPT (OpenAI) na elaboração da base inicial de dados fictícios, no planejamento da arquitetura e na documentação e Claude para a compreensão de estrutura de código e dependências em GO.

Os materiais gerados com auxílio de IA deverão ser revisados e validados pela equipe antes de sua utilização no projeto.

## Status do projeto

**Concluído.**

## Trello 
- https://trello.com/invite/b/6af1bed53858df826007e97a/ATTIde37a787985074b3266c8b15d9aefdc868851974/ciclobits

## Documento de demonstração
- https://docs.google.com/document/d/1_vNhWp3AMvA6eNpMcaIpMX6r8Sm0btYdH1a1SZtr2hE/edit?usp=sharing

Projeto acadêmico desenvolvido para a disciplina de Análise e Projeto de Sistemas — UNISC, 2026.
