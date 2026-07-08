#!/bin/bash
set -e

POSTGRES_HOST="${POSTGRES_HOST:-postgres}"
POSTGRES_USER="${POSTGRES_USER:-postgres}"
POSTGRES_DB="${POSTGRES_DB:-postgres}"

PSQL_CMD="psql -h ${POSTGRES_HOST} -U ${POSTGRES_USER} -d ${POSTGRES_DB}"

usage() {
  echo "Usage: $0 <command> [args]"
  echo ""
  echo "Commands:"
  echo "  create <name> <description> <stock_count>"
  echo "  update <id> <name> <description> <stock_count>"
  echo "  delete <id>"
  echo "  list"
  exit 1
}

case "${1}" in
  create)
    if [ $# -lt 4 ]; then
      echo "Usage: $0 create <name> <description> <stock_count>"
      exit 1
    fi
    NAME="$2"
    DESCRIPTION="$3"
    STOCK_COUNT="$4"
    $PSQL_CMD -c "INSERT INTO products (name, description, stock_count) VALUES ('${NAME}', '${DESCRIPTION}', ${STOCK_COUNT}) RETURNING *;"
    ;;
  update)
    if [ $# -lt 5 ]; then
      echo "Usage: $0 update <id> <name> <description> <stock_count>"
      exit 1
    fi
    ID="$2"
    NAME="$3"
    DESCRIPTION="$4"
    STOCK_COUNT="$5"
    $PSQL_CMD -c "UPDATE products SET name='${NAME}', description='${DESCRIPTION}', stock_count=${STOCK_COUNT} WHERE id='${ID}' RETURNING *;"
    ;;
  delete)
    if [ $# -lt 2 ]; then
      echo "Usage: $0 delete <id>"
      exit 1
    fi
    ID="$2"
    $PSQL_CMD -c "DELETE FROM products WHERE id='${ID}';"
    echo "Deleted product ${ID}."
    ;;
  list)
    $PSQL_CMD -c "SELECT * FROM products;"
    ;;
  *)
    usage
    ;;
esac
