DB_URL ?= postgres://osonline:osonline@localhost:5432/osonline?sslmode=disable

.PHONY: db dev-api dev-web test up e2e

db:        ## Sobe só o Postgres
	docker compose up -d db

dev-api:   ## API em modo dev (porta 8080)
	cd backend && DATABASE_URL="$(DB_URL)" JWT_SECRET=dev-secret-dev-secret-dev-secret-123 SEED_DEMO=true go run ./cmd/api

dev-web:   ## Vite com proxy para a API (porta 5173)
	cd frontend && npm run dev

test:      ## Testes unitários + integração
	cd backend && TEST_DATABASE_URL="$(DB_URL)" go test -race -count=1 ./...

up:        ## Tudo em Docker, como em produção
	docker compose up --build

e2e:       ## Testes ponta a ponta (precisa do sistema rodando em localhost:8080, ex.: make up)
	cd frontend && npx playwright install chromium && npm run e2e
