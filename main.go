package main

import "github.com/alendavid/rinha2024/cmd"

func main() {
	if err := cmd.Execute(); err != nil {
		panic(err)
	}
}
