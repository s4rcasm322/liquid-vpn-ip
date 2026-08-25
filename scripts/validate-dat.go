package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	routercommon "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
)

type categoryInfo struct {
	StoredName string
	Count      int
}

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
		fmt.Fprintf(
			os.Stderr,
			"ERROR: unknown data type %q\n\n",
			dataType,
		)

		printUsage()
		os.Exit(2)
	}
}

func validateGeoSite(fileName string, required []string) {
	data, err := os.ReadFile(fileName)

	if err != nil {
		fatal(fmt.Errorf(
			"cannot read %s: %w",
			fileName,
			err,
		))
	}

	var list routercommon.GeoSiteList

	if err := proto.Unmarshal(data, &list); err != nil {
		fatal(fmt.Errorf(
			"cannot parse %s as GeoSiteList: %w",
			fileName,
			err,
		))
	}

	available := make(map[string]*categoryInfo)

	for _, entry := range list.Entry {
		if entry == nil {
			continue
		}

		storedName := strings.TrimSpace(entry.CountryCode)

		if storedName == "" {
			continue
		}

		key := normalize(storedName)

		info, exists := available[key]

		if !exists {
			info = &categoryInfo{
				StoredName: storedName,
			}

			available[key] = info
		}

		info.Count += len(entry.Domain)
	}

	fmt.Println("========================================")
	fmt.Println("GeoSite validation")
	fmt.Println("========================================")
	fmt.Printf("File:                %s\n", fileName)
	fmt.Printf("Total categories:    %d\n", len(available))
	fmt.Printf("Required categories: %d\n", len(required))
	fmt.Println()

	missing := make([]string, 0)
	empty := make([]string, 0)
	caseMismatch := make([]string, 0)

	for _, requested := range required {
		requested = strings.TrimSpace(requested)

		key := normalize(requested)

		info, exists := available[key]

		switch {
		case !exists:
			fmt.Printf(
				"[MISSING] %-35s\n",
				requested,
			)

			missing = append(missing, requested)

		case info.Count == 0:
			fmt.Printf(
				"[EMPTY]   %-35s stored=%-35s rules=0\n",
				requested,
				info.StoredName,
			)

			empty = append(empty, requested)

		case info.StoredName != requested:
			fmt.Printf(
				"[CASE]    %-35s stored=%-35s rules=%d\n",
				requested,
				info.StoredName,
				info.Count,
			)

			caseMismatch = append(
				caseMismatch,
				fmt.Sprintf(
					"%s -> %s",
					requested,
					info.StoredName,
				),
			)

		default:
			fmt.Printf(
				"[OK]      %-35s rules=%d\n",
				requested,
				info.Count,
			)
		}
	}

	printSummary(
		"GeoSite",
		required,
		missing,
		empty,
		caseMismatch,
	)

	if len(missing) > 0 ||
		len(empty) > 0 ||
		len(caseMismatch) > 0 {

		fatal(fmt.Errorf("GeoSite validation failed"))
	}

	fmt.Println()
	fmt.Println("GeoSite validation passed.")
}

func validateGeoIP(fileName string, required []string) {
	data, err := os.ReadFile(fileName)

	if err != nil {
		fatal(fmt.Errorf(
			"cannot read %s: %w",
			fileName,
			err,
		))
	}

	var list routercommon.GeoIPList

	if err := proto.Unmarshal(data, &list); err != nil {
		fatal(fmt.Errorf(
			"cannot parse %s as GeoIPList: %w",
			fileName,
			err,
		))
	}

	available := make(map[string]*categoryInfo)

	for _, entry := range list.Entry {
		if entry == nil {
			continue
		}

		storedName := strings.TrimSpace(entry.CountryCode)

		if storedName == "" {
			continue
		}

		key := normalize(storedName)

		info, exists := available[key]

		if !exists {
			info = &categoryInfo{
				StoredName: storedName,
			}

			available[key] = info
		}

		info.Count += len(entry.Cidr)
	}

	fmt.Println("========================================")
	fmt.Println("GeoIP validation")
	fmt.Println("========================================")
	fmt.Printf("File:                %s\n", fileName)
	fmt.Printf("Total categories:    %d\n", len(available))
	fmt.Printf("Required categories: %d\n", len(required))
	fmt.Println()

	missing := make([]string, 0)
	empty := make([]string, 0)
	caseMismatch := make([]string, 0)

	for _, requested := range required {
		requested = strings.TrimSpace(requested)

		key := normalize(requested)

		info, exists := available[key]

		switch {
		case !exists:
			fmt.Printf(
				"[MISSING] %-35s\n",
				requested,
			)

			missing = append(missing, requested)

		case info.Count == 0:
			fmt.Printf(
				"[EMPTY]   %-35s stored=%-35s CIDRs=0\n",
				requested,
				info.StoredName,
			)

			empty = append(empty, requested)

		case info.StoredName != requested:
			fmt.Printf(
				"[CASE]    %-35s stored=%-35s CIDRs=%d\n",
				requested,
				info.StoredName,
				info.Count,
			)

			caseMismatch = append(
				caseMismatch,
				fmt.Sprintf(
					"%s -> %s",
					requested,
					info.StoredName,
				),
			)

		default:
			fmt.Printf(
				"[OK]      %-35s CIDRs=%d\n",
				requested,
				info.Count,
			)
		}
	}

	printSummary(
		"GeoIP",
		required,
		missing,
		empty,
		caseMismatch,
	)

	if len(missing) > 0 ||
		len(empty) > 0 ||
		len(caseMismatch) > 0 {

		fatal(fmt.Errorf("GeoIP validation failed"))
	}

	fmt.Println()
	fmt.Println("GeoIP validation passed.")
}

func printSummary(
	dataType string,
	required []string,
	missing []string,
	empty []string,
	caseMismatch []string,
) {
	fmt.Println()
	fmt.Println("----------------------------------------")
	fmt.Printf("Required:      %d\n", len(required))
	fmt.Printf("Missing:       %d\n", len(missing))
	fmt.Printf("Empty:         %d\n", len(empty))
	fmt.Printf("Case mismatch: %d\n", len(caseMismatch))
	fmt.Println("----------------------------------------")

	if len(missing) > 0 {
		sort.Strings(missing)

		fmt.Println()
		fmt.Printf("Missing %s categories:\n", dataType)

		for _, name := range missing {
			fmt.Printf("  - %s\n", name)
		}
	}

	if len(empty) > 0 {
		sort.Strings(empty)

		fmt.Println()
		fmt.Printf("Empty %s categories:\n", dataType)

		for _, name := range empty {
			fmt.Printf("  - %s\n", name)
		}
	}

	if len(caseMismatch) > 0 {
		sort.Strings(caseMismatch)

		fmt.Println()
		fmt.Printf("%s category case mismatches:\n", dataType)

		for _, value := range caseMismatch {
			fmt.Printf("  - %s\n", value)
		}
	}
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
