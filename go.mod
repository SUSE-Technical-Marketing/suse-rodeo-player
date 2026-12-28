module github.com/SUSE-Technical-Marketing/suse-rodeo-player

go 1.27

// Some npm packages bring Go code of their own.
ignore ./web/node_modules

require (
	github.com/coder/websocket v1.8.17
	github.com/creack/pty v1.1.24
	github.com/dlclark/regexp2 v1.12.0
	go.yaml.in/yaml/v3 v3.0.6
)
