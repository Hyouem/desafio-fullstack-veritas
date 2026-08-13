# Mini Kanban - Desafio Fullstack

Aplicação Fullstack de gerenciamento de tarefas em formato Kanban.

O projeto permite criar, listar, editar, mover e excluir tarefas através de uma interface React integrada a uma API REST desenvolvida em Go.

## Preview

![Mini Kanban em execução](docs/mini-kanban-preview.png)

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
    │   ├── API.md
    │   └── user-flow.png
    ├── frontend/
    │   ├── public/
    │   ├── src/
    │   ├── package.json
    │   └── vite.config.js
    ├── .gitignore
    └── README.md

## User Flow

O fluxo principal da aplicação está representado no diagrama abaixo:

![User Flow do Mini Kanban](docs/user-flow.png)

O fluxo contempla o carregamento inicial das tarefas e as principais ações disponíveis no quadro: criação, edição, movimentação entre status e exclusão.

## Decisões técnicas

### Backend

- A API foi desenvolvida utilizando apenas a biblioteca padrão do Go, com `net/http`, mantendo a solução simples e adequada ao escopo do desafio.
- O acesso às tarefas foi isolado em uma camada de store, separando o armazenamento das regras HTTP.
- O armazenamento em memória utiliza sincronização para permitir acesso concorrente seguro às tarefas.
- As validações de entrada são realizadas no backend, incluindo título obrigatório, status permitido, JSON válido e identificação da tarefa.
- Foram adicionados testes automatizados para os handlers HTTP e para a camada de armazenamento.
- O CORS foi configurado especificamente para o endereço utilizado pelo frontend durante o desenvolvimento.

### Frontend

- O frontend foi desenvolvido com React e Vite, mantendo uma estrutura enxuta e sem dependências desnecessárias.
- O estado das tarefas é mantido no React e sincronizado com a API após operações de criação, edição, movimentação e exclusão.
- A movimentação das tarefas utiliza a própria atualização da entidade através de `PUT /tasks/{id}`.
- A interface foi organizada em três colunas correspondentes aos estados `todo`, `in_progress` e `done`.
- Foram implementados estados de carregamento e feedback de erro para as operações com a API.
- A exclusão exige confirmação do usuário antes de remover a tarefa.

## Limitações conhecidas e melhorias futuras

- As tarefas são armazenadas somente em memória e são perdidas quando o backend é reiniciado.
- Não existe autenticação ou controle de usuários, pois isso não faz parte do escopo atual.
- A API utiliza uma origem CORS fixa para o ambiente local de desenvolvimento.
- O endereço da API utilizado pelo frontend está configurado para execução local.
- Como evolução, a aplicação poderia utilizar persistência em banco de dados.
- O frontend poderia utilizar variáveis de ambiente para configurar a URL da API.
- Poderiam ser adicionados testes automatizados de interface e integração ponta a ponta.
- A movimentação entre colunas poderia evoluir para suporte a drag and drop.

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