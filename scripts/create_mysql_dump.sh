#!/bin/bash

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | xargs)
fi

DB_NAME=${MYSQL_DATABASE:-arcadia_26}

if [[ $(docker ps --filter status=running | grep arcadia_db) ]]
then
    mkdir -p mysql_dumps
    time=$(date +%d-%m-%Y-%H-%M-%S)

    echo "Creating dump for database: $DB_NAME"
    docker exec arcadia_db /usr/bin/mysqldump -uroot -p"${MYSQL_ROOT_PASSWORD}" "$DB_NAME" > ./mysql_dumps/dump-$time.sql
    echo "Dump saved to ./mysql_dumps/dump-$time.sql"
else
    echo "Error: arcadia_db container is not running."
    exit 1
fi