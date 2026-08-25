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
		printUsage()
		os.Exit(2)
	}

	dataType := strings.ToLower(strings.TrimSpace(os.Args[1]))
	fileName := os.Args[2]
	required := os.Args[3:]

	switch dataType {
	case "geosite":
		validateGeoSite(fileName, required)
	case "geoip":
		validateGeoIP(fileName, required)
	default:
		fmt.Fprintf(os.Stderr, "ERROR: unknown data type %q\n\n", dataType)
		printUsage()
		os.Exit(2)
	}
}

func validateGeoSite(fileName string, required []string) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		fatal(fmt.Errorf("cannot read %s: %w", fileName, err))
	}

	var list routercommon.GeoSiteList

	if err := proto.Unmarshal(data, &list); err != nil {
		fatal(fmt.Errorf(
			"cannot parse %s as GeoSiteList: %w",
			fileName,
			err,
		))
	}

	available := make(map[string]int)

	for _, entry := range list.Entry {
		if entry == nil {
			continue
		}

		name := normalize(entry.CountryCode)

		if name == "" {
			continue
		}

		available[name] += len(entry.Domain)
	}

	fmt.Println("========================================")
	fmt.Println("GeoSite validation")
	fmt.Println("========================================")
	fmt.Printf("File:               %s\n", fileName)
	fmt.Printf("Total categories:   %d\n", len(available))
	fmt.Printf("Required categories:%d\n", len(required))
	fmt.Println()

	missing := make([]string, 0)
	empty := make([]string, 0)

	for _, requested := range required {
		name := normalize(requested)

		count, exists := available[name]

		switch {
		case !exists:
			fmt.Printf("[MISSING] %-30s\n", requested)
			missing = append(missing, requested)

		case count == 0:
			fmt.Printf("[EMPTY]   %-30s 0 rules\n", requested)
			empty = append(empty, requested)

		default:
			fmt.Printf("[OK]      %-30s %d rules\n", requested, count)
		}
	}

	fmt.Println()
	fmt.Println("----------------------------------------")
	fmt.Printf("Required: %d\n", len(required))
	fmt.Printf("Missing:  %d\n", len(missing))
	fmt.Printf("Empty:    %d\n", len(empty))
	fmt.Println("----------------------------------------")

	if len(missing) > 0 || len(empty) > 0 {
		if len(missing) > 0 {
			sort.Strings(missing)

			fmt.Println()
			fmt.Println("Missing GeoSite categories:")

			for _, name := range missing {
				fmt.Printf("  - geosite:%s\n", name)
			}
		}

		if len(empty) > 0 {
			sort.Strings(empty)

			fmt.Println()
			fmt.Println("Empty GeoSite categories:")

			for _, name := range empty {
				fmt.Printf("  - geosite:%s\n", name)
			}
		}

		fmt.Println()
		fatal(fmt.Errorf("GeoSite validation failed"))
	}

	fmt.Println()
	fmt.Println("GeoSite validation passed.")
}

func validateGeoIP(fileName string, required []string) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		fatal(fmt.Errorf("cannot read %s: %w", fileName, err))
	}

	var list routercommon.GeoIPList

	if err := proto.Unmarshal(data, &list); err != nil {
		fatal(fmt.Errorf(
			"cannot parse %s as GeoIPList: %w",
			fileName,
			err,
		))
	}

	available := make(map[string]int)

	for _, entry := range list.Entry {
		if entry == nil {
			continue
		}

		name := normalize(entry.CountryCode)

		if name == "" {
			continue
		}

		available[name] += len(entry.Cidr)
	}

	fmt.Println("========================================")
	fmt.Println("GeoIP validation")
	fmt.Println("========================================")
	fmt.Printf("File:               %s\n", fileName)
	fmt.Printf("Total categories:   %d\n", len(available))
	fmt.Printf("Required categories:%d\n", len(required))
	fmt.Println()

	missing := make([]string, 0)
	empty := make([]string, 0)

	for _, requested := range required {
		name := normalize(requested)

		count, exists := available[name]

		switch {
		case !exists:
			fmt.Printf("[MISSING] %-30s\n", requested)
			missing = append(missing, requested)

		case count == 0:
			fmt.Printf("[EMPTY]   %-30s 0 CIDRs\n", requested)
			empty = append(empty, requested)

		default:
			fmt.Printf("[OK]      %-30s %d CIDRs\n", requested, count)
		}
	}

	fmt.Println()
	fmt.Println("----------------------------------------")
	fmt.Printf("Required: %d\n", len(required))
	fmt.Printf("Missing:  %d\n", len(missing))
	fmt.Printf("Empty:    %d\n", len(empty))
	fmt.Println("----------------------------------------")

	if len(missing) > 0 || len(empty) > 0 {
		if len(missing) > 0 {
			sort.Strings(missing)

			fmt.Println()
			fmt.Println("Missing GeoIP categories:")

			for _, name := range missing {
				fmt.Printf("  - geoip:%s\n", name)
			}
		}

		if len(empty) > 0 {
			sort.Strings(empty)

			fmt.Println()
			fmt.Println("Empty GeoIP categories:")

			for _, name := range empty {
				fmt.Printf("  - geoip:%s\n", name)
			}
		}

		fmt.Println()
		fatal(fmt.Errorf("GeoIP validation failed"))
	}

	fmt.Println()
	fmt.Println("GeoIP validation passed.")
}

func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
	os.Exit(1)
}

func printUsage() {
	fmt.Fprintf(
		os.Stderr,
		"Usage:\n"+
			"  %s geosite <geosite.dat> <CATEGORY> [CATEGORY...]\n"+
			"  %s geoip   <geoip.dat>   <CATEGORY> [CATEGORY...]\n",
		os.Args[0],
		os.Args[0],
	)
}