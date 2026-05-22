# 📝 API REST de Notas (Go)

Um servidor HTTP simples e eficiente para gerenciar notas, com operações CRUD completas e persistência em JSON.

## 🚀 Funcionalidades

- **C**reate: Criar novas notas (`POST /api/notes`)
- **R**ead: Listar todas as notas (`GET /api/notes`) ou uma específica (`GET /api/notes/{id}`)
- **U**pdate: Atualizar uma nota existente (`PUT /api/notes/{id}`)
- **D**elete: Deletar uma nota (`DELETE /api/notes/{id}`)
- Suporte a CORS para integração com frontends
- Persistência automática em `notes.json`

## 🛠️ Tecnologias

- Go 1.21+
- Biblioteca padrão (`net/http`, `encoding/json`, `io/ioutil`)

## 📦 Como executar

1. Clone o repositório
2. Navegue até o diretório do projeto:
   ```bash
   cd 3-notes-api-go
   ```
3. Execute o servidor:
   ```bash
   go run main.go
   ```
4. O servidor iniciará em `http://localhost:8080`

## 🧪 Exemplos de Uso (cURL)

**Criar uma nota:**
```bash
curl -X POST http://localhost:8080/api/notes \
  -H "Content-Type: application/json" \
  -d '{"title":"Estudar Go","content":"Aprender goroutines e channels"}'
```

**Listar notas:**
```bash
curl http://localhost:8080/api/notes
```

## 📄 Licença

Este projeto está sob a licença MIT.
