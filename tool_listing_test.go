package codemode

import (
	"slices"
	"testing"
)

func TestToolPrefixGroupsAndSignatures(t *testing.T) {
	idx, err := NewToolIndex([]ToolDefinition{{Name: "get_user", InputSchema: map[string]any{"required": []string{"tenant", "id"}}}, {Name: "get_team"}, {Name: "save"}})
	if err != nil {
		t.Fatal(err)
	}
	g := idx.NamesByPrefix("get_", "get_u")
	if !slices.Equal(g["get_"], []string{"get_team"}) || !slices.Equal(g["get_u"], []string{"get_user"}) {
		t.Fatal(g)
	}
	if s := idx.FormatToolSignatures(); s != "get_team()\nget_user(id, tenant)\nsave()" {
		t.Fatal(s)
	}
}
