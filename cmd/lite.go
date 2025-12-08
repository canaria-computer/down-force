/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"log"

	"github.com/go-rod/rod"
	"github.com/spf13/cobra"
)

// liteCmd represents the lite command
var liteCmd = &cobra.Command{
	Use:   "lite",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("lite called")
		// PoC implementation
		targetURL := "https://www.google.com"
		fmt.Printf("Target URL: %s\n", targetURL)

		browser := rod.New().MustConnect()
		defer browser.MustClose()

		page := browser.MustPage(targetURL)
		page.MustWaitLoad()

		screenshotPath := "screenshot.png"
		page.MustScreenshot(screenshotPath)

		log.Printf("Screenshot saved to %s", screenshotPath)
	},
}

func init() {
	rootCmd.AddCommand(liteCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// liteCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// liteCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
