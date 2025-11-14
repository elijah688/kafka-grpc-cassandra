#!/bin/bash

CQL_FILE="./templates/create_transactions.cql"
CONTAINER_NAME="cassandra"

docker-compose up -d

echo "Waiting for Cassandra to be ready..."

# Loop until cqlsh can connect
until docker exec -i $CONTAINER_NAME cqlsh -e "describe keyspaces" >/dev/null 2>&1; do
	echo -n "."
	sleep 2
done

echo
echo "Cassandra is ready. Initializing keyspace and table..."

# Feed the CQL file into cqlsh
docker exec -i $CONTAINER_NAME cqlsh <$CQL_FILE

echo "Initialization complete."
