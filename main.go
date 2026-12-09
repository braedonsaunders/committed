package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"most-active-github-users-counter/output"
	"most-active-github-users-counter/top"
)

type arrayFlags []string

func (i *arrayFlags) String() string {
	return "my string representation"
}

func (i *arrayFlags) Set(value string) error {
	*i = append(*i, value)
	return nil
}

var locations arrayFlags
var excludeLocations arrayFlags
var presetTitle string
var presetChecksum string

func main() {
	token := flag.String("token", LookupEnvOrString("GITHUB_TOKEN", ""), "Github auth token")
	amount := flag.Int("amount", 256, "Amount of users to show")
	considerNum := flag.Int("consider", 1000, "Amount of users to consider")
	outputOpt := flag.String("output", "plain", "Output format: plain, csv, yaml, json (uncapped, for the committed site)")
	workers := flag.Int("workers", 2, "Concurrent GraphQL requests for --output json")
	fileName := flag.String("file", "", "Output file (optional, defaults to stdout)")
	presetName := flag.String("preset", "", "Preset (optional)")
	listPresets := flag.Bool("list-presets", false, "List all available presets as CSV and exit immediately")
	daemon := flag.Bool("daemon", false, "Keep every preset fresh from one paced stream, storing users as month buckets")
	storeDir := flag.String("store", "data/store", "Daemon: where users and cohorts are stored")
	rawDir := flag.String("raw", "data/raw", "Daemon: where place files for the site are written")
	only := flag.String("places", "", "Daemon: comma-separated presets (default: all)")
	budget := flag.Float64("concurrency", 4, "Daemon: starting requests in flight (it adapts)")
	inflight := flag.Int("inflight", 20, "Daemon: most requests in flight")
	once := flag.Bool("once", false, "Daemon: exit once every place is written")
	runFor := flag.Duration("for", 0, "Daemon: stop taking work after this long, finish what's in flight, write places and exit (for scheduled CI runs; 0 = run forever)")
	publish := flag.Duration("publish", 0, "Daemon: run web/scripts/deploy.sh this often when places changed (0 = never)")

	flag.Var(&locations, "location", "Location to query")
	flag.Parse()

	if *listPresets {
		fmt.Println("preset,title,definition_checksum")
		for name, _ := range PRESETS {
			fmt.Printf("%v,\"%v\",%v\n", name, PresetTitle(name), PresetChecksum(name))
		}
		return
	}

	if *daemon {
		if *token == "" {
			log.Fatal("Missing GITHUB_TOKEN")
		}
		runDaemon(*token, *storeDir, *rawDir, *only, *budget, *inflight, *once, *publish, *runFor)
		return
	}

	if *presetName != "" {
		preset := Preset(*presetName)
		locations = preset.include
		excludeLocations = preset.exclude
		presetTitle = PresetTitle(*presetName)
		presetChecksum = PresetChecksum(*presetName)
	}

	opts := top.Options{Token: *token, Locations: locations, ExcludeLocations: excludeLocations, Amount: *amount, ConsiderNum: *considerNum, PresetTitle: presetTitle, PresetChecksum: presetChecksum}

	if *outputOpt == "json" {
		// committed's uncapped collector: every metric, no yearly limits and
		// no multi-preset exclusion (presetMatches is recorded instead).
		collection, err := top.CollectProfiles(opts, *workers)
		if err != nil {
			log.Fatal(err)
		}
		for i := range collection.Users {
			collection.Users[i].PresetMatches = presetMatches(collection.Users[i].Location)
		}
		title := presetTitle
		if title == "" {
			title = "Custom"
		}
		raw := output.RawLocation{
			Preset:         *presetName,
			Title:          title,
			Include:        locations,
			Exclude:        excludeLocations,
			Checksum:       presetChecksum,
			Generated:      time.Now().UTC().Format(time.RFC3339),
			Since:          collection.Since.Format(time.RFC3339),
			Consider:       *considerNum,
			TotalUserCount: collection.TotalUserCount,
			MinFollowers:   collection.MinFollowers,
			Skipped:        collection.Skipped,
			Stats:          collection.Stats,
			Users:          collection.Users,
		}
		writeOutput(*fileName, func(w *bufio.Writer) error { return output.JSONOutput(raw, w) })
		log.Printf("Collected %d users (%d skipped) in %.0fs with %d queries costing %d points",
			len(raw.Users), len(raw.Skipped), raw.Stats.Seconds, raw.Stats.Queries, raw.Stats.Cost)
		return
	}

	var format output.Format

	if *outputOpt == "plain" {
		format = output.PlainOutput
	} else if *outputOpt == "yaml" {
		format = output.YamlOutput
	} else if *outputOpt == "csv" {
		format = output.CsvOutput
	} else {
		log.Fatal("Unrecognized output format: ", *outputOpt)
	}

	data, err := top.GithubTop(opts)

	if err != nil {
		log.Fatal(err)
	}
	data.Users = withinPresetLimit(data.Users, locations)

	writeOutput(*fileName, func(w *bufio.Writer) error { return format(data, w, opts) })
}

// writeOutput writes to the file, or stdout when there's none.
func writeOutput(fileName string, write func(*bufio.Writer) error) {
	var writer *bufio.Writer
	if fileName != "" {
		f, err := os.Create(fileName)
		if err != nil {
			log.Fatal(err)
		}
		writer = bufio.NewWriter(f)
		defer f.Close()
	} else {
		writer = bufio.NewWriter(os.Stdout)
	}
	if err := write(writer); err != nil {
		log.Fatal(err)
	}
	if err := writer.Flush(); err != nil {
		log.Fatal(err)
	}
}

func LookupEnvOrString(key string, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}
