package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"simple-rdbms/internal/storage"
	"simple-rdbms/internal/table"
	"strconv"
)

var usersTable *table.Table

func main() {
	pager, _ := storage.NewPager("web.db")
	bpm := storage.NewBufferPoolManager(pager, 100)
	
	defaultCols := []table.Column{
		{Name: "id", Type: "INT"},
		{Name: "name", Type: "TEXT"},
		{Name: "balance", Type: "INT"},
	}
	usersTable, _ = table.NewTable("users", defaultCols, bpm)

	http.HandleFunc("/api/user", handleUser)
	http.Handle("/", http.FileServer(http.Dir("./web")))

	fmt.Println("Web App running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func handleUser(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		idStr := r.URL.Query().Get("id")
		id, _ := strconv.ParseUint(idStr, 10, 64)
		row, err := usersTable.SelectByID(id)
		if err != nil {
			http.Error(w, "Record not found in RDBMS", 404)
			return
		}
		json.NewEncoder(w).Encode(row)
	} else if r.Method == "POST" {
		var body struct {
			ID      uint64 `json:"id"`
			Name    string `json:"name"`
			Balance int    `json:"balance"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		
		if body.Balance < 0 {
			http.Error(w, "Invalid transaction: Balance cannot be negative", 400)
			return
		}
		
		err := usersTable.Insert([]interface{}{body.ID, body.Name, body.Balance})
		if err != nil {
			http.Error(w, "Internal Server Error: Failed to write to storage", 500)
			return
		}
		w.WriteHeader(201)
	}
}
