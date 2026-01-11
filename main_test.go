package main

import (
	"os"
	"testing"
)

func TestCalculateMetrics(t *testing.T) {
	campaigns := map[string]*CampaignData{
		"CMP001": {
			TotalImpressions: 1000,
			TotalClicks:      10,
			TotalSpend:       50.0,
			TotalConversions: 5,
		},
		"CMP002": {
			TotalImpressions: 0,
			TotalClicks:      0,
			TotalSpend:       10.0,
			TotalConversions: 0,
		},
	}

	for _, c := range campaigns {
		if c.TotalImpressions > 0 {
			c.CTR = float64(c.TotalClicks) / float64(c.TotalImpressions)
		}
		if c.TotalConversions > 0 {
			c.CPA = c.TotalSpend / float64(c.TotalConversions)
		}
	}

	// check CMP001
	if campaigns["CMP001"].CTR != 0.01 {
		t.Errorf("Expected CTR 0.01, got %f", campaigns["CMP001"].CTR)
	}
	if campaigns["CMP001"].CPA != 10.0 {
		t.Errorf("Expected CPA 10.0, got %f", campaigns["CMP001"].CPA)
	}

	// check CMP002 (devide by 0)
	if campaigns["CMP002"].CTR != 0 {
		t.Errorf("Expected CTR 0 for zero impressions, got %f", campaigns["CMP002"].CTR)
	}
}

func TestParseAndAggregate(t *testing.T) {

	content := "campaign_id,date,impressions,clicks,spend,conversions\n" +
		"CMP001,2025-04-18,200,60,10,2\n" +
		"CMP001,2025-04-18,200,60,10,2\n"

	tmpFile := "test_data.csv"
	os.WriteFile(tmpFile, []byte(content), 0644)
	defer os.Remove(tmpFile) // delete temp file after test

	results, err := parseAndAggregate(tmpFile)
	if err != nil {
		t.Fatalf("parseAndAggregate failed: %v", err)
	}

	// Aggregation check
	c1, ok := results["CMP001"]
	if !ok {
		t.Fatal("Campaign CMP001 not found in results")
	}

	if c1.TotalImpressions != 400 {
		t.Errorf("Expected 400 impressions, got %d", c1.TotalImpressions)
	}
	if c1.TotalSpend != 20.0 {
		t.Errorf("Expected 20.0 spend, got %f", c1.TotalSpend)
	}
}
