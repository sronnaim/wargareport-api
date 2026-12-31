include ./.env

MIGRATION_PATH=db/migration


migrate-create:
	@migrate create -ext sql -dir ${MIGRATION_PATH} -seq create-${NAME}-table

migrate-up:
	@migrate -database ${PG_URL} -path ${MIGRATION_PATH} up

migrate-down:
	@migrate -database ${PG_URL} -path ${MIGRATION_PATH} down