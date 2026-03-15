#!/bin/bash

set -euo pipefail

HOST="cassandra-node-1"
PORT="9042"
SCHEMA_FILE="/schema.cql"

echo "Aguardando Cassandra ficar disponivel em ${HOST}:${PORT}..."
until cqlsh "${HOST}" "${PORT}" -e "DESCRIBE KEYSPACES" >/dev/null 2>&1; do
  sleep 5
done

echo "Aplicando schema definido em ${SCHEMA_FILE}..."
cqlsh "${HOST}" "${PORT}" -f "${SCHEMA_FILE}"
echo "Schema aplicado com sucesso."
