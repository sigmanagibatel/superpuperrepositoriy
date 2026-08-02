package simple_sql

import "time"

type TaskModel struct{
	ID			int
	Title		string
	Description	string
	Completed 	bool
	CreatedAt 	time.Time
	CompleteAt 	*time.Time
}