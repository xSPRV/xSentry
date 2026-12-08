package reporter

import (
	"encoding/json"
	"io"
	"net/url"

	"github.com/Dokuqui/xSentry/internal/scanner"
)

type sarifReport struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool struct {
		Driver struct {
			Name string `json:"name"`
		} `json:"driver"`
	} `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifResult struct {
	RuleID  string `json:"ruleId"`
	Level   string `json:"level"`
	Message struct {
		Text string `json:"text"`
	} `json:"message"`
	Locations  []sarifLocation   `json:"locations"`
	Properties map[string]string `json:"properties,omitempty"`
}

type sarifLocation struct {
	PhysicalLocation struct {
		ArtifactLocation struct {
			URI string `json:"uri"`
		} `json:"artifactLocation"`
		Region struct {
			StartLine int `json:"startLine"`
		} `json:"region"`
	} `json:"physicalLocation"`
}

func writeSARIF(output io.Writer, findings []scanner.Finding) error {
	run := sarifRun{Results: make([]sarifResult, 0, len(findings))}
	run.Tool.Driver.Name = "xSentry"

	for _, finding := range findings {
		location := sarifLocation{}
		path := url.URL{Path: finding.File}
		location.PhysicalLocation.ArtifactLocation.URI = path.String()
		location.PhysicalLocation.Region.StartLine = finding.Line

		result := sarifResult{
			RuleID:    finding.RuleID,
			Level:     "warning",
			Locations: []sarifLocation{location},
		}
		result.Message.Text = finding.Details
		if finding.Commit != "" {
			result.Properties = map[string]string{"commit": finding.Commit}
		}
		run.Results = append(run.Results, result)
	}

	return json.NewEncoder(output).Encode(sarifReport{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs:    []sarifRun{run},
	})
}
