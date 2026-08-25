# Task Manager Backend

## Descrição
Backend do Task Manager desenvolvido em Go com API REST.

## Como rodar

1. Certifique-se de ter Go instalado (versão 1.16+)

2. Execute o servidor:
```bash
go run main.go
```

O servidor rodará em `http://localhost:8080`

## Endpoints

### GET /tasks
Retorna todas as tarefas

### POST /tasks
Cria uma nova tarefa
```json
{
  "title": "Minha tarefa",
  "completed": false
}
```

### PUT /tasks/{id}
Atualiza uma tarefa

### PUT /tasks/{id}/toggle
Marca/desmarca uma tarefa como concluída

### DELETE /tasks/{id}
Deleta uma tarefa