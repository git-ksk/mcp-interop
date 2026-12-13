//go:build ignore

// Documentation-only synthetic fixture. Never use these inputs as live-client evidence.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/git-ksk/mcp-interop/internal/artifact"
	"github.com/git-ksk/mcp-interop/internal/interop"
	"github.com/git-ksk/mcp-interop/internal/reporting"
	"github.com/git-ksk/mcp-interop/internal/suite"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		panic("usage: go run ./scripts/readme-demo/main.go OUTPUT.html")
	}
	manifest := suite.Manifest{SchemaVersion: suite.SchemaVersionV1, ExecutionContext: suite.ExecutionTrusted, Targets: []suite.Target{{ID: "synthetic-demo", Endpoint: suite.EndpointReference{Source: suite.EndpointEnvironment, Variable: "MCP_INTEROP_SUITE_ENDPOINT_SYNTHETIC_DEMO"}, DeploymentID: "synthetic-demo", Clients: []suite.ClientSelection{{ID: "cursor", Auth: suite.AuthNone}}}}}
	makeSet := func(status interop.Status) suite.LoadedResultSet {
		endpoint := "https://example.com/mcp/demo"
		result := interop.NewResult("cursor", "Cursor CLI (synthetic)", "demo", endpoint)
		for _, stage := range interop.OrderedStages {
			value := interop.StatusPass
			if status == interop.StatusFail {
				value = interop.StatusUnknown
			}
			if stage == interop.StageTools {
				value = status
			}
			result.SetWithReason(stage, value, "", "synthetic example")
		}
		// Required schema provenance field is synthetic here; artifacts exist only in memory; never serialize them.
		run, err := artifact.NewRunV2ProtectedPath(result, endpoint, "synthetic-demo", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "default", artifact.EvidenceProvenance{Kind: artifact.ProvenanceRealClientAdapter, AdapterID: "cursor"}, "demo", "deadbeef")
		must(err)
		ref := "artifacts/synthetic-demo--cursor--none.json"
		value := artifact.NewArtifactV2([]artifact.Run{run})
		must(artifact.ValidateArtifact(value))
		outcome, code := suite.OutcomePass, 0
		if status != interop.StatusPass {
			outcome, code = suite.OutcomeNonPass, 1
		}
		idx, err := suite.NewResultIndex(manifest, []suite.ResultEntry{{TargetID: "synthetic-demo", DeploymentID: "synthetic-demo", ClientID: "cursor", AuthMode: suite.AuthNone, Outcome: outcome, ExitCode: code, Artifact: ref}})
		must(err)
		must(suite.ValidateResultIndex(idx))
		entry := idx.Runs[0]
		must(suite.ValidateResultArtifact(entry, value))
		// Match suite's internal key format without writing synthetic live evidence.
		key := strings.Join([]string{entry.TargetID, entry.DeploymentID, entry.ClientID, string(entry.AuthMode)}, "\x00")
		return suite.LoadedResultSet{Index: idx, Artifacts: map[string]artifact.Artifact{key: value}}
	}
	baseline := makeSet(interop.StatusPass)
	failed := makeSet(interop.StatusFail)
	recovered := makeSet(interop.StatusPass)
	report, err := suite.CompareResultSets(baseline, []suite.LoadedResultSet{failed, recovered})
	must(err)
	if report.Decision != suite.DecisionRegressionAndUnstable {
		panic("unexpected demo decision")
	}
	html, err := reporting.SuiteHTML(report)
	must(err)
	must(os.WriteFile(os.Args[1], html, 0600))
	fmt.Println("Synthetic report rendered; regression and instability verified")
}
