package config

import "os"

type AppConfig struct {
	MysqlDSN      string
	Port          string
	NodeID        string
	PeerServers   string
	EnableRESTAPI bool
	RESTPort      string
}

func LoadConfig() *AppConfig {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:root@tcp(127.0.0.1:3306)/mpc?charset=utf8mb4&parseTime=True&loc=Local"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}
	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		nodeID = "node_1"
	}
	peerServers := os.Getenv("PEER_SERVERS")

	enableRestStr := os.Getenv("ENABLE_REST_API")
	enableRest := enableRestStr == "true"
	
	restPort := os.Getenv("REST_PORT")
	if restPort == "" {
		restPort = "8080"
	}

	return &AppConfig{
		MysqlDSN:      dsn,
		Port:          port,
		NodeID:        nodeID,
		PeerServers:   peerServers,
		EnableRESTAPI: enableRest,
		RESTPort:      restPort,
	}
}
