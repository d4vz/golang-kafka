package config

type Config struct {
	ApplicationName string      `mapstructure:"application_name"`
	Port            string      `mapstructure:"port"`
	DatabaseURL     string      `mapstructure:"database_url"`
	Kafka           KafkaConfig `mapstructure:"kafka"`
	Inventory       HttpConfig  `mapstructure:"inventory"`
}

type KafkaConfig struct {
	Brokers      []string `mapstructure:"brokers"`
	GroupID      string   `mapstructure:"group_id"`
	DefaultTopic string   `mapstructure:"default_topic"`
}

type HttpConfig struct {
	URL string `mapstructure:"url"`
}
