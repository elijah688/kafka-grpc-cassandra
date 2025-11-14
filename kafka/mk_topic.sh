#!/bin/bash

# Container name
CONTAINER=broker-1

# Kafka bin directory inside the container
KAFKA_BIN=/opt/kafka/bin

# Topic name
TOPIC=test-topic

# Bootstrap servers
BOOTSTRAP=broker-1:19092,broker-2:19092,broker-3:19092

# 1. Create topic
docker exec -it $CONTAINER $KAFKA_BIN/kafka-topics.sh \
	--bootstrap-server $BOOTSTRAP \
	--create \
	--topic $TOPIC \
	--partitions 3 \
	--replication-factor 1
