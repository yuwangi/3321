package internal

import "strings"

// Action represents a specific permission point
// Action 表示具体的权限点
type Action string

const (
	SHOW                          Action = "SHOW"
	SELECT                        Action = "SELECT"
	INSERT                        Action = "INSERT"
	ALTER                         Action = "ALTER"
	CREATE                        Action = "CREATE"
	DROP                          Action = "DROP"
	TRUNCATE                      Action = "TRUNCATE"
	OPTIMIZE                      Action = "OPTIMIZE"
	KILL_QUERY                    Action = "KILL_QUERY"
	MOVE_PARTITION_BETWEEN_SHARDS Action = "MOVE_PARTITION_BETWEEN_SHARDS"
	SYSTEM                        Action = "SYSTEM"
	DICT_GET                      Action = "DICT_GET"
	INTROSPECTION                 Action = "INTROSPECTION"
)

// PermissionLevel represents the scope of the permission
// PermissionLevel 表示权限的范围
type PermissionLevel int

const (
	LevelGlobal   PermissionLevel = iota // *.*
	LevelDatabase                        // db.*
	LevelTable                           // db.table
)

// NormalizeAction converts action string to a standard format for case-insensitive comparison
// NormalizeAction 将权限点字符串转换为标准格式，用于大小写不敏感的比较
func NormalizeAction(a string) Action {
	return Action(strings.ToUpper(strings.TrimSpace(a)))
}

// NormalizeName converts db/table name to lowercase
// NormalizeName 将数据库/表名转换为小写
func NormalizeName(n string) string {
	return strings.ToLower(strings.TrimSpace(n))
}
