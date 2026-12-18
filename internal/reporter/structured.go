package reporter

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
	"github.com/dongbai1395491616/agent-slop-guard/internal/version"
)

// RenderJSON renders the ScanSummary as UTF-8 2-space indented JSON.
func RenderJSON(summary *model.ScanSummary) (string, error) {
	return marshalPrettyJSON(summary)
}

type sarifDoc struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID                   string            `json:"id"`
	Name                 string            `json:"name"`
	ShortDescription     sarifText         `json:"shortDescription"`
	Help                 sarifText         `json:"help"`
	DefaultConfiguration sarifRuleDefaults `json:"defaultConfiguration"`
}

type sarifRuleDefaults struct {
	Level string `json:"level"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifText       `json:"message"`
	Locations []sarifLocation `json:"locations"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifact `json:"artifactLocation"`
	Region           sarifRegion   `json:"region"`
}

type sarifArtifact struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine int `json:"startLine"`
}

type sarifText struct {
	Text string `json:"text"`
}

// RenderSARIF formats a ScanSummary as SARIF 2.1.0 for GitHub Code Scanning.
func RenderSARIF(summary *model.ScanSummary) (string, error) {
	rulesPayload := make([]sarifRule, 0, len(model.RuleIDs))
	for _, id := range model.RuleIDs {
		meta := model.Rules[id]
		rulesPayload = append(rulesPayload, sarifRule{
			ID:                   meta.RuleID,
			Name:                 meta.Slug,
			ShortDescription:     sarifText{Text: meta.TitleEN},
			Help:                 sarifText{Text: meta.FixHint},
			DefaultConfiguration: sarifRuleDefaults{Level: sarifLevel(meta.Sev)},
		})
	}

	resultsPayload := make([]sarifResult, 0, len(summary.Findings))
	for _, f := range summary.Findings {
		fix := f.FixHint
		if fix == "" {
			fix = model.Rules[f.RuleID].FixHint
		}
		line := f.Line
		if line < 1 {
			line = 1
		}
		resultsPayload = append(resultsPayload, sarifResult{
			RuleID:  f.RuleID,
			Level:   sarifLevel(f.Sev),
			Message: sarifText{Text: fmt.Sprintf("%s Fix: %s", f.Message, fix)},
			Locations: []sarifLocation{
				{
					PhysicalLocation: sarifPhysicalLocation{
						ArtifactLocation: sarifArtifact{URI: f.File},
						Region:           sarifRegion{StartLine: line},
					},
				},
			},
		})
	}

	doc := sarifDoc{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs: []sarifRun{
			{
				Tool: sarifTool{
					Driver: sarifDriver{
						Name:           "agent-slop-guard",
						Version:        version.Version,
						InformationURI: "https://github.com/dongbai1395491616/agent-slop-guard",
						Rules:          rulesPayload,
					},
				},
				Results: resultsPayload,
			},
		},
	}
	return marshalPrettyJSON(doc)
}

func sarifLevel(sev model.Severity) string {
	switch sev {
	case model.SeverityHigh:
		return "error"
	case model.SeverityMedium:
		return "warning"
	default:
		return "note"
	}
}

func marshalPrettyJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return buf.String(), nil
}
