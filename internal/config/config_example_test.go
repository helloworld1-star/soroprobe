package config_test

import "fmt"
import "github.com/soroworks/soroprobe/internal/config"


func ExampleParseLogLevel() {
	level, err := config.ParseLogLevel("info")
	if err != nil {
		fmt.Println("error")
		return
	}
	fmt.Println(level)
	// Output:
	// info
}
