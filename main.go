package main

import (
	"StockManagementServer/cmd"
	"StockManagementServer/internal/config"
)

func main() {
	config.InitEnv()
	cmd.Execute()
}
