# Mini Kanban - Desafio Fullstack

Aplicação Fullstack de gerenciamento de tarefas em formato Kanban.

O projeto permite criar, listar, editar, mover e excluir tarefas através de uma interface React integrada a uma API REST desenvolvida em Go.

## Tecnologias

### Backend

- Go
- net/http
- API REST
- Armazenamento em memória

### Frontend

- React
- Vite
- JavaScript
- CSS

## Funcionalidades

- Listagem de tarefas
- Criação de tarefas
- Edição de título e descrição
- Exclusão de tarefas com confirmação
- Movimentação entre as colunas A Fazer, Em Progresso e Concluídas
- Validação de título obrigatório
- Validação de status
- Feedback de carregamento e erro
- Integração frontend/backend via API REST
- CORS configurado para o frontend

## Status das tarefas

A API trabalha com:

- `todo`
- `in_progress`
- `done`

## Estrutura

    desafio-fullstack-veritas/
    ├── backend/
    │   ├── go.mod
    │   ├── handlers.go
    │   ├── handlers_test.go
    │   ├── main.go
    │   ├── models.go
    │   ├── store.go
    │   └── store_test.go
    ├── docs/
    │   └── API.md
    ├── frontend/
    │   ├── public/
    │   ├── src/
    │   ├── package.json
    │   └── vite.config.js
    ├── .gitignore
    └── README.md

## Como executar

### Pré-requisitos

- Go
- Node.js
- npm

### Backend

Entre na pasta:

    cd backend

Execute:

    go run .

A API ficará disponível em:

`http://localhost:8080`

Health check:

`GET http://localhost:8080/health`

### Frontend

Em outro terminal:

    cd frontend
    npm install
    npm run dev

A aplicação ficará disponível em:

`http://localhost:5173`

## API

### Listar tarefas

`GET /tasks`

### Criar tarefa

`POST /tasks`

Exemplo:

    {
      "title": "Criar interface",
      "description": "Implementar o Kanban",
      "status": "todo"
    }

### Editar ou mover tarefa

`PUT /tasks/{id}`

Exemplo:

    {
      "title": "Criar interface",
      "description": "Implementar o Kanban",
      "status": "in_progress"
    }

### Excluir tarefa

`DELETE /tasks/{id}`

## Validações

O backend valida:

- título obrigatório;
- status permitido: `todo`, `in_progress` ou `done`;
- JSON válido;
- ID válido;
- existência da tarefa.

## Persistência

Os dados são armazenados em memória.

Isso significa que as tarefas são apagadas quando o backend é encerrado ou reiniciado.

## Validação do projeto

Backend:

    go test ./...
    go vet ./...

Frontend:

    npm run lint
    npm run build

## CORS

O frontend consome a API em:

`http://localhost:8080`

O backend libera CORS para:

`http://localhost:5173`