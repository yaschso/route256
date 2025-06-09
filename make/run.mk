.PHONY: run-all

run-all:
	docker-compose down && docker-compose up --build
