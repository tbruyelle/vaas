package main

import (
	"fmt"
	"os"

	svrcmd "github.com/cosmos/cosmos-sdk/server/cmd"

	app "github.com/allinbits/vaas/app/consumer"
	"github.com/allinbits/vaas/app/consumer/cmd"
	appparams "github.com/allinbits/vaas/app/params"
)

func main() {
	appparams.SetAddressPrefixes(appparams.Bech32MainPrefix)
	rootCmd := cmd.NewRootCmd()
	if err := svrcmd.Execute(rootCmd, "", app.DefaultNodeHome); err != nil {
		fmt.Fprintln(rootCmd.OutOrStderr(), err)
		os.Exit(1)
	}
}
