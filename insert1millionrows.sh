#!/bin/bash

DB_NAME="pagination_demo"
DB_USER="postgres"
DB_PASS="$1"

if [ -z "$DB_PASS" ]; then
    echo "Usage: ./insert_100m_items.sh <postgres_password>"
    exit 1
fi

TOTAL=100000000
BATCH=1000000
ITERATIONS=$((TOTAL / BATCH))

echo "Starting insertion of $TOTAL rows in $ITERATIONS batches..."

for ((i=1; i<=ITERATIONS; i++)); do
    START=$(( (i - 1) * BATCH + 1 ))
    END=$(( i * BATCH ))

    echo "Batch $i: inserting rows $START to $END..."

    PGPASSWORD="$DB_PASS" psql -U "$DB_USER" -h 127.0.0.1 -d "$DB_NAME" -c "
    INSERT INTO items (name, created_at)
    SELECT
        'Item ' || s.i,
        NOW() - (s.i || ' seconds')::interval
    FROM generate_series($START, $END) AS s(i);
    "

done

echo "Finished inserting $TOTAL rows!"
