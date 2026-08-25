package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	routercommon "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
)

type categoryStats struct {
	Before int
	After  int
}

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintf(
			os.Stderr,
			"Usage: %s <output.dat> <input1.dat> <input2.dat> [...]\n",
			os.Args[0],
		)
		os.Exit(1)
	}

	outputFile := os.Args[1]
	inputFiles := os.Args[2:]

	categories := make(map[string]*routercommon.GeoSite)
	stats := make(map[string]*categoryStats)

	for _, inputFile := range inputFiles {
		fmt.Printf("Reading: %s\n", inputFile)

		data, err := os.ReadFile(inputFile)
		if err != nil {
			fatal(fmt.Errorf("cannot read %s: %w", inputFile, err))
		}

		var list routercommon.GeoSiteList

		if err := proto.Unmarshal(data, &list); err != nil {
			fatal(fmt.Errorf("cannot parse %s: %w", inputFile, err))
		}

		fmt.Printf("Categories found: %d\n\n", len(list.Entry))

		for _, site := range list.Entry {
			if site == nil {
				continue
			}

			originalName := strings.TrimSpace(site.CountryCode)

			if originalName == "" {
				continue
			}

			// Categories are compared case-insensitively.
			key := strings.ToLower(originalName)

			// The resulting DAT always uses a predictable canonical name.
			canonicalName := strings.ToUpper(originalName)

			target, exists := categories[key]

			if !exists {
				target = &routercommon.GeoSite{
					CountryCode: canonicalName,
				}

				categories[key] = target
			}

			target.Domain = append(target.Domain, site.Domain...)

			if _, exists := stats[key]; !exists {
				stats[key] = &categoryStats{}
			}
		}
	}

	if len(categories) == 0 {
		fatal(fmt.Errorf("no categories found in input files"))
	}

	keys := make([]string, 0, len(categories))

	for key := range categories {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	output := &routercommon.GeoSiteList{}

	fmt.Println("Merging and deduplicating categories:")
	fmt.Println()

	totalBefore := 0
	totalAfter := 0

	for _, key := range keys {
		site := categories[key]

		stats[key].Before = len(site.Domain)

		unique := make(map[string]*routercommon.Domain)

		for _, domain := range site.Domain {
			if domain == nil {
				continue
			}

			raw, err := proto.MarshalOptions{
				Deterministic: true,
			}.Marshal(domain)

			if err != nil {
				fatal(fmt.Errorf(
					"cannot serialize rule in category %s: %w",
					site.CountryCode,
					err,
				))
			}

			// The complete protobuf representation is used as the key.
			// Therefore domain/full/keyword/regexp and attributes remain
			// semantically distinct.
			key := string(raw)

			if _, exists := unique[key]; !exists {
				unique[key] = domain
			}
		}

		site.Domain = make([]*routercommon.Domain, 0, len(unique))

		for _, domain := range unique {
			site.Domain = append(site.Domain, domain)
		}

		// Deterministic ordering makes builds reproducible.
		sort.SliceStable(site.Domain, func(i, j int) bool {
			left := site.Domain[i]
			right := site.Domain[j]

			if left.Type != right.Type {
				return left.Type < right.Type
			}

			if left.Value != right.Value {
				return left.Value < right.Value
			}

			leftRaw, _ := proto.MarshalOptions{
				Deterministic: true,
			}.Marshal(left)

			rightRaw, _ := proto.MarshalOptions{
				Deterministic: true,
			}.Marshal(right)

			return string(leftRaw) < string(rightRaw)
		})

		stats[key].After = len(site.Domain)

		totalBefore += stats[key].Before
		totalAfter += stats[key].After

		fmt.Printf(
			"%-35s %7d -> %7d  removed: %d\n",
			site.CountryCode,
			stats[key].Before,
			stats[key].After,
			stats[key].Before-stats[key].After,
		)

		output.Entry = append(output.Entry, site)
	}

	result, err := proto.MarshalOptions{
		Deterministic: true,
	}.Marshal(output)

	if err != nil {
		fatal(fmt.Errorf(
			"cannot serialize output geosite.dat: %w",
			err,
		))
	}

	if err := os.WriteFile(outputFile, result, 0644); err != nil {
		fatal(fmt.Errorf(
			"cannot write %s: %w",
			outputFile,
			err,
		))
	}

	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("GeoSite merge completed")
	fmt.Println("========================================")
	fmt.Printf("Output:             %s\n", outputFile)
	fmt.Printf("Categories:         %d\n", len(output.Entry))
	fmt.Printf("Rules before:       %d\n", totalBefore)
	fmt.Printf("Rules after:        %d\n", totalAfter)
	fmt.Printf("Duplicates removed: %d\n", totalBefore-totalAfter)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
	os.Exit(1)
}
