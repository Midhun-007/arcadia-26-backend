#!/bin/bash

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | xargs)
fi

DB_NAME=${MYSQL_DATABASE:-arcadia_26}
mysqldumpfile=$1

if [ -z "$mysqldumpfile" ]; then
    echo "Usage: $0 <path_to_dump_file>"
    exit 1
fi

echo "Restoring dump to database: $DB_NAME from $mysqldumpfile"

if [[ $(docker ps --filter status=running | grep arcadia_db) ]]; then
    # Create DB if not exists (just in case)
    docker exec -i arcadia_db mysql -uroot -p"${MYSQL_ROOT_PASSWORD}" -e "CREATE DATABASE IF NOT EXISTS ${DB_NAME};"
    
    docker exec -i arcadia_db mysql -uroot -p"${MYSQL_ROOT_PASSWORD}" "$DB_NAME" < "${mysqldumpfile}"
    echo "Restore complete."
else
    echo "Error: arcadia_db container is not running."
    exit 1
fi