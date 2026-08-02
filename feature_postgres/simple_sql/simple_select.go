package simple_sql

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
)

func SelectRow(ctx context.Context, conn *pgx.Conn) ([]TaskModel, error) {
	sqlQuery := `
	SELECT id, title, description, completed, created_at, complete_at
	FROM tasks
	ORDER BY id ASC
	`
	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]TaskModel, 0)

	for rows.Next() {
		var task TaskModel

		err := rows.Scan(
			&task.ID,
			&task.Title, 
			&task.Description, 
			&task.Completed, 
			&task.CreatedAt,
			&task.CompleteAt,
		)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	
		printTask(task)
	
	}

	return tasks, nil
}

func printTask(task TaskModel){
	fmt.Println("_______________________________________")
	fmt.Println("id:", task.ID)
	fmt.Println("title:", task.Title)
	fmt.Println("description:", task.Description)
	fmt.Println("completed:", task.Completed)
	fmt.Println("createdAt:", task.CreatedAt)
	fmt.Println("completeAt:", task.CompleteAt)
}