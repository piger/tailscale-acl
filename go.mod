module github.com/piger/tailscale-acl

go 1.24.0

toolchain go1.24.5

require (
	github.com/tailscale/hujson v0.0.0-20250605163823-992244df8c5a
	gopkg.in/yaml.v3 v3.0.1
	tailscale.com/client/tailscale/v2 v2.7.0
	znkr.io/diff v1.0.0-beta.4
)

require golang.org/x/oauth2 v0.34.0 // indirect
