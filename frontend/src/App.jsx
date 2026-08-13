import { useEffect, useState } from "react";
import {
  createTask,
  getTasks,
  removeTask,
  updateTask,
} from "./api/tasks";
import KanbanColumn from "./components/KanbanColumn";
import TaskModal from "./components/TaskModal";
import "./App.css";

const columns = [
  {
    title: "A Fazer",
    status: "todo",
  },
  {
    title: "Em Progresso",
    status: "in_progress",
  },
  {
    title: "Concluídas",
    status: "done",
  },
];

function App() {
  const [tasks, setTasks] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const [showForm, setShowForm] = useState(false);
  const [editingTask, setEditingTask] = useState(null);

  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    async function loadTasks() {
      try {
        const data = await getTasks();
        setTasks(data);
      } catch (err) {
        setError(err.message);
      } finally {
        setLoading(false);
      }
    }

    loadTasks();
  }, []);

  function resetForm() {
    setTitle("");
    setDescription("");
    setError("");
  }

  function openCreateTask() {
    resetForm();
    setShowForm(true);
  }

  function closeCreateTask() {
    setShowForm(false);
    resetForm();
  }

  function openEditTask(task) {
    setEditingTask(task);
    setTitle(task.title);
    setDescription(task.description || "");
    setError("");
  }

  function closeEditTask() {
    setEditingTask(null);
    resetForm();
  }

  async function handleCreateTask(event) {
    event.preventDefault();

    if (!title.trim()) {
      setError("O título da tarefa é obrigatório.");
      return;
    }

    try {
      setSaving(true);
      setError("");

      const newTask = await createTask({
        title: title.trim(),
        description: description.trim(),
        status: "todo",
      });

      setTasks((currentTasks) => [
        ...currentTasks,
        newTask,
      ]);

      closeCreateTask();
    } catch (err) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  }

  async function handleUpdateTask(event) {
    event.preventDefault();

    if (!title.trim()) {
      setError("O título da tarefa é obrigatório.");
      return;
    }

    try {
      setSaving(true);
      setError("");

      const updatedTask = await updateTask(
        editingTask.id,
        {
          title: title.trim(),
          description: description.trim(),
          status: editingTask.status,
        },
      );

      setTasks((currentTasks) =>
        currentTasks.map((task) =>
          task.id === updatedTask.id
            ? updatedTask
            : task,
        ),
      );

      closeEditTask();
    } catch (err) {
      setError(err.message);
    } finally {
      setSaving(false);
    }
  }

  async function handleDeleteTask(task) {
    const confirmed = window.confirm(
      `Deseja realmente excluir a tarefa "${task.title}"?`,
    );

    if (!confirmed) {
      return;
    }

    try {
      setError("");

      await removeTask(task.id);

      setTasks((currentTasks) =>
        currentTasks.filter(
          (currentTask) =>
            currentTask.id !== task.id,
        ),
      );
    } catch (err) {
      setError(err.message);
    }
  }

  async function handleMoveTask(
    task,
    newStatus,
  ) {
    try {
      setError("");

      const updatedTask = await updateTask(
        task.id,
        {
          title: task.title,
          description: task.description,
          status: newStatus,
        },
      );

      setTasks((currentTasks) =>
        currentTasks.map((currentTask) =>
          currentTask.id === updatedTask.id
            ? updatedTask
            : currentTask,
        ),
      );
    } catch (err) {
      setError(err.message);
    }
  }

  const totalTasks = tasks.length;
  const completedTasks = tasks.filter(
    (task) => task.status === "done",
  ).length;

  return (
    <main className="app">
      <header className="header">
        <div>
          <span className="eyebrow">
            DESAFIO FULLSTACK
          </span>

          <h1>Mini Kanban</h1>

          <p>
            Organize suas tarefas de forma
            simples e rápida.
          </p>
        </div>

        <button
          className="new-task-button"
          type="button"
          onClick={openCreateTask}
        >
          <span>＋</span>
          Nova tarefa
        </button>
      </header>

      <section
        className="summary"
        aria-label="Resumo das tarefas"
      >
        <div className="summary-item">
          <strong>{totalTasks}</strong>
          <span>Tarefas no quadro</span>
        </div>

        <div className="summary-item">
          <strong>{completedTasks}</strong>
          <span>Concluídas</span>
        </div>
      </section>

      {error && (
        <div
          className="feedback error"
          role="alert"
        >
          {error}
        </div>
      )}

      {loading ? (
        <div className="feedback">
          Carregando tarefas...
        </div>
      ) : (
        <section className="board">
          {columns.map((column) => {
            const columnTasks = tasks.filter(
              (task) =>
                task.status === column.status,
            );

            return (
              <KanbanColumn
                key={column.status}
                column={column}
                tasks={columnTasks}
                onEdit={openEditTask}
                onDelete={handleDeleteTask}
                onMove={handleMoveTask}
              />
            );
          })}
        </section>
      )}

      {showForm && (
        <TaskModal
          heading="Nova tarefa"
          description="Adicione uma nova tarefa ao seu quadro."
          title={title}
          taskDescription={description}
          saving={saving}
          submitLabel="Criar tarefa"
          onTitleChange={setTitle}
          onDescriptionChange={setDescription}
          onSubmit={handleCreateTask}
          onClose={closeCreateTask}
        />
      )}

      {editingTask && (
        <TaskModal
          heading="Editar tarefa"
          description="Atualize as informações desta tarefa."
          title={title}
          taskDescription={description}
          saving={saving}
          submitLabel="Salvar alterações"
          onTitleChange={setTitle}
          onDescriptionChange={setDescription}
          onSubmit={handleUpdateTask}
          onClose={closeEditTask}
        />
      )}
    </main>
  );
}

export default App;