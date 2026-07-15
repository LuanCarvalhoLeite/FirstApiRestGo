# Product API

Uma API REST para gerenciar produtos, desenvolvida em **Go** com **Clean Architecture** e **Domain-Driven Design (DDD)**.

## 📋 Estrutura do Projeto

```
internal/
├── domain/                  # Camada de Domínio (Entidades, Repositórios)
│   ├── entity/
│   │   └── product.go      # Entidade Product
│   └── repository/
│       └── product_repository.go  # Interface do repositório
├── application/             # Camada de Aplicação (Services, DTOs)
│   ├── dto/
│   │   ├── product_request.go
│   │   └── product_response.go
│   └── service/
│       └── product_service.go
└── infra/                   # Camada de Infraestrutura (Handlers, Persistence)
    ├── handler/
    │   └── product_handler.go
    ├── persistence/
    │   └── product_repository_memory.go
    ├── presenter/
    │   └── response.go
    └── routes/
        └── routes.go
cmd/
└── main.go                  # Ponto de entrada da aplicação
```

## 🎯 Conceitos Aplicados

### Clean Architecture
- **Separação de Responsabilidades**: Cada camada tem uma responsabilidade clara
- **Inversão de Dependência**: As camadas superiores dependem de abstrações, não de implementações
- **Testabilidade**: O código é facilmente testável graças à separação de camadas

### Domain-Driven Design (DDD)
- **Entity**: `Product` encapsula a lógica de domínio
- **Value Objects**: DTOs representam valores trocados entre camadas
- **Repository Pattern**: Interface abstrata para persistência
- **Services**: Encapsulam a lógica de negócio

## 🚀 Como Usar

### Pré-requisitos
- Go 1.16 ou superior
- Gin Framework
- Swagger/Swag

### Instalação

1. Clone ou navegue até o diretório do projeto:
```bash
cd "Estudo de GoLang\FirstApiRestGo"
```

2. Baixe as dependências:
```bash
go mod download
```

3. Execute a aplicação:
```bash
go run cmd/main.go
```

A API estará disponível em `http://localhost:8080`

### Endpoints

#### Health Check
```
GET /health
```

#### Swagger Documentation
```
GET /swagger/index.html
```

#### Produtos
```
POST   /api/v1/products              # Criar produto
GET    /api/v1/products              # Listar todos os produtos
GET    /api/v1/products/{id}         # Obter produto por ID
PUT    /api/v1/products/{id}         # Atualizar produto
DELETE /api/v1/products/{id}         # Deletar produto
```

## 📝 Exemplos de Requisições

### Criar Produto
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Notebook Dell",
    "price": 2500.50,
    "inStock": true
  }'
```

### Listar Todos os Produtos
```bash
curl http://localhost:8080/api/v1/products
```

### Obter Produto por ID
```bash
curl http://localhost:8080/api/v1/products/550e8400-e29b-41d4-a716-446655440000
```

### Atualizar Produto
```bash
curl -X PUT http://localhost:8080/api/v1/products/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Notebook Dell XPS",
    "price": 3000.00,
    "inStock": false
  }'
```

### Deletar Produto
```bash
curl -X DELETE http://localhost:8080/api/v1/products/550e8400-e29b-41d4-a716-446655440000
```

## 📚 Padrões Utilizados

### Repository Pattern
O repositório abstrai a persistência de dados. A implementação em memória (`InMemoryProductRepository`) pode ser facilmente substituída por uma implementação com banco de dados sem alterar a lógica de negócio.

### Dependency Injection
As dependências são injetadas no construtor, facilitando testes e substituição de implementações.

### DTOs (Data Transfer Objects)
Separam a representação dos dados que trafegam pela rede da representação interna do domínio.

### Presenters/Response Formatters
Padronizam as respostas HTTP com estrutura consistente de sucesso/erro.

## 🔄 Fluxo de uma Requisição

```
HTTP Request
    ↓
Route → Handler
    ↓
Service (Lógica de Negócio)
    ↓
Repository (Persistência)
    ↓
Response Formatter
    ↓
HTTP Response
```

## 🛠 Próximos Passos

Sugestões para evoluir o projeto:

1. **Banco de Dados**: Implementar `repository.ProductRepository` com PostgreSQL/MySQL
2. **Validação**: Adicionar validações de negócio mais robustas
3. **Middleware**: Adicionar autenticação, logging, recuperação de erros
4. **Testes**: Implementar testes unitários e de integração
5. **Docker**: Containerizar a aplicação
6. **CI/CD**: Configurar pipelines de integração contínua

## 📖 Referências

- [Gin Framework](https://github.com/gin-gonic/gin)
- [Swaggo (Swagger)](https://github.com/swaggo/swag)
- [Clean Architecture - Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Domain-Driven Design - Eric Evans](https://www.domainlanguage.com/ddd/)

---

**Desenvolvido para aprender Go e boas práticas de arquitetura em APIs REST**
