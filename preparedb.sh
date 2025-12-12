#!/bin/bash

# --- Database Configuration ---
DB_NAME="pagination_demo" # change this
DB_USER="postgres"  # change this
DB_PASS="postgres" # change this
DB_HOST="127.0.0.1" # change this

TOTAL=100000000
BATCH=1000000
ITERATIONS=$((TOTAL / BATCH))

export PGPASSWORD="$DB_PASS"

echo "Checking for database '$DB_NAME'..."


if ! psql -U "$DB_USER" -h "$DB_HOST" -lqt | cut -d \| -f 1 | grep -qw "$DB_NAME"; then
    echo "Database '$DB_NAME' not found. Creating it now..."
    if createdb -U "$DB_USER" -h "$DB_HOST" "$DB_NAME"; then
        echo "Successfully created database '$DB_NAME'."
    else
        echo "ERROR: Failed to create database '$DB_NAME'. Check credentials and permissions."
        exit 1
    fi
else
    echo "Database '$DB_NAME' already exists. Skipping creation."
fi

echo "Creating table 'items' in '$DB_NAME'..."
psql -U "$DB_USER" -h "$DB_HOST" -d "$DB_NAME" -c "
    CREATE TABLE IF NOT EXISTS items (
        id SERIAL PRIMARY KEY,
        name TEXT NOT NULL,
        created_at TIMESTAMP DEFAULT NOW()
    );
"
if [ $? -ne 0 ]; then
    echo "ERROR: Failed to create table 'items'. Exiting."
    exit 1
fi
echo "Table 'items' is ready."

echo "--- Starting insertion of $TOTAL rows in $ITERATIONS batches ---"

for ((i=1; i<=ITERATIONS; i++)); do
    START=$(( (i - 1) * BATCH + 1 ))
    END=$(( i * BATCH ))

    echo "Batch $i: inserting rows $START to $END..."
    psql -U "$DB_USER" -h "$DB_HOST" -d "$DB_NAME" -c "
    INSERT INTO items (name, created_at)
    SELECT
        'Item ' || s.i,
        NOW() - (s.i || ' seconds')::interval
    FROM generate_series($START, $END) AS s(i);
    "
    if [ $? -ne 0 ]; then
        echo "ERROR: Batch $i insertion failed. Stopping script."
        exit 1
    fi

done

echo "--- Finished inserting $TOTAL rows! ---"