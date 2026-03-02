DB_URL := "postgres://desafio:desafio@localhost:5432/desafio?sslmode=disable"
MIGRATIONS_PATH := "db/migrations"

# run migrations up
migrate-up:
    migrate -path {{MIGRATIONS_PATH}} -database "{{DB_URL}}" up

# run migrations down
migrate-down:
    migrate -path {{MIGRATIONS_PATH}} -database "{{DB_URL}}" down

# apply N up migrations
migrate-up-n N:
    migrate -path {{MIGRATIONS_PATH}} -database "{{DB_URL}}" up {{N}}

# revert N down migrations
migrate-down-n N:
    migrate -path {{MIGRATIONS_PATH}} -database "{{DB_URL}}" down {{N}}

# force a specific version
migrate-force VERSION:
    migrate -path {{MIGRATIONS_PATH}} -database "{{DB_URL}}" force {{VERSION}}

# show current migration version
migrate-version:
    migrate -path {{MIGRATIONS_PATH}} -database "{{DB_URL}}" version

# create a new migration
migrate-create NAME:
    migrate create -ext sql -dir {{MIGRATIONS_PATH}} -seq {{NAME}}
