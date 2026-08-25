const API_URL = 'http://localhost:8080';

const taskForm = document.getElementById('taskForm');
const taskInput = document.getElementById('taskInput');
const taskList = document.getElementById('taskList');

// Carregar tarefas quando a página abrir
window.addEventListener('load', loadTasks);

// Adicionar tarefa ao enviar o formulário
taskForm.addEventListener('submit', function(e) {
    e.preventDefault();
    
    const taskText = taskInput.value.trim();
    if (taskText === '') return;
    
    addTask(taskText);
    taskInput.value = '';
    taskInput.focus();
});

// Buscar tarefas do servidor
async function loadTasks() {
    try {
        const response = await fetch(`${API_URL}/tasks`);
        const tasks = await response.json();
        
        taskList.innerHTML = '';
        
        if (tasks && tasks.length > 0) {
            tasks.forEach(task => {
                displayTask(task);
            });
        } else {
            taskList.innerHTML = '<li class="empty-message">Nenhuma tarefa ainda. Adicione uma!</li>';
        }
    } catch (error) {
        console.error('Erro ao carregar tarefas:', error);
        taskList.innerHTML = '<li class="empty-message">Erro ao carregar tarefas</li>';
    }
}

// Adicionar nova tarefa
async function addTask(title) {
    try {
        const response = await fetch(`${API_URL}/tasks`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ title: title, completed: false })
        });
        
        if (response.ok) {
            loadTasks();
        }
    } catch (error) {
        console.error('Erro ao adicionar tarefa:', error);
        alert('Erro ao adicionar tarefa!');
    }
}

// Exibir tarefa na tela
function displayTask(task) {
    const li = document.createElement('li');
    li.className = 'task-item';
    if (task.completed) li.classList.add('completed');
    
    li.innerHTML = `
        <div class="task-content">
            <input type="checkbox" ${task.completed ? 'checked' : ''} onchange="toggleTask(${task.id})">
            <span class="task-text">${escapeHtml(task.title)}</span>
        </div>
        <div class="task-actions">
            <button class="delete-btn" onclick="deleteTask(${task.id})">Deletar</button>
        </div>
    `;
    
    taskList.appendChild(li);
}

// Marcar/desmarcar tarefa como concluída
async function toggleTask(id) {
    try {
        await fetch(`${API_URL}/tasks/${id}/toggle`, {
            method: 'PUT'
        });
        loadTasks();
    } catch (error) {
        console.error('Erro ao atualizar tarefa:', error);
    }
}

// Deletar tarefa
async function deleteTask(id) {
    if (confirm('Tem certeza que deseja deletar esta tarefa?')) {
        try {
            await fetch(`${API_URL}/tasks/${id}`, {
                method: 'DELETE'
            });
            loadTasks();
        } catch (error) {
            console.error('Erro ao deletar tarefa:', error);
            alert('Erro ao deletar tarefa!');
        }
    }
}

// Escapar HTML para evitar injeção
function escapeHtml(text) {
    const map = {
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#039;'
    };
    return text.replace(/[&<>"']/g, m => map[m]);
}