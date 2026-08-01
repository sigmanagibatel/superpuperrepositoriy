package main

import (
	"Studyend/feature1"
	"Studyend/feature2"
	simple_connection "Studyend/feature_postgres"
	"fmt"
)

func main() {
	fmt.Println("Hello, Git")
	feature1.Feature1()
	feature2.Feature2()
	simple_connection.CheckConnection()
}
