function TaskCard({
  task,
  onEdit,
  onDelete,
  onMove,
}) {
  const previousStatus =
    task.status === "done"
      ? "in_progress"
      : "todo";

  const nextStatus =
    task.status === "todo"
      ? "in_progress"
      : "done";

  return (
    <article className="task-card">
      <div className="task-card-content">
        <h3>{task.title}</h3>

        {task.description && (
          <p>{task.description}</p>
        )}
      </div>

      <div className="task-actions">
        <button
          type="button"
          onClick={() => onEdit(task)}
        >
          Editar
        </button>

        <button
          className="delete-button"
          type="button"
          onClick={() => onDelete(task)}
        >
          Excluir
        </button>

        {task.status !== "todo" && (
          <button
            type="button"
            onClick={() =>
              onMove(task, previousStatus)
            }
          >
            ← Voltar
          </button>
        )}

        {task.status !== "done" && (
          <button
            type="button"
            onClick={() =>
              onMove(task, nextStatus)
            }
          >
            Avançar →
          </button>
        )}
      </div>
    </article>
  );
}

export default TaskCard;