package config_test

import (
	"fmt"

	"github.com/soroworks/soroprobe/internal/config"
)

func ExampleParseLogLevel() {
	level, err := config.ParseLogLevel("info")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(level)
	// Output:
	// info
}
