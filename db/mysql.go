// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/25
// 描述：mysql数据库
// *****************************************************************************

package db

import (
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
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewMysql 新建一个数据库连接池
func NewMysql(config Config) *Api {
	config.StringValue(&config.Host, "127.0.0.1")
	config.StringValue(&config.Port, "3306")
	config.StringValue(&config.Username, "root")
	config.StringValue(&config.Password, "123456789")
	config.StringValue(&config.Charset, "utf8mb4")
	config.IntValue(&config.ConnectTimeout, 5)
	config.IntValue(&config.MaxIdleConns, 10)
	config.IntValue(&config.MaxOpenConns, 100)

	var dbApi = Api{
		Config: config,
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=true&loc=Local&timeout=%ds",
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.Dbname,
		config.Charset,
		config.ConnectTimeout)

	dialector := &CustomDialector{
		Dialector:  mysql.Open(dsn),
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
			tmp := time.Now().Local().Format("2006-01-02 15:04:05")
			now, _ := time.ParseInLocation("2006-01-02 15:04:05", tmp, time.Local)
			return now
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

type MysqlAdapter struct {
	db *gorm.DB
	ddlAPI
}

func NewMysqlAdapter(db *gorm.DB) *MysqlAdapter {
	return &MysqlAdapter{db: db, ddlAPI: newDDLAPI(db, mysqlDDLDialect())}
}

func (s *MysqlAdapter) GetDatabases() ([]DatabaseInfo, error) {
	var databases = make([]DatabaseInfo, 0)

	err := s.db.Raw(`
		SELECT
			s.SCHEMA_NAME AS name,
			s.DEFAULT_CHARACTER_SET_NAME AS charset,
			s.DEFAULT_COLLATION_NAME AS collation,
			COALESCE(SUM(t.DATA_LENGTH + t.INDEX_LENGTH), 0) AS size
		FROM information_schema.SCHEMATA s
		LEFT JOIN information_schema.TABLES t
			ON s.SCHEMA_NAME = t.TABLE_SCHEMA
		GROUP BY
			s.SCHEMA_NAME,
			s.DEFAULT_CHARACTER_SET_NAME,
			s.DEFAULT_COLLATION_NAME
		ORDER BY s.SCHEMA_NAME
	`).Scan(&databases).Error

	return databases, err
}

func (s *MysqlAdapter) GetTables() ([]TableInfo, error) {
	var tables = make([]TableInfo, 0)

	err := s.db.Raw(`
		SELECT
			TABLE_NAME AS name,
			TABLE_SCHEMA AS ` + "`schema`" + `,
			TABLE_TYPE AS type,
			TABLE_COMMENT AS comment,
			COALESCE(TABLE_ROWS, 0) AS ` + "`rows`" + `,
			COALESCE(DATA_LENGTH + INDEX_LENGTH, 0) AS size,
			TABLE_COLLATION AS collation
		FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_TYPE = 'BASE TABLE'
		ORDER BY TABLE_NAME
	`).Scan(&tables).Error

	return tables, err
}

func (s *MysqlAdapter) GetColumns(tableName string) ([]Column, error) {
	var columns = make([]Column, 0)
	err := s.db.Raw(fmt.Sprintf("SHOW FULL COLUMNS FROM `%v`", tableName)).Scan(&columns).Error
	if err == nil {
		columns = slice.Map(columns, func(index int, item Column) Column {
			t := strings.ToLower(item.Type) // 统一小写

			// 是否主键
			item.IsPk = strings.EqualFold(item.Key, "PRI")

			switch {
			case strutil.ContainsAny(t, []string{"bool", "tinyint(1)"}):
				item.BusinessType = "bool"
			case strutil.ContainsAny(t, []string{"date", "datetime", "timestamp"}):
				item.BusinessType = "datetime"
			case strutil.ContainsAny(t, []string{"int", "bigint", "float", "double", "decimal"}):
				item.BusinessType = "number"
			default:
				item.BusinessType = "string"
			}
			return item
		})
	}
	return columns, err
}

func (s *MysqlAdapter) GetTableDDL(table string) (string, error) {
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

func (s *MysqlAdapter) GetDatabaseName() (string, error) {
	var dbName string
	err := s.db.Raw("SELECT DATABASE()").Scan(&dbName).Error
	return dbName, err
}

func (s *MysqlAdapter) GetTableComment(dbName, tableName string) (string, error) {
	var tableComment string
	err := s.db.Table("information_schema.tables").
		Where("table_schema=? AND table_name=?", dbName, tableName).
		Select("table_comment").
		Scan(&tableComment).Error
	return tableComment, err
}

// Book 数据库字典
func (s *MysqlAdapter) Book() string {
	return book.BuildMysqlBook(s.db)
}

// ModelFiles 生成模型文件
func (s *MysqlAdapter) ModelFiles(tableNames ...string) (bool, error) {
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

func (s *MysqlAdapter) modelFile(tableName string) (bool, error) {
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
		case strutil.HasPrefixAny(col.Type, []string{"int", "tinyint", "smallint"}):
			col.DataType = "int"
		case strutil.HasPrefixAny(col.Type, []string{"decimal"}):
			col.DataType = "float64"
		case strutil.HasPrefixAny(col.Field, []string{"deletedAt", "deleted_at"}):
			col.DataType = "gorm.DeletedAt"
		case strutil.HasPrefixAny(col.Type, []string{"timestamp", "datetime"}):
			col.DataType = "*moment.LocalTime"
		default:
			col.DataType = "string"
		}
		col.JsonName = strutil.CamelCase(col.Field)
		col.DataName = strutil.UpperFirst(col.JsonName)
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
func (s *MysqlAdapter) QueryWhereFindInSet(db *gorm.DB, input TextSlice, column string) *gorm.DB {
	if db == nil {
		db = s.db
	}
	if input != "" {
		var text []string
		list := input.ToSlice()
		for _, value := range list {
			switch value.(type) {
			case float64:
				text = append(text, fmt.Sprintf("FIND_IN_SET(%v,%v)", value, column))
			case string:
				text = append(text, fmt.Sprintf("FIND_IN_SET('%v',%v)", value, column))
			}
		}
		if len(text) > 0 {
			db = db.Where(strings.Join(text, " OR "))
		}
	}
	return db
}

func (s *MysqlAdapter) JsonExtract(column string, key string) string {
	return fmt.Sprintf("JSON_EXTRACT(%v,'$.%v')", column, key)
}

func (s *MysqlAdapter) CountWithCondition(condition string) string {
	return fmt.Sprintf("SUM(CASE WHEN %s THEN 1 ELSE 0 END)", condition)
}

func (s *MysqlAdapter) SumWithCondition(condition string, column string) string {
	return fmt.Sprintf("SUM(CASE WHEN %s THEN %s ELSE 0 END)", condition, column)
}

func (s *MysqlAdapter) AvgWithCondition(condition string, column string) string {
	return fmt.Sprintf("AVG(CASE WHEN %s THEN %s END)", condition, column)
}

// GroupExpr 分组表达式
func (s *MysqlAdapter) GroupExpr(column string, defaultValue ...string) string {
	dv := "未知"
	if len(defaultValue) > 0 {
		dv = defaultValue[0]
	}
	// NULLIF方法，参数1==参数2，返回NULL
	// COALESCE方法，参数1==NULL，返回参数2
	return fmt.Sprintf(
		"COALESCE(NULLIF(CAST(%s AS CHAR), ''), '%s')",
		column,
		dv,
	)
}

// DistinctCount 去重统计
func (s *MysqlAdapter) DistinctCount(column string) string {
	return fmt.Sprintf("COUNT(DISTINCT %s)", column)
}

func (s *MysqlAdapter) ColumnGroupCountExpr(column string, category ...string) string {
	return s.columnGroupCountExpr("COUNT", "1", column, category...)
}

func (s *MysqlAdapter) ColumnGroupSumExpr(sumColumn string, conditionColumn string, category ...string) string {
	return s.columnGroupCountExpr("SUM", sumColumn, conditionColumn, category...)
}

func (s *MysqlAdapter) columnGroupCountExpr(method string, valueColumn string, conditionColumn string, category ...string) string {
	var expr []string

	for _, value := range category {

		alias := strings.ReplaceAll(value, "-", "_")

		var item string

		switch method {

		case "COUNT":
			item = fmt.Sprintf(
				`COALESCE(SUM(CASE WHEN %s = '%s' THEN 1 ELSE 0 END),0) AS %s`,
				conditionColumn,
				value,
				alias,
			)

		case "SUM":
			item = fmt.Sprintf(
				`COALESCE(SUM(CASE WHEN %s = '%s' THEN %s ELSE 0 END),0) AS %s`,
				conditionColumn,
				value,
				valueColumn,
				alias,
			)
		}

		expr = append(expr, item)
	}

	return strings.Join(expr, ",")
}

// Total 汇总统计
// exprMap key=别名	value=表达式
func (s *MysqlAdapter) Total(db *gorm.DB, exprMap map[string]string) map[string]any {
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

func (s *MysqlAdapter) QI(field string) string {
	return mysqlQI(field)
}

func (s *MysqlAdapter) AF(alias, field string) string {
	return mysqlAF(alias, field)
}

func (s *MysqlAdapter) AFSelect(g ...AFGroup) string {
	var expr = make([]string, 0)
	for _, v := range g {
		for _, f := range v.Field {
			expr = append(expr, s.AF(v.Alias, f))
		}
	}
	return strings.Join(expr, ",")
}

// Compare 比较
func (s *MysqlAdapter) Compare(column string, operator string, value any, typ CastType) string {
	return fmt.Sprintf("%s %s %v", mysqlCast(column, typ), operator, value)
}

// mysqlDDLQuote 使用反引号引用 MySQL 标识符
func mysqlDDLQuote(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// mysqlDDLType 将逻辑类型映射为 MySQL 字段类型
func mysqlDDLType(column ColumnOption) string {
	typ := strings.ToLower(strings.TrimSpace(column.Type))

	switch typ {
	case "", "string":
		length := column.Length
		if length <= 0 {
			length = 255
		}
		return fmt.Sprintf("varchar(%d)", length)
	case "text":
		return "text"
	case "int", "integer":
		return "int"
	case "bigint":
		return "bigint"
	case "float", "double":
		return "double"
	case "decimal", "numeric":
		precision := column.Precision
		if precision <= 0 {
			precision = 10
		}
		return fmt.Sprintf("decimal(%d,%d)", precision, column.Scale)
	case "bool", "boolean":
		return "tinyint(1)"
	case "date":
		return "date"
	case "datetime", "timestamp":
		return "datetime"
	case "json":
		return "json"
	case "blob":
		return "blob"
	default:
		if ddlIsSafeType(typ) {
			return typ
		}
		return "varchar(255)"
	}
}

// mysqlDDLColumn 构造 MySQL 字段定义片段
func mysqlDDLColumn(column ColumnOption) string {
	def := mysqlDDLQuote(column.Name) + " " + mysqlDDLType(column)

	if column.AutoIncrement {
		def += " AUTO_INCREMENT"
	}
	if !column.Nullable || column.PrimaryKey || column.AutoIncrement {
		def += " NOT NULL"
	} else {
		def += " NULL"
	}
	def += ddlDefaultClause(column.Default)
	if column.Comment != "" {
		def += " COMMENT " + quoteLiteral(column.Comment)
	}
	return def
}

// mysqlDDLPrimaryKeys 合并并去重主键字段
func mysqlDDLPrimaryKeys(option TableOption) []string {
	keys := make([]string, 0)
	exist := make(map[string]bool)

	for _, key := range option.PrimaryKeys {
		if key != "" && !exist[key] {
			keys = append(keys, key)
			exist[key] = true
		}
	}
	for _, column := range option.Columns {
		if column.PrimaryKey && column.Name != "" && !exist[column.Name] {
			keys = append(keys, column.Name)
			exist[column.Name] = true
		}
	}
	return keys
}

// mysqlDDLQuoteList 引用并拼接标识符列表
func mysqlDDLQuoteList(names []string) string {
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, mysqlDDLQuote(name))
	}
	return strings.Join(quoted, ",")
}

// mysqlDDLDialect 返回 MySQL DDL 方言配置
func mysqlDDLDialect() ddlDialect {
	return ddlDialect{
		mysqlStyle:         true,
		quote:              mysqlDDLQuote,
		table:              mysqlDDLQuote,
		column:             mysqlDDLColumn,
		quoteList:          mysqlDDLQuoteList,
		primaryKeys:        mysqlDDLPrimaryKeys,
		alterColumnComment: mysqlAlterColumnComment,
	}
}

// mysqlAlterColumnComment 重建 MySQL 字段定义以修改注释
func mysqlAlterColumnComment(db *gorm.DB, d ddlDialect, tableName, columnName, comment string) error {
	var columns []Column
	if err := db.Raw("SHOW FULL COLUMNS FROM " + d.table(tableName)).Scan(&columns).Error; err != nil {
		return err
	}

	var target *Column
	for index := range columns {
		if columns[index].Field == columnName {
			target = &columns[index]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("字段[%s]不存在", columnName)
	}

	def := mysqlDDLQuote(target.Field) + " " + target.Type
	if strings.Contains(strings.ToLower(target.Extra), "auto_increment") {
		def += " AUTO_INCREMENT"
	}
	if strings.EqualFold(target.Null, "NO") {
		def += " NOT NULL"
	} else {
		def += " NULL"
	}
	if target.Default.Valid {
		value := target.Default.String
		def += ddlDefaultClause(&value)
	}
	def += " COMMENT " + quoteLiteral(comment)

	sqlText := "ALTER TABLE " + d.table(tableName) + " MODIFY COLUMN " + def
	return db.Exec(sqlText).Error
}
