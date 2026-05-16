package internal

import (
	"fmt"
	"sync"
)

// PermissionManager handles in-memory storage of permissions
type PermissionManager struct {
	// storage: User -> DB -> Table -> set of Actions
	storage map[string]map[string]map[string]map[Action]bool
	mu      sync.RWMutex
}

func NewPermissionManager() *PermissionManager {
	return &PermissionManager{
		storage: make(map[string]map[string]map[string]map[Action]bool),
	}
}

// Grant adds a permission and performs override cleanup
func (pm *PermissionManager) Grant(user, db, table string, action Action) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	user = NormalizeName(user)
	db = NormalizeName(db)
	table = NormalizeName(table)
	action = NormalizeAction(string(action))

	if _, exists := pm.storage[user]; !exists {
		pm.storage[user] = make(map[string]map[string]map[Action]bool)
	}

	if pm.hasHigherLevel(user, db, table, action) {
		return
	}

	if _, exists := pm.storage[user][db]; !exists {
		pm.storage[user][db] = make(map[string]map[Action]bool)
	}
	if _, exists := pm.storage[user][db][table]; !exists {
		pm.storage[user][db][table] = make(map[Action]bool)
	}
	pm.storage[user][db][table][action] = true

	pm.cleanupLowerLevels(user, db, table, action)
}

// Revoke removes a specific permission
func (pm *PermissionManager) Revoke(user, db, table string, action Action) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	user = NormalizeName(user)
	db = NormalizeName(db)
	table = NormalizeName(table)
	action = NormalizeAction(string(action))

	if u, ok := pm.storage[user]; ok {
		if d, ok := u[db]; ok {
			if t, ok := d[table]; ok {
				delete(t, action)
				if len(t) == 0 {
					delete(d, table)
				}
				if len(d) == 0 {
					delete(u, db)
				}
				if len(u) == 0 {
					delete(pm.storage, user)
				}
			}
		}
	}
}

// Check verifies if a user has the required actions for a given db/table
func (pm *PermissionManager) Check(user, db, table string, required []Action) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	user = NormalizeName(user)
	db = NormalizeName(db)
	table = NormalizeName(table)

	for _, action := range required {
		action = NormalizeAction(string(action))
		if !pm.hasPermission(user, db, table, action) {
			return false
		}
	}
	return true
}

func (pm *PermissionManager) hasPermission(user, db, table string, action Action) bool {
	userStorage, ok := pm.storage[user]
	if !ok {
		return false
	}

	if globalDB, ok := userStorage["*"]; ok {
		if globalTable, ok := globalDB["*"]; ok {
			if globalTable[action] {
				return true
			}
		}
	}

	if table == "*" {
		return false
	}
	if dbStorage, ok := userStorage[db]; ok {
		if tableAll, ok := dbStorage["*"]; ok {
			if tableAll[action] {
				return true
			}
		}
	}

	if dbStorage, ok := userStorage[db]; ok {
		if tableItems, ok := dbStorage[table]; ok {
			if tableItems[action] {
				return true
			}
		}
	}

	return false
}

func (pm *PermissionManager) hasHigherLevel(user, db, table string, action Action) bool {
	userStorage := pm.storage[user]

	if table != "*" && db != "*" {
		if dbStorage, ok := userStorage[db]; ok {
			if tableAll, ok := dbStorage["*"]; ok && tableAll[action] {
				return true
			}
		}
	}

	if db != "*" || table != "*" {
		if globalDB, ok := userStorage["*"]; ok {
			if globalTable, ok := globalDB["*"]; ok && globalTable[action] {
				return true
			}
		}
	}

	return false
}

func (pm *PermissionManager) cleanupLowerLevels(user, db, table string, action Action) {
	userStorage := pm.storage[user]

	if db == "*" && table == "*" {
		for dName, databases := range userStorage {
			for tName, tables := range databases {
				if dName == "*" && tName == "*" {
					continue
				}
				delete(tables, action)
				if len(tables) == 0 {
					delete(databases, tName)
				}
			}
			if len(databases) == 0 {
				delete(userStorage, dName)
			}
		}
	} else if table == "*" {
		if databases, ok := userStorage[db]; ok {
			for tName, tables := range databases {
				if tName == "*" {
					continue
				}
				delete(tables, action)
				if len(tables) == 0 {
					delete(databases, tName)
				}
			}
		}
	}
}

func (pm *PermissionManager) DebugPrint() {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	fmt.Printf("Current Permissions Structure: %+v\n", pm.storage)
}
