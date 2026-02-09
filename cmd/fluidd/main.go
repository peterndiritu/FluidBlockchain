package main

import (
    "fmt"
    "github.com/<user>/fluid-blockchain/app"
    "github.com/cosmos/cosmos-sdk/server"
)

func main() {
    fmt.Println("Starting Fluid blockchain node...")
    server.StartCmd(app.NewApp)
}
