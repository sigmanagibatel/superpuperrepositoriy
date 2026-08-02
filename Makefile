include .env
export

run:
	go run main.go

migrateUp:
	migrate -path migrations -database ${CONN_STRING} up

migrateDown:
	migrate -path migrations -database &{CONN_STRING} down
