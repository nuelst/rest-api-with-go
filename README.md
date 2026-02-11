# Go REST API - Arquitetura DDD

API REST desenvolvida em Go usando Domain-Driven Design (DDD) e padrões arquiteturais modulares.

## 📁 Estrutura do Projeto

O projeto segue uma arquitetura modular baseada em DDD, inspirada em projetos enterprise:

```
go-rest-api/
├── cmd/
│   └── main.go                    # Ponto de entrada da aplicação
├── internal/
│   ├── core/                      # Módulo core com funcionalidades compartilhadas
│   │   ├── domain/
│   │   │   ├── entities/          # BaseEntity pattern
│   │   │   ├── errors/            # Domain errors
│   │   │   └── value-objects/     # Value objects (ID, etc)
│   │   └── app/
│   │       └── uow.go             # Unit of Work pattern
│   └── product/                   # Módulo de produtos
│       ├── domain/                # Camada de domínio
│       │   ├── entities/          # Entidades de domínio
│       │   ├── errors/              # Erros específicos do domínio
│       │   └── repositories/       # Interfaces de repositório
│       ├── app/                    # Camada de aplicação
│       │   ├── ports/
│       │   │   └── inbound/        # Interfaces de use cases
│       │   ├── use-cases/          # Casos de uso
│       │   └── uow.go              # Unit of Work do módulo
│       └── infra/                  # Camada de infraestrutura
│           ├── db/
│           │   └── postgres/       # Implementação PostgreSQL
│           ├── database/           # Unit of Work implementation
│           ├── http/               # Controllers HTTP
│           └── factories/          # Factories para criação de dependências
├── db/
│   └── conn.go                    # Conexão com banco de dados
├── migrations/
│   └── 001_create_products_table.sql
├── compose.yml
└── go.mod
```

## 🏗️ Arquitetura

### Princípios

1. **Domain-Driven Design (DDD)**: Separação clara entre domínio, aplicação e infraestrutura
2. **Modularidade**: Cada módulo é independente e isolado
3. **Dependency Inversion**: Dependências apontam para dentro (domínio não depende de infraestrutura)
4. **Unit of Work**: Transações gerenciadas através do padrão UoW
5. **Factory Pattern**: Criação de dependências centralizada

### Camadas

#### Domain Layer
- **Entities**: Entidades de domínio com lógica de negócio
- **Errors**: Erros específicos do domínio
- **Repositories**: Interfaces (contratos) para acesso a dados

#### Application Layer
- **Use Cases**: Lógica de aplicação e orquestração
- **Ports**: Interfaces de entrada (inbound) e saída (outbound)
- **Unit of Work**: Gerenciamento de transações

#### Infrastructure Layer
- **Database**: Implementações de repositórios
- **HTTP**: Controllers e rotas
- **Factories**: Criação e injeção de dependências

## 🚀 Instalação

1. Clone o repositório:
```bash
git clone <url-do-repositorio>
cd go-rest-api
```

2. Instale as dependências:
```bash
go mod download
```

3. Configure as variáveis de ambiente:
Crie um arquivo `.env` na raiz do projeto:
```
DB_HOST=localhost
DB_USER=postgres
DB_PASS=1234
DB_NAME=postgres
DB_PORT=5432
```

4. Inicie o banco de dados:
```bash
docker-compose up -d
```

5. Execute a migração:
```bash
psql -h localhost -U postgres -d postgres -f migrations/001_create_products_table.sql
```

## 🏃 Executando

```bash
go run cmd/main.go
```

A API estará disponível em `http://localhost:3333`

## 📡 Endpoints

### Health Check
- `GET /` - Verifica se o servidor está rodando
- `GET /ping` - Endpoint de ping

### Products

- `GET /products` - Lista todos os produtos
- `GET /products/:id` - Busca um produto por ID
- `POST /products` - Cria um novo produto
- `PUT /products/:id` - Atualiza um produto
- `PATCH /products/:id` - Atualiza um produto (parcial)
- `DELETE /products/:id` - Deleta um produto

### Exemplos

#### Criar produto
```bash
POST http://localhost:3333/products
Content-Type: application/json

{
  "name": "Produto Exemplo",
  "price": 99.99
}
```

#### Listar produtos
```bash
GET http://localhost:3333/products
```

## 🎯 Padrões Implementados

### BaseEntity Pattern
Todas as entidades estendem `BaseEntity` que fornece:
- ID único (UUID)
- Timestamps (created_at, updated_at)
- Método `ToSnapshot()` para serialização

### Domain Errors
Erros específicos do domínio com:
- Status HTTP apropriado
- Código de erro
- Mensagem descritiva

### Unit of Work
Gerenciamento de transações com:
- Suporte a múltiplos repositórios
- Coleta de eventos de domínio
- Commit automático

### Factory Pattern
Criação centralizada de dependências:
- Controllers
- Use cases
- Repositórios

## 📦 Dependências Principais

- **Gin**: Framework web para Go
- **PostgreSQL Driver**: Driver para PostgreSQL (lib/pq)
- **Godotenv**: Carregamento de variáveis de ambiente
- **UUID**: Geração de IDs únicos

## 🔄 Adicionando Novos Módulos

Para adicionar um novo módulo seguindo a arquitetura:

1. Crie a estrutura de pastas em `internal/{module}/`
2. Defina as entidades em `domain/entities/`
3. Crie os erros em `domain/errors/`
4. Defina as interfaces de repositório em `domain/repositories/`
5. Implemente os use cases em `app/use-cases/`
6. Crie a implementação do repositório em `infra/db/postgres/`
7. Crie o controller em `infra/http/`
8. Crie a factory em `infra/factories/`
9. Registre as rotas no `cmd/main.go`

## 📝 Licença

Este projeto é de código aberto.

