package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/piger/tailscale-acl/internal/config"
	"github.com/tailscale/hujson"
	"tailscale.com/client/tailscale/v2"
	"znkr.io/diff/textdiff"
)

var (
	flagPreview = flag.Bool("preview", true, "Preview (diff) the changes to the ACL")
	flagCommit  = flag.Bool("commit", false, "Commit the ACL changes")
	flagConfig  = flag.String("config", "", "Path to a configuration file")
)

func diff(old, new string) string {
	return textdiff.Unified(old, new, textdiff.IndentHeuristic())
}

func readACLFile(filename string) (string, error) {
	b, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("reading ACL file: %w", err)
	}

	bf, err := hujson.Format(b)
	if err != nil {
		return "", fmt.Errorf("formatting ACL as HuJSON: %w", err)
	}

	return string(bf), nil
}

// getClient returns a Tailscale client, using OAuth authentication if configured.
func getClient(config *config.Config) *tailscale.Client {
	if config.OAuthClientID != "" && config.OAuthClientSecret != "" {
		return &tailscale.Client{
			Tailnet: config.Tailnet,
			HTTP: tailscale.OAuthConfig{
				ClientID:     config.OAuthClientID,
				ClientSecret: config.OAuthClientSecret,
				Scopes:       []string{"policy_file", "policy_file:read"},
			}.HTTPClient(),
		}
	}

	return &tailscale.Client{
		Tailnet: config.Tailnet,
		APIKey:  config.APIKey,
	}
}

func run(cfg *config.Config, policyFilename string) error {
	newACL, err := readACLFile(policyFilename)
	if err != nil {
		return err
	}

	ctx := context.Background()
	client := getClient(cfg)
	policyFile := client.PolicyFile()

	rawACL, err := policyFile.Raw(ctx)
	if err != nil {
		return err
	}

	diffo := diff(rawACL.HuJSON, newACL)
	if diffo == "" {
		fmt.Println("ACL unchanged")
		return nil
	}

	if *flagPreview {
		fmt.Println(diffo)
	}

	if *flagCommit {
		if err := policyFile.Validate(ctx, newACL); err != nil {
			return fmt.Errorf("invalid ACL: %w", err)
		}

		if err := policyFile.Set(ctx, newACL, rawACL.ETag); err != nil {
			return fmt.Errorf("error setting ACL: %w", err)
		}
	}

	return nil
}

func usage() {
	fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [options] <filename>\n", os.Args[0])
	flag.PrintDefaults()
}

func main() {
	flag.Usage = usage
	flag.Parse()

	policyFilename := flag.Arg(0)
	if policyFilename == "" {
		usage()
		os.Exit(1)
	}

	var (
		conf *config.Config
		err  error
	)
	if *flagConfig != "" {
		conf, err = config.NewFromFile(*flagConfig)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
			os.Exit(1)
		}
	} else {
		conf = config.New()
	}

	if err := run(conf, policyFilename); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
		os.Exit(1)
	}
}
