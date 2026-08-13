function TaskModal({
  heading,
  description,
  title,
  taskDescription,
  saving,
  submitLabel,
  onTitleChange,
  onDescriptionChange,
  onSubmit,
  onClose,
}) {
  return (
    <div className="modal-backdrop">
      <div
        className="modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="task-modal-title"
      >
        <div className="modal-header">
          <div>
            <h2 id="task-modal-title">
              {heading}
            </h2>

            <p>{description}</p>
          </div>

          <button
            className="close-button"
            type="button"
            onClick={onClose}
            aria-label="Fechar"
          >
            ×
          </button>
        </div>

        <form onSubmit={onSubmit}>
          <label className="field">
            <span>Título *</span>

            <input
              type="text"
              value={title}
              onChange={(event) =>
                onTitleChange(event.target.value)
              }
              placeholder="Ex: Implementar dashboard"
              autoFocus
            />
          </label>

          <label className="field">
            <span>Descrição</span>

            <textarea
              value={taskDescription}
              onChange={(event) =>
                onDescriptionChange(
                  event.target.value,
                )
              }
              placeholder="Descreva os detalhes da tarefa..."
              rows="4"
            />
          </label>

          <div className="modal-actions">
            <button
              className="secondary-button"
              type="button"
              onClick={onClose}
              disabled={saving}
            >
              Cancelar
            </button>

            <button
              className="primary-button"
              type="submit"
              disabled={saving}
            >
              {saving
                ? "Salvando..."
                : submitLabel}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

export default TaskModal;