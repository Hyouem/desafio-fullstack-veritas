const API_URL = "http://localhost:8080";

async function handleResponse(response, fallbackMessage) {
  if (!response.ok) {
    throw new Error(fallbackMessage);
  }

  if (response.status === 204) {
    return null;
  }

  return response.json();
}

export async function getTasks() {
  const response = await fetch(`${API_URL}/tasks`);

  return handleResponse(
    response,
    "Não foi possível carregar as tarefas.",
  );
}

export async function createTask(task) {
  const response = await fetch(`${API_URL}/tasks`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(task),
  });

  return handleResponse(
    response,
    "Não foi possível criar a tarefa.",
  );
}

export async function updateTask(id, task) {
  const response = await fetch(`${API_URL}/tasks/${id}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(task),
  });

  return handleResponse(
    response,
    "Não foi possível atualizar a tarefa.",
  );
}

export async function removeTask(id) {
  const response = await fetch(`${API_URL}/tasks/${id}`, {
    method: "DELETE",
  });

  return handleResponse(
    response,
    "Não foi possível excluir a tarefa.",
  );
}