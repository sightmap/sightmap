package match_test

import (
	"testing"

	"github.com/sightmap/sightmap/go/match"
	"github.com/sightmap/sightmap/go/sightmap"
)

func TestMatchChain_CarriesIDs(t *testing.T) {
	m := chainMatcher(
		sightmap.ComponentDef{ID: "form0001", Name: "CheckoutForm", Selectors: []string{"form.checkout"}},
		sightmap.ComponentDef{ID: "btn00001", RefID: "ref00001", Name: "SubmitButton", Selectors: []string{"button.submit"}},
	)
	got := m.MatchChain([]sightmap.Element{el("form", "checkout"), el("button", "submit")}, "")
	if len(got) != 2 {
		t.Fatalf("MatchChain = %v, want 2 matches", got)
	}
	if got[0].ID != "form0001" || got[1].ID != "btn00001" || got[1].RefID != "ref00001" {
		t.Errorf("ids = %q %q %q, want form0001 btn00001 ref00001", got[0].ID, got[1].ID, got[1].RefID)
	}
}

// TestMatchConflictsCached_CarriesIDs: a node's cached match carries the
// matched definition's SEP-0020 id, and the id of the $ref entry it was
// expanded from, as Match does.
func TestMatchConflictsCached_CarriesIDs(t *testing.T) {
	corpus := loadCorpus(t, `components:
  - name: SearchBox
    id: srch0001
    selector: form.search
  - name: SiteHeader
    id: hdr00001
    selector: .header
    children:
      - $ref: SearchBox
        id: ref00001
`)
	tree := n("body", n("div.header", n("form.search")))
	form := find(tree, "search")
	cached, _ := match.NewMatcher(corpus).MatchConflictsCached(match.NewClaimCache(), tree, "")
	cm := cached[form]
	if cm == nil {
		t.Fatalf("cached match of the search form is missing")
	}
	want := match.NewMatcher(corpus).Match(tree, "")[form]
	if want == nil || want.ID == "" {
		t.Fatalf("Match = %+v, want a match carrying an id", want)
	}
	if cm.ID != want.ID || cm.RefID != want.RefID {
		t.Errorf("cached ids = %q %q, want %q %q", cm.ID, cm.RefID, want.ID, want.RefID)
	}
	sameResult(t, "ids", tree, corpus, match.NewClaimCache(), "")
}
