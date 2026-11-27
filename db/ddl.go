// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/11/27
// 描述：数据表与字段结构变更通用实现
// *****************************************************************************

package db

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"gorm.io/gorm"
)

// ddlDialect 描述各数据库 DDL 方言差异
type ddlDialect struct {
	mysqlStyle         bool                                                     // 是否使用 MySQL 风格 DDL
	quote              func(string) string                                      // 引用标识符
	table              func(string) string                                      // 引用表名
	column             func(ColumnOption) string                                // 构造字段定义
	quoteList          func([]string) string                                    // 引用标识符列表
	primaryKeys        func(TableOption) []string                               // 收集主键字段
	alterColumnComment func(*gorm.DB, ddlDialect, string, string, string) error // 修改字段注释
}

// ddlAPI 提供各数据库共用的表与字段结构变更方法
type ddlAPI struct {
	db      *gorm.DB
	dialect ddlDialect
}

// newDDLAPI 创建通用 DDL 方法集
func newDDLAPI(db *gorm.DB, dialect ddlDialect) ddlAPI {
	return ddlAPI{db: db, dialect: dialect}
}

// ddlIsSafeType 校验原生类型字符串是否只包含安全字符
func ddlIsSafeType(typ string) bool {
	for _, r := range typ {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == ' ' || r == '(' || r == ')' || r == ',' {
			continue
		}
		return false
	}
	return typ != ""
}

// ddlDefaultClause 构造 DEFAULT 子句，关键字与数值保持原样，其余按字符串转义
func ddlDefaultClause(value *string) string {
	if value == nil {
		return ""
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return ""
	}

	upper := strings.ToUpper(text)
	if upper == "NULL" || upper == "TRUE" || upper == "FALSE" || upper == "CURRENT_TIMESTAMP" ||
		strings.HasPrefix(upper, "CURRENT_TIMESTAMP(") || strings.HasPrefix(upper, "NOW(") {
		return " DEFAULT " + text
	}
	if _, err := strconv.ParseFloat(text, 64); err == nil {
		return " DEFAULT " + text
	}
	return " DEFAULT " + quoteLiteral(text)
}

// ddlCommentColumn 使用 COMMENT ON COLUMN 修改字段注释
func ddlCommentColumn(db *gorm.DB, d ddlDialect, tableName, columnName, comment string) error {
	sqlText := "COMMENT ON COLUMN " + d.table(tableName) + "." + d.quote(columnName) + " IS " + quoteLiteral(comment)
	return db.Exec(sqlText).Error
}

// DDLCreateTable 新建表
func (s ddlAPI) DDLCreateTable(option TableOption) error {
	if strings.TrimSpace(option.Name) == "" {
		return fmt.Errorf("表名不能为空")
	}
	if len(option.Columns) == 0 {
		return fmt.Errorf("字段列表不能为空")
	}

	d := s.dialect
	definitions := make([]string, 0, len(option.Columns)+1)
	for _, column := range option.Columns {
		definitions = append(definitions, d.column(column))
	}
	if keys := d.primaryKeys(option); len(keys) > 0 {
		definitions = append(definitions, "PRIMARY KEY ("+d.quoteList(keys)+")")
	}

	table := d.table(option.Name)
	createSQL := "CREATE TABLE " + table + " (\n" + strings.Join(definitions, ",\n") + ")"
	if d.mysqlStyle && option.Comment != "" {
		createSQL += " COMMENT=" + quoteLiteral(option.Comment)
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(createSQL).Error; err != nil {
			return err
		}
		if d.mysqlStyle {
			return nil
		}
		if option.Comment != "" {
			sqlText := "COMMENT ON TABLE " + table + " IS " + quoteLiteral(option.Comment)
			if err := tx.Exec(sqlText).Error; err != nil {
				return err
			}
		}
		for _, column := range option.Columns {
			if column.Comment != "" {
				sqlText := "COMMENT ON COLUMN " + table + "." + d.quote(column.Name) + " IS " + quoteLiteral(column.Comment)
				if err := tx.Exec(sqlText).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// DDLDropTable 删除表
func (s ddlAPI) DDLDropTable(tableName string) error {
	return s.db.Exec("DROP TABLE " + s.dialect.table(tableName)).Error
}

// DDLRenameTable 重命名表
func (s ddlAPI) DDLRenameTable(oldName, newName string) error {
	sqlText := "ALTER TABLE " + s.dialect.table(oldName) + " RENAME TO " + s.dialect.quote(newName)
	return s.db.Exec(sqlText).Error
}

// DDLAlterTableComment 修改表注释
func (s ddlAPI) DDLAlterTableComment(tableName, comment string) error {
	d := s.dialect
	if d.mysqlStyle {
		sqlText := "ALTER TABLE " + d.table(tableName) + " COMMENT = " + quoteLiteral(comment)
		return s.db.Exec(sqlText).Error
	}
	sqlText := "COMMENT ON TABLE " + d.table(tableName) + " IS " + quoteLiteral(comment)
	return s.db.Exec(sqlText).Error
}

// DDLAddColumn 新增字段
func (s ddlAPI) DDLAddColumn(tableName string, column ColumnOption) error {
	if strings.TrimSpace(column.Name) == "" {
		return fmt.Errorf("字段名不能为空")
	}

	d := s.dialect
	table := d.table(tableName)
	sqlText := "ALTER TABLE " + table + " ADD COLUMN " + d.column(column)

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(sqlText).Error; err != nil {
			return err
		}
		if d.mysqlStyle || column.Comment == "" {
			return nil
		}
		commentSQL := "COMMENT ON COLUMN " + table + "." + d.quote(column.Name) + " IS " + quoteLiteral(column.Comment)
		return tx.Exec(commentSQL).Error
	})
}

// DDLModifyColumn 修改字段类型/空值/默认值/注释
func (s ddlAPI) DDLModifyColumn(tableName string, column ColumnOption) error {
	if strings.TrimSpace(column.Name) == "" {
		return fmt.Errorf("字段名不能为空")
	}

	d := s.dialect
	table := d.table(tableName)
	if d.mysqlStyle {
		sqlText := "ALTER TABLE " + table + " MODIFY COLUMN " + d.column(column)
		return s.db.Exec(sqlText).Error
	}

	name := d.quote(column.Name)
	// 自增属性在新建表时指定，修改字段仅调整基础类型，不重建序列
	typ := pgsqlDDLType(column)

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("ALTER TABLE " + table + " ALTER COLUMN " + name + " TYPE " + typ).Error; err != nil {
			return err
		}
		if column.Nullable {
			if err := tx.Exec("ALTER TABLE " + table + " ALTER COLUMN " + name + " DROP NOT NULL").Error; err != nil {
				return err
			}
		} else if err := tx.Exec("ALTER TABLE " + table + " ALTER COLUMN " + name + " SET NOT NULL").Error; err != nil {
			return err
		}
		if !column.AutoIncrement {
			if column.Default == nil {
				if err := tx.Exec("ALTER TABLE " + table + " ALTER COLUMN " + name + " DROP DEFAULT").Error; err != nil {
					return err
				}
			} else {
				value := strings.TrimPrefix(ddlDefaultClause(column.Default), " DEFAULT ")
				if err := tx.Exec("ALTER TABLE " + table + " ALTER COLUMN " + name + " SET DEFAULT " + value).Error; err != nil {
					return err
				}
			}
		}
		if column.Comment != "" {
			return ddlCommentColumn(tx, d, tableName, column.Name, column.Comment)
		}
		return nil
	})
}

// DDLRenameColumn 重命名字段
func (s ddlAPI) DDLRenameColumn(tableName, oldName, newName string) error {
	sqlText := "ALTER TABLE " + s.dialect.table(tableName) + " RENAME COLUMN " + s.dialect.quote(oldName) + " TO " + s.dialect.quote(newName)
	return s.db.Exec(sqlText).Error
}

// DDLDropColumn 删除字段
func (s ddlAPI) DDLDropColumn(tableName, columnName string) error {
	sqlText := "ALTER TABLE " + s.dialect.table(tableName) + " DROP COLUMN " + s.dialect.quote(columnName)
	return s.db.Exec(sqlText).Error
}

// DDLAlterColumnComment 仅修改字段注释
func (s ddlAPI) DDLAlterColumnComment(tableName, columnName, comment string) error {
	return s.dialect.alterColumnComment(s.db, s.dialect, tableName, columnName, comment)
}

// DDLAddPrimaryKey 添加主键（支持联合主键）
func (s ddlAPI) DDLAddPrimaryKey(tableName string, columns ...string) error {
	if len(columns) == 0 {
		return fmt.Errorf("主键字段不能为空")
	}
	sqlText := "ALTER TABLE " + s.dialect.table(tableName) + " ADD PRIMARY KEY (" + s.dialect.quoteList(columns) + ")"
	return s.db.Exec(sqlText).Error
}

// DDLDropPrimaryKey 删除主键
func (s ddlAPI) DDLDropPrimaryKey(tableName string) error {
	d := s.dialect
	table := d.table(tableName)
	if d.mysqlStyle {
		return s.db.Exec("ALTER TABLE " + table + " DROP PRIMARY KEY").Error
	}

	var constraint sql.NullString
	err := s.db.Raw(`
		SELECT conname
		FROM pg_constraint
		WHERE conrelid = to_regclass(?)::oid AND contype = 'p'
	`, tableName).Scan(&constraint).Error
	if err != nil {
		return err
	}
	if !constraint.Valid {
		return nil
	}
	sqlText := "ALTER TABLE " + table + " DROP CONSTRAINT " + d.quote(constraint.String)
	return s.db.Exec(sqlText).Error
}
