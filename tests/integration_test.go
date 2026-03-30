package tests

import (
	"os"
	"simple-rdbms/internal/sql"
	"simple-rdbms/internal/storage"
	"simple-rdbms/internal/table"
	"testing"
)

func TestSQLFlow(t *testing.T) {
	filename := "integration.db"
	defer os.Remove(filename)

	pager, _ := storage.NewPager(filename)
	bpm := storage.NewBufferPoolManager(pager, 50)
	defer bpm.Close()

	// Initializing tables
	cols := []table.Column{{Name: "id", Type: "INT"}, {Name: "amount", Type: "INT"}}
	transactions, _ := table.NewTable("transactions", cols, bpm)

	// Test INSERT
	transactions.Insert([]interface{}{uint64(100), 5000})
	transactions.Insert([]interface{}{uint64(101), 2000})

	// Test SELECT
	row, err := transactions.SelectByID(101)
	if err != nil {
		t.Fatalf("Select failed: %v", err)
	}
	if row[1].(float64) != 2000 { // JSON unmarshal results in float64 for numbers
		t.Errorf("Expected 2000, got %v", row[1])
	}

	// Test JOIN logic
	cols2 := []table.Column{{Name: "id", Type: "INT"}, {Name: "status", Type: "TEXT"}}
	statuses, _ := table.NewTable("statuses", cols2, bpm)
	statuses.Insert([]interface{}{uint64(100), "SUCCESS"})
	statuses.Insert([]interface{}{uint64(101), "PENDING"})

	res, err := transactions.Join(statuses, "id", "id")
	if err != nil {
		t.Fatalf("Join failed: %v", err)
	}
	if len(res) != 2 {
		t.Errorf("Expected 2 joined rows, got %d", len(res))
	}
}

func TestParserLexer(t *testing.T) {
	input := "SELECT * FROM users JOIN profiles ON users.id = profiles.user_id WHERE id = 1"
	lexer := sql.NewLexer(input)
	parser := sql.NewParser(lexer)
	stmt, err := parser.Parse()
	if err != nil {
		t.Fatalf("Parser error: %v", err)
	}

	s, ok := stmt.(*sql.SelectStmt)
	if !ok {
		t.Fatalf("Expected SelectStmt")
	}
	if s.JoinTable != "profiles" {
		t.Errorf("Expected JOIN profiles, got %s", s.JoinTable)
	}
}
