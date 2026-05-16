package internal

import (
	"fmt"
	"regexp"
	"strings"
)

// SQLParser handles GRANT and REVOKE commands
// SQLParser 处理 GRANT 和 REVOKE 命令
type SQLParser struct {
	pm *PermissionManager
}

func NewSQLParser(pm *PermissionManager) *SQLParser {
	return &SQLParser{pm: pm}
}

// grantRegex matches: GRANT <action> ON <db>.<table> TO <user>
// grantRegex 匹配：GRANT <action> ON <db>.<table> TO <user>
var grantRegex = regexp.MustCompile(`(?i)^GRANT\s+(.+)\s+ON\s+([\w\-\*]+)\.([\w\-\*]+)\s+TO\s+(.+)$`)

// revokeRegex matches: REVOKE <action> ON <db>.<table> FROM <user>
// revokeRegex 匹配：REVOKE <action> ON <db>.<table> FROM <user>
var revokeRegex = regexp.MustCompile(`(?i)^REVOKE\s+(.+)\s+ON\s+([\w\-\*]+)\.([\w\-\*]+)\s+FROM\s+(.+)$`)

// Execute processes a SQL-like command
// Execute 处理类 SQL 命令
func (p *SQLParser) Execute(cmd string) error {
	cmd = strings.TrimSpace(cmd)
	cmd = strings.TrimSuffix(cmd, ";")

	if strings.HasPrefix(strings.ToUpper(cmd), "GRANT") {
		return p.handleGrant(cmd)
	} else if strings.HasPrefix(strings.ToUpper(cmd), "REVOKE") {
		return p.handleRevoke(cmd)
	}

	return fmt.Errorf("unknown command: %s", cmd)
}

func (p *SQLParser) handleGrant(cmd string) error {
	matches := grantRegex.FindStringSubmatch(cmd)
	if len(matches) != 5 {
		return fmt.Errorf("invalid GRANT syntax. Expected: GRANT <ACTION> ON <DB>.<TABLE> TO <USER>")
	}

	actionStr := matches[1]
	db := matches[2]
	table := matches[3]
	user := matches[4]

	actions := p.splitActions(actionStr)
	for _, a := range actions {
		p.pm.Grant(user, db, table, Action(a))
	}
	return nil
}

func (p *SQLParser) handleRevoke(cmd string) error {
	matches := revokeRegex.FindStringSubmatch(cmd)
	if len(matches) != 5 {
		return fmt.Errorf("invalid REVOKE syntax. Expected: REVOKE <ACTION> ON <DB>.<TABLE> FROM <USER>")
	}

	actionStr := matches[1]
	db := matches[2]
	table := matches[3]
	user := matches[4]

	actions := p.splitActions(actionStr)
	for _, a := range actions {
		p.pm.Revoke(user, db, table, Action(a))
	}
	return nil
}

func (p *SQLParser) splitActions(actionStr string) []string {
	parts := strings.Split(actionStr, ",")
	var actions []string
	for _, p := range parts {
		actions = append(actions, strings.TrimSpace(p))
	}
	return actions
}
