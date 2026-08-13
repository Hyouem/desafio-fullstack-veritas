# API - Mini Kanban

Base URL:

`http://localhost:8080`

## Health Check

`GET /health`

Resposta:

    {
      "status": "ok"
    }

## Tasks

### GET /tasks

Retorna todas as tarefas.

### POST /tasks

Cria uma tarefa.

Campos:

- `title`: obrigatório
- `description`: opcional
- `status`: obrigatório

Status válidos:

- `todo`
- `in_progress`
- `done`

### PUT /tasks/{id}

Atualiza uma tarefa existente.

Também é utilizado pelo frontend para movimentar a tarefa entre as colunas do Kanban.

### DELETE /tasks/{id}

Exclui uma tarefa.

Retorno de sucesso:

`204 No Content`

## Possíveis erros

- `400 Bad Request`: JSON, ID, título ou status inválido
- `404 Not Found`: tarefa não encontrada
- `405 Method Not Allowed`: método HTTP não suportado