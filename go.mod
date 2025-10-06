module github.com/piger/tailscale-acl

go 1.24.0

toolchain go1.24.5

require (
	github.com/tailscale/hujson v0.0.0-20250605163823-992244df8c5a
	gopkg.in/yaml.v3 v3.0.1
	tailscale.com/client/tailscale/v2 v2.0.0-20250826152832-32bb577d17b3
	znkr.io/diff v0.0.0-20251003084247-f3070e3cce6e
)

require golang.org/x/oauth2 v0.30.0 // indirect
