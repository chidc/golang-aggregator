package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type CampaignData struct {
	CampaignID       string
	TotalImpressions int64
	TotalClicks      int64
	TotalSpend       float64
	TotalConversions int64
	CTR              float64
	CPA              float64
}

func main() {
	inputFile := flag.String("input", "ad_data.csv", "Path to input CSV file")
	outputDir := flag.String("output", "results", "Output directory for results")
	flag.Parse()

	startTime := time.Now()
	fmt.Println("running...")

	// parse and aggregate
	campaigns, err := parseAndAggregate(*inputFile)
	if err != nil {
		log.Fatalf("Failed to parse CSV: %v", err)
	}

	// map to slice for sorting
	campaignList := make([]*CampaignData, 0, len(campaigns))
	for _, campaign := range campaigns {
		if campaign.TotalConversions > 0 {
			campaignList = append(campaignList, campaign)
		}
	}

	//Top 10 CTR
	if err := generateTop10CTR(campaignList, *outputDir); err != nil {
		log.Fatalf("Failed to generate CTR: %v", err)
	}

	//Top 10 CPA
	if err := generateTop10CPA(campaignList, *outputDir); err != nil {
		log.Fatalf("Failed to generate CTR: %v", err)
	}

	// Benchmarking
	duration := time.Since(startTime)
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	logBenchmark(*outputDir, duration, len(campaigns), m)

	fmt.Printf("Output files saved to: %s\n", *outputDir)
}

func parseAndAggregate(filePath string) (map[string]*CampaignData, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	campaigns := make(map[string]*CampaignData)

	reader := csv.NewReader(bufio.NewReaderSize(file, 1024*1024))
	reader.FieldsPerRecord = 6
	reader.ReuseRecord = true

	_, err = reader.Read()
	if err != nil {
		return nil, err
	}

	for {
		record, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}

		rawID := record[0]

		impressions, _ := strconv.ParseInt(record[2], 10, 64)
		clicks, _ := strconv.ParseInt(record[3], 10, 64)
		spend, _ := strconv.ParseFloat(record[4], 64)
		conversions, _ := strconv.ParseInt(record[5], 10, 64)

		if campaign, exists := campaigns[rawID]; exists {
			campaign.TotalImpressions += impressions
			campaign.TotalClicks += clicks
			campaign.TotalSpend += spend
			campaign.TotalConversions += conversions
		} else {
			idCopy := strings.Clone(strings.TrimSpace(rawID))
			campaigns[idCopy] = &CampaignData{
				CampaignID:       idCopy,
				TotalImpressions: impressions,
				TotalClicks:      clicks,
				TotalSpend:       spend,
				TotalConversions: conversions,
			}
		}
	}

	for _, c := range campaigns {
		if c.TotalImpressions > 0 {
			c.CTR = float64(c.TotalClicks) / float64(c.TotalImpressions)
		}
		if c.TotalConversions > 0 {
			c.CPA = c.TotalSpend / float64(c.TotalConversions)
		}
	}

	return campaigns, nil
}

func generateTop10CTR(campaignList []*CampaignData, outputDir string) error {
	// Sort by CTR descending
	sort.Slice(campaignList, func(i, j int) bool {
		return campaignList[i].CTR > campaignList[j].CTR
	})

	top10 := campaignList
	top10 = top10[:10]

	outputPath := filepath.Join(outputDir, "top10_ctr.csv")
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{
		"campaign_id",
		"total_impressions",
		"total_clicks",
		"total_spend",
		"total_conversions",
		"CTR",
		"CPA",
	})

	row := make([]string, 7)

	for _, campaign := range top10 {
		row[0] = campaign.CampaignID
		row[1] = strconv.FormatInt(campaign.TotalImpressions, 10)
		row[2] = strconv.FormatInt(campaign.TotalClicks, 10)
		row[3] = strconv.FormatFloat(campaign.TotalSpend, 'f', 2, 64)
		row[4] = strconv.FormatInt(campaign.TotalConversions, 10)
		row[5] = strconv.FormatFloat(campaign.CTR, 'f', 4, 64)

		if campaign.TotalConversions == 0 {
			row[6] = "null"
		} else {
			row[6] = strconv.FormatFloat(campaign.CPA, 'f', 2, 64)
		}

		writer.Write(row)
	}
	fmt.Printf("generated: %s\n", outputPath)
	return nil
}

func generateTop10CPA(campaignList []*CampaignData, outputDir string) error {
	// Sort by CPA ascending
	sort.Slice(campaignList, func(i, j int) bool {
		return campaignList[i].CPA < campaignList[j].CPA
	})

	top10 := campaignList
	top10 = top10[:10]

	outputPath := filepath.Join(outputDir, "top10_cpa.csv")
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{
		"campaign_id",
		"total_impressions",
		"total_clicks",
		"total_spend",
		"total_conversions",
		"CTR",
		"CPA",
	})

	row := make([]string, 7)

	for _, campaign := range top10 {
		row[0] = campaign.CampaignID
		row[1] = strconv.FormatInt(campaign.TotalImpressions, 10)
		row[2] = strconv.FormatInt(campaign.TotalClicks, 10)
		row[3] = strconv.FormatFloat(campaign.TotalSpend, 'f', 2, 64)
		row[4] = strconv.FormatInt(campaign.TotalConversions, 10)
		row[5] = strconv.FormatFloat(campaign.CTR, 'f', 4, 64)
		row[6] = strconv.FormatFloat(campaign.CPA, 'f', 2, 64)

		writer.Write(row)
	}

	fmt.Printf("generated: %s\n", outputPath)
	return nil
}

func logBenchmark(outputDir string, duration time.Duration, uniqueCampaigns int, m runtime.MemStats) {
	logPath := filepath.Join(outputDir, "benchmark.log")
	file, err := os.Create(logPath)
	if err != nil {
		log.Printf("Failed to create benchmark log: %v", err)
		return
	}
	defer file.Close()

	// bytes to MB
	bToMb := func(b uint64) uint64 {
		return b / 1024 / 1024
	}

	logContent := fmt.Sprintf(`
		Performance Benchmark
		=====================
		Total Duration:    %s
		Unique Campaigns:  %d

		Memory Usage
		============
		Alloc (Current Heap):   %v MiB
		TotalAlloc (Life span): %v MiB
		Sys (From OS):          %v MiB
		NumGC (GC Cycles):      %v
		`,
		duration.String(),
		uniqueCampaigns,
		bToMb(m.Alloc),
		bToMb(m.TotalAlloc),
		bToMb(m.Sys),
		m.NumGC,
	)

	file.WriteString(logContent)
	fmt.Printf("Benchmark log saved to: %s\n", logPath)
}
