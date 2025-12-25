package app

import "product-app/common/postgressql"

type ConfigurationManager struct {
	PostgreSqlConfig postgressql.Config
}

func NewConfigurationManager() *ConfigurationManager {
	postgressqlConfig := getPostgreSqlConfix()
	return &ConfigurationManager{postgressqlConfig}
}

func getPostgreSqlConfix() postgressql.Config {
	return postgressql.Config{
		Host:                  "localhost",
		Port:                  "6434",
		UserName:              "postgres",
		Password:              "postgres",
		DbName:                "productapp",
		MaxConnections:        "10",
		MaxConnectionIdleTime: "30s",
	}
}
