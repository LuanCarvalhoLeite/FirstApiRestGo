# Exemplos de Requisições - Product API

## Pré-requisito
A API deve estar rodando em `http://localhost:8080`

## Health Check

```bash
curl -X GET http://localhost:8080/health
```

**Resposta esperada:**
```json
{
  "status": "OK"
}
```

---

## 1. Criar um Produto

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Notebook Dell XPS 13",
    "price": 3500.00,
    "inStock": true
  }'
```

**Resposta esperada (201 Created):**
```json
{
  "success": true,
  "message": "Produto criado com sucesso",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Notebook Dell XPS 13",
    "price": 3500,
    "createdAt": "2026-07-15T20:00:00Z",
    "updatedAt": "2026-07-15T20:00:00Z",
    "inStock": true
  }
}
```

---

## 2. Criar Mais Produtos

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Mouse Logitech MX Master 3S",
    "price": 449.99,
    "inStock": true
  }'

curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Teclado Mecânico Corsair K95",
    "price": 1299.99,
    "inStock": false
  }'

curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Monitor LG UltraWide",
    "price": 2199.90,
    "inStock": true
  }'
```

---

## 3. Listar Todos os Produtos

```bash
curl -X GET http://localhost:8080/api/v1/products
```

**Resposta esperada (200 OK):**
```json
{
  "success": true,
  "message": "Produtos listados com sucesso",
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Notebook Dell XPS 13",
      "price": 3500,
      "createdAt": "2026-07-15T20:00:00Z",
      "updatedAt": "2026-07-15T20:00:00Z",
      "inStock": true
    },
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "name": "Mouse Logitech MX Master 3S",
      "price": 449.99,
      "createdAt": "2026-07-15T20:01:00Z",
      "updatedAt": "2026-07-15T20:01:00Z",
      "inStock": true
    }
  ]
}
```

---

## 4. Obter um Produto Específico

```bash
curl -X GET http://localhost:8080/api/v1/products/550e8400-e29b-41d4-a716-446655440000
```

**Resposta esperada (200 OK):**
```json
{
  "success": true,
  "message": "Produto encontrado",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Notebook Dell XPS 13",
    "price": 3500,
    "createdAt": "2026-07-15T20:00:00Z",
    "updatedAt": "2026-07-15T20:00:00Z",
    "inStock": true
  }
}
```

---

## 5. Atualizar um Produto

```bash
curl -X PUT http://localhost:8080/api/v1/products/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Notebook Dell XPS 15 Atualizado",
    "price": 4500.00,
    "inStock": false
  }'
```

**Resposta esperada (200 OK):**
```json
{
  "success": true,
  "message": "Produto atualizado com sucesso",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Notebook Dell XPS 15 Atualizado",
    "price": 4500,
    "createdAt": "2026-07-15T20:00:00Z",
    "updatedAt": "2026-07-15T20:05:00Z",
    "inStock": false
  }
}
```

---

## 6. Deletar um Produto

```bash
curl -X DELETE http://localhost:8080/api/v1/products/550e8400-e29b-41d4-a716-446655440000
```

**Resposta esperada (204 No Content):**
```
(vazio - apenas status 204)
```

---

## 7. Tentar Obter um Produto Deletado

```bash
curl -X GET http://localhost:8080/api/v1/products/550e8400-e29b-41d4-a716-446655440000
```

**Resposta esperada (404 Not Found):**
```json
{
  "success": false,
  "message": "Produto não encontrado",
  "error": ""
}
```

---

## 8. Erro de Validação - Preço Inválido

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Produto Inválido",
    "price": 0,
    "inStock": true
  }'
```

**Resposta esperada (400 Bad Request):**
```json
{
  "success": false,
  "message": "Preço deve ser maior que zero",
  "error": "price deve ser maior que zero"
}
```

---

## 9. Erro de Validação - JSON Inválido

```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Produto Inválido"
  }'
```

**Resposta esperada (400 Bad Request):**
```json
{
  "success": false,
  "message": "Dados inválidos",
  "error": "Key: 'CreateProductRequest.Price' Error:Field validation for 'Price' failed on the 'required' tag"
}
```

---

## 10. Acessar Swagger UI

Abra seu navegador e acesse:
```
http://localhost:8080/swagger/index.html
```

Lá você pode visualizar e testar todos os endpoints interativamente!
