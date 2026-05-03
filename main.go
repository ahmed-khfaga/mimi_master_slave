package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

var isMaster bool

var slaves = []string{
	"http://localhost:8001",
	"http://localhost:8002",
	"http://localhost:5235",
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run . <port> <master/slave>")
		return
	}

	port := os.Args[1]
	role := os.Args[2]

	InitDB(port) // da connection bta3 db

	if role == "master" {
		isMaster = true
	}
	http.HandleFunc("/create-table", createTableHandler)
	http.HandleFunc("/insert", insertHandler)
	http.HandleFunc("/select", selectHandler)
	http.HandleFunc("/replicate", replicateHandler)
	http.HandleFunc("/replicate-create", replicateCreateHandler)
	http.HandleFunc("/drop-table", dropTableHandler)
	http.HandleFunc("/delete", deleteHandler)
	http.HandleFunc("/replicate-delete", replicateDeleteHandler)

	fmt.Println("Running on port", port, "| role:", role)
	http.ListenAndServe(":"+port, nil)
}

//////////////////////
// CREATE TABLE
//////////////////////

func createTableHandler(w http.ResponseWriter, r *http.Request) {

	if !isMaster {
		w.Write([]byte(" Write not allowed on slave"))
		return
	}
	var req struct {
		Name    string   `json:"name"`
		Columns []string `json:"columns"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	CreateTable(req.Name, req.Columns)

	// replicate لو master
	if isMaster {
		body, _ := json.Marshal(req)
		replicateCreateTable(body)
	}

	w.Write([]byte("Table created"))
}

func replicateCreateTable(data []byte) {
	for _, slave := range slaves {
		_, err := http.Post(slave+"/replicate-create", "application/json", bytes.NewBuffer(data))
		if err != nil {
			fmt.Println("Slave down:", slave)
			continue // kml 3ady brdo
		}
	}
}

func replicateCreateHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string   `json:"name"`
		Columns []string `json:"columns"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	CreateTable(req.Name, req.Columns)

	w.Write([]byte("Table replicated"))
}

//////////////////////
// INSERT
//////////////////////

func insertHandler(w http.ResponseWriter, r *http.Request) {

	if !isMaster {
		w.Write([]byte(" Write not allowed on slave"))
		return
	}

	var req struct {
		Table  string            `json:"table"`
		Record map[string]string `json:"record"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	Insert(req.Table, req.Record)

	// replicate لو master
	if isMaster {
		body, _ := json.Marshal(req)
		replicateToSlaves(body)
	}

	w.Write([]byte("Inserted"))
}

func replicateToSlaves(data []byte) {
	for _, slave := range slaves {
		_, err := http.Post(slave+"/replicate", "application/json", bytes.NewBuffer(data))
		if err != nil {
			fmt.Println("Slave down:", slave)
			continue // kml 3ady
		}
	}
}

func replicateHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Table  string            `json:"table"`
		Record map[string]string `json:"record"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	Insert(req.Table, req.Record)

	w.Write([]byte("Replicated"))
}

//////////////////////
// SELECT
//////////////////////

func selectHandler(w http.ResponseWriter, r *http.Request) {
	table := r.URL.Query().Get("table")

	data := Select(table)

	json.NewEncoder(w).Encode(data)
}

// //
// drop db
// //
func dropTableHandler(w http.ResponseWriter, r *http.Request) {

	if !isMaster {
		w.Write([]byte(" Only master can drop tables"))
		return
	}

	var req struct {
		Table string `json:"table"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	err := DropTable(req.Table)
	if err != nil {
		fmt.Println("Drop error:", err)
		w.Write([]byte("Error dropping table"))
		return
	}

	// replicate
	body, _ := json.Marshal(req)
	for _, slave := range slaves {
		http.Post(slave+"/replicate-drop", "application/json", bytes.NewBuffer(body))
	}

	w.Write([]byte("Table dropped"))
}

func replicateDropHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Table string `json:"table"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	DropTable(req.Table)

	w.Write([]byte("Replicated drop"))
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {

	if !isMaster {
		w.Write([]byte(" Delete not allowed on slave"))
		return
	}

	var req struct {
		Table string `json:"table"`
		ID    string `json:"id"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	err := DeleteRow(req.Table, req.ID)
	if err != nil {
		fmt.Println("Delete error:", err)
		w.Write([]byte("Error deleting row"))
		return
	}

	// replicate
	body, _ := json.Marshal(req)
	for _, slave := range slaves {
		http.Post(slave+"/replicate-delete", "application/json", bytes.NewBuffer(body))
	}

	w.Write([]byte("Row deleted"))
}

func replicateDeleteHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Table string `json:"table"`
		ID    string `json:"id"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	DeleteRow(req.Table, req.ID)

	w.Write([]byte("Replicated delete"))
}
