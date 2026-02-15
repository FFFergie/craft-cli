package cmd

import "testing"

func TestBuildDeepLink(t *testing.T) {
	template := "craftdocs://open?spaceId={spaceId}&blockId={blockId}"
	got := buildDeepLink(template, "space 1", "block/2")
	want := "craftdocs://open?spaceId=space+1&blockId=block%2F2"

	if got != want {
		t.Fatalf("buildDeepLink() = %q, want %q", got, want)
	}
}
