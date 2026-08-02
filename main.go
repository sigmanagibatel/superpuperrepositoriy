package main

import (
	"os" /*
		"Studyend/feature1"
		"Studyend/feature2"
		simple_connection "Studyend/feature_postgres/simple_connection"
		"Studyend/feature_postgres/simple_sql"
		"context"
		"fmt"
		"time"*/"fmt"
)

func main() {

	val := os.Getenv("phone")
	if val != "" {
		fmt.Println("val:", val)
	} else {
		fmt.Println("переменая пуста")
	}
	/*fmt.Println("Hello, Git")
	feature1.Feature1()
	feature2.Feature2()

	ctx := context.Background()
	conn, err := simple_connection.CreateConnection(ctx)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	if err := simple_sql.CreateTable(ctx, conn); err != nil {
		panic(err)
	}

	/*if err := simple_sql.InsertRow(
		ctx,
		conn,
		"магазин",
		"купить пидора",
		false,
		time.Now(),
	); err != nil {
		panic(err)
	}

	tasks, err := simple_sql.SelectRow(ctx, conn)
	if err != nil {
		panic(err)
	}

	for _, task := range tasks {
		if task.ID == 3 {
			task.Title = "Насрать под дверь"
			task.Description = "в 3 часа ам"
			task.Completed = true
			now := time.Now()
			task.CompleteAt = &now

			if err := simple_sql.UpdateTask(ctx, conn, task); err != nil {
				panic(err)
			}

			break 
		}
	}
	pp.Println(tasks)

	fmt.Println("все заебись")*/
}
