.PHONY: run stop logs reset test build contracts-install contracts-build contracts-test contracts-demo

run:
	docker compose up --build

stop:
	docker compose down

logs:
	docker compose logs -f api

reset:
	docker compose down -v

test:
	go test ./...

build:
	docker build -t loyaltyhub:local .

contracts-install:
	npm ci

contracts-build:
	npm run build

contracts-test:
	npm test

contracts-demo:
	npm run demo
