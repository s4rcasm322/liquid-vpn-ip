package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	routercommon "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintf(
			os.Stderr,
			"Usage: %s <input.dat> <output-dir> <CATEGORY=basename> [...]\n",
			os.Args[0],
		)
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputDir := os.Args[2]
	mappings := os.Args[3:]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fatal(fmt.Errorf("cannot read %s: %w", inputFile, err))
	}

	var list routercommon.GeoSiteList

	if err := proto.Unmarshal(data, &list); err != nil {
		fatal(fmt.Errorf("cannot parse %s: %w", inputFile, err))
	}

	sites := make(map[string]*routercommon.GeoSite, len(list.Entry))

	for _, site := range list.Entry {
		if site == nil {
			continue
		}

		sites[strings.ToUpper(site.CountryCode)] = site
	}

	for _, mapping := range mappings {
		category, basename, ok := strings.Cut(mapping, "=")

		if !ok {
			fatal(fmt.Errorf("invalid mapping %q, expected CATEGORY=basename", mapping))
		}

		key := strings.ToUpper(category)

		site, exists := sites[key]

		if !exists {
			fatal(fmt.Errorf("category %s not found in %s", key, inputFile))
		}

		// The mrs domain-behavior format only supports full and suffix
		// matches. Keyword and regex rules have no equivalent and are
		// dropped rather than silently mistranslated.
		lines := make(map[string]struct{})
		skipped := 0

		for _, domain := range site.Domain {
			if domain == nil {
				continue
			}

			switch domain.Type {
			case routercommon.Domain_Full:
				lines[domain.Value] = struct{}{}
			case routercommon.Domain_RootDomain:
				lines["+."+domain.Value] = struct{}{}
			default:
				skipped++
			}
		}

		if len(lines) == 0 {
			fatal(fmt.Errorf("category %s produced no mrs-compatible domain rules", key))
		}

		sorted := make([]string, 0, len(lines))

		for line := range lines {
			sorted = append(sorted, line)
		}

		sort.Strings(sorted)

		outputPath := outputDir + "/" + basename + ".txt"

		var builder strings.Builder

		for _, line := range sorted {
			builder.WriteString(line)
			builder.WriteByte('\n')
		}

		if err := os.WriteFile(outputPath, []byte(builder.String()), 0644); err != nil {
			fatal(fmt.Errorf("cannot write %s: %w", outputPath, err))
		}

		fmt.Printf(
			"%-20s -> %-40s rules: %6d  skipped (keyword/regex): %d\n",
			key,
			outputPath,
			len(sorted),
			skipped,
		)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
	os.Exit(1)
}
