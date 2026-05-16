package internal

import (
	"sync"
	"testing"
)

func TestPermissionManager(t *testing.T) {
	pm := NewPermissionManager()

	// 1. Basic Grant and Check
	// 1. 基本的授权和检查
	pm.Grant("alice", "db1", "table1", SELECT)
	if !pm.Check("alice", "db1", "table1", []Action{SELECT}) {
		t.Errorf("Alice should have SELECT on db1.table1")
	}

	// 2. Hierarchical Check (Database level covers Table level)
	// 2. 层级检查（数据库级别覆盖表级别）
	pm.Grant("alice", "db1", "*", INSERT)
	if !pm.Check("alice", "db1", "table1", []Action{INSERT}) {
		t.Errorf("Alice should have INSERT on db1.table1 via db1.*")
	}

	// 3. Hierarchical Check (Global level covers everything)
	// 3. 层级检查（全局级别覆盖所有）
	pm.Grant("alice", "*", "*", DROP)
	if !pm.Check("alice", "db2", "table2", []Action{DROP}) {
		t.Errorf("Alice should have DROP on any table via *.*")
	}

	// 4. Override Cleanup (Heigher level removes lower level)
	// 4. 覆盖清理（更高级别移除低级别）
	// alice has db1.table1 SELECT. Now grant db1.* SELECT.
	pm.Grant("alice", "db1", "*", SELECT)
	// Internally, selection on db1.table1 should be removed
	// 内部的 db1.table1 SELECT 应该被移除
	if _, ok := pm.storage["alice"]["db1"]["table1"]; ok {
		if pm.storage["alice"]["db1"]["table1"][SELECT] {
			t.Errorf("Lower level SELECT should have been cleaned up")
		}
	}

	// 5. Case-insensitivity
	// 5. 大小写不敏感
	pm.Grant("BOB", "MyDb", "MyTable", "select")
	if !pm.Check("bob", "mydb", "mytable", []Action{"SELECT"}) {
		t.Errorf("Permission check should be case-insensitive")
	}
}

func TestSQLParser(t *testing.T) {
	pm := NewPermissionManager()
	parser := NewSQLParser(pm)

	// Test Grant
	err := parser.Execute("GRANT SELECT, INSERT ON db1.table1 TO charlie")
	if err != nil {
		t.Fatalf("Failed to execute GRANT: %v", err)
	}

	if !pm.Check("charlie", "db1", "table1", []Action{SELECT, INSERT}) {
		t.Errorf("Charlie should have SELECT and INSERT")
	}

	// Test Revoke
	err = parser.Execute("REVOKE SELECT ON db1.table1 FROM charlie")
	if err != nil {
		t.Fatalf("Failed to execute REVOKE: %v", err)
	}

	if pm.Check("charlie", "db1", "table1", []Action{SELECT}) {
		t.Errorf("Charlie should NOT have SELECT anymore")
	}
	if !pm.Check("charlie", "db1", "table1", []Action{INSERT}) {
		t.Errorf("Charlie should still have INSERT")
	}
}

func TestPermissionManager_AllActionTypes(t *testing.T) {
	pm := NewPermissionManager()
	actions := []Action{
		SHOW, SELECT, INSERT, ALTER, CREATE, DROP, TRUNCATE, OPTIMIZE,
		KILL_QUERY, MOVE_PARTITION_BETWEEN_SHARDS, SYSTEM, DICT_GET, INTROSPECTION,
	}

	for _, action := range actions {
		pm.Grant("all_action_user", "db1", "t1", action)
		if !pm.Check("all_action_user", "db1", "t1", []Action{action}) {
			t.Errorf("Failed to check permission for action: %v", action)
		}
	}
}

func TestPermissionManager_BoundaryConditions(t *testing.T) {
	pm := NewPermissionManager()

	// Test with empty strings
	pm.Grant("", "", "", SELECT)
	if !pm.Check("", "", "", []Action{SELECT}) {
		t.Errorf("Failed on empty names")
	}

	// Test case insensitivity on boundary with asterisks
	pm.Grant("user1", "DB1", "*", "insert")
	if !pm.Check("USER1", "db1", "Table1", []Action{"INSERT"}) {
		t.Errorf("Failed on case insensitivity and asterisk boundary")
	}
}

func TestPermissionManager_Concurrency(t *testing.T) {
	pm := NewPermissionManager()
	var wg sync.WaitGroup

	numGoroutines := 100

	// Start concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			user := "user_seq"
			db := "db_seq"
			table := "table_seq"

			pm.Grant(user, db, table, SELECT)
			pm.Check(user, db, table, []Action{SELECT})
			pm.Grant(user, db, "*", INSERT)
			pm.Check(user, db, table, []Action{INSERT})
			pm.Revoke(user, db, table, SELECT)
			pm.Check(user, db, table, []Action{SELECT})
		}(i)
	}

	wg.Wait()
}

func TestPermissionManager_RevokeCheck(t *testing.T) {
	pm := NewPermissionManager()

	pm.Grant("userA", "dbA", "tabA", SELECT)
	pm.Grant("userA", "dbA", "tabA", INSERT)

	if !pm.Check("userA", "dbA", "tabA", []Action{SELECT, INSERT}) {
		t.Errorf("Missing initial permissions")
	}

	pm.Revoke("userA", "dbA", "tabA", SELECT)

	if pm.Check("userA", "dbA", "tabA", []Action{SELECT}) {
		t.Errorf("SELECT should be revoked")
	}
	if !pm.Check("userA", "dbA", "tabA", []Action{INSERT}) {
		t.Errorf("INSERT should still exist")
	}

	pm.Revoke("userA", "dbA", "tabA", INSERT)
	if pm.Check("userA", "dbA", "tabA", []Action{INSERT}) {
		t.Errorf("INSERT should be revoked")
	}

	// Cleanup should remove user completely from storage if empty
	pm.mu.RLock()
	if len(pm.storage["usera"]) != 0 {
		t.Errorf("Storage for usera should be fully empty after complete revoke")
	}
	pm.mu.RUnlock()
}

func TestPermissionManager_MultiUser(t *testing.T) {
	pm := NewPermissionManager()

	pm.Grant("userX", "common_db", "common_table", SELECT)
	pm.Grant("userY", "common_db", "common_table", INSERT)

	if pm.Check("userX", "common_db", "common_table", []Action{INSERT}) {
		t.Errorf("userX should not have userY's perm")
	}
	if !pm.Check("userX", "common_db", "common_table", []Action{SELECT}) {
		t.Errorf("userX should have SELECT")
	}

	if pm.Check("userY", "common_db", "common_table", []Action{SELECT}) {
		t.Errorf("userY should not have userX's perm")
	}
	if !pm.Check("userY", "common_db", "common_table", []Action{INSERT}) {
		t.Errorf("userY should have INSERT")
	}
}
