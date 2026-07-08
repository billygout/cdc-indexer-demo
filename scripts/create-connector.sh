#!/bin/bash
set -e

CONNECT_URL="${CONNECT_URL:-http://connect:8083}"

echo "Creating Debezium PostgreSQL connector..."

curl -sf -X PUT -H "Content-Type: application/json" \
  "${CONNECT_URL}/connectors/debezium-source/config" \
  -d '{
    "connector.class": "io.debezium.connector.postgresql.PostgresConnector",
    "database.hostname": "postgres",
    "database.port": "5432",
    "database.user": "postgres",
    "database.password": "password",
    "database.dbname": "postgres",
    "topic.prefix": "cdc",
    "plugin.name": "pgoutput"
  }'

if [ $? -eq 0 ]; then
  echo ""
  echo "Connector created successfully."
else
  echo "Failed to create connector." >&2
  exit 1
fi
