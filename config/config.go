package config

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/gocql/gocql"
	"github.com/joho/godotenv"
)

var Session *gocql.Session

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}
}

func ConnectDB() {
	hosts := strings.Split(os.Getenv("CASSANDRA_HOSTS"), ",")
	keyspace := os.Getenv("CASSANDRA_KEYSPACE")

	cluster := gocql.NewCluster(hosts...)
	cluster.Keyspace = keyspace

	cluster.Consistency = gocql.ParseConsistency(os.Getenv("CASSANDRA_CONSISTENCY"))

	if os.Getenv("CASSANDRA_CONSISTENCY") == "" {
		cluster.Consistency = gocql.Quorum
	}

	cluster.Timeout = 5 * time.Second

	var err error
	Session, err = cluster.CreateSession()
	if err != nil {
		log.Fatalf("Failed to connect to Cassandra: %v", err)
	}

	log.Printf("Cassandra connection to keyspace '%s' successful!", keyspace)
}
