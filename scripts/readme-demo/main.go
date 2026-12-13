//go:build ignore

// Documentation-only synthetic fixture. Never use these inputs as live-client evidence.
package main

import (
	"fmt"
	"os"
	"path/filepath"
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
	root, err := os.MkdirTemp("", "mcp-interop-synthetic-demo-")
	must(err)
	defer os.RemoveAll(root)
	manifest := suite.Manifest{SchemaVersion: suite.SchemaVersionV1, ExecutionContext: suite.ExecutionTrusted, Targets: []suite.Target{{ID: "synthetic-demo", Endpoint: suite.EndpointReference{Source: suite.EndpointEnvironment, Variable: "MCP_INTEROP_SUITE_ENDPOINT_SYNTHETIC_DEMO"}, DeploymentID: "synthetic-demo", Clients: []suite.ClientSelection{{ID: "cursor", Auth: suite.AuthNone}}}}}
	makeSet := func(name string, status interop.Status) suite.LoadedResultSet {
		dir := filepath.Join(root, name)
		must(os.MkdirAll(filepath.Join(dir, "artifacts"), 0700))
		endpoint := "https://example.com/mcp/demo"
		result := interop.NewResult("cursor", "Cursor CLI (synthetic)", "demo", endpoint)
		for _, stage := range interop.OrderedStages {
			value := interop.StatusPass
			if stage == interop.StageTools {
				value = status
			}
			result.SetWithReason(stage, value, "", "synthetic example")
		}
		// Required schema provenance field is synthetic here; artifacts stay in temp storage and are deleted.
		run, err := artifact.NewRunV2ProtectedPath(result, endpoint, "synthetic-demo", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "default", artifact.EvidenceProvenance{Kind: artifact.ProvenanceRealClientAdapter, AdapterID: "cursor"}, "demo", "deadbeef")
		must(err)
		ref := "artifacts/synthetic-demo--cursor--none.json"
		must(artifact.WriteFile(filepath.Join(dir, filepath.FromSlash(ref)), artifact.NewArtifactV2([]artifact.Run{run})))
		outcome, code := suite.OutcomePass, 0
		if status != interop.StatusPass {
			outcome, code = suite.OutcomeNonPass, 1
		}
		idx, err := suite.NewResultIndex(manifest, []suite.ResultEntry{{TargetID: "synthetic-demo", DeploymentID: "synthetic-demo", ClientID: "cursor", AuthMode: suite.AuthNone, Outcome: outcome, ExitCode: code, Artifact: ref}})
		must(err)
		indexPath := filepath.Join(dir, "index.json")
		must(suite.WriteResultIndex(indexPath, idx))
		loaded, err := suite.ReadResultSet(indexPath)
		must(err)
		return loaded
	}
	baseline := makeSet("baseline", interop.StatusPass)
	failed := makeSet("attempt-1", interop.StatusFail)
	recovered := makeSet("attempt-2", interop.StatusPass)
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
