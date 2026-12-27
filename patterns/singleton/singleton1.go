package singleton

import "sync"


var (
	instance1 *Config
	once sync.Once
)

func GetInstance() *Config {
	once.Do(func() {
		instance1 = &Config{
			AppName: "bff",
		}
	})

	return instance1
}