package main

import (
	"bufio"
	"flag"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
)

func main() {
	var appendMode bool
	flag.BoolVar(&appendMode, "a", false, "Append the value instead of replacing it")

	var ignorePath bool
	flag.BoolVar(&ignorePath, "ignore-path", false, "Ignore the path when considering what constitutes a duplicate")

	var noEncode bool
	flag.BoolVar(&noEncode, "no-encode", false, "Do not URL encode query values (keep them raw)")

	flag.Parse()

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
		if ignorePath {
			key = fmt.Sprintf("%s?%s", u.Hostname(), strings.Join(pp, "&"))
		}

		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = true

		qs := url.Values{}
		for param, vv := range u.Query() {
			if appendMode {
				qs.Set(param, vv[0]+flag.Arg(0))
			} else {
				qs.Set(param, flag.Arg(0))
			}
		}

		if noEncode {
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

