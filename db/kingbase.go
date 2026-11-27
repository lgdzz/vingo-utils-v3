// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/25
// 描述：人大金仓数据库
// | 模式         | 参数             | 兼容对象       | 适合场景           |
// | ---------- | -------------- | ---------- | -------------- |
// | **PG**     | `pg` / `0`     | PostgreSQL | PostgreSQL 系应用 |
// | **Oracle** | `oracle` / `1` | Oracle     | Oracle 迁移      |
// | **MySQL**  | `mysql` / `2`  | MySQL      | MySQL 迁移       |
// *****************************************************************************

package db

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/duke-git/lancet/v2/slice"
	"github.com/duke-git/lancet/v2/strutil"
	"github.com/lgdzz/vingo-utils-v3/db/book"
	"github.com/lgdzz/vingo-utils-v3/db/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewKingBase(config Config) *Api {
	config.StringValue(&config.Host, "127.0.0.1")
	config.StringValue(&config.Port, "54321")
	config.StringValue(&config.Username, "system")
	config.StringValue(&config.Password, "123456")
	config.StringValue(&config.Charset, "utf8mb4")
	config.StringValue(&config.Schema, "public")
	config.StringValue(&config.Mode, "pg")
	config.IntValue(&config.ConnectTimeout, 5)
	config.IntValue(&config.MaxIdleConns, 10)
	config.IntValue(&config.MaxOpenConns, 100)

	var dbApi = Api{
		Config: config,
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable search_path=%s connect_timeout=%d TimeZone=Asia/Shanghai", config.Host, config.Port, config.Username, config.Password, config.Dbname, config.Schema, config.ConnectTimeout)

	dialector := &CustomDialector{
		Dialector:  postgres.Open(dsn),
		DriverName: config.Driver,
		ModeName:   config.Mode,
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer（日志输出的目标，前缀和日志包含的内容——译者注）
			logger.Config{
				SlowThreshold:             time.Second, // 慢 SQL 阈值
				LogLevel:                  logger.Warn, // 日志级别
				IgnoreRecordNotFoundError: true,        // 忽略ErrRecordNotFound（记录未找到）错误
				Colorful:                  true,        // 禁用彩色打印
			},
		),
		NowFunc: func() time.Time {
			loc, _ := time.LoadLocation("Asia/Shanghai")
			return time.Now().In(loc)
		},
	})
	if err != nil {
		panic("Error to Db connection, err: " + err.Error())
	}

	// 连接池配置
	sqlDB, err := db.DB()
	if err != nil {
		panic("Error to get sql.DB, err: " + err.Error())
	}
	// 最大空闲数
	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	// 最大连接数
	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	// 连接最大存活时长
	sqlDB.SetConnMaxLifetime(60 * time.Minute)

	if config.InitAfter != nil {
		config.InitAfter(db)
	}

	dbApi.DB = db
	return &dbApi
}

type KingBaseAdapter struct {
	db     *gorm.DB
	config *Config
	ddlAPI
}

func NewKingBaseAdapter(db *gorm.DB, config *Config) *KingBaseAdapter {
	api := &KingBaseAdapter{db: db, config: config}
	api.ddlAPI = newDDLAPI(db, api.ddlDialect())
	return api
}

func (s *KingBaseAdapter) GetDatabases() ([]DatabaseInfo, error) {
	var databases = make([]DatabaseInfo, 0)

	err := s.db.Raw(`
		SELECT
			d.datname AS name,
			pg_encoding_to_char(d.encoding) AS charset,
			d.datcollate AS collation,
			pg_database_size(d.datname) AS size
		FROM pg_database d
		WHERE d.datallowconn = true
		ORDER BY d.datname
	`).Scan(&databases).Error

	return databases, err
}

func (s *KingBaseAdapter) GetTables() ([]TableInfo, error) {
	var tables = make([]TableInfo, 0)

	err := s.db.Raw(`
		SELECT
			c.relname AS name,
			n.nspname AS "schema",
			CASE
				WHEN c.relkind = 'r' THEN 'BASE TABLE'
				WHEN c.relkind = 'p' THEN 'PARTITIONED TABLE'
				ELSE c.relkind::text
			END AS type,
			COALESCE(obj_description(c.oid, 'pg_class'), '') AS comment,
			COALESCE(c.reltuples::bigint, 0) AS "rows",
			COALESCE(pg_total_relation_size(c.oid), 0) AS size,
			'' AS charset,
			'' AS collation
		FROM pg_class c
		JOIN pg_namespace n
			ON n.oid = c.relnamespace
		WHERE c.relkind IN ('r', 'p')
		  AND n.nspname = current_schema()
		ORDER BY c.relname
	`).Scan(&tables).Error

	return tables, err
}

func (s *KingBaseAdapter) GetColumns(tableName string) ([]Column, error) {
	var columns = make([]Column, 0)

	queryColumn := `
		SELECT 
			a.attname AS field,
			format_type(a.atttypid, a.atttypmod) AS type,
			col_description(a.attrelid, a.attnum) AS comment,

			CASE 
				WHEN a.attnotnull THEN 'NO' 
				ELSE 'YES' 
			END AS null,

			CASE
				WHEN EXISTS (
					SELECT 1
					FROM pg_index i
					WHERE i.indrelid = a.attrelid
					  AND (
						  i.indisprimary
						  OR i.indisunique
					  )
					  AND a.attnum = ANY(i.indkey)
				)
				THEN true
				ELSE false
			END AS is_pk

		FROM pg_attribute a
		JOIN pg_class c 
			ON a.attrelid = c.oid
		JOIN pg_namespace n 
			ON c.relnamespace = n.oid

		WHERE 
			c.relname = ?
			AND a.attnum > 0
			AND NOT a.attisdropped

		ORDER BY a.attnum
	`

	err := s.db.Raw(queryColumn, tableName).Scan(&columns).Error

	if err == nil {
		columns = slice.Map(columns, func(index int, item Column) Column {
			t := strings.ToLower(item.Type)

			switch {
			case strutil.ContainsAny(t, []string{"bool", "tinyint(1)"}):
				item.BusinessType = "bool"

			case strutil.ContainsAny(t, []string{"date", "datetime", "timestamp"}):
				item.BusinessType = "datetime"

			case strutil.ContainsAny(t, []string{
				"int",
				"bigint",
				"smallint",
				"integer",
				"float",
				"double",
				"decimal",
				"numeric",
			}):
				item.BusinessType = "number"

			default:
				item.BusinessType = "string"
			}

			return item
		})
	}

	return columns, err
}

func (s *KingBaseAdapter) GetTableDDL(table string) (string, error) {
	table = strings.ReplaceAll(table, "`", "``")

	row := s.db.Raw(
		"SHOW CREATE TABLE `" + table + "`",
	).Row()

	var tableName string
	var createSQL string

	if err := row.Scan(&tableName, &createSQL); err != nil {
		return "", err
	}

	return createSQL, nil
}

func (s *KingBaseAdapter) GetDatabaseName() (string, error) {
	var dbName string
	err := s.db.Raw("SELECT current_database()").Scan(&dbName).Error
	return dbName, err
}

func (s *KingBaseAdapter) GetTableComment(dbName, tableName string) (string, error) {
	var tableComment sql.NullString
	queryTableComment := `SELECT obj_description(c.oid, 'pg_class') 
                          FROM pg_class c 
                          WHERE relname = ?`
	err := s.db.Raw(queryTableComment, tableName).Scan(&tableComment).Error
	if err != nil {
		return "", err
	}
	if tableComment.Valid {
		return tableComment.String, nil
	}
	return "", nil // 表注释为空
}

// Book 数据库字典
func (s *KingBaseAdapter) Book() string {
	return book.BuildPgsqlBook(s.db)
}

// ModelFiles 生成模型文件
func (s *KingBaseAdapter) ModelFiles(tableNames ...string) (bool, error) {
	if err := os.MkdirAll("model", 0777); err != nil {
		return false, fmt.Errorf("创建 model 目录失败: %w", err)
	}

	for _, tableName := range tableNames {
		success, err := s.modelFile(tableName)
		if err != nil {
			fmt.Printf("生成表 [%s] 模型失败：%v\n", tableName, err)
			return false, err
		}
		if !success {
			return false, fmt.Errorf("生成表 [%s] 模型失败", tableName)
		}
	}
	return true, nil
}

func (s *KingBaseAdapter) modelFile(tableName string) (bool, error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("⚠️ 发生 panic，可能是数据库连接失败")
			fmt.Println("panic:", r)
		}
	}()

	modelPath := filepath.Join("model", tableName+".go")

	// 获取数据库名
	dbName, err := s.GetDatabaseName()
	if err != nil {
		return false, fmt.Errorf("获取数据库名失败: %w", err)
	}

	// 获取表注释
	tableComment, err := s.GetTableComment(dbName, tableName)
	if err != nil {
		return false, fmt.Errorf("获取表注释失败: %w", err)
	}

	// 获取字段信息
	columns, err := s.GetColumns(tableName)
	if err != nil {
		return false, fmt.Errorf("获取字段失败: %w", err)
	}

	columns = slice.Map(columns, func(index int, col Column) Column {
		switch {
		case strutil.HasPrefixAny(col.Type, []string{"integer", "int2", "int4", "int8", "bigint", "smallint", "int", "tinyint", "smallint"}):
			col.DataType = "int"
		case strutil.HasPrefixAny(col.Type, []string{"decimal", "numeric", "double precision", "real"}):
			col.DataType = "float64"
		case strutil.HasPrefixAny(col.Type, []string{"boolean", "bool"}):
			col.DataType = "ctype.Bool"
		case strutil.HasPrefixAny(col.Field, []string{"deletedAt", "deleted_at"}):
			col.DataType = "gorm.DeletedAt"
		case strutil.HasPrefixAny(col.Type, []string{"timestamp", "datetime"}):
			col.DataType = "*moment.LocalTime"
		default:
			col.DataType = "string"
		}
		col.JsonName = strutil.CamelCase(col.Field)
		col.DataName = strutil.UpperFirst(col.JsonName)

		// 判断主键
		var isPrimaryKey string
		s.db.Raw(`
				SELECT a.attname 
				FROM pg_index i 
				JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
				WHERE i.indrelid = ?::regclass AND i.indisprimary
			`, tableName).Scan(&isPrimaryKey)

		if isPrimaryKey == col.Field {
			col.Key = "PRI"
		}

		return col
	})

	// 渲染模板
	tmpl, err := template.New("tpl").Option("missingkey=zero").Parse(model.ModelTpl)
	if err != nil {
		return false, fmt.Errorf("解析模板失败: %w", err)
	}

	outputFile, err := os.Create(modelPath)
	if err != nil {
		return false, fmt.Errorf("创建文件失败: %w", err)
	}
	defer outputFile.Close()

	err = tmpl.Execute(outputFile, Table{
		TableName:    tableName,
		ModelName:    strutil.UpperFirst(strutil.CamelCase(tableName)),
		TableComment: tableComment,
		TableColumns: columns,
		Date:         time.Now().Format("2006/01/02"),
	})
	if err != nil {
		return false, fmt.Errorf("渲染模板失败: %w", err)
	}

	fmt.Printf("✅ 成功生成模型文件: %s\n", modelPath)
	return true, nil
}

// QueryWhereFindInSet 在字符串[1,2,3...]集合中查找
func (s *KingBaseAdapter) QueryWhereFindInSet(db *gorm.DB, input TextSlice, column string) *gorm.DB {
	if db == nil {
		db = s.db
	}
	if input != "" {
		var text []string
		list := input.ToSlice()
		for _, value := range list {
			switch value.(type) {
			case float64:
				text = append(text, fmt.Sprintf("%v=ANY(string_to_array(%v,','))", value, column))
			case string:
				text = append(text, fmt.Sprintf("'%v'=ANY(string_to_array(%v,','))", value, column))
			}
		}
		if len(text) > 0 {
			db = db.Where(strings.Join(text, " OR "))
		}
	}
	return db
}

func (s *KingBaseAdapter) JsonExtract(column string, key string) string {
	return fmt.Sprintf("(%v->>'%v')::numeric", column, key)
}

func (s *KingBaseAdapter) CountWithCondition(condition string) string {
	return fmt.Sprintf("COUNT(*) FILTER (WHERE %s)", condition)
}

func (s *KingBaseAdapter) SumWithCondition(condition string, column string) string {
	return fmt.Sprintf("SUM(%s) FILTER (WHERE %s)", column, condition)
}

func (s *KingBaseAdapter) AvgWithCondition(condition string, column string) string {
	return fmt.Sprintf("AVG(%s) FILTER (WHERE %s)", column, condition)
}

// GroupExpr 分组表达式
func (s *KingBaseAdapter) GroupExpr(column string, defaultValue ...string) string {
	dv := "未知"
	if len(defaultValue) > 0 {
		dv = defaultValue[0]
	}
	// NULLIF方法，参数1==参数2，返回NULL
	// COALESCE方法，参数1==NULL，返回参数2
	return fmt.Sprintf("COALESCE(NULLIF(CAST(%s AS TEXT), ''), '%s')", column, dv)
}

// DistinctCount 去重统计
func (s *KingBaseAdapter) DistinctCount(column string) string {
	return fmt.Sprintf("count(DISTINCT %s)", column)
}

func (s *KingBaseAdapter) ColumnGroupCountExpr(column string, category ...string) string {
	return s.columnGroupExpr("COUNT", "1", column, category...)
}

func (s *KingBaseAdapter) ColumnGroupSumExpr(sumColumn string, conditionColumn string, category ...string) string {
	return s.columnGroupExpr("SUM", sumColumn, conditionColumn, category...)
}

func (s *KingBaseAdapter) columnGroupExpr(method string, valueColumn string, conditionColumn string, category ...string) string {
	var expr []string

	for _, value := range category {

		alias := strings.ReplaceAll(value, "-", "_")

		var item string

		switch method {
		case "COUNT":
			item = fmt.Sprintf(
				`COUNT(%s) FILTER (WHERE %s = '%s') AS "%s"`,
				valueColumn,
				conditionColumn,
				value,
				alias,
			)

		case "SUM":
			item = fmt.Sprintf(
				`COALESCE(SUM(%s) FILTER (WHERE %s = '%s'),0) AS "%s"`,
				valueColumn,
				conditionColumn,
				value,
				alias,
			)
		}

		expr = append(expr, item)
	}

	return strings.Join(expr, ",")
}

// Total 汇总统计
// exprMap key=别名	value=表达式
func (s *KingBaseAdapter) Total(db *gorm.DB, exprMap map[string]string) map[string]any {
	var result = map[string]any{}

	expr := make([]string, 0)

	for key, value := range exprMap {
		// 生成表达式文本如：`CountWithCondition("room_type='01'") AS 个人调解室`
		expr = append(expr, fmt.Sprintf(`%s AS "%s"`, value, key))
	}

	db = db.Select(strings.Join(expr, ","))
	db = db.Scan(&result)

	return result
}

func (s *KingBaseAdapter) QI(field string) string {
	if s.config.Mode == "mysql" {
		return mysqlQI(field)
	}

	return pgsqlQI(field)
}

func (s *KingBaseAdapter) AF(alias, field string) string {
	if s.config.Mode == "mysql" {
		return mysqlAF(alias, field)
	}

	return pgsqlAF(alias, field)
}

func (s *KingBaseAdapter) AFSelect(g ...AFGroup) string {
	var expr = make([]string, 0)
	for _, v := range g {
		for _, f := range v.Field {
			expr = append(expr, s.AF(v.Alias, f))
		}
	}
	return strings.Join(expr, ",")
}

// Compare 比较
func (s *KingBaseAdapter) Compare(column string, operator string, value any, typ CastType) string {
	if s.config.Mode == "mysql" {
		return fmt.Sprintf("%s %s %v", mysqlCast(column, typ), operator, value)
	}
	return fmt.Sprintf("%s %s %v", pgsqlCast(column, typ), operator, value)
}

// ddlIsMysqlMode 判断当前是否为 MySQL 兼容模式
func (s *KingBaseAdapter) ddlIsMysqlMode() bool {
	return s.config.Mode == "mysql" || s.config.Mode == "2"
}

// ddlTableName 按兼容模式引用表名
func (s *KingBaseAdapter) ddlTableName(tableName string) string {
	if s.ddlIsMysqlMode() {
		if strings.Contains(tableName, ".") {
			parts := strings.SplitN(tableName, ".", 2)
			return mysqlDDLQuote(parts[0]) + "." + mysqlDDLQuote(parts[1])
		}
		return mysqlDDLQuote(tableName)
	}
	return pgsqlDDLTableName(tableName)
}

// ddlColumn 按兼容模式构造字段定义片段
func (s *KingBaseAdapter) ddlColumn(column ColumnOption) string {
	if s.ddlIsMysqlMode() {
		return mysqlDDLColumn(column)
	}
	return pgsqlDDLColumn(column)
}

// ddlQuoteList 按兼容模式引用并拼接标识符列表
func (s *KingBaseAdapter) ddlQuoteList(names []string) string {
	if s.ddlIsMysqlMode() {
		return mysqlDDLQuoteList(names)
	}
	return pgsqlDDLQuoteList(names)
}

// ddlDialect 返回 KingBase DDL 方言配置
func (s *KingBaseAdapter) ddlDialect() ddlDialect {
	d := ddlDialect{
		quote:              quoteIdentifier,
		table:              pgsqlDDLTableName,
		column:             pgsqlDDLColumn,
		quoteList:          pgsqlDDLQuoteList,
		primaryKeys:        mysqlDDLPrimaryKeys,
		alterColumnComment: ddlCommentColumn,
	}
	if s.ddlIsMysqlMode() {
		d.mysqlStyle = true
		d.quote = mysqlDDLQuote
		d.table = s.ddlTableName
		d.column = s.ddlColumn
		d.quoteList = s.ddlQuoteList
	}
	return d
}
