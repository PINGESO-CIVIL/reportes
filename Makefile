.PHONY: generate migrate-up migrate-status test-api sbom

generate:
	cd apps/api && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 generate

migrate-up:
	cd apps/api && go run github.com/pressly/goose/v3/cmd/goose@v3.24.1 -dir db/migrations postgres "$$DATABASE_URL" up

migrate-status:
	cd apps/api && go run github.com/pressly/goose/v3/cmd/goose@v3.24.1 -dir db/migrations postgres "$$DATABASE_URL" status

test-api:
	cd apps/api && go test ./...

# Genera el SBOM CycloneDX de las imágenes finales (entrega del Hito 2).
sbom:
	docker build -f apps/api/Dockerfile --build-arg VERSION=hito-2 -t api:sbom .
	docker build -f apps/web/Dockerfile -t web:sbom .
	mkdir -p sbom
	docker run --rm -v /var/run/docker.sock:/var/run/docker.sock -v "$(CURDIR)/sbom:/sbom" aquasec/trivy:0.76.1 image --format cyclonedx --output /sbom/api.cdx.json api:sbom
	docker run --rm -v /var/run/docker.sock:/var/run/docker.sock -v "$(CURDIR)/sbom:/sbom" aquasec/trivy:0.76.1 image --format cyclonedx --output /sbom/web.cdx.json web:sbom
