package db

import "testing"

func TestRecordAllowedInSearch(t *testing.T) {
	t.Parallel()

	atlasTool := &ToolRecord{URN: "atlas:search", Server: "atlas", Category: "memory"}
	brainstormTool := &ToolRecord{URN: "brainstorm:think", Server: "brainstorm", Category: "pipeline"}

	if !recordAllowedInSearch(atlasTool, "", "", "", DomainUserLand) {
		t.Fatal("atlas should be visible in user land")
	}
	// 0056 D40: brainstorm is no longer masked in user land.
	if !recordAllowedInSearch(brainstormTool, "", "", "", DomainUserLand) {
		t.Fatal("brainstorm should be visible in user land")
	}
	if !recordAllowedInSearch(brainstormTool, "brainstorm", "", "", DomainUserLand) {
		t.Fatal("brainstorm should be visible when query targets it")
	}
	if recordAllowedInSearch(atlasTool, "", "memory", "other", DomainUserLand) {
		t.Fatal("server constraint should filter")
	}
}

func TestToBleveDocQualifiedName(t *testing.T) {
	t.Parallel()
	doc := ToBleveDoc(&ToolRecord{URN: "ddg-search:search_web", Server: "ddg-search", Name: "search_web"})
	if doc.QualifiedName != "ddg-search:search_web" {
		t.Fatalf("qualified_name = %q", doc.QualifiedName)
	}
}
