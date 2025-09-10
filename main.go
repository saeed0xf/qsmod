package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/projectdiscovery/goflags"
)

type Options struct {
	Append     bool
	IgnorePath bool
	NoEncode   bool
}

func main() {
	options := &Options{}
	
	// Check for help first
	for _, arg := range os.Args[1:] {
		if arg == "-h" || arg == "-help" || arg == "--help" {
			showHelp()
			return
		}
	}
	
	// Custom parsing to handle flags after value
	args := os.Args[1:]
	value := ""
	flagArgs := []string{}
	
	// Find the first non-flag argument as the value
	for i, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			value = arg
			// Everything except this position becomes flag args
			flagArgs = append(args[:i], args[i+1:]...)
			break
		}
	}
	
	if value == "" {
		fmt.Fprintf(os.Stderr, "Error: exactly one value argument is required\n")
		showUsage()
		os.Exit(1)
	}

	flagSet := goflags.NewFlagSet()
	flagSet.SetDescription("A tool for modifying query parameters in URLs from stdin")

	flagSet.BoolVarP(&options.Append, "append", "a", false, "Append the value instead of replacing it")
	flagSet.BoolVar(&options.IgnorePath, "ignore-path", false, "Ignore the path when considering what constitutes a duplicate")
	flagSet.BoolVar(&options.NoEncode, "no-encode", false, "Do not URL encode query values (keep them raw)")

	if err := flagSet.Parse(flagArgs...); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
		os.Exit(1)
	}
	
	runQSMod(options, value)
}

func showHelp() {
	fmt.Println("A tool for modifying query parameters in URLs from stdin")
	fmt.Println()
	showUsage()
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("   -a, -append     Append the value instead of replacing it")
	fmt.Println("   -ignore-path    Ignore the path when considering what constitutes a duplicate")
	fmt.Println("   -no-encode      Do not URL encode query values (keep them raw)")
	fmt.Println("   -h              Show this help message")
}

func showUsage() {
	fmt.Fprintf(os.Stderr, "Usage: qsmod [flags] <value> or qsmod <value> [flags]\n")
}

func runQSMod(options *Options, value string) {

	seen := make(map[string]bool)

	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		u, err := url.Parse(sc.Text())
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to parse url %s [%s]\n", sc.Text(), err)
			continue
		}

		// Collect query parameter names for uniqueness
		pp := make([]string, 0)
		for p := range u.Query() {
			pp = append(pp, p)
		}
		sort.Strings(pp)

		key := fmt.Sprintf("%s%s?%s", u.Hostname(), u.EscapedPath(), strings.Join(pp, "&"))
		if options.IgnorePath {
			key = fmt.Sprintf("%s?%s", u.Hostname(), strings.Join(pp, "&"))
		}

		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = true

		qs := url.Values{}
		for param, vv := range u.Query() {
			if options.Append {
				qs.Set(param, vv[0]+value)
			} else {
				qs.Set(param, value)
			}
		}

		if options.NoEncode {
			// Build query string manually without encoding
			rawParts := []string{}
			for param, vals := range qs {
				for _, v := range vals {
					rawParts = append(rawParts, fmt.Sprintf("%s=%s", param, v))
				}
			}
			u.RawQuery = strings.Join(rawParts, "&")
		} else {
			u.RawQuery = qs.Encode()
		}

		fmt.Printf("%s\n", u)
	}
}

