module github.com/janmz/churchtools-utilities

go 1.25.0

// The TypeScript package (incl. node_modules with third-party Go files).
ignore ./ts

require (
	github.com/janmz/sconfig/v3 v3.1.1
	github.com/spf13/cobra v1.10.2
	golang.org/x/sys v0.44.0
	golang.org/x/term v0.28.0
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/nicksnyder/go-i18n/v2 v2.6.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	golang.org/x/text v0.41.0 // indirect
)
