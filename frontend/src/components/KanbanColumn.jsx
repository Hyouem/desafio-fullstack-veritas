import TaskCard from "./TaskCard";

function KanbanColumn({
  column,
  tasks,
  onEdit,
  onDelete,
  onMove,
}) {
  return (
    <section
      className={`column column-${column.status}`}
    >
      <div className="column-header">
        <div className="column-title">
          <span className="column-dot" />

          <h2>{column.title}</h2>
        </div>

        <span className="task-count">
          {tasks.length}
        </span>
      </div>

      <div className="task-list">
        {tasks.length === 0 ? (
          <div className="empty-state">
            <span className="empty-icon">＋</span>

            <p>Nenhuma tarefa nesta coluna.</p>
          </div>
        ) : (
          tasks.map((task) => (
            <TaskCard
              key={task.id}
              task={task}
              onEdit={onEdit}
              onDelete={onDelete}
              onMove={onMove}
            />
          ))
        )}
      </div>
    </section>
  );
}

export default KanbanColumn;