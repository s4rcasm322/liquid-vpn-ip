package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	routercommon "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
)

type source struct {
	Name        string
	GeoIPPath   string
	GeoSitePath string
}

type dataset struct {
	Rules           map[string]struct{}
	Categories      map[string]struct{}
	RulesByCategory map[string]map[string]struct{}
	RawRules        int
}

type metrics struct {
	Name string

	GeoIPRaw           int
	GeoIPUnique        int
	GeoIPIncremental   int
	GeoIPExclusive     int
	GeoIPCategories    int
	GeoIPNewCategories int
	GeoIPExclusiveCats int

	GeoSiteRaw           int
	GeoSiteUnique        int
	GeoSiteIncremental   int
	GeoSiteExclusive     int
	GeoSiteCategories    int
	GeoSiteNewCategories int
	GeoSiteExclusiveCats int
}

type categoryGain struct {
	Category string
	Count    int
}

func main() {
	if len(os.Args) < 5 || (len(os.Args)-2)%3 != 0 {
		fmt.Fprintf(
			os.Stderr,
			"Usage: %s <report.md> <name> <geoip.dat> <geosite.dat> [<name> <geoip.dat> <geosite.dat> ...]\n",
			os.Args[0],
		)
		os.Exit(2)
	}

	reportPath := os.Args[1]

	var sources []source

	for i := 2; i < len(os.Args); i += 3 {
		sources = append(sources, source{
			Name:        os.Args[i],
			GeoIPPath:   os.Args[i+1],
			GeoSitePath: os.Args[i+2],
		})
	}

	geoipData := make([]dataset, len(sources))
	geositeData := make([]dataset, len(sources))

	for i, src := range sources {
		var err error

		geoipData[i], err = loadGeoIP(src.GeoIPPath)
		if err != nil {
			fatal(fmt.Errorf("%s GeoIP: %w", src.Name, err))
		}

		geositeData[i], err = loadGeoSite(src.GeoSitePath)
		if err != nil {
			fatal(fmt.Errorf("%s GeoSite: %w", src.Name, err))
		}
	}

	geoipRuleOwners := ownerCounts(geoipData, rulesOf)
	geositeRuleOwners := ownerCounts(geositeData, rulesOf)

	geoipCategoryOwners := ownerCounts(geoipData, categoriesOf)
	geositeCategoryOwners := ownerCounts(geositeData, categoriesOf)

	allGeoIPRules := unionSize(geoipData, rulesOf)
	allGeoSiteRules := unionSize(geositeData, rulesOf)

	allGeoIPCategories := unionSize(geoipData, categoriesOf)
	allGeoSiteCategories := unionSize(geositeData, categoriesOf)

	geoipSeenRules := make(map[string]struct{})
	geoipSeenCategories := make(map[string]struct{})

	geositeSeenRules := make(map[string]struct{})
	geositeSeenCategories := make(map[string]struct{})

	var rows []metrics
	geoipNewCategoryLists := make([][]string, len(sources))
	geositeNewCategoryLists := make([][]string, len(sources))
	geoipExclusiveCategoryLists := make([][]string, len(sources))
	geositeExclusiveCategoryLists := make([][]string, len(sources))
	geoipTopGains := make([][]categoryGain, len(sources))
	geositeTopGains := make([][]categoryGain, len(sources))

	for i, src := range sources {
		row := metrics{
			Name: src.Name,

			GeoIPRaw:           geoipData[i].RawRules,
			GeoIPUnique:        len(geoipData[i].Rules),
			GeoIPIncremental:   newCount(geoipData[i].Rules, geoipSeenRules),
			GeoIPExclusive:     exclusiveCount(geoipData[i].Rules, geoipRuleOwners),
			GeoIPCategories:    len(geoipData[i].Categories),
			GeoIPNewCategories: newCount(geoipData[i].Categories, geoipSeenCategories),
			GeoIPExclusiveCats: exclusiveCount(geoipData[i].Categories, geoipCategoryOwners),

			GeoSiteRaw:           geositeData[i].RawRules,
			GeoSiteUnique:        len(geositeData[i].Rules),
			GeoSiteIncremental:   newCount(geositeData[i].Rules, geositeSeenRules),
			GeoSiteExclusive:     exclusiveCount(geositeData[i].Rules, geositeRuleOwners),
			GeoSiteCategories:    len(geositeData[i].Categories),
			GeoSiteNewCategories: newCount(geositeData[i].Categories, geositeSeenCategories),
			GeoSiteExclusiveCats: exclusiveCount(geositeData[i].Categories, geositeCategoryOwners),
		}

		rows = append(rows, row)

		geoipNewCategoryLists[i] = sortedDifference(geoipData[i].Categories, geoipSeenCategories)
		geositeNewCategoryLists[i] = sortedDifference(geositeData[i].Categories, geositeSeenCategories)

		geoipExclusiveCategoryLists[i] = sortedExclusive(geoipData[i].Categories, geoipCategoryOwners)
		geositeExclusiveCategoryLists[i] = sortedExclusive(geositeData[i].Categories, geositeCategoryOwners)

		geoipTopGains[i] = categoryGains(geoipData[i], geoipSeenRules, 20)
		geositeTopGains[i] = categoryGains(geositeData[i], geositeSeenRules, 20)

		addAll(geoipSeenRules, geoipData[i].Rules)
		addAll(geoipSeenCategories, geoipData[i].Categories)

		addAll(geositeSeenRules, geositeData[i].Rules)
		addAll(geositeSeenCategories, geositeData[i].Categories)
	}

	var b strings.Builder

	b.WriteString("# Source contribution analysis\n\n")

	b.WriteString(
		"This report compares the exact rules contained in every configured upstream DAT. " +
			"Category names are normalized to uppercase for comparison. Domain rule type and attributes are preserved. " +
			"GeoIP comparison preserves category, inverse-match semantics and the exact CIDR protobuf value.\n\n",
	)

	fmt.Fprintf(
		&b,
		"Combined union: **%d GeoIP CIDRs** across **%d GeoIP categories**, and **%d GeoSite rules** across **%d GeoSite categories**.\n\n",
		allGeoIPRules,
		allGeoIPCategories,
		allGeoSiteRules,
		allGeoSiteCategories,
	)

	b.WriteString("## GeoIP contribution\n\n")
	b.WriteString("| Source | Raw CIDRs | Unique in source | New vs previous sources | Exclusive CIDRs | Categories | New categories | Exclusive categories |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|\n")

	for _, row := range rows {
		fmt.Fprintf(
			&b,
			"| %s | %d | %d | %d | %d | %d | %d | %d |\n",
			row.Name,
			row.GeoIPRaw,
			row.GeoIPUnique,
			row.GeoIPIncremental,
			row.GeoIPExclusive,
			row.GeoIPCategories,
			row.GeoIPNewCategories,
			row.GeoIPExclusiveCats,
		)
	}

	b.WriteString("\n## GeoSite contribution\n\n")
	b.WriteString("| Source | Raw rules | Unique in source | New vs previous sources | Exclusive rules | Categories | New categories | Exclusive categories |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|\n")

	for _, row := range rows {
		fmt.Fprintf(
			&b,
			"| %s | %d | %d | %d | %d | %d | %d | %d |\n",
			row.Name,
			row.GeoSiteRaw,
			row.GeoSiteUnique,
			row.GeoSiteIncremental,
			row.GeoSiteExclusive,
			row.GeoSiteCategories,
			row.GeoSiteNewCategories,
			row.GeoSiteExclusiveCats,
		)
	}

	b.WriteString("\n## New categories by source\n\n")
	writeCategorySection(&b, "GeoIP", sources, geoipNewCategoryLists)
	writeCategorySection(&b, "GeoSite", sources, geositeNewCategoryLists)

	b.WriteString("\n## Exclusive categories by source\n\n")
	writeCategorySection(&b, "GeoIP", sources, geoipExclusiveCategoryLists)
	writeCategorySection(&b, "GeoSite", sources, geositeExclusiveCategoryLists)

	b.WriteString("\n## Top incremental categories\n\n")
	b.WriteString(
		"These tables show where each source adds the most exact rules beyond all sources listed before it. " +
			"Only the top 20 categories with a positive contribution are shown.\n\n",
	)

	writeGainSection(&b, "GeoIP", sources, geoipTopGains)
	writeGainSection(&b, "GeoSite", sources, geositeTopGains)

	b.WriteString("\n## How to read this report\n\n")
	b.WriteString("- **Raw**: every rule physically stored in that upstream file.\n")
	b.WriteString("- **Unique in source**: duplicates inside that single source removed.\n")
	b.WriteString("- **New vs previous sources**: rules/categories this source adds after all sources above it in the table. This measures the practical marginal gain in the configured merge order.\n")
	b.WriteString("- **Exclusive**: rules/categories that exist in exactly one configured source. This metric is independent of source order.\n")
	b.WriteString("- **Top incremental categories**: categories where a source contributes the most rules not already present in earlier sources.\n")
	b.WriteString("- A source can have few exclusive rules and still be useful by independently corroborating rules that other sources also contain.\n")

	if err := os.WriteFile(reportPath, []byte(b.String()), 0644); err != nil {
		fatal(fmt.Errorf("cannot write report: %w", err))
	}

	fmt.Print(b.String())
}

func writeCategorySection(b *strings.Builder, dataType string, sources []source, lists [][]string) {
	fmt.Fprintf(b, "### %s\n\n", dataType)

	for i, src := range sources {
		fmt.Fprintf(b, "#### %s\n\n", src.Name)

		if len(lists[i]) == 0 {
			b.WriteString("_None._\n\n")
			continue
		}

		for _, category := range lists[i] {
			fmt.Fprintf(b, "- `%s`\n", category)
		}

		b.WriteString("\n")
	}
}

func writeGainSection(b *strings.Builder, dataType string, sources []source, gains [][]categoryGain) {
	fmt.Fprintf(b, "### %s\n\n", dataType)

	for i, src := range sources {
		fmt.Fprintf(b, "#### %s\n\n", src.Name)

		if len(gains[i]) == 0 {
			b.WriteString("_No incremental rules._\n\n")
			continue
		}

		b.WriteString("| Category | New rules |\n")
		b.WriteString("|---|---:|\n")

		for _, gain := range gains[i] {
			fmt.Fprintf(b, "| `%s` | %d |\n", gain.Category, gain.Count)
		}

		b.WriteString("\n")
	}
}

func loadGeoSite(path string) (dataset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return dataset{}, err
	}

	var list routercommon.GeoSiteList

	if err := proto.Unmarshal(data, &list); err != nil {
		return dataset{}, err
	}

	out := dataset{
		Rules:           make(map[string]struct{}),
		Categories:      make(map[string]struct{}),
		RulesByCategory: make(map[string]map[string]struct{}),
	}

	for _, entry := range list.Entry {
		if entry == nil {
			continue
		}

		category := strings.ToUpper(strings.TrimSpace(entry.CountryCode))
		if category == "" {
			continue
		}

		out.Categories[category] = struct{}{}

		if _, exists := out.RulesByCategory[category]; !exists {
			out.RulesByCategory[category] = make(map[string]struct{})
		}

		for _, rule := range entry.Domain {
			if rule == nil {
				continue
			}

			raw, err := proto.MarshalOptions{
				Deterministic: true,
			}.Marshal(rule)

			if err != nil {
				return dataset{}, err
			}

			out.RawRules++

			key := category + "\x00" + string(raw)
			out.Rules[key] = struct{}{}
			out.RulesByCategory[category][key] = struct{}{}
		}
	}

	return out, nil
}

func loadGeoIP(path string) (dataset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return dataset{}, err
	}

	var list routercommon.GeoIPList

	if err := proto.Unmarshal(data, &list); err != nil {
		return dataset{}, err
	}

	out := dataset{
		Rules:           make(map[string]struct{}),
		Categories:      make(map[string]struct{}),
		RulesByCategory: make(map[string]map[string]struct{}),
	}

	for _, entry := range list.Entry {
		if entry == nil {
			continue
		}

		category := strings.ToUpper(strings.TrimSpace(entry.CountryCode))
		if category == "" {
			continue
		}

		out.Categories[category] = struct{}{}

		if _, exists := out.RulesByCategory[category]; !exists {
			out.RulesByCategory[category] = make(map[string]struct{})
		}

		inverse := "0"
		if entry.InverseMatch {
			inverse = "1"
		}

		for _, cidr := range entry.Cidr {
			if cidr == nil {
				continue
			}

			raw, err := proto.MarshalOptions{
				Deterministic: true,
			}.Marshal(cidr)

			if err != nil {
				return dataset{}, err
			}

			out.RawRules++

			key := category + "\x00" + inverse + "\x00" + string(raw)
			out.Rules[key] = struct{}{}
			out.RulesByCategory[category][key] = struct{}{}
		}
	}

	return out, nil
}

func rulesOf(d dataset) map[string]struct{} {
	return d.Rules
}

func categoriesOf(d dataset) map[string]struct{} {
	return d.Categories
}

func ownerCounts(items []dataset, getSet func(dataset) map[string]struct{}) map[string]int {
	counts := make(map[string]int)

	for _, item := range items {
		for key := range getSet(item) {
			counts[key]++
		}
	}

	return counts
}

func unionSize(items []dataset, getSet func(dataset) map[string]struct{}) int {
	union := make(map[string]struct{})

	for _, item := range items {
		addAll(union, getSet(item))
	}

	return len(union)
}

func newCount(current map[string]struct{}, seen map[string]struct{}) int {
	count := 0

	for key := range current {
		if _, exists := seen[key]; !exists {
			count++
		}
	}

	return count
}

func exclusiveCount(current map[string]struct{}, owners map[string]int) int {
	count := 0

	for key := range current {
		if owners[key] == 1 {
			count++
		}
	}

	return count
}

func sortedDifference(current map[string]struct{}, seen map[string]struct{}) []string {
	var out []string

	for key := range current {
		if _, exists := seen[key]; !exists {
			out = append(out, key)
		}
	}

	sort.Strings(out)
	return out
}

func sortedExclusive(current map[string]struct{}, owners map[string]int) []string {
	var out []string

	for key := range current {
		if owners[key] == 1 {
			out = append(out, key)
		}
	}

	sort.Strings(out)
	return out
}

func categoryGains(current dataset, seen map[string]struct{}, limit int) []categoryGain {
	var gains []categoryGain

	for category, rules := range current.RulesByCategory {
		count := 0

		for key := range rules {
			if _, exists := seen[key]; !exists {
				count++
			}
		}

		if count > 0 {
			gains = append(gains, categoryGain{
				Category: category,
				Count:    count,
			})
		}
	}

	sort.Slice(gains, func(i, j int) bool {
		if gains[i].Count != gains[j].Count {
			return gains[i].Count > gains[j].Count
		}

		return gains[i].Category < gains[j].Category
	})

	if limit > 0 && len(gains) > limit {
		gains = gains[:limit]
	}

	return gains
}

func addAll(dst map[string]struct{}, src map[string]struct{}) {
	for key := range src {
		dst[key] = struct{}{}
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
	os.Exit(1)
}
