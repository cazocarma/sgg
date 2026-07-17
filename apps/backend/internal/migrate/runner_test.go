package migrate

import (
	"testing"
	"testing/fstest"
)

func TestPendingOrdersAndFilters(t *testing.T) {
	all := []Migration{
		{Name: "202607170002__b.sql"},
		{Name: "202607170001__a.sql"},
		{Name: "202607170003__c.sql"},
	}
	got := Pending(all, []string{"202607170001__a.sql"})
	if len(got) != 2 {
		t.Fatalf("len got %d want 2", len(got))
	}
	if got[0].Name != "202607170002__b.sql" || got[1].Name != "202607170003__c.sql" {
		t.Fatalf("order wrong: %+v", got)
	}
}

func TestLoadDirReadsSQLSorted(t *testing.T) {
	fsys := fstest.MapFS{
		"202607170002__b.sql": {Data: []byte("select 2;")},
		"202607170001__a.sql": {Data: []byte("select 1;")},
		"README.md":            {Data: []byte("ignore")},
	}
	got, err := LoadDir(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "202607170001__a.sql" {
		t.Fatalf("got %+v", got)
	}
	if got[0].SQL != "select 1;" {
		t.Fatalf("sql got %q", got[0].SQL)
	}
}
