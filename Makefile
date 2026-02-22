include .env
export

service-run:
	@go run main.go

service-deploy:
	@docker compose  up -d app

service-undeploy:
	@docker compose down app

service-upSql:
	@migrate -path migrations_coffee_user -database ${CONN_WAY} up

service-downSql:
	@migrate -path migrations_coffee_user -database ${CONN_WAY} down

service-dockrun:
	@docker run --rm --name post-db \
		-e POSTGRES_PASSWORD=20107 \
		-e PGDATA=/var/lib/postgresql/data/pgdata \
		-p 5432:5432 \
		-v "/home/n0l1k/pet_go/post/pgdata:/var/lib/postgresql/data" \
		-d postgres:18-bookworm