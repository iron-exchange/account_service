package main

import (
	_ "account_service/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"account_service/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
