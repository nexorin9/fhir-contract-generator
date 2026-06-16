package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func tmpDB(t *testing.T) (*DB, func()) {
	t.Helper()
	tmp, err := os.MkdirTemp("", "fhir-storage-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	dbPath := filepath.Join(tmp, "test.db")
	db, err := New(dbPath)
	if err != nil {
		os.RemoveAll(tmp)
		t.Fatalf("New(%q): %v", dbPath, err)
	}
	cleanup := func() {
		db.Close()
		os.RemoveAll(tmp)
	}
	return db, cleanup
}

// ── InitDB ──────────────────────────────────────────────────────────────────

func TestInitDB_CreatesNewFile(t *testing.T) {
	tmp, err := os.MkdirTemp("", "fhir-init-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	defer os.RemoveAll(tmp)

	dbPath := filepath.Join(tmp, "brandnew.db")
	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer db.Close()

	if _, statErr := os.Stat(dbPath); statErr != nil {
		t.Errorf("database file not created: %v", statErr)
	}
}

func TestInitDB_EmptyPathError(t *testing.T) {
	_, err := InitDB("")
	if err == nil {
		t.Error("expected error for empty path, got nil")
	}
}

// ── SaveContract ───────────────────────────────────────────────────────────

func TestSaveContract_Basic(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	err := db.SaveContract("inputhash1234567890abcdef", "outputhash1234567890abcdef", "20 fields, LIS system")
	if err != nil {
		t.Fatalf("SaveContract: %v", err)
	}
}

func TestSaveContract_EmptyInputHash(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	err := db.SaveContract("", "outputhash1234567890abcdef", "summary")
	if err == nil {
		t.Error("expected error for empty inputHash, got nil")
	}
}

func TestSaveContract_EmptyOutputHash(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	err := db.SaveContract("inputhash1234567890abcdef", "", "summary")
	if err == nil {
		t.Error("expected error for empty outputHash, got nil")
	}
}

func TestSaveContract_DuplicateSameHash(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	h1 := "dupinputhash123456789012345abc"
	h2 := "dupoutputhash123456789012345abc"
	if err := db.SaveContract(h1, h2, "first"); err != nil {
		t.Fatalf("first SaveContract: %v", err)
	}
	err := db.SaveContract(h1, h2, "second")
	if err == nil {
		t.Error("expected duplicate error on second SaveContract, got nil")
	}
}

func TestSaveContract_MultipleContracts(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	hashes := [][2]string{
		{"inputhash_a12345678901234", "outputhash_a12345678901234"},
		{"inputhash_b12345678901234", "outputhash_b12345678901234"},
		{"inputhash_c12345678901234", "outputhash_c12345678901234"},
		{"inputhash_d12345678901234", "outputhash_d12345678901234"},
		{"inputhash_e12345678901234", "outputhash_e12345678901234"},
	}
	for i, h := range hashes {
		if err := db.SaveContract(h[0], h[1], "summary"); err != nil {
			t.Fatalf("SaveContract #%d: %v", i, err)
		}
	}

	records, err := db.ListContracts(0)
	if err != nil {
		t.Fatalf("ListContracts: %v", err)
	}
	if len(records) != 5 {
		t.Errorf("expected 5 records, got %d", len(records))
	}
}

// ── GetContract ────────────────────────────────────────────────────────────

func TestGetContract_NotFound(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	_, err := db.GetContract("cv-notexist12345678")
	if err == nil {
		t.Error("expected ErrContractNotFound, got nil")
	}
	if err != ErrContractNotFound {
		t.Errorf("expected ErrContractNotFound, got %v", err)
	}
}

func TestGetContract_EmptyID(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	_, err := db.GetContract("")
	if err != ErrInvalidID {
		t.Errorf("expected ErrInvalidID, got %v", err)
	}
}

func TestGetContract_AfterSave(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	h1 := "getinputhash1234567890123abcd"
	h2 := "getoutputhash1234567890123abcd"
	if err := db.SaveContract(h1, h2, "test summary"); err != nil {
		t.Fatalf("SaveContract: %v", err)
	}

	records, err := db.ListContracts(0)
	if err != nil {
		t.Fatalf("ListContracts: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("expected at least 1 record after SaveContract")
	}

	rec, err := db.GetContract(records[0].ID)
	if err != nil {
		t.Fatalf("GetContract: %v", err)
	}
	if rec.Summary != "test summary" {
		t.Errorf("expected summary 'test summary', got %q", rec.Summary)
	}
	if rec.InputHash != h1 {
		t.Errorf("expected inputHash %q, got %q", h1, rec.InputHash)
	}
}

// ── ListContracts ───────────────────────────────────────────────────────────

func TestListContracts_EmptyDB(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	records, err := db.ListContracts(0)
	if err != nil {
		t.Fatalf("ListContracts: %v", err)
	}
	if len(records) != 0 {
		t.Errorf("expected 0 records in empty DB, got %d", len(records))
	}
}

func TestListContracts_Limit(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	hashes := [][2]string{
		{"limitinputhashA12345678901", "limitoutputhashA12345678901"},
		{"limitinputhashB12345678901", "limitoutputhashB12345678901"},
		{"limitinputhashC12345678901", "limitoutputhashC12345678901"},
		{"limitinputhashD12345678901", "limitoutputhashD12345678901"},
		{"limitinputhashE12345678901", "limitoutputhashE12345678901"},
	}
	for _, h := range hashes {
		db.SaveContract(h[0], h[1], "")
	}

	records, err := db.ListContracts(3)
	if err != nil {
		t.Fatalf("ListContracts(3): %v", err)
	}
	if len(records) != 3 {
		t.Errorf("expected 3 records with limit, got %d", len(records))
	}
}

func TestListContracts_OrderDescending(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	hashes := [][2]string{
		{"orderinputA1234567890123ab", "orderoutputA1234567890123ab"},
		{"orderinputB1234567890123ab", "orderoutputB1234567890123ab"},
		{"orderinputC1234567890123ab", "orderoutputC1234567890123ab"},
		{"orderinputD1234567890123ab", "orderoutputD1234567890123ab"},
	}
	for _, h := range hashes {
		db.SaveContract(h[0], h[1], "")
	}

	records, err := db.ListContracts(0)
	if err != nil {
		t.Fatalf("ListContracts: %v", err)
	}
	if len(records) != 4 {
		t.Fatalf("expected 4 records, got %d", len(records))
	}

	for i := 1; i < len(records); i++ {
		if records[i-1].CreatedAt.Before(records[i].CreatedAt) {
			t.Errorf("records not in descending order at index %d", i)
		}
	}
}

// ── CompareContracts ────────────────────────────────────────────────────────

func TestCompareContracts_SameVersion(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	db.SaveContract("sameinputA1234567890123", "sameoutputA1234567890123", "summary")
	records, _ := db.ListContracts(1)
	id := records[0].ID

	_, err := db.CompareContracts(id, id)
	if err != ErrSameVersion {
		t.Errorf("expected ErrSameVersion, got %v", err)
	}
}

func TestCompareContracts_NotFound(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	db.SaveContract("cmpinputA1234567890123ab", "cmpoutputA1234567890123ab", "summary")
	records, _ := db.ListContracts(1)
	validID := records[0].ID

	_, err := db.CompareContracts(validID, "cv-nonexist12345678")
	if err == nil {
		t.Error("expected error for non-existent ID, got nil")
	}
}

func TestCompareContracts_AllFieldsSame(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	db.SaveContract("cmpAinputA1234567890123ab", "cmpAoutputA1234567890123ab", "version A")
	db.SaveContract("cmpBinputB1234567890123ab", "cmpBoutputB1234567890123ab", "version B")

	records, _ := db.ListContracts(2)
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}

	diff, err := db.CompareContracts(records[0].ID, records[1].ID)
	if err != nil {
		t.Fatalf("CompareContracts: %v", err)
	}
	if diff == "" {
		t.Error("expected non-empty diff string")
	}
}

func TestCompareContracts_IdenticalCopies(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	db.SaveContract("exactinput1234567890123ab", "exactoutput1234567890123ab", "exact copy")

	records, _ := db.ListContracts(0)
	if len(records) == 0 {
		t.Fatal("expected at least 1 record after SaveContract")
	}
	if len(records) == 1 {
		// Duplicate hash pair rejected → only one record exists
		_, err := db.CompareContracts(records[0].ID, records[0].ID)
		if err != ErrSameVersion {
			t.Errorf("expected ErrSameVersion for same ID, got %v", err)
		}
		return
	}

	diff, err := db.CompareContracts(records[0].ID, records[1].ID)
	if err != nil {
		t.Fatalf("CompareContracts: %v", err)
	}
	_ = diff
}

// ── SortRecords ──────────────────────────────────────────────────────────────

func TestSortRecords(t *testing.T) {
	db, cleanup := tmpDB(t)
	defer cleanup()

	hashes := [][2]string{
		{"sortAinput1234567890123abc", "sortAoutput1234567890123abc"},
		{"sortBinput1234567890123abc", "sortBoutput1234567890123abc"},
		{"sortCinput1234567890123abc", "sortCoutput1234567890123abc"},
	}
	for _, h := range hashes {
		db.SaveContract(h[0], h[1], "")
	}

	records, _ := db.ListContracts(0)

	reversed := make([]*ContractRecord, len(records))
	for i := range records {
		reversed[len(records)-1-i] = records[i]
	}

	SortRecords(reversed)

	for i := 1; i < len(reversed); i++ {
		if reversed[i-1].CreatedAt.After(reversed[i].CreatedAt) {
			t.Errorf("record at index %d is after record at index %d after SortRecords", i-1, i)
		}
	}
}

// ── Close ──────────────────────────────────────────────────────────────────

func TestClose(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "fhir-close-test-*")
	defer os.RemoveAll(tmp)

	db, _ := New(filepath.Join(tmp, "close.db"))
	if err := db.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}