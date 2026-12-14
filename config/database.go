package config

import "strconv"

type Database struct {
	Host               string
	Port               string
	User               string
	Password           string
	Name               string
	TLS                string
	MaxConnections     int
	MaxIdleConnections int
}

func LoadDatabaseConfig() Database {
	maxConn, err := strconv.Atoi(getEnv("DB_MAX_CONNECTIONS", "50"))
	if err != nil || maxConn <= 0 {
		maxConn = 50
	}
	maxIdleConn, err := strconv.Atoi(getEnv("DB_MAX_IDLE_CONNECTIONS", "25"))
	if err != nil || maxIdleConn <= 0 {
		maxIdleConn = 25
	}
	if maxIdleConn > maxConn {
		maxIdleConn = maxConn
	}
	return Database{
		Host:               getEnv("DB_HOST", "localhost"),
		Port:               getEnv("DB_PORT", "3306"),
		User:               getEnv("DB_USER", "root"),
		Password:           getEnv("DB_PASSWORD", ""),
		Name:               getEnv("DB_NAME", "lingualoop"),
		TLS:                getEnv("DB_TLS", ""),
		MaxConnections:     maxConn,
		MaxIdleConnections: maxIdleConn,
	}
}
