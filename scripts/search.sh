#!/bin/bash
set -e

ES_URL="${ES_URL:-http://elasticsearch:9200}"

if [ $# -lt 1 ]; then
  echo "Usage: $0 <query>"
  exit 1
fi

QUERY="$1"

echo "Search: \"$QUERY\""
echo ""

RESPONSE=$(curl -s "${ES_URL}/products/_search" \
  -H "Content-Type: application/json" \
  -d "{
    \"query\": {
      \"multi_match\": {
        \"query\": \"$QUERY\",
        \"fields\": [\"name\", \"description\"],
        \"fuzziness\": \"AUTO\"
      }
    }
  }")

TOTAL=$(echo "$RESPONSE" | jq '.hits.total.value')
echo "Results: $TOTAL"
echo ""

if [ "$TOTAL" -gt 0 ]; then
  echo "$RESPONSE" | jq -r '
    .hits.hits[] |
    "  [\(.["_id"][0:8])] \(.["_source"].name) - \(.["_source"].description) (score: \(.["_score"] | tostring[0:4]))"
  '
fi
