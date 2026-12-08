package set

import (
	"strings"
	"testing"
)

func TestValidateExperienceLocation(t *testing.T) {
	endDate := "2025-01-01"
	req := UpsertExperienceRequest{
		CompanyName: "Example", Position: "Engineer", StartDate: "2024-01-01",
		EndDate: &endDate, Description: "Built services", Location: "Jakarta, Indonesia",
	}
	if err := validateUpsertRequest(req); err != nil {
		t.Fatalf("valid location rejected: %v", err)
	}
	req.Location = ""
	if err := validateUpsertRequest(req); err != nil {
		t.Fatalf("optional location rejected: %v", err)
	}
	req.Location = strings.Repeat("a", 151)
	if err := validateUpsertRequest(req); err == nil {
		t.Fatal("location longer than 150 characters was accepted")
	}
}
