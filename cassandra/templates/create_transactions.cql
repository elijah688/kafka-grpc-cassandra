CREATE KEYSPACE IF NOT EXISTS transactions_keyspace
WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

USE transactions_keyspace;

DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS account_totals;

CREATE TABLE IF NOT EXISTS transactions (
    account_id UUID,
    tx_time timestamp,
    tx_id UUID,
    amount_cents bigint,  
    currency text,
    type text,
    PRIMARY KEY (account_id, tx_time)
) WITH CLUSTERING ORDER BY (tx_time DESC);

BEGIN BATCH
    INSERT INTO transactions (account_id, tx_time, tx_id, amount_cents, currency, type)
    VALUES (11111111-1111-1111-1111-111111111111, toTimestamp(now()), uuid(), -50, 'USD', 'withddraw');

    INSERT INTO transactions (account_id, tx_time, tx_id, amount_cents, currency, type)
    VALUES (22222222-2222-2222-2222-222222222222, toTimestamp(now()), uuid(), 2000, 'USD', 'deposit');

    INSERT INTO transactions (account_id, tx_time, tx_id, amount_cents, currency, type)
    VALUES (33333333-3333-3333-3333-333333333333, toTimestamp(now()), uuid(), 3050, 'USD', 'deposit');
APPLY BATCH;
