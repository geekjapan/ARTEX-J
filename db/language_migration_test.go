package db

import "testing"

func TestHistoricalModelApprovalPrefixMigration(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	const historicalReason = "[\u6a21\u578b] persisted explanation"
	id, err := d.CreateDecidedIntercept(0, 0, "language-migration", "test", "Read", nil, "denied", historicalReason)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Exec(`DELETE FROM intercept_pending WHERE id=$1`, id)
	if _, err := d.Exec(`UPDATE intercept_pending SET decision_source='' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := d.Exec(schemaSQL); err != nil {
			t.Fatal(err)
		}
		var reason, source string
		if err := d.QueryRow(`SELECT reason, decision_source FROM intercept_pending WHERE id=$1`, id).Scan(&reason, &source); err != nil {
			t.Fatal(err)
		}
		if reason != "[Model] persisted explanation" || source != "model" {
			t.Fatalf("reason=%q source=%q", reason, source)
		}
	}
}
