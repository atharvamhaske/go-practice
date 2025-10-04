package config

type DBConfig struct {
	HOST string
	PORT int
}

type RedisConfig struct {
	Address string
	DB      int
}
