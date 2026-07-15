# Arquitetura do Projeto - Clean Architecture & DDD

Este documento explica como o projeto foi estruturado seguindo **Clean Architecture** e **Domain-Driven Design (DDD)**.

## 📐 Visão Geral

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Request                          │
└──────────────────────┬──────────────────────────────────┘
                       │
        ┌──────────────▼──────────────┐
        │      INFRA LAYER            │
        │  - Handlers (Controllers)   │
        │  - Routes                   │
        │  - Presenters               │
        │  - Persistence              │
        └──────────────┬──────────────┘
                       │
        ┌──────────────▼──────────────┐
        │   APPLICATION LAYER         │
        │  - Services (Use Cases)     │
        │  - DTOs                     │
        └──────────────┬──────────────┘
                       │
        ┌──────────────▼──────────────┐
        │     DOMAIN LAYER            │
        │  - Entities                 │
        │  - Repository Interfaces    │
        └──────────────┬──────────────┘
                       │
┌──────────────────────▼──────────────────────┐
│         PERSISTENCE (Any DB)                 │
│  - In-Memory (Atual)                         │
│  - PostgreSQL                                │
│  - MongoDB                                   │
│  - etc.                                      │
└───────────────────────────────────────────────┘
```

## 🏗 Camadas

### 1. Domain Layer (`internal/domain/`)

A **camada mais interna** e **mais importante**. Contém a lógica de negócio pura, independente de framework, banco de dados ou qualquer detalhe de implementação.

#### Responsabilidades:
- Definir entidades de domínio
- Definir contratos (interfaces) para persistência
- Encapsular as regras de negócio

#### Arquivos:
```
domain/
├── entity/
│   └── product.go          # Entidade Product
└── repository/
    └── product_repository.go  # Interface do repositório
```

#### Exemplo - Entity (Product):
```go
type Product struct {
    ID        string    // UUID único
    Name      string    // Nome do produto
    Price     float64   // Preço
    CreatedAt time.Time // Data de criação
    UpdatedAt time.Time // Data de atualização
    InStock   bool      // Está em estoque?
}
```

**Características:**
- Não depende de nenhuma framework
- Encapsula regras de negócio (ex: preço > 0)
- Usa padrão de Factory (`NewProduct`)

#### Exemplo - Repository Interface:
```go
type ProductRepository interface {
    Create(product *Product) error
    GetByID(id string) (*Product, error)
    GetAll() ([]*Product, error)
    Update(product *Product) error
    Delete(id string) error
}
```

**Características:**
- Define o contrato para persistência
- Independente de implementação (BD relacional, NoSQL, cache, etc.)
- Permite fácil substituição de implementação

---

### 2. Application Layer (`internal/application/`)

A **camada intermediária**. Encapsula a lógica de **use cases** e **orquestra** as entidades do domínio.

#### Responsabilidades:
- Implementar use cases (casos de uso do negócio)
- Converter dados entre camadas (DTOs)
- Validação de negócio
- Orquestração de operações

#### Arquivos:
```
application/
├── dto/
│   ├── product_request.go   # DTOs de entrada
│   └── product_response.go  # DTOs de saída
└── service/
    └── product_service.go   # Lógica de negócio
```

#### Exemplo - DTOs:
```go
// Input
type CreateProductRequest struct {
    Name    string  `binding:"required"`
    Price   float64 `binding:"required,gt=0"`
    InStock bool
}

// Output
type ProductResponse struct {
    ID        string
    Name      string
    Price     float64
    CreatedAt time.Time
    UpdatedAt time.Time
    InStock   bool
}
```

**Características:**
- Separam a representação de dados entre camadas
- Facilitam manutenção (mudança no BD ≠ mudança na API)
- Validações de entrada/saída

#### Exemplo - Service:
```go
type ProductService struct {
    repo repository.ProductRepository
}

func (ps *ProductService) CreateProduct(req *dto.CreateProductRequest) (*dto.ProductResponse, error) {
    // Validação
    if req.Price <= 0 {
        return nil, ErrInvalidPrice
    }

    // Criar entidade de domínio
    product := entity.NewProduct(
        uuid.New().String(),
        req.Name,
        req.Price,
        req.InStock,
    )

    // Persistir
    if err := ps.repo.Create(product); err != nil {
        return nil, err
    }

    // Converter para DTO de resposta
    return dto.NewProductResponse(product), nil
}
```

**Características:**
- Orquestra o fluxo do use case
- Valida regras de negócio
- Converte entre domínio e DTOs
- Nunca retorna entidades de domínio diretamente

---

### 3. Infrastructure Layer (`internal/infra/`)

A **camada mais externa**. Implementa detalhes técnicos: HTTP handlers, persistência, formatação de respostas.

#### Responsabilidades:
- Mapear requisições HTTP para DTOs
- Chamar serviços de aplicação
- Implementar repositórios concretos
- Formatar respostas HTTP

#### Arquivos:
```
infra/
├── handler/
│   └── product_handler.go              # Controllers HTTP
├── persistence/
│   └── product_repository_memory.go    # Implementação do repositório
├── presenter/
│   └── response.go                     # Formatadores de resposta
└── routes/
    └── routes.go                       # Configuração de rotas
```

#### Exemplo - Handler:
```go
type ProductHandler struct {
    service *service.ProductService
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
    // 1. Converter request HTTP em DTO
    var req dto.CreateProductRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        presenter.SendError(c, http.StatusBadRequest, "Dados inválidos", err.Error())
        return
    }

    // 2. Chamar serviço
    result, err := h.service.CreateProduct(&req)
    if err != nil {
        presenter.SendError(c, http.StatusInternalServerError, "Erro", err.Error())
        return
    }

    // 3. Retornar resposta formatada
    presenter.SendSuccess(c, http.StatusCreated, "Produto criado", result)
}
```

**Características:**
- Thin Controllers (lógica mínima)
- Conversão de HTTP ↔ DTOs
- Tratamento de erros
- Formatação de respostas

#### Exemplo - Repository Implementation:
```go
type InMemoryProductRepository struct {
    products map[string]*entity.Product
    mu       sync.RWMutex
}

func (r *InMemoryProductRepository) Create(product *entity.Product) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    
    if _, exists := r.products[product.ID]; exists {
        return ErrProductAlreadyExists
    }
    
    r.products[product.ID] = product
    return nil
}
```

**Características:**
- Implementação concreta do contrato
- Fácil de substituir (ex: trocar por PostgreSQL)
- Gerenciamento de concorrência (mutex)

---

## 🔄 Fluxo de Requisição

### Exemplo: Criar um Produto

```
1. HTTP Request (POST /api/v1/products)
   ├─ Body: { "name": "Notebook", "price": 2500, "inStock": true }
   └─ Header: Content-Type: application/json

2. Routing (routes.go)
   └─ Direciona para ProductHandler.CreateProduct

3. Handler (product_handler.go)
   ├─ Extrai JSON do request
   ├─ Valida formato (Gin binding)
   └─ Chama service.CreateProduct(req)

4. Service (product_service.go)
   ├─ Valida regras de negócio (price > 0)
   ├─ Cria entidade Product (domain layer)
   ├─ Chama repository.Create(product)
   └─ Retorna ProductResponse (DTO)

5. Repository (product_repository_memory.go)
   ├─ Valida se produto já existe
   ├─ Armazena em memória
   └─ Retorna sucesso/erro

6. Response (presenter.go)
   ├─ Formata resposta padronizada
   ├─ Status: 201 Created
   └─ Body: { "success": true, "data": {...} }

7. HTTP Response
   └─ Retorna para o cliente
```

---

## 🎯 Benefícios da Arquitetura

### 1. Separação de Responsabilidades
- Cada camada tem um propósito claro
- Mudanças em uma camada não afetam as outras

### 2. Testabilidade
```go
// Fácil de testar: mock do repositório
mockRepo := &MockProductRepository{}
service := service.NewProductService(mockRepo)
// ... testes sem precisar de BD real
```

### 3. Reusabilidade
- Services podem ser usados por múltiplos handlers (HTTP, CLI, gRPC)
- Repository pode ser substituído sem alterar services

### 4. Flexibilidade
- Trocar BD: apenas reimplementar `ProductRepository`
- Trocar framework web: apenas refazer handlers
- Adicionar cache: wrapper no repository

### 5. Documentação Clara
- Estrutura reflete a intenção do código
- Fácil para novatos entenderem

---

## 📚 Princípios Aplicados

### SOLID

- **S (Single Responsibility)**: Cada arquivo tem uma responsabilidade
- **O (Open/Closed)**: Fácil estender (novo handler) sem modificar o existente
- **L (Liskov Substitution)**: Qualquer `ProductRepository` pode substituir outro
- **I (Interface Segregation)**: Interfaces pequenas e específicas
- **D (Dependency Inversion)**: Dependências são abstrações (interfaces), não implementações

### DDD (Domain-Driven Design)

- **Ubiquitous Language**: Nomes refletem domínio (Product, Repository, Service)
- **Entities**: Product encapsula estado e comportamento
- **Value Objects**: DTOs representam valores (imutáveis)
- **Aggregates**: Product é um agregado (raiz) com seus dados
- **Repositories**: Abstração de persistência

---

## 🚀 Próximas Evoluções

### 1. Adicionar Banco de Dados
```go
type PostgreSQLProductRepository struct {
    db *sql.DB
}

func (r *PostgreSQLProductRepository) Create(product *entity.Product) error {
    // ... SQL insert
}
```

### 2. Adicionar Validações
```go
type ProductValidator struct{}

func (v *ProductValidator) Validate(product *entity.Product) error {
    if product.Price < 0 {
        return ErrInvalidPrice
    }
    if len(product.Name) == 0 {
        return ErrEmptyName
    }
    // ...
}
```

### 3. Adicionar Domain Events
```go
type DomainEvent interface{}

type ProductCreatedEvent struct {
    ProductID string
    CreatedAt time.Time
}

type Product struct {
    // ...
    Events []DomainEvent
}
```

### 4. Adicionar Especificações
```go
type Specification interface {
    IsSatisfiedBy(product *entity.Product) bool
}

type InStockSpecification struct{}

products, _ := repo.FindBySpecification(InStockSpecification{})
```

---

## 📖 Referências

- [Clean Architecture - Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Domain-Driven Design - Eric Evans](https://www.domainlanguage.com/ddd/)
- [The Twelve-Factor App](https://12factor.net/)
- [Go Best Practices](https://golang.org/doc/effective_go)

---

**Conclusão:** Esta arquitetura permite que o código cresça de forma sustentável, mantendo-se limpo, testável e fácil de entender.
