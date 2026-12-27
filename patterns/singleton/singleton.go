package singleton

type Config struct {
	AppName string
}

var instance = &Config{
	AppName: "bff",
}

func GetConfig() *Config {
	return instance
}