.PHONY: run-all

run-all:
	docker-compose down --remove-orphans && docker-compose up --build -d
	sleep 10
	$(MAKE) -C loms run-migrations