package main

import (
	"fmt"
	"net"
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

	var list routercommon.GeoIPList

	if err := proto.Unmarshal(data, &list); err != nil {
		fatal(fmt.Errorf("cannot parse %s: %w", inputFile, err))
	}

	entries := make(map[string]*routercommon.GeoIP, len(list.Entry))

	for _, entry := range list.Entry {
		if entry == nil {
			continue
		}

		entries[strings.ToUpper(entry.CountryCode)] = entry
	}

	for _, mapping := range mappings {
		category, basename, ok := strings.Cut(mapping, "=")

		if !ok {
			fatal(fmt.Errorf("invalid mapping %q, expected CATEGORY=basename", mapping))
		}

		key := strings.ToUpper(category)

		entry, exists := entries[key]

		if !exists {
			fatal(fmt.Errorf("category %s not found in %s", key, inputFile))
		}

		// An inverse-match entry means "everything except these CIDRs",
		// which a plain ipcidr list cannot represent.
		if entry.InverseMatch {
			fatal(fmt.Errorf(
				"category %s is an inverse-match entry, not representable as a plain ipcidr list",
				key,
			))
		}

		lines := make(map[string]struct{}, len(entry.Cidr))

		for _, cidr := range entry.Cidr {
			if cidr == nil {
				continue
			}

			ip := net.IP(cidr.Ip)

			if ip == nil {
				continue
			}

			lines[fmt.Sprintf("%s/%d", ip.String(), cidr.Prefix)] = struct{}{}
		}

		if len(lines) == 0 {
			fatal(fmt.Errorf("category %s produced no CIDR rules", key))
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
			"%-20s -> %-40s cidrs: %6d\n",
			key,
			outputPath,
			len(sorted),
		)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
	os.Exit(1)
}
