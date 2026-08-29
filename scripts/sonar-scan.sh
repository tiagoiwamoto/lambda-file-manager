#!/usr/bin/env bash
set -e

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "=== Gerando relatórios de teste e cobertura ==="
go test -coverprofile=coverage.out -json ./... > test-report.json

echo "=== Subindo SonarQube ==="
docker compose up -d sonar-db sonarqube

echo "=== Aguardando SonarQube ficar pronto ==="
for i in {1..60}; do
    status=$(curl -s -o /dev/null -w "%{http_code}" -u admin:admin http://localhost:9000/api/system/status || true)
    if [ "$status" = "200" ]; then
        break
    fi
    sleep 5
done

echo "=== Criando projeto no SonarQube (se não existir) ==="
curl -s -u admin:admin -X POST "http://localhost:9000/api/projects/create" \
    -d "name=lambda-file-manager" -d "project=lambda-file-manager" || true

echo "=== Gerando token de análise ==="
TOKEN_RESPONSE=$(curl -s -u admin:admin -X POST "http://localhost:9000/api/user_tokens/generate" \
    -d "name=scanner-$(date +%s)" -d "login=admin" || true)

# Tenta extrair o token de forma simples (não depende de jq)
if command -v jq >/dev/null 2>&1; then
    SONAR_TOKEN=$(echo "$TOKEN_RESPONSE" | jq -r '.token')
else
    SONAR_TOKEN=$(echo "$TOKEN_RESPONSE" | grep -oP '"token"\s*:\s*"\K[^"]+' || true)
fi

if [ -z "$SONAR_TOKEN" ]; then
    echo "Falha ao gerar token automaticamente. Crie um token manualmente em http://localhost:9000 e defina a variável SONAR_TOKEN."
    exit 1
fi

echo "=== Enviando análise para o SonarQube ==="
docker compose run --rm -e SONAR_TOKEN="$SONAR_TOKEN" sonar-scanner
