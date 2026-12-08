package repository

import (
	"TodoAPI/internal/apperror"
	"TodoAPI/internal/model"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct{
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
    return &TaskRepository{pool}
}

func (tr *TaskRepository) GetTasks(ctx context.Context)([]model.Task,error){
	tasks := make([]model.Task, 0)

	rows,err := tr.pool.Query(ctx,"SELECT id,title,completed,created_at FROM tasks ORDER BY id DESC")

	if err != nil{
		return nil, fmt.Errorf("query users: %w", err)	
	}

	defer rows.Close()

	for rows.Next(){
		var task model.Task;

		err := rows.Scan(&task.ID,&task.Title,&task.Completed,&task.CreatedAt);

		if err != nil{
			return nil, fmt.Errorf("scan task: %w", err)
		}

		tasks = append(tasks,task)
	}
	
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

  	return tasks,nil;
}


func(tr *TaskRepository) GetTaskById(ctx context.Context,id int64)(model.Task,error) {
	var task model.Task;

	row := tr.pool.QueryRow(ctx,"SELECT id,title,completed,created_at from tasks where id = $1",id)

	err := row.Scan(&task.ID, &task.Title, &task.Completed, &task.CreatedAt);

	if err != nil{
		if errors.Is(err,pgx.ErrNoRows){
			return model.Task{},fmt.Errorf("repository: get task with id %d: %w",id,apperror.ErrTaskNotFound)
		}
		return model.Task{},err
	}

	return task,nil;
}

func (tr *TaskRepository) CreateTask(ctx context.Context,title string)(model.Task,error){
	var task model.Task;

	row := tr.pool.QueryRow(ctx,"INSERT INTO tasks (title) VALUES($1) RETURNING id,title,completed,created_at",title)
	err := row.Scan(&task.ID, &task.Title, &task.Completed, &task.CreatedAt);

	if err != nil{
		return model.Task{}, fmt.Errorf("failed to create task: %w", err)
	}

	return task,nil
}

func (tr *TaskRepository) UpdateTask(ctx context.Context,id int64,title *string,completed *bool)(error){	
	tag, err := tr.pool.Exec(
		ctx,
		`UPDATE tasks SET title = COALESCE($1, title),completed = COALESCE($2, completed) WHERE id = $3`,
		title,
		completed,
		id)
	
    if err != nil {
        return fmt.Errorf("failed to update task: %w", err)
    }

    if tag.RowsAffected() == 0 {
   		return fmt.Errorf("repository: update task with id %d: %w",id,apperror.ErrTaskNotFound,)
	}
	
	return nil
}

func (tr *TaskRepository) DeleteTask(ctx context.Context,id int64) error {
    tag, err := tr.pool.Exec(ctx, "DELETE FROM tasks WHERE id = $1", id)

    if err != nil {
        return fmt.Errorf("failed to delete task: %w", err)
    }

	 if tag.RowsAffected() == 0 {
   		return fmt.Errorf("repository: delete task with id %d: %w",id,apperror.ErrTaskNotFound,)
	}

    return nil
}