package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"permission-system/internal"
	"testing"
)

func TestExecuteEndpoint(t *testing.T) {
	mux := setupRouter()

	reqBody := `{"command": "GRANT SELECT ON myDB.myTable TO alice"}`
	req, _ := http.NewRequest("POST", "/execute", bytes.NewBuffer([]byte(reqBody)))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Verify the backend manager actually updated
	if !pm.Check("alice", "mydb", "mytable", []internal.Action{internal.SELECT}) {
		t.Errorf("The manager did not grant correctly via /execute")
	}
}

func TestCheckEndpoint(t *testing.T) {
	mux := setupRouter()

	pm.Grant("bob", "testdb", "testtable", internal.INSERT)

	checkReq := CheckRequest{
		User:     "bob",
		Database: "testdb",
		Table:    "testtable",
		Actions:  []internal.Action{internal.INSERT},
	}
	body, _ := json.Marshal(checkReq)

	req, _ := http.NewRequest("POST", "/check", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var resp map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&resp)

	if resp["result"] != true {
		t.Errorf("Expected result true but got false, resp: %v", resp)
	}
}

func TestGrantRevokeEndpoints(t *testing.T) {
	mux := setupRouter()

	// Testing /grant
	grantReq := CheckRequest{
		User:     "charlie",
		Database: "db2",
		Table:    "tab2",
		Actions:  []internal.Action{internal.DROP},
	}
	body, _ := json.Marshal(grantReq)

	req, _ := http.NewRequest("POST", "/grant", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("/grant returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	if !pm.Check("charlie", "db2", "tab2", []internal.Action{internal.DROP}) {
		t.Errorf("The manager did not grant correctly via /grant")
	}

	// Testing /revoke
	revokeReq := CheckRequest{
		User:     "charlie",
		Database: "db2",
		Table:    "tab2",
		Actions:  []internal.Action{internal.DROP},
	}
	rbody, _ := json.Marshal(revokeReq)

	req2, _ := http.NewRequest("POST", "/revoke", bytes.NewBuffer(rbody))
	req2.Header.Set("Content-Type", "application/json")

	rr2 := httptest.NewRecorder()
	mux.ServeHTTP(rr2, req2)

	if status := rr2.Code; status != http.StatusOK {
		t.Errorf("/revoke returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	if pm.Check("charlie", "db2", "tab2", []internal.Action{internal.DROP}) {
		t.Errorf("The manager did not revoke correctly via /revoke")
	}
}
