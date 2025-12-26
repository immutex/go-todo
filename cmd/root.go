package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple CLI TODO tracker written in Go",
	Long:  "Manage daily tasks efficiently straight from your terminal.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1) // quit application
	}
}

func init() {
	cobra.OnInitialize(initConfig)
}

func initConfig() {
	viper.SetConfigType(in string)("toods")
	viper.SetConfigType("json")
}
