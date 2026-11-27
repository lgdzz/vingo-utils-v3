// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/25
// 描述：方法适配器
// *****************************************************************************

package db

import (
	"gorm.io/gorm"
)

// ColumnOption 字段定义
type ColumnOption struct {
	Name          string  // 字段名
	Type          string  // 逻辑类型：string/text/int/bigint/float/decimal/bool/date/datetime/json/blob，或数据库原生类型
	Length        int     // 字符串长度
	Precision     int     // 数值精度
	Scale         int     // 小数位
	Nullable      bool    // 是否允许 NULL
	PrimaryKey    bool    // 是否主键（单字段）
	AutoIncrement bool    // 是否自增
	Default       *string // 默认值，nil 表示不设置
	Comment       string  // 字段注释
}

// TableOption 数据表定义
type TableOption struct {
	Name        string         // 表名
	Comment     string         // 表注释
	Columns     []ColumnOption // 字段列表
	PrimaryKeys []string       // 联合主键字段（与 ColumnOption.PrimaryKey 合并）
}

type Adapter interface {
	// GetDatabaseName 获取当前数据库名称
	GetDatabaseName() (string, error)
	// GetTableComment 查询表注释
	GetTableComment(dbName, tableName string) (string, error)

	// GetDatabases 查询数据库列表
	GetDatabases() ([]DatabaseInfo, error)
	// GetTables 查询数据库数据表列表
	GetTables() ([]TableInfo, error)
	// GetColumns 查询数据库数据表字段列表
	GetColumns(tableName string) ([]Column, error)
	// GetTableDDL 查询建表语句
	GetTableDDL(tableName string) (string, error)

	// DDLCreateTable 新建表
	DDLCreateTable(option TableOption) error
	// DDLDropTable 删除表
	DDLDropTable(tableName string) error
	// DDLRenameTable 重命名表
	DDLRenameTable(oldName, newName string) error
	// DDLAlterTableComment 修改表注释
	DDLAlterTableComment(tableName, comment string) error
	// DDLAddColumn 新增字段
	DDLAddColumn(tableName string, column ColumnOption) error
	// DDLModifyColumn 修改字段类型/空值/默认值/注释
	DDLModifyColumn(tableName string, column ColumnOption) error
	// DDLRenameColumn 重命名字段
	DDLRenameColumn(tableName, oldName, newName string) error
	// DDLDropColumn 删除字段
	DDLDropColumn(tableName, columnName string) error
	// DDLAlterColumnComment 仅修改字段注释
	DDLAlterColumnComment(tableName, columnName, comment string) error
	// DDLAddPrimaryKey 添加主键（支持联合主键）
	DDLAddPrimaryKey(tableName string, columns ...string) error
	// DDLDropPrimaryKey 删除主键
	DDLDropPrimaryKey(tableName string) error

	// Book 生成数据库字典
	Book() string
	// ModelFiles 生成模型文件
	ModelFiles(tableNames ...string) (bool, error)

	// QueryWhereFindInSet 构造 FIND_IN_SET 查询条件
	QueryWhereFindInSet(db *gorm.DB, query TextSlice, column string) *gorm.DB

	// JsonExtract 提取 JSON 字段作为查询字段
	JsonExtract(column string, key string) string

	// CountWithCondition 构造条件计数表达式
	CountWithCondition(condition string) string
	// SumWithCondition 构造条件求和表达式
	SumWithCondition(condition string, column string) string
	// AvgWithCondition 构造条件平均值表达式
	AvgWithCondition(condition string, column string) string
	// GroupExpr 构造分组聚合表达式
	GroupExpr(column string, defaultValue ...string) string
	// DistinctCount 构造去重计数表达式
	DistinctCount(column string) string
	// ColumnGroupCountExpr 构造按字段分组计数表达式
	ColumnGroupCountExpr(column string, category ...string) string
	// ColumnGroupSumExpr 构造按字段分组求和表达式
	ColumnGroupSumExpr(sumColumn string, conditionColumn string, category ...string) string
	// Total 构造汇总统计表达式
	Total(db *gorm.DB, exprMap map[string]string) map[string]any

	// QI 引用标识符
	QI(field string) string
	// AF 根据兼容模式自动拼接别名字段，如：`a`.`name` 或 "a"."name"
	AF(alias string, field string) string
	// AFSelect 拼接别名SELECT字段列表
	AFSelect(...AFGroup) string

	// Compare 构造比较表达式
	Compare(column string, operator string, value any, typ CastType) string
}

type AFGroup struct {
	Alias string
	Field []string
}
