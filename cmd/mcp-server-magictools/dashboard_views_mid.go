// Package cmd provides functionality for the cmd subsystem.
package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// ── Tab 3: Optimization ──────────────────────────────────────────────────────

func renderPipelineOpt(snapshot map[string]any) string {
	optRaw, ok := snapshot["opt_metrics"].(map[string]any)
	if !ok || len(optRaw) == 0 {
		return cardStyle.Render(subTitleStyle.Render("Pipeline Optimization") + "\n" + loadingText)
	}

	sqTbl := renderStyledTable([]string{colMetric, colValue}, [][]string{
		{"Bypass Count", str(optRaw, "squeeze_bypass")},
		{"Truncations", str(optRaw, "squeeze_trunc")},
	})
	sqBox := cardStyle.Render(subTitleStyle.Render("Squeeze Writer") + "\n" + sqTbl)

	hfTbl := renderStyledTable([]string{colMetric, colValue}, [][]string{
		{"Reassembly OK", str(optRaw, "hfsc_success")},
		{"Reassembly Fail", str(optRaw, "hfsc_fail")},
		{"Swept Stale", str(optRaw, "hfsc_swept")},
		{"Active Streams", str(optRaw, "hfsc_active")},
	})
	hfBox := cardStyle.Render(subTitleStyle.Render("HFSC Fragmenter") + "\n" + hfTbl)

	csTbl := renderStyledTable([]string{colMetric, colValue}, [][]string{
		{"Offload Bytes", str(optRaw, "cssa_offload")},
		{"Sync Operations", str(optRaw, "cssa_sync")},
	})
	csBox := cardStyle.Render(subTitleStyle.Render("CSSA Offload") + "\n" + csTbl)

	return lipgloss.JoinHorizontal(lipgloss.Top, sqBox, hfBox, csBox)
}

// buildOrchestrationTab renders tab 3, Optimization: the Squeeze, HFSC and
// CSSA cards of renderPipelineOpt. It reads no dag_status key; the DAG panels
// went with the pipeline executor (0056 D16, D28).
func buildOrchestrationTab(snapshot map[string]any) string {
	return renderPipelineOpt(snapshot)
}

// ── Tab 6: Storage ──────────────────────────────────────────────────────────

func getHist(dbsHist map[string]any, window string, root string, child string) map[string]any {
	if dbsHist == nil {
		return nil
	}
	winObj := mapFrom(dbsHist[window])
	if winObj == nil {
		return nil
	}
	rootObj := mapFrom(winObj[root])
	if rootObj == nil {
		return nil
	}
	if child != "" {
		childObj := mapFrom(rootObj[child])
		return childObj
	}
	return rootObj
}

func dbDeltaStr(live map[string]any, hist map[string]any, key string) string {
	liveVal := numF64(live, key)
	if hist == nil {
		return "-"
	}
	histVal := numF64(hist, key)
	diff := liveVal - histVal
	if diff > 0 {
		return successStyle.Render(fmt.Sprintf("+%v", diff))
	} else if diff < 0 {
		return errorStyle.Render(fmt.Sprintf("%v", diff))
	}
	return "0"
}

func renderDatabases(snapshot map[string]any) string {
	dbsRaw, ok := snapshot["databases"].(map[string]any)
	if !ok || len(dbsRaw) == 0 {
		return cardStyle.Render(subTitleStyle.Render("Database Diagnostics") + "\n" + "Waiting for database metrics telemetry...")
	}
	dbsHist := mapFrom(snapshot["databases_history"])
	magicRaw, magicOk := dbsRaw["magictools"].(map[string]any)

	var magicBox string
	if magicOk {
		m5 := getHist(dbsHist, "5m", "databases", "magictools")
		m15 := getHist(dbsHist, "15m", "databases", "magictools")
		m60 := getHist(dbsHist, "1h", "databases", "magictools")
		syncStr := successStyle.Render("● HEALTHY")
		if dbsRaw["is_healing"] != nil {
			isH := boolFrom(dbsRaw["is_healing"])
			outSync := boolFrom(dbsRaw["sync_out_of_sync"])
			if isH {
				syncStr = warningStyle.Render("● HEALING")
			} else if outSync {
				syncStr = errorStyle.Render("✖ DESYNC")
			}
		}

		tbl := renderStyledTable([]string{colMetric, "Live", colDelta5m, colDelta15m, colDelta1h}, [][]string{
			{"DB Sync State", syncStr, "-", "-", "-"},
			{"Registry Cache Hits", fmt.Sprint(numF64(magicRaw, "Hits")), dbDeltaStr(magicRaw, m5, "Hits"), dbDeltaStr(magicRaw, m15, "Hits"), dbDeltaStr(magicRaw, m60, "Hits")},
			{"Registry Cache Misses", fmt.Sprint(numF64(magicRaw, "Misses")), dbDeltaStr(magicRaw, m5, "Misses"), dbDeltaStr(magicRaw, m15, "Misses"), dbDeltaStr(magicRaw, m60, "Misses")},
			{"Registry Cached Items", fmt.Sprint(numF64(magicRaw, "Entries")), dbDeltaStr(magicRaw, m5, "Entries"), dbDeltaStr(magicRaw, m15, "Entries"), dbDeltaStr(magicRaw, m60, "Entries")},
			{"BadgerDB Tools Count", fmt.Sprint(numF64(magicRaw, "Tools")), dbDeltaStr(magicRaw, m5, "Tools"), dbDeltaStr(magicRaw, m15, "Tools"), dbDeltaStr(magicRaw, m60, "Tools")},
			{"BadgerDB Intel Count", fmt.Sprint(numF64(magicRaw, "Intel")), dbDeltaStr(magicRaw, m5, "Intel"), dbDeltaStr(magicRaw, m15, "Intel"), dbDeltaStr(magicRaw, m60, "Intel")},
			{"Bleve Search Docs", fmt.Sprint(numF64(magicRaw, "BleveDocs")), dbDeltaStr(magicRaw, m5, "BleveDocs"), dbDeltaStr(magicRaw, m15, "BleveDocs"), dbDeltaStr(magicRaw, m60, "BleveDocs")},
		})
		magicBox = cardStyle.Render(subTitleStyle.Render("Orchestrator DB (MagicTools) 10s refresh") + "\n" + tbl)
	} else {
		magicBox = cardStyle.Render(subTitleStyle.Render("Orchestrator DB (MagicTools)") + "\n" + "Offline")
	}

	return magicBox
}
