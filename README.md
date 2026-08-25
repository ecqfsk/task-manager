# Task Manager

Aplicação de gerenciamento de tarefas com Frontend em HTML/CSS/JavaScript e Backend em Go.

## Estrutura do Projeto

```
task-manager/
├── frontend/              # Código Frontend
│   ├── index.html        # Página principal
│   ├── css/
│   │   └── style.css     # Estilos
│   ├── js/
│   │   └── app.js        # Lógica JavaScript
│   └── README.md         # Documentação Frontend
│
├── backend/               # Código Backend
│   ├── main.go           # Servidor Go
│   └── README.md         # Documentação Backend
│
└── README.md             # Este arquivo
```

## Como executar

### Backend (Go)

```bash
cd backend
go run main.go
```

O servidor rodará em `http://localhost:8080`

### Frontend

Abra `frontend/index.html` no navegador.

## Recursos

- Adicionar tarefas
- Marcar como concluídas
- Deletar tarefas
- Interface limpa e responsiva
- API REST simples

## Tecnologias

- **Frontend**: HTML5, CSS3, JavaScript Vanilla
- **Backend**: Go 1.16+
- **API**: REST com JSON
