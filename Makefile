include ./.env

MIGRATION_PATH=db/migrations

SEEDER_PATH=db/seeds

DB_URL=postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable

migrate-create:
	@migrate create -ext sql -dir ${MIGRATION_PATH} -seq create-${NAME}-table

migrate-up:
	@migrate -database ${DB_URL} -path ${MIGRATION_PATH} up

migrate-down:
	@migrate -database ${DB_URL} -path ${MIGRATION_PATH} down

seed-all:
	@for file in $(wildcard ${SEEDER_PATH}/*.sql); do \
	psql ${DB_URL} < $$file; \
	done