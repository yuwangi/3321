package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"permission-system/internal"
	"strings"
)

var pm = internal.NewPermissionManager()
var parser = internal.NewSQLParser(pm)

type CheckRequest struct {
	User     string            `json:"user"`
	Database string            `json:"database"`
	Table    string            `json:"table"`
	Actions  []internal.Action `json:"actions"`
}

type QueryRequest struct {
	Command string `json:"command"`
}

func setupRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Root route - simple greeting
	// 根路由 - 简单的问候
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Permission Management System Backend is running.\n")
	})

	// Grant/Revoke via SQL-like command
	// 通过类 SQL 命令进行授权/撤销
	mux.HandleFunc("/execute", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Only POST supported", http.StatusMethodNotAllowed)
			return
		}

		var req QueryRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Validation (requirement: 表单提交需要验证)
		// 表单提交解析验证
		if strings.TrimSpace(req.Command) == "" {
			http.Error(w, "Command cannot be empty", http.StatusBadRequest)
			return
		}

		if err := parser.Execute(req.Command); err != nil {
			http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Successfully executed: %s\n", req.Command)
		pm.DebugPrint()
	})

	// Check permission point (requirement #6)
	// 检查权限点（需求 #6）
	mux.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Only POST supported", http.StatusMethodNotAllowed)
			return
		}

		var req CheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Validation
		// 输入验证
		if req.User == "" || req.Database == "" || req.Table == "" || len(req.Actions) == 0 {
			http.Error(w, "User, Database, Table, and Actions are required", http.StatusBadRequest)
			return
		}

		has := pm.Check(req.User, req.Database, req.Table, req.Actions)

		resp := map[string]interface{}{
			"user":     req.User,
			"database": req.Database,
			"table":    req.Table,
			"actions":  req.Actions,
			"result":   has,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// Grant permission via API
	mux.HandleFunc("/grant", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Only POST supported", http.StatusMethodNotAllowed)
			return
		}

		var req CheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.User == "" || req.Database == "" || req.Table == "" || len(req.Actions) == 0 {
			http.Error(w, "User, Database, Table, and Actions are required", http.StatusBadRequest)
			return
		}

		for _, action := range req.Actions {
			pm.Grant(req.User, req.Database, req.Table, action)
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "{\"status\":\"success\", \"message\":\"Successfully granted permissions\"}\n")
	})

	// Revoke permission via API
	mux.HandleFunc("/revoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Only POST supported", http.StatusMethodNotAllowed)
			return
		}

		var req CheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.User == "" || req.Database == "" || req.Table == "" || len(req.Actions) == 0 {
			http.Error(w, "User, Database, Table, and Actions are required", http.StatusBadRequest)
			return
		}

		for _, action := range req.Actions {
			pm.Revoke(req.User, req.Database, req.Table, action)
		}

		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "{\"status\":\"success\", \"message\":\"Successfully revoked permissions\"}\n")
	})

	return mux
}

func main() {
	mux := setupRouter()
	fmt.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
