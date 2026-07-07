package parse

import (
	"strings"

	crossplane "github.com/nginxinc/nginx-go-crossplane"
)

func ListenParse(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

func ServerNameParse(args []string) []string {
	if len(args) > 0 {
		return args
	}
	return nil
}

func LocationParse(Directive *crossplane.Directive) (string, string, int) {
	context := strings.Join(Directive.Args, " ")
	var proxyPass string
	var line int
	for _, locationDirective := range Directive.Block {
		if locationDirective.Directive == "proxy_pass" {
			proxyPass, line = ProxyPassParse(locationDirective)
		} else if locationDirective.Directive == "alias" {
			proxyPass, line = AliasParse(locationDirective)
		} else if locationDirective.Directive == "try_files" {
			proxyPass, line = TryFilesParse(locationDirective)
		} else if locationDirective.Directive == "root" {
			proxyPass, line = RootParse(locationDirective)
		}
	}
	return context, proxyPass, line
}

func ProxyPassParse(locationDirective *crossplane.Directive) (string, int) {
	if len(locationDirective.Args) > 0 {
		return locationDirective.Args[0], locationDirective.Line
	}
	return "", 0
}

func AliasParse(locationDirective *crossplane.Directive) (string, int) {
	if len(locationDirective.Args) > 0 {
		return locationDirective.Args[0], locationDirective.Line
	}
	return "", 0
}

func TryFilesParse(locationDirective *crossplane.Directive) (string, int) {
	if len(locationDirective.Args) > 0 {
		return strings.Join(locationDirective.Args, " "), locationDirective.Line
	}
	return "", 0
}

func RootParse(locationDirective *crossplane.Directive) (string, int) {
	if len(locationDirective.Args) > 0 {
		return strings.Join(locationDirective.Args, " "), locationDirective.Line
	}
	return "", 0
}
