#!/bin/bash
set -e

ES_URL="${ES_URL:-http://elasticsearch:9200}"

echo "Creating products index..."

RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" -X PUT "${ES_URL}/products" \
  -H "Content-Type: application/json" \
  -d '{
    "settings": {
      "number_of_shards": 1,
      "number_of_replicas": 0
    },
    "mappings": {
      "properties": {
        "name": {
          "type": "text"
        },
        "description": {
          "type": "text"
        }
      }
    }
  }')

if [ "$RESPONSE" = "200" ] || [ "$RESPONSE" = "400" ]; then
  echo "Index ready."
else
  echo "Failed to create index (HTTP $RESPONSE)." >&2
  exit 1
fi
