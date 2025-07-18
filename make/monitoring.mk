.PHONY: monitoring-up monitoring-down

monitoring-up:
	@echo "Starting monitoring infrastructure..."
	docker compose up -d prometheus grafana jaeger --build
	@echo "Prometheus: http://localhost:9090"
	@echo "Grafana:    http://localhost:3000"
	@echo "Jaeger UI:  http://localhost:16686"

monitoring-down:
	@echo "Stopping monitoring infrastructure..."
	docker-compose down -v