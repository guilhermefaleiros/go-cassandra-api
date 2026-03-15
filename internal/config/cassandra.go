package config

import (
	"time"

	gocql "github.com/apache/cassandra-gocql-driver/v2"
)

func NewCassandraSession(cfg *Config) (*gocql.Session, error) {
	cluster := gocql.NewCluster(cfg.Cassandra.Hosts...)
	cluster.Keyspace = cfg.Cassandra.Keyspace
	cluster.Consistency = gocql.LocalQuorum
	cluster.Timeout = 10 * time.Second
	cluster.ConnectTimeout = 10 * time.Second
	cluster.ProtoVersion = 4
	cluster.PoolConfig.HostSelectionPolicy = gocql.TokenAwareHostPolicy(
		gocql.DCAwareRoundRobinPolicy("dc1"),
	)

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, err
	}

	return session, nil
}
