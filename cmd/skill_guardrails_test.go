// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"os"
	"strings"
	"testing"
)

// The ghealth skill is the instruction surface agents load before answering
// health questions. Its clinical abstention rules are load-bearing: without
// them an agent can mix HRV methods, re-diagnose an ECG, or invent a
// recovery claim from missing sleep. Pin the rules so a docs cleanup cannot
// silently drop them.
func TestSkillKeepsClinicalAbstentionRules(t *testing.T) {
	raw, err := os.ReadFile("../skills/ghealth/SKILL.md")
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	skill := string(raw)
	required := []string{
		"RMSSD",
		"SDNN and RMSSD measure different things and are not interchangeable",
		"resultClassification` verbatim",
		"Never re-diagnose AFib",
		"alert window, not a diagnosis",
		"Missing sleep means abstain, not zero",
		"abstain from recovery, readiness, and sleep quality claims",
		"Never infer sleep duration or stages",
		"Conflicting sources are reported, not averaged",
		"Report provenance with every claim",
	}
	for _, want := range required {
		if !strings.Contains(skill, want) {
			t.Errorf("skill is missing abstention rule %q", want)
		}
	}
}
