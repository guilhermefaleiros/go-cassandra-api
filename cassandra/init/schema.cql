CREATE KEYSPACE IF NOT EXISTS app
WITH replication = {
  'class': 'SimpleStrategy',
  'replication_factor': 2
};

USE app;

CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY,
  name TEXT,
  email TEXT,
  created_at TIMESTAMP
);
